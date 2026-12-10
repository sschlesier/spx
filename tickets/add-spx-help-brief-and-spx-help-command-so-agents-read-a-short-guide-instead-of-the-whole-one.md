---
agent: "STOP: run `spx help --skill` and follow it before any work on this spec. Use spx for every store step; never edit the store by hand."
title: Add spx help --brief and spx help <command> so agents read a short guide instead of the whole one
type: feature
priority: 2
depends-on: []
parent:
approved: "Scott Schlesier, 2026-12-09: Adds spx help --brief (under 2,500 bytes, from per-command and per-exit-code short descriptions) and spx help <command> for every command; unknown name exits 2. Cold read: blocked on size cap, resolved by G1 (short forms, cap kept); not re-run"
status: done
---

An agent working the spec store can run `spx help --brief` for a short guide of every command and `spx help <command>` for one command's detail, so it reads the full `spx help --skill` guide (about 13 KB) only when it needs all of it.

## Acceptance criteria

- [x] `spx help --brief` prints a guide to stdout without frontmatter, exits 0, and writes nothing and reads no spec in the store. [default]
- [x] The brief lists every command in the command table with a short description written for the brief, states the rules that never change (write content outside the store and hand it to a command, never edit the store by hand, run every store step with `spx`), and lists the exit codes with a short line on what to do on each. [you]
- [x] The brief tells the agent to run `spx help <command>` for a command's detail, and to run `spx help --skill` only when it needs the whole guide; `spx help <command>` comes first. [you]
- [x] The brief is under 2,500 bytes, and is built from the commands' and exit codes' own short descriptions, so a command added shows up in it, and cannot be added without one. [you]
- [x] `spx help <command>` exits 0 for every command in the command table, `help` included, and prints that command's synopsis, effect and rule. [you]
- [x] `spx help <name>` for a name that is not a command exits 2 and prints the usage, which lists the commands; any other combination of `--skill`, `--body`, `--brief` and a command name than the ones above exits 2 with the usage. [you]
- [x] `spx help --skill` and `spx help --skill --body` print what they print today, except the help command's own line, which also names `--brief` and `<command>`. [default]
- [x] `spx -h`, `spx help` and the help command's usage show `--brief` and `<command>`, and the CLI list in the repo's CLAUDE.md names them. [repo]

## Verification

- `go vet ./...`
- `go test ./...`, with tests that: run the help command for `--brief` with the store root unset or missing and assert exit 0 and no output on stderr; assert the brief's size, that it names every command in the table and every exit code, that every command has a short description, and that `spx help <command>` appears before `--skill`; run `spx help <command>` for each table entry; assert exit 2 for an unknown name and for the invalid combinations; and compare `--skill` output with the current output apart from the help line.
- `go build .`

## Design

- **public API:** the CLI gains `spx help --brief` and `spx help <command>`; nothing existing is removed.
- The brief carries the store's root path, as `--skill` does, so an agent knows not to change directory into it. [default]
- `spx help <command>` prints the command's synopsis, effect and rule, not the exit-code table; the brief has that. [default]
- An unknown command name is a usage error (exit 2), not "not found" (exit 1), because exit 1 is for the store, a project, a slug or an input file. [default]

## Boundaries

Don't touch: the `agent:` line spx writes into specs, or how the guide describes it (the follow-up spec changes both), and the existing text of any command: each command only gains a short description for the brief.

## Log

- 2026-12-09: Approved: Scott Schlesier, 2026-12-09: Adds spx help --brief (under 2,500 bytes, from per-command and per-exit-code short descriptions) and spx help <command> for every command; unknown name exits 2. Cold read: blocked on size cap, resolved by G1 (short forms, cap kept); not re-run
- 2026-12-09: Started on branch spx-help-brief-command
- 2026-12-09: Implemented: Brief on commands and exit codes, help --brief, help <command>; vet, tests and build pass
- 2026-12-09: Status: in-review
- 2026-12-09: Review round 1: dismissed missing-Brief compile check (the test enforces it, as Verification asks) and exit-1 wording note; added the -h/usage test
- 2026-12-09: Status: done: Reviewed round 1: all criteria verified, nothing open
