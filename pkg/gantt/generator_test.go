package gantt

import (
	"strings"
	"testing"

	"github.com/r-horie/taskpaper/pkg/parse"
)

func TestFilterTasks(t *testing.T) {
	tasks := []parse.Task{
		{Section: "P0", Name: "Task 1", Tags: map[string]string{"due": "2025-08-15"}},
		{Section: "P1", Name: "Task 2", Tags: map[string]string{"start": "2025-08-16"}},
		{Section: "P2", Name: "Task 3", Tags: map[string]string{"due": "2025-08-17"}},
		{Section: "Backlog", Name: "Task 4", Tags: map[string]string{"due": "2025-08-18"}},
		{Section: "Done", Name: "Task 5", Tags: map[string]string{"due": "2025-08-19"}},
		{Section: "P0", Name: "Task 6", Tags: map[string]string{"kind": "task"}}, // no date
	}

	filtered := FilterTasks(tasks)
	if len(filtered) != 3 {
		t.Errorf("Expected 3 filtered tasks, got %d", len(filtered))
	}

	for _, task := range filtered {
		if task.Section != "P0" && task.Section != "P1" && task.Section != "P2" {
			t.Errorf("Unexpected section in filtered tasks: %s", task.Section)
		}
	}
}

func TestSortTasks(t *testing.T) {
	tasks := []parse.Task{
		{Section: "P1", Name: "Task B", Tags: map[string]string{"due": "2025-08-16"}},
		{Section: "P0", Name: "Task A", Tags: map[string]string{"due": "2025-08-15"}},
		{Section: "P2", Name: "Task C", Tags: map[string]string{"due": "2025-08-17"}},
		{Section: "P0", Name: "Task D", Tags: map[string]string{"due": "2025-08-15"}},
	}

	sorted := SortTasks(tasks)

	// Check section order
	if sorted[0].Section != "P0" || sorted[1].Section != "P0" {
		t.Error("P0 tasks should come first")
	}
	if sorted[2].Section != "P1" {
		t.Error("P1 tasks should come after P0")
	}
	if sorted[3].Section != "P2" {
		t.Error("P2 tasks should come last")
	}

	// Check name order for same date
	if sorted[0].Name != "Task A" || sorted[1].Name != "Task D" {
		t.Error("Tasks with same date should be sorted by name")
	}
}

func TestGenerateChart(t *testing.T) {
	tasks := []parse.Task{
		{
			Section: "P0",
			Name:    "Simple task",
			Tags:    map[string]string{"due": "2025-08-15"},
		},
		{
			Section: "P0",
			Name:    "Active task",
			Tags:    map[string]string{"due": "2025-08-16", "status": "doing"},
		},
		{
			Section: "P1",
			Name:    "Task with span",
			Tags:    map[string]string{"start": "2025-08-17", "span": "3"},
		},
		{
			Section: "P1",
			Name:    "Task with end",
			Tags:    map[string]string{"start": "2025-08-18", "end": "2025-08-20"},
		},
	}

	config := Config{
		Title:      "Test Gantt",
		DateFormat: "YYYY-MM-DD",
	}

	chart := GenerateChart(tasks, config)

	// Check basic structure
	if !strings.Contains(chart, "```mermaid") {
		t.Error("Chart should start with mermaid code block")
	}
	if !strings.Contains(chart, "gantt") {
		t.Error("Chart should contain gantt keyword")
	}
	if !strings.Contains(chart, "title Test Gantt") {
		t.Error("Chart should contain title")
	}
	if !strings.Contains(chart, "dateFormat YYYY-MM-DD") {
		t.Error("Chart should contain date format")
	}

	// Check sections
	if !strings.Contains(chart, "section P0") {
		t.Error("Chart should contain P0 section")
	}
	if !strings.Contains(chart, "section P1") {
		t.Error("Chart should contain P1 section")
	}

	// Check tasks
	if !strings.Contains(chart, "Simple task :milestone") {
		t.Error("Simple task should be a milestone")
	}
	if !strings.Contains(chart, "Active task :active") {
		t.Error("Active task should have active status")
	}
	if !strings.Contains(chart, "Task with span") {
		t.Error("Chart should contain task with span")
	}
	if !strings.Contains(chart, "Task with end") && !strings.Contains(chart, "3d") {
		t.Error("Task with end should calculate span correctly")
	}
}

func TestSanitizeTaskName(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Task: with colon", "Task  with colon"},
		{"Task, with, commas", "Task  with  commas"},
		{"Task; with; semicolons", "Task  with  semicolons"},
		{"  Task with spaces  ", "Task with spaces"},
	}

	for _, tt := range tests {
		result := sanitizeTaskName(tt.input)
		if result != tt.expected {
			t.Errorf("sanitizeTaskName(%q) = %q, want %q", tt.input, result, tt.expected)
		}
	}
}

func TestGetTaskStatus(t *testing.T) {
	tests := []struct {
		expected string
		task     parse.Task
	}{
		{"active", parse.Task{Tags: map[string]string{"status": "doing"}}},
		{"done", parse.Task{Tags: map[string]string{"status": "done"}}},
		{"crit", parse.Task{Tags: map[string]string{"status": "blocked"}}},
		{"", parse.Task{Tags: map[string]string{"status": "other"}}},
		{"", parse.Task{Tags: map[string]string{}}},
	}

	for _, tt := range tests {
		result := getTaskStatus(tt.task)
		if result != tt.expected {
			t.Errorf("getTaskStatus with status %v = %q, want %q", tt.task.Tags["status"], result, tt.expected)
		}
	}
}

func TestCalculateSpan(t *testing.T) {
	tests := []struct {
		start    string
		end      string
		expected int
	}{
		{"2025-08-15", "2025-08-15", 1},
		{"2025-08-15", "2025-08-16", 2},
		{"2025-08-15", "2025-08-20", 6},
		{"2025-08-20", "2025-08-15", 1}, // end before start
		{"invalid", "2025-08-15", 1},    // invalid date
		{"2025-08-15", "invalid", 1},    // invalid date
	}

	for _, tt := range tests {
		result := calculateSpan(tt.start, tt.end)
		if result != tt.expected {
			t.Errorf("calculateSpan(%q, %q) = %d, want %d", tt.start, tt.end, result, tt.expected)
		}
	}
}

func TestGenerate(t *testing.T) {
	tasks := []parse.Task{
		{Section: "P2", Name: "Task 3", Tags: map[string]string{"due": "2025-08-17"}},
		{Section: "P0", Name: "Task 1", Tags: map[string]string{"due": "2025-08-15"}},
		{Section: "Backlog", Name: "Task 4", Tags: map[string]string{"due": "2025-08-18"}},
		{Section: "P1", Name: "Task 2", Tags: map[string]string{"due": "2025-08-16"}},
	}

	config := Config{
		Title:      "Test",
		DateFormat: "YYYY-MM-DD",
	}

	chart := Generate(tasks, config)

	// Check that tasks are filtered and sorted correctly
	lines := strings.Split(chart, "\n")
	var sectionOrder []string
	for _, line := range lines {
		if strings.Contains(line, "section") {
			sectionOrder = append(sectionOrder, strings.TrimSpace(line))
		}
	}

	if len(sectionOrder) != 3 {
		t.Errorf("Expected 3 sections, got %d", len(sectionOrder))
	}
	if sectionOrder[0] != "section P0" {
		t.Errorf("First section should be P0, got %s", sectionOrder[0])
	}
	if sectionOrder[1] != "section P1" {
		t.Errorf("Second section should be P1, got %s", sectionOrder[1])
	}
	if sectionOrder[2] != "section P2" {
		t.Errorf("Third section should be P2, got %s", sectionOrder[2])
	}

	// Check that Backlog is not included
	if strings.Contains(chart, "Task 4") {
		t.Error("Backlog tasks should not be included")
	}
}
