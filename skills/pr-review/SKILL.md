---
name: pr-review
description: Review a spec'd change on its GitHub PR so a person only answers what needs them - evidence for each acceptance criterion, a cold verify (tests, revert check, mutation, code review), a context filter, then open decisions and unproven risks for the person, an explicit accept, and a calibration step that refines the rules. Use when implementation of an approved spec is done, when asked to review, verify or accept a PR for a spec, or to run another round after fixes. Also answers to /pr-review.
allowed-tools: Bash(spx *)
hooks:
  PostToolUse:
    - matcher: AskUserQuestion
      hooks:
        - type: command
          command: |-
            IFS= read -r script <<'SKILL_PATH'
            {{skill_dir}}/scripts/record-answers.py
            SKILL_PATH
            python3 "$script"
---

# PR review

Goal: a PR whose spec criteria are proven, whose open questions the person has answered, and
whose acceptance is recorded. Read `standard.md` first, `presenting.md` before step 5, and `profile.md` on the first review
in a repo.

**Never accept without an explicit yes from the user in this conversation.** Being asked to
run this is not the yes.

**Ask every question to the user with AskUserQuestion**, never as prose, but keep it short:
one sentence, options of 1-4 words, one-line descriptions, up to 4 questions per call. Detail
belongs in the review page, and the question refers to it by item
number ("D1"). **Write and open the page, then print its link and a one-line verdict as the
last output before the question, with nothing in between**, as `presenting.md` shows; read it before step 5. Mark an option "(Recommended)" only where
`standard.md` allows it. Give every question the header for its type, which also marks it as
this skill's: `PR decision` (open decision), `PR risk` (unproven risk), `PR check` (cleared item
or screenshot), `PR profile` (draft profile), `PR accept` (step 7's decision) and
`PR calibrate` (step 8). A hook records the answers by header; never mention it in the review. Only if the tool isn't available, fall back to a numbered list with the
same rules.

Scope: work specced with `spec-review`, which always gets a PR on GitHub. For a PR without a
spec, say so and suggest `/code-review` instead.

Entry: `implement-spec` hands off here as soon as implementation is done. Start at step 0
without asking whether to review; the first thing the person is asked is what step 5
presents.

## Store guide (from spx)

!`spx help --brief || echo "spx help --brief failed: stop and tell the user to install or upgrade spx."`

Every status, tick and Log change to the spec is an `spx` command from the brief above, run
from the work branch. Never edit `tickets/<slug>.md` by hand. After any change to the spec,
run `spx place`, then commit and push the placed file before anything else is pushed.
When an `spx` command exits non-zero, follow the exit codes in the brief and report the
refusal; never work around it by touching the store another way. For a command's detail, run
`spx help <command>`.

## 0. Setup

- **Spec:** the started spec in the store, `<root>/<project>/<slug>.md`, with the
  root from the brief. Read it, including the Log. If the placed copy in the repo
  (`tickets/<slug>.md`, or the repo's `Ticket folder:`) exists and differs, say so.
- **Profile:** the `## Review profile` section of `AGENTS.md` or `CLAUDE.md`. If there isn't
  one, draft it as `profile.md` says, and include it in step 5's questions.
- **PR:** `gh pr view --json number,url,state,isDraft,body` on the branch. None yet: step 1
  opens it.
- Run `spx sweep` last, so merged work is closed after the spec has been read.

## 1. Report and PR

Skip on later rounds; go to step 2.

1. From the spec and its Log, draft the report as `standard.md` shows: evidence for each
   criterion, assumptions, deviations. Run the spec's Verification now, so the evidence is
   real.
2. Run `spx status <slug> in-review`, then `spx place <slug>`, commit the placed file, and
   push.
3. Open a draft PR: `gh pr create --draft --title "<spec title>" --body-file <report file>`.
   Write the report file in the scratchpad.

## 2. Pass 1: cold verify

Run the pass 1 prompt from `standard.md` in a fresh `general-purpose` subagent. Fill in
`<SPEC_PATH>` (the store file), `<PR_NUMBER>`, `<WORKTREE_PATH>` and `<SKILL_DIR>` (this
skill's folder).

## 3. Triage

Apply `standard.md`'s triage to every pass 1 finding: fix, dismiss or escalate. Record
dismissals with `spx log`. Push the fix commits. After any `spx log`, `check` or `amend`, re-place the spec, commit
and push it. If there were any fixes, run pass 1 again (at most twice), then continue.

## 4. Pass 2: context filter

If pass 1 left open decisions or unproven risks, run the pass 2 prompt in a fresh
`general-purpose` subagent. Otherwise skip it.

## 5. Report and present

1. Regenerate the report with the results and update the PR: `gh pr edit <n> --body-file <file>`.
2. Write the review page and open it, then ask the short questions, as `presenting.md`
   says: the card, then a numbered block for each open decision (no
   recommendation), unproven risk, the one random cleared item and screenshot, and the draft
   profile if this is the repo's first review, then the criteria table. Page first, ask second.
3. Apply the answers: a decision that changes the code is a fix for this round; one that
   changes a criterion needs the spec change rule, through `spx amend` after the user's yes;
   then `spx place`, commit and push.

## 6. Finalize

After the answers are applied, and before asking for the decision, make the spec's last edit
so that accepting needs no commit.

- **Clean:** every criterion verified, and no open decision or unproven risk left. Run
  `spx check <slug> <n>...` for the criteria, then
  `spx status <slug> done "Reviewed round <n>: <completion note>"`, then `spx place <slug>`,
  commit and push. It records the review result, not acceptance.
- **Not clean:** leave `status: in-review`, and say which concern stopped it.

## 7. Decide

Ask with AskUserQuestion, in one call, short as `presenting.md` says: the
decision below, and step 8's calibration question. First regenerate the page with the final
numbers, and any concern that stopped step 6, and print its link and verdict as the last output before the question. The
question only says "Accept this PR?".

- **Accept:** record acceptance (below). The person merges later.
- **Accept and merge:** record acceptance, then `gh pr merge <n> --merge --delete-branch`,
  then `spx sweep`.
- **Send back:** `spx log <slug> "Needs fixes (round <n>): …"` as `standard.md`'s Rounds
  section says, and if step 6 marked the spec done, `spx status <slug> in-review` too, and untick the failed criteria with
  `spx check <slug> <n>... --uncheck`. Run
  `spx place <slug>`, commit and push. Fix each item, then start again at step 2.
- **Leave as is:** no change.

Record acceptance only after the user's yes and after the final `spx place` is committed and
pushed, with `spx accept <slug> --pr <url> "<completion note>" --round <n>` on the work
branch. If it exits 3 because the repo copy differs, run `spx place`, commit, push and retry.
Then add the `accepted` label (create it if it's missing), post the `Accepted:` comment and
run `gh pr ready <n>`, as `standard.md`'s Accepting section says. If step 6 didn't mark the
spec done, the person is accepting the concerns: run `spx check`, `spx status <slug> done`
with the concerns in the note, `spx place`, commit and push first.

The merge closes the spec: `spx sweep` (run at the start of either skill) or `spx close`
does it from wherever the session is.

## 8. Calibrate

Ask **"Did the review get anything wrong?"** as a second question in step 7's call, never as
a separate step. Options:

- Nothing (Recommended)
- Flagged something that didn't need me
- Missed something I caught
- Cleared something it shouldn't have

Carry out the decision first. For anything but "Nothing", then ask what went wrong. Before
proposing a rule change, read `calibration.md` so the same fix isn't tried twice. Propose the
smallest rule change that would have fixed it: a change to `standard.md` (the look-here
checklist, the don't-mutate list, the budget, a prompt) or to the repo's review profile.

Never edit the installed `standard.md` or `calibration.md`: they are copies of the ones in
the spx repo's `skills/pr-review/`, and `spx skills install` refuses to upgrade an edited copy.
Show the person the proposed rule change. It is made in the spx repo, through a PR that also adds the correction to
`calibration.md`'s Log.

A change to the repo's review profile is a commit on the PR branch, made after the person's yes.

When the answer is "Nothing", edit no rule file.
