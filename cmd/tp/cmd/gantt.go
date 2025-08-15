package cmd

import (
	"fmt"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/r-horie/taskpaper/internal/parser"
	"github.com/spf13/cobra"
)

var (
	ganttInFile     string
	ganttOutFile    string
	ganttTitle      string
	ganttDateFormat string
)

var ganttCmd = &cobra.Command{
	Use:   "gantt",
	Short: "Generate Mermaid Gantt chart from tasks.txt",
	Long:  `Generate a Mermaid Gantt chart from TaskPaper format tasks file. Only includes P0, P1, and P2 sections.`,
	RunE:  runGantt,
}

func init() {
	rootCmd.AddCommand(ganttCmd)
	ganttCmd.Flags().StringVar(&ganttInFile, "in", "tasks.txt", "Input tasks file")
	ganttCmd.Flags().StringVar(&ganttOutFile, "out", "-", "Output file (- for stdout)")
	ganttCmd.Flags().StringVar(&ganttTitle, "title", "", "Gantt chart title")
	ganttCmd.Flags().StringVar(&ganttDateFormat, "date-format", "YYYY-MM-DD", "Date format for Gantt chart")
}

func runGantt(cmd *cobra.Command, args []string) error {
	kinds, err := parser.LoadKinds("kinds.txt")
	if err != nil {
		log.Printf("Warning: Could not load kinds.txt: %v", err)
		kinds = []string{}
	}

	file, err := os.Open(ganttInFile)
	if err != nil {
		return fmt.Errorf("failed to open input file: %w", err)
	}
	defer file.Close()

	p := parser.NewParser(kinds)
	tasks, err := p.ParseTasks(file)
	if err != nil {
		return fmt.Errorf("failed to parse tasks: %w", err)
	}

	ganttTasks := filterAndSortTasks(tasks)
	output := generateGanttChart(ganttTasks, ganttTitle, ganttDateFormat)

	if ganttOutFile == "-" {
		cmd.Print(output)
	} else {
		if err := os.WriteFile(ganttOutFile, []byte(output), 0600); err != nil {
			return fmt.Errorf("failed to write output file: %w", err)
		}
	}

	return nil
}

func filterAndSortTasks(tasks []parser.Task) []parser.Task {
	var filtered []parser.Task
	for _, task := range tasks {
		if task.Section == "P0" || task.Section == "P1" || task.Section == "P2" {
			if _, hasDue := task.Tags["due"]; hasDue {
				filtered = append(filtered, task)
			} else if _, hasStart := task.Tags["start"]; hasStart {
				filtered = append(filtered, task)
			}
		}
	}

	sort.Slice(filtered, func(i, j int) bool {
		sectionOrder := map[string]int{"P0": 0, "P1": 1, "P2": 2}
		if sectionOrder[filtered[i].Section] != sectionOrder[filtered[j].Section] {
			return sectionOrder[filtered[i].Section] < sectionOrder[filtered[j].Section]
		}

		iDate := filtered[i].Tags["due"]
		if start, ok := filtered[i].Tags["start"]; ok {
			iDate = start
		}
		jDate := filtered[j].Tags["due"]
		if start, ok := filtered[j].Tags["start"]; ok {
			jDate = start
		}

		if iDate != jDate {
			return iDate < jDate
		}
		return filtered[i].Name < filtered[j].Name
	})

	return filtered
}

func generateGanttChart(tasks []parser.Task, title, dateFormat string) string {
	var sb strings.Builder

	sb.WriteString("```mermaid\n")
	sb.WriteString("gantt\n")
	sb.WriteString(fmt.Sprintf("    dateFormat %s\n", dateFormat))
	if title != "" {
		sb.WriteString(fmt.Sprintf("    title %s\n", title))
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
					days := parser.CalculateSpan(start, end)
					sb.WriteString(fmt.Sprintf("    %s :%s, %s, %dd\n", taskName, status, start, days))
				} else {
					sb.WriteString(fmt.Sprintf("    %s :%s, %s, %sd\n", taskName, status, start, span))
				}
			} else if end, hasEnd := task.Tags["end"]; hasEnd {
				days := parser.CalculateSpan(start, end)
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

func sanitizeTaskName(name string) string {
	name = strings.ReplaceAll(name, ":", " ")
	name = strings.ReplaceAll(name, ",", " ")
	name = strings.ReplaceAll(name, ";", " ")
	return strings.TrimSpace(name)
}

func getTaskStatus(task parser.Task) string {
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
