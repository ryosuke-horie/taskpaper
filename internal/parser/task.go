package parser

import (
	"bufio"
	"fmt"
	"io"
	"regexp"
	"strings"
	"time"
)

type Task struct {
	Section  string
	Name     string
	Tags     map[string]string
	Line     int
	RawLine  string
}

type Parser struct {
	kinds map[string]bool
}

func NewParser(validKinds []string) *Parser {
	kinds := make(map[string]bool)
	for _, k := range validKinds {
		kinds[k] = true
	}
	return &Parser{kinds: kinds}
}

var (
	sectionPattern = regexp.MustCompile(`^(P0|P1|P2|Backlog|Routines):$`)
	taskPattern    = regexp.MustCompile(`^-\s+(.+)`)
	tagPattern     = regexp.MustCompile(`@(\w+)(?:\(([^)]*)\))?`)
)

func (p *Parser) ParseTasks(r io.Reader) ([]Task, error) {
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

func (p *Parser) ValidateTask(task Task) []string {
	var errors []string

	if kind, hasKind := task.Tags["kind"]; hasKind {
		if !p.kinds[kind] {
			errors = append(errors, fmt.Sprintf("line %d: invalid @kind value '%s'", task.Line, kind))
		}
	} else {
		errors = append(errors, fmt.Sprintf("line %d: missing required @kind tag", task.Line))
	}

	due, hasDue := task.Tags["due"]
	repeat, hasRepeat := task.Tags["repeat"]

	if hasDue && hasRepeat {
		errors = append(errors, fmt.Sprintf("line %d: @due and @repeat are mutually exclusive", task.Line))
	}

	if !hasDue && !hasRepeat && task.Section != "Backlog" {
		errors = append(errors, fmt.Sprintf("line %d: task must have either @due or @repeat", task.Line))
	}

	if hasDue {
		if _, err := time.Parse("2006-01-02", due); err != nil {
			errors = append(errors, fmt.Sprintf("line %d: invalid @due date format (expected YYYY-MM-DD): %s", task.Line, due))
		}
	}

	if hasRepeat {
		validRepeats := map[string]bool{"daily": true, "weekdays": true, "weekly": true, "monthly": true}
		if !validRepeats[repeat] {
			errors = append(errors, fmt.Sprintf("line %d: invalid @repeat value '%s' (expected: daily|weekdays|weekly|monthly)", task.Line, repeat))
		}
	}

	return errors
}

func ParseDate(dateStr string) (time.Time, error) {
	return time.Parse("2006-01-02", dateStr)
}

func CalculateSpan(start, end string) int {
	startDate, err1 := ParseDate(start)
	endDate, err2 := ParseDate(end)
	if err1 != nil || err2 != nil {
		return 1
	}
	days := int(endDate.Sub(startDate).Hours()/24) + 1
	if days < 1 {
		days = 1
	}
	return days
}