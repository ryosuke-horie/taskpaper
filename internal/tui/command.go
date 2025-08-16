package tui

import (
	"strings"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// CommandInput represents the command input field
type CommandInput struct {
	textInput textinput.Model
	active    bool
}

// NewCommandInput creates a new command input
func NewCommandInput() CommandInput {
	ti := textinput.New()
	ti.Placeholder = "コマンドを入力..."
	ti.CharLimit = 100
	ti.Width = 50
	ti.Prompt = "/"

	return CommandInput{
		textInput: ti,
		active:    false,
	}
}

// Activate activates the command input
func (c *CommandInput) Activate() {
	c.active = true
	c.textInput.Focus()
	c.textInput.SetValue("")
}

// Deactivate deactivates the command input
func (c *CommandInput) Deactivate() {
	c.active = false
	c.textInput.Blur()
	c.textInput.SetValue("")
}

// IsActive returns whether command input is active
func (c CommandInput) IsActive() bool {
	return c.active
}

// Value returns the current command value (without the leading /)
func (c CommandInput) Value() string {
	return c.textInput.Value()
}

// Update handles input updates
func (c *CommandInput) Update(msg tea.Msg) tea.Cmd {
	var cmd tea.Cmd
	c.textInput, cmd = c.textInput.Update(msg)
	return cmd
}

// View renders the command input
func (c CommandInput) View() string {
	if !c.active {
		return ""
	}

	style := lipgloss.NewStyle().
		BorderStyle(lipgloss.RoundedBorder()).
		BorderForeground(lipgloss.Color("205")).
		Padding(0, 1)

	return style.Render(c.textInput.View())
}

// GetSuggestions returns command suggestions based on current input
func (c CommandInput) GetSuggestions() []CommandSuggestion {
	input := strings.ToLower(c.Value())

	suggestions := []CommandSuggestion{
		{Command: "save", Description: "ファイルを保存"},
		{Command: "reload", Description: "ファイルを再読み込み"},
		{Command: "exit", Description: "TUIモードを終了"},
		{Command: "git", Description: "Git操作 (add/commit/push)"},
		{Command: "ai", Description: "AI支援でタスク更新"},
	}

	if input == "" {
		return suggestions
	}

	var filtered []CommandSuggestion
	for _, s := range suggestions {
		if strings.HasPrefix(s.Command, input) {
			filtered = append(filtered, s)
		}
	}

	return filtered
}

// CommandSuggestion represents a command suggestion
type CommandSuggestion struct {
	Command     string
	Description string
}

// RenderSuggestions renders the command suggestions
func RenderSuggestions(suggestions []CommandSuggestion) string {
	if len(suggestions) == 0 {
		return ""
	}

	style := lipgloss.NewStyle().
		Foreground(lipgloss.Color("243")).
		Italic(true)

	parts := make([]string, 0, len(suggestions))
	for _, s := range suggestions {
		parts = append(parts, style.Render(s.Command+" - "+s.Description))
	}

	return strings.Join(parts, "  |  ")
}
