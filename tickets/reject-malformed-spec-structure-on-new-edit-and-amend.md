---
agent: "Use spx for every store step; never edit the store by hand. `spx help <command>` shows one command; `spx help --brief` the short guide."
title: Reject malformed spec structure on new, edit and amend
type: feature
priority: 2
depends-on:
  - parse-a-specs-sections-in-one-place
  - show-the-exact-spec-format-in-the-spx-guide
parent: reject-malformed-spec-structure-before-it-is-stored
approved: "Scott Schlesier, 2026-12-21: Scott Schlesier, 2026-12-21: Linter refusal on new, edit and amend; 9 criteria. Cold read: not run. Cold read: not run"
stage: started
status: done
---

`spx new`, `spx edit` and `spx amend` refuse a spec file whose structure spx cannot read, naming the line and the fix, so a malformed section never reaches the store.

## Context

A refusal here is the main defence: spx gets whole files from an agent, never a half-written draft, and `new` and `edit` already refuse a file without a usable `title:`. The check is a linter built on the shared section parser, so the later steps and the TUI can reuse it.

## Acceptance criteria

- [x] A linter returns findings, each with a line number, a code and a message, for a spec body; the same function is used by every command below. [default]
- [x] A line that is a known section name written as a label or in a near-miss form (`Acceptance criteria:`, `**Verification**`, `## acceptance criteria`, `### Design`, `## Log:`) is a finding whose message names the fix, such as `line 14: "Acceptance criteria:" is a label, not a section; write "## Acceptance criteria"`. The known names are Acceptance criteria, Verification, Design, Boundaries, Out of scope, Context and Log. Only a line that is just the name (with an optional colon, bold marks or leading `#` marks) outside a code fence counts; a line with other text after the name is not a finding. [you]
- [x] A spec that is not an epic and has no `## Acceptance criteria` section, or one with no `- [ ] ` or ticked `- [x] ` item, is a finding; a ticked item is a valid criterion, so a started spec with every criterion ticked can be amended. [you]
- [x] A line that looks like a checkbox item the parser skips (`* [ ]`, `+ [ ]`, `1. [ ]`, `- [] `, `-  [ ]`, a `- [ ]` or `- [x]` with no text) inside the Acceptance criteria section is a finding. [default]
- [x] A second heading for any known section name, an unclosed code fence, and a body with Windows line endings are findings. [default]
- [x] A Log line that is not `- YYYY-MM-DD: <text>` is a finding on `new`, `edit` and `amend`, stored lines included. [you]
- [x] `spx new`, `spx edit` and `spx amend` exit 2 on any finding, print every finding, and write nothing; a spec with none behaves as before. [you]
- [x] On an approved spec, a `Design:` or `Boundaries:` label (or any other near-miss of an approval section) is refused, so the approval-clearing rules cannot be bypassed by a label. [you]
- [x] `spx help new`, `edit` and `amend` and the guide's refusals list describe the refusal. [repo]

## Verification

- `go vet ./...`
- `go test ./...`
- `go build .`
- Table-driven tests for the linter: each variant above, an epic with no criteria, and a spec in the guide's example form with no findings.
- Command tests: each of new, edit and amend refuses a plain-label spec, a heading with no items and a near-miss `Design:` on an approved spec, and accepts the guide's example.

## Design

- Refusal is exit 2 (fix the input and run again), like the existing title and spx-filled-field refusals. [repo]
- Epics are exempt from the criteria requirement but not from the label, heading, fence and Log checks. [default]
- A stored Log line that breaks the format blocks every later `edit` and `amend` for good, since no spx command can change a stored Log line; accepted. [you]
- No bypass flag: the strict format is what `check` and the approval rules depend on. [default]
- Findings are all reported in one run, not one at a time. [default]
- Specs already in the store are not rewritten; they are refused only when someone `edit`s or `amend`s them. [default]

## Boundaries

Don't add `lint --fix` or any rewriting of the file.

## Log

- 2026-12-21: Adopted by `spx/reject-malformed-spec-structure-before-it-is-stored`
- 2026-12-21: Approved: Scott Schlesier, 2026-12-21: Scott Schlesier, 2026-12-21: Linter refusal on new, edit and amend; 9 criteria. Cold read: not run. Cold read: not run
- 2026-12-21: Started on branch reject-malformed-spec-structure
- 2026-12-21: Status: in-review
- 2026-12-21: Review round 1: dismissed open decisions on a bare known-name line and unindented Log prose (criteria 2 and 6 say a line that is just the name, or any Log line not '- YYYY-MM-DD: text', is a finding); dismissed the stored-Log risk (Design: accepted); added tests for the surviving mutants
- 2026-12-21: Status: done: Reviewed round 1: all 9 criteria verified; 2 decisions and 2 risks cleared by the spec
