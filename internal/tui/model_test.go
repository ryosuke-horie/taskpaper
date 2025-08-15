package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	tea "github.com/charmbracelet/bubbletea"
)

func TestNewModel(t *testing.T) {
	// Create a temporary test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "tasks.txt")
	testContent := `P0:
- Test task @due(2025-08-15) @kind(task)`

	err := os.WriteFile(testFile, []byte(testContent), 0600)
	if err != nil {
		t.Fatal(err)
	}

	t.Run("successful initialization", func(t *testing.T) {
		model, err := NewModel(testFile)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}

		if model.tasksPath != testFile {
			t.Errorf("expected tasksPath to be %s, got %s", testFile, model.tasksPath)
		}

		if model.tasksContent != testContent {
			t.Errorf("expected tasksContent to be %q, got %q", testContent, model.tasksContent)
		}

		if model.processing {
			t.Error("expected processing to be false initially")
		}

		// Clean up watcher
		model.watcher.Close()
	})

	t.Run("file not found", func(t *testing.T) {
		nonExistentFile := filepath.Join(tmpDir, "nonexistent.txt")
		_, err := NewModel(nonExistentFile)
		if err == nil {
			t.Error("expected error for non-existent file")
		}
	})
}

func TestHandleSlashCommand(t *testing.T) {
	// Create a temporary test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "tasks.txt")
	err := os.WriteFile(testFile, []byte("test content"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	model, err := NewModel(testFile)
	if err != nil {
		t.Fatal(err)
	}
	defer model.watcher.Close()

	tests := []struct {
		name    string
		input   string
		wantMsg string
	}{
		{
			name:    "exit command",
			input:   "/exit",
			wantMsg: "quit",
		},
		{
			name:    "reset command",
			input:   "/reset",
			wantMsg: "reload",
		},
		{
			name:    "unknown command",
			input:   "/unknown",
			wantMsg: "Unknown command: /unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cmd := model.handleSlashCommand(tt.input)
			if cmd == nil {
				t.Fatal("expected command to be non-nil")
			}

			// Execute the command to get the message
			msg := cmd()

			switch tt.input {
			case "/exit":
				if _, ok := msg.(tea.QuitMsg); !ok {
					t.Errorf("expected QuitMsg for /exit")
				}
			case "/reset":
				if status, ok := msg.(statusMsg); ok {
					if !strings.Contains(string(status), "再読み込み") {
						t.Errorf("expected reload message, got %s", status)
					}
				} else {
					t.Errorf("expected statusMsg for /reset")
				}
			default:
				if status, ok := msg.(statusMsg); ok {
					if string(status) != tt.wantMsg {
						t.Errorf("expected %q, got %q", tt.wantMsg, status)
					}
				} else {
					t.Errorf("expected statusMsg for unknown command")
				}
			}
		})
	}
}

func TestWindowSizeHandling(t *testing.T) {
	// Create a temporary test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "tasks.txt")
	err := os.WriteFile(testFile, []byte("test"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	model, err := NewModel(testFile)
	if err != nil {
		t.Fatal(err)
	}
	defer model.watcher.Close()

	tests := []struct {
		name          string
		width         int
		height        int
		wantMaxHeight int
	}{
		{
			name:          "normal size",
			width:         80,
			height:        30,
			wantMaxHeight: 24, // Height 30 - 6 = 24
		},
		{
			name:          "small window",
			width:         40,
			height:        10,
			wantMaxHeight: 5, // Minimum height
		},
		{
			name:          "large window",
			width:         120,
			height:        50,
			wantMaxHeight: 25, // Capped at 25
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			msg := tea.WindowSizeMsg{
				Width:  tt.width,
				Height: tt.height,
			}

			updatedModel, _ := model.Update(msg)
			m := updatedModel.(Model)

			if m.width != tt.width {
				t.Errorf("expected width %d, got %d", tt.width, m.width)
			}

			if m.height != tt.height {
				t.Errorf("expected height %d, got %d", tt.height, m.height)
			}

			// Check viewport height is within expected bounds
			if m.viewport.Height > tt.wantMaxHeight {
				t.Errorf("viewport height %d exceeds max %d", m.viewport.Height, tt.wantMaxHeight)
			}

			if m.viewport.Height < 5 && tt.height > 13 {
				t.Errorf("viewport height %d is less than minimum 5", m.viewport.Height)
			}
		})
	}
}

func TestStatusMessages(t *testing.T) {
	// Create a temporary test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "tasks.txt")
	err := os.WriteFile(testFile, []byte("test"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	model, err := NewModel(testFile)
	if err != nil {
		t.Fatal(err)
	}
	defer model.watcher.Close()

	tests := []struct {
		name           string
		msg            tea.Msg
		wantStatus     string
		wantProcessing bool
	}{
		{
			name:           "claude response success",
			msg:            claudeResponseMsg{err: nil},
			wantStatus:     "タスクを更新しました",
			wantProcessing: false,
		},
		{
			name:           "claude response error",
			msg:            claudeResponseMsg{err: os.ErrNotExist},
			wantStatus:     "Error:",
			wantProcessing: false,
		},
		{
			name:           "status message",
			msg:            statusMsg("カスタムメッセージ"),
			wantStatus:     "カスタムメッセージ",
			wantProcessing: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Reset model state for each test
			model.processing = false
			model.statusMessage = ""

			// Set processing to true initially for claude response tests
			if _, ok := tt.msg.(claudeResponseMsg); ok {
				model.processing = true
			}

			updatedModel, _ := model.Update(tt.msg)
			m := updatedModel.(Model)

			if !strings.Contains(m.statusMessage, tt.wantStatus) {
				t.Errorf("expected status to contain %q, got %q", tt.wantStatus, m.statusMessage)
			}

			if m.processing != tt.wantProcessing {
				t.Errorf("expected processing to be %v, got %v", tt.wantProcessing, m.processing)
			}
		})
	}
}

func TestViewGeneration(t *testing.T) {
	// Create a temporary test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "tasks.txt")
	err := os.WriteFile(testFile, []byte("test content"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	model, err := NewModel(testFile)
	if err != nil {
		t.Fatal(err)
	}
	defer model.watcher.Close()

	t.Run("initial view without size", func(t *testing.T) {
		view := model.View()
		if view != "Initializing..." {
			t.Errorf("expected 'Initializing...', got %q", view)
		}
	})

	t.Run("view after size update", func(t *testing.T) {
		// Set window size
		model.width = 80
		model.height = 30
		model.viewport.Width = 76
		model.viewport.Height = 24

		view := model.View()
		if view == "Initializing..." {
			t.Error("expected proper view after size update")
		}

		// Check that view contains expected elements
		if !strings.Contains(view, "test content") {
			t.Error("expected view to contain task content")
		}
	})

	t.Run("view during processing", func(t *testing.T) {
		model.width = 80
		model.height = 30
		model.processing = true

		view := model.View()
		if !strings.Contains(view, "処理中") && !strings.Contains(view, "Claude") {
			t.Error("expected view to show processing status")
		}
	})

	t.Run("view with status message", func(t *testing.T) {
		model.width = 80
		model.height = 30
		model.processing = false
		model.statusMessage = "テストステータス"

		view := model.View()
		if !strings.Contains(view, "テストステータス") {
			t.Error("expected view to show status message")
		}
	})
}

func TestKeyboardInput(t *testing.T) {
	// Create a temporary test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "tasks.txt")
	err := os.WriteFile(testFile, []byte("test"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	model, err := NewModel(testFile)
	if err != nil {
		t.Fatal(err)
	}
	defer model.watcher.Close()

	t.Run("quit on Ctrl+C", func(t *testing.T) {
		msg := tea.KeyMsg{Type: tea.KeyCtrlC}
		_, cmd := model.Update(msg)

		// Should return a quit command
		if cmd == nil {
			t.Error("expected quit command for Ctrl+C")
		}
	})

	t.Run("quit on Esc", func(t *testing.T) {
		msg := tea.KeyMsg{Type: tea.KeyEsc}
		_, cmd := model.Update(msg)

		// Should return a quit command
		if cmd == nil {
			t.Error("expected quit command for Esc")
		}
	})

	t.Run("ignore input during processing", func(t *testing.T) {
		model.processing = true
		msg := tea.KeyMsg{Type: tea.KeyEnter}
		updatedModel, cmd := model.Update(msg)

		// Should return nil command when processing
		if cmd != nil {
			t.Error("expected no command during processing")
		}

		// Processing state should remain
		m := updatedModel.(Model)
		if !m.processing {
			t.Error("expected processing to remain true")
		}
	})
}

func TestSlashCommandSuggestions(t *testing.T) {
	// Create a temporary test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "tasks.txt")
	err := os.WriteFile(testFile, []byte("test"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	model, err := NewModel(testFile)
	if err != nil {
		t.Fatal(err)
	}
	defer model.watcher.Close()

	//nolint:govet // fieldalignment warning is intentionally ignored for test readability
	tests := []struct {
		name            string
		input           string
		wantSuggestions bool
		wantContains    []string
	}{
		{
			name:            "slash only",
			input:           "/",
			wantSuggestions: true,
			wantContains:    []string{"/exit", "/reset"},
		},
		{
			name:            "partial /e",
			input:           "/e",
			wantSuggestions: true,
			wantContains:    []string{"/exit"},
		},
		{
			name:            "partial /r",
			input:           "/r",
			wantSuggestions: true,
			wantContains:    []string{"/reset"},
		},
		{
			name:            "no slash",
			input:           "normal text",
			wantSuggestions: false,
			wantContains:    nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			suggestions := model.getSlashCommandSuggestions(tt.input)

			if tt.wantSuggestions && suggestions == "" {
				t.Error("expected suggestions but got none")
			}

			if !tt.wantSuggestions && suggestions != "" {
				t.Errorf("expected no suggestions but got: %s", suggestions)
			}

			for _, want := range tt.wantContains {
				if !strings.Contains(suggestions, want) {
					t.Errorf("expected suggestions to contain %q, got: %s", want, suggestions)
				}
			}
		})
	}
}

func TestMultilineInput(t *testing.T) {
	// Create a temporary test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "tasks.txt")
	err := os.WriteFile(testFile, []byte("test"), 0600)
	if err != nil {
		t.Fatal(err)
	}

	model, err := NewModel(testFile)
	if err != nil {
		t.Fatal(err)
	}
	defer model.watcher.Close()

	t.Run("initial textarea height", func(t *testing.T) {
		// Initial height should be MinTextareaHeight
		if model.textarea.Height() != MinTextareaHeight {
			t.Errorf("expected initial textarea height to be %d, got %d", MinTextareaHeight, model.textarea.Height())
		}
	})

	t.Run("textarea placeholder includes Shift+Enter hint", func(t *testing.T) {
		placeholder := model.textarea.Placeholder
		if !strings.Contains(placeholder, "Shift+Enter") {
			t.Errorf("expected placeholder to mention Shift+Enter, got: %s", placeholder)
		}
	})

	t.Run("textarea handles multiline internally", func(t *testing.T) {
		// Set some multiline text in textarea
		multilineText := "Line 1\nLine 2\nLine 3"
		model.textarea.SetValue(multilineText)

		// Check that textarea can hold multiline content
		if model.textarea.Value() != multilineText {
			t.Errorf("expected textarea to hold multiline text, got: %s", model.textarea.Value())
		}

		// textarea component handles Shift+Enter internally
		// We just verify it can store multiline content
	})

	t.Run("regular Enter triggers submit", func(t *testing.T) {
		model.textarea.SetValue("test command")
		model.processing = false

		// Simulate regular Enter keypress
		msg := tea.KeyMsg{
			Type: tea.KeyEnter,
		}

		updatedModel, _ := model.Update(msg)
		m := updatedModel.(Model)

		// Should have processing flag set
		if !m.processing {
			t.Error("expected regular Enter to trigger submission")
		}

		// Textarea should be reset
		if m.textarea.Value() != "" {
			t.Errorf("expected textarea to be reset after submission, got: %s", m.textarea.Value())
		}
	})

	t.Run("dynamic height adjustment", func(t *testing.T) {
		model.width = 80
		model.height = 30

		// Test height increases with newlines
		tests := []struct {
			name       string
			input      string
			wantHeight int
		}{
			{
				name:       "single line",
				input:      "single line text",
				wantHeight: MinTextareaHeight,
			},
			{
				name:       "two lines",
				input:      "line 1\nline 2",
				wantHeight: MinTextareaHeight,
			},
			{
				name:       "three lines",
				input:      "line 1\nline 2\nline 3",
				wantHeight: MinTextareaHeight,
			},
			{
				name:       "four lines",
				input:      "line 1\nline 2\nline 3\nline 4",
				wantHeight: 4,
			},
			{
				name:       "five lines",
				input:      "line 1\nline 2\nline 3\nline 4\nline 5",
				wantHeight: MaxTextareaHeight,
			},
			{
				name:       "six lines (should cap at max)",
				input:      "line 1\nline 2\nline 3\nline 4\nline 5\nline 6",
				wantHeight: MaxTextareaHeight,
			},
		}

		for _, tt := range tests {
			t.Run(tt.name, func(t *testing.T) {
				model.textarea.SetValue(tt.input)

				// Trigger update to recalculate height
				updatedModel, _ := model.Update(tea.KeyMsg{Type: tea.KeyUp})
				m := updatedModel.(Model)

				if m.textarea.Height() != tt.wantHeight {
					t.Errorf("expected textarea height %d for %s, got %d",
						tt.wantHeight, tt.name, m.textarea.Height())
				}
			})
		}
	})
}
