package parser

import (
	"time"

	timeprovider "github.com/r-horie/taskpaper/internal/time"
)

type DateChecker struct {
	provider timeprovider.Provider
}

func NewDateChecker(provider timeprovider.Provider) *DateChecker {
	return &DateChecker{
		provider: provider,
	}
}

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
