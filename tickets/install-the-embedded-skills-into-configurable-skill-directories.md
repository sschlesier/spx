---
agent: "Use spx for every store step; never edit the store by hand. `spx help <command>` shows one command; `spx help --brief` the short guide."
title: Install the embedded skills into a skill directory
type: feature
priority: 2
depends-on: [embed-the-spec-skills-in-spx-and-list-them]
parent: ship-and-maintain-the-spec-skills-with-spx
approved: "Scott Schlesier, 2026-12-15: Scott Schlesier, 2026-12-15: spx skills install --target <dir> (single required target), refuse edited/foreign skills, upgrade unmodified ones, fill {{skill_dir}} at install. Cold read: not run. Cold read: not run"
stage: started
status: done
---

`spx skills install --target <dir>` copies the skills the installed spx ships into that skill directory, and running it again after an spx upgrade brings them up to date without overwriting anything I changed, so a machine has matching skills wherever its agent looks.

## Context

Where an agent reads skills differs: Claude Code documents `~/.claude/skills`, this machine runs it with `CLAUDE_CONFIG_DIR=~/.config/claude` and it loads `~/.config/claude/skills`, and nothing documents `~/.agents/skills` or an XDG path for Claude. So spx assumes no location: the caller names the one directory.

## Out of scope

- Verifying installed skills and removing them (the next spec).
- Installing into several directories in one command, or remembering a directory in an environment variable or config file. Run the command once per directory.
- Installing on `brew upgrade`, and any change to the Homebrew formula.
- Installing a subset of the skills.
- Removing a skill a later spx no longer ships.
- Editing the chezmoi dotfiles or the marketplace.

## Acceptance criteria

- [x] `spx skills install --target <dir>` copies every shipped skill into `<dir>/<skill-name>/`, creating `<dir>` if missing, and prints one line per skill saying installed, upgraded, unchanged or refused. [you]
- [x] `--target` is required: without it, or with an empty value, the command exits 2 with usage and writes nothing. spx reads no environment variable or config file for the directory and has no default. [you]
- [x] A leading `~` in the target means the home directory, and a relative path is relative to the directory spx was run from. [default]
- [x] Installing twice in a row rewrites no file: the second run reports unchanged for every skill and leaves every file's modification time as it was. [default]
- [x] An installed skill whose files are all as an earlier spx installed them is replaced as a whole by the shipped version, including deleting files the shipped version no longer has, and is reported as upgraded. [you]
- [x] A skill directory that has a file changed, added or removed since install, that was not installed by spx, that has a file spx can't read, or that is a symlink, is not touched: it is reported as refused, the other skills are still installed, and the command exits 3 at the end. `--force` replaces it. [you]
- [x] A copy that fails part way leaves the previously installed version of that skill intact. [default]
- [x] A text file in a skill that contains `{{skill_dir}}` is written with every occurrence replaced by the absolute path of that skill's installed directory (`~` and a relative target resolved, symlinks not resolved), and the shipped `pr-review` skill's hook runs `scripts/record-answers.py` through it, so the hook works in any target. A target whose path contains a line break exits 2 and writes nothing. [you]
- [x] No shipped skill file names a fixed home path (`~/.claude`, `.config/claude`, `.agents`, `/Users/`). [default]
- [x] `install` never reads or writes the store and starts no process; the only files written are under `<dir>`. `CLAUDE.md`'s description of what spx writes names the target directory. [repo]

## Verification

- `go vet ./...`
- `go test ./...`
- `go build .`
- Tests run the command against temporary directories and cover: the placeholder replaced in two different targets with different results, a file without it copied byte for byte, a scan of the embedded files for fixed home paths, no `--target` and an empty one (exit 2, nothing written), `~` and relative paths, a first install, a second install (unchanged, same modification times), an upgrade (an installed set from a stand-in older embedded set, including a deleted file), refusal for a modified, an extra, a removed, a foreign and a symlinked skill with the exit code and the other skills still installed, `--force`, and a copy that fails part way.

## Design

- **One explicit target.** spx never guesses where an agent reads skills; `--target` is the only input. [you]
- **Ownership marker.** Each installed skill directory holds a `.spx-skill` file recording the spx version and a SHA-256 for every installed file. "As an earlier spx installed it" means every file matches that record. The record is what the next spec's status reads. [default]
- **Placeholder `{{skill_dir}}`.** It is the only substitution; the embedded files keep the placeholder and only the installed copies have the path. The ownership record holds hashes of the installed bytes, so installing again with a different `--target` is an upgrade, and the next spec's status renders before it compares. [default]
- **Modes.** Files under a skill's `scripts/` are installed 0755, other files 0644, directories 0755. [default]
- **Failure mid-copy** is handled by writing a sibling temporary directory and renaming it into place. [default]
- **Exit codes:** 3 for any refusal; 5 for a target directory spx cannot create or write; 2 for usage errors. No new code is added. [default]

## Boundaries

Don't touch: any directory outside `--target`.

## Log

- 2026-12-15: Adopted by `spx/ship-and-maintain-the-spec-skills-with-spx`
- 2026-12-15: Approved: Scott Schlesier, 2026-12-15: Scott Schlesier, 2026-12-15: spx skills install --target <dir> (single required target), refuse edited/foreign skills, upgrade unmodified ones, fill {{skill_dir}} at install. Cold read: not run. Cold read: not run
- 2026-12-19: Started on branch install-skills-into-directory
- 2026-12-19: Assumed: a skill whose files already match is reported unchanged and its .spx-skill keeps the older version; --force replacing an existing skill reports upgraded; a .DS_Store Finder adds counts as a file added since install, so that skill is refused; the pr-review hook passes the script path through a quoted heredoc so any path without a newline works.
- 2026-12-19: Status: in-review
- 2026-12-19: Review round 1 dismissed: symlink-case mutant (equivalent but for the message); failed-rename rollback untested (needs rename injection); 'skills install -h' exiting 2 matches other commands taking -h only alone; ~user stays literal, as elsewhere in spx.
- 2026-12-19: Review round 1 dismissed: the 'file added since install' mutant only changes the refusal message.
- 2026-12-19: Amended: Review round 1 decisions: refuse a skill with an unreadable file; reject a target containing a line break
- 2026-12-19: Review round 1: keeping the older version in an unchanged skill's record (D1) and the leftovers of a killed install (R1) accepted; the hook reads its version from .spx-skill.
- 2026-12-19: Status: done: Reviewed round 1: 10/10 criteria verified; unreadable skills refused and line-break targets rejected per review
