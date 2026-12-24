# The review standard

A review is good when a person can accept a PR by answering only the questions that need
them, and trust that everything else was checked. The spec says what the work must do; the
review proves it did, and finds what the spec didn't decide.

This file is the rulebook. `SKILL.md` is the workflow. `profile.md` describes the repo's
review profile. `calibration.md` records how these rules have been corrected.

## The report

The report is the PR description. It is regenerated each round, so it always shows the
current state. Sections, in order; omit any without content:

```markdown
<one-sentence outcome, from the spec>

Spec: `tickets/<slug>.md` · Round <n> · Verdict: <ready for you | needs fixes>

## For you
<numbered open decisions and unproven risks, each with file:line links; or "Nothing needs you.">

## Criteria
| # | Criterion | Evidence | Verified |
| - | --------- | -------- | -------- |
| 1 | <short> [<source mark>] | `<test name>` fails on revert / `<command>` → <output> / screenshot | yes / no / unverifiable: why |

## Test depth
Revert: <n>/<m> new tests fail without the change · Coverage: <n> uncovered changed lines
Mutation: <n> mutants (<n> line, <n> targeted) · <n> survived → <n> tests added, <n> dismissed
Skipped (budget): <functions, or none>

## Code review
<n> findings: <n> fixed, <n> dismissed, <n> for you

## Assumptions and deviations
- <from the spec's Log, each with where it shows in the code>

## Cleared
<details><summary><n> items cleared by context</summary>

- <item> — cleared by <spec or profile line, quoted>

</details>

## Review rounds
| Round | Requested | Commit | Verified |
| ----- | --------- | ------ | -------- |
| 2 | 1. <request> | <sha> | yes |
```

## Evidence

Every acceptance criterion gets evidence of one of these kinds, strongest first:

1. **Test:** named, and it fails when the non-test changes are reverted.
2. **Command:** the exact command and the relevant part of its real output.
3. **Screenshot or recording:** for visual changes. See Presenting.
4. **Unverifiable:** say why. It goes to the person as an unproven risk.

"Tests pass" is not evidence for a specific criterion.

## Pass 1: cold verify

A fresh `general-purpose` subagent that sees only the spec, the PR and the repo. It never
sees the implementing conversation. It must not edit the PR's worktree; mutation happens in
a throwaway worktree it creates and removes.

It runs, in order:

1. **Verification:** every command and manual step in the spec's Verification.
2. **Criteria:** check each criterion's evidence against the kinds above.
3. **Revert check:** in the throwaway worktree, revert the non-test changes and run the new
   tests. Each test for new behavior must fail. Regression guards that also pass before the
   change are fine; say which they are.
4. **Coverage:** run the repo's coverage on the changed files, if it can. Uncovered changed
   lines are findings on their own; don't mutate them.
5. **Mutation** (see Test depth).
6. **Code review:** from the PR worktree, run `claude -p "/code-review <PR number>"`, without
   `--comment` or `--fix`. It reviews the checkout it runs in, so don't use the Skill tool from
   the subagent, whose directory is the main checkout. Check that the output names the PR's
   commits; if it doesn't, review the diff by hand and say so.
7. **Trace:** match each diff hunk to a criterion or Step. A hunk that matches neither is
   untraced.
8. **Look here:** check the hunks against the look-here checklist and the profile's
   invariants.

### What reaches the person

Only two kinds of item:

- **Open decision:** a behavior choice that neither the spec nor the profile settles. Say
  what the code does now, and the alternatives.
- **Unproven risk:** a concrete failure scenario — specific inputs or timing, and the wrong
  result — that the verifier couldn't rule out with evidence.

"This hunk uses concurrency" is not an item. "If `Stop()` runs while shutdown is in progress,
`Shutdown` is called twice, and no test covers it" is. A standard, named pattern with clean
tooling (for example, the race detector) produces no scenario, so it isn't flagged.

Everything else is either **answered** (with the evidence that answers it) or a **finding**
for triage.

### Look-here checklist

Where pass 1 looks for open decisions and unproven risks. These are places to look, not
reasons to flag.

- **Judgment:** untraced hunks; hunks implementing a Log assumption or a `[default]` criterion
  or decision (one the person never stated); deviations from Design or Steps; errors
  swallowed, reinterpreted or defaulted.
- **Hard to test:** concurrency that isn't a named standard pattern; timing, timeouts and
  retries; process startup, exit and signals; wrappers that apply to every request or call;
  tests weakened (assertions changed or removed, tests skipped, lint or type checks
  suppressed).
- **Costly if wrong:** trust boundaries (new routes, external input, auth, paths, SQL, shell or
  HTML built from input, secrets, CSRF and CORS); persistent data (schema, migrations, writes,
  deletes, file formats); public contracts (exported API, CLI flags, exit codes, URLs, status
  codes, config keys, environment variables); new dependencies, CI and build scripts.

### Pass 1 prompt

Fill in the placeholders; change nothing else, so results stay comparable.

```
You are verifying a pull request with no access to the conversation that produced it.
Your job is to prove or disprove that it does what its spec says, and to find what the
spec didn't decide.

Spec: <SPEC_PATH>
PR: #<PR_NUMBER>   (read it with `gh pr view <PR_NUMBER>` and `gh pr diff <PR_NUMBER>`)
Worktree: <WORKTREE_PATH>   (read AGENTS.md or CLAUDE.md first, if present)
Rules: <SKILL_DIR>/standard.md, sections "Evidence", "Pass 1: cold verify" and
"Test depth". Read them before starting.

Do not edit <WORKTREE_PATH>. For the revert check and mutation, create a throwaway
worktree with `git worktree add --detach <tmp dir> <PR head sha>`, and remove it with
`git worktree remove --force` when done.

For mutation, write the mutants as a JSON list (objects with `file`, `old`, `new` and
`test`, the test command, which should exit 125 when the build fails) and run
`python3 <SKILL_DIR>/scripts/run-mutants.py <list> <throwaway worktree>`. Correct each
`compile-error` mutant without changing its intended fault and re-run it once. Report
`not-applied` mutants and any remaining `compile-error` mutants as findings.

Report exactly in this format:

VERDICT: pass | fail   (fail if any criterion is not verified)

CRITERIA:
- <n>: verified | failed | unverifiable — <evidence or reason>

TEST DEPTH:
revert: <n>/<m> fail without the change; regression guards: <names or none>
coverage: <uncovered changed lines with file:line, or "not available">
mutation: <n> line, <n> targeted; survived: <file:line — mutation — why it matters>
skipped (budget): <functions or none>

FINDINGS:   (code review, surviving mutants, uncovered lines, verification failures)
- <file:line> — <what's wrong> — <suggested fix> — <mechanical | behavioral>

UNTRACED:
- <file:line range> — <what it does>
(or "none")

OPEN DECISIONS:
- <file:line> — <what the code does now> — <alternatives>
(or "none")

UNPROVEN RISKS:
- <file:line> — <concrete scenario: inputs or timing → wrong result> — <why evidence can't
  rule it out>
(or "none")

ANSWERED:
- <file:line> — <question checked> — <evidence that answers it>
(or "none")
```

## Test depth

No triggers: every PR gets the same steps, within a budget.

1. **Revert check.**
2. **Coverage of changed lines,** when the repo has a coverage command (the repo's
   `Coverage:` line, or the language's standard tool).
3. **Line mutation:** one mutant per covered changed line. Use the repo's `Mutation:` tool if
   it names one; otherwise write each mutation as a list entry: flip a condition, shift a
   boundary, drop a call, return early, swap a value.
4. **Targeted mutation:** 2 or 3 faults per acceptance criterion and per profile invariant the
   diff touches: "what change would make this false?" Check that a test catches each.

**Running mutants:** write the line and targeted mutants as one list and run it with
`scripts/run-mutants.py`, which applies each, runs its test command, restores the file and
prints `killed`, `survived`, `compile-error`, `not-applied` or `timed-out` per mutant. A
`compile-error` mutant (the test command exited 125 or was killed by a signal) did not test anything: correct it
without changing its intended fault and re-run it once. `not-applied` mutants (the old text
was not found exactly once) and any `compile-error` mutants left after the retry are
findings, not kills. A `timed-out` mutant is not a kill either.

**Don't mutate:** logging, metrics and tracing; sleeps, deadlines and timeouts; capacity and
allocation hints; config flag reads; debug-only assertions; test code.

**Budget:** at most 25 line mutants and 10 minutes of test time per round. When the budget runs
out, spend it on functions in this order: most new branches, most boundary logic
(comparisons, arithmetic, slicing, parsing), most mocking in their tests. List what didn't fit.

A surviving mutant is a finding: a missing test (behavioral) or an equivalent mutant
(dismiss with the reason).

## Pass 2: context filter

A fresh `general-purpose` subagent that sees pass 1's open decisions and unproven risks, the
spec and the repo's review profile. Nothing else.

It may **clear** an item only by quoting a specific line of the spec or the profile that
settles it. General reasoning ("it's a local tool, so this is probably fine") is not a
citation. It may also **raise** an item's severity when context makes it worse, and it
**restores** any accepted risk whose `Valid while:` condition the diff breaks.

### Pass 2 prompt

```
You are filtering review concerns using written context only.

Spec: <SPEC_PATH>
Review profile: the "Review profile" section of <PROFILE_PATH>
Concerns (from a reviewer who did not have this context):
<PASS_1_OPEN_DECISIONS_AND_UNPROVEN_RISKS>
Diff, only to check "Valid while" conditions: `gh pr diff <PR_NUMBER>`

For each concern, decide:
- CLEARED: a specific line of the spec or profile settles it. Quote the line exactly.
- RAISED: context makes it more serious. Say which line and why.
- FOR PERSON: nothing written settles it.

Reasoning that isn't a quoted line is never enough to clear a concern. When in doubt,
FOR PERSON.

Also report any accepted risk whose "Valid while" condition the diff breaks.

Report exactly in this format:

- <concern, short> — CLEARED | RAISED | FOR PERSON — <quoted line, or why nothing settles it>

BROKEN CONDITIONS:
- <accepted risk> — <what in the diff breaks it>
(or "none")
```

## Triage

Every finding from pass 1 gets exactly one outcome:

- **Fix:** mechanical, or a missing test for behavior the spec already defines. Fix it in its
  own commit: `Fix review finding: <what>` or `Add test: <what>`.
  Before applying a suggested fix, trace it against the finding's own scenario: a fix that
  reorders steps must not turn the finding's failure into a different one.
- **Dismiss:** a false positive or an equivalent mutant. Record the reason with `spx log`.
- **Escalate:** the fix would change public behavior, data or scope. It becomes an open
  decision.

When triage made commits, run pass 1 again before presenting. Do this at most twice; after
that, present what's left.

## Presenting

How the review is printed and asked is in `presenting.md`. Read it before step 5 of
`SKILL.md`.

## Rounds

- **Send back:** run `spx log` with `Needs fixes (round <n>): 1. … 2. …`, numbered. Fix each item
  in its own commit, `Fix review item <n>.<i>: <what>`. Then run pass 1 on the whole branch,
  not only the new commits.
- **Changing an acceptance criterion** during review is a spec change: it needs the person's
  yes, recorded with `spx amend`, and the report marks the changed criteria.
- Requests can come from chat or PR comments. Copy each one into the Log with `spx log` and a number, so
  nothing lives only in a PR thread.

## Accepting

GitHub doesn't let authors approve their own PRs, and the repo copy of the spec is final
before the person decides, so acceptance is recorded outside it:

- a PR comment `Accepted: <name>, <YYYY-MM-DD>, round <n>`;
- the PR label `accepted`, and the PR marked ready for review;
- the spec store: `spx accept` adds the `Accepted:` Log entry, and `spx sweep` turns the spec into
  a receipt once the PR merges.

The approver's name comes from `git config user.name`.
