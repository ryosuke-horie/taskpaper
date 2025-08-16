package tui

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSelectionState_Clear(t *testing.T) {
	s := &SelectionState{
		Start:  10,
		End:    20,
		Active: true,
	}

	s.Clear()

	assert.Equal(t, -1, s.Start)
	assert.Equal(t, -1, s.End)
	assert.False(t, s.Active)
	assert.False(t, s.Selecting)
}

func TestSelectionState_HasSelection(t *testing.T) {
	tests := []struct {
		name     string
		state    SelectionState
		expected bool
	}{
		{
			name: "valid selection",
			state: SelectionState{
				Start:  0,
				End:    10,
				Active: true,
			},
			expected: true,
		},
		{
			name: "no selection - inactive",
			state: SelectionState{
				Start:  0,
				End:    10,
				Active: false,
			},
			expected: false,
		},
		{
			name: "no selection - same position",
			state: SelectionState{
				Start:  10,
				End:    10,
				Active: true,
			},
			expected: false,
		},
		{
			name: "no selection - negative start",
			state: SelectionState{
				Start:  -1,
				End:    10,
				Active: true,
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.expected, tt.state.HasSelection())
		})
	}
}

func TestSelectionState_GetSelectedText(t *testing.T) {
	content := "Hello, World!\nThis is a test."

	//nolint:govet // Field alignment not critical for test structs
	tests := []struct {
		name     string
		state    SelectionState
		expected string
	}{
		{
			name: "select 'Hello'",
			state: SelectionState{
				Start:  0,
				End:    5,
				Active: true,
			},
			expected: "Hello",
		},
		{
			name: "select 'World'",
			state: SelectionState{
				Start:  7,
				End:    12,
				Active: true,
			},
			expected: "World",
		},
		{
			name: "select across lines",
			state: SelectionState{
				Start:  7,
				End:    21,
				Active: true,
			},
			expected: "World!\nThis is",
		},
		{
			name: "reverse selection",
			state: SelectionState{
				Start:  12,
				End:    7,
				Active: true,
			},
			expected: "World",
		},
		{
			name: "no selection",
			state: SelectionState{
				Start:  -1,
				End:    -1,
				Active: false,
			},
			expected: "",
		},
		{
			name: "out of bounds",
			state: SelectionState{
				Start:  0,
				End:    100,
				Active: true,
			},
			expected: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.state.GetSelectedText(content)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestSelectionState_SelectAll(t *testing.T) {
	content := "Hello, World!"
	s := &SelectionState{}

	s.SelectAll(content)

	assert.Equal(t, 0, s.Start)
	assert.Equal(t, len(content), s.End)
	assert.True(t, s.Active)
	assert.Equal(t, content, s.GetSelectedText(content))
}

func TestSelectionState_SetSelection(t *testing.T) {
	s := &SelectionState{}

	s.SetSelection(5, 10)

	assert.Equal(t, 5, s.Start)
	assert.Equal(t, 10, s.End)
	assert.True(t, s.Active)
}

func TestSelectionState_RenderWithSelection(t *testing.T) {
	content := "Line 1\nLine 2\nLine 3"

	tests := []struct {
		name         string
		state        SelectionState
		lineNumbers  bool
		expectRender bool // Whether we expect selection highlighting
	}{
		{
			name: "selection on single line",
			state: SelectionState{
				Start:  0,
				End:    4,
				Active: true,
			},
			lineNumbers:  false,
			expectRender: true,
		},
		{
			name: "selection across multiple lines",
			state: SelectionState{
				Start:  5,
				End:    15,
				Active: true,
			},
			lineNumbers:  false,
			expectRender: true,
		},
		{
			name: "with line numbers",
			state: SelectionState{
				Start:  7,
				End:    13,
				Active: true,
			},
			lineNumbers:  true,
			expectRender: true,
		},
		{
			name: "no selection",
			state: SelectionState{
				Start:  -1,
				End:    -1,
				Active: false,
			},
			lineNumbers:  false,
			expectRender: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := tt.state.RenderWithSelection(content, tt.lineNumbers)

			if !tt.expectRender {
				// Should return original content when no selection
				assert.Equal(t, content, result)
			} else {
				// Should contain some form of rendering
				assert.NotEmpty(t, result)

				if tt.lineNumbers {
					// Should contain line numbers
					assert.Contains(t, result, "1 │")
				}

				// Check that selection text is preserved
				if tt.state.HasSelection() {
					selectedText := tt.state.GetSelectedText(content)
					// The selected text should be somewhere in the rendered output
					for _, char := range selectedText {
						if char != '\n' {
							assert.Contains(t, result, string(char))
						}
					}
				}
			}
		})
	}
}

func TestMinMax(t *testing.T) {
	assert.Equal(t, 1, min(1, 2))
	assert.Equal(t, 1, min(2, 1))
	assert.Equal(t, 1, min(1, 1))

	assert.Equal(t, 2, max(1, 2))
	assert.Equal(t, 2, max(2, 1))
	assert.Equal(t, 2, max(2, 2))
}

func TestSelectionState_MultiLineSelection(t *testing.T) {
	content := strings.Join([]string{
		"First line",
		"Second line with more text",
		"Third line",
		"Fourth and final line",
	}, "\n")

	s := &SelectionState{
		Start:  6,  // Start in "First line"
		End:    45, // End in "Third line"
		Active: true,
	}

	selected := s.GetSelectedText(content)
	assert.Contains(t, selected, "line\nSecond")
	assert.Contains(t, selected, "with more text\nThird")
}
