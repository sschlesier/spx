---
agent: "Use spx for every store step; never edit the store by hand. `spx help <command>` shows one command; `spx help --brief` the short guide."
title: Hint the project prefix when a bare depends-on or parent slug matches a spec in another project
type: feature
priority: 2
depends-on: []
parent:
approved: "Scott Schlesier, 2026-12-15: Hint a project prefix in the unresolved warning for bare cross-project slugs, list all matches, warning only, plus guide wording. Cold read: not run. Cold read: not run"
accepted:
pr:
path:
status: done
---

In `spx`, when a `depends-on` or `parent` reference written as a bare slug matches no spec in the referencing spec's own project but does match a spec in another project, the unresolved warning says which `<project>/<slug>` was probably meant, and `spx help --skill` states the bare-slug rule, so a cross-project dependency is no longer left silently unresolved.

## Context

A bare slug means a spec in the same project; another project's spec needs `<project>/<slug>`. A bare slug for a spec in another project resolves to nothing, so `spx start` refuses ("not in done/") and the detail pane shows the dependency as unmet, even when that spec is done. The only signal today is `spx: warning: <ref> matches no spec in the store` on stderr from `new`, `edit` and `amend`, which doesn't say why. The guide mentions the qualified form in one clause and never says what a bare slug means.

## Acceptance criteria

- [x] When a bare `depends-on` or `parent` slug matches no spec in the spec's project and a spec in one other project, the warning is the current warning followed by `; did you mean <project>/<slug>?`. [you]
- [x] When the slug matches specs in several other projects, the hint lists every `<project>/<slug>` match, sorted by project, so the reader can choose. [you]
- [x] A bare slug that matches nothing in any project, and a qualified reference that matches nothing, print the same warning as today with no hint. [repo]
- [x] Every command that prints the unresolved warning today prints the hint the same way. [repo]
- [x] Which references resolve, the exit codes, and whether the spec is committed are unchanged; `spx start` with such a bare slug still refuses with exit 3. [you]
- [x] `spx help --skill` says that a bare slug in `depends-on` or `parent` names a spec in the spec's own project, that a spec in another project is written `<project>/<slug>`, and that an unresolved reference warns on stderr. [you]

## Verification

- `go vet ./...`
- `go test ./...` with tests for: one match in another project, several matches, no match anywhere, a qualified reference that matches nothing, a bare slug that resolves in its own project (no warning), and the guide wording.
- `go build .`

## Out of scope

- Changing how references resolve, including falling back to another project's spec.
- Hints in `spx start`'s refusal, the detail pane or the attention view. [you]

## Design

- Hints are for the warning only; `spx start`'s refusal is unchanged. [you]
- The hint is appended to the existing warning line, so the current warning text stays a prefix. [default]
- Candidates are drawn from the same set of specs the unresolved check searches. [repo]

## Boundaries

Stop and ask if: the change seems to need a different resolution rule.

## Log

- 2026-12-15: Approved: Scott Schlesier, 2026-12-15: Hint a project prefix in the unresolved warning for bare cross-project slugs, list all matches, warning only, plus guide wording. Cold read: not run. Cold read: not run
- 2026-12-15: Started on branch hint-project-prefix-cross-project-slug
- 2026-12-15: test
- 2026-12-15: Status: in-review
- 2026-12-15: Implemented on branch hint-project-prefix-cross-project-slug; vet, tests and build pass. (An earlier log line reading 'test' was a stray from my session.)
- 2026-12-15: Cold verify dismissals: redundant qualified-ref guard in ops.Hint kept (exported, defends its own contract; equivalent mutant). Criterion 5's spx start exit 3 is already covered by TestStart's 'cross-project dependency' case. Hint searches the same set Unresolved does, per Design.
- 2026-12-15: Status: done: Reviewed round 1: cold verify passed after adding single-match CLI tests
