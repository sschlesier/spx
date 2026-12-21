---
agent: "Use spx for every store step; never edit the store by hand. `spx help <command>` shows one command; `spx help --brief` the short guide."
title: Show the exact spec format in the spx guide
type: task
priority: 2
depends-on: []
parent: reject-malformed-spec-structure-before-it-is-stored
approved: "Scott Schlesier, 2026-12-21: Spec format example in the guide and spec-review skill; 5 criteria. Cold read: not run"
stage: started
status: done
---

An agent writing a spec reads one complete, correct example of the spec format in `spx help --skill` and in the spec-review skill, so it writes `## ` headings and `- [ ]` criteria the first time.

## Context

The guide describes the body in a sentence and the spec-review skill's review-page card shows `Acceptance criteria:` as a plain label, which an agent can copy into the spec itself. Nothing shows a literal skeleton. This ships alone, before any checking is added.

## Acceptance criteria

- [x] `spx help --skill` includes one complete example spec: frontmatter, an Outcome paragraph, `## Acceptance criteria` with `- [ ]` items, `## Verification` and `## Log`. [you]
- [x] The example's frontmatter holds only the fields an author writes (`title`, `type`, `priority`, `depends-on`, `parent`); none that spx fills. [default]
- [x] The guide says in one place that a section is a line starting `## `, that a label such as `Acceptance criteria:` or `**Acceptance criteria**` is not a section, and that criteria are top-level `- [ ] ` items under `## Acceptance criteria`. [you]
- [x] The spec-review skill shipped in `skills/` states the same rule next to its parts table, and where it defines the review-page card says the card is not the spec's format. [default]
- [x] A test takes the example from the text `spx help --skill` prints, feeds it to the criteria parser and gets at least one criterion, so the example cannot drift from what spx reads. [default]

## Verification

- `go vet ./...`
- `go test ./...`
- `go build .`

## Boundaries

Don't change how any command parses or refuses a spec; that is the later children.

## Log

- 2026-12-21: Adopted by `spx/reject-malformed-spec-structure-before-it-is-stored`
- 2026-12-21: Approved: Scott Schlesier, 2026-12-21: Spec format example in the guide and spec-review skill; 5 criteria. Cold read: not run
- 2026-12-21: Started on branch spec-format-in-guide
- 2026-12-21: Status: in-progress: Implemented; verification passing
- 2026-12-21: Status: in-review
- 2026-12-21: Review round 1: dismissed the indented-criterion mutant (criterion 5 asks for at least one criterion), the doubled blank lines (cosmetic), and the unrun /code-review (diff reviewed by hand, nothing found)
- 2026-12-21: Status: done: Reviewed round 1: 5/5 criteria verified, no open decisions or risks
