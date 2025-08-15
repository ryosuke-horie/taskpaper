package validate

import (
	"strings"
	"testing"

	"github.com/r-horie/taskpaper/pkg/parse"
)

func TestValidateTask(t *testing.T) {
	validKinds := []string{"task", "bug", "feature", "routine"}
	validator := NewValidator(validKinds)

	tests := []struct {
		name        string
		task        parse.Task
		expectError bool
		errorCount  int
	}{
		{
			name: "valid task with due",
			task: parse.Task{
				Section: "P0",
				Name:    "Test task",
				Line:    1,
				Tags: map[string]string{
					"kind": "task",
					"due":  "2025-08-15",
				},
			},
			expectError: false,
			errorCount:  0,
		},
		{
			name: "valid task with repeat",
			task: parse.Task{
				Section: "P1",
				Name:    "Routine task",
				Line:    2,
				Tags: map[string]string{
					"kind":   "routine",
					"repeat": "weekly",
				},
			},
			expectError: false,
			errorCount:  0,
		},
		{
			name: "missing kind",
			task: parse.Task{
				Section: "P0",
				Name:    "No kind task",
				Line:    3,
				Tags: map[string]string{
					"due": "2025-08-15",
				},
			},
			expectError: true,
			errorCount:  1,
		},
		{
			name: "invalid kind",
			task: parse.Task{
				Section: "P0",
				Name:    "Invalid kind task",
				Line:    4,
				Tags: map[string]string{
					"kind": "invalid",
					"due":  "2025-08-15",
				},
			},
			expectError: true,
			errorCount:  1,
		},
		{
			name: "invalid date format",
			task: parse.Task{
				Section: "P0",
				Name:    "Bad date task",
				Line:    5,
				Tags: map[string]string{
					"kind": "task",
					"due":  "08/15/2025",
				},
			},
			expectError: true,
			errorCount:  1,
		},
		{
			name: "both due and repeat",
			task: parse.Task{
				Section: "P0",
				Name:    "Conflicting tags",
				Line:    6,
				Tags: map[string]string{
					"kind":   "task",
					"due":    "2025-08-15",
					"repeat": "weekly",
				},
			},
			expectError: true,
			errorCount:  1,
		},
		{
			name: "missing both due and repeat (not backlog)",
			task: parse.Task{
				Section: "P0",
				Name:    "No timing",
				Line:    7,
				Tags: map[string]string{
					"kind": "task",
				},
			},
			expectError: true,
			errorCount:  1,
		},
		{
			name: "backlog without due/repeat is valid",
			task: parse.Task{
				Section: "Backlog",
				Name:    "Backlog task",
				Line:    8,
				Tags: map[string]string{
					"kind": "task",
				},
			},
			expectError: false,
			errorCount:  0,
		},
		{
			name: "invalid repeat value",
			task: parse.Task{
				Section: "P1",
				Name:    "Bad repeat",
				Line:    9,
				Tags: map[string]string{
					"kind":   "task",
					"repeat": "biweekly",
				},
			},
			expectError: true,
			errorCount:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			errors := validator.ValidateTask(tt.task)
			hasError := len(errors) > 0

			if hasError != tt.expectError {
				t.Errorf("Expected error: %v, got error: %v", tt.expectError, hasError)
			}

			if len(errors) != tt.errorCount {
				t.Errorf("Expected %d errors, got %d: %v", tt.errorCount, len(errors), errors)
			}
		})
	}
}

func TestValidateTasks(t *testing.T) {
	validKinds := []string{"task", "bug"}
	validator := NewValidator(validKinds)

	tasks := []parse.Task{
		{
			Section: "P0",
			Name:    "Valid task",
			Line:    1,
			Tags: map[string]string{
				"kind": "task",
				"due":  "2025-08-15",
			},
		},
		{
			Section: "P1",
			Name:    "Invalid task",
			Line:    2,
			Tags: map[string]string{
				"kind": "feature", // invalid kind
				"due":  "2025-08-16",
			},
		},
		{
			Section: "P2",
			Name:    "Another invalid",
			Line:    3,
			Tags: map[string]string{
				// missing kind
				"due": "2025-08-17",
			},
		},
	}

	errors := validator.ValidateTasks(tasks)
	if len(errors) != 2 {
		t.Errorf("Expected 2 errors, got %d: %v", len(errors), errors)
	}
}

func TestValidateTasksWithKinds(t *testing.T) {
	tasks := []parse.Task{
		{
			Section: "P0",
			Name:    "Test task",
			Line:    1,
			Tags: map[string]string{
				"kind": "task",
				"due":  "2025-08-15",
			},
		},
	}

	validKinds := []string{"task", "bug"}
	errors := ValidateTasksWithKinds(tasks, validKinds)

	if len(errors) != 0 {
		t.Errorf("Expected no errors, got %d: %v", len(errors), errors)
	}

	// Test with invalid kind
	invalidKinds := []string{"bug"}
	errors = ValidateTasksWithKinds(tasks, invalidKinds)

	if len(errors) != 1 {
		t.Errorf("Expected 1 error, got %d: %v", len(errors), errors)
	}

	if !strings.Contains(errors[0], "invalid @kind value") {
		t.Errorf("Expected error about invalid kind, got: %s", errors[0])
	}
}