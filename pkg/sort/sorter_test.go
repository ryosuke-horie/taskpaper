package sort

import (
	"strings"
	"testing"

	"github.com/r-horie/taskpaper/pkg/parse"
)

func TestSortByDueDate(t *testing.T) {
	tasks := []parse.Task{
		{Name: "Task C", Tags: map[string]string{"due": "2025-08-17"}},
		{Name: "Task A", Tags: map[string]string{"due": "2025-08-15"}},
		{Name: "Task B", Tags: map[string]string{"due": "2025-08-16"}},
		{Name: "Task D", Tags: map[string]string{}}, // No due date
		{Name: "Task E", Tags: map[string]string{"due": "2025-08-15"}}, // Same date as Task A
	}

	sorted := SortByDueDate(tasks)

	// Check order
	expected := []string{"Task A", "Task E", "Task B", "Task C", "Task D"}
	for i, name := range expected {
		if sorted[i].Name != name {
			t.Errorf("Expected task at position %d to be %q, got %q", i, name, sorted[i].Name)
		}
	}

	// Ensure original slice is not modified
	if tasks[0].Name != "Task C" {
		t.Error("Original tasks slice was modified")
	}
}

func TestGroupBySection(t *testing.T) {
	tasks := []parse.Task{
		{Section: "P0", Name: "Task 1"},
		{Section: "P1", Name: "Task 2"},
		{Section: "P0", Name: "Task 3"},
		{Section: "P2", Name: "Task 4"},
		{Section: "P1", Name: "Task 5"},
	}

	grouped := GroupBySection(tasks)

	if len(grouped["P0"]) != 2 {
		t.Errorf("Expected 2 tasks in P0, got %d", len(grouped["P0"]))
	}
	if len(grouped["P1"]) != 2 {
		t.Errorf("Expected 2 tasks in P1, got %d", len(grouped["P1"]))
	}
	if len(grouped["P2"]) != 1 {
		t.Errorf("Expected 1 task in P2, got %d", len(grouped["P2"]))
	}
}

func TestSortWithinSections(t *testing.T) {
	tasks := []parse.Task{
		{Section: "P0", Name: "Task B", Tags: map[string]string{"due": "2025-08-16"}},
		{Section: "P0", Name: "Task A", Tags: map[string]string{"due": "2025-08-15"}},
		{Section: "P1", Name: "Task D", Tags: map[string]string{"due": "2025-08-18"}},
		{Section: "P1", Name: "Task C", Tags: map[string]string{"due": "2025-08-17"}},
	}

	sorted := SortWithinSections(tasks)

	// Check P0 section is sorted
	if sorted["P0"][0].Name != "Task A" {
		t.Errorf("Expected first P0 task to be 'Task A', got %q", sorted["P0"][0].Name)
	}
	if sorted["P0"][1].Name != "Task B" {
		t.Errorf("Expected second P0 task to be 'Task B', got %q", sorted["P0"][1].Name)
	}

	// Check P1 section is sorted
	if sorted["P1"][0].Name != "Task C" {
		t.Errorf("Expected first P1 task to be 'Task C', got %q", sorted["P1"][0].Name)
	}
	if sorted["P1"][1].Name != "Task D" {
		t.Errorf("Expected second P1 task to be 'Task D', got %q", sorted["P1"][1].Name)
	}
}

func TestFormatTaskPaper(t *testing.T) {
	tasksBySection := map[string][]parse.Task{
		"P0": {
			{Section: "P0", Name: "Task 1", RawLine: "- Task 1 @due(2025-08-15) @kind(task)"},
			{Section: "P0", Name: "Task 2", RawLine: "- Task 2 @due(2025-08-16) @kind(task)"},
		},
		"P1": {
			{Section: "P1", Name: "Task 3", RawLine: "- Task 3 @due(2025-08-17) @kind(task)"},
		},
		"Backlog": {
			{Section: "Backlog", Name: "Task 4", RawLine: "- Task 4 @kind(task)"},
		},
	}

	sectionOrder := []string{"P0", "P1", "P2", "Backlog", "Done"}
	output := FormatTaskPaper(tasksBySection, sectionOrder)

	// Check sections appear in correct order
	lines := strings.Split(output, "\n")
	var sections []string
	for _, line := range lines {
		if strings.HasSuffix(line, ":") {
			sections = append(sections, strings.TrimSuffix(line, ":"))
		}
	}

	expectedSections := []string{"P0", "P1", "Backlog"}
	if len(sections) != len(expectedSections) {
		t.Errorf("Expected %d sections, got %d", len(expectedSections), len(sections))
	}

	for i, section := range expectedSections {
		if i < len(sections) && sections[i] != section {
			t.Errorf("Expected section %q at position %d, got %q", section, i, sections[i])
		}
	}

	// Check tasks are included
	if !strings.Contains(output, "Task 1 @due(2025-08-15)") {
		t.Error("Task 1 not found in output")
	}
	if !strings.Contains(output, "Task 2 @due(2025-08-16)") {
		t.Error("Task 2 not found in output")
	}
	if !strings.Contains(output, "Task 3 @due(2025-08-17)") {
		t.Error("Task 3 not found in output")
	}
	if !strings.Contains(output, "Task 4 @kind(task)") {
		t.Error("Task 4 not found in output")
	}
}

func TestDefaultSectionOrder(t *testing.T) {
	order := DefaultSectionOrder()
	expected := []string{"P0", "P1", "P2", "Backlog", "Done"}
	
	if len(order) != len(expected) {
		t.Errorf("Expected %d sections, got %d", len(expected), len(order))
	}
	
	for i, section := range expected {
		if order[i] != section {
			t.Errorf("Expected section %q at position %d, got %q", section, i, order[i])
		}
	}
}

func TestSortWithInvalidDates(t *testing.T) {
	tasks := []parse.Task{
		{Name: "Task A", Tags: map[string]string{"due": "2025-08-15"}},
		{Name: "Task B", Tags: map[string]string{"due": "invalid-date"}},
		{Name: "Task C", Tags: map[string]string{"due": "2025-08-16"}},
	}

	sorted := SortByDueDate(tasks)

	// Task with invalid date should come after valid dates
	if sorted[0].Name != "Task A" {
		t.Errorf("Expected first task to be 'Task A', got %q", sorted[0].Name)
	}
	if sorted[1].Name != "Task C" {
		t.Errorf("Expected second task to be 'Task C', got %q", sorted[1].Name)
	}
	if sorted[2].Name != "Task B" {
		t.Errorf("Expected third task to be 'Task B' (invalid date), got %q", sorted[2].Name)
	}
}