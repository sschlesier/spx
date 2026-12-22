---
agent: "Use spx for every store step; never edit the store by hand. `spx help <command>` shows one command; `spx help --brief` the short guide."
title: Refuse approve, start, done and accept on a malformed spec
type: feature
priority: 2
depends-on:
  - reject-malformed-spec-structure-on-new-edit-and-amend
parent: reject-malformed-spec-structure-before-it-is-stored
approved: "Scott Schlesier, 2026-12-21: Refuse approve, start, done and accept on a malformed spec; 5 criteria. Cold read: not run"
stage: started
status: done
---

A spec already in the store with malformed structure, or with no acceptance criteria, cannot be approved, started, marked done or accepted until it is fixed.

## Context

Specs stored before the write-time check, or edited by hand, can still be malformed. Today `status done` with unticked criteria only warns on stderr, and with zero criteria it passes silently.

## Acceptance criteria

- [x] `spx approve` and `spx start` exit 2 on a spec the linter reports any finding for (stored Log lines included), printing every finding and saying the fix must be directed by the user (the agent does not repair the spec on its own), and change nothing. [you]
- [x] `spx status <slug> done` and `spx accept` exit 3 when the spec has zero acceptance criteria, saying so, and change nothing; epics are exempt. [you]
- [x] `spx status <slug> done` with some criteria unticked keeps its current behavior (sets the status, lists them on stderr). [repo]
- [x] `spx sweep` and `spx close` are unaffected. [default]
- [x] `spx help approve`, `start`, `status` and `accept` and the guide's refusals list describe the refusal. [repo]

## Verification

- `go vet ./...`
- `go test ./...`
- `go build .`
- Command tests with a plain-label spec placed in the store at each stage, and one with a heading and items.

## Design

- A finding on a stored Log line blocks approve and start like any other; no spx command can change a stored Log line, so the user directs how that spec is repaired. [you]
- Findings that only warn at write time (if any are added later) don't block here; only the findings that make `new`, `edit` and `amend` refuse do. [default]

## Log

- 2026-12-21: Adopted by `spx/reject-malformed-spec-structure-before-it-is-stored`
- 2026-12-21: Approved: Scott Schlesier, 2026-12-21: Refuse approve, start, done and accept on a malformed spec; 5 criteria. Cold read: not run
- 2026-12-21: Started on branch refuse-malformed-spec-on-approve-start-done-accept
- 2026-12-21: Existing test fixtures lacked criteria; added one to the shared draft fixtures so approve's new check passes
- 2026-12-21: Status: in-review
- 2026-12-21: Review round 1: fixed help wording (cli.go) and added an unreadable-frontmatter test; pass 1 otherwise clean
- 2026-12-22: Review round 1 decisions: accept checks criteria before the repo copy; start checks malformed before dependencies (both kept)
- 2026-12-22: Status: done: Reviewed round 1: 5/5 criteria verified, 7 mutants none survived
