package cmd

import (
	"fmt"
	"os"

	"github.com/r-horie/taskpaper/pkg/parse"
	"github.com/r-horie/taskpaper/pkg/validate"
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
	// Load kinds from file
	kindsFile, err := os.Open("kinds.txt")
	if err != nil {
		return fmt.Errorf("failed to open kinds.txt: %w", err)
	}
	defer kindsFile.Close()

	kinds, err := parse.ParseKinds(kindsFile)
	if err != nil {
		return fmt.Errorf("failed to parse kinds: %w", err)
	}

	// Parse tasks from file
	file, err := os.Open(validateInFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer file.Close()

	tasks, err := parse.ParseTasks(file)
	if err != nil {
		return fmt.Errorf("failed to parse tasks: %w", err)
	}

	// Validate tasks
	allErrors := validate.ValidateTasksWithKinds(tasks, kinds)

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
