package parse

import (
	"time"

	timeprovider "github.com/r-horie/taskpaper/internal/time"
)

// ParseDate parses a date string in YYYY-MM-DD format
func ParseDate(dateStr string) (time.Time, error) {
	return time.Parse("2006-01-02", dateStr)
}

// CalculateSpan calculates the number of days between two date strings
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

// DateChecker provides date-related checking functionality
type DateChecker struct {
	provider timeprovider.Provider
}

// NewDateChecker creates a new DateChecker with the given time provider
func NewDateChecker(provider timeprovider.Provider) *DateChecker {
	return &DateChecker{
		provider: provider,
	}
}

// IsOverdue checks if a due date has passed
func (dc *DateChecker) IsOverdue(dueDate string) (bool, error) {
	due, err := ParseDate(dueDate)
	if err != nil {
		return false, err
	}

	now := dc.provider.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, dc.provider.Location())
	dueDay := time.Date(due.Year(), due.Month(), due.Day(), 0, 0, 0, 0, dc.provider.Location())

	return dueDay.Before(today), nil
}

// IsDueToday checks if a task is due today
func (dc *DateChecker) IsDueToday(dueDate string) (bool, error) {
	due, err := ParseDate(dueDate)
	if err != nil {
		return false, err
	}

	now := dc.provider.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, dc.provider.Location())
	dueDay := time.Date(due.Year(), due.Month(), due.Day(), 0, 0, 0, 0, dc.provider.Location())

	return dueDay.Equal(today), nil
}

// DaysUntilDue calculates the number of days until a due date
func (dc *DateChecker) DaysUntilDue(dueDate string) (int, error) {
	due, err := ParseDate(dueDate)
	if err != nil {
		return 0, err
	}

	now := dc.provider.Now()
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, dc.provider.Location())
	dueDay := time.Date(due.Year(), due.Month(), due.Day(), 0, 0, 0, 0, dc.provider.Location())

	duration := dueDay.Sub(today)
	days := int(duration.Hours() / 24)

	return days, nil
}
