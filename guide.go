package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	"spx/ops"
	"spx/store"
)

// helpCommand is the help entry of the command table; init appends it to commands.
var helpCommand = command{
	Name:     "help",
	Brief:    "this brief, or one command's detail",
	Synopsis: "spx help [--brief | --skill [--body] | <command>]",
	Effect:   "Print the top-level help, a short guide with --brief, one command's detail, or with --skill a guide to the spec store as an Agent Skills SKILL.md.",
	Rule: "Run `spx help --brief` at the start of any work on the store, then `spx help <command>` for the detail of a command; " +
		"run `spx help --skill` only when you need the whole guide: it describes exactly the installed " +
		"spx. `--body` leaves out the frontmatter, for a skill that injects the guide into its own text. " +
		"It never reads the store.",
	Usage: "usage: spx help [--brief | --skill [--body] | <command>]\n" +
		"With no argument, prints the same text as spx -h.\n" +
		"--brief prints a short guide for agents: every command in a line, the rules and the exit codes.\n" +
		"<command> prints that command's synopsis, effect and rule.\n" +
		"--skill prints the whole guide for agents, as a SKILL.md matching this version; --body omits its frontmatter.",
	Run: runHelp,
}

func runHelp(c command, args []string, e env) int {
	switch {
	case len(args) == 0:
		fmt.Fprint(e.stdout, helpText())
	case slices.Equal(args, []string{"--skill"}):
		fmt.Fprint(e.stdout, skillGuide(true))
	case slices.Equal(args, []string{"--skill", "--body"}):
		fmt.Fprint(e.stdout, skillGuide(false))
	case slices.Equal(args, []string{"--brief"}):
		fmt.Fprint(e.stdout, briefGuide())
	case len(args) == 1 && !strings.HasPrefix(args[0], "-"):
		named, ok := findCommand(args[0])
		if !ok {
			code := usageError(c, e)
			fmt.Fprintf(e.stderr, "commands: %s\nspx: no command %q\n", strings.Join(commandNames, ", "), args[0])
			return code
		}
		fmt.Fprintf(e.stdout, "%s\n%s\n\n%s\n", named.Synopsis, named.Effect, named.Rule)
	default:
		return usageError(c, e)
	}
	return ops.CodeOK
}

const guideDescription = "How to work the spec store with the spx command line: where specs live, the spec file " +
	"format, the lifecycle, the rules for changing the store and what each spx command and exit code means. " +
	"Use for any work that creates, refines, approves, starts, accepts, closes or drops a spec in the store."

// transition is one step of the spec lifecycle and the command that makes it. It is printed
// only when Command is in the command table.
type transition struct {
	Step    string // what changes, as a sentence fragment
	Command string
	Decider string // who decides it
}

const (
	byAgent = "the agent"
	byUser  = "the user's explicit yes"
)

var transitions = []transition{
	{"a finished draft written outside the store becomes a draft spec", "new", byAgent},
	{"a draft or approved spec is refined", "edit", byAgent},
	{"draft → approved", "approve", byUser},
	{"a spec that needs the user's answers goes back to draft", "send-back", byAgent},
	{"approved → started, once its dependencies are done", "start", byAgent},
	{"started → done: the user accepts the work", "accept", byUser},
	{"a spec moves into an epic, to another epic, or out of its epic", "adopt", byAgent},
	{"a spec moves into an epic, to another epic, or out of its epic", "detach", byAgent},
	{"the accepted, merged spec is moved to done/", "close", byAgent},
	{"an epic whose children are all done or dropped, at least one done, is moved to done/ with `spx close`", "close", byUser},
	{"an abandoned spec moves to dropped/", "drop", byUser},
	{"a dropped spec the user asks to reconsider goes back to draft; it is not an approval", "reopen", byAgent},
}

// exitAdvice is what the agent does on each exit code. A test fails if a code in ops.ExitCodes
// has no entry.
var exitAdvice = map[int]string{
	ops.CodeOK:          "Carry on.",
	ops.CodeNotFound:    "Check the slug or path with the user.",
	ops.CodeUsage:       "Fix the arguments from the printed usage and run again; if the message names a rule you broke, correct the input first.",
	ops.CodeWrongStatus: "The spec, or an installed skill, is not in a state that allows the step.",
	ops.CodeConflict:    "For a stale `--base`, take `spx rev` again, read the spec again and redo the edit. Otherwise the user resolves the store; don't touch it to clear this.",
	ops.CodeTool:        "The tooling, or the directory named in the message, needs fixing first.",
	ops.CodeMigration:   "The store needs migrating to the flat layout and an agent cannot confirm that. Tell the user to run any spx command in a terminal and confirm, or to install the last 2.x release of spx to keep the old layout. Don't retry.",
}

const guideStore = `## The store

The spec store is a git repository of markdown files. Its root on this machine is ` + "`%s`" + `
(` + "`$AGENT_SPECS_DIR`, or `~/src/specs` when that is unset" + `). A spec lives at
` + "`<project>/<slug>.md`" + ` while it is a draft, approved or started: its ` + "`stage:`" + ` field says which, so
those changes leave the file where it is. A done spec is at ` + "`<project>/done/<slug>.md`" + ` and a dropped one at
` + "`<project>/dropped/<slug>.md`" + `, without a stage. The slug comes from the spec's title and never changes. Name a spec
in a command by its slug, or ` + "`<project>/<slug>`" + ` from anywhere; a bare slug means the project of the
current git checkout, or any project when the session is not in one.

A store written by spx before 3.0 keeps draft, approved and started specs in ` + "`draft/`, `approved/` and `started/`" + ` folders.
The first command that reads it asks the user to migrate it to the layout above; an agent cannot answer, so
the command exits 6 and changes nothing until the user runs spx in a terminal and confirms.

The agent session the TUI's ` + "`c`, `C` and `a`" + ` start runs ` + "`claude --name {name} {prompt}`" + ` unless configured: set
` + "`SPX_AGENT`" + `, or ` + "`agent = <command>`" + ` in ` + "`$XDG_CONFIG_HOME/spx/config`" + ` (default ` + "`~/.config/spx/config`" + `);
the variable wins. The command is split on whitespace and run without a shell; in each word ` + "`{name}`" + `
(` + "`<project>/<slug>`" + `), ` + "`{prompt}`" + ` and ` + "`{dir}`" + ` are replaced, and the prompt is appended when no word has
` + "`{prompt}`" + `.
`

const guideFormat = `## The spec file

A spec is markdown with a YAML frontmatter block, then the body.

Frontmatter you write: ` + "`title`, `type`, `priority`, `depends-on`" + ` (a list of slugs, or
` + "`<project>/<slug>`" + ` for another project) and ` + "`parent`" + `. The title makes the slug.
A bare slug in ` + "`depends-on` or `parent`" + ` names a spec in the spec's own project; a spec in another
project is written ` + "`<project>/<slug>`" + `.

Frontmatter spx fills: ` + "`approved`" + ` (who approved, when, and what), ` + "`stage`" + ` (draft, approved or started; a flat spec without one is a draft), ` + "`status`, `accepted`, `pr` and `path`" + `.
Leave them empty in a new spec; in an edit, copy them unchanged from the stored spec.
` + "`agent`" + ` is the first frontmatter line, a short note to use spx for store steps, pointing at ` + "`spx help <command>`" + ` and ` + "`spx help --brief`" + `; spx writes it on
every new, edit and amend, so leave it out of a new spec and don't change it.

Body, written by you: an Outcome paragraph first, then ` + "`## Acceptance criteria`, `## Verification`" + `,
` + "`## Design`, `## Boundaries`" + `, and a ` + "`## Log`" + ` of dated lines (` + "`- YYYY-MM-DD: text`" + `). The Log is
append only; spx adds to it.

A section is a line that starts with ` + "`## `" + `. A label such as ` + "`Acceptance criteria:` or `**Acceptance criteria**`" + ` is not a
section, and spx does not read it. Criteria are top-level ` + "`- [ ] `" + ` items (a dash, a space, the box, a space) directly
under ` + "`## Acceptance criteria`" + `; an indented item, or one under another heading, is not a criterion.

A complete spec, as you write it (no ` + "`agent`, `approved` or `stage`" + `; spx adds those):

` + guideExample + `
`

// guideExample is the example spec in the guide, in a markdown fence. A test parses it back.
const guideExample = "```markdown\n" + `---
title: Show the version in the footer
type: task
priority: 2
depends-on: []
parent:
---

The footer shows the running version, so a user can tell which build they have.

## Acceptance criteria

- [ ] The footer shows the version printed by ` + "`--version`" + `.
- [ ] A build without a version shows "dev".

## Verification

- ` + "`go test ./...`" + `

## Log

- 2026-01-01: Drafted
` + "```\n"

const guideRulesFixed = `- Write content outside the store (a temporary file) and hand it to a command; spx copies it in.
- Never edit, move or commit under the store root by hand, and never change directory into it.
- Run every store step with ` + "`spx`" + ` from wherever the session is.
- Every command that changes the store commits just the paths it touched, then pushes main to the store's remote (origin, else the only remote; a failed push only warns on stderr, and the command pushes no more commits), and restores the tree on failure.
- Unresolved ` + "`depends-on` or `parent`" + ` slugs in a file you pass warn on stderr; a bare slug that names a spec in another project adds a ` + "`did you mean <project>/<slug>?`" + ` hint.
`

const guideRefusals = `On a refusal (a nonzero exit), report spx's message to the user, unless the code below says to fix
the input and run again. Don't work around it by touching the store another way.

` + "`new`, `edit` and `amend`" + ` exit 2 and write nothing when the body has structure spx cannot read, and list every finding as
` + "`line N: ...`" + ` with the fix: a section name written as a label (` + "`Acceptance criteria:`, `**Verification**`" + `), a second heading for
one, an unclosed code fence, Windows line endings, no ` + "`- [ ] `" + ` item under ` + "`## Acceptance criteria`" + ` (an epic needs none), a
criterion written as ` + "`* [ ]`, `1. [ ]` or `- [] `" + `, or a Log line that is not ` + "`- YYYY-MM-DD: text`" + `. Fix the file and run again.

` + "`approve` and `start`" + ` exit 2 and change nothing when the stored spec has any such finding, Log lines included: print every finding, and the
fix must be directed by the user, so report it and do not repair the spec yourself. ` + "`status <slug> done` and `accept`" + ` exit 3 and
change nothing when a spec has no acceptance criteria (an epic is exempt).
`

// commandOf reports whether name is in the command table.
func commandOf(name string) bool {
	_, ok := findCommand(name)
	return ok
}

// skillGuide is the text of spx help --skill, with its frontmatter block when frontmatter is set.
func skillGuide(frontmatter bool) string {
	var b strings.Builder
	if frontmatter {
		fmt.Fprintf(&b, "---\nname: spx\ndescription: %s\nmetadata:\n  version: %s\n---\n\n",
			strconv.Quote(guideDescription), strconv.Quote(version))
	}
	b.WriteString("# Working the spec store with spx\n\n")

	root, err := store.Root()
	if err != nil {
		root = "~/src/specs"
	}
	fmt.Fprintf(&b, guideStore, root)

	b.WriteString("\n" + guideFormat)

	b.WriteString("\n## Lifecycle\n\n")
	b.WriteString("draft → approved → started → done, or dropped from any live status. The steps with a command are listed below; " +
		"a step needing the user's yes is never taken on the agent's own judgment.\n\n")
	for _, t := range transitions {
		if commandOf(t.Command) {
			fmt.Fprintf(&b, "- `spx %s`: %s. Decided by %s.\n", t.Command, t.Step, t.Decider)
		}
	}

	b.WriteString("\n## Rules\n\n")
	b.WriteString(guideRulesFixed)
	for _, c := range commands {
		fmt.Fprintf(&b, "- `%s`: %s\n", c.Synopsis, c.Rule)
	}

	b.WriteString("\n## Refusals and exit codes\n\n")
	b.WriteString(guideRefusals + "\n")
	for _, c := range ops.ExitCodes {
		fmt.Fprintf(&b, "- %d, %s: %s. %s\n", c.Code, c.Name, c.Meaning, exitAdvice[c.Code])
	}
	return b.String()
}

// briefGuide is the text of spx help --brief: every command and exit code in a line, built from
// their Brief fields.
func briefGuide() string {
	var b strings.Builder
	b.WriteString("# spx: the spec store\n\n")
	root, err := store.Root()
	if err != nil {
		root = "~/src/specs"
	}
	fmt.Fprintf(&b, "Store: `%s`. Name a spec by slug, or `<project>/<slug>`.\n\n", root)
	b.WriteString("Rules:\n")
	b.WriteString("- Write content outside the store and hand the file to a command.\n")
	b.WriteString("- Never edit the store by hand or change directory into it.\n")
	b.WriteString("- Run every store step with `spx`.\n\n")
	b.WriteString("Commands (`spx help <command>` for a command's detail):\n")
	for _, c := range commands {
		fmt.Fprintf(&b, "- %s: %s\n", c.Name, c.Brief)
	}
	b.WriteString("\nExit codes:\n")
	for _, c := range ops.ExitCodes {
		fmt.Fprintf(&b, "- %d %s: %s\n", c.Code, c.Name, c.Brief)
	}
	b.WriteString("\nRun `spx help --skill` only when you need the whole guide.\n")
	return b.String()
}
