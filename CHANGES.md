# Changelog

## Unreleased

- Add `o` in the list to order specs by date modified, then date created (newest first, still grouped by status, children under their parent), then the default order; the top line names the order
- Show `created:` and `modified:` dates in the detail header, read from the store's git history (file mtime when git is unavailable or the file has uncommitted changes)

## 2.4.1

- Tint only the list pane in the split layout, never the spec pane
- Dim the unfocused list's text instead of tinting its background

## 2.4.0

- Add `tab` to move focus between the list and the spec, so j/k and enter work the same in the wide and narrow layouts
- Add `spx help --brief` and `spx help <command>`; shorten the agent line to point at them
- Tint the unfocused pane's background in the split layout and mark the unfocused list's selected row with bold + underline
- Tell agents in the brief to take `spx rev` and pass `--base` on `edit` and `amend`

## 2.3.0

- Split the attention view (`n`) into DECIDE, START NEXT, APPROVE, AGENT WORKING, NOT YET and BLOCKED: drafts without acceptance criteria wait in NOT YET, APPROVE rows name an unfinished dependency, epics show only when ready to close or split (or to answer, review or accept), and the view opens on a spec row
- Show the list's state glyphs and colors in the attention view
- Name projects by the folder of their repo's main checkout, with `<project>/.spx` (`repo: <path>`) as the override that pins a project to a repo; a legacy `.repo` is still read and is renamed to `.spx` the next time a command commits under that project (an empty one is deleted, a broken one stops the command with exit 4 until `spx repo --set` replaces it)
- Remove the board view

## 2.2.0

- Sort actionable specs first in the list and the status flags; warn and rank without done receipts when they can't be read
- Make the agent command that `c`, `C` and `a` run configurable with `SPX_AGENT` or `agent = …` in `$XDG_CONFIG_HOME/spx/config` (`{name}`, `{prompt}` and `{dir}` placeholders); show `agent not found: <program>` instead of starting when the program isn't on PATH

## 2.1.0

- Add `spx epic <slug>`: print an epic's progress, waves, critical path and next action as text
- Make `c` on a draft, approved or started epic start a planning session that runs `spx epic` first and changes the store only after you agree

## 2.0.0

- Add the attention view (`n`): specs that need you, grouped by state with folds and a peek strip
- Show who has the ball as a state glyph in the list, and each row's acceptance-criteria progress; add a progress bar and the remaining criteria to the detail header
- Add `spx adopt`, `spx detach` and `spx close` for epics; show an epic's children, progress and next action in the detail pane
- Add the waves view (`w`) and the epic scope (`E`); `Next:` picks by longest remaining chain
- List every spec under its parent, with parents pulled in as dimmed context rows
- Add `C` to edit the advance prompt in $EDITOR before starting Claude; `c` starts in a started spec's worktree, names the session after the spec, and points approved and in-progress prompts at the implement-spec skill
- Resolve project-qualified `depends-on` in the detail pane and readiness
- Show a started spec's status value in the state line and in `spx -s`
- Show what is displayed on the top line and keep the footer for key hints
- Make `ctrl+c` do what `esc` does in every modal; `q` is never special
- Make the `?` help popup scroll (`j`/`k`, `ctrl+d`/`ctrl+u`, `g`/`G`) when it is taller than the terminal, with an `n/m` position line

## 1.2.0

- Add `spx reopen` to move a dropped spec back to draft
- Add `spx rev` and `--base` on `spx edit` and `spx amend` to refuse replacing a spec that changed since it was read (exit 4)
- Add `v` to open any spec read-only in your editor
- Make `e` edit a scratch copy of a draft, approved, started or dropped spec and commit it through `spx edit`, `spx amend` or `spx reopen`, or hand it to a Claude session to merge; done specs can't be edited

## 1.1.0

- Add a `?` help popup (with a Columns legend) and trim the footer to the keys you forget
- Compact the list columns to `project S T P# title` with one-letter status and type, a project capped at 6 cells, and no project cell when scoped
- Add the `r` key and `-r` flag to list approved specs whose dependencies are done
- Highlight the best-matching field's matched characters in filtered list rows
- Push `main` to the store's remote after each store commit (never forced, no prompts, 15 s timeout, warns on failure)

## 1.0.0

- Add a board view of draft, approved and started specs
- Add `c` to advance the selected spec with Claude, in the project's repo
- Keep an agent instruction as the first line of every spec's frontmatter
- Shorten the `spx help --skill` guide by a quarter

## 0.3.0

- Add spec lifecycle commands: `spx new`, `edit`, `approve`, `send-back`, `drop`, `log`, `place`, `accept`, `close`, `start`, `amend`, `sweep`
- Add `spx repo`, `status` and `check` commands, and map each project to its repo
- Serialize store writes with a store write lock
- Fix `repo ..` handling
- Update `spx help --skill` to document the full store guide
- Show children in tree mode
- Bump golang.org/x/text and goldmark to fix known vulnerabilities

## 0.2.0

- Stop showing spec ids: drop the id column and id filtering, and no longer read `id:` from spec files
- Match `depends-on` and Blocks by slug instead of id

## 0.1.0

- Browse specs in a split view: a list beside the selected spec's rendered markdown
- Reload when the store changes
- Filter specs by status
- Fuzzy filter the list with `/`
- Switch between projects, picking one by typing in the popup
- Print specs by status from the command line (`-d`, `-a`, `-s`)
- Open the selected draft in an editor with `e`; copy its slug or path with `y`/`Y`
- Show dependencies in the detail pane
- Release via GitHub Releases and the Homebrew tap
