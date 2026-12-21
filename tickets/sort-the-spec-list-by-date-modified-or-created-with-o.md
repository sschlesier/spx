---
agent: "Use spx for every store step; never edit the store by hand. `spx help <command>` shows one command; `spx help --brief` the short guide."
title: Sort the spec list by date modified or created with o
type: feature
priority: 2
depends-on: []
parent:
approved: "Scott Schlesier, 2026-12-21: Sort the list by modified or created with o; dates from store git history, shown in the detail header. Groups and epic trees kept. Cold read: not run"
stage: started
status: done
---

A reader can press `o` in the list to order specs by when they were last modified or first created, and sees both dates in the detail header; the list rows themselves do not change.

Context: `store.Sort` orders specs by status, then priority, then project, then slug. Specs have no date fields, but every store write is a git commit, so the store's history says when a spec was created and last changed. File mtime is not reliable because a clone or pull resets it.

## Out of scope

- Dates in the list rows.
- Remembering the sort between runs.
- A reverse direction, a CLI sort flag, or sorting in the board, attention or waves views.

## Acceptance criteria

- [x] In the list view, `o` cycles the order default, then modified (newest first), then created (newest first), then default again. `[you]`
- [x] While the order is not the default, the list view shows `sort: modified` or `sort: created` in its existing footer or filter line; in the default order nothing extra is shown. `[you]`
- [x] Under a date order, rows stay grouped by status as now, and within each group the spec with the later date comes first; ties and specs with no date fall back to the default order, with undated specs after dated ones. `[you]`
- [x] A child spec stays listed under its parent epic, and siblings follow the chosen date order. `[you]`
- [x] The detail header shows `created: YYYY-MM-DD` and `modified: YYYY-MM-DD` for the selected spec, and leaves out a date that is unknown. `[you]`
- [x] Created is the date of the first store commit that added the spec's file, and modified is the date of the last store commit that touched it; a spec with uncommitted changes uses its file's mtime as modified. `[you]`
- [x] When the store is not a git repo or git fails, the TUI still starts and works, using file mtime for both dates, and the failure is not shown as an error. `[you]`
- [x] The chosen order survives a store reload, and a spec that just changed moves to the top of the modified order after the reload. `[repo]`
- [x] `o` does nothing while typing a `/` query, in the project popup, in the help modal, in the board, attention and waves views, and in the detail pane when it has focus; those views and the `spx -d/-a/-s/-r` output are unchanged. `[default]`
- [x] The `?` help modal and the footer help list `o` with a one-line description. `[repo]`
- [x] `CHANGES.md` notes the sort key and the header dates. `[repo]`
- [x] The Invariants and Project Structure in `CLAUDE.md` name the new `git log` the TUI runs in the store root and say it writes nothing. `[repo]`

## Verification

- `go vet ./... && go test ./...`
- Tests in `store/` build a temporary git repo with specs committed on different dates and assert created and modified, a dirty file's mtime fallback, and the non-git fallback.
- Tests in `ui/` with synthetic key presses assert the `o` cycle, the sort label, ordering within status groups, ties and undated specs, children under their parents, persistence across a reload, `o` being ignored in each excluded mode, the header's two date lines (and a missing date), and `o` in the help modal and footer.

## Design

- Dates come from one `git log` pass over the store, not one process per spec, so a reload stays fast for a store of a few hundred specs. `[default]`
- Dates are shown as absolute `YYYY-MM-DD`. `[default]`
- The key is `o`, which no list key uses today. `[default]`
- Flags: none.

## Boundaries

Stop and ask if: showing the dates needs a change to the list row layout.
Don't touch: the store's write path or any `spx` store-writing command.

## Log

- 2026-12-21: Approved: Scott Schlesier, 2026-12-21: Sort the list by modified or created with o; dates from store git history, shown in the detail header. Groups and epic trees kept. Cold read: not run
- 2026-12-21: Started on branch sort-spec-list-by-date
- 2026-12-21: Assumed: under a date order the actionable-first partition is skipped, so rows are strictly grouped by status then date; the order also applies to rows narrowed by a / query (fuzzy rank is not kept).
- 2026-12-21: Status: in-review
- 2026-12-21: Review round 1 triage: added tests for status grouping, undated/ties, startup and reload dates, staged changes, delete and re-add. Dismissed: removing -M (git default, equivalent mutant); attention guard in the top-line label (unreachable, equivalent); rename not deleting the old path (old path is never a spec path); git log cost (one process, store of tens to low hundreds of specs, 10 s timeout, falls back to mtime).
- 2026-12-21: Review round 1, second verify: added tests for a store nested in a repo and the waves view label. Dismissed: both-undated comparator mutant and cycleOrder cursor mutant (equivalent: the fallback index only applies when the selected spec is gone); ls-files --exclude-standard (gitignored files are not specs).
- 2026-12-21: Status: done: Reviewed round 1: 12/12 criteria verified; D1 keep as is, D2 keep, R1 accepted
