# spx

A terminal browser for the spec store (`$AGENT_SPECS_DIR`, or `~/src/specs`): a list of
specs beside the selected spec's rendered markdown. Run `spx help` for the commands.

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

## Development

```bash
go vet ./...
go test ./...
go build .
```
