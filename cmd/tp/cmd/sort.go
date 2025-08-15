package cmd

import (
	"fmt"
	"io"
	"os"

	"github.com/r-horie/taskpaper/pkg/parse"
	sortpkg "github.com/r-horie/taskpaper/pkg/sort"
	"github.com/spf13/cobra"
)

var sortInFile string
var sortOutFile string

var sortCmd = &cobra.Command{
	Use:   "sort",
	Short: "Sort tasks by due date",
	Long:  `Sort tasks within each priority section by their @due date in ascending order.`,
	RunE:  runSort,
}

func init() {
	rootCmd.AddCommand(sortCmd)
	sortCmd.Flags().StringVar(&sortInFile, "in", "tasks.txt", "Input tasks file")
	sortCmd.Flags().StringVar(&sortOutFile, "out", "-", "Output file (use '-' for stdout)")
}

func runSort(cmd *cobra.Command, args []string) error {
	// Parse tasks from file
	file, err := os.Open(sortInFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer file.Close()

	tasks, err := parse.ParseTasks(file)
	if err != nil {
		return fmt.Errorf("failed to parse tasks: %w", err)
	}

	// Sort tasks within sections
	sortedBySection := sortpkg.SortWithinSections(tasks)

	// Format output
	formatted := sortpkg.FormatTaskPaper(sortedBySection, sortpkg.DefaultSectionOrder())

	// Write output
	var output io.Writer = cmd.OutOrStdout()
	if sortOutFile != "-" {
		outFile, err := os.Create(sortOutFile)
		if err != nil {
			return fmt.Errorf("failed to create output file: %w", err)
		}
		defer outFile.Close()
		output = outFile
	}

	fmt.Fprint(output, formatted)

	return nil
}

