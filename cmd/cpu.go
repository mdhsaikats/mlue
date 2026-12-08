package cmd

import (
	"fmt"
	"log"
	"mlue/monitor"
	"mlue/utils"
	"time"

	"github.com/shirou/gopsutil/v4/cpu"
	"github.com/shirou/gopsutil/v4/host"
	"github.com/shirou/gopsutil/v4/load"
	"github.com/spf13/cobra"
)

var cpuCmd = &cobra.Command{
	Use:   "cpu",
	Short: "Check cpu utilization",
	RunE: func(cmd *cobra.Command, args []string) error {
		info, err := cpu.Info()
		if err != nil {
			return fmt.Errorf("failed to fetch CPU info: %w", err)
		}

		hostInfo, err := host.Info()
		if err != nil {
			log.Fatal(err)
		}

		if len(info) == 0 {
			fmt.Println("No CPU info available")
			return nil
		}

		physicalCore, err := cpu.Counts(false)
		if err != nil {
			panic(err)
		}

		logicalCore, err := cpu.Counts(true)
		if err != nil {
			panic(err)
		}

		totalCPUUsage, err := monitor.GetCPUUsage()
		if err != nil {
			panic(err)
		}

		perCOREUtilization, err := cpu.Percent(time.Second, true)
		if err != nil {
			panic(err)
		}

		cpuAvgLoad, err := load.Avg()
		if err != nil {
			panic(err)
		}

		cpuTime, err := cpu.Times(false)
		if err != nil {
			panic(err)
		}

		fmt.Println()
		fmt.Println("╔══════════════════════════════════════════════════════════════════╗")
		fmt.Println("                         CPU SYSTEM MONITOR")
		fmt.Println("╚══════════════════════════════════════════════════════════════════╝")

		fmt.Println()
		fmt.Println("┌─ CPU INFORMATION ────────────────────────────────────────────────")
		fmt.Println("│ Processor Model :", info[0].ModelName)
		fmt.Println("│ Architecture    :", hostInfo.KernelArch)
		fmt.Println("│ Physical Cores  :", physicalCore)
		fmt.Println("│ Logical Threads :", logicalCore)
		fmt.Println("│ CPU Frequency   :", info[0].Mhz, "MHz")
		fmt.Println("└──────────────────────────────────────────────────────────────────")

		fmt.Println()
		fmt.Println("┌─ CPU UTILIZATION ────────────────────────────────────────────────")
		fmt.Printf("│ Total CPU Usage : %s\n", utils.UtilizationBar(totalCPUUsage))
		fmt.Println(" ")
		for i, percentage := range perCOREUtilization {
			fmt.Printf("│ Core %-2d         : %s\n", i, utils.UtilizationBar(percentage))
			fmt.Println(" ")
		}

		fmt.Println("└──────────────────────────────────────────────────────────────────")

		fmt.Println()
		fmt.Println("┌─ CPU LOAD AVERAGE ───────────────────────────────────────────────")
		fmt.Println("│ 1 Minute        :", cpuAvgLoad.Load1)
		fmt.Println("│ 5 Minutes       :", cpuAvgLoad.Load5)
		fmt.Println("│ 15 Minutes      :", cpuAvgLoad.Load15)
		fmt.Println("└──────────────────────────────────────────────────────────────────")

		fmt.Println()
		fmt.Println("┌─ CPU TIME STATISTICS ────────────────────────────────────────────")
		fmt.Println("│ User            :", cpuTime[0].User)
		fmt.Println("│ System          :", cpuTime[0].System)
		fmt.Println("│ Idle            :", cpuTime[0].Idle)
		fmt.Println("└──────────────────────────────────────────────────────────────────")

		fmt.Println()
		fmt.Println("Note: Load average is not the same as CPU utilization.")
		fmt.Println("      Load average may be unsupported on some operating systems.")
		fmt.Println()

		return nil
	},
}

func init() {
	rootCmd.AddCommand(cpuCmd)
}
