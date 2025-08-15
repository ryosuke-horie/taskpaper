package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPrivateCommand(t *testing.T) {
	// Setup function to create test environment for each test
	setupTest := func(t *testing.T) {
		tmpDir := t.TempDir()
		oldWd, _ := os.Getwd()
		t.Cleanup(func() { _ = os.Chdir(oldWd) })
		require.NoError(t, os.Chdir(tmpDir))

		// Create private directory and test files
		require.NoError(t, os.MkdirAll("private", 0755))

		tasksContent := `P0:
- Private Task 1 @due(2025-08-20) @kind(personal)
P1:
- Private Task 2 @due(2025-08-21) @kind(hobby)
`
		kindsContent := `personal
hobby
`
		require.NoError(t, os.WriteFile("private/tasks.txt", []byte(tasksContent), 0644))
		require.NoError(t, os.WriteFile("private/kinds.txt", []byte(kindsContent), 0644))
	}

	t.Run("private validate command", func(t *testing.T) {
		setupTest(t)

		cmd := NewRootCommand()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)
		cmd.SetArgs([]string{"private", "validate"})

		err := cmd.Execute()
		assert.NoError(t, err)
		assert.Contains(t, buf.String(), "Validation passed")
	})

	t.Run("private validate with missing kinds.txt", func(t *testing.T) {
		setupTest(t)

		// Remove kinds.txt
		require.NoError(t, os.Remove("private/kinds.txt"))

		cmd := NewRootCommand()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)
		cmd.SetArgs([]string{"private", "validate"})

		err := cmd.Execute()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to open private/kinds.txt")
	})

	t.Run("private validate with custom input", func(t *testing.T) {
		setupTest(t)

		// Create a custom file in private directory
		customContent := `P0:
- Custom private task @due(2025-08-22) @kind(personal)
`
		require.NoError(t, os.WriteFile("private/custom.txt", []byte(customContent), 0644))

		cmd := NewRootCommand()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)
		cmd.SetArgs([]string{"private", "validate", "--in", "private/custom.txt"})

		err := cmd.Execute()
		assert.NoError(t, err)
		assert.Contains(t, buf.String(), "Validation passed")
	})

	t.Run("private gantt command", func(t *testing.T) {
		setupTest(t)

		cmd := NewRootCommand()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)
		cmd.SetArgs([]string{"private", "gantt", "--out", "-"})

		err := cmd.Execute()
		assert.NoError(t, err)
		output := buf.String()
		assert.Contains(t, output, "```mermaid")
		assert.Contains(t, output, "gantt")
		assert.Contains(t, output, "Private Task 1")
	})

	t.Run("private sort command", func(t *testing.T) {
		setupTest(t)

		// Create unsorted tasks
		unsortedContent := `P0:
- Task B @due(2025-08-25) @kind(personal)
- Task A @due(2025-08-20) @kind(personal)
`
		testFile := filepath.Join("private", "unsorted.txt")
		require.NoError(t, os.WriteFile(testFile, []byte(unsortedContent), 0644))

		cmd := NewRootCommand()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)
		cmd.SetArgs([]string{"private", "sort", "--in", testFile, "--out", testFile})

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

	t.Run("private command isolation", func(t *testing.T) {
		setupTest(t)

		// Reset the global flag to default value
		privateValidateInFile = "private/tasks.txt"

		// Create work scope files that should not be accessed by private commands
		workTasksContent := `P0:
- Work Task @due(2025-08-20) @kind(work)
`
		workKindsContent := `work
`
		require.NoError(t, os.WriteFile("tasks.txt", []byte(workTasksContent), 0644))
		require.NoError(t, os.WriteFile("kinds.txt", []byte(workKindsContent), 0644))

		// Private validate should not use work scope files
		cmd := NewRootCommand()
		buf := new(bytes.Buffer)
		cmd.SetOut(buf)
		cmd.SetErr(buf)
		cmd.SetArgs([]string{"private", "validate"})

		err := cmd.Execute()
		assert.NoError(t, err)
		// Should validate private tasks (2 tasks), not work tasks (1 task)
		assert.Contains(t, buf.String(), "2 tasks validated successfully")
	})
}
