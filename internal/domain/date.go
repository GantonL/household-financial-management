package domain

import "time"

// Dates are "2006-01-02" and months "2006-01", so they compare as strings.
const (
	DateLayout  = "2006-01-02"
	MonthLayout = "2006-01"
)

func MonthOf(date string) string { return date[:7] }

func ValidMonth(m string) bool {
	_, err := time.Parse(MonthLayout, m)
	return err == nil
}

func AddMonths(month string, n int) string {
	t, _ := time.Parse(MonthLayout, month)
	return t.AddDate(0, n, 0).Format(MonthLayout)
}

// DayOfMonth returns the date for day in month, clamped to the month's length.
func DayOfMonth(month string, day int) string {
	t, _ := time.Parse(MonthLayout, month)
	last := t.AddDate(0, 1, -1).Day()
	return t.AddDate(0, 0, min(day, last)-1).Format(DateLayout)
}

func MonthEnd(month string) string { return DayOfMonth(month, 31) }
