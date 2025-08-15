package sort

import (
	"sort"
	"strings"
	"time"

	"github.com/r-horie/taskpaper/pkg/parse"
)

// SortByDueDate sorts tasks by their due date within each section
// This is a pure function that doesn't modify the input
func SortByDueDate(tasks []parse.Task) []parse.Task {
	sorted := make([]parse.Task, len(tasks))
	copy(sorted, tasks)
	
	sort.Slice(sorted, func(i, j int) bool {
		dueI, hasI := sorted[i].Tags["due"]
		dueJ, hasJ := sorted[j].Tags["due"]

		// Tasks without due dates come after tasks with due dates
		if !hasI && !hasJ {
			return strings.Compare(sorted[i].Name, sorted[j].Name) < 0
		}
		if !hasI {
			return false
		}
		if !hasJ {
			return true
		}

		// Parse dates for comparison
		dateI, errI := time.Parse("2006-01-02", dueI)
		dateJ, errJ := time.Parse("2006-01-02", dueJ)

		// Handle parse errors
		if errI != nil && errJ != nil {
			return strings.Compare(sorted[i].Name, sorted[j].Name) < 0
		}
		if errI != nil {
			return false
		}
		if errJ != nil {
			return true
		}

		// Sort by date, then by name if dates are equal
		if dateI.Equal(dateJ) {
			return strings.Compare(sorted[i].Name, sorted[j].Name) < 0
		}
		return dateI.Before(dateJ)
	})
	
	return sorted
}

// GroupBySection groups tasks by their section
// This is a pure function that doesn't modify the input
func GroupBySection(tasks []parse.Task) map[string][]parse.Task {
	grouped := make(map[string][]parse.Task)
	for _, task := range tasks {
		grouped[task.Section] = append(grouped[task.Section], task)
	}
	return grouped
}

// SortWithinSections sorts tasks within each section by due date
// This is a pure function that doesn't modify the input
func SortWithinSections(tasks []parse.Task) map[string][]parse.Task {
	grouped := GroupBySection(tasks)
	for section, sectionTasks := range grouped {
		grouped[section] = SortByDueDate(sectionTasks)
	}
	return grouped
}

// FormatTaskPaper formats tasks back to TaskPaper format
// This is a pure function that generates formatted output
func FormatTaskPaper(tasksBySection map[string][]parse.Task, sectionOrder []string) string {
	var output strings.Builder
	
	for _, section := range sectionOrder {
		if tasks, exists := tasksBySection[section]; exists && len(tasks) > 0 {
			output.WriteString(section + ":\n")
			for _, task := range tasks {
				output.WriteString(task.RawLine + "\n")
			}
			output.WriteString("\n")
		}
	}
	
	return output.String()
}

// DefaultSectionOrder returns the default section order
func DefaultSectionOrder() []string {
	return []string{"P0", "P1", "P2", "Backlog", "Done"}
}