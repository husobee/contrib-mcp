---
name: contribution-impact
description: Assess the impact of a GitHub user's contributions over a time period. Use when someone asks how impactful, active, or significant a contributor's work has been — not just how much they did. Fetches structured contribution data via the get_user_contributions MCP tool, then reasons about what the numbers mean in context.
---

# Contribution Impact

Turn raw GitHub contribution counts into a grounded, honest read on **impact** —
what the work actually amounted to, not just its volume. The `get_user_contributions`
tool returns facts with no judgment; this skill supplies the judgment.

## 1. Gather the data

Call the `get_user_contributions` MCP tool with `login`, `from`, and `to`
(ISO `YYYY-MM-DD`). Keep `includeCalendar` on (default) — the daily series drives
the sustained-vs-bursty read below.

If the user gives a fuzzy range ("last year", "since they joined"), resolve it to
concrete dates first. For ranges over a year the tool splits and merges
automatically; note `range.segments` so you know how wide a window you're judging.

## 2. Interpret, don't just report

Volume is the weakest signal. Weigh these, in roughly this order:

- **Where the work landed** (`repositories[]`). Contributions to a large, shared,
  externally-owned project (`viewerIsOwner: false`, high `stars`, not a fork) carry
  more weight than the same volume in the user's own toy repos or forks. Lead with
  *where*, then *how much*.
- **Type mix** (`commits` / `pullRequests` / `issues` / `reviews`). Reviews and
  merged PRs signal collaboration and trust; a wall of commits to a solo repo does
  not. A contributor who reviews heavily is shaping others' work — call that out.
- **Breadth vs. depth.** Many repos touched lightly reads differently from deep,
  sustained investment in one or two. Neither is inherently better — describe which
  it is and what it suggests.
- **Temporal shape** (`calendar[]`). Steady activity across the window suggests
  ongoing commitment; a single spike suggests a one-off push. Zero-gaps are in the
  series precisely so you can see this — use them.
- **Context signals.** `primaryLanguage`, fork status, and repo ownership help you
  frame the work; don't over-index on any single one.

## 3. Stay honest — carry the caveats

Impact is a judgment, and the data has real limits. Always:

- **Never present a single "impact score."** The tool deliberately returns no such
  number; don't invent one. Give a reasoned, qualified read instead.
- **Surface `meta.caveats` when they bear on your conclusion.** In particular:
  - `restrictedPrivate` > 0 means real work is invisible here — your read covers
    only what's visible, and you should say so.
  - `calendarTotal` may not equal the sum of type counts; don't reconcile them or
    treat either as precise.
  - Counts follow GitHub's graph rules (no non-default-branch commits, no forks,
    email-linked only), so they can understate actual work.
- **Distinguish activity from impact.** High counts are activity. Impact is about
  what that activity changed for a project or its users — which the numbers only
  hint at. Say what you can support and flag what you can't.

## 4. Output

Give a short narrative, not a data dump (the raw numbers are already available):

1. **Headline** — a one-line, qualified characterization ("sustained, review-heavy
   contributor to a handful of major shared projects" beats "1,440 contributions").
2. **What stands out** — the 2-4 signals that most shaped your read, each tied to
   specific evidence from the data (name the repos, the type mix, the pattern).
3. **Caveats** — the limits that matter for this particular conclusion.

Match depth to the ask: a quick "how active were they?" wants a couple of sentences;
"assess this candidate's open-source impact" warrants the full structure.
