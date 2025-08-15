package cmd

import (
	"fmt"
	"os"

	"github.com/r-horie/taskpaper/internal/parser"
	"github.com/spf13/cobra"
)

var validateInFile string

var validateCmd = &cobra.Command{
	Use:   "validate",
	Short: "Validate tasks.txt format",
	Long:  `Validate TaskPaper format tasks file for format violations.`,
	RunE:  runValidate,
}

func init() {
	rootCmd.AddCommand(validateCmd)
	validateCmd.Flags().StringVar(&validateInFile, "in", "tasks.txt", "Input tasks file to validate")
}

func runValidate(cmd *cobra.Command, args []string) error {
	kinds, err := parser.LoadKinds("kinds.txt")
	if err != nil {
		return fmt.Errorf("failed to load kinds.txt: %w", err)
	}

	file, err := os.Open(validateInFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer file.Close()

	p := parser.NewParser(kinds)
	tasks, err := p.ParseTasks(file)
	if err != nil {
		return fmt.Errorf("failed to parse tasks: %w", err)
	}

	var allErrors []string
	for _, task := range tasks {
		errors := p.ValidateTask(task)
		allErrors = append(allErrors, errors...)
	}

	if len(allErrors) > 0 {
		cmd.Println("Validation errors found:")
		for _, err := range allErrors {
			cmd.Printf("  - %s\n", err)
		}
		return fmt.Errorf("validation failed with %d errors", len(allErrors))
	}

	cmd.Printf("✓ Validation passed: %d tasks validated successfully\n", len(tasks))
	return nil
}
