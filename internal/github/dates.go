package github

import "time"

// dayLayout is the ISO calendar-date format accepted for from/to inputs.
const dayLayout = "2006-01-02"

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
