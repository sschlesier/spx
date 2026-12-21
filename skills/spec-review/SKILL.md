---
name: spec-review
description: Refine a ticket or a plan for a change until an agent could implement it unattended, get a person's approval, and record it in the spx spec store outside the repo, so refining never touches the repo until work starts. Use when asked to spec, refine, review or approve a ticket or plan, to turn an idea into a ticket, when the user accepts an offer to spec a substantial change first, or before starting a ticket that isn't approved. Also answers to "ticket review" and /ticket-review.
allowed-tools: Bash(spx *)
---

# Spec review

Goal: a spec that passes the checklist in `standard.md`, approved by a person, recorded
in the store. Read `standard.md` first, and `presenting.md` before step 4.

**Never approve without an explicit yes from the user in this conversation.** Being asked
to run this, or to "approve X", starts the review; it isn't the yes.

**Ask every question to the user with AskUserQuestion**, never as prose: which spec, each
gap, new gaps after a revision, the decision. Up to 4 questions per call, all about the
same spec, your proposed answer first marked "(Recommended)", each option's trade-off in
its description. Only if the tool isn't available, fall back to a numbered list with a
proposed answer each. **Write and open the review page (card, gap blocks, criteria), then print its link and a
one-line verdict as the last output before the question, with nothing in between**, as
`presenting.md` shows.

## Approval gate

These two rules apply at every approval, and step 6 repeats them.

1. **One spec at a time.** Only one spec is in review at once. Never put gap questions or an
   approval for two specs in the same message or the same AskUserQuestion call. Related
   specs (a prerequisite, an epic's children) may be drafted together, but you review them
   one by one, in dependency order. Finish A (approved, sent back or left as is) before you
   show B.
2. **Criteria first, in full.** Right before asking for approval, put the spec's
   acceptance criteria on the page and print its link in the same turn: labeled A1, A2…, word for word, each with its source
   mark. This output is what the person reviews; regenerate the page after any revision.
   Keep them out of the AskUserQuestion text, which only points to them:
   `Approve "<title>" (<n> criteria above)?`

**Specify outcomes, not implementation.** Write what must be true and why; leave the how to
the implementer. Settle every question an implementer would otherwise have to ask about
behavior, data or scope, so an approved spec can be built without further human input.

## Store guide (from spx)

!`spx help --brief || echo "spx help --brief failed: stop and tell the user to install or upgrade spx."`

Every store step is an `spx` command from the brief above. Write
spec content to a file in the scratchpad and hand it to the command.
When an `spx` command exits non-zero, follow the exit codes in the brief and report the
refusal; never work around it by touching the store another way. For a command's detail, run
`spx help <command>`.

## 0. Setup

- **Sweep:** run `spx sweep` now so merged work is promoted before you list specs or check
  dependencies.
- **Repo specifics:** read the repo's spec section in `AGENTS.md` / `CLAUDE.md`, if any:
  verification commands, extra flags, areas, entry points. Without one, find the
  verification commands from the repo (package scripts, Makefile, CI config).

## 1. Load

- **Existing spec given:** read it in the store.
  - Already approved: say so. Changing its spec removes approval.
  - Latest Log entry starts `Needs clarification:`: those questions are the agenda.
    Answer each one explicitly.
- **Idea or change given, no spec:** search the store for duplicates. If none, create a
  draft.
- **Nothing given:** list unapproved specs (`spx -d`) and ask which one with AskUserQuestion.
  One at a time.
- **Epic:** don't approve it. Check it's split into children that each fit one PR, then
  review the children.
- **Name the session:** once the spec's slug is known, tell the user once to run
  `/rename <project>/<slug>`, so the session can be matched to its spec in `/resume`, agent
  view and the terminal title. You can't rename the session yourself. Skip it if the user
  says the session is already named.

## 2. Draft

Read the repo just enough to answer spec questions: what exists today, which interfaces
change, what similar feature can serve as a reference. Refer to code by name, never by
line number. Fill every checklist item you can
from the request, the repo and sensible defaults. Write defaults as decisions in Design,
only where they affect behavior, data, scope or an interface others depend on. End every
acceptance criterion and Design decision with its source mark (`[you]`, `[repo]` or
`[default]`, see "Source marks" in `standard.md`).

Write Verification as automated checks, following "Verification policy" in `standard.md`.
Check whether the repo has the test infrastructure the criteria need. If not, don't fall
back to manual steps: put building it in scope as a criterion, or propose a prerequisite
spec (`depends-on`), and treat that choice as a gap to ask about. Write a manual step only
for a dependency that can't readily be mocked, and name it.

Steps are optional: write them only where order matters or the person supplied them. Don't
add them just because you will do the work yourself.

`depends-on` and `parent` are written as the referenced spec's slug. When the work needs
several related specs, you may draft them together, but review them one at a time (see
"Approval gate").

Write the spec to a file in the scratchpad, then add it with `spx new`. Refine a draft or
approved spec with `spx edit`.

## 3. Cold read

Follow "Cold read" in `standard.md`: run it, ask about it, or skip it, as that section
says. Fold BLOCKING entries into the gaps below, plus SPEC ISSUES that make a criterion
unprovable or contradict the repo in a way that changes behavior, data or scope. Skip
wording, naming, line-number and test-stub nits; the implementer resolves those. Trim
every OVER-SPECIFIED entry from the spec without asking.

## 4. Summarize

Show this card on the review page for the one spec in review, then ask about the gaps. Step 6 reuses it. The
format, with an example, is in `presenting.md`. The card is not the spec's format: never copy its labels into a spec file.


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
...
```

Show the criteria exactly as the spec words them, never summarized: they are what the
review will prove, so they are what the person most needs to read.

- **Defaults kept:** list in text the `[default]` decisions and criteria that change no
  behavior, data or scope, so the person can overrule any of them.
- **Gaps:** checklist items you couldn't settle, each `[default]` that changes behavior,
  data or scope (the default as the proposed answer), and cold read blocking questions. Put
  one block per gap (G1, G2…) on the page after the card, then ask them with AskUserQuestion, one
  question per gap, up to 4 per call, each one sentence pointing to its block. Put your proposed answer
  first, marked "(Recommended)", and give each option's trade-off in its description. The
  user can pick "Other" to answer freely. Include "Run a cold read?" as a question only when
  `standard.md` says to ask. Put the reason in the question, and mark "Skip" as
  "(Recommended)". If the tool isn't available, list the gaps
  numbered with a proposed answer each, so the user can reply "1 yes, 2: use X".

Don't ask what the repo answers. If there are no gaps, say so.

## 5. Revise

Apply the answers to the spec with `spx edit`, marking each answered item `[you]`, and say
what changed. Ask about any new gaps the same way. Repeat until there are no gaps, or the
user accepts the ones left. The criteria are on the regenerated page at step 6, so this step
doesn't need to repeat them.

## 6. Decide

For this one spec only (see "Approval gate"): regenerate the page with the step 4 card and the current
criteria in full, and print its link and verdict as the last thing before the question so they sit above the dialog. Then
ask with AskUserQuestion, a one-line question like `Approve "<title>" (12 criteria above)?`
with no criteria in it. Options:

- **Approve**: `spx approve`, with the cold read's result in `--cold-read`
- **Approve and start**: approve, then invoke the `implement-spec` skill for it
- **Send back**: `spx send-back` with the open questions
- **Leave as is**: no approval change

Run the command only after the user's yes.

In plan mode, the plan file is the working draft and accepting the plan is the approval:
write the plan's criteria and decisions with source marks, and list its `[default]` items
in the plan so they are visible when it is accepted. Write the plan to a file and add it
with `spx new`, then `spx approve` it right after,
before implementing, then invoke the `implement-spec` skill for it.
