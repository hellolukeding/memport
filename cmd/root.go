package cmd

import (
	"github.com/spf13/cobra"
)

var projectPath string

var rootCmd = &cobra.Command{
	Use:   "memport",
	Short: "Memory synchronization tool for AI coding assistants",
	Long:  `memport syncs project memory between Claude Code and Codex, enabling seamless context sharing across AI tools.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&projectPath, "project", "p", ".", "Path to the project directory")
	rootCmd.AddCommand(syncCmd)
	rootCmd.AddCommand(exportCmd)
	rootCmd.AddCommand(importCmd)
}
