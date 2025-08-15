package parse

import (
	"bufio"
	"io"
	"regexp"
	"strings"
)

// Task represents a parsed task from TaskPaper format
type Task struct {
	Tags    map[string]string
	Section string
	Name    string
	RawLine string
	Line    int
}

var (
	sectionPattern = regexp.MustCompile(`^(P0|P1|P2|Backlog|Done):$`)
	taskPattern    = regexp.MustCompile(`^-\s+(.+)`)
	tagPattern     = regexp.MustCompile(`@(\w+)(?:\(([^)]*)\))?`)
)

// ParseTasks parses TaskPaper format input and returns tasks
// This is a pure function that doesn't rely on external state
func ParseTasks(r io.Reader) ([]Task, error) {
	var tasks []Task
	var currentSection string
	scanner := bufio.NewScanner(r)
	lineNum := 0

	for scanner.Scan() {
		lineNum++
		line := scanner.Text()
		trimmed := strings.TrimSpace(line)

		if trimmed == "" {
			continue
		}

		if match := sectionPattern.FindStringSubmatch(trimmed); match != nil {
			currentSection = match[1]
			continue
		}

		if match := taskPattern.FindStringSubmatch(trimmed); match != nil && currentSection != "" {
			taskText := match[1]
			task := Task{
				Section: currentSection,
				Tags:    make(map[string]string),
				Line:    lineNum,
				RawLine: line,
			}

			tagMatches := tagPattern.FindAllStringSubmatch(taskText, -1)
			cleanName := taskText
			for _, tagMatch := range tagMatches {
				tagName := tagMatch[1]
				tagValue := tagMatch[2]
				task.Tags[tagName] = tagValue
				cleanName = strings.Replace(cleanName, tagMatch[0], "", 1)
			}
			task.Name = strings.TrimSpace(cleanName)

			tasks = append(tasks, task)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return tasks, nil
}

// ParseKinds parses kinds from reader
// This is a pure function that doesn't rely on file system
func ParseKinds(r io.Reader) ([]string, error) {
	var kinds []string
	scanner := bufio.NewScanner(r)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line != "" && !strings.HasPrefix(line, "#") {
			kinds = append(kinds, line)
		}
	}

	if err := scanner.Err(); err != nil {
		return nil, err
	}

	return kinds, nil
}