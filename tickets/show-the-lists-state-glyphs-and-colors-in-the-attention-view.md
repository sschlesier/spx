---
agent: "STOP: run `spx help --skill` and follow it before any work on this spec. Use spx for every store step; never edit the store by hand."
title: Show the list's state glyphs and colors in the attention view
type: feature
priority: 2
depends-on: []
parent:
approved: "Scott Schlesier, 2026-12-06: n attention view rows show the list's state glyph and color, and group header glyphs are colored; no query highlighting (4 criteria). Cold read: not run"
status: done
---

The attention view (`n`) marks specs with the same state glyphs and colors as the list, so I can read whose turn it is the same way in both views.

Today the list starts each row with a colored state glyph: `●` needs me (yellow), `◐` working (blue), `○` ready (green), `⊘` blocked (red). The attention view has uncolored glyphs on its group headers and none on its rows.

## Acceptance criteria

- [x] Each spec row in the attention view starts with the glyph and color the list shows for that spec, followed by a space and then the row's current cells. [you]
- [x] Group header glyphs are colored: DECIDE and APPROVE yellow, START NEXT green, AGENT WORKING blue, BLOCKED red. NOT YET stays uncolored. Header text keeps its current style. [you]
- [x] On the selected row or header the glyph keeps its color within the reverse-video highlight, which spans the full width, as in the list. [repo]
- [x] No row is wider than the terminal. On a narrow one the age and dependency note still give way to the title as they do now, counting the glyph's cells. [repo]

## Verification

`go vet ./...` and `go test ./...`, with tests that assert the rendered output for: a row in each group, including a `Close` epic; the color of each header glyph; a selected row and a selected header; and narrow widths with an age and a dependency note.

## Design

- A row's glyph comes from the spec's own state, not from its group, so a spec looks the same in both views. APPROVE and NOT YET rows therefore show a yellow `●`, and a `Close` epic in DECIDE shows its own state's glyph. [you]
- Header glyphs stay as they are (`●`, `○`, `✎`, `◐`, `…`, `⊘`); only their color changes. [you]

## Boundaries

Don't touch: the list, board and waves views, the peek strip and detail state line, the summary line, and the output of `spx epic` and the status flags. [default]

Query match highlighting is not added to the attention view. [you]

## Log

- 2026-12-06: Approved: Scott Schlesier, 2026-12-06: n attention view rows show the list's state glyph and color, and group header glyphs are colored; no query highlighting (4 criteria). Cold read: not run
- 2026-12-06: Started on branch attention-state-glyphs
- 2026-12-06: Status: in-review
- 2026-12-06: Review round 1 dismissed: at width 1 the truncation mark takes the glyph's color; cosmetic, no line gets wider
- 2026-12-06: Review round 1 decision D1: leave the state glyph legend out of the attention view's help
- 2026-12-06: Status: done: Reviewed round 1: attention rows and group headers show the list's state glyphs and colors; 4/4 criteria verified
