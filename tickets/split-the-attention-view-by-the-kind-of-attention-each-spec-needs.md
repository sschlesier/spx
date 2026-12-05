---
agent: "STOP: run `spx help --skill` and follow it before any work on this spec. Use spx for every store step; never edit the store by hand."
title: Split the attention view by the kind of attention each spec needs
type: feature
priority: 2
depends-on: []
parent:
approved: "Scott Schlesier, 2026-12-05: n attention view split into Decide, Start Next, Approve, Agent Working, Not Yet and Blocked; epics shown via children; list unchanged (12 criteria). Cold read: not run"
status: done
---

The attention view (`n`) separates what I have to decide, what can be started and what can be approved from drafts that aren't ready for me, so I can see what to do next without reading past items I can't act on.

Context: `n` groups specs by `State` into NEEDS ME, AGENT WORKING, BLOCKED and READY. On a real project it read "12 need you": one review and 11 drafts, among them drafts with no acceptance criteria, drafts waiting on unfinished specs and an epic whose children were already moving. The four ready specs were folded while no agent was working.

Out of scope:

- Ranking rows by priority or by what they unblock; rows keep the order they have today within a group.
- A one-at-a-time queue view, a streams view, a text command for the queue, and changes to the peek strip's contents.
- Parking, a focus limit and staleness warnings.
- The list, board and waves views, `spx epic`, the status flags, and any store write.

## Acceptance criteria

- [x] The view's groups are, top to bottom, `● DECIDE`, `○ START NEXT`, `✎ APPROVE`, `◐ AGENT WORKING`, `… NOT YET` and `⊘ BLOCKED`, each header showing its count and an empty group not shown. [you]
- [x] `DECIDE` holds the specs that need me to answer, review or accept (rows `Answer`, `Review`, `Accept`), and epics ready to close (row `Close`): an epic with at least one done child and every other child done or dropped. `AGENT WORKING` and `BLOCKED` hold the same specs as today. `START NEXT` holds the ready specs, its rows reading `Start`. [you]
- [x] A draft that isn't an epic and doesn't need an answer is in `NOT YET` with row `Refine` when it has no acceptance criteria, whether or not its dependencies are done, else in `APPROVE` with row `Approve`. [you]
- [x] An `APPROVE` row with a `depends-on` that doesn't resolve to a done spec also shows `← <slug>` of the first such dependency (`<project>/<slug>` when in another project), followed by `+<n>` when there are n more. The title is cut before this text, and the text is left out when the title would get fewer than 12 cells. [you]
- [x] An epic that doesn't need an answer, review or accept is not listed or counted while any child of it is neither done nor dropped. An epic with no done child and no open child is in `NOT YET` with row `Split`. Children are found across all projects, whatever the scope and query leave. [you]
- [x] `DECIDE`, `START NEXT`, `APPROVE` and `AGENT WORKING` start unfolded; `NOT YET` and `BLOCKED` start folded. A group I have folded or unfolded stays that way for the rest of the session. [you]
- [x] The pinned summary line counts every group, zeros included, in group order: `<n> to decide · <n> ready · <n> to approve · <n> agent working · <n> not yet · <n> blocked`. [default]
- [x] When `DECIDE` is empty, a line `Nothing to decide.` takes its place and the other groups still show. [default]
- [x] When `n` opens the view, the selected line is the list's selected spec if it is in an unfolded group, else the first spec row of the view, else the first line. [you]
- [x] Everything else about the view works as before across the new groups: movement, folding with `enter`, opening a spec, the actions on a row, scope, query, ages, narrow widths, reloads and dependency jumps, which unfold the target's group. [repo]
- [x] The list glyphs, the detail pane's state line and the order and contents of the list, board, waves view, `spx epic` and the status flags are unchanged. [you]
- [x] `CHANGES.md` describes the new groups under the next version. [repo]

## Verification

- `go vet ./...`
- `go test -race ./...`, with `ui` tests on a store that has: a review, an answer, an accept, an agent at work and none, ready and blocked approved specs, a draft with criteria and done dependencies, a draft with no criteria, one with no criteria and an unfinished dependency, one with criteria waiting on two specs including one in another project, one with a missing dependency, and epics with open children, with all children done or dropped, with only dropped children and with none. They cover each criterion above, including fold choices kept across leaving the view and reloads, the selection on opening, and narrow widths.
- `go build .`

## Design

- Builds on `State`, which keeps its rules; the view's finer grouping is its own. [default]
- Within a group, rows keep the order the view gives them today. [repo]
- `Needs clarification:` outranks missing criteria and unfinished dependencies: a draft or epic awaiting an answer is in `DECIDE`. [repo]
- A draft with unfinished dependencies stays in `APPROVE`, so it can be refined and approved ahead of them. [you]
- Drafts that carry only an import Log entry are treated like any other draft. [you]
- No flags: no data migration, public API or config change. [repo]

## Boundaries

Stop and ask if: grouping would need a new field in a spec file, or the view would need to write to the store.
Don't touch: the store files; the CLI commands.

## Log

- 2026-12-05: Drafted from a review of what the attention view shows on the dgrid project and https://sergeykuhne.com/blog/fighting-ai-brain-fry. Order set by Scott: Approve below Start Next.
- 2026-12-05: Scott answered: drafts with unfinished dependencies stay in Approve with a ← note; epics show via their children; Start Next is always open; list glyphs unchanged.
- 2026-12-05: Scott answered: n lands on the first spec row when the selected spec is hidden; imported drafts get no special case; Agent Working goes after Approve.
- 2026-12-05: Approved: Scott Schlesier, 2026-12-05: n attention view split into Decide, Start Next, Approve, Agent Working, Not Yet and Blocked; epics shown via children; list unchanged (12 criteria). Cold read: not run
- 2026-12-05: Started on branch attention-groups
- 2026-12-05: Assumed: the APPROVE dependency note follows the title with the age still at the right edge, and the age keeps its own rule, so the note goes first when space is short
- 2026-12-05: Assumed: a dependency jump to an epic the view hides shows '<project>/<slug> is not in this view'; leaving waves keeps the old header selection, or the child it opened from when the epic is hidden; a query matching only hidden epics shows zero counts
- 2026-12-05: Status: in-review
- 2026-12-05: Review dismissal: the Approve note can show when the age is dropped; criterion 4 only drops it when the title would get under 12 cells, so the code stays. Corrects the earlier assumption: with an age shown the note goes first, without room for the age the note may still fit
- 2026-12-05: Review dismissal: a jump to a spec the query hides does nothing in the attention view, which predates this change
- 2026-12-05: Review dismissals (round 1, pass 2 of verify): the m.sel <= 1 mutant is equivalent; selectFoldedHeader's unlisted-target return is a defensive guard; epics naming each other as parent are hidden as criterion 5 says and need hand-edited files
- 2026-12-05: Correction: selectFoldedHeader's unlisted-target return is reachable (the waves origin finishes while its epic stays hidden) and now has a test. The third verify's revert check and /code-review were denied by the permission classifier; non-test code is unchanged since the verify that ran both
- 2026-12-05: Review dismissal: the toggleAttention mutant i >= 0 to i > 0 from the first verify was equivalent against the code and tests it saw
- 2026-12-05: Review round 1, Scott decided: 1. the Approve dependency note wins over the age (changed) 2. a jump to a spec the view leaves out selects it in the list (changed) 3. leaving waves keeps the folded header 4. only hidden epics: keep zero counts 5. n twice keeps following the view 6. a cut summary line at 80 columns is accepted
- 2026-12-05: Status: done: Reviewed round 1: 12/12 criteria, six decisions answered; the two resulting fixes passed vet, race tests and build locally with no further cold verify
