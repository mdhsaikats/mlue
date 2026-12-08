package cmd

import (
	"fmt"
	"mlue/monitor"
	"mlue/utils"

	"github.com/spf13/cobra"
)

var cpuCmd = &cobra.Command{
	Use:   "cpu",
	Short: "Check cpu utilization",
	RunE: func(cmd *cobra.Command, args []string) error {
		info, err := monitor.GetCPUInfo()
		if err != nil {
			return err
		}

		hostInfo, err := monitor.GetHostInfo()
		if err != nil {
			return err
		}

		physicalCore, logicalCore, err := monitor.GetCPUCores()
		if err != nil {
			return err
		}

		totalCPUUsage, err := monitor.GetCPUUsage()
		if err != nil {
			return err
		}

		perCOREUtilization, err := monitor.GetPerCoreUsage()
		if err != nil {
			return err
		}

		cpuAvgLoad, err := monitor.GetCPULoad()
		if err != nil {
			return err
		}

		cpuTime, err := monitor.GetCPUTimes()
		if err != nil {
			return err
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
		fmt.Println("│ User            :", cpuTime.User)
		fmt.Println("│ System          :", cpuTime.System)
		fmt.Println("│ Idle            :", cpuTime.Idle)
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
