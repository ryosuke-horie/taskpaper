package cmd

import (
	"github.com/spf13/cobra"
)

var workCmd = &cobra.Command{
	Use:   "work",
	Short: "Work scope commands",
	Long:  `Execute commands within the work scope (default scope).`,
}

func init() {
	rootCmd.AddCommand(workCmd)

	// Add validate subcommand for work scope
	workValidateCmd := &cobra.Command{
		Use:   "validate",
		Short: "Validate work tasks.txt format",
		Long:  `Validate TaskPaper format tasks file for format violations in work scope.`,
		RunE:  runValidate,
	}
	workValidateCmd.Flags().StringVar(&validateInFile, "in", "tasks.txt", "Input tasks file to validate")
	workCmd.AddCommand(workValidateCmd)

	// Add gantt subcommand for work scope
	workGanttCmd := &cobra.Command{
		Use:   "gantt",
		Short: "Generate Gantt chart from work tasks",
		Long:  `Generate a Mermaid Gantt chart from TaskPaper format tasks file in work scope.`,
		RunE:  runGantt,
	}
	workGanttCmd.Flags().StringVar(&ganttInFile, "in", "tasks.txt", "Input tasks file")
	workGanttCmd.Flags().StringVar(&ganttOutFile, "out", "gantt.md", "Output Gantt chart file (use '-' for stdout)")
	workGanttCmd.Flags().StringVar(&ganttTitle, "title", "Task Schedule", "Title for the Gantt chart")
	workCmd.AddCommand(workGanttCmd)

	// Add sort subcommand for work scope
	workSortCmd := &cobra.Command{
		Use:   "sort",
		Short: "Sort work tasks by due date",
		Long:  `Sort tasks within each section by due date in ascending order in work scope.`,
		RunE:  runSort,
	}
	workSortCmd.Flags().StringVar(&sortInFile, "in", "tasks.txt", "Input tasks file")
	workSortCmd.Flags().StringVar(&sortOutFile, "out", "tasks.txt", "Output tasks file (will overwrite if same as input)")
	workCmd.AddCommand(workSortCmd)

	// Add tui subcommand for work scope
	workTUICmd := &cobra.Command{
		Use:   "tui",
		Short: "Start TUI mode for work tasks",
		Long: `Start an interactive TUI (Terminal User Interface) mode for work tasks.
The TUI shows:
- tasks.txt content in the upper area
- Natural language input area at the bottom
- Use Enter to send, Shift+Enter for newline
- Type / for slash commands (/exit, /reset)`,
		RunE: runTUI,
	}
	workCmd.AddCommand(workTUICmd)
}
