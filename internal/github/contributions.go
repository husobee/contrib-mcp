package github

import (
	"context"
	"fmt"

	"github.com/husobee/contrib-mcp/internal/contrib"
	"github.com/shurcooL/githubv4"
)

// maxReposPerType is the cap GitHub applies to each *ByRepository breakdown.
// 100 is the API maximum for these connections.
const maxReposPerType = 100

// repoContribution is the shared shape of every *ByRepository entry: a repo plus
// a single contribution count of one type. All four breakdowns select the same
// fields, so they share this Go type.
type repoContribution struct {
	Repository struct {
		NameWithOwner   githubv4.String
		IsFork          githubv4.Boolean
		IsPrivate       githubv4.Boolean
		StargazerCount  githubv4.Int
		PrimaryLanguage struct {
			Name githubv4.String
		}
		Owner struct {
			Login githubv4.String
		}
	}
	Contributions struct {
		TotalCount githubv4.Int
	}
}

// contributionsQuery is the typed GraphQL query for one ≤1-year window.
type contributionsQuery struct {
	User struct {
		Login                   githubv4.String
		Name                    githubv4.String
		ID                      githubv4.ID
		ContributionsCollection struct {
			TotalCommitContributions            githubv4.Int
			TotalIssueContributions             githubv4.Int
			TotalPullRequestContributions       githubv4.Int
			TotalPullRequestReviewContributions githubv4.Int
			TotalRepositoryContributions        githubv4.Int
			RestrictedContributionsCount        githubv4.Int
			ContributionCalendar                struct {
				TotalContributions githubv4.Int
				Weeks              []struct {
					ContributionDays []struct {
						Date              githubv4.String
						ContributionCount githubv4.Int
					}
				}
			}
			CommitContributionsByRepository            []repoContribution `graphql:"commitContributionsByRepository(maxRepositories: 100)"`
			PullRequestContributionsByRepository       []repoContribution `graphql:"pullRequestContributionsByRepository(maxRepositories: 100)"`
			IssueContributionsByRepository             []repoContribution `graphql:"issueContributionsByRepository(maxRepositories: 100)"`
			PullRequestReviewContributionsByRepository []repoContribution `graphql:"pullRequestReviewContributionsByRepository(maxRepositories: 100)"`
		} `graphql:"contributionsCollection(from: $from, to: $to)"`
	} `graphql:"user(login: $login)"`
}

// Fetch retrieves a user's contributions across an arbitrary range. It splits
// ranges longer than a year into ≤1-year windows, queries each, and merges them
// into a single result with Meta.Segments set to the window count.
func (c *Client) Fetch(ctx context.Context, login, from, to string) (*contrib.Result, error) {
	windows, err := splitRange(from, to)
	if err != nil {
		return nil, err
	}
	results := make([]*contrib.Result, 0, len(windows))
	for _, w := range windows {
		r, err := c.FetchWindow(ctx, login, w[0], w[1])
		if err != nil {
			return nil, err
		}
		results = append(results, r)
	}
	return contrib.Merge(results), nil
}

// FetchWindow queries one contribution window (which must be ≤1 year — the API's
// per-query cap) and maps the response into a contrib.Result with Segments=1.
// Merging multiple windows into a longer range is a separate concern.
func (c *Client) FetchWindow(ctx context.Context, login, from, to string) (*contrib.Result, error) {
	fromTime, err := parseDay(from, false)
	if err != nil {
		return nil, fmt.Errorf("invalid from date %q: %w", from, err)
	}
	toTime, err := parseDay(to, true)
	if err != nil {
		return nil, fmt.Errorf("invalid to date %q: %w", to, err)
	}

	var q contributionsQuery
	vars := map[string]interface{}{
		"login": githubv4.String(login),
		"from":  githubv4.DateTime{Time: fromTime},
		"to":    githubv4.DateTime{Time: toTime},
	}
	if err := c.gql.Query(ctx, &q, vars); err != nil {
		return nil, fmt.Errorf("querying contributions for %q: %w", login, err)
	}

	return mapWindow(login, from, to, &q), nil
}

// mapWindow assembles a single-window contrib.Result from a query response.
func mapWindow(login, from, to string, q *contributionsQuery) *contrib.Result {
	cc := q.User.ContributionsCollection

	id, _ := q.User.ID.(string)
	res := &contrib.Result{
		User: contrib.User{
			Login: string(q.User.Login),
			Name:  string(q.User.Name),
			ID:    id,
		},
		Range: contrib.Range{From: from, To: to, Segments: 1},
		Totals: contrib.Totals{
			Commits:             int(cc.TotalCommitContributions),
			Issues:              int(cc.TotalIssueContributions),
			PullRequests:        int(cc.TotalPullRequestContributions),
			Reviews:             int(cc.TotalPullRequestReviewContributions),
			RepositoriesCreated: int(cc.TotalRepositoryContributions),
			RestrictedPrivate:   int(cc.RestrictedContributionsCount),
			CalendarTotal:       int(cc.ContributionCalendar.TotalContributions),
		},
	}

	res.Repositories = mapRepositories(login, q)
	res.Calendar = mapCalendar(q)

	anyPrivate := false
	for _, r := range res.Repositories {
		if r.IsPrivate {
			anyPrivate = true
			break
		}
	}
	res.Meta = contrib.Meta{
		PrivateContributionsIncluded: anyPrivate,
		Segments:                     1,
		Caveats:                      contrib.StandardCaveats(),
	}

	return res
}

// mapRepositories merges the four per-type breakdowns into one entry per repo,
// keyed by nameWithOwner, and sorts by total contributions descending.
func mapRepositories(login string, q *contributionsQuery) []contrib.Repository {
	cc := q.User.ContributionsCollection
	byName := map[string]*contrib.Repository{}

	// get returns the entry for a repo, creating it (with metadata) on first sight.
	get := func(rc repoContribution) *contrib.Repository {
		name := string(rc.Repository.NameWithOwner)
		r, ok := byName[name]
		if !ok {
			r = &contrib.Repository{
				NameWithOwner:   name,
				IsFork:          bool(rc.Repository.IsFork),
				IsPrivate:       bool(rc.Repository.IsPrivate),
				ViewerIsOwner:   string(rc.Repository.Owner.Login) == login,
				Stars:           int(rc.Repository.StargazerCount),
				PrimaryLanguage: string(rc.Repository.PrimaryLanguage.Name),
			}
			byName[name] = r
		}
		return r
	}

	for _, rc := range cc.CommitContributionsByRepository {
		get(rc).Commits = int(rc.Contributions.TotalCount)
	}
	for _, rc := range cc.PullRequestContributionsByRepository {
		get(rc).PullRequests = int(rc.Contributions.TotalCount)
	}
	for _, rc := range cc.IssueContributionsByRepository {
		get(rc).Issues = int(rc.Contributions.TotalCount)
	}
	for _, rc := range cc.PullRequestReviewContributionsByRepository {
		get(rc).Reviews = int(rc.Contributions.TotalCount)
	}

	repos := make([]contrib.Repository, 0, len(byName))
	for _, r := range byName {
		r.Total = r.Commits + r.PullRequests + r.Issues + r.Reviews
		repos = append(repos, *r)
	}
	contrib.SortRepositories(repos)
	return repos
}

// mapCalendar flattens the week/day matrix into a flat daily series, keeping
// zero-count days so gaps stay visible.
func mapCalendar(q *contributionsQuery) []contrib.CalendarDay {
	var days []contrib.CalendarDay
	for _, w := range q.User.ContributionsCollection.ContributionCalendar.Weeks {
		for _, d := range w.ContributionDays {
			days = append(days, contrib.CalendarDay{
				Date:  string(d.Date),
				Count: int(d.ContributionCount),
			})
		}
	}
	return days
}
