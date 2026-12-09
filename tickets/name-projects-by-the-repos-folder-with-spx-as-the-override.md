---
agent: "STOP: run `spx help --skill` and follow it before any work on this spec. Use spx for every store step; never edit the store by hand."
title: Name projects by the repo's folder, with .spx as the override
type: feature
priority: 3
depends-on: []
parent:
approved: "Scott Schlesier, 2026-12-09: Project named by repo folder by default; .spx pins override; keyed .spx; lazy .repo migration on any store write; safety-only name checks. Cold read: pass (before final revision)"
status: done
---

A project in the store is named by default for the folder its repo's main checkout has on disk, exactly as spelled there, and a `.spx` file in the project's store folder can pin the project to a different repo path, so any repo can be matched to a project whatever either is called.

Context: today two rules disagree. `spx new` only creates a project named in lowercase letters, digits and hyphens, while everything that scopes to the current repo (the TUI, status flags, bare slugs, `spx repo`, `place`, `accept`, and the pin recorded by `new` and `start`) needs the project name to equal the main checkout's folder name, case included. A repo such as `Ready.API` can't get a project through `spx new`, and a lowercase project for it (`ready-api`) is never matched to the repo. `<project>/.repo` already maps a project to a path; nothing maps a repo back to a project whose name differs. Two repos with the same folder name in different places (`~/src/Foo` and `~/elsewhere/Foo`) can't both be the store project `Foo`; the pin is what tells their projects apart.

Out of scope:

- A one-shot command that migrates every project at once.
- Writing any file into a project repo (`spx place` stays the only write there).
- Renaming existing project folders in the store.
- Changing `spx place`'s ticket folder rules or how the agent command picks its directory.

## Acceptance criteria

- [x] From a checkout or worktree whose main checkout folder is `Ready.API`, a store project named `Ready.API` is the current project with no pin: the list scope, status flags, bare slugs, `spx repo`, `spx place` and `spx accept` all use it. [you]
- [x] A project whose `<project>/.spx` pins a directory is the current project for a checkout or worktree of that same directory, whatever the project is called: `ready-api` pinned to `~/src/Ready.API` is current from that repo. Directories are compared as the same directory, so case, symlinks and `~` spellings don't matter. [you]
- [x] With `~/src/Foo` and `~/elsewhere/Foo` both repos, and the projects `Foo` (pinned to `~/src/Foo`) and `foo-elsewhere` (pinned to `~/elsewhere/Foo`), each checkout has its own project as the current project and never the other's. [you]
- [x] A project whose pin names a different directory is not matched by folder name: from `~/elsewhere/Foo`, a project `Foo` pinned to `~/src/Foo` is not the current project. [default]
- [x] When two projects are pinned to the same directory, neither is the current project for it, and a message on stderr names both. [default]
- [x] A pin whose path is missing or not a directory is ignored when finding the current project, so the folder-name rule applies as if there were no pin; `spx repo` still reports `repo path missing`. [default]
- [x] `spx new` creates a project folder for any name that is not empty, `.` or `..`, has no `/` and no leading `.`, and is not a command name; the lowercase-hyphen error is gone. [you]
- [x] `spx new` and `spx start` record the pin only when the project is the current project for the checkout they run in (by the rules above), and never overwrite an existing pin; `spx new other-project` run from the `spx` checkout does not pin `other-project`. [repo]
- [x] The pin is read from `<project>/.spx`, falling back to `<project>/.repo` when `.spx` is absent, and `.spx` wins when both exist. Every command that reads a pin (`repo`, scoping, `place`, `accept`, the agent commands) behaves the same for either file. [you]
- [x] `.spx` holds `key: value` lines and spx reads and writes only `repo: <path>`; `spx new`, `spx start` and `spx repo --set` write it, never `.repo`. A `.repo` keeps its one bare path line and is read as the repo path. [you]
- [x] Every command that commits a change under a project holding a `.repo` and no `.spx` also renames it to `.spx`, as a `repo: <path>` line, in that same commit. That covers each project the commit touches (both, for `adopt` and `detach`). Read-only commands never write. [you]
- [x] Finding the current project reads files only: it starts no process beyond the `git rev-parse` it runs today and writes nothing. [repo]
- [x] `spx help --skill` and `CLAUDE.md` name `.spx` as the pin file (with `.repo` mentioned only as the legacy name read as a fallback) and state the new naming rule. [repo]

## Verification

- `go vet ./... && go test ./...` passes.
- Tests cover, with temporary stores and git checkouts: a mixed-case unpinned repo; a differently-named project pinned to it, also from a worktree and through a symlinked path; two same-named repos in different directories with their two projects; a pin to another directory; two projects pinned to one directory; a stale pin; `new` and `start` pinning only the current project; reading `.spx`, `.repo` and both; the rename commit for each store-writing command (`log`, `new`, `edit`, `approve`, `start`, `send-back`, `drop`, `reopen`, `status`, `check`, `amend`, `adopt`, `detach`, `accept`, `close`, `sweep`, `repo --set`) and its absence for read-only commands; `repo --set` keeping other lines of a `.spx`; the new name checks, including `/`, a leading `.`, `.`, `..` and a command name; and that `spx help --skill` names `.spx`.
- The existing `.repo` tests (`ops/repo_test.go`, `repo_cli_test.go`, `cli_start_test.go` and the `ui` tests) pass with `.spx` or are updated to it.

## Design

- Flags: data migration (`.repo` becomes `.spx` in the store, lazily) and public API (the CLI's name rule and the pin file's name).
- The current project for a checkout is found by: a pin naming the same directory, then the main checkout's folder name when that project has no usable pin. [you]
- Lazy migration only: a project's `.repo` stays as it is, and is read as before, until a command writes under that project. [you]
- `.spx` is store-side only: it lives in the project's store folder and nothing is written into the repo. [you]
- When both `.spx` and `.repo` exist, `.repo` is ignored and left alone. [default]
- `repo --set` changes only the `repo:` line of an existing `.spx` and keeps any other line. [default]
- When the pin file has uncommitted changes, the command proceeds without migrating it. [default]
- The name rule drops the character set and keeps only the safety checks, because the name is whatever the repo folder is called. [you]

## Boundaries

Stop and ask if: finding the current project would need a process beyond `git rev-parse`, or a write by a read-only command.

Don't touch: the spec file format, the `agent` frontmatter line, or `dropped/` handling.

## Log

- 2026-12-09: Approved: Scott Schlesier, 2026-12-09: Project named by repo folder by default; .spx pins override; keyed .spx; lazy .repo migration on any store write; safety-only name checks. Cold read: pass (before final revision)
- 2026-12-09: Started on branch project-name-by-repo-folder
- 2026-12-09: Status: in-review: Implemented on branch project-name-by-repo-folder; go vet and go test pass
- 2026-12-09: Review round 1 dismissals: equivalent mutants (duplicate .spx path in Apply, empty-main guard in CurrentProject, empty-project guard in checkoutRoot); per-command rename tests cover log, drop, new, start, adopt, repo --set, the rest share Store.Apply, the only commit site.
- 2026-12-09: Review round 1, D1 decided by Scott: an empty legacy .repo is deleted on migration (no .spx written); a .repo that is not an absolute path stops the command with exit 4 and a message naming the file; spx repo --set replaces it.
- 2026-12-09: Status: done: Reviewed round 1: 13/13 criteria verified; D1 decided (empty .repo deleted, broken .repo exits 4)
