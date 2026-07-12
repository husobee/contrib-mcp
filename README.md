# contrib-mcp

An MCP server that returns a GitHub user's contributions over a time range as
structured data, plus a companion skill that reasons about **impact** from that
data.

The design is a deliberate two-layer split:

- **The server** exposes one tool, `get_user_contributions`, wrapping GitHub's
  GraphQL `contributionsCollection`. It returns **facts only** — totals, a
  per-repository breakdown, and an optional daily calendar — with no impact scoring.
- **The skill** (`skills/contribution-impact`) consumes that output and supplies the
  judgment: weighing repo context, contribution-type mix, and temporal shape, while
  carrying the data's caveats forward.

Keeping judgment out of the tool keeps its output trustworthy and reusable.

## Configuration

The server needs a GitHub personal access token — GitHub's GraphQL API requires
authentication even for public contribution data.

```sh
export GITHUB_TOKEN=ghp_...
```

A classic token with `read:user` (and `repo` if you want private-repo detail the
token can see) is sufficient.

## Build

```sh
go build -o contrib-mcp .
```

## Register with an MCP client

Point your client at the built binary over stdio, passing the token through the
environment. For example, in an `mcpServers` configuration block:

```json
{
  "mcpServers": {
    "contrib": {
      "command": "/path/to/contrib-mcp",
      "env": { "GITHUB_TOKEN": "ghp_..." }
    }
  }
}
```

## The `get_user_contributions` tool

| Argument          | Type    | Required | Description                                  |
| ----------------- | ------- | -------- | -------------------------------------------- |
| `login`           | string  | yes      | GitHub username.                             |
| `from`            | string  | yes      | Start date, inclusive, ISO `YYYY-MM-DD`.     |
| `to`              | string  | yes      | End date, inclusive, ISO `YYYY-MM-DD`.       |
| `includeCalendar` | boolean | no       | Include the daily calendar. Default `true`.  |

Ranges longer than a year are split into ≤1-year windows (GitHub's per-query cap)
and merged transparently; `range.segments` reports how many windows were combined.

### Example output (trimmed)

```jsonc
{
  "user": { "login": "octocat", "name": "The Octocat", "id": "MDQ6VXNlcjE=" },
  "range": { "from": "2025-01-01", "to": "2025-12-31", "segments": 1 },
  "totals": {
    "commits": 1234, "issues": 45, "pullRequests": 89, "reviews": 67,
    "repositoriesCreated": 5, "restrictedPrivate": 12, "calendarTotal": 1440
  },
  "repositories": [
    {
      "nameWithOwner": "org/project", "isFork": false, "isPrivate": false,
      "viewerIsOwner": false, "stars": 3400, "primaryLanguage": "Go",
      "commits": 120, "pullRequests": 8, "issues": 3, "reviews": 15, "total": 146
    }
  ],
  "calendar": [ { "date": "2025-01-01", "count": 4 } ],
  "meta": { "privateContributionsIncluded": false, "segments": 1, "caveats": [ "..." ] }
}
```

See [`SCHEMA.md`](./SCHEMA.md) for the full output shape and field-by-field notes.

## What counts as a contribution

The numbers follow GitHub's contribution-graph rules, so they can differ from a
naive commit count. Notably:

- Commits to non-default branches, to forks, and commits whose author email is not
  linked to the account are **excluded**.
- `restrictedPrivate` is an opaque count of contributions to private repos the token
  cannot see — no per-repo detail is available for them.
- `calendarTotal` is GitHub's canonical figure and may not equal the sum of the type
  counts.
- Date boundaries use GitHub's default timezone handling; no timezone normalization
  is applied (a known simplification).

Every result echoes the relevant caveats in `meta.caveats`.

## The impact skill

`skills/contribution-impact/SKILL.md` reads this tool's output and produces a
grounded, qualified read on impact — leading with *where* the work landed rather
than raw volume, and never inventing a single "impact score." Install it wherever
your client loads skills from.

## Development

```sh
go test ./...   # unit tests: mapping, range split/merge, validation, handler
go vet ./...
```
