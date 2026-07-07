# contrib-mcp

An MCP server that returns a GitHub user's contributions over a time range as
structured data, plus a skill that reasons about impact from that data.

The server exposes one tool, `get_user_contributions`, which wraps GitHub's
GraphQL `contributionsCollection`. It returns facts only — totals, a per-repository
breakdown, and an optional daily calendar — with no impact scoring. Judgment lives
in the companion skill.

See [`SCHEMA.md`](./SCHEMA.md) for the tool's output shape.

## Status

Early scaffold. Under active construction — see the build plan.

## Configuration

Requires a GitHub personal access token in the environment:

```sh
export GITHUB_TOKEN=ghp_...
```

## Build

```sh
go build ./...
```
