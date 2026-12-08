package monitor

import (
	"fmt"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
)

func GetCPUUsage() (float64, error) {
	usage, err := cpu.Percent(time.Second, false)
	if err != nil {
		return 0, fmt.Errorf("failed to fetch CPU usage: %w", err)
	}
	if len(usage) == 0 {
		return 0, fmt.Errorf("CPU usage unavailable")
	}
	return usage[0], nil
}

func GetPerCoreUsage() ([]float64, error) {
	usage, err := cpu.Percent(time.Second, true)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch per-core usage: %w", err)
	}
	if len(usage) == 0 {
		return nil, fmt.Errorf("per-core usage unavailable")
	}
	return usage, nil
}

func GetCPUInfo() ([]cpu.InfoStat, error) {
	info, err := cpu.Info()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch CPU info: %w", err)
	}
	if len(info) == 0 {
		return nil, fmt.Errorf("no CPU info available")
	}
	return info, nil
}

func GetCPUCores() (int, int, error) {
	physical, err := cpu.Counts(false)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to fetch physical core count: %w", err)
	}

	logical, err := cpu.Counts(true)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to fetch logical core count: %w", err)
	}

	return physical, logical, nil
}

func GetCPULoad() (*load.AvgStat, error) {
	avg, err := load.Avg()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch CPU load average: %w", err)
	}
	return avg, nil
}

func GetCPUTimes() (cpu.TimesStat, error) {
	times, err := cpu.Times(false)
	if err != nil {
		return cpu.TimesStat{}, fmt.Errorf("failed to fetch CPU times: %w", err)
	}
	if len(times) == 0 {
		return cpu.TimesStat{}, fmt.Errorf("CPU times unavailable")
	}
	return times[0], nil
}

func GetHostInfo() (*host.InfoStat, error) {
	info, err := host.Info()
	if err != nil {
		return nil, fmt.Errorf("failed to fetch host info: %w", err)
	}
	return info, nil
}
