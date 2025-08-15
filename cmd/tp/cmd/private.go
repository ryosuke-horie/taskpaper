package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/r-horie/taskpaper/internal/tui"
	"github.com/r-horie/taskpaper/pkg/parse"
	"github.com/r-horie/taskpaper/pkg/validate"
	"github.com/spf13/cobra"
)

var (
	privateCmd = &cobra.Command{
		Use:   "private",
		Short: "Private scope commands",
		Long:  `Execute commands within the private scope.`,
	}

	// Private scope flags
	privateValidateInFile string
	privateGanttInFile    string
	privateGanttOutFile   string
	privateGanttTitle     string
	privateSortInFile     string
	privateSortOutFile    string
)

func init() {
	rootCmd.AddCommand(privateCmd)

	// Add validate subcommand for private scope
	privateValidateCmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate private tasks.txt format",
		Long:  `Validate TaskPaper format tasks file for format violations in private scope.`,
		RunE:  runPrivateValidate,
	}
	privateValidateCmd.Flags().StringVar(&privateValidateInFile, "in", "private/tasks.txt", "Input tasks file to validate")
	privateCmd.AddCommand(privateValidateCmd)

	// Add gantt subcommand for private scope
	privateGanttCmd := &cobra.Command{
		Use:   "gantt",
		Short: "Generate Gantt chart from private tasks",
		Long:  `Generate a Mermaid Gantt chart from TaskPaper format tasks file in private scope.`,
		RunE:  runPrivateGantt,
	}
	privateGanttCmd.Flags().StringVar(&privateGanttInFile, "in", "private/tasks.txt", "Input tasks file")
	privateGanttCmd.Flags().StringVar(&privateGanttOutFile, "out", "private/gantt.md", "Output Gantt chart file (use '-' for stdout)")
	privateGanttCmd.Flags().StringVar(&privateGanttTitle, "title", "Task Schedule", "Title for the Gantt chart")
	privateCmd.AddCommand(privateGanttCmd)

	// Add sort subcommand for private scope
	privateSortCmd := &cobra.Command{
		Use:   "sort",
		Short: "Sort private tasks by due date",
		Long:  `Sort tasks within each section by due date in ascending order in private scope.`,
		RunE:  runPrivateSort,
	}
	privateSortCmd.Flags().StringVar(&privateSortInFile, "in", "private/tasks.txt", "Input tasks file")
	privateSortCmd.Flags().StringVar(&privateSortOutFile, "out", "private/tasks.txt", "Output tasks file (will overwrite if same as input)")
	privateCmd.AddCommand(privateSortCmd)

	// Add tui subcommand for private scope
	privateTUICmd := &cobra.Command{
		Use:   "tui",
		Short: "Start TUI mode for private tasks",
		Long: `Start an interactive TUI (Terminal User Interface) mode for private tasks.
The TUI shows:
- private/tasks.txt content in the upper area
- Natural language input area at the bottom
- Use Enter to send, Shift+Enter for newline
- Type / for slash commands (/exit, /reset)`,
		RunE: runPrivateTUI,
	}
	privateCmd.AddCommand(privateTUICmd)
}

// runPrivateValidate is a wrapper that uses private scope paths
func runPrivateValidate(cmd *cobra.Command, args []string) error {
	// Use the flag variable directly
	inFile := privateValidateInFile

	// Load kinds from private scope
	kindsFile, err := os.Open("private/kinds.txt")
	if err != nil {
		return fmt.Errorf("failed to open private/kinds.txt: %w", err)
	}
	defer kindsFile.Close()

	kinds, err := parse.Kinds(kindsFile)
	if err != nil {
		return fmt.Errorf("failed to parse kinds: %w", err)
	}

	// Parse tasks from file
	file, err := os.Open(inFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer file.Close()

	tasks, err := parse.Tasks(file)
	if err != nil {
		return fmt.Errorf("failed to parse tasks: %w", err)
	}

	// Validate tasks
	allErrors := validate.TasksWithKinds(tasks, kinds)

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

// runPrivateGantt delegates to the gantt generation with private scope paths
func runPrivateGantt(cmd *cobra.Command, args []string) error {
	// Use the flag variables directly
	inFile := privateGanttInFile
	outFile := privateGanttOutFile
	title := privateGanttTitle

	// Temporarily set the global flags
	oldIn, oldOut, oldTitle := ganttInFile, ganttOutFile, ganttTitle
	ganttInFile, ganttOutFile, ganttTitle = inFile, outFile, title
	defer func() {
		ganttInFile, ganttOutFile, ganttTitle = oldIn, oldOut, oldTitle
	}()

	return runGantt(cmd, args)
}

// runPrivateSort delegates to the sort with private scope paths
func runPrivateSort(cmd *cobra.Command, args []string) error {
	// Use the flag variables directly
	inFile := privateSortInFile
	outFile := privateSortOutFile

	// Temporarily set the global flags
	oldIn, oldOut := sortInFile, sortOutFile
	sortInFile, sortOutFile = inFile, outFile
	defer func() {
		sortInFile, sortOutFile = oldIn, oldOut
	}()

	return runSort(cmd, args)
}

// runPrivateTUI starts TUI with private scope path
func runPrivateTUI(cmd *cobra.Command, args []string) error {
	// Get the private/tasks.txt path
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}

	tasksPath := filepath.Join(wd, "private", "tasks.txt")
	if _, statErr := os.Stat(tasksPath); os.IsNotExist(statErr) {
		return fmt.Errorf("private/tasks.txt not found in %s", wd)
	}

	// Create the TUI model
	model, err := tui.NewModel(tasksPath)
	if err != nil {
		return fmt.Errorf("failed to initialize TUI: %w", err)
	}

	// Start the Bubbletea program
	p := tea.NewProgram(model, tea.WithAltScreen())
	if _, err := p.Run(); err != nil {
		return fmt.Errorf("failed to run TUI: %w", err)
	}

	return nil
}
