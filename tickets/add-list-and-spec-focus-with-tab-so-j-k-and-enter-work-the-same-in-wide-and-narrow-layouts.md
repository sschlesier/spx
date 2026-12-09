---
agent: "STOP: run `spx help --skill` and follow it before any work on this spec. Use spx for every store step; never edit the store by hand."
title: Add list and spec focus with tab, so j/k and enter work the same in wide and narrow layouts
type: feature
priority: 2
depends-on: []
parent:
approved: "Scott Schlesier, 2026-12-09: Focus model: tab and h/l switch list/spec, j/k and ctrl+d/u,g/G act on focus, list-only keys inert while spec focused, accent separator + dimmed cursor (wide); waves keeps h/l for columns. Cold read: not run"
status: done
---

In `spx`, either the list or the selected spec has focus: `tab` switches between them, and `j`/`k` move or scroll whichever has focus, in the wide (split) and narrow (single-pane) layouts alike, so I can read and scroll a long spec without remembering layout-specific keys.

Context: today the split layout has no way to scroll the spec line by line (only `ctrl+d`/`ctrl+u`), `enter` does nothing there, and the narrow layout's `enter`/`esc` open and close a full-width detail. The attention (`n`) and waves (`w`) views are always single-pane and open the detail with `enter`.

Out of scope:

- The `?` help popup keeps its own scroll keys.
- Moving the list selection by half pages; `ctrl+d`/`ctrl+u` scroll the spec only.
- Mouse support.
- Changing what any key does to the selected spec (`v`, `e`, `c`, `C`, `y`, `Y`).

## Acceptance criteria

- [x] Exactly one of the list and the spec has focus at any time; spx starts with the list focused. [you]
- [x] `tab` moves focus from the list to the spec and back. With no spec selected (empty list) focus stays on the list. [you]
- [x] While the list has focus, `j`/`k` move the selection; while the spec has focus, `j`/`k` scroll it one line. The arrow keys do the same. [you]
- [x] `enter` with the list focused focuses the selected spec. [you]
- [x] `l` does what `enter` does with the list focused, and `h` with the spec focused returns focus to the list, in both layouts. `h` with the list focused and `l` with the spec focused do nothing. In the waves view `h` and `l` keep moving between wave columns. [you]
- [x] `]` and `[` select the next or previous dependency or child and focus the spec. When the spec has none, focus does not change. [you]
- [x] With the spec focused, `ctrl+d` and `ctrl+u` scroll it half a page down and up, and `g` and `G` go to its top and bottom. With the list focused, `ctrl+d` and `ctrl+u` do nothing. [you]
- [x] In the narrow layout only the focused pane is shown, full width, and `tab`, `enter`, `]`/`[` and `esc` switch between them. In the wide layout both panes are always shown. [you]
- [x] `esc` with the spec focused returns focus to the list, in both layouts, before it clears a search, status filter or epic scope. [default]
- [x] `enter` with the spec focused and a dependency or child selected jumps to that spec, as it does today, and focus stays on the spec. [you]
- [x] With the spec focused, the keys that only act on the list (`/`, `p`, `E`, `n`, `w`, `d`, `a`, `s`, `x`, `r`) do nothing, in both layouts. [you]
- [x] Resizing between the wide and narrow layouts keeps the focus. A reload that removes the selected spec returns focus to the list. [default]
- [x] In the attention and waves views `tab` and `enter` on a spec show its full-width detail with the spec focused, and `tab` or `esc` return to the view. `enter` on an attention group header still folds it. [default]
- [x] In the wide layout the separator between the panes is drawn in the accent colour while the spec has focus, and the list's selected row is dimmed while the list does not. [you]
- [x] The footer hints and the `?` help popup list the keys that work for the focused pane, and list `tab`. [repo]

## Verification

- `go vet ./... && go test ./...` passes.
- New tests in `ui/` press synthetic keys at a wide and a narrow width and assert focus, selection and scroll offset for each criterion above, including the attention and waves views.
- The help coverage test (`TestHelpCoversEveryKey`) passes with the new keys, with `ctrl+d/u` and `g/G` listed for the spec view only. Existing tests that used `ctrl+d` to scroll the spec are moved to `j`/`k` on the focused spec.

## Design

Decisions:

- Focus belongs to the model, not to the layout; the narrow layout's separate "detail open" state becomes "the spec has focus". [default]
- Keys that act on the selected spec (`v`, `e`, `c`, `C`, `y`, `Y`) and `?`, `q` work the same whichever pane has focus. [repo]

## Log

- 2026-12-09: Approved: Scott Schlesier, 2026-12-09: Focus model: tab switches list/spec, j/k and ctrl+d/u,g/G act on focus, list-only keys inert while spec focused, accent separator + dimmed cursor (wide). Cold read: not run
- 2026-12-09: Approved: Scott Schlesier, 2026-12-09: Focus model: tab and h/l switch list/spec, j/k and ctrl+d/u,g/G act on focus, list-only keys inert while spec focused, accent separator + dimmed cursor (wide); waves keeps h/l for columns. Cold read: not run
- 2026-12-09: Started on branch list-spec-focus-tab
- 2026-12-09: Implemented on branch list-spec-focus-tab; vet and tests pass. Assumption: ]/[ also focus the spec in attention and waves; footers lead with a tab hint, so narrow footers drop v/e sooner.
- 2026-12-09: Status: in-review
- 2026-12-09: Review round 1: removed dead detailVisible, added attention l test; 3 equivalent mutants dismissed (keys.go canFocusSpec and hl guards, render.go split guard).
- 2026-12-09: Review D1 (Scott Schlesier): tab footer hint goes last, dropped first when narrow.
- 2026-12-09: Status: done: Reviewed round 1: 15/15 criteria verified, D1 answered (tab hint last)
