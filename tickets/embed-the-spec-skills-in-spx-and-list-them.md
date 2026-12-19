---
agent: "Use spx for every store step; never edit the store by hand. `spx help <command>` shows one command; `spx help --brief` the short guide."
title: Embed the spec skills in spx and list them
type: feature
priority: 2
depends-on: []
parent: ship-and-maintain-the-spec-skills-with-spx
approved: "Scott Schlesier, 2026-12-15: Scott Schlesier, 2026-12-15: embed the three skills in spx from the chezmoi copy and add spx skills list. Cold read: not run. Cold read: not run"
stage: started
status: done
---

The spx binary carries its own copy of the spec-review, implement-spec and pr-review skills, and `spx skills list` shows the skills the installed version ships, so the spx version fixes the skills' version.

## Context

The skills are maintained in the chezmoi dotfiles and the work plugin marketplace. Each loads `spx help --brief` when it starts, so it is only right against a matching spx. This spec moves the content into this repo and makes the binary carry it; installing it is the next spec.

## Out of scope

- Installing, verifying or removing skills on a machine.
- Editing the chezmoi dotfiles or the marketplace.
- Changing what a skill says, beyond removing `pr-review`'s calibration-issue filing and its references to the work marketplace repo (this repo is public; rule corrections are made in this repo). Also excepted: `spec-review` and `pr-review` name the flat spec path instead of the pre-3.0 status folders. The `pr-review` hook path is in the install spec.

## Acceptance criteria

- [x] The repo holds `skills/spec-review/`, `skills/implement-spec/` and `skills/pr-review/`, each with every file of the skill's current maintained copy (the calibration-issue filing and work repo name removed), and from now on these are the copies to edit. [you]
- [x] The built binary contains every file under `skills/` except those whose name, or a folder's name, starts with `.` or `_`, and serves the same bytes when run on a machine with no source tree. [default]
- [x] `spx skills list` prints one line per shipped skill, sorted by name: the name, a tab, then the `description:` from its SKILL.md frontmatter on one line. [default]
- [x] A directory added under `skills/` is shipped and listed with no code change. [default]
- [x] A directory under `skills/` whose SKILL.md is missing, lacks `name:` or `description:`, or whose `name:` differs from the directory name fails `go test ./...`. [default]
- [x] `spx skills` with no subcommand or an unknown one exits 2 with usage; `spx skills -h` exits 0. [repo]
- [x] `spx skills list` works with no store on disk and starts no process (no git, no gh), like the other usage paths. [repo]
- [x] `spx help`, `spx help --brief` and `spx help --skill` list the `skills` command, and `CLAUDE.md` names the `skills/` directory and the new files in its project structure. [repo]

## Verification

- `go vet ./...`
- `go test ./...`
- `go build .`
- A test compares the embedded files with the files under `skills/` byte for byte.
- A test runs `spx skills list` with `AGENT_SPECS_DIR` pointing at a missing directory and asserts exit 0 and the output.
- A test runs the frontmatter check against fixture trees: a good one, a missing SKILL.md, a missing description and a name that differs from its directory.

## Design

- **One command, subcommands:** `spx skills <list|install|status|uninstall|path>`, as one entry in the command table; this spec adds `list`. `skills` becomes a command name, so a project can no longer be named `skills`. [you]
- **Source of the initial content:** the chezmoi source copy under `private_dot_config/claude/skills/` (the `executable_` prefix dropped from file names), which tracks the marketplace copy. [you]
- **Embedded with `go:embed` from `skills/` at the repo root.** Embedding carries no file modes; the install spec decides modes. [default]

## Boundaries

Stop and ask if: the chezmoi copy and the marketplace copy differ in a way that changes what a skill does. Don't touch: the chezmoi repo and the marketplace.

## Log

- 2026-12-15: Adopted by `spx/ship-and-maintain-the-spec-skills-with-spx`
- 2026-12-15: Approved: Scott Schlesier, 2026-12-15: Scott Schlesier, 2026-12-15: embed the three skills in spx from the chezmoi copy and add spx skills list. Cold read: not run. Cold read: not run
- 2026-12-19: Started on branch embed-spec-skills
- 2026-12-19: Amended: Public repo: drop pr-review's calibration-issue filing and the work repo name from the copy
- 2026-12-19: Assumption: the marketplace copy could not be compared (gh gets 404 for the work repo), so the chezmoi source copy was taken as current
- 2026-12-19: Assumption: list lines are the name, two spaces, then the description
- 2026-12-19: Status: in-review
- 2026-12-19: Review round 1 dismissed mutants: all:skills to skills (no dot or _ files today; the byte test would catch one), altered list comparison (contrived), ignored load error (unreachable with a valid embed), dropped continue (equivalent)
- 2026-12-19: Review dismissed: unreachable load and ReadDir error paths, equivalent mutants (all:skills, dropped continue), ReadFile error message and closing-fence loosening as minor; after the third verify, the list test compares full lines (killed a truncation mutant, not re-verified cold)
- 2026-12-19: Amended: Review round 1: skip . and _ files (D1), tab-separated list (D2), fix the pre-3.0 spec paths in the skills (C1)
- 2026-12-19: Review round 1: accepted the risk that the work marketplace copy was never compared (R1)
- 2026-12-19: Status: done: Reviewed round 1: D1 drop all:, D2 tab, R1 risk accepted, C1 paths fixed; post-answer fixes verified by the implementing session, not by a cold verify
