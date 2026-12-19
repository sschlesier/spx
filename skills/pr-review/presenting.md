# Presenting a review

The person reads the review on a page you open and answers short questions in the question
tool. The tool is for choosing, not reading, and it opens right under your last output.

**Rules**

1. **Page first, ask second.** The page link and verdict (see "The review page") are the last
   thing printed before AskUserQuestion. No tool calls, agent waits, status lines or
   summaries between them. If anything ran after them, print them again. With no scratchpad,
   print the item blocks instead.
2. **One prefix per kind of item.** `D` decision, `R` risk, `C` cleared item. Number across the
   whole review. The question starts with the same label as the block it points to, so the
   tab bar (`D1  D2  R1  Submit`) matches the blocks above it.
3. **The question is one sentence** that points back to the block. All detail is in the block.

Two parts, in this order: present the review on the page, then ask short questions
that point back to it. The question tool is for choosing, not reading. Long text in it wraps
into one hard-to-read block, so no detail goes there.

## The review page

When the session has a scratchpad directory, the review is a page, not terminal text. Write
one self-contained HTML file there, `<scratchpad>/<spec slug>-pr-review-round-<n>.html`, overwriting it when
the same round is regenerated, and open it in the default browser (`open <path>` on macOS,
`xdg-open <path>` on Linux) as soon as it is written.

Layout, top to bottom (the same in `pr-review` and `spec-review`):

1. **Header:** title, ref and round number.
2. **Card:** the card below, as a table of its lines.
3. **Item blocks:** one section per block, in label order, with the same labels and fields as
   the terminal version.
4. **Criteria evidence table:** one row per criterion with its evidence, as in the report.

The file works offline: inline CSS only, no scripts, fonts or links to other sites. Images
are `<img>` tags with a relative path to a file saved in the scratchpad next to the page; an
image made only for the page is saved there too. Nothing loads from anywhere else.
It sets `color-scheme: light dark` and colors for both settings so it follows the viewer's
setting. Escape every value you put in it.

The last output before the question is, in this order and with nothing printed or run
between them: the page's `file://` link on its own line with no punctuation after it, then a
one-line verdict (e.g. `Round 1: ready for you, 2 decisions and 1 risk`). The card, blocks and criteria are not printed in the terminal.

With no scratchpad directory, present as the rest of this file describes: print the card and
blocks in the main output as the last thing before the question.

## 1. The review

Put it on the page, not inside the question tool (printed as markdown when there is no
scratchpad). First the card:

```
<title>   (PR #<n>, round <r>)
Verdict:    <ready for you | needs fixes>
Criteria:   <n>/<m> verified
Test depth: revert <n>/<m> · <n> uncovered · <n> mutants, <n> survived → <n> tests added
Findings:   <n> fixed · <n> dismissed · <n> for you
Cleared:    <n> by context
For you:    <n> decisions · <n> risks
```

Then one block per item the person must answer, numbered across the whole review (D1, D2 for
decisions, R1 for risks, C1 for the cleared item). Assume the person has forgotten the spec and
isn't looking at the diff, so each block carries the context the question won't:

```
### D1. <short title, under 10 words>
**Now:** <what the code or spec does today, one or two sentences, with file:line and what is there>
**Why it's asked:** <what the review found, one sentence>
**Example:** <short snippet or concrete input/output, only when words leave the impact unclear>
**Options:**
- **A. <label>:** <consequence>
- **B. <label>:** <consequence>
```

Keep sentences short and put each field on its own line. Never lean on a term only the spec
defines; say what it means.

- **Open decisions (D):** one block each. **Don't mark any option as recommended**: the choice
  is the person's, and a recommendation invites a rubber stamp.
- **Unproven risks (R):** one block each. Options: accept the risk, or send back with a fix.
- **Triage items** (when the agent wasn't sure a finding was a fix or an escalation): the block
  may carry a recommended option.
- **One cleared item (C),** chosen at random, shown in full with its citation.
- **Screenshots:** put each on the page as an image (see "The review page"); don't Read it
  into the terminal. With no scratchpad, show each with the Read tool before the questions.

## 2. The questions

Ask with AskUserQuestion, up to 4 questions per call, after the page link and verdict are printed. Each
question:

- is one short sentence naming the item, e.g. "D1: how should an empty cart be handled?", and
  refers to the block above rather than repeating it. Aim for under 15 words;
- has option labels of 1-4 words matching the options in the block (A, B), and descriptions of
  one short line at most. The consequence is already in the block;
- never carries a code snippet, a file path, or more than one idea.

For the cleared item: "C1: was this cleared correctly?" with Yes / No. For a screenshot:
"Does the screenshot of <screen> look right?" with Yes / No; record the answer in the Criteria
table as `screenshot, checked by <name>`.

If AskUserQuestion isn't available, number the questions, same rules.

## Example

Page content (printed in the main output only when there is no scratchpad; otherwise the
terminal shows just the page link and a one-line verdict):

```
Add a CSV export to the orders page   (PR #123, round 1)
Verdict:    ready for you
Criteria:   4/4 verified
Test depth: revert 3/3 · 0 uncovered · 5 mutants, 0 survived → 0 tests added
Findings:   1 fixed · 1 dismissed · 1 for you
Cleared:    1 by context
For you:    1 decisions · 1 risks

### D1. Export of orders with no items
**Now:** An order with no items exports one row with an empty items column (`export.ts:42`).
**Why it's asked:** The spec says "export every order" but not what an empty order looks like.
**Options:**
- **A. Keep the row:** The order stays in the file with a blank items column.
- **B. Skip it:** Empty orders are left out. This changes criterion 2 and needs `spx amend`.

### R1. Export of more than 10,000 orders not tested
**Now:** The export builds the whole file in memory (`export.ts:60`). No test goes past 50 orders.
**Options:** Accept the risk, or send back with a fix.

### C1. Header row matches the spec
**Now:** Criterion 1 requires the header `Order ID,Date,Total`. Test `export.test.ts:18` asserts that exact string, and it fails when the header is reverted.
```

Then the question tool shows, one tab per item:

```
D1: how to handle orders with no items?
  1. A. Keep the row    Order stays with a blank items column
  2. B. Skip it         Amends criterion 2
```

## Wrong

The question is correct, but nothing above it is the block. The person sees status lines and
a summary instead, and has to scroll up or guess:

```
● Agent "PR context filter pass 2" finished · 12s
● The review of PR #123 is ready for you, and I'll finish the spec before the questions.
  Ran 4 shell commands
─────────────────────────────────
  C1: was this cleared correctly?
```

Write the page and print its link and verdict, then ask.
