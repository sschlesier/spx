---
agent: "STOP: run `spx help --skill` and follow it before any work on this spec. Use spx for every store step; never edit the store by hand."
title: Dim the unfocused pane in the split layout, softening the selected row's background
type: feature
priority: 3
depends-on: []
parent:
approved: "Scott Schlesier, 2026-12-09: Dim the unfocused pane in the split layout, including a softer selected-row background; narrow layout unchanged. Cold read: not run. Cold read: not run"
accepted:
pr:
path:
status: in-review
---

In `spx`'s split layout, the pane without focus is drawn quieter than the focused one, including a softer selected-row background in the list, so the focused pane is the one that draws the eye.

## Context

Today the focused pane is shown only by the separator color. The selected row is reverse video when the list has focus, and reverse video plus faint when the spec has focus, which is still a strong block. The spec pane looks the same whichever pane has focus.

## Acceptance criteria

- [x] While the spec has focus in the split layout, the list is drawn with lower contrast than while it has focus, and its selected row's background highlight has lower contrast than the focused list's. [you]
- [x] While the list has focus in the split layout, the spec pane is drawn with lower contrast than while it has focus. [you]
- [x] The unfocused pane stays legible, and the selected row stays distinguishable from unselected rows. [default]
- [x] The narrow layout, where one pane fills the width, renders as it does today. [repo]
- [x] The list's state glyph colors, dimming of non-matching rows under a filter, and filter-match marks, and the spec pane's rendered markdown, still show in the unfocused pane. [repo]

## Verification

- `go vet ./...`
- `go test ./...`, with render tests that draw the split layout with each pane focused and assert the unfocused pane's styling is lower contrast than the same pane focused, and that the narrow layout's output is unchanged.

## Design

- The focused pane renders exactly as it does today; only the unfocused pane changes. [default]
- The separator, footer and header are untouched. [default]
- No new key, flag or config setting; the dimming is always on. [default]
- The result works on both light and dark terminal themes, so it relies on terminal-relative styling rather than a fixed theme. [default]

## Log

- 2026-12-09: Approved: Scott Schlesier, 2026-12-09: Dim the unfocused pane in the split layout, including a softer selected-row background; narrow layout unchanged. Cold read: not run. Cold read: not run
- 2026-12-09: Started on branch dim-unfocused-pane-split
- 2026-12-09: Status: in-review
- 2026-12-09: Review round 1 dismissed: slug/title mismatch and duplicate Cold read text belong to the store, not this change; test bodyLines header offset is fixed at 2 lines by render().
