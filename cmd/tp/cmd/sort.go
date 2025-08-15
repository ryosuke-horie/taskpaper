package cmd

import (
	"fmt"
	"io"
	"os"
	"sort"
	"strings"
	"time"

	"github.com/r-horie/taskpaper/internal/parser"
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
	kinds, err := parser.LoadKinds("kinds.txt")
	if err != nil {
		return fmt.Errorf("failed to load kinds.txt: %w", err)
	}

	file, err := os.Open(sortInFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer file.Close()

	p := parser.NewParser(kinds)
	tasks, err := p.ParseTasks(file)
	if err != nil {
		return fmt.Errorf("failed to parse tasks: %w", err)
	}

	tasksBySection := make(map[string][]parser.Task)
	for _, task := range tasks {
		tasksBySection[task.Section] = append(tasksBySection[task.Section], task)
	}

	for section := range tasksBySection {
		sortTasksByDueDate(tasksBySection[section])
	}

	var output io.Writer = cmd.OutOrStdout()
	if sortOutFile != "-" {
		outFile, err := os.Create(sortOutFile)
		if err != nil {
			return fmt.Errorf("failed to create output file: %w", err)
		}
		defer outFile.Close()
		output = outFile
	}

	sections := []string{"P0", "P1", "P2", "Backlog", "Done"}
	for _, section := range sections {
		if tasks, exists := tasksBySection[section]; exists && len(tasks) > 0 {
			fmt.Fprintf(output, "%s:\n", section)
			for _, task := range tasks {
				fmt.Fprintln(output, task.RawLine)
			}
			fmt.Fprintln(output)
		}
	}

	return nil
}

func sortTasksByDueDate(tasks []parser.Task) {
	sort.Slice(tasks, func(i, j int) bool {
		dueI, hasI := tasks[i].Tags["due"]
		dueJ, hasJ := tasks[j].Tags["due"]

		if !hasI && !hasJ {
			return strings.Compare(tasks[i].Name, tasks[j].Name) < 0
		}
		if !hasI {
			return false
		}
		if !hasJ {
			return true
		}

		dateI, errI := time.Parse("2006-01-02", dueI)
		dateJ, errJ := time.Parse("2006-01-02", dueJ)

		if errI != nil && errJ != nil {
			return strings.Compare(tasks[i].Name, tasks[j].Name) < 0
		}
		if errI != nil {
			return false
		}
		if errJ != nil {
			return true
		}

		if dateI.Equal(dateJ) {
			return strings.Compare(tasks[i].Name, tasks[j].Name) < 0
		}
		return dateI.Before(dateJ)
	})
}

