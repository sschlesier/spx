---
name: spx
description: "How to work the spec store with the spx command line: where specs live, the spec file format, the lifecycle, the rules for changing the store and what each spx command and exit code means. Use for any work that creates, refines, approves, starts, accepts, closes or drops a spec in the store."
metadata:
  version: "1.2.3"
---

# Working the spec store with spx

## The store

The spec store is a git repository of markdown files. Its root on this machine is `/specs`
(`$AGENT_SPECS_DIR`, or `~/src/specs` when that is unset). A spec lives at
`<project>/<slug>.md` while it is a draft, approved or started: its `stage:` field says which, so
those changes leave the file where it is. A done spec is at `<project>/done/<slug>.md` and a dropped one at
`<project>/dropped/<slug>.md`, without a stage. The slug comes from the spec's title and never changes. Name a spec
in a command by its slug, or `<project>/<slug>` from anywhere; a bare slug means the project of the
current git checkout, or any project when the session is not in one.

A store written by spx before 3.0 keeps draft, approved and started specs in `draft/`, `approved/` and `started/` folders.
The first command that reads it asks the user to migrate it to the layout above; an agent cannot answer, so
the command exits 6 and changes nothing until the user runs spx in a terminal and confirms.

The agent session the TUI's `c`, `C` and `a` start runs `claude --name {name} {prompt}` unless configured: set
`SPX_AGENT`, or `agent = <command>` in `$XDG_CONFIG_HOME/spx/config` (default `~/.config/spx/config`);
the variable wins. The command is split on whitespace and run without a shell; in each word `{name}`
(`<project>/<slug>`), `{prompt}` and `{dir}` are replaced, and the prompt is appended when no word has
`{prompt}`.

## The spec file

A spec is markdown with a YAML frontmatter block, then the body.

Frontmatter you write: `title`, `type`, `priority`, `depends-on` (a list of slugs, or
`<project>/<slug>` for another project) and `parent`. The title makes the slug.
A bare slug in `depends-on` or `parent` names a spec in the spec's own project; a spec in another
project is written `<project>/<slug>`.

Frontmatter spx fills: `approved` (who approved, when, and what), `stage` (draft, approved or started; a flat spec without one is a draft), `status`, `accepted`, `pr` and `path`.
Leave them empty in a new spec; in an edit, copy them unchanged from the stored spec.
`agent` is the first frontmatter line, a short note to use spx for store steps, pointing at `spx help <command>` and `spx help --brief`; spx writes it on
every new, edit and amend, so leave it out of a new spec and don't change it.

Body, written by you: an Outcome paragraph first, then `## Acceptance criteria`, `## Verification`,
`## Design`, `## Boundaries`, and a `## Log` of dated lines (`- YYYY-MM-DD: text`). The Log is
append only; spx adds to it.

A section is a line that starts with `## `. A label such as `Acceptance criteria:` or `**Acceptance criteria**` is not a
section, and spx does not read it. Criteria are top-level `- [ ] ` items (a dash, a space, the box, a space) directly
under `## Acceptance criteria`; an indented item, or one under another heading, is not a criterion.

A complete spec, as you write it (no `agent`, `approved` or `stage`; spx adds those):

```markdown
---
title: Show the version in the footer
type: task
priority: 2
depends-on: []
parent:
---

The footer shows the running version, so a user can tell which build they have.

## Acceptance criteria

- [ ] The footer shows the version printed by `--version`.
- [ ] A build without a version shows "dev".

## Verification

- `go test ./...`

## Log

- 2026-01-01: Drafted
```


## Lifecycle

draft → approved → started → done, or dropped from any live status. The steps with a command are listed below; a step needing the user's yes is never taken on the agent's own judgment.

- `spx new`: a finished draft written outside the store becomes a draft spec. Decided by the agent.
- `spx edit`: a draft or approved spec is refined. Decided by the agent.
- `spx approve`: draft → approved. Decided by the user's explicit yes.
- `spx send-back`: a spec that needs the user's answers goes back to draft. Decided by the agent.
- `spx start`: approved → started, once its dependencies are done. Decided by the agent.
- `spx accept`: started → done: the user accepts the work. Decided by the user's explicit yes.
- `spx adopt`: a spec moves into an epic, to another epic, or out of its epic. Decided by the agent.
- `spx detach`: a spec moves into an epic, to another epic, or out of its epic. Decided by the agent.
- `spx close`: the accepted, merged spec is moved to done/. Decided by the agent.
- `spx close`: an epic whose children are all done or dropped, at least one done, is moved to done/ with `spx close`. Decided by the user's explicit yes.
- `spx drop`: an abandoned spec moves to dropped/. Decided by the user's explicit yes.
- `spx reopen`: a dropped spec the user asks to reconsider goes back to draft; it is not an approval. Decided by the agent.

## Rules

- Write content outside the store (a temporary file) and hand it to a command; spx copies it in.
- Never edit, move or commit under the store root by hand, and never change directory into it.
- Run every store step with `spx` from wherever the session is.
- Every command that changes the store commits just the paths it touched, then pushes main to the store's remote (origin, else the only remote; a failed push only warns on stderr, and the command pushes no more commits), and restores the tree on failure.
- Unresolved `depends-on` or `parent` slugs in a file you pass warn on stderr; a bare slug that names a spec in another project adds a `did you mean <project>/<slug>?` hint.
- `spx log <slug> "<text>"`: Use instead of editing the Log by hand. Pass one line of text; the entry is dated today. Done and dropped specs exit 3.
- `spx new <project> <file>`: Write the whole spec in a file outside the store first, then run this once. The slug comes from `title:` and is printed; it never changes. Leave the spx-filled fields empty (exit 2 otherwise). A body spx cannot read is refused too (exit 2), with every finding listed by line and its fix, and nothing is written: a known section name (Acceptance criteria, Verification, Design, Boundaries, Out of scope, Context, Log) written as a label (`Acceptance criteria:`), in bold or at another heading level, a second heading for one, an unclosed code fence, Windows line endings, no `- [ ] ` criterion under `## Acceptance criteria` (an epic needs none), a criterion written as `* [ ]`, `1. [ ]` or `- [] `, or a Log line that is not `- YYYY-MM-DD: text`. A project is named for the folder of its repo's main checkout, exactly as spelled (`Ready.API` stays `Ready.API`); a `<project>/.spx` file pins a project to another repo path. A new project folder is created for any name that is not empty, has no `/` and no leading `.`, and is not a command name.
- `spx repo [project] | spx repo --set <project> <path>`: Use to find the directory to start work in instead of guessing `~/src/<project>`. Without a project it uses the current checkout's project (exit 2 outside one, or when the store lacks it). The path is the one in `<project>/.spx` (`repo: <path>`; the legacy `.repo` is read when there is no `.spx`), else `~/src/<project>` when that exists; otherwise it exits 1 (`repo not found for <project>`, or `repo path missing: <path>` when the recorded directory is gone). `--set` records an existing directory (`~` and relative paths are resolved), replacing a stale one; `new` and `start` record it automatically when the project is the current project of the checkout they run in.
- `spx edit <slug> <file> [--base <rev>]`: Refine a spec by editing a copy outside the store and passing it here. The file is the whole spec with a usable `title:` (exit 2 otherwise). A body spx cannot read is refused too (exit 2), with every finding listed by line and its fix, and nothing is written: a known section name (Acceptance criteria, Verification, Design, Boundaries, Out of scope, Context, Log) written as a label (`Acceptance criteria:`), in bold or at another heading level, a second heading for one, an unclosed code fence, Windows line endings, no `- [ ] ` criterion under `## Acceptance criteria` (an epic needs none), a criterion written as `* [ ]`, `1. [ ]` or `- [] `, or a Log line that is not `- YYYY-MM-DD: text`. Keep every existing Log line unchanged and in order, and the spx-filled fields as stored, or it exits 3. On an approved spec, changing the Outcome, Acceptance criteria, Design or Boundaries clears the approval and sets its stage to draft. Take the spec's revision with `spx rev` before you read it and pass it as `--base`: if the spec changed since, nothing is written and it exits 4, so read the spec again and redo the edit.
- `spx rev <slug>`: Run before you read a spec you will hand back with `spx edit` or `spx amend`, and pass the revision as `--base`. It prints one line, changes whenever the stored file changes, and writes nothing. Dropped specs exit 1 like the other commands.
- `spx approve <slug> "<one line>" [--cold-read <result>]`: Run only after the user said yes; spx records the approval, it never decides one. The one line says what was approved; pass the cold read's result with --cold-read (default `not run`). Drafts only: an approved spec exits 3. A spec already in the store whose body has any finding that makes `new` and `edit` refuse (stored Log lines included) exits 2 with every finding listed and nothing changed; the fix must be directed by the user, so report it and do not repair the spec yourself. An unset git user.name exits 5.
- `spx start <slug> --branch <name>`: Run when work on an approved spec begins, with the branch you work on. It first runs the sweep (a gh failure only warns), then needs the spec at stage approved and every `depends-on` in done/ (exit 3 otherwise). A spec already in the store whose body has any finding that makes `new` and `edit` refuse (stored Log lines included) exits 2 with every finding listed and nothing changed; the fix must be directed by the user, so report it and do not repair the spec yourself. It sets `status: in-progress`, logs the branch and sets its stage to started. Run from the project's main checkout or a worktree of it, it also records `<project>/.spx` when the project has no pin and is the current project. The repo gets no copy yet: `spx place` writes it.
- `spx send-back <slug> "<questions>"`: Use when a spec needs the user's answers before it can be approved. Pass the questions as one line. Started, done and dropped specs exit 3.
- `spx drop <slug> "<why>"`: Use when the user abandons a spec. Pass the reason as one line. Done and dropped specs exit 3.
- `spx reopen <slug> "<why>"`: Use when the user asks to reconsider a dropped spec. Pass the reason as one line. It is not an approval: the draft still needs the user's yes. Only dropped specs reopen; any other status exits 3.
- `spx status <slug> <in-progress|in-review|done> ["<note>"]`: Use any time while the spec is started, to say where the work is; run it from wherever the session is. Any other value, or a spec that is not started, exits 3; any value can follow any other. `status done` with unticked acceptance criteria still sets the status and lists them on stderr; tick them first with `spx check`, or leave one open with a Log note. `status done` on a spec with no acceptance criteria (an epic is exempt) exits 3 and changes nothing; add criteria with `spx amend` first.
- `spx check <slug> <n>... [--uncheck]`: Use as each acceptance criterion is met, while the spec is started; the numbers are 1-based positions in the top-level items under `## Acceptance criteria`. A number out of range exits 3 and changes nothing. Criteria already in the wanted state commit nothing.
- `spx amend <slug> <file> "<reason>" [--base <rev>]`: Run only after the user said yes to changing the Outcome, criteria, Design or Boundaries of a started spec; spx records the change, it never decides one. Edit a copy outside the store and pass it here with the reason as one line. Same file rules as `spx edit` (a body spx cannot read exits 2, listing every finding), including `--base <rev>` from `spx rev`; a spec that is not started exits 3.
- `spx adopt <slug> <epic>`: Use to move a spec into an epic, or to another epic; it needs no yes from the user. It sets `parent:` (a bare slug when the epic is in the spec's project, `<project>/<slug>` otherwise) and logs `Adopted by` on the spec and `Added` on the epic in one commit; an approved spec stays approved. The epic is a draft, approved or started spec of `type: epic` in any project; an epic can't be adopted. A spec that is done or dropped, a target that is not an epic and a done or dropped epic exit 3. Adopting by the epic it already has commits nothing and exits 0.
- `spx detach <slug>`: Use to take a spec out of its epic; it needs no yes from the user. It clears `parent:` and logs `Detached from` on the spec and `Removed` on the epic in one commit. A spec with no parent commits nothing and exits 0; a done or dropped spec exits 3.
- `spx epic <slug>`: Run before planning or reporting on an epic. It is read-only: it writes nothing, runs no git in the store and no `gh`. It prints the title line, the counts, the `Critical path:` line, a `cycle:` line when there is one, the next action (`Next: …` or `Ready to close: …`), then each wave with its children as `<state word>  <project>/<slug>  <title>`, the same as the TUI's waves view. A spec that is not an epic exits 3; done epics print too.
- `spx place <slug> [--dir <repo>]`: Run whenever the branch needs the spec's current text: when the PR opens, after ticking criteria, and last, after the status is set to done. It writes the started spec as it is now to `<repo>/<ticket folder>/<slug>.md` and prints that path; you commit and push it, `spx place` runs no git. The repo is `--dir`, else the checkout (or worktree) you run it in when its project is the spec's; anything else exits 3 and names `--dir`. The ticket folder is `tickets/`, or the `Ticket folder:` line of the repo's AGENTS.md or CLAUDE.md. Only started specs (exit 3 otherwise).
- `spx accept <slug> --pr <url> "<note>" [--round <n>]`: Run only after the user said yes to the finished work, and after the spec's status is done and its final `spx place` is committed and pushed. Round defaults to 1. A spec that is not `done`, or already accepted, exits 3; so does one with no acceptance criteria (an epic is exempt); so does a repo copy that differs from the store copy (run `spx place` again). When no repo resolves it warns and records `tickets/<slug>.md`. An unset git user.name exits 5.
- `spx close <slug>`: Normally not run by hand: `spx sweep` does it after the PR merges. Moves the spec to done/ as a receipt. Exits 3 without an `Accepted:` Log entry, a `pr:` and a `path:`. On an epic (`type: epic`) run it only after the user said yes: it needs every child done or dropped and at least one done, moves the epic to done/ and logs `Closed: all children done or dropped`; otherwise it exits 3, naming the open children, or saying the epic has no done child and can be dropped with `spx drop`.
- `spx sweep [project]`: Run before listing specs or checking readiness, and after a merge: it runs `close` on each started spec whose `pr:` is MERGED, printing `closed <project>/<slug>`. A CLOSED pull request is reported on stderr and left alone. A gh failure exits 5. Without a project it covers every project.
- `spx skills list | spx skills install --target <dir> [--force] | spx skills status --target <dir> | spx skills uninstall --target <dir> [--force]`: Use to see which skills match this spx, and to check the installed ones. `list` prints one line per skill, sorted by name. `install --target <dir>` copies every shipped skill into `<dir>/<name>/` and prints each as installed, upgraded, unchanged or refused; run it again after upgrading spx. `status --target <dir>` prints each as current, outdated (installed by an spx that shipped other content), modified, foreign (not installed by spx, a symlink, or with an install record that can't be read) or missing, and exits 3 unless all are current. `uninstall --target <dir>` removes each shipped skill and prints it as removed, missing or refused, leaving everything else in `<dir>`. There is no default directory: pass the one your agent reads. `install` and `uninstall` refuse a skill changed since it was installed, not installed by spx, unreadable, or a symlink: it is left alone, the others are still done, and they exit 3; `--force` replaces or removes it, so pass that only after the user said yes. `status` and `uninstall` report a skill they can't check or remove, do the others and exit 5; `uninstall` also exits 5 when files of a removed skill are left behind. A symlink to the directory skills were installed into counts as that directory. None of these reads the store.
- `spx help [--brief | --skill [--body] | <command>]`: Run `spx help --brief` at the start of any work on the store, then `spx help <command>` for the detail of a command; run `spx help --skill` only when you need the whole guide: it describes exactly the installed spx. `--body` leaves out the frontmatter, for a skill that injects the guide into its own text. It never reads the store.

## Refusals and exit codes

On a refusal (a nonzero exit), report spx's message to the user, unless the code below says to fix
the input and run again. Don't work around it by touching the store another way.

`new`, `edit` and `amend` exit 2 and write nothing when the body has structure spx cannot read, and list every finding as
`line N: ...` with the fix: a section name written as a label (`Acceptance criteria:`, `**Verification**`), a second heading for
one, an unclosed code fence, Windows line endings, no `- [ ] ` item under `## Acceptance criteria` (an epic needs none), a
criterion written as `* [ ]`, `1. [ ]` or `- [] `, or a Log line that is not `- YYYY-MM-DD: text`. Fix the file and run again.

`approve` and `start` exit 2 and change nothing when the stored spec has any such finding, Log lines included: print every finding, and the
fix must be directed by the user, so report it and do not repair the spec yourself. `status <slug> done` and `accept` exit 3 and
change nothing when a spec has no acceptance criteria (an epic is exempt).

- 0, success: the command did what it says. Carry on.
- 1, not found: the store, project, slug, or an input file given to a command does not exist. Check the slug or path with the user.
- 2, usage error: the arguments are wrong; the command's usage is printed. Fix the arguments from the printed usage and run again; if the message names a rule you broke, correct the input first.
- 3, wrong status: the transition isn't allowed from the spec's current status, a precondition on the spec fails, or `skills install` or `uninstall` refused a skill, or `skills status` found one not current. The spec, or an installed skill, is not in a state that allows the step.
- 4, store conflict: the store isn't a git repo, isn't on main, has a .git/index.lock, a touched path has an uncommitted change, or a --base is not the spec's current revision. For a stale `--base`, take `spx rev` again, read the spec again and redo the edit. Otherwise the user resolves the store; don't touch it to clear this.
- 5, tool failure: git is missing, fails for another reason, or lacks configuration a command needs (such as user.name), or a file operation fails, such as on the `--target` of a `skills` command. The tooling, or the directory named in the message, needs fixing first.
- 6, migration required: the store uses the old layout (draft/, approved/ and started/ folders) and the user has not confirmed migrating it, or spx cannot ask because stdin is not a terminal. The store needs migrating to the flat layout and an agent cannot confirm that. Tell the user to run any spx command in a terminal and confirm, or to install the last 2.x release of spx to keep the old layout. Don't retry.
