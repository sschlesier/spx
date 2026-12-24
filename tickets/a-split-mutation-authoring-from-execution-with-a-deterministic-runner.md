---
agent: "Use spx for every store step; never edit the store by hand. `spx help <command>` shows one command; `spx help --brief` the short guide."
title: "A: Split mutation authoring from execution with a deterministic runner"
type: task
priority: 2
depends-on: []
parent: cut-pr-review-wall-clock-time-without-degrading-mutation-results
approved: "Scott Schlesier, 2026-12-24: Mutation runner with five statuses, JSON list, 125 for compile-error, one verifier retry. Cold read: not run"
stage: started
status: done
---

pr-review's verifier writes a list of mutants and a shipped script applies and runs each one, so mutation no longer depends on a script the agent writes inline, and a mutant that did not apply is reported instead of silently skipped.

## Acceptance criteria

- [x] `skills/pr-review/scripts/` has a stack-neutral Python 3 runner that takes a mutant list (a JSON array of objects with `file`, `old`, `new` and `test`, the test command) and a worktree path, and prints one line per mutant: `killed`, `survived`, `compile-error`, `not-applied` or `timed-out`. [you]
- [x] A mutant whose old text is not found exactly once is `not-applied`, and the runner's final line counts each status. [default]
- [x] A test run that exceeds the per-mutant timeout is `timed-out`, never `killed`. The timeout is the runner's `--timeout <seconds>` flag, default 300. [you]
- [x] The runner restores the file after each mutant and leaves the worktree clean when it finishes or is interrupted; a run killed beyond catching (SIGKILL) leaves the file restored by the next run on that worktree. [you]
- [x] A test command that exits 125, or is killed by a signal, makes the mutant `compile-error`, never `killed`. [you]
- [x] `standard.md`'s Pass 1 prompt and Test depth tell the verifier to write the list, run the runner, correct each `compile-error` mutant without changing its intended fault and re-run it once, and to report `not-applied` mutants and any remaining `compile-error` mutants as findings. [you]

## Verification

- Runner tests (Python `unittest`, beside the runner, run with `python3 -m unittest`) with a fake test command: a killed, a survived, a compile-error (exit 125), a not-applied and a timed-out mutant.
- Replay PR 85's 24 mutants through the runner with a test command that exits 125 on a build failure; the per-mutant results match the epic's experiment 4 (13 killed, 7 compile-error, 2 survived, 2 not-applied; data in `~/.local/share/spx-exp4-replay/`).

## Design

The runner takes the test command as input, so the skill stays stack neutral. It runs mutants serially; parallel execution is child B. [default]

The runner's tests are `unittest` files beside it and run by hand; no CI step is added. [you]

The runner never rewrites a mutant: the retry of a `compile-error` mutant is the verifier's, by editing the list. [you]

The runner exits 0 when it ran every mutant, whatever the results; it exits 2 on bad arguments or an unreadable list. A list entry with a missing field is `not-applied`. [default]

## Boundaries

No change to which mutants the verifier chooses, or to the budget.

## Log

- 2026-12-23: Drafted
- 2026-12-23: Adopted by `spx/cut-pr-review-wall-clock-time-without-degrading-mutation-results`
- 2026-12-23: Review 1: JSON list, Python 3, --timeout default 300 s settled; PR 85 replay kept, results to be logged before approval; where runner tests live is open
- 2026-12-23: Review 2: runner tests are Python unittest beside the runner, no CI step; only the PR 85 replay results are outstanding before approval
- 2026-12-24: Review 3: compile-error status (test command exits 125) and one verifier retry settled; PR 85 replay baseline taken from the epic's experiment 4, so approval no longer waits on it
- 2026-12-24: Approved: Scott Schlesier, 2026-12-24: Mutation runner with five statuses, JSON list, 125 for compile-error, one verifier retry. Cold read: not run
- 2026-12-24: Started on branch mutation-runner-script
- 2026-12-24: PR 85 replay through run-mutants.py (24 mutants, test command exits 125 on build failure): 13 killed, 2 survived, 7 compile-error, 2 not-applied, matching experiment 4 mutant by mutant. Mutant 16 (ops/start.go) is killed only when the test command covers ./..., so the replay command ran ./... for it; the other mutants ran the scope of their package.
- 2026-12-24: Status: in-review
- 2026-12-24: Amended: PR review R1/R2 (user's yes): signal-killed test commands are compile-error; a SIGKILLed run's file is restored by the next run
- 2026-12-24: Review dismissals (round 1): journal key built from realpath vs path and a constant key survive only because no test uses two or symlinked worktrees (low value, equivalent for serial single-worktree runs); dropping proc.wait() in kill_group leaves a zombie only (no effect on results).
- 2026-12-24: Review round 1 answers: D1 keep the journal in the system temp dir; R1 stale-journal overwrite accepted; R2 (two runners on one worktree, no lock) accepted on the grounds that parallel runs are not meant to share a worktree; C1 confirmed.
- 2026-12-24: Status: done: Reviewed round 1: runner and standard.md change verified; PR 85 replay matches experiment 4; criteria 4 and 5 amended with the user's yes
