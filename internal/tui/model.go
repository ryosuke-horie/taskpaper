package tui

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
	"unicode"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textarea"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/fsnotify/fsnotify"
)

// Layout constants
const (
	MinTextareaHeight = 3
	MaxTextareaHeight = 5
	MinViewportHeight = 5
	MaxViewportHeight = 25
	LayoutPadding     = 5
	BorderPadding     = 2
	WidthPadding      = 4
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
	editMode        bool           // true: direct edit mode (default), false: AI assistant mode
	hasChanges      bool           // tracks unsaved changes
	lastSaved       string         // last saved content for comparison
	selection       SelectionState // Text selection state
	cursorPos       int            // Current cursor position in text
	commandInput    CommandInput   // Command input field
	savedCursorPos  int            // Saved cursor position when entering command mode
}

func NewModel(tasksPath string) (*Model, error) {
	content, err := os.ReadFile(tasksPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read tasks.txt: %w", err)
	}

	ta := textarea.New()
	ta.Placeholder = "tasks.txtを直接編集... (Ctrl+S/Cmd+S: 保存, Ctrl+C: 終了)"
	ta.CharLimit = 0 // No limit for direct editing
	ta.ShowLineNumbers = true
	ta.SetWidth(80)
	ta.SetHeight(25)             // Use most of the screen for editing
	ta.SetValue(string(content)) // Load the entire file content
	ta.Focus()

	vp := viewport.New(80, 25)
	vp.SetContent(string(content)) // Keep viewport for potential future use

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
		editMode:        true, // Default to edit mode
		hasChanges:      false,
		lastSaved:       string(content),
		selection:       SelectionState{},
		cursorPos:       0,
		commandInput:    NewCommandInput(),
		savedCursorPos:  0,
	}, nil
}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		textarea.Blink,
		m.watchFile(),
	)
}

// calculateOptimalLayout calculates the optimal heights for textarea and viewport
func (m *Model) calculateOptimalLayout() (textareaHeight, viewportHeight int) {
	lines := strings.Count(m.textarea.Value(), "\n") + 1
	textareaHeight = max(MinTextareaHeight, min(MaxTextareaHeight, lines))
	viewportHeight = max(MinViewportHeight, min(MaxViewportHeight, m.height-textareaHeight-LayoutPadding))
	return
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height

		if m.editMode {
			// In edit mode, use almost full screen for editor
			m.textarea.SetWidth(m.width - WidthPadding)
			m.textarea.SetHeight(m.height - 4) // Leave space for status bar and borders
		} else {
			// Calculate optimal layout using common function
			textareaHeight, viewportHeight := m.calculateOptimalLayout()

			m.viewport.Width = m.width - WidthPadding
			m.viewport.Height = viewportHeight
			m.textarea.SetWidth(m.width - WidthPadding)
			m.textarea.SetHeight(textareaHeight)
		}

	case tea.KeyMsg:
		if m.processing {
			return m, nil
		}

		// Handle command mode
		if m.commandInput.IsActive() {
			switch msg.Type {
			case tea.KeyEnter:
				// Execute command
				commandValue := m.commandInput.Value()
				if commandValue != "" {
					cmds = append(cmds, m.handleSlashCommand("/"+commandValue))
				}
				m.commandInput.Deactivate()
				m.textarea.Focus()
				// Restore cursor position
				m.cursorPos = m.savedCursorPos
				return m, tea.Batch(cmds...)

			case tea.KeyEsc:
				// Cancel command mode
				m.commandInput.Deactivate()
				m.textarea.Focus()
				// Restore cursor position
				m.cursorPos = m.savedCursorPos
				m.statusMessage = "コマンドモードをキャンセルしました"
				return m, nil

			default:
				// Update command input
				cmd := m.commandInput.Update(msg)
				cmds = append(cmds, cmd)
				return m, tea.Batch(cmds...)
			}
		}

		// Handle Shift+Arrow keys for selection (if supported by terminal)
		if m.editMode && strings.HasPrefix(msg.String(), "shift+") {
			return m.handleShiftArrowSelection(msg)
		}

		// Clear selection on normal navigation (without Shift)
		if m.editMode && !strings.HasPrefix(msg.String(), "shift+") &&
			(msg.Type == tea.KeyLeft || msg.Type == tea.KeyRight ||
				msg.Type == tea.KeyUp || msg.Type == tea.KeyDown) {
			if m.selection.HasSelection() {
				m.selection.Clear()
			}
		}

		// Also check for Command+S (which might be sent as a different key sequence on macOS)
		// Some terminal emulators might send Command+S as Ctrl+S or as a special sequence
		if m.editMode && (msg.Type == tea.KeyCtrlS ||
			(msg.String() == "ctrl+s") ||
			(msg.String() == "cmd+s") ||
			(msg.String() == "\x13")) { // \x13 is Ctrl+S ASCII code
			cmds = append(cmds, m.saveFile())
			return m, tea.Batch(cmds...)
		}

		switch msg.Type {
		case tea.KeyCtrlC:
			// If text is selected, copy it; otherwise quit
			if m.selection.HasSelection() {
				err := m.selection.CopyToClipboard(m.textarea.Value())
				if err != nil {
					m.statusMessage = "コピーに失敗しました"
				} else {
					selectedText := m.selection.GetSelectedText(m.textarea.Value())
					m.statusMessage = fmt.Sprintf("%d文字をコピーしました", len(selectedText))
					m.selection.Clear()
				}
				return m, nil
			}
			m.watcher.Close()
			return m, tea.Quit

		case tea.KeyCtrlA:
			// Select all text
			if m.editMode {
				m.selection.SelectAll(m.textarea.Value())
				m.statusMessage = "全テキストを選択しました"
			}
			return m, nil

		case tea.KeyCtrlV:
			// Paste from clipboard
			if m.editMode {
				clipboardText, err := PasteFromClipboard()
				if err != nil {
					m.statusMessage = "貼り付けに失敗しました"
				} else if clipboardText != "" {
					// Insert at current position or replace selection
					currentValue := m.textarea.Value()
					if m.selection.HasSelection() {
						// Replace selection with clipboard content
						start := min(m.selection.Start, m.selection.End)
						end := max(m.selection.Start, m.selection.End)
						newValue := currentValue[:start] + clipboardText + currentValue[end:]
						m.textarea.SetValue(newValue)
						m.cursorPos = start + len(clipboardText)
						m.selection.Clear()
					} else {
						// Insert at cursor position
						newValue := currentValue[:m.cursorPos] + clipboardText + currentValue[m.cursorPos:]
						m.textarea.SetValue(newValue)
						m.cursorPos += len(clipboardText)
					}
					m.hasChanges = true
					m.statusMessage = fmt.Sprintf("%d文字を貼り付けました", len(clipboardText))
				}
			}
			return m, nil

		case tea.KeyEsc:
			// In edit mode, Esc does nothing
			// In AI mode, Esc could cancel the current input
			if !m.editMode {
				m.watcher.Close()
				return m, tea.Quit
			}

		case tea.KeyEnter:
			if m.editMode {
				// In edit mode, let textarea handle Enter for normal editing
				// Slash commands are not needed in edit mode since we have Ctrl+S for save
				// and /ai commands can be entered in AI assistant mode
			} else {
				// AI assistant mode (not implemented yet)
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
		}

	case fileChangedMsg:
		content, err := os.ReadFile(m.tasksPath)
		if err != nil {
			m.err = err
			m.statusMessage = fmt.Sprintf("Error reading file: %v", err)
		} else {
			m.tasksContent = string(content)
			if m.editMode {
				// In edit mode, notify about external changes but don't overwrite
				if m.hasChanges {
					m.statusMessage = "外部でファイルが変更されました。/reload で再読み込みできます"
				} else {
					// Auto-reload if no local changes
					m.textarea.SetValue(m.tasksContent)
					m.lastSaved = m.tasksContent
					m.statusMessage = "ファイルが外部で更新されたため再読み込みしました"
				}
			} else {
				m.viewport.SetContent(m.tasksContent)
				m.statusMessage = "ファイルが更新されました"
			}
		}
		return m, m.watchFile()

	case claudeResponseMsg:
		m.processing = false
		if msg.err != nil {
			m.statusMessage = fmt.Sprintf("Error: %v", msg.err)
		} else {
			if m.editMode {
				m.statusMessage = "タスクをAIで更新しました（保存してください）"
			} else {
				m.statusMessage = "タスクを更新しました"
			}
		}

	case gitResponseMsg:
		m.processing = false
		if msg.err != nil {
			m.statusMessage = fmt.Sprintf("Git Error: %v", msg.err)
		} else {
			m.statusMessage = "✓ Git操作が完了しました (add/commit/push)"
		}

	case spinner.TickMsg:
		if m.processing {
			var cmd tea.Cmd
			m.spinner, cmd = m.spinner.Update(msg)
			return m, cmd
		}

	case statusMsg:
		m.statusMessage = string(msg)

	case clearStatusMsg:
		m.statusMessage = ""

	case resetCommandMsg:
		content, err := os.ReadFile(m.tasksPath)
		if err != nil {
			m.statusMessage = fmt.Sprintf("Error reloading: %v", err)
		} else {
			m.tasksContent = string(content)
			if m.editMode {
				m.textarea.SetValue(m.tasksContent)
				m.hasChanges = false
				m.lastSaved = m.tasksContent
			} else {
				m.viewport.SetContent(m.tasksContent)
			}
			m.statusMessage = "ファイルを再読み込みしました"
		}

	case gitCommandMsg:
		m.processing = true
		return m, tea.Batch(m.executeGitCommands(), m.spinner.Tick)
	}

	// Update textarea
	var cmd tea.Cmd
	oldValue := m.textarea.Value()
	m.textarea, cmd = m.textarea.Update(msg)
	cmds = append(cmds, cmd)

	// Check if user typed "/" at the beginning of a line in edit mode
	if m.editMode && !m.commandInput.IsActive() {
		newValue := m.textarea.Value()
		if m.shouldActivateCommandMode(oldValue, newValue) {
			// Remove the "/" and activate command mode
			m.textarea.SetValue(oldValue) // Revert to previous value without the "/"
			m.commandInput.Activate()
			m.textarea.Blur()
			m.statusMessage = "コマンドモード: コマンドを入力してください"
		}
	}

	// Check if content has changed
	if m.editMode && oldValue != m.textarea.Value() {
		m.hasChanges = m.textarea.Value() != m.lastSaved
		// Clear selection when content changes through typing
		if m.selection.HasSelection() && !m.processing {
			m.selection.Clear()
		}
	}

	// Only do layout optimization in non-edit mode
	if !m.editMode {
		// Optimize: Only recalculate layout when height needs to change
		lines := strings.Count(m.textarea.Value(), "\n") + 1
		requiredHeight := max(MinTextareaHeight, min(MaxTextareaHeight, lines))
		if m.textarea.Height() != requiredHeight {
			textareaHeight, viewportHeight := m.calculateOptimalLayout()
			m.textarea.SetHeight(textareaHeight)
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
	}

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

	// In edit mode, show full screen editor
	if m.editMode {
		// Full screen editor
		editorHeight := m.height - 3 // Leave space for status bar

		// If command mode is active, reduce editor height to show command input
		if m.commandInput.IsActive() {
			editorHeight -= 3
		}

		// Render with selection if active
		var editorContent string
		if m.selection.HasSelection() {
			// Use custom rendering with selection highlight
			editorContent = m.selection.RenderWithSelection(m.textarea.Value(), true)
		} else {
			editorContent = m.textarea.View()
		}

		editorView := borderStyle.
			Width(m.width - BorderPadding).
			Height(editorHeight).
			Render(editorContent)

		// Command input (if active)
		commandView := ""
		if m.commandInput.IsActive() {
			commandView = m.commandInput.View()

			// Show suggestions
			suggestions := m.commandInput.GetSuggestions()
			if len(suggestions) > 0 {
				suggestionsView := RenderSuggestions(suggestions)
				if suggestionsView != "" {
					commandView = fmt.Sprintf("%s\n%s", commandView, suggestionsView)
				}
			}
		}

		// Status bar
		status := ""
		if m.commandInput.IsActive() {
			status = "コマンドモード | Enter: 実行 | Esc: キャンセル"
		} else if m.processing {
			status = fmt.Sprintf("%s 処理中... Claudeがタスクを更新しています", m.spinner.View())
		} else if m.statusMessage != "" {
			// If there's a custom status message, show it
			status = m.statusMessage
		} else if m.selection.HasSelection() {
			selectedTextLength := len(m.selection.GetSelectedText(m.textarea.Value()))
			status = fmt.Sprintf("選択中: %d文字 | Ctrl+C: コピー | Ctrl+V: 貼り付け", selectedTextLength)
		} else if m.hasChanges {
			status = "編集中 (未保存) | /: コマンド | Ctrl+S/Cmd+S: 保存 | Ctrl+C: 終了"
		} else {
			status = "編集モード | /: コマンド (行頭) | Ctrl+S/Cmd+S: 保存 | Ctrl+C: 終了"
		}
		statusBar := statusStyle.Width(m.width - BorderPadding).Render(status)

		if commandView != "" {
			return fmt.Sprintf("%s\n%s\n%s", editorView, commandView, statusBar)
		}
		return fmt.Sprintf("%s\n%s", editorView, statusBar)
	}

	// Original view mode (kept for potential future use)
	// Tasks display with viewport (scrollable if content is long)
	tasksView := borderStyle.
		Width(m.width - BorderPadding).
		Height(m.viewport.Height + BorderPadding).
		Render(m.viewport.View())

	// Input area with dynamic height
	inputHeight := m.textarea.Height() + BorderPadding
	inputView := borderStyle.
		Width(m.width - BorderPadding).
		Height(inputHeight).
		Render(m.textarea.View())

	// Suggestions
	suggestionsView := ""
	if m.showSuggestions {
		suggestionStyle := lipgloss.NewStyle().
			Foreground(lipgloss.Color("243")).
			Italic(true).
			PaddingLeft(BorderPadding)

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
	statusBar := statusStyle.Width(m.width - BorderPadding).Render(status)

	if suggestionsView != "" {
		return fmt.Sprintf("%s\n%s\n%s\n%s", tasksView, inputView, suggestionsView, statusBar)
	}
	return fmt.Sprintf("%s\n%s\n%s", tasksView, inputView, statusBar)
}

type fileChangedMsg struct{}
type claudeResponseMsg struct{ err error }
type statusMsg string
type resetCommandMsg struct{}
type gitCommandMsg struct{}
type gitResponseMsg struct{ err error }
type clearStatusMsg struct{}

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
	cmd := strings.ToLower(strings.TrimSpace(input))

	switch {
	case cmd == "/exit":
		// Check for unsaved changes
		if m.editMode && m.hasChanges {
			return func() tea.Msg {
				return statusMsg("未保存の変更があります。保存してから終了してください (Ctrl+S)")
			}
		}
		m.watcher.Close()
		return tea.Quit

	case cmd == "/save":
		if m.editMode {
			return m.saveFile()
		}
		return func() tea.Msg {
			return statusMsg("編集モードでのみ使用できます")
		}

	case cmd == "/reload" || cmd == "/reset":
		return func() tea.Msg {
			return resetCommandMsg{}
		}

	case strings.HasPrefix(cmd, "/ai "):
		// Extract the prompt from the command
		prompt := strings.TrimSpace(strings.TrimPrefix(cmd, "/ai"))
		if prompt != "" {
			m.processing = true
			return tea.Batch(m.sendToClaude(prompt), m.spinner.Tick)
		}
		return func() tea.Msg {
			return statusMsg("AIコマンドにはプロンプトが必要です")
		}

	case cmd == "/ai":
		return func() tea.Msg {
			return statusMsg("使用方法: /ai <プロンプト>")
		}

	case cmd == "/git":
		return func() tea.Msg {
			return gitCommandMsg{}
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
		{"/ai <prompt>", "AI支援でタスク更新"},
		{"/save", "ファイルを保存"},
		{"/reload", "ファイルを再読み込み"},
		{"/reset", "ファイルを再読み込み"},
		{"/exit", "TUIモードを終了"},
		{"/git", "Git操作 (add/commit/push)"},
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
		// Validate and sanitize user input
		if len(input) > 1000 {
			return claudeResponseMsg{err: fmt.Errorf("input too long: max 1000 characters")}
		}

		// Comprehensive input sanitization
		input = strings.Map(func(r rune) rune {
			// Allow printable characters, newlines, tabs
			if r == '\n' || r == '\r' || r == '\t' {
				return r
			}
			// Allow printable ASCII and UTF-8 characters
			if (r >= 32 && r < 127) || (r > 127 && unicode.IsPrint(r)) {
				return r
			}
			// Remove all control characters and non-printable characters
			return -1
		}, input)

		// Additional validation: prevent command injection attempts
		if strings.ContainsAny(input, "$`\\") {
			// Escape potentially dangerous characters
			input = strings.ReplaceAll(input, "$", "\\$")
			input = strings.ReplaceAll(input, "`", "\\`")
			input = strings.ReplaceAll(input, "\\", "\\\\")
		}

		// Get current content from textarea if in edit mode
		currentContent := m.tasksContent
		if m.editMode {
			currentContent = m.textarea.Value()
		}

		// Build the prompt for Claude
		prompt := fmt.Sprintf(`以下のtasks.txtファイルを更新してください。
ユーザーからの指示: %s

現在のtasks.txt:
%s

更新後のtasks.txt全体を出力してください。説明は不要です。`, input, currentContent)

		// Execute claude command - check for claude in PATH first
		claudePath, err := exec.LookPath("claude")
		if err != nil {
			return claudeResponseMsg{err: fmt.Errorf("claude command not found in PATH: %w", err)}
		}

		cmd := exec.Command(claudePath, "-p", prompt)
		// Use minimal environment for security
		cmd.Env = []string{
			"PATH=" + os.Getenv("PATH"),
			"HOME=" + os.Getenv("HOME"),
		}
		output, err := cmd.Output()
		if err != nil {
			return claudeResponseMsg{err: fmt.Errorf("claude command failed: %w", err)}
		}

		// Clean the output: remove markdown code block formatting if present
		cleanedOutput := cleanCodeBlockFormatting(string(output))

		// In edit mode, update the textarea instead of directly writing to file
		if m.editMode {
			m.textarea.SetValue(cleanedOutput)
			m.hasChanges = true
			return claudeResponseMsg{err: nil}
		}

		// Write the response to tasks.txt
		if err := os.WriteFile(m.tasksPath, []byte(cleanedOutput), 0600); err != nil {
			return claudeResponseMsg{err: fmt.Errorf("failed to write tasks.txt: %w", err)}
		}

		return claudeResponseMsg{err: nil}
	}
}

// saveFile saves the current textarea content to the file
func (m *Model) saveFile() tea.Cmd {
	return func() tea.Msg {
		content := m.textarea.Value()

		// Create a temporary file first to ensure atomic write
		tmpFile := m.tasksPath + ".tmp"
		if err := os.WriteFile(tmpFile, []byte(content), 0600); err != nil {
			// Check for specific error types to provide better feedback
			if os.IsPermission(err) {
				return statusMsg("保存失敗: ファイルへの書き込み権限がありません")
			}
			if os.IsNotExist(err) {
				return statusMsg("保存失敗: ディレクトリが存在しません")
			}
			// Check if disk is full (heuristic based on error message)
			if strings.Contains(err.Error(), "no space") || strings.Contains(err.Error(), "disk full") {
				return statusMsg("保存失敗: ディスク容量が不足しています")
			}
			return statusMsg(fmt.Sprintf("保存失敗: %v", err))
		}

		// Rename temporary file to actual file (atomic operation)
		if err := os.Rename(tmpFile, m.tasksPath); err != nil {
			// Try to clean up temporary file
			os.Remove(tmpFile)
			return statusMsg(fmt.Sprintf("保存失敗: %v", err))
		}

		m.lastSaved = content
		m.hasChanges = false
		return tea.Batch(
			func() tea.Msg { return statusMsg("ファイルを保存しました") },
			tea.Tick(5*time.Second, func(time.Time) tea.Msg { return clearStatusMsg{} }),
		)
	}
}

func (m *Model) checkGitBranch() (string, error) {
	branchCmd := exec.Command("git", "branch", "--show-current")
	branchOutput, err := branchCmd.Output()
	if err != nil {
		return "", fmt.Errorf("failed to get current branch: %w", err)
	}

	currentBranch := strings.TrimSpace(string(branchOutput))
	if currentBranch != "main" {
		return currentBranch, fmt.Errorf("mainブランチでのみ実行可能です (現在: %s)", currentBranch)
	}

	return currentBranch, nil
}

func (m *Model) checkGitStatus() error {
	statusCmd := exec.Command("git", "status", "--porcelain", "tasks.txt")
	statusOutput, err := statusCmd.Output()
	if err != nil {
		return fmt.Errorf("git status failed: %w", err)
	}

	if len(strings.TrimSpace(string(statusOutput))) == 0 {
		return fmt.Errorf("コミットする変更がありません")
	}

	return nil
}

func (m *Model) executeGitAdd() error {
	addCmd := exec.Command("git", "add", "tasks.txt")
	if err := addCmd.Run(); err != nil {
		return fmt.Errorf("git add failed: %w", err)
	}
	return nil
}

func (m *Model) executeGitCommit() error {
	commitMsg := "feat: Update task priorities via TUI /git command"
	commitCmd := exec.Command("git", "commit", "-m", commitMsg)
	commitOutput, err := commitCmd.CombinedOutput()
	if err != nil {
		// Check if it's because there's nothing to commit (shouldn't happen after status check)
		if strings.Contains(string(commitOutput), "nothing to commit") {
			return fmt.Errorf("コミットする変更がありません")
		}
		return fmt.Errorf("git commit failed: %w", err)
	}
	return nil
}

func (m *Model) executeGitPush() error {
	pushCmd := exec.Command("git", "push")
	if err := pushCmd.Run(); err != nil {
		return fmt.Errorf("git push failed: %w", err)
	}
	return nil
}

func (m *Model) executeGitCommands() tea.Cmd {
	return func() tea.Msg {
		// Check current branch
		if _, err := m.checkGitBranch(); err != nil {
			return gitResponseMsg{err: err}
		}

		// Check if there are changes to commit
		if err := m.checkGitStatus(); err != nil {
			return gitResponseMsg{err: err}
		}

		// Execute git add
		if err := m.executeGitAdd(); err != nil {
			return gitResponseMsg{err: err}
		}

		// Execute git commit
		if err := m.executeGitCommit(); err != nil {
			return gitResponseMsg{err: err}
		}

		// Execute git push
		if err := m.executeGitPush(); err != nil {
			return gitResponseMsg{err: err}
		}

		// Success
		return gitResponseMsg{err: nil}
	}
}

// handleShiftArrowSelection handles text selection with Shift+Arrow keys
func (m *Model) handleShiftArrowSelection(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	content := m.textarea.Value()
	oldCursorPos := m.cursorPos

	switch msg.Type {
	case tea.KeyLeft:
		if m.cursorPos > 0 {
			m.cursorPos--
			m.updateSelection(oldCursorPos)
		}
		return m, nil

	case tea.KeyRight:
		if m.cursorPos < len(content) {
			m.cursorPos++
			m.updateSelection(oldCursorPos)
		}
		return m, nil

	case tea.KeyUp, tea.KeyDown:
		newPos := m.calculateLineNavigation(content, msg.Type == tea.KeyUp)
		if newPos != m.cursorPos {
			m.cursorPos = newPos
			m.updateSelection(oldCursorPos)
		}
		return m, nil
	}

	return m, nil
}

// updateSelection updates the selection state based on cursor movement
func (m *Model) updateSelection(oldCursorPos int) {
	if !m.selection.Active {
		m.selection.Start = oldCursorPos
		m.selection.End = m.cursorPos
		m.selection.Active = true
	} else {
		m.selection.End = m.cursorPos
	}
}

// calculateLineNavigation calculates the new cursor position for line navigation
// shouldActivateCommandMode checks if command mode should be activated
func (m *Model) shouldActivateCommandMode(oldValue, newValue string) bool {
	// Check if a new character was added
	if len(newValue) <= len(oldValue) {
		return false
	}

	// Check if the last change was adding "/" at the beginning of a line
	// Simple approach: check if new content has a line starting with "/" that wasn't there before
	oldLines := strings.Split(oldValue, "\n")
	newLines := strings.Split(newValue, "\n")

	// Find the changed line
	for i := 0; i < len(newLines); i++ {
		if i >= len(oldLines) {
			// New line added
			if len(newLines[i]) == 1 && newLines[i] == "/" {
				return true
			}
		} else if oldLines[i] != newLines[i] {
			// Line changed - check if it's now just "/"
			if len(oldLines[i]) == 0 && len(newLines[i]) == 1 && newLines[i] == "/" {
				return true
			}
		}
	}

	return false
}

// cleanCodeBlockFormatting removes markdown code block formatting from the input string
// It handles both ```language and ``` style blocks
func cleanCodeBlockFormatting(input string) string {
	lines := strings.Split(input, "\n")
	var cleanedLines []string
	inCodeBlock := false

	for _, line := range lines {
		trimmedLine := strings.TrimSpace(line)

		// Check if this line starts or ends a code block
		if strings.HasPrefix(trimmedLine, "```") {
			inCodeBlock = !inCodeBlock
			// Skip lines that are just code block markers
			if trimmedLine == "```" || strings.HasPrefix(trimmedLine, "```text") || strings.HasPrefix(trimmedLine, "```taskpaper") {
				continue
			}
		} else {
			// Include all other lines
			cleanedLines = append(cleanedLines, line)
		}
	}

	result := strings.Join(cleanedLines, "\n")
	// Remove any leading/trailing whitespace that may have been introduced
	result = strings.TrimSpace(result)
	return result
}

func (m *Model) calculateLineNavigation(content string, moveUp bool) int {
	lines := strings.Split(content, "\n")
	currentLine := 0
	posInLine := 0
	tempPos := 0

	// Find current line and position
	for i, line := range lines {
		if tempPos+len(line) >= m.cursorPos {
			currentLine = i
			posInLine = m.cursorPos - tempPos
			break
		}
		tempPos += len(line) + 1 // +1 for newline
	}

	if moveUp && currentLine > 0 {
		// Move to previous line
		currentLine--
		prevLineLen := len(lines[currentLine])
		if posInLine > prevLineLen {
			posInLine = prevLineLen
		}
	} else if !moveUp && currentLine < len(lines)-1 {
		// Move to next line
		currentLine++
		nextLineLen := len(lines[currentLine])
		if posInLine > nextLineLen {
			posInLine = nextLineLen
		}
	} else {
		return m.cursorPos // No movement
	}

	// Calculate new cursor position
	newPos := 0
	for i := 0; i < currentLine; i++ {
		newPos += len(lines[i]) + 1
	}
	newPos += posInLine

	return newPos
}
