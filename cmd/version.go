package cmd

import (
	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use: "version",

	Run: func(cmd *cobra.Command, args []string) {
		cmd.Println("LogPulse version: dev")
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
