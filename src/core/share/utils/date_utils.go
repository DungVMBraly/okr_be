package utils

import (
	"time"
)

const (
	DateFormat     = "2006-01-02"
	DateTimeFormat = "2006-01-02 15:04:05"
	TimeFormat     = "15:04:05"
)

// Now returns current time
func Now() time.Time {
	return time.Now()
}

// NowUTC returns current time in UTC
func NowUTC() time.Time {
	return time.Now().UTC()
}

// ParseDate parses a date string in format "2006-01-02"
func ParseDate(dateStr string) (time.Time, error) {
	return time.Parse(DateFormat, dateStr)
}

// ParseDateTime parses a datetime string in format "2006-01-02 15:04:05"
func ParseDateTime(datetimeStr string) (time.Time, error) {
	return time.Parse(DateTimeFormat, datetimeStr)
}

// FormatDate formats a time to date string "2006-01-02"
func FormatDate(t time.Time) string {
	return t.Format(DateFormat)
}

// FormatDateTime formats a time to datetime string "2006-01-02 15:04:05"
func FormatDateTime(t time.Time) string {
	return t.Format(DateTimeFormat)
}

// StartOfDay returns the start of the day (00:00:00)
func StartOfDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 0, 0, 0, 0, t.Location())
}

// EndOfDay returns the end of the day (23:59:59.999999999)
func EndOfDay(t time.Time) time.Time {
	year, month, day := t.Date()
	return time.Date(year, month, day, 23, 59, 59, 999999999, t.Location())
}

// StartOfWeek returns the start of the week (Monday)
func StartOfWeek(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7 // Sunday becomes 7
	}
	daysFromMonday := weekday - 1
	return StartOfDay(t.AddDate(0, 0, -daysFromMonday))
}

// EndOfWeek returns the end of the week (Sunday)
func EndOfWeek(t time.Time) time.Time {
	weekday := int(t.Weekday())
	if weekday == 0 {
		weekday = 7
	}
	daysToSunday := 7 - weekday
	return EndOfDay(t.AddDate(0, 0, daysToSunday))
}

// StartOfMonth returns the start of the month
func StartOfMonth(t time.Time) time.Time {
	year, month, _ := t.Date()
	return time.Date(year, month, 1, 0, 0, 0, 0, t.Location())
}

// EndOfMonth returns the end of the month
func EndOfMonth(t time.Time) time.Time {
	year, month, _ := t.Date()
	nextMonth := month + 1
	if nextMonth > 12 {
		nextMonth = 1
		year++
	}
	return time.Date(year, nextMonth, 1, 0, 0, 0, 0, t.Location()).Add(-time.Nanosecond)
}

// IsToday checks if the given time is today
func IsToday(t time.Time) bool {
	now := Now()
	return FormatDate(t) == FormatDate(now)
}

// IsThisWeek checks if the given time is in this week
func IsThisWeek(t time.Time) bool {
	now := Now()
	weekStart := StartOfWeek(now)
	weekEnd := EndOfWeek(now)
	return t.After(weekStart) && t.Before(weekEnd) || t.Equal(weekStart) || t.Equal(weekEnd)
}

// IsThisMonth checks if the given time is in this month
func IsThisMonth(t time.Time) bool {
	now := Now()
	return t.Year() == now.Year() && t.Month() == now.Month()
}

// AddDays adds days to a time
func AddDays(t time.Time, days int) time.Time {
	return t.AddDate(0, 0, days)
}

// AddMonths adds months to a time
func AddMonths(t time.Time, months int) time.Time {
	return t.AddDate(0, months, 0)
}

// AddYears adds years to a time
func AddYears(t time.Time, years int) time.Time {
	return t.AddDate(years, 0, 0)
}

// DaysBetween calculates the number of days between two times
func DaysBetween(t1, t2 time.Time) int {
	diff := t2.Sub(t1)
	return int(diff.Hours() / 24)
}

// CalculateWeekNumber returns week number relative to cycle start (1-based).
func CalculateWeekNumber(cycleStart, checkinDate time.Time) int {
	start := cycleStart.Truncate(24 * time.Hour)
	check := checkinDate.Truncate(24 * time.Hour)
	days := int(check.Sub(start).Hours() / 24)
	if days < 0 {
		days = 0
	}
	return (days / 7) + 1
}
