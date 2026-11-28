package main

import (
	"fmt"

	"github.com/ForrestSu/go_learn/utils"
)

func main() {
	// GetAll() copy from github.com/distatus/battery v0.11.0
	batteries, err := GetAll()
	if err != nil {
		fmt.Println("Failed to get battery info:", err)
		return
	}
	for i, b := range batteries {
		healthReal := fmt.Sprintf("%.2f%%", 100*float64(b.FullChargeCapacity)/float64(b.DesignCapacity))
		fmt.Printf("<%d>: 电池健康: %s, 当前电量: %s, CycleCount: %s, 状态: %s\n"+
			"     电池健康(真实): %s (full: %d / desgin: %d)\n",
			i,
			utils.InfoPt.Sprint(fmt.Sprintf("%d%%", b.MaxCapacity)),
			utils.InfoPt.Sprint(fmt.Sprintf("%d%%", b.CurrentCapacity)),
			utils.TitlePt.Sprint(b.CycleCount),
			utils.TitlePt.Sprint(b.State),
			utils.InfoPt.Sprint(healthReal),
			b.FullChargeCapacity, b.DesignCapacity,
			// b.Summary,
		)
	}
}
