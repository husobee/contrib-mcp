# `get_user_contributions` — Output Schema

Design principle: the tool returns **complete, structured facts with no judgment**.
The downstream impact skill reasons over this output and must never need a second
API call. When in doubt, return the data and let the skill decide what matters.

Backbone: GitHub GraphQL `user.contributionsCollection(from, to)`.

## Input

```jsonc
{
  "login": "octocat",           // required — GitHub username
  "from": "2025-01-01",         // required — ISO date, inclusive
  "to":   "2025-12-31",         // required — ISO date, inclusive
  "includeCalendar": true       // optional, default true — daily series (~365 pts)
}
```

Notes:
- The GraphQL window caps at **1 year**. If `to - from > 365d`, the tool splits the
  range into ≤1y segments, queries each, and merges. Surfaced in `meta.segments`.
- No timezone handling for now (deliberate — see `meta.caveats`).

## Output

```jsonc
{
  "user": {
    "login": "octocat",
    "name": "The Octocat",           // may be null
    "id": "MDQ6VXNlcjE="
  },

  "range": {
    "from": "2025-01-01",
    "to":   "2025-12-31",
    "segments": 1                    // how many sub-queries were merged
  },

  "totals": {
    "commits": 1234,
    "issues": 45,
    "pullRequests": 89,
    "reviews": 67,
    "repositoriesCreated": 5,        // new repos created in range
    "restrictedPrivate": 12,         // contributions to private repos the token
                                     //   CANNOT see (opaque count, no detail)
    "calendarTotal": 1440            // GitHub's canonical "contributions" number
                                     //   (the green-graph total). May NOT equal the
                                     //   sum of the type counts above — see caveats.
  },

  // Per-repo breakdown, merging all four contribution types. This is the richest
  // signal for the impact skill: WHERE the work landed, not just how much.
  "repositories": [
    {
      "nameWithOwner": "torvalds/linux",
      "isFork": false,
      "isPrivate": false,
      "viewerIsOwner": false,        // did the user own the repo?
      "stars": 34000,                // context: toy repo vs. major project
      "primaryLanguage": "C",        // may be null
      "commits": 120,
      "pullRequests": 8,
      "issues": 3,
      "reviews": 15,
      "total": 146                   // sum of this repo's four counts
    }
    // ... sorted by total desc
  ],

  // Daily series — omitted entirely when includeCalendar=false.
  // Enables sustained-vs-bursty reasoning. Zero-count days included so the
  // skill can see gaps without reconstructing the calendar.
  "calendar": [
    { "date": "2025-01-01", "count": 4 },
    { "date": "2025-01-02", "count": 0 }
    // ...
  ],

  "meta": {
    "privateContributionsIncluded": false,  // did the token surface private repo detail?
    "segments": 1,
    "caveats": [
      "Counts follow GitHub's contribution-graph rules: excludes commits to non-default branches, forks, and commits whose author email is not linked to the account.",
      "restrictedPrivate is an opaque count of contributions to private repos this token cannot see; no per-repo detail is available for them.",
      "calendarTotal is GitHub's canonical figure and may differ from the sum of type counts.",
      "Date boundaries use GitHub's default timezone handling; no timezone normalization is applied (known simplification)."
    ]
  }
}
```

## Design decisions

- **No impact scoring, no filtering.** The tool never drops a repo it deems
  unimportant or computes a quality number. Return everything; the skill judges.
- **Schema built for the consumer.** `repositories[]` carries context signals
  (stars, isFork, viewerIsOwner, language) precisely so the impact skill can weigh
  "10 commits to a toy fork" against "10 commits to a major shared project"
  without a follow-up lookup.
- **Type mix preserved.** commits / PRs / issues / reviews are kept separate at
  every level — a review signals something different from a commit.
- **Honest about gaps.** `restrictedPrivate`, the calendar-vs-sum discrepancy, and
  the timezone punt are all named in `meta.caveats` rather than hidden.
```
