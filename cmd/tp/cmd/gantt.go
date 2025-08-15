package cmd

import (
	"fmt"
	"log"
	"os"

	"github.com/r-horie/taskpaper/pkg/gantt"
	"github.com/r-horie/taskpaper/pkg/parse"
	"github.com/spf13/cobra"
)

var (
	ganttInFile     string
	ganttOutFile    string
	ganttTitle      string
	ganttDateFormat string
)

var ganttCmd = &cobra.Command{
	Use:   "gantt",
	Short: "Generate Mermaid Gantt chart from tasks.txt",
	Long:  `Generate a Mermaid Gantt chart from TaskPaper format tasks file. Only includes P0, P1, and P2 sections.`,
	RunE:  runGantt,
}

func init() {
	rootCmd.AddCommand(ganttCmd)
	ganttCmd.Flags().StringVar(&ganttInFile, "in", "tasks.txt", "Input tasks file")
	ganttCmd.Flags().StringVar(&ganttOutFile, "out", "-", "Output file (- for stdout)")
	ganttCmd.Flags().StringVar(&ganttTitle, "title", "", "Gantt chart title")
	ganttCmd.Flags().StringVar(&ganttDateFormat, "date-format", "YYYY-MM-DD", "Date format for Gantt chart")
}

func runGantt(cmd *cobra.Command, args []string) error {
	// Try to load kinds for validation (optional for gantt)
	kindsFile, err := os.Open("kinds.txt")
	if err != nil {
		log.Printf("Warning: Could not open kinds.txt: %v", err)
	}
	if kindsFile != nil {
		defer kindsFile.Close()
		_, err = parse.ParseKinds(kindsFile)
		if err != nil {
			log.Printf("Warning: Could not parse kinds.txt: %v", err)
		}
	}

	// Parse tasks from file
	file, err := os.Open(ganttInFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer file.Close()

	tasks, err := parse.ParseTasks(file)
	if err != nil {
		return fmt.Errorf("failed to parse tasks: %w", err)
	}

	// Generate Gantt chart
	config := gantt.Config{
		Title:      ganttTitle,
		DateFormat: ganttDateFormat,
	}
	output := gantt.Generate(tasks, config)

	if ganttOutFile == "-" {
		cmd.Print(output)
	} else {
		if err := os.WriteFile(ganttOutFile, []byte(output), 0600); err != nil {
			return fmt.Errorf("failed to write output file: %w", err)
		}
	}

	return nil
}

