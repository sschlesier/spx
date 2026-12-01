---
agent: "STOP: run `spx help --skill` and follow it before any work on this spec. Use spx for every store step; never edit the store by hand."
title: Configure the command that `c` starts, defaulting to claude
type: feature
priority: 2
depends-on: []
parent:
approved: "Scott Schlesier, 2026-12-01: SPX_AGENT env var overrides an XDG config file; command split then {name}/{prompt}/{dir} placeholders, prompt appended if absent; default claude --name {name} {prompt}; not-found shows a notice, no fallback. Cold read: not run. Cold read: not run"
accepted:
pr:
path:
status: done
---

The agent session that `c`, `C` and `a` start runs a command I configure, with placeholders for the session's name, prompt and directory, instead of a hard-coded `claude`, so I can start it with my usual flags (the `cl` alias, which adds `--plugin-dir`) or with another AI tool such as codex or cursor-agent, and with nothing configured it behaves exactly as today.

## Context

The session is started with `exec.Command("claude", "--name", <ref>, <prompt>)` in the repo, so a shell alias such as `cl` can't be used: spx doesn't go through a shell. A quick check of the installed CLIs: `codex [OPTIONS] [PROMPT]` and `cursor-agent`/`agent [options] [prompt...]` both take the initial prompt as a trailing positional argument and start in the working directory, the same as claude. Neither has a `--name` flag, and cursor-agent has `--workspace <path>`. `grok` and `gemini` aren't installed here, so they are unchecked. The prompts spx builds tell the session to follow the `spec-review` and `implement-spec` skills, which only Claude with the ready-dev plugin has; other tools get the same text but not the skills.

## Acceptance criteria

- [x] With nothing configured, `c`, `C` and `a` start `claude --name <project>/<slug> <prompt>` exactly as before. [repo]
- [x] The command is read from the `SPX_AGENT` environment variable; when it is unset or blank, from the `agent` setting in the config file; when neither is set, the default above. The environment variable wins over the file. [you]
- [x] The config file is `$XDG_CONFIG_HOME/spx/config`, or `~/.config/spx/config` when `XDG_CONFIG_HOME` is unset or empty. It holds `key = value` lines; blank lines and lines starting with `#` are ignored, and unknown keys are ignored. A missing file is not an error. [you]
- [x] The value is split on whitespace into the program and its arguments (no shell, so aliases don't apply), then each argument has these placeholders replaced: `{name}` (`<project>/<slug>`), `{prompt}` and `{dir}` (the directory the session starts in). Substitution happens after the split, so a prompt containing spaces stays one argument, and a placeholder may sit inside an argument (`--name={name}`). [you]
- [x] When no argument contains `{prompt}`, the prompt is appended as the last argument. So `claude --plugin-dir /x --name {name}` starts `claude --plugin-dir /x --name <ref> <prompt>`, and `codex` starts `codex <prompt>`. [default]
- [x] A leading `~/` and `$VAR`/`${VAR}` in the configured value are expanded before it is split, so `claude --plugin-dir $HOME/.local/share/ready-dev --name {name}` works. [default]
- [x] The session still starts with its working directory set to `{dir}`, whatever the command. [repo]
- [x] When the configured program isn't found on PATH, no session starts and a notice names the program (`agent not found: <program>`), with no fallback to claude. [you]
- [x] When the configured session fails to start, the existing failure notice names the configured program instead of the word `claude`; a session that starts and exits non-zero shows no notice, as before. [you]
- [x] `spx help` (the store guide) and the invariants in CLAUDE.md describe the setting, the config file, the placeholders and the default, and say the configured command replaces `claude` in the list of processes spx starts. [repo]

## Verification

- `go vet ./...`
- `go test ./...` with tests for: precedence (env over file over default); the config file location with and without `XDG_CONFIG_HOME`; file parsing (comments, blank lines, unknown keys, missing file); the split and placeholder substitution including a prompt with spaces and a placeholder inside an argument; the prompt appended only when `{prompt}` is absent; `~` and `$VAR` expansion; the not-found notice; the failure notice; and that `c`, `C` and `a` all use the one command builder.

## Design

- Config change: a new environment variable and an optional config file, no migration, no public API. [default]
- The config file is read-only to spx; spx never writes it. [default]
- No quoting rules: an argument containing literal spaces can't be written in the setting, only produced by a placeholder, same as the existing `VISUAL`/`EDITOR` handling. [repo]
- The prompts are unchanged for other tools. Making them tool-neutral is out of scope. [default]

## Boundaries

Don't touch: the prompt text or how the session directory is chosen.

## Log

- 2026-12-01: Approved: Scott Schlesier, 2026-12-01: SPX_AGENT env var overrides an XDG config file; command split then {name}/{prompt}/{dir} placeholders, prompt appended if absent; default claude --name {name} {prompt}; not-found shows a notice, no fallback. Cold read: not run. Cold read: not run
- 2026-12-01: Started on branch configure-agent-command
- 2026-12-01: Assumption: criterion 9's failure notice applies to a failure to start (the existing claudeDone behavior); a non-zero exit stays silent, as before. A word starting ~/ is expanded anywhere in the command, not only at its start. The empty-prompt notice still says Claude (not in scope).
- 2026-12-01: Status: in-review: Implemented; go vet and go test pass
- 2026-12-01: Review round 1 dismissals: no test of the C flow's session name (ui/claude.go advanceEdit) - the same gap existed before this change (it read c.Args[2]) and is out of scope; empty-prompt notice still says Claude - out of scope; env expansion before the split lets a variable value with spaces split into several words - as criterion 3 words it
- 2026-12-01: Amended: Criterion 9 reworded to failure to start; non-zero exit stays silent (user's answer in review round 1)
- 2026-12-01: Review round 1 answers: ~/ expanded in any word (kept); relative program checked against spx's working directory, risk accepted; $$ consumed, trailing # comments in config kept, a placeholder as program word shows the prompt in the not-found notice - all accepted as is
- 2026-12-01: Status: done: Reviewed round 1: 10/10 criteria verified; criterion 9 amended to failure to start; edge cases accepted by the user
