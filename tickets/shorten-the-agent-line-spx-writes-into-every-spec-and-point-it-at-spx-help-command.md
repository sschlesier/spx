---
agent: "STOP: run `spx help --skill` and follow it before any work on this spec. Use spx for every store step; never edit the store by hand."
title: Shorten the agent line spx writes into every spec and point it at spx help <command>
type: task
priority: 2
depends-on: [add-spx-help-brief-and-spx-help-command-so-agents-read-a-short-guide-instead-of-the-whole-one]
parent:
approved: "Scott Schlesier, 2026-12-09: New agent: line names spx help <command> and --brief, requires neither, drops --skill; no sweep of existing specs. Cold read: not run"
status: done
---

Every spec spx writes carries a short `agent:` line that tells an agent to use `spx` for store steps and to look up one command with `spx help <command>`, instead of an instruction to run the whole `spx help --skill` guide first.

## Acceptance criteria

- [x] The `agent:` line spx writes on every new, edit and amend no longer mentions `spx help --skill`, and names `spx help <command>` and `spx help --brief` without requiring an agent to run either. [you]
- [x] The line still says to use spx for every store step and never to edit the store by hand. [repo]
- [x] The line is a single line of at most 300 characters. [default]
- [x] A spec whose `agent:` line holds the old text has it replaced by the new text the next time spx writes the spec; no other part of it changes. [repo]
- [x] The guide printed by `spx help --skill` describes the `agent` line as pointing at `spx help <command>` and `spx help --brief`, not at `spx help --skill`. [default]

## Verification

- `go vet ./...`
- `go test ./...`, with tests that assert the new text is stamped on new, edit and amend, that an old line is replaced and the rest of the file is unchanged, and that the line's length and absence of `--skill` hold.
- `go build .`

## Design

- No sweep rewrites existing specs: the old line stays in a spec until spx next writes that spec. [you]
- The line mentions `spx help <command>` and `spx help --brief` and requires neither; reading the full guide is left to the agent's own judgment when they don't answer a question. [you]

## Log

- 2026-12-09: Approved: Scott Schlesier, 2026-12-09: New agent: line names spx help <command> and --brief, requires neither, drops --skill; no sweep of existing specs. Cold read: not run
- 2026-12-09: Started on branch shorten-agent-line
- 2026-12-09: Implemented on branch shorten-agent-line; go vet, go test and go build pass.
- 2026-12-09: Status: in-review
- 2026-12-09: Status: done: Reviewed round 1: all five criteria verified; cold verify found one test weakened by the new text, fixed
