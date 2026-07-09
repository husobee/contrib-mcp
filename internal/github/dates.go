package github

import (
	"fmt"
	"time"
)

// dayLayout is the ISO calendar-date format accepted for from/to inputs.
const dayLayout = "2006-01-02"

// splitRange tiles [from, to] into consecutive windows each spanning at most one
// year, the per-query cap GitHub enforces on contributionsCollection. Windows
// are inclusive day ranges with no gaps or overlap. A single window is returned
// when the range already fits within a year.
func splitRange(from, to string) ([][2]string, error) {
	start, err := time.Parse(dayLayout, from)
	if err != nil {
		return nil, fmt.Errorf("invalid from date %q: %w", from, err)
	}
	end, err := time.Parse(dayLayout, to)
	if err != nil {
		return nil, fmt.Errorf("invalid to date %q: %w", to, err)
	}
	if end.Before(start) {
		return nil, fmt.Errorf("to date %q is before from date %q", to, from)
	}

	var windows [][2]string
	for !start.After(end) {
		// One year minus a day keeps the day-inclusive span under the API's
		// one-year limit even across a leap year (the "to" bound resolves to
		// 23:59:59, still strictly before start + 1 year).
		winEnd := start.AddDate(1, 0, 0).AddDate(0, 0, -1)
		if winEnd.After(end) {
			winEnd = end
		}
		windows = append(windows, [2]string{start.Format(dayLayout), winEnd.Format(dayLayout)})
		start = winEnd.AddDate(0, 0, 1)
	}
	return windows, nil
}

// parseDay parses an ISO date (YYYY-MM-DD) into a UTC timestamp. When endOfDay
// is true the time is set to the last second of the day so the "to" bound is
// inclusive; otherwise it is the start of the day.
func parseDay(s string, endOfDay bool) (time.Time, error) {
	t, err := time.Parse(dayLayout, s)
	if err != nil {
		return time.Time{}, err
	}
	if endOfDay {
		return t.Add(24*time.Hour - time.Second), nil
	}
	return t, nil
}
