// battery
// Copyright (C) 2016-2017,2023 Karol 'Kenji Takahashi' Woźniak
//
// Permission is hereby granted, free of charge, to any person obtaining
// a copy of this software and associated documentation files (the "Software"),
// to deal in the Software without restriction, including without limitation
// the rights to use, copy, modify, merge, publish, distribute, sublicense,
// and/or sell copies of the Software, and to permit persons to whom the
// Software is furnished to do so, subject to the following conditions:
//
// The above copyright notice and this permission notice shall be included
// in all copies or substantial portions of the Software.
//
// THE SOFTWARE IS PROVIDED "AS IS", WITHOUT WARRANTY OF ANY KIND,
// EXPRESS OR IMPLIED, INCLUDING BUT NOT LIMITED TO THE WARRANTIES
// OF MERCHANTABILITY, FITNESS FOR A PARTICULAR PURPOSE AND NONINFRINGEMENT.
// IN NO EVENT SHALL THE AUTHORS OR COPYRIGHT HOLDERS BE LIABLE FOR ANY CLAIM,
// DAMAGES OR OTHER LIABILITY, WHETHER IN AN ACTION OF CONTRACT,
// TORT OR OTHERWISE, ARISING FROM, OUT OF OR IN CONNECTION WITH THE SOFTWARE
// OR THE USE OR OTHER DEALINGS IN THE SOFTWARE.

package main

import (
	"fmt"
	"os/exec"

	plist "howett.net/plist"
)

type battery struct {
	BatteryInstalled  bool  // 是否安装
	Voltage           int   // 当前电池电压（单位：mV）
	CycleCount        int   // 循环次数
	Amperage          int64 // 当前电流（单位：mA，负值表示放电，正值表示充电）
	ExternalConnected bool  // 是否已连接外部电源适配器
	IsCharging        bool  // 当前是否正在充电
	FullyCharged      bool  // 是否冲满
	// macOS 27 only publishes the raw capacities in this nested dictionary.
	BatteryData batteryData
	// macOS 26 或之前的版本
	CurrentCapacity int `plist:"AppleRawCurrentCapacity"`
	MaxCapacity     int `plist:"AppleRawMaxCapacity"`
	DesignCapacity  int
}

// batteryData 对应 ioreg 输出中的核心电池健康与容量数据字典
type batteryData struct {
	// --- 容量与健康度指标 (单位: mAh) ---
	DesignCapacity        int // 设计容量：电池出厂时的标准额定容量
	FullChargeCapacity    int // 当前实际满充容量：系统根据近期充放电估算出的最大可用容量
	NominalChargeCapacity int // 标称满充容量：电池控制芯片记录的原始化学容量
	MaxCapacity           int // 最大容量百分比：对应系统设置中的“电池健康度”（上限通常封顶为 100）

	// --- 当前电量与充放电状态 ---
	CurrentCapacity   int // 当前剩余电量百分比（0 - 100）
	RemainingCapacity int // 当前剩余的实际容量（单位: mAh）
	FullyCharged      int // 是否已完全充满（0 = 未充满, 1 = 已充满）
	AvgTimeToEmpty    int // 预计电池耗尽的剩余时间（单位: 分钟；65535 为无效占位值，表示未在放电）
	BatteryPower      int // 当前电池充放电功率（单位: mW；0 表示既未充电也未放电，如处于旁路供电状态）
}

// fillCapacities falls back to BatteryData for capacities missing at the top level.
func (b *battery) fillCapacities() {
	if b.CurrentCapacity == 0 {
		b.CurrentCapacity = b.BatteryData.CurrentCapacity
	}
	if b.MaxCapacity == 0 {
		b.MaxCapacity = b.BatteryData.MaxCapacity
	}
	if b.DesignCapacity == 0 {
		b.DesignCapacity = b.BatteryData.DesignCapacity
	}
}

func (b *battery) String() string {
	return fmt.Sprintf("是否已连接外部电源适配器：%v, 是否充电：%v, 是否已完全充满：%v",
		boolToStr(b.ExternalConnected), boolToStr(b.IsCharging), boolToStr(b.FullyCharged))
}

func boolToStr(b bool) string {
	if b {
		return "1"
	}
	return "0"
}

func readBatteries() ([]*battery, error) {
	out, err := exec.Command("ioreg", "-n", "AppleSmartBattery", "-r", "-a").Output()
	if err != nil {
		return nil, err
	}
	return parseBatteries(out)
}

func parseBatteries(raw []byte) ([]*battery, error) {
	var (
		data []*battery
		err  error
	)
	if len(raw) == 0 {
		// No batteries.
		return data, nil
	}

	if _, err = plist.Unmarshal(raw, &data); err != nil {
		return nil, err
	}
	for _, b := range data {
		b.fillCapacities()
	}
	return data, nil
}

func convertBattery(battery *battery) *Battery {
	volts := float64(battery.Voltage) / 1000
	b := &Battery{
		CurrentCapacity:    battery.CurrentCapacity,
		MaxCapacity:        battery.MaxCapacity,
		DesignCapacity:     battery.DesignCapacity,
		FullChargeCapacity: battery.BatteryData.FullChargeCapacity,
		CycleCount:         battery.CycleCount,
		Voltage:            volts,
		Summary:            battery.String(),
	}
	switch {
	case !battery.ExternalConnected:
		b.State.Raw = Discharging
		b.State.specific = "not(ExternalConnected)"
	case battery.IsCharging:
		b.State.Raw = Charging
		b.State.specific = "IsCharging"
	case battery.CurrentCapacity == 0:
		b.State.Raw = Empty
		b.State.specific = "CurrentCapacity is 0"
	case !battery.FullyCharged:
		b.State.Raw = Idle
		b.State.specific = "not(FullyCharged)"
	case battery.FullyCharged:
		b.State.Raw = Full
		b.State.specific = "FullyCharged"
	default:
		b.State.Raw = Undefined
		b.State.specific = fmt.Sprintf("%+v", *battery)
	}
	return b
}

func systemGet(idx int) (*Battery, error) {
	batteries, err := systemGetAll()
	if err != nil {
		return nil, err
	}

	if idx >= len(batteries) {
		return nil, ErrNotFound
	}
	return batteries[idx], nil
}

func systemGetAll() ([]*Battery, error) {
	_batteries, err := readBatteries()
	if err != nil {
		return nil, err
	}
	return convertBatteries(_batteries), nil
}

func convertBatteries(source []*battery) []*Battery {
	batteries := make([]*Battery, 0, len(source))
	for _, battery := range source {
		if !battery.BatteryInstalled {
			continue
		}
		batteries = append(batteries, convertBattery(battery))
	}
	return batteries
}
