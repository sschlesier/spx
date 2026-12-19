---
name: implement-spec
description: Implement an approved spec from the spx spec store - start it on a branch and worktree, build it, tick each acceptance criterion as it is met, run its Verification, then hand off to pr-review. Use when asked to implement, build, work on or start an approved spec or ticket, and when spec-review approves a spec with "Approve and start" or in plan mode. A spec that isn't approved goes to spec-review first.
allowed-tools: Bash(spx *)
---

# Implement spec

Goal: an approved spec built, each acceptance criterion ticked as it is met, its
Verification passing locally, and the work handed to `pr-review`.

**Only approved specs.** Look up the spec's status in the store first. If it is a draft, say
so and run `spec-review` on it instead; never implement a draft. If it is dropped or done,
say so and stop. Approved: carry on. Started: it is already in progress, so resume it and
skip the `spx start` below.

## Store guide (spx)

!`spx help --brief || echo "spx help --brief failed: stop and tell the user to install or upgrade spx."`

Write spec content to a file in the scratchpad and hand the file to the command. When an
`spx` command exits non-zero, follow the exit codes in the brief and report the refusal;
never work around it by touching the store another way. For a command's detail, run
`spx help <command>`.

## 1. Start

Start the spec with `spx start <slug> --branch <name>`. If it exits 3 because a dependency
is not done, report which and stop. Then create the worktree in the project repo on that
branch; if the repo opts out of worktrees, create the branch in the checkout. The repo
gets no copy of the spec yet: `pr-review` places it when the PR opens.

## 2. Implement

While implementing, stop and ask only when a gap would change public behavior, data or
scope (the spec's Boundaries can tighten this). For anything else, record the assumption
with `spx log` and continue. Tick each acceptance criterion as it is met
with `spx check`. Change the Outcome, criteria, Design or Boundaries only with the user's
yes, through `spx amend`. If the user abandons the work, `spx drop` it, after their yes.

## 3. Close

When done, run the spec's Verification locally, then invoke the `pr-review` skill
immediately. Don't ask whether to review, open a PR or stop first: anything worth a spec is
worth a PR review, and this applies on every path, including "Approve and start" and plan
mode. `pr-review` opens the PR, verifies the work, gets the person's acceptance and records
it.
