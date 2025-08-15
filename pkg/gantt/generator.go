package gantt

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/r-horie/taskpaper/pkg/parse"
)

// Config holds Gantt chart generation configuration
type Config struct {
	Title      string
	DateFormat string
}

// DefaultConfig returns a default configuration
func DefaultConfig() Config {
	return Config{
		Title:      "",
		DateFormat: "YYYY-MM-DD",
	}
}

// FilterTasks filters tasks for Gantt chart (P0, P1, P2 with due/start dates)
// This is a pure function
func FilterTasks(tasks []parse.Task) []parse.Task {
	var filtered []parse.Task
	for _, task := range tasks {
		if task.Section == "P0" || task.Section == "P1" || task.Section == "P2" {
			if _, hasDue := task.Tags["due"]; hasDue {
				filtered = append(filtered, task)
			} else if _, hasStart := task.Tags["start"]; hasStart {
				filtered = append(filtered, task)
			}
		}
	}
	return filtered
}

// SortTasks sorts tasks by section priority and date
// This is a pure function
func SortTasks(tasks []parse.Task) []parse.Task {
	sorted := make([]parse.Task, len(tasks))
	copy(sorted, tasks)

	sort.Slice(sorted, func(i, j int) bool {
		sectionOrder := map[string]int{"P0": 0, "P1": 1, "P2": 2}
		if sectionOrder[sorted[i].Section] != sectionOrder[sorted[j].Section] {
			return sectionOrder[sorted[i].Section] < sectionOrder[sorted[j].Section]
		}

		iDate := sorted[i].Tags["due"]
		if start, ok := sorted[i].Tags["start"]; ok {
			iDate = start
		}
		jDate := sorted[j].Tags["due"]
		if start, ok := sorted[j].Tags["start"]; ok {
			jDate = start
		}

		if iDate != jDate {
			return iDate < jDate
		}
		return sorted[i].Name < sorted[j].Name
	})

	return sorted
}

// GenerateChart generates a Mermaid Gantt chart from tasks
// This is a pure function
func GenerateChart(tasks []parse.Task, config Config) string {
	var sb strings.Builder

	sb.WriteString("```mermaid\n")
	sb.WriteString("gantt\n")
	sb.WriteString(fmt.Sprintf("    dateFormat %s\n", config.DateFormat))
	if config.Title != "" {
		sb.WriteString(fmt.Sprintf("    title %s\n", config.Title))
	}
	sb.WriteString("\n")

	currentSection := ""
	for _, task := range tasks {
		if task.Section != currentSection {
			currentSection = task.Section
			sb.WriteString(fmt.Sprintf("    section %s\n", currentSection))
		}

		taskName := sanitizeTaskName(task.Name)
		status := getTaskStatus(task)

		if start, hasStart := task.Tags["start"]; hasStart {
			if span, hasSpan := task.Tags["span"]; hasSpan {
				if end, hasEnd := task.Tags["end"]; hasEnd {
					days := calculateSpan(start, end)
					sb.WriteString(fmt.Sprintf("    %s :%s, %s, %dd\n", taskName, status, start, days))
				} else {
					sb.WriteString(fmt.Sprintf("    %s :%s, %s, %sd\n", taskName, status, start, span))
				}
			} else if end, hasEnd := task.Tags["end"]; hasEnd {
				days := calculateSpan(start, end)
				sb.WriteString(fmt.Sprintf("    %s :%s, %s, %dd\n", taskName, status, start, days))
			} else {
				sb.WriteString(fmt.Sprintf("    %s :%s, %s, 1d\n", taskName, status, start))
			}
		} else if due, hasDue := task.Tags["due"]; hasDue {
			if status != "" {
				sb.WriteString(fmt.Sprintf("    %s :%s, %s, 0d\n", taskName, status, due))
			} else {
				sb.WriteString(fmt.Sprintf("    %s :milestone, %s, 0d\n", taskName, due))
			}
		}
	}

	sb.WriteString("```\n")
	return sb.String()
}

// Generate generates a complete Gantt chart with filtering and sorting
// This is a pure function that combines other pure functions
func Generate(tasks []parse.Task, config Config) string {
	filtered := FilterTasks(tasks)
	sorted := SortTasks(filtered)
	return GenerateChart(sorted, config)
}

// sanitizeTaskName removes special characters from task names
func sanitizeTaskName(name string) string {
	name = strings.ReplaceAll(name, ":", " ")
	name = strings.ReplaceAll(name, ",", " ")
	name = strings.ReplaceAll(name, ";", " ")
	return strings.TrimSpace(name)
}

// getTaskStatus converts task status to Mermaid status
func getTaskStatus(task parse.Task) string {
	if status, ok := task.Tags["status"]; ok {
		switch status {
		case "doing":
			return "active"
		case "done":
			return "done"
		case "blocked":
			return "crit"
		}
	}
	return ""
}

// calculateSpan calculates the number of days between two dates
func calculateSpan(start, end string) int {
	startDate, err1 := time.Parse("2006-01-02", start)
	endDate, err2 := time.Parse("2006-01-02", end)
	if err1 != nil || err2 != nil {
		return 1
	}
	days := int(endDate.Sub(startDate).Hours()/24) + 1
	if days < 1 {
		days = 1
	}
	return days
}
