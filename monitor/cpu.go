package monitor

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
)

func GetCPUUsage() (float64, error) {
	usage, err := cpu.Percent(time.Second, false)
	if err != nil {
		return 0, nil
	}

	if len(usage) == 0 {
		return 0, fmt.Errorf("CPU usage unavailable")
	}
	return usage[0], nil
}
