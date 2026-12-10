---
agent: "Use spx for every store step; never edit the store by hand. `spx help <command>` shows one command; `spx help --brief` the short guide."
title: Tint only the list pane, never the spec pane, in the split layout
type: feature
priority: 3
depends-on: []
parent:
approved: "Scott Schlesier, 2026-12-09: Scott Schlesier, 2026-12-09: Tint only the list pane (while the spec has focus); the spec pane is never tinted. Cold read: not run"
accepted:
pr:
path:
status: done
---

In `spx`'s split layout, only the list pane is ever drawn on the tinted background (while the spec has focus). The spec pane is always drawn normally, so its text stays easy to read while browsing the list.

## Context

The previous change tinted whichever pane lacked focus. While the list has focus (the default, and where browsing with j/k happens) the spec pane gets the tint, which makes the rendered markdown hard to read as the selection moves. The list's tint while the spec has focus is wanted and stays.

## Acceptance criteria

- [x] While the list has focus in the split layout, the spec pane is drawn exactly as the focused spec pane is, with no tinted background, and the list is drawn as it is today. [you]
- [x] While the spec has focus in the split layout, the list is still drawn on the tinted background with its selected row marked by bold + underline, as today. [you]
- [x] The narrow layout, the separator, header and footer render as they do today. [repo]

## Verification

- `go vet ./...`
- `go test ./...`, with `TestSplitTintsTheUnfocusedPane` changed to assert the spec pane carries no tint under either focus, and the list is tinted only while the spec has focus.

## Design

- No new key, flag or config setting. [default]
- The spec pane's markdown rendering is unchanged in both focus states. [default]

## Out of scope

- Any other way of showing that the list has focus (the separator color already does).

## Log

- 2026-12-09: Approved: Scott Schlesier, 2026-12-09: Scott Schlesier, 2026-12-09: Tint only the list pane (while the spec has focus); the spec pane is never tinted. Cold read: not run
- 2026-12-09: Started on branch tint-list-pane-only
- 2026-12-09: Dropped: Started by mistake; only approval was requested.
- 2026-12-09: Reopened: Back to draft: approval was meant, not implementation.
- 2026-12-09: Approved: Scott Schlesier, 2026-12-09: Scott Schlesier, 2026-12-09: Tint only the list pane (while the spec has focus); the spec pane is never tinted. Cold read: not run
- 2026-12-09: Started on branch tint-list-pane-only
- 2026-12-09: Implemented: spec pane never tinted; list tinted only while spec has focus. go vet and go test pass.
- 2026-12-09: Status: in-review
- 2026-12-09: Status: done: Reviewed round 1: all criteria verified, no open items
