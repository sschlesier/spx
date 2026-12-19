# Calibration

How the review rules have been corrected, and what's still unknown. Read this before
proposing a rule change, so the same fix isn't tried twice.

## Open questions

Check these on the first reviews, and record what happened in the Log.

- Is 25 line mutants and 10 minutes the right budget? It's a guess, and slow test suites may
  need a smaller one.
- Do hand-made mutants find the same gaps as a mutation tool? No direct comparison found.
- Screenshots can't be uploaded to a PR description with `gh`, so they're shown locally and
  recorded as "checked by". Is that enough?

## Log

Rules are changed through a PR to the spx repo's `skills/pr-review/`, and each new entry
links the PR that applied it. Some older entries have no link.

Append-only, one entry per correction:

```
- <YYYY-MM-DD>, <repo> PR #<n>: <what went wrong> → <rule change, file and section> (PR <link>)
```
- 2026-09-30, mdserver PR #3 (retro): code-review via the Skill tool from the pass 1 subagent
  ignored the PR number and reviewed the main checkout's last commit; `claude -p` from the PR
  worktree reviewed the right diff (open question answered: it reviews its cwd's checkout) →
  standard.md, Pass 1 step 6: run `claude -p` from the PR worktree and check the target
- 2026-10-17, spx PR #19: flagged "list/filter/editor keys unproven" and "unusual input renders
  differently" as risks on a go.mod/go.sum-only dependency bump with a passing suite and clean
  govulncheck → spx review profile (CLAUDE.md, PR #20): accepted risk, valid while the diff
  touches no .go file. No change to standard.md.
- 2026-10-18, dotfiles PR #2: applied the pass 1 fix "run `spx sweep` first" for a read-after-sweep
  finding; it made the failure worse (a merged PR moves the spec to done/ before the read), and
  the person caught it → standard.md, Triage: trace a suggested fix against the finding's own
  scenario before applying it
- 2026-10-31, mdserver PR #19: the questions in Presenting assumed the person remembered the spec
  and was looking at the diff; they couldn't answer without a code snippet and said the questions
  lacked context ("assume I've forgotten the details of the spec") → standard.md, Presenting: every
  question stands alone (what the code does now, why it is asked, each option's consequence, a
  snippet or example when the impact is unclear)
- 2026-12-03, feedback on several reviews: the card and the standalone
  questions were put into AskUserQuestion, where long text wrapped into one hard-to-read
  sentence → standard.md, Presenting: the review prints in the main output as the card plus
  numbered D/R/C blocks carrying the context; questions are one short sentence that cites the
  item and have 1-4 word options. SKILL.md updated to match. Keeps the 2026-10-31 need for
  context, moved out of the question tool.
