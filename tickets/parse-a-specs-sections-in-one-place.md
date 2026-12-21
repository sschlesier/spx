---
agent: "Use spx for every store step; never edit the store by hand. `spx help <command>` shows one command; `spx help --brief` the short guide."
title: Parse a spec's sections in one place
type: task
priority: 2
depends-on: []
parent: reject-malformed-spec-structure-before-it-is-stored
approved: "Scott Schlesier, 2026-12-21: Approved after review: parser reports duplicate/unclosed structure, linter rejects it. Cold read: pass"
stage: started
status: in-review
---

Every part of spx that finds a section in a spec body (criteria, Log, Outcome, approval sections, the logged branch) reads it through one code-fence-aware parser, so they cannot disagree about the same file.

## Context

Each of these keeps its own `## ` heading match and fence tracking: the criteria parser, the Log reader and appender, the Outcome and section split used for approval, the edit rules and the logged-branch lookup in the UI. They differ on carriage returns, on duplicate headings and on an unclosed fence. This is a refactor with a small set of deliberate behavior fixes; the fix list is in the criteria.

A spec has at most one of each section, in a fixed order. Rejecting a repeated or out-of-order section is the linter's job (a sibling spec under the same epic); this spec only makes the parser report them.

## Out of scope

Rejecting malformed specs, and defining the canonical section order. The parser reports; it never refuses a file.

## Acceptance criteria

- [x] One parser returns a spec body's sections (name, heading line, content lines) with code fences honored, and the criteria, Log, Outcome, approval-section and logged-branch readers all use it. [you]
- [x] Headings written with Windows line endings (`## Acceptance criteria\r`) are recognized by every reader. [default]
- [x] Appending a Log line to a spec whose lines end in `\r\n` adds it to the existing `## Log` with the same line ending. [you]
- [x] The parser reports a section heading that appears more than once, and appending a Log line never creates a further `## Log` when one exists. [you]
- [x] An unclosed code fence is reported by the parser as such, and no reader treats the text after it as a section. [default]
- [x] Every existing test passes unchanged, except tests that asserted one of the divergences above. [repo]

## Verification

- `go vet ./...`
- `go test ./...`
- `go build .`
- Tests in the parser's package for: fences, CRLF, a repeated heading, an unclosed fence, a heading inside a fence.
- A test per reader (criteria, Log, appender, Outcome and approval sections, logged branch) for CRLF headings, and for the appender on a CRLF file and on a repeated `## Log`.

## Design

- Matching stays exact (`## <Name>`, trailing spaces, tabs and a carriage return allowed): recognizing near-miss headings is the linter's job, not the parser's. [default]
- In a file with a repeated heading, every reader uses the first occurrence. Such a file is an error the linter rejects, so this only has to be consistent. [default]
- No change to what any command writes to the store, except the two fixes in the criteria for the appender. [default]

## Boundaries

Stop and ask if: making the readers agree changes the result for a spec in the real store (compare each reader's output before and after across the store).

## Log` headings, the Log reader, the appender and the logged-branch lookup all use the same one, and appending never creates a further `## Log`. [default]
- [ ] An unclosed code fence is reported by the parser as such, and no reader treats the text after it as a section. [default]
- [ ] Every existing test passes unchanged, except tests that asserted one of the divergences above. [repo]

## Verification

- `go vet ./...`
- `go test ./...`
- `go build .`
- Tests in the parser's package for: fences, CRLF, duplicate headings, unclosed fence, a heading inside a fence.

## Design

- Matching stays exact (`## <Name>`, trailing spaces and tabs allowed): recognizing near-miss headings is the linter's job, not the parser's. [default]
- No change to what any command writes to the store. [default]

## Boundaries

Stop and ask if: making the readers agree changes the result for a spec in the real store (compare each reader's output before and after across the store).

## Log

- 2026-12-21: Adopted by `spx/reject-malformed-spec-structure-before-it-is-stored`
- 2026-12-21: Cold read passed. Decided with the user: duplicate or out-of-order sections are linter errors, so the parser only reports them; Log append matches the file's line ending.
- 2026-12-21: Approved: Scott Schlesier, 2026-12-21: Approved after review: parser reports duplicate/unclosed structure, linter rejects it. Cold read: pass
- 2026-12-21: Started on branch parse-sections-in-one-place
- 2026-12-21: Compared every reader's output on main and this branch across the store: the only difference is this spec's own file, which has a repeated Design and Boundaries (first occurrence now wins). AppendLog on a CRLF file with no Log creates it with CRLF.
- 2026-12-21: Status: in-review
- 2026-12-21: Review round 1 dismissed: an empty '## ' line is a heading as before this change (it already ended a section); AppendLog on a file with an unclosed fence hiding '## Log' is unchanged from before and left to the linter spec.
- 2026-12-21: Review round 1b dismissed: AppendLog takes its line ending from the Log heading line (documented choice; a mixed-ending file is an edge the linter can reject).
