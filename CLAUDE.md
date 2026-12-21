# spx

A terminal browser for the spec store (`$AGENT_SPECS_DIR`, or `~/src/specs`): a list of
specs beside the selected spec's rendered markdown. The UI is read-only; the only writes are by
the Claude session you start with `c` or `C` or from `e`'s review, by `e`'s scratch copy committed through `spx edit`, `amend` or `reopen`
(`v` opens a read-only copy), by the store-writing CLI commands (`spx log`, `new`, `edit`,
`approve`, `start`, `send-back`, `drop`, `reopen`, `status`, `check`, `amend`, `adopt`, `detach`, `repo --set`, `accept`, `close`,
`sweep`) and by `spx place`, which writes one file into a project repo, and by `spx skills install` and `uninstall`, which write only under
the skill directory named by `--target`.

## Project Structure

- `main.go` - Entry point: resolves the store root, runs the UI
- `cli.go` - Command table (name, synopsis, effect, guide rule, usage, handler) and dispatch
- `cli_epic.go` - The `adopt`, `detach` and `epic` entries and handlers (an epic's close is in `cli_finish.go`)
- `cli_finish.go` - The `place`, `accept`, `close` and `sweep` entries and handlers (the sweep core is `sweep`)
- `cli_skills.go` - The `skills` entry and handler: the skills embedded from `skills/` and their frontmatter check
- `cli_skills_install.go` - `spx skills install`: placeholder rendering, the `.spx-skill` record, refusals and the atomic replace
- `cli_skills_status.go` - `spx skills status` and `uninstall`
- `skills/` - The spec-review, implement-spec and pr-review agent skills the binary ships, one directory each; edit them here
- `guide.go` - `spx help`: the store guide (`--skill`), generated from the command table
- `migrate_cli.go` - The pre-3.0 layout check and its confirm prompt, run before any command reads the store
- `ops/` - Store-writing operations: exit codes, spec resolution, line-level edits, git commit with rollback, `migrate.go` the move to the flat layout
- `store/` - Store discovery, frontmatter parsing, sorting (read-only; `dates.go` fills each spec's created and modified dates from one read-only `git log` over the store root)
- `ui/` - Bubble Tea model: list pane, detail pane, key handling (`ui.go` model and list state, `sort.go` the `o` date order of the list, `children.go` an epic's Children section, progress header and next action, `attention.go` the attention view (`n`): specs grouped by the attention each needs, with folds, a peek strip and its keys, `epic.go` the epic scope (`E`): the views narrowed to an epic and its children, `epic_summary.go` the epic's summary that `spx epic` prints, `waves.go` and `waves_plan.go` the waves view (`w`): an epic's children in dependency-wave columns, the critical path and the chain lengths `Next:` picks by, `reload.go` store reloads, `keys.go` key handlers, `picker.go` project popup, `render.go` drawing, `state.go` whose turn a spec is: the list glyph and detail state line)
- `tickets/` - Specs for work in this repo
- `.github/workflows/` - CI

## Development

```bash
go vet ./...        # Vet
go test ./...       # Run tests
go build .          # Build binary
go run .            # Run against the real store
```

## Review profile

Purpose:   Terminal browser for the spec store ($AGENT_SPECS_DIR or ~/src/specs), for one
           person reading specs, often beside a Claude Code session refining them.
Deploy:    The user's own machine, run in a terminal. Network only through `gh`, which `spx sweep`
           starts to read pull request state, and `git push` to the store's remote after each
           store commit.
Load:      One user; a store of tens to low hundreds of specs.
Data:      Reads markdown files under the store root (a spec at <project>/<slug>.md with a `stage:` field,
           done/ and dropped/ in folders). Writes under the store root only through
           the CLI commands (each commits to the store's git repo) or a Claude session opened with `c`, `C` or
           from `e`; `v` and `e` write scratch files in a temporary directory outside the store (removed
           when the editor or session exits, kept after a failed `spx edit` or `amend`). Outside the
           store it writes only those, `spx place`'s one ticket file in a project repo and
           `spx skills install`'s files under its `--target` (which `uninstall` removes). Nothing sensitive.
Staleness: Changes under the store show within about a second (fsnotify, 100 ms debounce);
           dropped/ isn't watched, so its changes show on the next reload from another change.

Invariants:
- spx writes, moves or deletes under the store root only through the CLI commands (`spx log`,
  `new`, `edit`, `approve`, `start`, `send-back`, `drop`, `reopen`, `status`, `check`, `amend`, `adopt`, `detach`, `repo --set`, `accept`,
  `close`, `sweep`), each of which commits just the paths it touched as `<project>: <verb> <slug>`
  (`adopt` and `detach` commit the child's file and its epic's together, named for the child's project; `<project>: reopen <slug>` for `reopen`, `<project>: map repo` for `repo --set`, `<project>: done <slug>` for `close`, which for an epic needs every child done or dropped and one done, and which `sweep` runs
  for each merged pull request), then pushes `main` (never forced) to the store's `origin`, else its only remote, warning on stderr if the push fails or times out (15 s) and keeping the commit (later commits in that process are not pushed; git and ssh never prompt); never stashes, and restores the tree on failure. The TUI itself never writes
  under the store root: `e` edits a copy in a temporary directory and commits it only by starting this
  binary's `spx edit` or `spx amend` (and `spx reopen` for a dropped spec), and only a Claude session the
  user starts with `c`, `C` or `a` may write otherwise. A project is named by default for the folder its repo's main
  checkout has on disk, exactly as spelled; `<project>/.spx` (`repo: <path>` lines, of which spx reads and writes
  only that one) pins a project to a repo path, so any repo can be matched to a project whatever either is called.
  The current project for a checkout is the one pinned to the same directory (compared as the same directory),
  else the one named for the folder when it has no usable pin; two projects pinned to one directory match
  neither, with a warning on stderr. `repo --set` writes `.spx`, and `new` and `start` write it only when the
  project is the current project of the checkout they run in and has no pin, committed with the draft or the
  start. A legacy `<project>/.repo` (one bare path line) is read when there is no `.spx`, and is renamed to
  `.spx` in the commit of any command that commits a change under that project (unless it has uncommitted
  changes; an empty `.repo` is just deleted, and one that isn't an absolute path stops the command with
  exit 4 until `spx repo --set` replaces it). `.spx` is the one non-spec file spx writes under the store root; it is never listed. A new
  project's name may be anything that is not empty, has no `/` and no leading `.`, and is not a command name. Besides `spx skills install` and `uninstall`, the one write outside the
  store root is `spx place <slug> [--dir <repo>]`: it overwrites `<repo>/<ticket folder>/<slug>.md`
  (`tickets/`, or `Ticket folder:` from the repo's AGENTS.md or CLAUDE.md) with the started
  spec's text, creating the folder, and nothing else in the repo; it commits nothing.
- `spx skills install --target <dir> [--force]` writes only under `<dir>` (required: no default, environment
  variable or config file), never reads or writes the store and starts no process. It copies each shipped
  skill to `<dir>/<name>/`, replacing `{{skill_dir}}` in text files with that directory's absolute path, and
  records the version and a SHA-256 per file in `<name>/.spx-skill`. A skill that differs from its record,
  has none, can't be read, or is a symlink is left alone (exit 3) unless `--force`; a skill is replaced by renaming a
  temporary sibling into place.
- `spx skills status --target <dir>` writes nothing, reads no store and starts no process; it judges each
  shipped skill by content (what this spx would install for `<dir>`, the files on disk and the record) and
  exits 3 unless all are current. A target that reaches an installed skill's recorded directory by another path
  (a symlink) is the same target. `spx skills uninstall --target <dir> [--force]` reads no store, starts no
  process and removes only shipped skills' `<dir>/<name>`: current and outdated ones, and with `--force` also
  modified and foreign ones (a symlink itself, never what it points to). Each is renamed to a hidden
  `<dir>/.<name>.new-*.old` sibling before it is deleted; one that can't be deleted stays there, with a warning and exit 5.
  An error on one skill doesn't stop `status` or `uninstall`, which then exit 5.
- Only <root>/<project>/*.md (draft, approved or started, by its `stage:` field; a missing or
  unknown stage lists as a draft) are listed, and <project>/dropped/*.md only
  under the `x` filter; nothing under a dot entry is ever listed. <project>/done/*.md is read
  only to resolve `depends-on` slugs in the detail pane (watched, never listed).
- A store with spec files in a project's `draft/`, `approved/` or `started/` folder (the layout before 3.0)
  is migrated before any command that reads the store runs (not `help`, `--version` or a usage error):
  spx prints how many specs in how many projects will move and asks the user to confirm (default no); on
  yes every spec moves to `<project>/<slug>.md` with `stage:` set to its folder name, in one commit
  `spx: migrate store to flat layout`, pushed like any other, and every project's `draft/`, `approved/` and `started/` folders that are empty or hold only an untracked `.DS_Store` are removed, the `.DS_Store` with them (a project with nothing to move included). When stdin is not a
  terminal or the user declines, nothing changes and spx exits 6. The migration is refused with exit 4, changing
  nothing, when the store is not a git repo or on main, has an index lock, has an uncommitted change under a
  project (except untracked `.DS_Store` files and what an interrupted migration left), holds a stray non-spec file in an old folder (hidden entries are ignored, and left in place except as above), or two specs would
  get one path. The layout is detected from the folders, so an interrupted migration finishes on the next run.
- An unreadable root exits 1 with `spx: spec store not found: <path>` before the UI starts;
  quitting exits 0 and restores the terminal.
- The CLI is `spx [-d] [-a] [-s] [-r] [project]` (`spx --version` alone prints `spx <version>`) and
  the commands `spx log <slug> "<text>"`, `spx new <project> <file>`, `spx edit <slug> <file> [--base <rev>]`,
  `spx rev <slug>` (read-only: prints the spec's revision, starts no process; on a pre-3.0 store the migration step runs first),
  `spx epic <slug>` (read-only: prints an epic's progress, waves, critical path and next action as text; like `rev`, its only process is the startup `git rev-parse`, and it writes nothing, runs no git in the store and no `gh`),
  `spx approve <slug> "<one line>" [--cold-read <result>]`, `spx start <slug> --branch <name>`, `spx send-back <slug> "<questions>"`,
  `spx drop <slug> "<why>"`, `spx reopen <slug> "<why>"`, `spx status <slug> <in-progress|in-review|done> ["<note>"]`,
  `spx check <slug> <n>... [--uncheck]`, `spx amend <slug> <file> "<reason>" [--base <rev>]`,
  `spx adopt <slug> <epic>`, `spx detach <slug>`, `spx repo [project]`,
  `spx repo --set <project> <path>`, `spx place <slug> [--dir <repo>]`,
  `spx accept <slug> --pr <url> "<note>" [--round <n>]`, `spx close <slug>`,
  `spx sweep [project]`, `spx skills list` (prints the shipped skills; reads no store and starts no process),
  `spx skills install --target <dir> [--force]`, `spx skills status --target <dir>`,
  `spx skills uninstall --target <dir> [--force]` (see Invariants) and `spx help [--brief | --skill [--body] | <command>]`; a command name is
  not usable as a project name. Exit codes (listed once in `ops.ExitCodes`): 0 success or `-h`/`--help`/`--version`; 1 not found (store,
  project, slug, input file); 2 usage error; 3 wrong status; 4 store conflict (not a git repo,
  not on main, index lock, uncommitted change on a touched path, or an `edit`/`amend` `--base` that is not the spec's current revision); 5 tool failure (git missing,
  failing or unconfigured); 6 migration required (the store has the pre-3.0 layout and the migration was declined or could not be asked). Status flags print the matching specs to stdout instead of starting
  the UI. Usage paths and `--version` never read the store. The only processes spx starts are
  `git rev-parse` at startup, to scope to the current repo's project; in the TUI, `git log`, `git diff --name-only` and `git ls-files --others` run read-only in the store root (with `GIT_OPTIONAL_LOCKS=0`) at startup and on each reload, for the created and modified dates the `o` sort and the detail header show, and they write nothing (a failure falls back to file mtime, silently); `git` in the store root
  for the commands other than `rev`, including `git push <remote> main` after each commit; `gh pr view <url> --json state` (read-only) for `spx sweep`, which `spx start` also
  runs first (a gh failure only warns there); the editor on `v` (a read-only copy), `e` (a scratch copy) and `C` (the prompt);
  this binary's `spx edit`, `spx amend` and `spx reopen` after `e`; the agent command on `c` (default `claude --name {name} {prompt}`; `SPX_AGENT`, else `agent = …` in `$XDG_CONFIG_HOME/spx/config` or `~/.config/spx/config`, replaces it: split on whitespace and run without a shell, with `{name}` = `<project>/<slug>`, `{prompt}` and `{dir}` replaced in each word and the prompt appended when none has `{prompt}`; spx only reads that file, and shows `agent not found: <program>` instead of starting when the program isn't on PATH), in the project's repo, or for an epic that is a draft, approved or started, the repo when `spx repo` finds one and else the home directory (for a started spec, the worktree of that repo with its logged branch checked out, found by a read-only `git worktree list --porcelain` run in the repo), with the prompt for the spec's stage (for an epic, a planning prompt that runs `spx epic` first and makes store changes only after the user agrees; on `C`, the prompt as the user edited it in the editor, from a scratch file in a temporary directory that is removed afterwards), and on `a` after `e`, with a prompt to review the edit; and one clipboard tool (pbcopy, wl-copy or xclip) on `y`/`Y`. In a project repo a command
  runs only read-only `git rev-parse` (`place` and `accept` to find the checkout's top-level) and, on `c`, `git worktree list`,
  never a git command that writes; `place --dir` runs no git in the repo. `accept` also reads the
  repo's copy of the spec (and AGENTS.md or CLAUDE.md for the ticket folder) without writing.

Accepted risks:
- A dependency-only change (`go.mod` and `go.sum`) with a passing `go vet` and `go test ./...`
  and a clean `govulncheck ./...` is treated as covered for UI behavior (list, filter and editor
  keys, markdown rendering); an interactive `go run .` session is not required. Accepted by
  Scott Schlesier, 2026-10-17.
  Valid while: the diff touches no `.go` file.
- Bubbletea delivering common keys (ctrl+c, esc, letters) as the key events the handlers match is
  assumed. Don't suggest a manual `go run .` check, or flag it as an unproven risk, when it would
  only show that; synthetic `KeyPressMsg` tests suffice. Accepted by Scott Schlesier, 2026-11-22.
  Valid while: the diff adds no custom key parsing or raw terminal input.
