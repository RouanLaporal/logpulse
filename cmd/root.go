package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "logpulse",
	Short: "LogPulse - A lightweight log analysis tool",
}

func Execute() error {
	return rootCmd.Execute()
}
