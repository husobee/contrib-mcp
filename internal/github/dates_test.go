package github

import (
	"testing"
	"time"
)

func TestSplitRange(t *testing.T) {
	tests := []struct {
		name string
		from string
		to   string
		want [][2]string
	}{
		{
			name: "within a year is a single window",
			from: "2025-01-01",
			to:   "2025-06-30",
			want: [][2]string{{"2025-01-01", "2025-06-30"}},
		},
		{
			name: "exactly one window at the year boundary",
			from: "2025-01-01",
			to:   "2025-12-31",
			want: [][2]string{{"2025-01-01", "2025-12-31"}},
		},
		{
			name: "multi-year tiles into consecutive windows",
			from: "2023-01-01",
			to:   "2025-03-01",
			want: [][2]string{
				{"2023-01-01", "2023-12-31"},
				{"2024-01-01", "2024-12-31"},
				{"2025-01-01", "2025-03-01"},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := splitRange(tt.from, tt.to)
			if err != nil {
				t.Fatalf("splitRange(%q,%q) unexpected error: %v", tt.from, tt.to, err)
			}
			if len(got) != len(tt.want) {
				t.Fatalf("got %d windows %v, want %d %v", len(got), got, len(tt.want), tt.want)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("window %d = %v, want %v", i, got[i], tt.want[i])
				}
			}
			assertContiguousUnderOneYear(t, got)
		})
	}
}

func TestSplitRangeErrors(t *testing.T) {
	if _, err := splitRange("2025-12-31", "2025-01-01"); err == nil {
		t.Error("reversed range: expected error, got nil")
	}
	if _, err := splitRange("nope", "2025-01-01"); err == nil {
		t.Error("bad from: expected error, got nil")
	}
	if _, err := splitRange("2025-01-01", "nope"); err == nil {
		t.Error("bad to: expected error, got nil")
	}
}

// assertContiguousUnderOneYear checks windows have no gaps/overlaps and each
// day-inclusive span stays strictly under one year (the API's per-query cap).
func assertContiguousUnderOneYear(t *testing.T, windows [][2]string) {
	t.Helper()
	const layout = "2006-01-02"
	for i, w := range windows {
		start, _ := time.Parse(layout, w[0])
		end, _ := time.Parse(layout, w[1])
		// End of the "to" day, as FetchWindow resolves it.
		endInstant := end.Add(24*time.Hour - time.Second)
		if !endInstant.Before(start.AddDate(1, 0, 0)) {
			t.Errorf("window %d %v spans one year or more", i, w)
		}
		if i > 0 {
			prevEnd, _ := time.Parse(layout, windows[i-1][1])
			if !start.Equal(prevEnd.AddDate(0, 0, 1)) {
				t.Errorf("window %d starts %v, expected day after previous end %v", i, w[0], windows[i-1][1])
			}
		}
	}
}
