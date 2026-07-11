package contrib

import "testing"

func TestSortRepositories(t *testing.T) {
	repos := []Repository{
		{NameWithOwner: "b/low", Total: 1},
		{NameWithOwner: "a/high", Total: 10},
		{NameWithOwner: "a/tie", Total: 5},
		{NameWithOwner: "b/tie", Total: 5},
	}
	SortRepositories(repos)

	want := []string{"a/high", "a/tie", "b/tie", "b/low"}
	for i, w := range want {
		if repos[i].NameWithOwner != w {
			t.Errorf("position %d = %q, want %q", i, repos[i].NameWithOwner, w)
		}
	}
}

func TestMergeSumsAndUnions(t *testing.T) {
	w1 := &Result{
		User:  User{Login: "octocat"},
		Range: Range{From: "2023-01-01", To: "2023-12-31", Segments: 1},
		Totals: Totals{
			Commits: 10, Issues: 1, PullRequests: 2, Reviews: 3,
			RepositoriesCreated: 1, RestrictedPrivate: 4, CalendarTotal: 16,
		},
		Repositories: []Repository{
			{NameWithOwner: "octocat/hello", Commits: 10, Total: 10, ViewerIsOwner: true},
		},
		Calendar: []CalendarDay{{Date: "2023-12-31", Count: 2}},
		Meta:     Meta{PrivateContributionsIncluded: false, Segments: 1},
	}
	w2 := &Result{
		User:  User{Login: "octocat"},
		Range: Range{From: "2024-01-01", To: "2024-06-30", Segments: 1},
		Totals: Totals{
			Commits: 5, Issues: 0, PullRequests: 1, Reviews: 0,
			RepositoriesCreated: 0, RestrictedPrivate: 1, CalendarTotal: 6,
		},
		Repositories: []Repository{
			// same repo as w1 -> counts add
			{NameWithOwner: "octocat/hello", Commits: 5, Total: 5, ViewerIsOwner: true},
			// new repo, larger total -> sorts first
			{NameWithOwner: "other/big", Commits: 20, Total: 20},
		},
		Calendar: []CalendarDay{{Date: "2024-01-01", Count: 1}},
		Meta:     Meta{PrivateContributionsIncluded: true, Segments: 1},
	}

	got := Merge([]*Result{w1, w2})

	if got.Range.From != "2023-01-01" || got.Range.To != "2024-06-30" || got.Range.Segments != 2 {
		t.Errorf("range = %+v, want span 2023-01-01..2024-06-30 segments 2", got.Range)
	}
	if got.Meta.Segments != 2 {
		t.Errorf("meta.Segments = %d, want 2", got.Meta.Segments)
	}
	if !got.Meta.PrivateContributionsIncluded {
		t.Error("PrivateContributionsIncluded should be true if any window has it")
	}
	if len(got.Meta.Caveats) == 0 {
		t.Error("merged result should carry standard caveats")
	}

	wantTotals := Totals{
		Commits: 15, Issues: 1, PullRequests: 3, Reviews: 3,
		RepositoriesCreated: 1, RestrictedPrivate: 5, CalendarTotal: 22,
	}
	if got.Totals != wantTotals {
		t.Errorf("totals = %+v, want %+v", got.Totals, wantTotals)
	}

	// Calendar concatenated in window order.
	if len(got.Calendar) != 2 || got.Calendar[0].Date != "2023-12-31" || got.Calendar[1].Date != "2024-01-01" {
		t.Errorf("calendar = %+v", got.Calendar)
	}

	// Repos unioned: octocat/hello counts added (15), sorted after other/big (20).
	if len(got.Repositories) != 2 {
		t.Fatalf("want 2 repos, got %d", len(got.Repositories))
	}
	if got.Repositories[0].NameWithOwner != "other/big" || got.Repositories[0].Total != 20 {
		t.Errorf("repo[0] = %+v", got.Repositories[0])
	}
	hello := got.Repositories[1]
	if hello.NameWithOwner != "octocat/hello" || hello.Commits != 15 || hello.Total != 15 || !hello.ViewerIsOwner {
		t.Errorf("repo[1] = %+v", hello)
	}
}

func TestMergeEmpty(t *testing.T) {
	if got := Merge(nil); got != nil {
		t.Errorf("Merge(nil) = %+v, want nil", got)
	}
}
