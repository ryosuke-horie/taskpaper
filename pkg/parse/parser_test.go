package parse

import (
	"strings"
	"testing"
)

func TestParseTasks(t *testing.T) {
	input := `P0:
- Task 1 @due(2025-08-15) @kind(task)
- Task 2 @due(2025-08-16) @kind(bug) @status(doing)

P1:
- Task 3 @repeat(weekly) @kind(routine)

Backlog:
- Task 4 @kind(task)

Done:
- Completed task @due(2025-08-10) @kind(task) @status(done)`

	reader := strings.NewReader(input)
	tasks, err := ParseTasks(reader)
	if err != nil {
		t.Fatalf("ParseTasks failed: %v", err)
	}

	expectedCount := 5
	if len(tasks) != expectedCount {
		t.Errorf("Expected %d tasks, got %d", expectedCount, len(tasks))
	}

	// Test first task
	if tasks[0].Name != "Task 1" {
		t.Errorf("Expected task name 'Task 1', got '%s'", tasks[0].Name)
	}
	if tasks[0].Section != "P0" {
		t.Errorf("Expected section 'P0', got '%s'", tasks[0].Section)
	}
	if tasks[0].Tags["due"] != "2025-08-15" {
		t.Errorf("Expected due date '2025-08-15', got '%s'", tasks[0].Tags["due"])
	}
	if tasks[0].Tags["kind"] != "task" {
		t.Errorf("Expected kind 'task', got '%s'", tasks[0].Tags["kind"])
	}

	// Test task with status
	if tasks[1].Tags["status"] != "doing" {
		t.Errorf("Expected status 'doing', got '%s'", tasks[1].Tags["status"])
	}

	// Test task with repeat
	if tasks[2].Tags["repeat"] != "weekly" {
		t.Errorf("Expected repeat 'weekly', got '%s'", tasks[2].Tags["repeat"])
	}
}

func TestParseKinds(t *testing.T) {
	input := `# Kinds definition
task
bug
feature
# Comment
routine
refactor`

	reader := strings.NewReader(input)
	kinds, err := ParseKinds(reader)
	if err != nil {
		t.Fatalf("ParseKinds failed: %v", err)
	}

	expected := []string{"task", "bug", "feature", "routine", "refactor"}
	if len(kinds) != len(expected) {
		t.Errorf("Expected %d kinds, got %d", len(expected), len(kinds))
	}

	for i, kind := range expected {
		if i < len(kinds) && kinds[i] != kind {
			t.Errorf("Expected kind '%s' at index %d, got '%s'", kind, i, kinds[i])
		}
	}
}

func TestParseEmptyInput(t *testing.T) {
	reader := strings.NewReader("")
	tasks, err := ParseTasks(reader)
	if err != nil {
		t.Fatalf("ParseTasks failed: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("Expected 0 tasks for empty input, got %d", len(tasks))
	}
}

func TestParseTasksWithoutSection(t *testing.T) {
	input := `- Task without section @due(2025-08-15) @kind(task)`
	reader := strings.NewReader(input)
	tasks, err := ParseTasks(reader)
	if err != nil {
		t.Fatalf("ParseTasks failed: %v", err)
	}
	if len(tasks) != 0 {
		t.Errorf("Expected 0 tasks (no section), got %d", len(tasks))
	}
}