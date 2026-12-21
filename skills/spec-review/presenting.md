# Presenting a spec review

The person reads the spec on a page you open and answers short questions in the question
tool. The tool is for choosing, not reading, and it opens right under your last output.

**Rules**

1. **Page first, ask second.** The page link and verdict (see "The review page") are the last
   thing printed before AskUserQuestion. No tool calls, `spx` output, status lines or
   summaries between them. If anything ran after them, print them again. With no scratchpad,
   print the card and gap blocks instead.
2. **One prefix per kind of item.** `A` acceptance criterion, `G` gap. `A3` is criterion 3 in
   `spx` commands. The question starts with the label of the block it points to.
3. **The question is one sentence** that points back to the block, under 15 words. No criteria,
   file paths or code in it. Options are 1-4 words with a one-line description.

## The review page

When the session has a scratchpad directory, the review is a page, not terminal text. Write
one self-contained HTML file there, `<scratchpad>/<spec slug>-spec-review-<n>.html`, overwriting it when
the same presentation is regenerated, and open it in the default browser (`open <path>` on macOS,
`xdg-open <path>` on Linux) as soon as it is written.

Layout, top to bottom (the same in `pr-review` and `spec-review`):

1. **Header:** title, ref and presentation number.
2. **Card:** the card below, as a table of its lines. The card is a display format, not the spec's format: its `Acceptance criteria:` label and `A1.` lines never go into a spec file, where criteria are `- [ ] ` items under `## Acceptance criteria`.
3. **Item blocks:** one section per block, in label order, with the same labels and fields as
   the terminal version.
4. **Acceptance criteria:** word for word, each with its source mark (A1, A2…).

The file works offline: inline CSS only, no scripts, fonts or links to other sites. Images
are `<img>` tags with a relative path to a file saved in the scratchpad next to the page; an
image made only for the page is saved there too. Nothing loads from anywhere else.
It sets `color-scheme: light dark` and colors for both settings so it follows the viewer's
setting. Escape every value you put in it.

The last output before the question is, in this order and with nothing printed or run
between them: the page's `file://` link on its own line with no punctuation after it, then a
one-line verdict (e.g. `Add a CSV export: 2 gaps to answer`). The card, blocks and criteria are not printed in the terminal.

With no scratchpad directory, present as the rest of this file describes: print the card and
blocks in the main output as the last thing before the question.

## 1. The card

Show it for the one spec in review. Criteria are word for word, never summarized, each with
its source mark. The card is not the spec's format: never copy its labels or `A1.` lines into a spec file.

```
<title>   (<ref>, <type>, P<n>)
Outcome:      <one sentence>
Verification: <commands, one line; "manual: <step> (<unmockable dependency>)" if any>
Flags:        <data migration / public API / config, or none>
Boundaries:   <spec-specific, or "default rule">
Dependencies: <each and its status, or none>
Cold read:    <pass | blocked | not run>
Sources:      <n> you · <n> repo · <n> default

Acceptance criteria:
A1. <criterion, word for word> [<mark>]
A2. <criterion, word for word> [<mark>]
...
```

## 2. Gap blocks

One block per gap, numbered G1, G2 across the review. Assume the person has forgotten the
spec, so the block carries the context the question won't:

```
### G1. <short title, under 10 words>
**Now:** <what the spec says today, or that it is silent, one or two sentences>
**Why it's asked:** <what an implementer would otherwise have to guess, one sentence>
**Options:**
- **A. <label> (Recommended):** <consequence>
- **B. <label>:** <consequence>
```

Keep sentences short, each field on its own line. Say what a term means; don't lean on one only
the spec defines. A recommendation is expected here: the gap is yours to propose an answer to.

## 3. The questions

Ask with AskUserQuestion, up to 4 per call, all about the same spec. For a gap:
"G1: how should an empty cart be handled?", options matching the block (A, B), the
recommended one first. For approval: `Approve "<title>" (<n> criteria above)?`, after the card
is regenerated with the current criteria and its link printed.

## Example

Page content (printed in the main output only when there is no scratchpad; otherwise the
terminal shows just the page link and a one-line verdict):

```
Add a CSV export to the orders page   (SPEC-12, feature, P2)
Outcome:      A manager can download every order in a date range as a CSV file.
Verification: npm test -- export
Flags:        none
Boundaries:   default rule
Dependencies: none
Cold read:    not run
Sources:      2 you · 1 repo · 1 default

Acceptance criteria:
A1. The file has the header `Order ID,Date,Total`. [you]
A2. Every order in the selected range is in the file, including orders with no items. [default]
A3. A range with no orders downloads a file with the header only. [you]
A4. The export button is hidden from users who cannot see the orders page. [repo]

### G1. Orders with no items
**Now:** A2 includes orders with no items, but the spec doesn't say what their row holds.
**Why it's asked:** An implementer would have to pick between a blank items column and no row.
**Options:**
- **A. Blank column (Recommended):** The order stays in the file, so totals reconcile.
- **B. Skip it:** The file lists only orders that have items. This drops A2's last clause.
```

Then the question tool:

```
G1: how should an order with no items appear?
  1. A. Blank column (Recommended)   Order stays, totals reconcile
  2. B. Skip it                      Drops part of A2
```

## Wrong

The criteria were shown earlier, so by the time the question opens, other output sits between
them and the dialog:

```
● spx edit SPEC-12 done
● Applied your answers. I'll check the cold read next.
  Ran 3 shell commands
─────────────────────────────────
  Approve "Add a CSV export" (4 criteria above)?
```

Regenerate the page with the current criteria, print its link and verdict, then ask.
