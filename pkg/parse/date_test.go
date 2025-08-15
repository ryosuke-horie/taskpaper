package parse

import (
	"testing"
	"time"

	timeprovider "github.com/r-horie/taskpaper/internal/time"
)

func TestIsOverdue(t *testing.T) {
	jst, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}

	fixedTime := time.Date(2025, 8, 15, 10, 0, 0, 0, jst)
	provider := timeprovider.NewFixedProvider(fixedTime, jst)
	checker := NewDateChecker(provider)

	tests := []struct {
		name    string
		dueDate string
		want    bool
		wantErr bool
	}{
		{
			name:    "past due date",
			dueDate: "2025-08-14",
			want:    true,
			wantErr: false,
		},
		{
			name:    "today's date",
			dueDate: "2025-08-15",
			want:    false,
			wantErr: false,
		},
		{
			name:    "future date",
			dueDate: "2025-08-16",
			want:    false,
			wantErr: false,
		},
		{
			name:    "far past date",
			dueDate: "2024-12-31",
			want:    true,
			wantErr: false,
		},
		{
			name:    "far future date",
			dueDate: "2026-01-01",
			want:    false,
			wantErr: false,
		},
		{
			name:    "invalid date format",
			dueDate: "2025/08/15",
			want:    false,
			wantErr: true,
		},
		{
			name:    "empty date",
			dueDate: "",
			want:    false,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := checker.IsOverdue(tt.dueDate)
			if (err != nil) != tt.wantErr {
				t.Errorf("IsOverdue() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("IsOverdue() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestIsDueToday(t *testing.T) {
	jst, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}

	fixedTime := time.Date(2025, 8, 15, 10, 0, 0, 0, jst)
	provider := timeprovider.NewFixedProvider(fixedTime, jst)
	checker := NewDateChecker(provider)

	tests := []struct {
		name    string
		dueDate string
		want    bool
		wantErr bool
	}{
		{
			name:    "yesterday",
			dueDate: "2025-08-14",
			want:    false,
			wantErr: false,
		},
		{
			name:    "today",
			dueDate: "2025-08-15",
			want:    true,
			wantErr: false,
		},
		{
			name:    "tomorrow",
			dueDate: "2025-08-16",
			want:    false,
			wantErr: false,
		},
		{
			name:    "invalid date",
			dueDate: "invalid",
			want:    false,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := checker.IsDueToday(tt.dueDate)
			if (err != nil) != tt.wantErr {
				t.Errorf("IsDueToday() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("IsDueToday() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestDaysUntilDue(t *testing.T) {
	jst, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}

	fixedTime := time.Date(2025, 8, 15, 10, 0, 0, 0, jst)
	provider := timeprovider.NewFixedProvider(fixedTime, jst)
	checker := NewDateChecker(provider)

	tests := []struct {
		name    string
		dueDate string
		want    int
		wantErr bool
	}{
		{
			name:    "yesterday",
			dueDate: "2025-08-14",
			want:    -1,
			wantErr: false,
		},
		{
			name:    "today",
			dueDate: "2025-08-15",
			want:    0,
			wantErr: false,
		},
		{
			name:    "tomorrow",
			dueDate: "2025-08-16",
			want:    1,
			wantErr: false,
		},
		{
			name:    "next week",
			dueDate: "2025-08-22",
			want:    7,
			wantErr: false,
		},
		{
			name:    "last week",
			dueDate: "2025-08-08",
			want:    -7,
			wantErr: false,
		},
		{
			name:    "month boundary forward",
			dueDate: "2025-09-01",
			want:    17,
			wantErr: false,
		},
		{
			name:    "month boundary backward",
			dueDate: "2025-07-31",
			want:    -15,
			wantErr: false,
		},
		{
			name:    "invalid date",
			dueDate: "not-a-date",
			want:    0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := checker.DaysUntilDue(tt.dueDate)
			if (err != nil) != tt.wantErr {
				t.Errorf("DaysUntilDue() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("DaysUntilDue() = %v, want %v", got, tt.want)
			}
		})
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
		result := CalculateSpan(tt.start, tt.end)
		if result != tt.expected {
			t.Errorf("CalculateSpan(%q, %q) = %d, want %d", tt.start, tt.end, result, tt.expected)
		}
	}
}

func TestDateCheckerWithDifferentTimezones(t *testing.T) {
	utc := time.UTC
	jst, err := time.LoadLocation("Asia/Tokyo")
	if err != nil {
		t.Fatal(err)
	}
	est, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name     string
		location *time.Location
		nowTime  time.Time
		dueDate  string
		wantDays int
	}{
		{
			name:     "UTC timezone",
			location: utc,
			nowTime:  time.Date(2025, 8, 15, 0, 0, 0, 0, utc),
			dueDate:  "2025-08-16",
			wantDays: 1,
		},
		{
			name:     "JST timezone",
			location: jst,
			nowTime:  time.Date(2025, 8, 15, 0, 0, 0, 0, jst),
			dueDate:  "2025-08-16",
			wantDays: 1,
		},
		{
			name:     "EST timezone",
			location: est,
			nowTime:  time.Date(2025, 8, 15, 23, 59, 59, 0, est),
			dueDate:  "2025-08-16",
			wantDays: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			provider := timeprovider.NewFixedProvider(tt.nowTime, tt.location)
			checker := NewDateChecker(provider)

			days, err := checker.DaysUntilDue(tt.dueDate)
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}

			if days != tt.wantDays {
				t.Errorf("DaysUntilDue() = %v, want %v", days, tt.wantDays)
			}
		})
	}
}
