/*
Copyright © 2026 Eduardo Robledo <eduardo.robledoh@gmail.com>
*/
package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "tsk <command> <args>",
	Short: "A simple CLI task management tool",
}

func Execute() {
	err := rootCmd.Execute()
	if err != nil {
		os.Exit(1)
	}
}

func init() {}
