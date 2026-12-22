---
agent: "Use spx for every store step; never edit the store by hand. `spx help <command>` shows one command; `spx help --brief` the short guide."
title: Warn on unknown frontmatter keys and accept any case of epic
type: task
priority: 3
depends-on: []
parent: reject-malformed-spec-structure-before-it-is-stored
approved: "Scott Schlesier, 2026-12-22: Warn on unknown keys, normalize type case once; both gaps answered. Cold read: not run"
stage: started
status: done
---

A misspelled frontmatter key (`depends_on`, `dependson`) warns on stderr instead of being ignored, and `type: Epic` is an epic wherever spx decides what is one.

## Context

`type: epic` is compared exactly in the TUI views and in epic membership, and unknown keys are dropped silently, while unresolved `depends-on` slugs already warn.

## Acceptance criteria

- [x] `spx new`, `edit` and `amend` print a warning naming each frontmatter key that is not one spx knows, with a `did you mean` hint for a close match, and still succeed. Reading a spec elsewhere (the TUI, other commands) prints no such warning. [you]
- [x] A spec with `type: Epic` or `type: epic ` is treated as an epic by the list, epic scope, waves, `spx epic`, `spx adopt` and `spx close`. [default]
- [x] A spec's type is trimmed and lowercased once when frontmatter is read, so `Bug` lists and filters as `bug` and every epic check compares the normalized value. [you]

## Verification

- `go vet ./...`
- `go test ./...`
- `go build .`
- Tests for a misspelled key, an unknown key with no close match, and each epic spelling.

## Design

- Warn, not reject, for unknown keys, since new fields are plausible. [default]

## Log

- 2026-12-21: Adopted by `spx/reject-malformed-spec-structure-before-it-is-stored`
- 2026-12-22: Approved: Scott Schlesier, 2026-12-22: Warn on unknown keys, normalize type case once; both gaps answered. Cold read: not run
- 2026-12-22: Started on branch warn-unknown-frontmatter-keys
- 2026-12-22: Status: in-progress
- 2026-12-22: Implemented on branch warn-unknown-frontmatter-keys; go vet, go test, go build pass
- 2026-12-22: Status: in-review
- 2026-12-22: Review round 1: fixed comment placement and added tests for edit/amend warnings, key hints and epic case in new; subagent's note that the runEdit mutant FAIL was a build break was unverified
- 2026-12-22: Review round 1 pass 2: added requireCriteria test for epic case (surviving mutant)
- 2026-12-22: Status: done: Reviewed round 1: all 3 criteria verified; D1, D2 kept as built
