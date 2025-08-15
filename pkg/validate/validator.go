package validate

import (
	"fmt"
	"time"

	"github.com/r-horie/taskpaper/pkg/parse"
)

// Validator holds validation configuration
type Validator struct {
	validKinds map[string]bool
}

// NewValidator creates a new validator with valid kinds
func NewValidator(validKinds []string) *Validator {
	kinds := make(map[string]bool)
	for _, k := range validKinds {
		kinds[k] = true
	}
	return &Validator{validKinds: kinds}
}

// ValidateTask validates a single task and returns any errors
// This is a pure function that doesn't have side effects
func (v *Validator) ValidateTask(task parse.Task) []string {
	var errors []string

	// Validate @kind tag
	if kind, hasKind := task.Tags["kind"]; hasKind {
		if !v.validKinds[kind] {
			errors = append(errors, fmt.Sprintf("line %d: invalid @kind value '%s'", task.Line, kind))
		}
	} else {
		errors = append(errors, fmt.Sprintf("line %d: missing required @kind tag", task.Line))
	}

	// Validate @due and @repeat tags
	due, hasDue := task.Tags["due"]
	repeat, hasRepeat := task.Tags["repeat"]

	if hasDue && hasRepeat {
		errors = append(errors, fmt.Sprintf("line %d: @due and @repeat are mutually exclusive", task.Line))
	}

	if !hasDue && !hasRepeat && task.Section != "Backlog" {
		errors = append(errors, fmt.Sprintf("line %d: task must have either @due or @repeat", task.Line))
	}

	// Validate date format
	if hasDue {
		if _, err := time.Parse("2006-01-02", due); err != nil {
			errors = append(errors, fmt.Sprintf("line %d: invalid @due date format (expected YYYY-MM-DD): %s", task.Line, due))
		}
	}

	// Validate repeat values
	if hasRepeat {
		validRepeats := map[string]bool{"daily": true, "weekdays": true, "weekly": true, "monthly": true}
		if !validRepeats[repeat] {
			errors = append(errors, fmt.Sprintf("line %d: invalid @repeat value '%s' (expected: daily|weekdays|weekly|monthly)", task.Line, repeat))
		}
	}

	return errors
}

// ValidateTasks validates multiple tasks and returns all errors
// This is a pure function that doesn't have side effects
func (v *Validator) ValidateTasks(tasks []parse.Task) []string {
	var allErrors []string
	for _, task := range tasks {
		errors := v.ValidateTask(task)
		allErrors = append(allErrors, errors...)
	}
	return allErrors
}

// ValidateTasksWithKinds validates tasks with given kinds
// This is a pure function that combines parsing and validation
func ValidateTasksWithKinds(tasks []parse.Task, validKinds []string) []string {
	validator := NewValidator(validKinds)
	return validator.ValidateTasks(tasks)
}