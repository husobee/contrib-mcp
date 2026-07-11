package github

import (
	"testing"

	"github.com/shurcooL/githubv4"
)

// repoContrib builds one *ByRepository entry for a test query.
func repoContrib(name, owner string, fork, private bool, stars int, lang string, count int) repoContribution {
	var rc repoContribution
	rc.Repository.NameWithOwner = githubv4.String(name)
	rc.Repository.IsFork = githubv4.Boolean(fork)
	rc.Repository.IsPrivate = githubv4.Boolean(private)
	rc.Repository.StargazerCount = githubv4.Int(stars)
	rc.Repository.PrimaryLanguage.Name = githubv4.String(lang)
	rc.Repository.Owner.Login = githubv4.String(owner)
	rc.Contributions.TotalCount = githubv4.Int(count)
	return rc
}

func TestMapWindow(t *testing.T) {
	var q contributionsQuery
	q.User.Login = "octocat"
	q.User.Name = "The Octocat"
	q.User.ID = "U_123"

	cc := &q.User.ContributionsCollection
	cc.TotalCommitContributions = 10
	cc.TotalIssueContributions = 2
	cc.TotalPullRequestContributions = 3
	cc.TotalPullRequestReviewContributions = 4
	cc.TotalRepositoryContributions = 1
	cc.RestrictedContributionsCount = 5

	cc.ContributionCalendar.TotalContributions = 20
	cc.ContributionCalendar.Weeks = make([]struct {
		ContributionDays []struct {
			Date              githubv4.String
			ContributionCount githubv4.Int
		}
	}, 1)
	cc.ContributionCalendar.Weeks[0].ContributionDays = []struct {
		Date              githubv4.String
		ContributionCount githubv4.Int
	}{
		{Date: "2025-01-01", ContributionCount: 3},
		{Date: "2025-01-02", ContributionCount: 0},
	}

	// octocat owns hello; other/big is someone else's, higher total.
	cc.CommitContributionsByRepository = []repoContribution{
		repoContrib("octocat/hello", "octocat", false, false, 100, "Go", 6),
		repoContrib("other/big", "other", false, false, 5000, "Rust", 4),
	}
	cc.PullRequestContributionsByRepository = []repoContribution{
		repoContrib("other/big", "other", false, false, 5000, "Rust", 3),
	}
	cc.IssueContributionsByRepository = []repoContribution{
		repoContrib("octocat/hello", "octocat", false, false, 100, "Go", 2),
	}
	cc.PullRequestReviewContributionsByRepository = []repoContribution{
		repoContrib("other/big", "other", false, false, 5000, "Rust", 4),
	}

	res := mapWindow("octocat", "2025-01-01", "2025-12-31", &q)

	if res.User.Login != "octocat" || res.User.Name != "The Octocat" || res.User.ID != "U_123" {
		t.Errorf("user = %+v", res.User)
	}
	if res.Totals.Commits != 10 || res.Totals.Issues != 2 || res.Totals.PullRequests != 3 ||
		res.Totals.Reviews != 4 || res.Totals.RepositoriesCreated != 1 ||
		res.Totals.RestrictedPrivate != 5 || res.Totals.CalendarTotal != 20 {
		t.Errorf("totals = %+v", res.Totals)
	}
	if res.Range.Segments != 1 || res.Meta.Segments != 1 {
		t.Errorf("segments should be 1, got range=%d meta=%d", res.Range.Segments, res.Meta.Segments)
	}
	if res.Meta.PrivateContributionsIncluded {
		t.Error("no private repos present, PrivateContributionsIncluded should be false")
	}
	if len(res.Calendar) != 2 || res.Calendar[0].Date != "2025-01-01" || res.Calendar[0].Count != 3 {
		t.Errorf("calendar = %+v", res.Calendar)
	}

	if len(res.Repositories) != 2 {
		t.Fatalf("want 2 repos, got %d: %+v", len(res.Repositories), res.Repositories)
	}
	// Sorted by total desc: other/big (11) before octocat/hello (8).
	big := res.Repositories[0]
	if big.NameWithOwner != "other/big" || big.Total != 11 ||
		big.Commits != 4 || big.PullRequests != 3 || big.Reviews != 4 || big.ViewerIsOwner {
		t.Errorf("repo[0] = %+v", big)
	}
	hello := res.Repositories[1]
	if hello.NameWithOwner != "octocat/hello" || hello.Total != 8 ||
		hello.Commits != 6 || hello.Issues != 2 || !hello.ViewerIsOwner {
		t.Errorf("repo[1] = %+v", hello)
	}
}
