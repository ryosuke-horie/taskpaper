package cmd

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestSortCommand(t *testing.T) {
	t.Run("sorts tasks by due date", func(t *testing.T) {
		tempDir := t.TempDir()
		tasksFile := filepath.Join(tempDir, "tasks.txt")
		kindsFile := filepath.Join(tempDir, "kinds.txt")

		tasksContent := `P0:
- Task 3 @due(2025-08-20) @kind(task)
- Task 1 @due(2025-08-15) @kind(task)
- Task 2 @due(2025-08-18) @kind(task)

P1:
- Feature B @due(2025-09-10) @kind(feature)
- Feature A @due(2025-09-01) @kind(feature)
- Bug fix @due(2025-08-25) @kind(bug)

P2:
- Research task @kind(research) @repeat(weekly)
- Documentation @due(2025-10-01) @kind(docs)

Backlog:
- Future task @kind(task)

Done:
- Completed task @due(2025-08-10) @kind(task)`

		kindsContent := `task
feature
bug
research
docs`

		err := os.WriteFile(tasksFile, []byte(tasksContent), 0644)
		assert.NoError(t, err)
		err = os.WriteFile(kindsFile, []byte(kindsContent), 0644)
		assert.NoError(t, err)

		oldDir, _ := os.Getwd()
		err = os.Chdir(tempDir)
		assert.NoError(t, err)
		defer func() {
			_ = os.Chdir(oldDir)
		}()

		cmd := NewRootCommand()
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)

		cmd.SetArgs([]string{"sort", "--in", "tasks.txt", "--out", "-"})
		err = cmd.Execute()
		assert.NoError(t, err)

		output := buf.String()

		assert.Contains(t, output, "P0:")
		p0Lines := extractSectionTasks(output, "P0")
		assert.Len(t, p0Lines, 3)
		assert.Contains(t, p0Lines[0], "@due(2025-08-15)")
		assert.Contains(t, p0Lines[1], "@due(2025-08-18)")
		assert.Contains(t, p0Lines[2], "@due(2025-08-20)")

		p1Lines := extractSectionTasks(output, "P1")
		assert.Len(t, p1Lines, 3)
		assert.Contains(t, p1Lines[0], "@due(2025-08-25)")
		assert.Contains(t, p1Lines[1], "@due(2025-09-01)")
		assert.Contains(t, p1Lines[2], "@due(2025-09-10)")
	})

	t.Run("handles tasks without due dates", func(t *testing.T) {
		tempDir := t.TempDir()
		tasksFile := filepath.Join(tempDir, "tasks.txt")
		kindsFile := filepath.Join(tempDir, "kinds.txt")

		tasksContent := `P0:
- Task with due @due(2025-08-20) @kind(task)
- Task without due @kind(task) @repeat(daily)
- Another task with due @due(2025-08-15) @kind(task)`

		kindsContent := `task`

		err := os.WriteFile(tasksFile, []byte(tasksContent), 0644)
		assert.NoError(t, err)
		err = os.WriteFile(kindsFile, []byte(kindsContent), 0644)
		assert.NoError(t, err)

		oldDir, _ := os.Getwd()
		err = os.Chdir(tempDir)
		assert.NoError(t, err)
		defer func() {
			_ = os.Chdir(oldDir)
		}()

		cmd := NewRootCommand()
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)

		cmd.SetArgs([]string{"sort", "--in", "tasks.txt", "--out", "-"})
		err = cmd.Execute()
		assert.NoError(t, err)

		output := buf.String()
		p0Lines := extractSectionTasks(output, "P0")
		assert.Len(t, p0Lines, 3)
		assert.Contains(t, p0Lines[0], "@due(2025-08-15)")
		assert.Contains(t, p0Lines[1], "@due(2025-08-20)")
		assert.Contains(t, p0Lines[2], "@repeat(daily)")
	})

	t.Run("writes to output file", func(t *testing.T) {
		tempDir := t.TempDir()
		tasksFile := filepath.Join(tempDir, "tasks.txt")
		kindsFile := filepath.Join(tempDir, "kinds.txt")
		outputFile := filepath.Join(tempDir, "sorted.txt")

		tasksContent := `P1:
- Task B @due(2025-08-20) @kind(task)
- Task A @due(2025-08-15) @kind(task)`

		kindsContent := `task`

		err := os.WriteFile(tasksFile, []byte(tasksContent), 0644)
		assert.NoError(t, err)
		err = os.WriteFile(kindsFile, []byte(kindsContent), 0644)
		assert.NoError(t, err)

		oldDir, _ := os.Getwd()
		err = os.Chdir(tempDir)
		assert.NoError(t, err)
		defer func() {
			_ = os.Chdir(oldDir)
		}()

		cmd := NewRootCommand()
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)

		cmd.SetArgs([]string{"sort", "--in", "tasks.txt", "--out", outputFile})
		err = cmd.Execute()
		assert.NoError(t, err)

		content, err := os.ReadFile(outputFile)
		assert.NoError(t, err)
		assert.Contains(t, string(content), "P1:")
		lines := strings.Split(string(content), "\n")
		for _, line := range lines {
			if strings.Contains(line, "Task A") {
				assert.Contains(t, line, "@due(2025-08-15)")
				break
			}
		}
	})

	t.Run("handles empty sections", func(t *testing.T) {
		tempDir := t.TempDir()
		tasksFile := filepath.Join(tempDir, "tasks.txt")
		kindsFile := filepath.Join(tempDir, "kinds.txt")

		tasksContent := `P0:

P1:
- Task A @due(2025-08-15) @kind(task)

P2:

Backlog:

Done:`

		kindsContent := `task`

		err := os.WriteFile(tasksFile, []byte(tasksContent), 0644)
		assert.NoError(t, err)
		err = os.WriteFile(kindsFile, []byte(kindsContent), 0644)
		assert.NoError(t, err)

		oldDir, _ := os.Getwd()
		err = os.Chdir(tempDir)
		assert.NoError(t, err)
		defer func() {
			_ = os.Chdir(oldDir)
		}()

		cmd := NewRootCommand()
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)

		cmd.SetArgs([]string{"sort", "--in", "tasks.txt", "--out", "-"})
		err = cmd.Execute()
		assert.NoError(t, err)

		output := buf.String()
		assert.Contains(t, output, "P1:")
		assert.Contains(t, output, "Task A")
		assert.NotContains(t, output, "P0:")
		assert.NotContains(t, output, "P2:")
	})

	t.Run("sorts tasks with same due date by name", func(t *testing.T) {
		tempDir := t.TempDir()
		tasksFile := filepath.Join(tempDir, "tasks.txt")
		kindsFile := filepath.Join(tempDir, "kinds.txt")

		tasksContent := `P1:
- Zebra task @due(2025-08-15) @kind(task)
- Apple task @due(2025-08-15) @kind(task)
- Middle task @due(2025-08-15) @kind(task)`

		kindsContent := `task`

		err := os.WriteFile(tasksFile, []byte(tasksContent), 0644)
		assert.NoError(t, err)
		err = os.WriteFile(kindsFile, []byte(kindsContent), 0644)
		assert.NoError(t, err)

		oldDir, _ := os.Getwd()
		err = os.Chdir(tempDir)
		assert.NoError(t, err)
		defer func() {
			_ = os.Chdir(oldDir)
		}()

		cmd := NewRootCommand()
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)

		cmd.SetArgs([]string{"sort", "--in", "tasks.txt", "--out", "-"})
		err = cmd.Execute()
		assert.NoError(t, err)

		output := buf.String()
		p1Lines := extractSectionTasks(output, "P1")
		assert.Len(t, p1Lines, 3)
		assert.Contains(t, p1Lines[0], "Apple task")
		assert.Contains(t, p1Lines[1], "Middle task")
		assert.Contains(t, p1Lines[2], "Zebra task")
	})

	t.Run("handles invalid date formats gracefully", func(t *testing.T) {
		tempDir := t.TempDir()
		tasksFile := filepath.Join(tempDir, "tasks.txt")
		kindsFile := filepath.Join(tempDir, "kinds.txt")

		tasksContent := `P1:
- Valid date @due(2025-08-15) @kind(task)
- Invalid date @due(2025-13-40) @kind(task)
- Another valid @due(2025-08-20) @kind(task)`

		kindsContent := `task`

		err := os.WriteFile(tasksFile, []byte(tasksContent), 0644)
		assert.NoError(t, err)
		err = os.WriteFile(kindsFile, []byte(kindsContent), 0644)
		assert.NoError(t, err)

		oldDir, _ := os.Getwd()
		err = os.Chdir(tempDir)
		assert.NoError(t, err)
		defer func() {
			_ = os.Chdir(oldDir)
		}()

		cmd := NewRootCommand()
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)

		cmd.SetArgs([]string{"sort", "--in", "tasks.txt", "--out", "-"})
		err = cmd.Execute()
		assert.NoError(t, err)

		output := buf.String()
		p1Lines := extractSectionTasks(output, "P1")
		assert.Len(t, p1Lines, 3)
		assert.Contains(t, p1Lines[0], "@due(2025-08-15)")
		assert.Contains(t, p1Lines[1], "@due(2025-08-20)")
		assert.Contains(t, p1Lines[2], "@due(2025-13-40)")
	})

	t.Run("handles missing input file", func(t *testing.T) {
		tempDir := t.TempDir()
		kindsFile := filepath.Join(tempDir, "kinds.txt")

		kindsContent := `task`
		err := os.WriteFile(kindsFile, []byte(kindsContent), 0644)
		assert.NoError(t, err)

		oldDir, _ := os.Getwd()
		err = os.Chdir(tempDir)
		assert.NoError(t, err)
		defer func() {
			_ = os.Chdir(oldDir)
		}()

		cmd := NewRootCommand()
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)

		cmd.SetArgs([]string{"sort", "--in", "nonexistent.txt", "--out", "-"})
		err = cmd.Execute()
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "failed to open input file")
	})

	t.Run("handles missing kinds file", func(t *testing.T) {
		tempDir := t.TempDir()
		tasksFile := filepath.Join(tempDir, "tasks.txt")

		tasksContent := `P1:
- Task A @due(2025-08-15) @kind(task)`

		err := os.WriteFile(tasksFile, []byte(tasksContent), 0644)
		assert.NoError(t, err)

		oldDir, _ := os.Getwd()
		err = os.Chdir(tempDir)
		assert.NoError(t, err)
		defer func() {
			_ = os.Chdir(oldDir)
		}()

		cmd := NewRootCommand()
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)

		cmd.SetArgs([]string{"sort", "--in", "tasks.txt", "--out", "-"})
		err = cmd.Execute()
		// Sort command no longer requires kinds.txt, so it should succeed
		assert.NoError(t, err)
		output := buf.String()
		assert.Contains(t, output, "P1:")
		assert.Contains(t, output, "Task A")
	})

	t.Run("preserves task indentation and formatting", func(t *testing.T) {
		tempDir := t.TempDir()
		tasksFile := filepath.Join(tempDir, "tasks.txt")
		kindsFile := filepath.Join(tempDir, "kinds.txt")

		tasksContent := `P1:
	- Task with tabs @due(2025-08-20) @kind(task)
  - Task with spaces @due(2025-08-15) @kind(task)`

		kindsContent := `task`

		err := os.WriteFile(tasksFile, []byte(tasksContent), 0644)
		assert.NoError(t, err)
		err = os.WriteFile(kindsFile, []byte(kindsContent), 0644)
		assert.NoError(t, err)

		oldDir, _ := os.Getwd()
		err = os.Chdir(tempDir)
		assert.NoError(t, err)
		defer func() {
			_ = os.Chdir(oldDir)
		}()

		cmd := NewRootCommand()
		var buf bytes.Buffer
		cmd.SetOut(&buf)
		cmd.SetErr(&buf)

		cmd.SetArgs([]string{"sort", "--in", "tasks.txt", "--out", "-"})
		err = cmd.Execute()
		assert.NoError(t, err)

		output := buf.String()
		lines := strings.Split(output, "\n")
		var foundSpaces, foundTabs bool
		for _, line := range lines {
			if strings.Contains(line, "Task with spaces") {
				assert.True(t, strings.HasPrefix(line, "  "))
				foundSpaces = true
			}
			if strings.Contains(line, "Task with tabs") {
				assert.True(t, strings.HasPrefix(line, "\t"))
				foundTabs = true
			}
		}
		assert.True(t, foundSpaces && foundTabs)
	})
}

func extractSectionTasks(output, section string) []string {
	lines := strings.Split(output, "\n")
	var inSection bool
	var tasks []string

	for _, line := range lines {
		trimmed := strings.TrimSpace(line)
		if trimmed == section+":" {
			inSection = true
			continue
		}
		if inSection && strings.HasPrefix(trimmed, "-") {
			tasks = append(tasks, line)
		}
		if inSection && trimmed != "" && !strings.HasPrefix(trimmed, "-") && strings.HasSuffix(trimmed, ":") {
			break
		}
	}
	return tasks
}
