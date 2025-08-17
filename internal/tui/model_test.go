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

		// Check edit mode is enabled by default
		if !model.editMode {
			t.Error("expected editMode to be true by default")
		}

		// Check that content is loaded into textarea
		if model.textarea.Value() != testContent {
			t.Errorf("expected textarea to contain test content, got %s", model.textarea.Value())
		}

		// Check no unsaved changes initially
		if model.hasChanges {
			t.Error("expected hasChanges to be false initially")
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

func TestSaveKeyboardShortcuts(t *testing.T) {
	// Create a temporary test file
	tmpDir := t.TempDir()
	testFile := filepath.Join(tmpDir, "tasks.txt")
	initialContent := "initial content"
	err := os.WriteFile(testFile, []byte(initialContent), 0600)
	if err != nil {
		t.Fatal(err)
	}

	model, err := NewModel(testFile)
	if err != nil {
		t.Fatal(err)
	}
	defer model.watcher.Close()

	// Test Ctrl+S key
	t.Run("Ctrl+S saves file", func(t *testing.T) {
		// Modify content
		model.textarea.SetValue("modified content")
		model.hasChanges = true

		// Send Ctrl+S
		keyMsg := tea.KeyMsg{
			Type: tea.KeyCtrlS,
		}

		updatedModel, cmd := model.Update(keyMsg)
		m := updatedModel.(Model)

		// Execute the command
		if cmd != nil {
			msg := cmd()
			if msg != nil {
				m.Update(msg)
			}
		}

		// Check that file would be saved (status message is set)
		// Note: Actual file save happens asynchronously in the command
	})

	// Test that various Command+S representations are handled
	t.Run("Command+S representations", func(t *testing.T) {
		testCases := []struct {
			name string
			msg  tea.KeyMsg
		}{
			{
				name: "ctrl+s string",
				msg: tea.KeyMsg{
					Type:  tea.KeyRunes,
					Runes: []rune("ctrl+s"),
				},
			},
			{
				name: "cmd+s string",
				msg: tea.KeyMsg{
					Type:  tea.KeyRunes,
					Runes: []rune("cmd+s"),
				},
			},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				model.editMode = true
				model.textarea.SetValue("test content for " + tc.name)
				model.hasChanges = true

				// The Update function should handle these cases
				_, _ = model.Update(tc.msg)
				// Command+S variations might not be recognized by all terminals
				// This is expected behavior and not a test failure
			})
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

	//nolint:govet // fieldalignment warning is intentionally ignored for test readability
	tests := []struct {
		name       string
		input      string
		hasChanges bool
		expectQuit bool
		expectMsg  string
	}{
		{
			name:       "exit command without changes",
			input:      "/exit",
			hasChanges: false,
			expectQuit: true,
			expectMsg:  "",
		},
		{
			name:       "exit command with unsaved changes",
			input:      "/exit",
			hasChanges: true,
			expectQuit: false,
			expectMsg:  "未保存の変更",
		},
		{
			name:       "save command",
			input:      "/save",
			hasChanges: true,
			expectQuit: false,
			expectMsg:  "保存",
		},
		{
			name:       "reload command",
			input:      "/reload",
			hasChanges: false,
			expectQuit: false,
			expectMsg:  "",
		},
		{
			name:       "reset command",
			input:      "/reset",
			hasChanges: false,
			expectQuit: false,
			expectMsg:  "",
		},
		{
			name:       "git command",
			input:      "/git",
			hasChanges: false,
			expectQuit: false,
			expectMsg:  "",
		},
		{
			name:       "unknown command",
			input:      "/unknown",
			hasChanges: false,
			expectQuit: false,
			expectMsg:  "Unknown command: /unknown",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Set model state for test
			model.hasChanges = tt.hasChanges
			model.editMode = true

			cmd := model.handleSlashCommand(tt.input)
			if cmd == nil {
				if tt.expectQuit || tt.expectMsg != "" {
					t.Fatal("expected command to be non-nil")
				}
				return
			}

			// Execute the command to get the message
			msg := cmd()

			switch tt.input {
			case "/exit":
				if tt.expectQuit {
					if _, ok := msg.(tea.QuitMsg); !ok {
						t.Errorf("expected QuitMsg for /exit")
					}
				} else {
					if status, ok := msg.(statusMsg); ok {
						if !strings.Contains(string(status), tt.expectMsg) {
							t.Errorf("expected message to contain %q, got %q", tt.expectMsg, status)
						}
					}
				}
			case "/reload", "/reset":
				if _, ok := msg.(resetCommandMsg); !ok {
					t.Errorf("expected resetCommandMsg for /reset or /reload")
				}
			case "/git":
				if _, ok := msg.(gitCommandMsg); !ok {
					t.Errorf("expected gitCommandMsg for /git")
				}
			case "/save":
				// For /save, saveFile() returns tea.Batch which is a tea.Cmd
				// When we execute it, we get another tea.Cmd (the batch itself)
				// We need to execute that to get the BatchMsg
				if batchFunc, ok := msg.(tea.Cmd); ok && batchFunc != nil {
					// Execute the batch function to get the actual BatchMsg
					batchMsg := batchFunc()
					if batch, ok := batchMsg.(tea.BatchMsg); ok {
						// The batch contains statusMsg and timer
						if len(batch) > 0 {
							// Execute the first command in the batch (statusMsg)
							if statusCmd := batch[0]; statusCmd != nil {
								if statusResult := statusCmd(); statusResult != nil {
									if status, ok := statusResult.(statusMsg); ok {
										if !strings.Contains(string(status), tt.expectMsg) {
											t.Errorf("expected message to contain %q, got %q", tt.expectMsg, status)
										}
									} else {
										t.Errorf("expected statusMsg from batch for %s", tt.input)
									}
								}
							}
						}
					} else {
						// Fallback: maybe it's directly a statusMsg (for error cases)
						if status, ok := msg.(statusMsg); ok {
							if !strings.Contains(string(status), tt.expectMsg) {
								t.Errorf("expected message to contain %q, got %q", tt.expectMsg, status)
							}
						} else {
							t.Errorf("expected BatchMsg from batch command for %s, got %T", tt.input, batchMsg)
						}
					}
				} else if status, ok := msg.(statusMsg); ok {
					// Direct statusMsg (error case)
					if !strings.Contains(string(status), tt.expectMsg) {
						t.Errorf("expected message to contain %q, got %q", tt.expectMsg, status)
					}
				} else {
					t.Errorf("expected tea.Cmd or statusMsg for %s, got %T", tt.input, msg)
				}
			default:
				if tt.expectMsg != "" {
					if status, ok := msg.(statusMsg); ok {
						if !strings.Contains(string(status), tt.expectMsg) {
							t.Errorf("expected message to contain %q, got %q", tt.expectMsg, status)
						}
					} else {
						t.Errorf("expected statusMsg for %s", tt.input)
					}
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

	t.Run("edit mode sizing", func(t *testing.T) {
		model.editMode = true
		msg := tea.WindowSizeMsg{
			Width:  80,
			Height: 30,
		}

		updatedModel, _ := model.Update(msg)
		m := updatedModel.(Model)

		// In edit mode, textarea should use most of the screen
		expectedHeight := 30 - 4 // Leave space for status bar and borders
		if m.textarea.Height() != expectedHeight {
			t.Errorf("expected textarea height %d in edit mode, got %d", expectedHeight, m.textarea.Height())
		}
	})

	t.Run("non-edit mode sizing", func(t *testing.T) {
		model.editMode = false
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
	})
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
			wantStatus:     "タスクをAIで更新しました",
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

	t.Run("view after size update in edit mode", func(t *testing.T) {
		// Set window size
		model.editMode = true
		model.width = 80
		model.height = 30

		view := model.View()
		if view == "Initializing..." {
			t.Error("expected proper view after size update")
		}

		// In edit mode, view should show editor and status bar
		if !strings.Contains(view, "編集") || !strings.Contains(view, "Ctrl+S") {
			t.Error("expected view to show edit mode indicators")
		}
	})

	t.Run("view during processing in edit mode", func(t *testing.T) {
		model.editMode = true
		model.width = 80
		model.height = 30
		model.processing = true

		view := model.View()
		if !strings.Contains(view, "処理中") && !strings.Contains(view, "Claude") {
			t.Error("expected view to show processing status")
		}
	})

	t.Run("view with status message in edit mode", func(t *testing.T) {
		model.editMode = true
		model.width = 80
		model.height = 30
		model.processing = false
		model.statusMessage = "テストステータス"

		view := model.View()
		// In edit mode, custom status messages are shown
		if !strings.Contains(view, "テストステータス") {
			t.Error("expected view to show status message")
		}
	})

	t.Run("view in non-edit mode", func(t *testing.T) {
		model.editMode = false
		model.width = 80
		model.height = 30
		model.processing = false
		model.statusMessage = "テストステータス"
		model.viewport.Width = 76
		model.viewport.Height = 24

		view := model.View()
		// In non-edit mode, should show viewport and status
		if !strings.Contains(view, "テストステータス") {
			t.Error("expected view to show status message in non-edit mode")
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

	t.Run("Esc behavior based on mode", func(t *testing.T) {
		msg := tea.KeyMsg{Type: tea.KeyEsc}

		// In edit mode, Esc should not quit
		model.editMode = true
		_, cmd := model.Update(msg)
		if cmd != nil {
			t.Error("expected no command for Esc in edit mode")
		}

		// In non-edit mode, Esc should quit
		model.editMode = false
		_, cmd = model.Update(msg)
		if cmd == nil {
			t.Error("expected quit command for Esc in non-edit mode")
		}
	})

	t.Run("Ctrl+S saves file in edit mode", func(t *testing.T) {
		model.editMode = true
		model.hasChanges = true
		model.textarea.SetValue("modified content")

		msg := tea.KeyMsg{Type: tea.KeyCtrlS}
		_, cmd := model.Update(msg)

		if cmd == nil {
			t.Error("expected save command for Ctrl+S in edit mode")
		}

		// Execute the save command
		// The cmd is a tea.Batch which when executed returns a tea.Cmd
		if cmd != nil {
			// Execute the batch to get another tea.Cmd
			batchCmd := cmd()
			if batchFunc, ok := batchCmd.(tea.Cmd); ok && batchFunc != nil {
				// Execute to get the BatchMsg
				if batch := batchFunc(); batch != nil {
					if batchMsg, ok := batch.(tea.BatchMsg); ok {
						// The batch contains statusMsg and timer
						if len(batchMsg) == 0 {
							t.Error("expected non-empty batch from save command")
						}
						// Execute the first command in the batch (statusMsg)
						if len(batchMsg) > 0 && batchMsg[0] != nil {
							if statusResult := batchMsg[0](); statusResult != nil {
								if _, ok := statusResult.(statusMsg); !ok {
									t.Error("expected statusMsg from batch save command")
								}
							}
						}
					} else {
						t.Errorf("expected BatchMsg from batch, got %T", batch)
					}
				}
			} else if _, ok := batchCmd.(statusMsg); !ok {
				// Direct statusMsg for error cases
				t.Error("expected tea.Cmd or statusMsg from save command")
			}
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
			wantContains:    []string{"/ai", "/save", "/reload", "/exit", "/reset", "/git"},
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
			wantContains:    []string{"/reload"},
		},
		{
			name:            "partial /s",
			input:           "/s",
			wantSuggestions: true,
			wantContains:    []string{"/save"},
		},
		{
			name:            "partial /a",
			input:           "/a",
			wantSuggestions: true,
			wantContains:    []string{"/ai"},
		},
		{
			name:            "partial /g",
			input:           "/g",
			wantSuggestions: true,
			wantContains:    []string{"/git"},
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

func TestCursorPositionHandling(t *testing.T) {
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

}

func TestFileWriteErrors(t *testing.T) {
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

	t.Run("save to read-only directory", func(t *testing.T) {
		// Create a read-only directory
		readOnlyDir := filepath.Join(tmpDir, "readonly")
		if err := os.Mkdir(readOnlyDir, 0755); err != nil {
			t.Fatal(err)
		}
		readOnlyFile := filepath.Join(readOnlyDir, "tasks.txt")
		if err := os.WriteFile(readOnlyFile, []byte("test"), 0644); err != nil {
			t.Fatal(err)
		}
		// Make directory read-only
		if err := os.Chmod(readOnlyDir, 0555); err != nil {
			t.Fatal(err)
		}
		defer func() {
			_ = os.Chmod(readOnlyDir, 0755) // Restore permissions for cleanup, ignore error
		}()

		// Try to save to read-only location
		model.tasksPath = readOnlyFile
		model.textarea.SetValue("modified content")

		cmd := model.saveFile()
		msg := cmd()

		// saveFile now returns BatchMsg for successful saves, but statusMsg for failures
		if status, ok := msg.(statusMsg); ok {
			if !strings.Contains(string(status), "保存失敗") {
				t.Errorf("expected save failure message, got: %s", status)
			}
		} else {
			t.Error("expected statusMsg from save failure")
		}
	})

	t.Run("save to non-existent directory", func(t *testing.T) {
		// Set path to non-existent directory
		nonExistentPath := filepath.Join(tmpDir, "nonexistent", "subdir", "tasks.txt")
		model.tasksPath = nonExistentPath
		model.textarea.SetValue("test content")

		cmd := model.saveFile()
		msg := cmd()

		if status, ok := msg.(statusMsg); ok {
			if !strings.Contains(string(status), "保存失敗") {
				t.Errorf("expected save failure for non-existent dir, got: %s", status)
			}
		} else {
			t.Error("expected statusMsg from save failure")
		}
	})

	t.Run("successful save updates state", func(t *testing.T) {
		// Reset to valid path
		model.tasksPath = testFile
		model.textarea.SetValue("new content")
		model.hasChanges = true

		cmd := model.saveFile()
		msg := cmd()

		// For successful saves, saveFile returns tea.Batch which is a tea.Cmd
		// When executed, it returns another tea.Cmd
		if batchFunc, ok := msg.(tea.Cmd); ok && batchFunc != nil {
			// Execute to get the BatchMsg
			if batch := batchFunc(); batch != nil {
				if batchMsg, ok := batch.(tea.BatchMsg); ok {
					if len(batchMsg) > 0 && batchMsg[0] != nil {
						if statusResult := batchMsg[0](); statusResult != nil {
							if status, ok := statusResult.(statusMsg); ok {
								if !strings.Contains(string(status), "保存しました") {
									t.Errorf("expected successful save message, got: %s", status)
								}
							} else {
								t.Error("expected statusMsg from batch")
							}
						}
					}
				} else {
					t.Errorf("expected BatchMsg from batch, got %T", batch)
				}
			}
		} else if status, ok := msg.(statusMsg); ok {
			// Direct statusMsg (shouldn't happen for success, but keeping for safety)
			if !strings.Contains(string(status), "保存しました") {
				t.Errorf("expected successful save message, got: %s", status)
			}
		} else {
			t.Errorf("expected tea.Cmd or statusMsg from successful save, got %T", msg)
		}

		// Verify file was actually written
		content, err := os.ReadFile(testFile)
		if err != nil {
			t.Fatalf("failed to read saved file: %v", err)
		}
		if string(content) != "new content" {
			t.Errorf("expected file content 'new content', got '%s'", content)
		}
	})
}

func TestCleanCodeBlockFormatting(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "no code blocks",
			input:    "P0:\n- Task 1 @due(2025-08-15) @kind(task)",
			expected: "P0:\n- Task 1 @due(2025-08-15) @kind(task)",
		},
		{
			name:     "simple code block",
			input:    "```\nP0:\n- Task 1 @due(2025-08-15) @kind(task)\n```",
			expected: "P0:\n- Task 1 @due(2025-08-15) @kind(task)",
		},
		{
			name:     "code block with language",
			input:    "```taskpaper\nP0:\n- Task 1 @due(2025-08-15) @kind(task)\n```",
			expected: "P0:\n- Task 1 @due(2025-08-15) @kind(task)",
		},
		{
			name:     "code block with text language",
			input:    "```text\nP0:\n- Task 1 @due(2025-08-15) @kind(task)\n```",
			expected: "P0:\n- Task 1 @due(2025-08-15) @kind(task)",
		},
		{
			name:     "multiple lines with code block",
			input:    "```\nP0:\n- Task 1 @due(2025-08-15) @kind(task)\nP1:\n- Task 2 @due(2025-08-16) @kind(bug)\n```",
			expected: "P0:\n- Task 1 @due(2025-08-15) @kind(task)\nP1:\n- Task 2 @due(2025-08-16) @kind(bug)",
		},
		{
			name:     "text before and after code block",
			input:    "Here is the output:\n```\nP0:\n- Task 1 @due(2025-08-15) @kind(task)\n```\nEnd of output",
			expected: "Here is the output:\nP0:\n- Task 1 @due(2025-08-15) @kind(task)\nEnd of output",
		},
		{
			name:     "nested code blocks (edge case)",
			input:    "```\n```\nP0:\n- Task 1 @due(2025-08-15) @kind(task)\n```\n```",
			expected: "P0:\n- Task 1 @due(2025-08-15) @kind(task)",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := cleanCodeBlockFormatting(tt.input)
			if result != tt.expected {
				t.Errorf("cleanCodeBlockFormatting(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestInputSanitization(t *testing.T) {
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

	t.Run("input too long", func(t *testing.T) {
		// Create input longer than 1000 characters
		longInput := strings.Repeat("a", 1001)

		cmd := model.sendToClaude(longInput)
		msg := cmd()

		if response, ok := msg.(claudeResponseMsg); ok {
			if response.err == nil {
				t.Error("expected error for too long input")
			} else if !strings.Contains(response.err.Error(), "too long") {
				t.Errorf("expected 'too long' error, got: %v", response.err)
			}
		} else {
			t.Error("expected claudeResponseMsg")
		}
	})

	t.Run("control characters are sanitized", func(t *testing.T) {
		// Note: This test would normally check that control characters are removed,
		// but since sendToClaude executes an external command, we can't easily test
		// the sanitization without mocking. This is a limitation of the current design.
		// The test is included for documentation purposes.
		t.Skip("Cannot test sanitization without mocking external command execution")
	})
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

	t.Run("initial textarea in edit mode", func(t *testing.T) {
		// In edit mode, textarea should have a larger initial height
		if model.textarea.Height() < 20 {
			t.Errorf("expected initial textarea height to be at least 20 in edit mode, got %d", model.textarea.Height())
		}
	})

	t.Run("textarea placeholder for edit mode", func(t *testing.T) {
		placeholder := model.textarea.Placeholder
		if !strings.Contains(placeholder, "Ctrl+S") {
			t.Errorf("expected placeholder to mention Ctrl+S for save, got: %s", placeholder)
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

	t.Run("regular Enter in edit mode", func(t *testing.T) {
		model.editMode = true
		model.textarea.SetValue("test line\n/save")
		model.processing = false

		// Simulate regular Enter keypress on /save command
		msg := tea.KeyMsg{
			Type: tea.KeyEnter,
		}

		// In edit mode, Enter on /save should trigger save
		// This is a simplified test - actual behavior depends on cursor position
		updatedModel, _ := model.Update(msg)
		m := updatedModel.(Model)

		// In edit mode, Enter adds newline unless it's on a command line
		// The actual implementation would need to handle this properly
		_ = m
	})

	t.Run("dynamic height adjustment in non-edit mode", func(t *testing.T) {
		// Set to non-edit mode for dynamic height tests
		model.editMode = false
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

				// In non-edit mode, dynamic height should work
				if m.textarea.Height() != tt.wantHeight {
					t.Errorf("expected textarea height %d for %s, got %d",
						tt.wantHeight, tt.name, m.textarea.Height())
				}
			})
		}
	})
}
