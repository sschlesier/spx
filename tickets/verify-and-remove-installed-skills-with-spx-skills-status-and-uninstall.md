---
agent: "Use spx for every store step; never edit the store by hand. `spx help <command>` shows one command; `spx help --brief` the short guide."
title: Verify and remove installed skills with spx skills status and uninstall
type: feature
priority: 2
depends-on: [install-the-embedded-skills-into-configurable-skill-directories]
parent: ship-and-maintain-the-spec-skills-with-spx
approved: "Scott Schlesier, 2026-12-15: Scott Schlesier, 2026-12-15: spx skills status/uninstall with --target, exit 3 when not current, brief mentions skills status. Cold read: not run. Cold read: not run"
stage: started
status: done
---

`spx skills status --target <dir>` tells me whether the skills installed in that directory match the spx binary, and `spx skills uninstall --target <dir>` removes them, so I can check and script skill upgrades without opening the files.

## Out of scope

- Fixing what status finds; `install` does that.
- Listing or removing skills this spx no longer ships.
- Several directories in one command, and machine-readable output.

## Acceptance criteria

- [x] `spx skills status --target <dir>` prints one line per shipped skill with its state: current (every file matches what this spx would install there), outdated (every file matches what an earlier spx installed), modified (a file changed, added or removed since install), foreign (the directory exists but spx did not install it, or it is a symlink) or missing. [you]
- [x] `spx skills status` exits 0 when every shipped skill is current, and 3 otherwise. [you]
- [x] `status` and `uninstall` require `--target` and read it exactly as `install` does (same `~` and relative-path rules, exit 2 without it). [default]
- [x] `spx skills uninstall --target <dir>` removes each shipped skill's directory where it is current or outdated, reports each, and leaves `<dir>` and everything else in it. [you]
- [x] `uninstall` leaves a modified or foreign skill alone, reports it as refused and exits 3; `--force` removes it. [default]
- [x] After `install`, `status` reports current for every skill; after a file is edited, modified; after an install by an older embedded set, outdated; after `uninstall`, missing. [default]
- [x] `status` and `uninstall` never read or write the store and start no process; `uninstall` removes only the skill directories it names. [repo]
- [x] The `skills` line in `spx help --brief` names `status`, `install` and `uninstall`, so an agent reading the brief sees that installed skills can be checked. [you]
- [x] The README describes install, status, uninstall and the upgrade flow (`brew upgrade spx`, then `spx skills install --target <dir>`), and `spx help --skill` lists the subcommands. [repo]

## Verification

- `go vet ./...`
- `go test ./...`
- `go build .`
- Tests use temporary directories as in the install spec and cover every state, the exit codes, a status check of two directories installed from different targets, and uninstall with and without `--force`, including that sibling files in the target survive.

## Design

- **Status is judged by content, not version number.** It renders the embedded files for the given target (the install spec's `{{skill_dir}}` substitution), then compares them with the files on disk and with the install record, so a development build with the same version string still shows outdated or current correctly. [default]
- **A symlinked path to the directory skills were installed into is the same target.** The install record holds the installed path, and the files are compared as rendered for it when it names the same directory. [you]
- **Exit 3 reuses "wrong status"** rather than adding a code. [you]

## Boundaries

Don't touch: any directory outside `--target`.

## Log

- 2026-12-15: Adopted by `spx/ship-and-maintain-the-spec-skills-with-spx`
- 2026-12-15: Approved: Scott Schlesier, 2026-12-15: Scott Schlesier, 2026-12-15: spx skills status/uninstall with --target, exit 3 when not current, brief mentions skills status. Cold read: not run. Cold read: not run
- 2026-12-19: Started on branch skills-status-and-uninstall
- 2026-12-19: Assumed: a skill whose record can be read but not its files is modified, one whose record can't be read is foreign; files copied over an install without updating the record count as modified, as install treats them; uninstall exits 0 for a missing skill
- 2026-12-19: Status: in-review
- 2026-12-19: Review round 1: fixed the partly failed uninstall and four smaller findings; dismissed the duplicated text in the approved: line and Log, which is store data from approval, not the implementation
- 2026-12-19: Review round 1, second pass: fixed uninstall --force on a read-only skill directory and three smaller findings
- 2026-12-19: Review round 1, third pass: fixed two wording findings; dismissed the untested error returns in cli_skills_status.go and the install record split nit, which the status tests cover on both sides
- 2026-12-19: Amended: Review round 1 decision: a symlinked path to the installed directory reads as current
- 2026-12-19: Review round 1 decisions: uninstall exits 5 when files of a removed skill are left; status and uninstall carry on past a skill that errors and exit 5; uninstall --force still deletes a plain file named like a skill; accepted that a leftover hidden folder might still load as a skill
- 2026-12-19: Status: done: Reviewed round 1: 9/9 criteria verified; 4 decisions applied, 1 risk accepted; the decision changes are covered by tests but not by a cold pass
