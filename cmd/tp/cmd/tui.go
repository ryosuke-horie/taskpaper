package cmd

import (
	"fmt"
	"os"
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/r-horie/taskpaper/internal/tui"
	"github.com/spf13/cobra"
)

var tuiCmd = &cobra.Command{
	Use:   "tui",
	Short: "Start TUI mode for interactive task management",
	Long: `Start an interactive TUI (Terminal User Interface) mode
where you can view tasks.txt and update it using natural language.

The TUI shows:
- tasks.txt content in the upper area
- Natural language input area at the bottom
- Use Enter to send, Shift+Enter for newline
- Type / for slash commands (/exit, /reset)`,
	RunE: runTUI,
}

func init() {
	rootCmd.AddCommand(tuiCmd)
}

func runTUI(cmd *cobra.Command, args []string) error {
	// Get the tasks.txt path (repository root)
	wd, err := os.Getwd()
	if err != nil {
		return fmt.Errorf("failed to get working directory: %w", err)
	}

	tasksPath := filepath.Join(wd, "tasks.txt")
	if _, statErr := os.Stat(tasksPath); os.IsNotExist(statErr) {
		return fmt.Errorf("tasks.txt not found in %s", wd)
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
