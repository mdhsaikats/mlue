package cmd

import (
	"mlue/gui"

	"github.com/spf13/cobra"
)

var guiCmd = &cobra.Command{
	Use:   "gui",
	Short: "Launch MLUE graphical interface",
	RunE: func(cmd *cobra.Command, args []string) error {
		gui.Run()
		return nil
	},
}

func init() {
	rootCmd.AddCommand(guiCmd)
}
