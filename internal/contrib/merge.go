package contrib

import "sort"

// SortRepositories orders repositories by total contributions descending, then
// by name ascending for a stable, deterministic result. Shared by the single-
// window mapper and the multi-window merge so both emit the same ordering.
func SortRepositories(repos []Repository) {
	sort.Slice(repos, func(i, j int) bool {
		if repos[i].Total != repos[j].Total {
			return repos[i].Total > repos[j].Total
		}
		return repos[i].NameWithOwner < repos[j].NameWithOwner
	})
}

// Merge combines per-window results (in chronological order) into a single
// result spanning the whole range. Totals are summed, repositories are unioned
// by name with their counts added, and calendars are concatenated. The result's
// Range spans the first window's start to the last window's end, with Segments
// set to the number of windows merged.
//
// Merge assumes the windows tile the requested range without gaps or overlap,
// which is how splitRange produces them. It returns nil for an empty slice.
func Merge(results []*Result) *Result {
	if len(results) == 0 {
		return nil
	}

	merged := &Result{User: results[0].User}
	byName := map[string]*Repository{}

	for _, r := range results {
		merged.Totals.Commits += r.Totals.Commits
		merged.Totals.Issues += r.Totals.Issues
		merged.Totals.PullRequests += r.Totals.PullRequests
		merged.Totals.Reviews += r.Totals.Reviews
		merged.Totals.RepositoriesCreated += r.Totals.RepositoriesCreated
		merged.Totals.RestrictedPrivate += r.Totals.RestrictedPrivate
		merged.Totals.CalendarTotal += r.Totals.CalendarTotal

		if r.Meta.PrivateContributionsIncluded {
			merged.Meta.PrivateContributionsIncluded = true
		}

		merged.Calendar = append(merged.Calendar, r.Calendar...)

		for i := range r.Repositories {
			src := r.Repositories[i]
			dst, ok := byName[src.NameWithOwner]
			if !ok {
				cp := src
				byName[src.NameWithOwner] = &cp
				continue
			}
			dst.Commits += src.Commits
			dst.PullRequests += src.PullRequests
			dst.Issues += src.Issues
			dst.Reviews += src.Reviews
			dst.Total += src.Total
			if src.ViewerIsOwner {
				dst.ViewerIsOwner = true
			}
		}
	}

	repos := make([]Repository, 0, len(byName))
	for _, r := range byName {
		repos = append(repos, *r)
	}
	SortRepositories(repos)
	merged.Repositories = repos

	merged.Range = Range{
		From:     results[0].Range.From,
		To:       results[len(results)-1].Range.To,
		Segments: len(results),
	}
	merged.Meta.Segments = len(results)
	merged.Meta.Caveats = StandardCaveats()

	return merged
}
