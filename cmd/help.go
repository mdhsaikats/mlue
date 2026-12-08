package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var helpCmd = &cobra.Command{
	Use:   "help",
	Short: "This is a command to see all the commands for this application",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("For CPU utilization, use: mlue cpu")
		return nil
	},
}

func init() {
	rootCmd.AddCommand(helpCmd)
}
