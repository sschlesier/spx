---
agent: "Use spx for every store step; never edit the store by hand. `spx help <command>` shows one command; `spx help --brief` the short guide."
title: Flatten the live spec folders into one folder per project
type: feature
priority: 2
depends-on:
parent:
approved: "Scott Schlesier, 2026-12-15: Scott Schlesier, 2026-12-15: flatten draft/approved/started into <project>/*.md with a stage: field; major version; confirmed migration, exit 6 if refused or non-interactive. Cold read: not run. Cold read: not run"
status: done
---

Active specs (draft, approved, started) live together in `<project>/<slug>.md` with a `stage:` frontmatter field, so a spec's path stays the same while it is worked on; `done/` and `dropped/` stay folders, and the first spx run on an old store migrates it after the user confirms.

## Context

Today a spec's status is the folder it is in (`draft/`, `approved/`, `started/`), so every transition moves the file and its path changes during its working life. That makes the store awkward to browse and search with ordinary tools. Listing speed is not a reason: a store holds tens to low hundreds of specs. Terminal states stay as folders because they hold most of the files and are the clutter worth hiding. A started spec already has a `status:` field for its progress (in-progress, in-review, done), which is why the lifecycle field needs a different name.

This is a breaking change to the store format, released as a major version (3.0.0). An older spx pointed at a migrated store lists nothing, which is why migration is confirmed and refusing it points back to the last 2.x release.

## Out of scope

- Moving `done/` or `dropped/` into the flat folder, or adding a stage field to them.
- Changing the meaning of the existing `status:` progress field or the `spx status` command.
- Cutting the release or tagging 3.0.0; the maintainer does that with the release process.
- Updating skills outside this repo. The `pr-review` skill names `started/` in a path; that follow-up is noted in the Log when this ships.

## Acceptance criteria

- [x] Specs in draft, approved and started stages are read from `<project>/<slug>.md`, and each lists with the stage its `stage:` field names. [you]
- [x] `spx approve`, `start` and `send-back` change the spec's stage in place, without moving the file, and each still commits and pushes as before. [default]
- [x] `spx new` writes the spec to `<project>/<slug>.md` with `stage: draft`; an input file that already sets `stage:` is refused with exit 2, like the other spx-filled fields. [default]
- [x] `spx edit`, `amend` and the TUI's `e` leave a spec's `stage:` as it was. [default]
- [x] `spx close` moves a spec to `done/` and `spx drop` to `dropped/`, in both cases without a `stage:` field in the moved file; `spx reopen` brings a dropped spec back to `<project>/<slug>.md` with `stage: draft`. [default]
- [x] On every command that reads the store, a store with spec files in a project's `draft/`, `approved/` or `started/` folder triggers the migration step before anything else runs. `spx help`, `--version` and usage errors do not read the store and are not affected. [you]
- [x] The migration step prints how many specs in how many projects will move, and asks the user to confirm, defaulting to no. [you]
- [x] On confirmation, every spec in those folders moves to `<project>/<slug>.md` with `stage:` set to its former folder name, any other frontmatter and the body unchanged, and the emptied folders are removed. The whole migration is one commit, pushed like any other store commit, after which the original command runs. [default]
- [x] When stdin is not a terminal, nothing is prompted or changed, and spx exits 6 with the message described in Design. [you]
- [x] If the user declines, nothing in the store changes, and spx exits with exit code 6 ("migration required") and a message that says the store needs migrating and that to keep using the old layout the user should install the last 2.x release of spx. [you]
- [x] The migration is refused with exit 4 and no change when the store is not a git repo or on main, has an index lock, has an uncommitted change under a project, or when two specs in one project would end up with the same slug. [default]
- [x] Re-running after an interrupted migration finishes it rather than failing: the layout is detected from the folders, with no version marker file. [you]
- [x] A flat spec file whose `stage:` is missing or not one of draft, approved, started is listed as a draft. [you]
- [x] Changes to flat spec files show in the TUI within about a second, as they do today. [repo]
- [x] `spx help --skill`, `CLAUDE.md` and the README describe the flat layout, the `stage:` field and exit code 6, and no longer name `draft/`, `approved/` or `started/` as folders. [default]

## Verification

- `go vet ./...`
- `go test ./...`
- `go build .`
- Migration tests build an old-layout store in a temporary git repo and assert: the layout after, the single commit, the refusal paths (declined, dirty, off main, slug collision) leaving the tree untouched and the exit codes, an interrupted run completing on the next, and a non-interactive run.
- A test reads a flat store and asserts every transition command (`new`, `approve`, `start`, `send-back`, `drop`, `reopen`, `close`, `edit`, `amend`) leaves the stage and the file path as the criteria say.

## Design

- **Field name `stage:`.** `status:` is taken by progress on started specs. [you]
- **Detection is by layout, not a marker file.** Spec files in a project's `draft/`, `approved/` or `started/` mean the store is old; this also makes an interrupted migration resumable. [you]
- **Non-interactive runs:** when stdin is not a terminal there is no prompt; spx exits 6 without migrating. The message states what happened (the store uses the old layout and needs migrating), that an agent cannot confirm it, and what to do: tell the user to run any spx command in a terminal and confirm, or to install the last 2.x release to keep the old layout. [you]
- **Exit code 6 is added to `ops.ExitCodes`**, so the guide and the tests that check the list pick it up. [you]
- **Migration commit message:** `spx: migrate store to flat layout`, covering every project in one commit. This is the one commit not named `<project>: <verb> <slug>`. [default]
- **Flags:** data migration, config change (a store format change that an older spx cannot read). [repo]

## Boundaries

Stop and ask if: the migration would need to touch anything other than spec files and the emptied folders (for instance a stray non-spec file inside `draft/`).

## Log

- 2026-12-15: Approved: Scott Schlesier, 2026-12-15: Scott Schlesier, 2026-12-15: flatten draft/approved/started into <project>/*.md with a stage: field; major version; confirmed migration, exit 6 if refused or non-interactive. Cold read: not run. Cold read: not run
- 2026-12-15: Started on branch flatten-spec-folders
- 2026-12-15: Assumption: a stray non-spec entry (any file that is not a visible .md, a directory, a hidden file) in draft/, approved/ or started/ makes the migration refuse with exit 4 and change nothing, per the Boundaries; it moves nothing and asks no question.
- 2026-12-15: Assumption: spx edit and amend restore the stored stage: when the input file has no stage: line at all (an agent's own copy), and refuse a stage: that differs, like the other spx-filled fields.
- 2026-12-15: Assumption: an interrupted migration is finished when its leftovers (old files deleted in the tree, their flat copies identical to what the migration writes) are the only uncommitted changes; any other uncommitted change under an affected project refuses with exit 4.
- 2026-12-15: Follow-up (out of scope here): the pr-review skill names started/ in a path and needs updating to <project>/<slug>.md.
- 2026-12-15: Status: in-review: Implementation done; Verification passes locally
- 2026-12-15: Review dismissal: a flat spec with a missing or invalid stage: is not rewritten by status-preserving commands; the spec says it lists as a draft, and the next stage change writes the field.
- 2026-12-15: Review dismissal: symlinked specs in old folders are refused as non-spec entries; refusing changes nothing and is the safe side of the Boundaries rule.
- 2026-12-15: Review dismissal: the surviving mutant dropping the D guard in leftovers is equivalent for an edited old spec, because PlanMigration already refuses a flat copy that differs from what the migration would write.
- 2026-12-15: Review: spx rev and spx epic run the migration step first on a pre-3.0 store, as the criterion 'every command that reads the store' requires; CLAUDE.md now says so.
- 2026-12-15: Review dismissal: unstaged rename states and concurrent spx runs planning the migration outside the lock are nits for a one-user store; refusing or failing with exit 5 changes nothing.
- 2026-12-15: Review decision (C1): hidden entries such as .DS_Store in draft/, approved/ or started/ are ignored by the migration and left in place, replacing the earlier assumption that they refuse it. Checked the real store: no README.md or other .md sits directly in a project folder, so D1 stays as is.
- 2026-12-15: Status: done: Reviewed round 1: all 15 criteria verified; hidden entries ignored by the migration per the user; README.md check found none; real-terminal check accepted untested
