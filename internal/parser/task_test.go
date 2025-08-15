package parser

import (
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestParseTasks(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    []Task
		wantErr bool
	}{
		{
			name: "basic P0 task",
			input: `P0:
- タスクA @due(2025-08-15) @kind(task)`,
			want: []Task{
				{
					Section: "P0",
					Name:    "タスクA",
					Tags: map[string]string{
						"due":  "2025-08-15",
						"kind": "task",
					},
					Line:    2,
					RawLine: "- タスクA @due(2025-08-15) @kind(task)",
				},
			},
		},
		{
			name: "multiple sections",
			input: `P0:
- タスクA @due(2025-08-15) @kind(task)

P1:
- タスクB @due(2025-08-20) @kind(AI運用) @status(doing)`,
			want: []Task{
				{
					Section: "P0",
					Name:    "タスクA",
					Tags: map[string]string{
						"due":  "2025-08-15",
						"kind": "task",
					},
					Line:    2,
					RawLine: "- タスクA @due(2025-08-15) @kind(task)",
				},
				{
					Section: "P1",
					Name:    "タスクB",
					Tags: map[string]string{
						"due":    "2025-08-20",
						"kind":   "AI運用",
						"status": "doing",
					},
					Line:    5,
					RawLine: "- タスクB @due(2025-08-20) @kind(AI運用) @status(doing)",
				},
			},
		},
		{
			name: "Done section",
			input: `Done:
- 完了タスク @due(2025-08-10) @kind(task) @status(done)`,
			want: []Task{
				{
					Section: "Done",
					Name:    "完了タスク",
					Tags: map[string]string{
						"due":    "2025-08-10",
						"kind":   "task",
						"status": "done",
					},
					Line:    2,
					RawLine: "- 完了タスク @due(2025-08-10) @kind(task) @status(done)",
				},
			},
		},
		{
			name:  "empty input",
			input: "",
			want:  nil,
		},
		{
			name: "comments and blank lines",
			input: `P0:

- タスクA @due(2025-08-15) @kind(task)

# これはコメント`,
			want: []Task{
				{
					Section: "P0",
					Name:    "タスクA",
					Tags: map[string]string{
						"due":  "2025-08-15",
						"kind": "task",
					},
					Line:    3,
					RawLine: "- タスクA @due(2025-08-15) @kind(task)",
				},
			},
		},
	}

	p := NewParser([]string{"task", "AI運用"})

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reader := strings.NewReader(tt.input)
			got, err := p.ParseTasks(reader)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseTasks() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if diff := cmp.Diff(tt.want, got); diff != "" {
				t.Errorf("ParseTasks() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestValidateTask(t *testing.T) {
	tests := []struct {
		name    string
		kinds   []string
		task    Task
		wantErr []string
	}{
		{
			name:  "valid task",
			kinds: []string{"task", "AI運用"},
			task: Task{
				Section: "P0",
				Name:    "タスクA",
				Tags: map[string]string{
					"due":  "2025-08-15",
					"kind": "task",
				},
				Line: 1,
			},
			wantErr: nil,
		},
		{
			name:  "invalid kind",
			kinds: []string{"task"},
			task: Task{
				Section: "P0",
				Name:    "タスクA",
				Tags: map[string]string{
					"due":  "2025-08-15",
					"kind": "invalid_kind",
				},
				Line: 1,
			},
			wantErr: []string{
				"line 1: invalid @kind value 'invalid_kind'",
			},
		},
		{
			name:  "missing kind",
			kinds: []string{"task"},
			task: Task{
				Section: "P0",
				Name:    "タスクA",
				Tags: map[string]string{
					"due": "2025-08-15",
				},
				Line: 1,
			},
			wantErr: []string{
				"line 1: missing required @kind tag",
			},
		},
		{
			name:  "invalid date format",
			kinds: []string{"task"},
			task: Task{
				Section: "P0",
				Name:    "タスクA",
				Tags: map[string]string{
					"due":  "2025/08/15",
					"kind": "task",
				},
				Line: 1,
			},
			wantErr: []string{
				"line 1: invalid @due date format (expected YYYY-MM-DD): 2025/08/15",
			},
		},
		{
			name:  "missing due in P0",
			kinds: []string{"task"},
			task: Task{
				Section: "P0",
				Name:    "タスクA",
				Tags: map[string]string{
					"kind": "task",
				},
				Line: 1,
			},
			wantErr: []string{
				"line 1: task must have either @due or @repeat",
			},
		},
		{
			name:  "backlog without due is ok",
			kinds: []string{"task"},
			task: Task{
				Section: "Backlog",
				Name:    "タスクA",
				Tags: map[string]string{
					"kind": "task",
				},
				Line: 1,
			},
			wantErr: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			p := NewParser(tt.kinds)
			got := p.ValidateTask(tt.task)
			if diff := cmp.Diff(tt.wantErr, got); diff != "" {
				t.Errorf("ValidateTask() mismatch (-want +got):\n%s", diff)
			}
		})
	}
}

func TestParseDate(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantErr bool
	}{
		{
			name:    "valid date",
			input:   "2025-08-15",
			wantErr: false,
		},
		{
			name:    "invalid format",
			input:   "2025/08/15",
			wantErr: true,
		},
		{
			name:    "invalid date",
			input:   "2025-13-01",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := ParseDate(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseDate() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}

func TestCalculateSpan(t *testing.T) {
	tests := []struct {
		name  string
		start string
		end   string
		want  int
	}{
		{
			name:  "same day",
			start: "2025-08-15",
			end:   "2025-08-15",
			want:  1,
		},
		{
			name:  "5 days",
			start: "2025-08-10",
			end:   "2025-08-14",
			want:  5,
		},
		{
			name:  "invalid dates",
			start: "invalid",
			end:   "invalid",
			want:  1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := CalculateSpan(tt.start, tt.end)
			if got != tt.want {
				t.Errorf("CalculateSpan() = %v, want %v", got, tt.want)
			}
		})
	}
}