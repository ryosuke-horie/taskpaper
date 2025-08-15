package cmd

import (
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "tp",
	Short: "TaskPaper CLI tool",
	Long:  `TaskPaper CLI tool for generating Gantt charts and validating task files.`,
}

func Execute() error {
	return rootCmd.Execute()
}

func NewRootCommand() *cobra.Command {
	return rootCmd
}

func init() {
}
