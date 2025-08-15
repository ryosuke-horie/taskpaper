package tui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/fsnotify/fsnotify"
)

//nolint:govet // fieldalignment警告は意図的に無視
type Model struct {
	viewport        viewport.Model
	textarea        textarea.Model
	spinner         spinner.Model
	watcher         *fsnotify.Watcher
	err             error
	tasksPath       string
	tasksContent    string
	statusMessage   string
	width           int
	height          int
	processing      bool
	showSuggestions bool
}

func NewModel(tasksPath string) (*Model, error) {
	content, err := os.ReadFile(tasksPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read tasks.txt: %w", err)
	}

	ta := textarea.New()
	ta.Placeholder = "タスクの更新内容を自然言語で入力... (Enter: 送信, Shift+Enter: 改行, /: コマンド)"
	ta.CharLimit = 500
	ta.ShowLineNumbers = false
	ta.SetWidth(80)
	ta.SetHeight(3) // 初期高さを3行に
	ta.Focus()

	vp := viewport.New(80, 25)
	vp.SetContent(string(content))

	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = lipgloss.NewStyle().Foreground(lipgloss.Color("205"))

	watcher, err := fsnotify.NewWatcher()
	if err != nil {
		return nil, fmt.Errorf("failed to create file watcher: %w", err)
	}

	if err := watcher.Add(tasksPath); err != nil {
		return nil, fmt.Errorf("failed to watch tasks.txt: %w", err)
	}

	return &Model{
		viewport:        vp,
		textarea:        ta,
		spinner:         s,
		watcher:         watcher,
		tasksPath:       tasksPath,
		tasksContent:    string(content),
		showSuggestions: false,
	}, nil
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		textarea.Blink,
		m.watchFile(),
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		// Layout: viewport for tasks display, dynamic textarea at bottom
		// Calculate available space for viewport
		textareaLines := strings.Count(m.textarea.Value(), "\n") + 1
		if textareaLines > 5 {
			textareaLines = 5 // Cap at 5 lines
		}
		if textareaLines < 3 {
			textareaLines = 3 // Minimum 3 lines
		}
		viewportHeight := m.height - textareaLines - 5 // Leave space for textarea, status, and borders
		if viewportHeight > 25 {
			viewportHeight = 25 // Cap at 25 lines for better visibility
		}
		if viewportHeight < 5 {
			viewportHeight = 5 // Minimum height
		}

		m.viewport.Width = m.width - 4
		m.viewport.Height = viewportHeight
		m.textarea.SetWidth(m.width - 4)
		m.textarea.SetHeight(textareaLines)

	case tea.KeyMsg:
		if m.processing {
			return m, nil
		}

		switch msg.Type {
		case tea.KeyCtrlC, tea.KeyEsc:
			m.watcher.Close()
			return m, tea.Quit

		case tea.KeyEnter:
			// textarea component handles Shift+Enter internally for newlines
			// Only plain Enter without Alt triggers submission
			if !msg.Alt {
				input := strings.TrimSpace(m.textarea.Value())
				if input != "" {
					if strings.HasPrefix(input, "/") {
						cmds = append(cmds, m.handleSlashCommand(input))
					} else {
						m.processing = true
						cmds = append(cmds, m.sendToClaude(input))
						cmds = append(cmds, m.spinner.Tick)
					}
					m.textarea.Reset()
					m.showSuggestions = false
				}
				return m, tea.Batch(cmds...)
			}
		}

	case fileChangedMsg:
		content, err := os.ReadFile(m.tasksPath)
		if err != nil {
			m.err = err
			m.statusMessage = fmt.Sprintf("Error reading file: %v", err)
		} else {
			m.tasksContent = string(content)
			m.viewport.SetContent(m.tasksContent)
			m.statusMessage = "ファイルが更新されました"
		}
		return m, m.watchFile()

	case claudeResponseMsg:
		m.processing = false
		if msg.err != nil {
			m.statusMessage = fmt.Sprintf("Error: %v", msg.err)
		} else {
			m.statusMessage = "タスクを更新しました"
		}

	case spinner.TickMsg:
		if m.processing {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}

	case statusMsg:
		m.statusMessage = string(msg)
	}

	// Update textarea
	var cmd tea.Cmd
	m.textarea, cmd = m.textarea.Update(msg)
	cmds = append(cmds, cmd)
	
	// Adjust textarea height based on content
	textareaLines := strings.Count(m.textarea.Value(), "\n") + 1
	if textareaLines > 5 {
		textareaLines = 5 // Cap at 5 lines
	}
	if textareaLines < 3 {
		textareaLines = 3 // Minimum 3 lines
	}
	if m.textarea.Height() != textareaLines {
		m.textarea.SetHeight(textareaLines)
		// Recalculate viewport height
		viewportHeight := m.height - textareaLines - 5
		if viewportHeight > 25 {
			viewportHeight = 25
		}
		if viewportHeight < 5 {
			viewportHeight = 5
		}
		m.viewport.Height = viewportHeight
	}

	// Check if we should show suggestions
	currentValue := m.textarea.Value()
	if strings.HasPrefix(currentValue, "/") && len(currentValue) >= 1 {
		m.showSuggestions = true
	} else {
		m.showSuggestions = false
	}

	// Update viewport
	m.viewport, cmd = m.viewport.Update(msg)
	cmds = append(cmds, cmd)

	return m, tea.Batch(cmds...)
}

func (m Model) View() string {
	if m.width == 0 || m.height == 0 {
		return "Initializing..."
	}

	// Styles
	borderStyle := lipgloss.NewStyle().
		BorderStyle(lipgloss.NormalBorder()).
		BorderForeground(lipgloss.Color("240")).
		Padding(0, 1)

	statusStyle := lipgloss.NewStyle().
		Foreground(lipgloss.Color("241"))

	// Tasks display with viewport (scrollable if content is long)
	tasksView := borderStyle.
		Width(m.width - 2).
		Height(m.viewport.Height + 2).
		Render(m.viewport.View())

	// Input area with dynamic height
	inputHeight := m.textarea.Height() + 2 // Add border padding
	inputView := borderStyle.
		Width(m.width - 2).
		Height(inputHeight).
		Render(m.textarea.View())

	// Suggestions
	suggestionsView := ""
	if m.showSuggestions {
		suggestionStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("243")).
			Italic(true).
			PaddingLeft(2)

		currentInput := m.textarea.Value()
		suggestions := m.getSlashCommandSuggestions(currentInput)
		if len(suggestions) > 0 {
			suggestionsView = suggestionStyle.Render(suggestions)
		}
	}

	// Status bar with spinner
	status := m.statusMessage
	if m.processing {
		status = fmt.Sprintf("%s 処理中... Claudeがタスクを更新しています", m.spinner.View())
	}
	statusBar := statusStyle.Width(m.width - 2).Render(status)

	if suggestionsView != "" {
		return fmt.Sprintf("%s\n%s\n%s\n%s", tasksView, inputView, suggestionsView, statusBar)
	}
	return fmt.Sprintf("%s\n%s\n%s", tasksView, inputView, statusBar)
}

type fileChangedMsg struct{}
type claudeResponseMsg struct{ err error }
type statusMsg string

func (m Model) watchFile() tea.Cmd {
	return func() tea.Msg {
		select {
		case event := <-m.watcher.Events:
			if event.Op&fsnotify.Write == fsnotify.Write {
				return fileChangedMsg{}
			}
		case err := <-m.watcher.Errors:
			return statusMsg(fmt.Sprintf("Watch error: %v", err))
		}
		return nil
	}
}

func (m *Model) handleSlashCommand(input string) tea.Cmd {
	switch strings.ToLower(input) {
	case "/exit":
		m.watcher.Close()
		return tea.Quit
	case "/reset":
		return func() tea.Msg {
			content, err := os.ReadFile(m.tasksPath)
			if err != nil {
				return statusMsg(fmt.Sprintf("Error reloading: %v", err))
			}
			m.tasksContent = string(content)
			m.viewport.SetContent(m.tasksContent)
			return statusMsg("ファイルを再読み込みしました")
		}
	default:
		return func() tea.Msg {
			return statusMsg(fmt.Sprintf("Unknown command: %s", input))
		}
	}
}

func (m *Model) getSlashCommandSuggestions(input string) string {
	commands := []struct {
		cmd  string
		desc string
	}{
		{"/exit", "TUIモードを終了"},
		{"/reset", "ファイルを再読み込み"},
	}

	var matches []string
	lowerInput := strings.ToLower(input)

	for _, c := range commands {
		if strings.HasPrefix(c.cmd, lowerInput) {
			matches = append(matches, fmt.Sprintf("%s - %s", c.cmd, c.desc))
		}
	}

	if len(matches) > 0 {
		return strings.Join(matches, "  |  ")
	}
	return ""
}

func (m *Model) sendToClaude(input string) tea.Cmd {
	return func() tea.Msg {
		// Build the prompt for Claude
		prompt := fmt.Sprintf(`以下のtasks.txtファイルを更新してください。
ユーザーからの指示: %s

現在のtasks.txt:
%s

更新後のtasks.txt全体を出力してください。説明は不要です。`, input, m.tasksContent)

		// Execute claude command
		cmd := exec.Command("claude", "-p", prompt)
		output, err := cmd.Output()
		if err != nil {
			return claudeResponseMsg{err: fmt.Errorf("claude command failed: %w", err)}
		}

		// Write the response to tasks.txt
		if err := os.WriteFile(m.tasksPath, output, 0600); err != nil {
			return claudeResponseMsg{err: fmt.Errorf("failed to write tasks.txt: %w", err)}
		}

		return claudeResponseMsg{err: nil}
	}
}
