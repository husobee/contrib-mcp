// Package contrib defines the structured output of the get_user_contributions
// tool and the logic to fetch and assemble it. The types here mirror SCHEMA.md:
// they carry facts only — no impact scoring — so a downstream skill can reason
// over them without a second API call.
package contrib

// Result is the complete tool output for one query.
type Result struct {
	User         User         `json:"user"`
	Range        Range        `json:"range"`
	Totals       Totals       `json:"totals"`
	Repositories []Repository `json:"repositories"`
	// Calendar is omitted entirely when the caller sets includeCalendar=false.
	Calendar []CalendarDay `json:"calendar,omitempty"`
	Meta     Meta          `json:"meta"`
}

// User identifies the GitHub account the contributions belong to.
type User struct {
	Login string `json:"login"`
	Name  string `json:"name,omitempty"` // may be empty
	ID    string `json:"id"`
}

// Range echoes the requested window and how many sub-queries were merged to
// cover it (GitHub caps contributionsCollection at one year per query).
type Range struct {
	From     string `json:"from"` // ISO date, inclusive
	To       string `json:"to"`   // ISO date, inclusive
	Segments int    `json:"segments"`
}

// Totals are account-wide counts across the whole range.
type Totals struct {
	Commits             int `json:"commits"`
	Issues              int `json:"issues"`
	PullRequests        int `json:"pullRequests"`
	Reviews             int `json:"reviews"`
	RepositoriesCreated int `json:"repositoriesCreated"`
	// RestrictedPrivate counts contributions to private repos this token cannot
	// see. Opaque — no per-repo detail is available for them.
	RestrictedPrivate int `json:"restrictedPrivate"`
	// CalendarTotal is GitHub's canonical contribution figure (the green-graph
	// total). It may not equal the sum of the type counts above.
	CalendarTotal int `json:"calendarTotal"`
}

// Repository is one repo's contribution breakdown, merged across all four
// contribution types, plus context signals the impact skill weighs.
type Repository struct {
	NameWithOwner   string `json:"nameWithOwner"`
	IsFork          bool   `json:"isFork"`
	IsPrivate       bool   `json:"isPrivate"`
	ViewerIsOwner   bool   `json:"viewerIsOwner"`
	Stars           int    `json:"stars"`
	PrimaryLanguage string `json:"primaryLanguage,omitempty"` // may be empty

	Commits      int `json:"commits"`
	PullRequests int `json:"pullRequests"`
	Issues       int `json:"issues"`
	Reviews      int `json:"reviews"`
	Total        int `json:"total"` // sum of this repo's four counts
}

// CalendarDay is one day of the contribution calendar. Zero-count days are
// included so gaps are visible without reconstructing the series.
type CalendarDay struct {
	Date  string `json:"date"` // ISO date
	Count int    `json:"count"`
}

// Meta records provenance and the honest caveats about what the numbers mean.
type Meta struct {
	PrivateContributionsIncluded bool     `json:"privateContributionsIncluded"`
	Segments                     int      `json:"segments"`
	Caveats                      []string `json:"caveats"`
}
