package tui

import (
	"fmt"
	"strings"

	"github.com/atotto/clipboard"
	"github.com/charmbracelet/lipgloss"
)

// SelectionState manages text selection in the editor
type SelectionState struct {
	Start     int  // Start position of selection
	End       int  // End position of selection
	Active    bool // Whether selection is active
	Selecting bool // Whether currently selecting (mouse drag or shift+arrow)
}

// Clear clears the selection
func (s *SelectionState) Clear() {
	s.Start = -1
	s.End = -1
	s.Active = false
	s.Selecting = false
}

// HasSelection returns true if there is an active selection
func (s *SelectionState) HasSelection() bool {
	return s.Active && s.Start >= 0 && s.End >= 0 && s.Start != s.End
}

// GetSelectedText returns the selected text from the given content
func (s *SelectionState) GetSelectedText(content string) string {
	if !s.HasSelection() {
		return ""
	}

	start := min(s.Start, s.End)
	end := max(s.Start, s.End)

	if start < 0 || end > len(content) {
		return ""
	}

	return content[start:end]
}

// SetSelection sets the selection range
func (s *SelectionState) SetSelection(start, end int) {
	s.Start = start
	s.End = end
	s.Active = true
}

// SelectAll selects all text
func (s *SelectionState) SelectAll(content string) {
	s.Start = 0
	s.End = len(content)
	s.Active = true
}

// CopyToClipboard copies the selected text to system clipboard
func (s *SelectionState) CopyToClipboard(content string) error {
	if !s.HasSelection() {
		return nil
	}

	selectedText := s.GetSelectedText(content)
	if selectedText == "" {
		return nil
	}

	// Use atotto/clipboard for cross-platform clipboard support
	return clipboard.WriteAll(selectedText)
}

// PasteFromClipboard gets text from system clipboard
func PasteFromClipboard() (string, error) {
	return clipboard.ReadAll()
}

// RenderWithSelection renders text with selection highlighting
func (s *SelectionState) RenderWithSelection(content string, lineNumbers bool) string {
	if !s.HasSelection() {
		return content
	}

	// Selection style
	selectionStyle := lipgloss.NewStyle().
		Background(lipgloss.Color("62")). // Blue background
		Foreground(lipgloss.Color("255")) // White text

	normalStyle := lipgloss.NewStyle()

	start := min(s.Start, s.End)
	end := max(s.Start, s.End)

	if start < 0 || end > len(content) {
		return content
	}

	var result strings.Builder
	lines := strings.Split(content, "\n")
	currentPos := 0

	for i, line := range lines {
		lineStart := currentPos
		lineEnd := currentPos + len(line)

		if lineNumbers {
			// Add line number
			result.WriteString(lipgloss.NewStyle().
				Foreground(lipgloss.Color("240")).
				Render(fmt.Sprintf("%4d │ ", i+1)))
		}

		// Check if this line contains selection
		if start <= lineEnd && end >= lineStart {
			// Line has selection
			selStart := max(0, start-lineStart)
			selEnd := min(len(line), end-lineStart)

			if selStart > 0 {
				// Before selection
				result.WriteString(normalStyle.Render(line[:selStart]))
			}

			if selEnd > selStart {
				// Selected part
				result.WriteString(selectionStyle.Render(line[selStart:selEnd]))
			}

			if selEnd < len(line) {
				// After selection
				result.WriteString(normalStyle.Render(line[selEnd:]))
			}
		} else {
			// No selection on this line
			result.WriteString(normalStyle.Render(line))
		}

		if i < len(lines)-1 {
			result.WriteString("\n")
		}

		currentPos = lineEnd + 1 // +1 for newline
	}

	return result.String()
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
