# spx

A terminal browser for the spec store (`$AGENT_SPECS_DIR`, or `~/src/specs`): a list of
specs beside the selected spec's rendered markdown. Run `spx help` for the commands.

## Store layout

A draft, approved or started spec is `<project>/<slug>.md`; its `stage:` field says which, so its
path does not change while it is worked on. Done and dropped specs are in `<project>/done/` and
`<project>/dropped/`.

Before 3.0, specs lived in `draft/`, `approved/` and `started/` folders. The first spx run on such a
store asks to migrate it (one commit, default no); a run without a terminal exits 6 and changes
nothing. A spx older than 3.0 lists nothing from a migrated store: to keep the old layout, stay on the
last 2.x release.

## Install

### Homebrew (macOS, Linux)

```bash
brew install sschlesier/tap/spx
```

Upgrade with `brew upgrade spx`.

### Release binary

Each [release](https://github.com/sschlesier/spx/releases) has `spx-*` binaries for macOS and
Linux (arm64 and amd64) and a `checksums.txt`. Download the one for your platform, verify it
against `checksums.txt`, make it executable and put it on your `PATH`.

### From source

```bash
git clone git@github.com:sschlesier/spx.git
cd spx
go build .
```

Check the install with `spx --version`.

## Agent skills

spx ships the agent skills that match it. Copy them into the directory your agent reads skills
from (for Claude Code, `~/.claude/skills` unless `CLAUDE_CONFIG_DIR` says otherwise):

```bash
spx skills install --target ~/.claude/skills
```

Run it again after upgrading spx, once per directory. A skill you changed, or one spx did not
install, is left alone and the command exits 3; `--force` replaces it.

## Development

```bash
go vet ./...
go test ./...
go build .
```
