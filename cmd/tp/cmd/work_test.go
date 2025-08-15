package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestWorkCommand(t *testing.T) {
	// Create a temporary directory for test files
	tmpDir := t.TempDir()
	oldWd, _ := os.Getwd()
	defer func() { _ = os.Chdir(oldWd) }()
	require.NoError(t, os.Chdir(tmpDir))

	// Create test files in work scope (root)
	tasksContent := `P0:
- Task 1 @due(2025-08-20) @kind(task)
P1:
- Task 2 @due(2025-08-21) @kind(doc)
`
	kindsContent := `task
doc
`
	require.NoError(t, os.WriteFile("tasks.txt", []byte(tasksContent), 0644))
	require.NoError(t, os.WriteFile("kinds.txt", []byte(kindsContent), 0644))

	t.Run("work validate command", func(t *testing.T) {
		cmd := NewRootCommand()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)
		cmd.SetArgs([]string{"work", "validate"})

		err := cmd.Execute()
		assert.NoError(t, err)
		assert.Contains(t, buf.String(), "Validation passed")
	})

	t.Run("work validate with custom input", func(t *testing.T) {
		// Create a custom file
		customContent := `P0:
- Custom task @due(2025-08-22) @kind(task)
`
		require.NoError(t, os.WriteFile("custom.txt", []byte(customContent), 0644))

		cmd := NewRootCommand()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)
		cmd.SetArgs([]string{"work", "validate", "--in", "custom.txt"})

		err := cmd.Execute()
		assert.NoError(t, err)
		assert.Contains(t, buf.String(), "Validation passed")
	})

	t.Run("work gantt command", func(t *testing.T) {
		cmd := NewRootCommand()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)
		cmd.SetArgs([]string{"work", "gantt", "--out", "-"})

		err := cmd.Execute()
		assert.NoError(t, err)
		output := buf.String()
		assert.Contains(t, output, "```mermaid")
		assert.Contains(t, output, "gantt")
		assert.Contains(t, output, "Task 1")
	})

	t.Run("work sort command", func(t *testing.T) {
		// Create unsorted tasks
		unsortedContent := `P0:
- Task B @due(2025-08-25) @kind(task)
- Task A @due(2025-08-20) @kind(task)
`
		testFile := filepath.Join(tmpDir, "unsorted.txt")
		require.NoError(t, os.WriteFile(testFile, []byte(unsortedContent), 0644))

		cmd := NewRootCommand()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)
		cmd.SetArgs([]string{"work", "sort", "--in", testFile, "--out", testFile})

		err := cmd.Execute()
		assert.NoError(t, err)

		// Read the sorted file
		sortedData, err := os.ReadFile(testFile)
		require.NoError(t, err)

		// Check that Task A comes before Task B
		indexA := bytes.Index(sortedData, []byte("Task A"))
		indexB := bytes.Index(sortedData, []byte("Task B"))
		assert.True(t, indexA < indexB, "Task A should come before Task B after sorting")
	})
}
