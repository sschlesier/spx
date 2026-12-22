package main

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"spx/ops"
	"spx/store"
)

// env is what a command handler runs against.
type env struct {
	stdout, stderr io.Writer
	dir            string // the directory spx was run from
}

// command is one subcommand. Every field is required.
type command struct {
	Name     string
	Synopsis string // one line, as in the usage
	Effect   string // one line saying what it does
	Rule     string // text for the agent guide: when to use it and what to expect
	Brief    string // a few words for `spx help --brief`
	Usage    string
	Run      func(c command, args []string, e env) int
}

// commands is the command table. A command's name is not usable as a positional project name.
var commands = []command{
	{
		Name:     "log",
		Brief:    "add a dated Log line to a spec",
		Synopsis: `spx log <slug> "<text>"`,
		Effect:   "Append a dated Log entry to a draft, approved or started spec and commit it.",
		Rule:     "Use instead of editing the Log by hand. Pass one line of text; the entry is dated today. Done and dropped specs exit 3.",
		Usage: "usage: spx log <slug> \"<text>\"\n" +
			"<slug> is a spec in the current checkout's project, or <project>/<slug> from anywhere.",
		Run: runTextCommand(ops.Log),
	},
	{
		Name:     "new",
		Brief:    "add a finished draft file as a new spec",
		Synopsis: `spx new <project> <file>`,
		Effect:   "Add a finished draft written outside the store as a new spec in <project>/<slug>.md with `stage: draft` and commit it.",
		Rule:     "Write the whole spec in a file outside the store first, then run this once. The slug comes from `title:` and is printed; it never changes. Leave the spx-filled fields empty (exit 2 otherwise). A body spx cannot read is refused too (exit 2), with every finding listed by line and its fix, and nothing is written: a known section name (Acceptance criteria, Verification, Design, Boundaries, Out of scope, Context, Log) written as a label (`Acceptance criteria:`), in bold or at another heading level, a second heading for one, an unclosed code fence, Windows line endings, no `- [ ] ` criterion under `## Acceptance criteria` (an epic needs none), a criterion written as `* [ ]`, `1. [ ]` or `- [] `, or a Log line that is not `- YYYY-MM-DD: text`. A project is named for the folder of its repo's main checkout, exactly as spelled (`Ready.API` stays `Ready.API`); a `<project>/.spx` file pins a project to another repo path. A new project folder is created for any name that is not empty, has no `/` and no leading `.`, and is not a command name.",
		Usage: "usage: spx new <project> <file>\n" +
			"<file> is the finished draft, with a title: in its frontmatter. Prints the new spec's slug.",
		Run: runNew,
	},
	{
		Name:     "repo",
		Brief:    "print or set a project's repo path",
		Synopsis: "spx repo [project] | spx repo --set <project> <path>",
		Effect:   "Print the path of a project's main checkout, or with --set record it in the store and commit it.",
		Rule:     "Use to find the directory to start work in instead of guessing `~/src/<project>`. Without a project it uses the current checkout's project (exit 2 outside one, or when the store lacks it). The path is the one in `<project>/.spx` (`repo: <path>`; the legacy `.repo` is read when there is no `.spx`), else `~/src/<project>` when that exists; otherwise it exits 1 (`repo not found for <project>`, or `repo path missing: <path>` when the recorded directory is gone). `--set` records an existing directory (`~` and relative paths are resolved), replacing a stale one; `new` and `start` record it automatically when the project is the current project of the checkout they run in.",
		Usage: "usage: spx repo [project]\n" +
			"       spx repo --set <project> <path>\n" +
			"Prints the project's main checkout; without a project, the current checkout's project.\n" +
			"--set records <path>, an existing directory, as the project's main checkout.",
		Run: runRepo,
	},
	{
		Name:     "edit",
		Brief:    "replace a draft or approved spec from a file; take `spx rev` before reading, pass --base",
		Synopsis: `spx edit <slug> <file> [--base <rev>]`,
		Effect:   "Replace a draft or approved spec's content with <file> and commit it.",
		Rule:     "Refine a spec by editing a copy outside the store and passing it here. The file is the whole spec with a usable `title:` (exit 2 otherwise). A body spx cannot read is refused too (exit 2), with every finding listed by line and its fix, and nothing is written: a known section name (Acceptance criteria, Verification, Design, Boundaries, Out of scope, Context, Log) written as a label (`Acceptance criteria:`), in bold or at another heading level, a second heading for one, an unclosed code fence, Windows line endings, no `- [ ] ` criterion under `## Acceptance criteria` (an epic needs none), a criterion written as `* [ ]`, `1. [ ]` or `- [] `, or a Log line that is not `- YYYY-MM-DD: text`. Keep every existing Log line unchanged and in order, and the spx-filled fields as stored, or it exits 3. On an approved spec, changing the Outcome, Acceptance criteria, Design or Boundaries clears the approval and sets its stage to draft. Take the spec's revision with `spx rev` before you read it and pass it as `--base`: if the spec changed since, nothing is written and it exits 4, so read the spec again and redo the edit.",
		Usage: "usage: spx edit <slug> <file> [--base <rev>]\n" +
			"<slug> is a spec in the current checkout's project, or <project>/<slug> from anywhere.\n" +
			"<file> is the spec's full new content.\n" +
			"<rev> is the revision `spx rev` printed before the spec was read.",
		Run: runEdit,
	},
	{
		Name:     "rev",
		Brief:    "print a spec's revision, to pass as --base to edit or amend",
		Synopsis: "spx rev <slug>",
		Effect:   "Print the revision of the spec as stored now.",
		Rule:     "Run before you read a spec you will hand back with `spx edit` or `spx amend`, and pass the revision as `--base`. It prints one line, changes whenever the stored file changes, and writes nothing. Dropped specs exit 1 like the other commands.",
		Usage: "usage: spx rev <slug>\n" +
			"<slug> is a spec in the current checkout's project, or <project>/<slug> from anywhere.",
		Run: runRev,
	},
	{
		Name:     "approve",
		Brief:    "approve a draft (the user's yes)",
		Synopsis: `spx approve <slug> "<one line>" [--cold-read <result>]`,
		Effect:   "Record the user's approval of a draft, set its stage to approved and commit it.",
		Rule:     "Run only after the user said yes; spx records the approval, it never decides one. The one line says what was approved; pass the cold read's result with --cold-read (default `not run`). Drafts only: an approved spec exits 3. A spec already in the store whose body has any finding that makes `new` and `edit` refuse (stored Log lines included) exits 2 with every finding listed and nothing changed; the fix must be directed by the user, so report it and do not repair the spec yourself. An unset git user.name exits 5.",
		Usage: "usage: spx approve <slug> \"<one line>\" [--cold-read <result>]\n" +
			"<slug> is a spec in the current checkout's project, or <project>/<slug> from anywhere.\n" +
			"<result> is one line and defaults to \"not run\".",
		Run: runApprove,
	},
	{
		Name:     "start",
		Brief:    "approved to started, on a branch",
		Synopsis: "spx start <slug> --branch <name>",
		Effect:   "Start an approved spec: set its status to in-progress, log the branch, set its stage to started and commit it.",
		Rule:     "Run when work on an approved spec begins, with the branch you work on. It first runs the sweep (a gh failure only warns), then needs the spec at stage approved and every `depends-on` in done/ (exit 3 otherwise). A spec already in the store whose body has any finding that makes `new` and `edit` refuse (stored Log lines included) exits 2 with every finding listed and nothing changed; the fix must be directed by the user, so report it and do not repair the spec yourself. It sets `status: in-progress`, logs the branch and sets its stage to started. Run from the project's main checkout or a worktree of it, it also records `<project>/.spx` when the project has no pin and is the current project. The repo gets no copy yet: `spx place` writes it.",
		Usage: "usage: spx start <slug> --branch <name>\n" +
			"<slug> is an approved spec in the current checkout's project, or <project>/<slug> from anywhere.\n" +
			"<name> is the work branch, one word.",
		Run: runStart,
	},
	{
		Name:     "send-back",
		Brief:    "return a spec to draft with questions",
		Synopsis: `spx send-back <slug> "<questions>"`,
		Effect:   "Clear a draft or approved spec's approval, log the open questions, set its stage to draft and commit it.",
		Rule:     "Use when a spec needs the user's answers before it can be approved. Pass the questions as one line. Started, done and dropped specs exit 3.",
		Usage: "usage: spx send-back <slug> \"<questions>\"\n" +
			"<slug> is a spec in the current checkout's project, or <project>/<slug> from anywhere.",
		Run: runTextCommand(ops.SendBack),
	},
	{
		Name:     "drop",
		Brief:    "drop a spec (the user's yes)",
		Synopsis: `spx drop <slug> "<why>"`,
		Effect:   "Log why a draft, approved or started spec is abandoned, move it to dropped/ and commit it.",
		Rule:     "Use when the user abandons a spec. Pass the reason as one line. Done and dropped specs exit 3.",
		Usage: "usage: spx drop <slug> \"<why>\"\n" +
			"<slug> is a spec in the current checkout's project, or <project>/<slug> from anywhere.",
		Run: runTextCommand(ops.Drop),
	},
	{
		Name:     "reopen",
		Brief:    "bring a dropped spec back to draft",
		Synopsis: `spx reopen <slug> "<why>"`,
		Effect:   "Clear a dropped spec's approval and progress status, log why it is reconsidered, move it back to <project>/<slug>.md with `stage: draft` and commit it.",
		Rule:     "Use when the user asks to reconsider a dropped spec. Pass the reason as one line. It is not an approval: the draft still needs the user's yes. Only dropped specs reopen; any other status exits 3.",
		Usage: "usage: spx reopen <slug> \"<why>\"\n" +
			"<slug> is a dropped spec in the current checkout's project, or <project>/<slug> from anywhere.",
		Run: runTextCommand(ops.Reopen),
	},
	{
		Name:     "status",
		Brief:    "set a started spec's progress",
		Synopsis: `spx status <slug> <in-progress|in-review|done> ["<note>"]`,
		Effect:   "Set a started spec's status and log it, then commit it.",
		Rule:     "Use any time while the spec is started, to say where the work is; run it from wherever the session is. Any other value, or a spec that is not started, exits 3; any value can follow any other. `status done` with unticked acceptance criteria still sets the status and lists them on stderr; tick them first with `spx check`, or leave one open with a Log note. `status done` on a spec with no acceptance criteria (an epic is exempt) exits 3 and changes nothing; add criteria with `spx amend` first.",
		Usage: "usage: spx status <slug> <in-progress|in-review|done> [\"<note>\"]\n" +
			"<slug> is a spec in the current checkout's project, or <project>/<slug> from anywhere.",
		Run: runStatus,
	},
	{
		Name:     "check",
		Brief:    "tick acceptance criteria by number",
		Synopsis: "spx check <slug> <n>... [--uncheck]",
		Effect:   "Tick (or with --uncheck, untick) acceptance criteria of a started spec by number and commit it.",
		Rule:     "Use as each acceptance criterion is met, while the spec is started; the numbers are 1-based positions in the top-level items under `## Acceptance criteria`. A number out of range exits 3 and changes nothing. Criteria already in the wanted state commit nothing.",
		Usage: "usage: spx check <slug> <n>... [--uncheck]\n" +
			"<slug> is a spec in the current checkout's project, or <project>/<slug> from anywhere.\n" +
			"<n> is the 1-based position of a criterion in the Acceptance criteria list.",
		Run: runCheck,
	},
	{
		Name:     "amend",
		Brief:    "change a started spec (the user's yes); take `spx rev` before reading, pass --base",
		Synopsis: `spx amend <slug> <file> "<reason>" [--base <rev>]`,
		Effect:   "Replace a started spec's content with <file>, log why, and commit it.",
		Rule:     "Run only after the user said yes to changing the Outcome, criteria, Design or Boundaries of a started spec; spx records the change, it never decides one. Edit a copy outside the store and pass it here with the reason as one line. Same file rules as `spx edit` (a body spx cannot read exits 2, listing every finding), including `--base <rev>` from `spx rev`; a spec that is not started exits 3.",
		Usage: "usage: spx amend <slug> <file> \"<reason>\" [--base <rev>]\n" +
			"<slug> is a spec in the current checkout's project, or <project>/<slug> from anywhere.\n" +
			"<file> is the spec's full new content; <reason> is one line.\n" +
			"<rev> is the revision `spx rev` printed before the spec was read.",
		Run: runAmend,
	},
}

// commandNames are the names in the command table, for handlers that can't refer to it.
var commandNames []string

func init() {
	commands = append(commands, epicCommands...)
	commands = append(commands, finishCommands...)
	commands = append(commands, skillsCommand)
	commands = append(commands, helpCommand) // helpCommand's handler reads the table
	for _, c := range commands {
		commandNames = append(commandNames, c.Name)
	}
}

func findCommand(name string) (command, bool) {
	i := slices.IndexFunc(commands, func(c command) bool { return c.Name == name })
	if i < 0 {
		return command{}, false
	}
	return commands[i], true
}

// commandList is the "commands:" section of the top-level help.
func commandList() string {
	var b strings.Builder
	b.WriteString("commands (spx <command> -h for details):\n")
	for _, c := range commands {
		fmt.Fprintf(&b, "  %s\n      %s\n", c.Synopsis, c.Effect)
	}
	b.WriteString("exit codes:")
	for _, c := range ops.ExitCodes {
		fmt.Fprintf(&b, "\n  %d  %s: %s", c.Code, c.Name, c.Meaning)
	}
	return b.String()
}

// runCommand runs c on args. -h prints the command's usage.
func runCommand(c command, args []string, e env) int {
	if len(args) == 1 && (args[0] == "-h" || args[0] == "--help") {
		fmt.Fprintln(e.stdout, c.Usage)
		return ops.CodeOK
	}
	return c.Run(c, args, e)
}

// report prints err on stderr and returns its exit code.
func report(e env, err error) int {
	fmt.Fprintf(e.stderr, "spx: %v\n", err)
	return ops.CodeOf(err)
}

func usageError(c command, e env) int {
	fmt.Fprintln(e.stderr, c.Usage)
	return ops.CodeUsage
}

// textArgError reports a text argument that is empty or spans lines, with the usage.
func textArgError(c command, e env, err error) int {
	fmt.Fprintf(e.stderr, "spx: %v\n", err)
	return usageError(c, e)
}

// storeView is the store as a command sees it.
type storeView struct {
	root     string
	all      []store.Spec // every listed spec and the done receipts
	projects []string
	scope    string // the current checkout's project, when the store has it
}

func openStore(e env) (storeView, error) {
	root, err := store.Root()
	if err != nil {
		return storeView{}, ops.NotFound(err)
	}
	if err := ensureFlatLayout(root, e.stderr); err != nil {
		return storeView{}, err
	}
	specs, err := store.Load(root)
	if err != nil {
		return storeView{}, ops.NotFound(err)
	}
	done, err := store.LoadDone(root)
	if err != nil {
		return storeView{}, ops.NotFound(err)
	}
	projects, err := store.Projects(root)
	if err != nil {
		return storeView{}, ops.NotFound(err)
	}
	v := storeView{root: root, all: slices.Concat(specs, done), projects: projects}
	v.scope = currentProject(root, projects, e.dir, e.stderr)
	return v, nil
}

// resolve opens the store and finds the spec named by arg.
func resolve(e env, arg string) (storeView, store.Spec, error) {
	v, err := openStore(e)
	if err != nil {
		return v, store.Spec{}, err
	}
	spec, err := ops.Resolve(v.all, arg, v.scope)
	return v, spec, err
}

// inputPath is path relative to the directory spx was run from.
func inputPath(e env, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(e.dir, path)
}

// warnUnresolved prints a warning for each depends-on or parent reference in data that
// matches no spec in the store.
func warnUnresolved(e env, v storeView, project string, data []byte) {
	for _, ref := range ops.Unresolved(v.all, project, data) {
		hint := ""
		if m := ops.Hint(v.all, ref); len(m) > 0 {
			hint = "; did you mean " + strings.Join(m, ", ") + "?"
		}
		fmt.Fprintf(e.stderr, "spx: warning: %s matches no spec in the store%s\n", ref, hint)
	}
}

// warnUnknownKeys prints a warning for each frontmatter key in data that spx does not know.
func warnUnknownKeys(e env, data []byte) {
	for _, u := range ops.UnknownKeys(data) {
		hint := ""
		if u.Hint != "" {
			hint = "; did you mean " + u.Hint + "?"
		}
		fmt.Fprintf(e.stderr, "spx: warning: frontmatter key %s is not one spx knows%s\n", u.Key, hint)
	}
}

// runTextCommand is the handler of a command that takes a slug and one line of text.
func runTextCommand(op func(root string, spec store.Spec, text string, now time.Time) error) func(command, []string, env) int {
	return func(c command, args []string, e env) int {
		if len(args) != 2 || args[0] == "" {
			return usageError(c, e)
		}
		if err := ops.CheckLogText(args[1]); err != nil {
			return textArgError(c, e, err)
		}
		v, spec, err := resolve(e, args[0])
		if err != nil {
			return report(e, err)
		}
		if err := op(v.root, spec, args[1], time.Now()); err != nil {
			return report(e, err)
		}
		return ops.CodeOK
	}
}

func runNew(c command, args []string, e env) int {
	if len(args) != 2 || args[0] == "" || args[1] == "" {
		return usageError(c, e)
	}
	project := args[0]
	v, err := openStore(e)
	if err != nil {
		return report(e, err)
	}
	if !slices.Contains(v.projects, project) {
		if slices.Contains(commandNames, project) || !ops.ValidProjectName(project) {
			fmt.Fprintf(e.stderr, "spx: no project %s, and it can't be created: a new project's name is "+
				"not empty, has no \"/\", doesn't start with \".\" and is not a command name\n", project)
			return ops.CodeUsage
		}
	}
	data, err := ops.ReadInput(inputPath(e, args[1]))
	if err != nil {
		return report(e, err)
	}
	checkout := currentCheckout(e.dir, v, project)
	slug, err := ops.NewRegistering(v.root, project, data, checkout)
	if err != nil {
		return report(e, err)
	}
	fmt.Fprintln(e.stdout, slug)
	warnUnresolved(e, v, project, data)
	warnUnknownKeys(e, data)
	return ops.CodeOK
}

// currentCheckout is the main checkout of the repo in dir when project is its current project,
// and empty otherwise: the only case in which new and start pin the project to it.
func currentCheckout(dir string, v storeView, project string) string {
	main, ok := mainCheckout(dir)
	if !ok {
		return ""
	}
	home, _ := os.UserHomeDir()
	if !ops.IsCurrentProject(v.root, v.projects, project, main, home) {
		return ""
	}
	return main
}

// baseFlag splits a --base <rev> flag off args. ok is false for a --base without a value, an empty
// value, a repeated flag or any other flag.
func baseFlag(args []string) (pos []string, base string, ok bool) {
	set := false
	for i := 0; i < len(args); i++ {
		a := args[i]
		val, isFlag := "", false
		switch {
		case a == "--base":
			if i+1 >= len(args) {
				return nil, "", false
			}
			i++
			val, isFlag = args[i], true
		case strings.HasPrefix(a, "--base="):
			val, isFlag = strings.TrimPrefix(a, "--base="), true
		}
		if !isFlag {
			pos = append(pos, a)
			continue
		}
		if set || val == "" {
			return nil, "", false
		}
		base, set = val, true
	}
	return pos, base, true
}

func runRev(c command, args []string, e env) int {
	if len(args) != 1 || args[0] == "" {
		return usageError(c, e)
	}
	_, spec, err := resolve(e, args[0])
	if err != nil {
		return report(e, err)
	}
	rev, err := ops.Rev(spec)
	if err != nil {
		return report(e, err)
	}
	fmt.Fprintln(e.stdout, rev)
	return ops.CodeOK
}

func runEdit(c command, args []string, e env) int {
	pos, base, ok := baseFlag(args)
	if !ok || len(pos) != 2 || pos[0] == "" || pos[1] == "" {
		return usageError(c, e)
	}
	v, spec, err := resolve(e, pos[0])
	if err != nil {
		return report(e, err)
	}
	data, err := ops.ReadInput(inputPath(e, pos[1]))
	if err != nil {
		return report(e, err)
	}
	res, err := ops.EditBase(v.root, spec, data, base)
	if err != nil {
		return report(e, err)
	}
	if res.Unchanged {
		fmt.Fprintf(e.stderr, "spx: no change to %s/%s; nothing committed\n", spec.Project, spec.Slug)
		return ops.CodeOK
	}
	if res.Demoted {
		fmt.Fprintln(e.stdout, "approval cleared; moved to draft")
	}
	warnUnresolved(e, v, spec.Project, data)
	warnUnknownKeys(e, data)
	return ops.CodeOK
}

func runApprove(c command, args []string, e env) int {
	var pos []string
	coldRead, coldReadSet := "not run", false
	for i := 0; i < len(args); i++ {
		switch a := args[i]; {
		case a == "--cold-read":
			if i+1 >= len(args) || coldReadSet {
				return usageError(c, e)
			}
			i++
			coldRead, coldReadSet = args[i], true
		case strings.HasPrefix(a, "--cold-read="):
			if coldReadSet {
				return usageError(c, e)
			}
			coldRead, coldReadSet = strings.TrimPrefix(a, "--cold-read="), true
		default:
			pos = append(pos, a)
		}
	}
	if len(pos) != 2 || pos[0] == "" {
		return usageError(c, e)
	}
	if err := ops.CheckLogText(pos[1]); err != nil {
		return textArgError(c, e, err)
	}
	if err := ops.CheckLogText(coldRead); err != nil {
		return textArgError(c, e, fmt.Errorf("cold read result: %v", err))
	}
	v, spec, err := resolve(e, pos[0])
	if err != nil {
		return report(e, err)
	}
	if err := ops.Approve(v.root, spec, pos[1], coldRead, time.Now()); err != nil {
		return report(e, err)
	}
	return ops.CodeOK
}

func runRepo(c command, args []string, e env) int {
	if len(args) > 0 && args[0] == "--set" {
		if len(args) != 3 || args[1] == "" || args[2] == "" {
			return usageError(c, e)
		}
		return runRepoSet(e, args[1], args[2])
	}
	if len(args) > 1 || (len(args) == 1 && (args[0] == "" || strings.HasPrefix(args[0], "-"))) {
		return usageError(c, e)
	}
	v, err := openStore(e)
	if err != nil {
		return report(e, err)
	}
	project := v.scope
	if len(args) == 1 {
		project = args[0]
	} else if project == "" {
		return usageError(c, e)
	}
	if !slices.Contains(v.projects, project) {
		return report(e, ops.NotFound(fmt.Errorf("repo not found for %s", project)))
	}
	home, _ := os.UserHomeDir()
	path, err := ops.Repo(v.root, project, home)
	if err != nil {
		return report(e, err)
	}
	fmt.Fprintln(e.stdout, path)
	return ops.CodeOK
}

func runRepoSet(e env, project, path string) int {
	v, err := openStore(e)
	if err != nil {
		return report(e, err)
	}
	if !slices.Contains(v.projects, project) {
		return report(e, ops.NotFound(fmt.Errorf("no project %s in the store", project)))
	}
	home, _ := os.UserHomeDir()
	path = ops.ExpandHome(path, home)
	if !filepath.IsAbs(path) {
		path = filepath.Join(e.dir, path)
	}
	path = filepath.Clean(path)
	if info, err := os.Stat(path); err != nil || !info.IsDir() {
		return report(e, ops.NotFound(fmt.Errorf("not a directory: %s", path)))
	}
	if err := ops.SetRepo(v.root, project, path); err != nil {
		return report(e, err)
	}
	return ops.CodeOK
}

func runStart(c command, args []string, e env) int {
	pos, flags, ok := splitFlags(args, "--branch")
	if !ok || len(pos) != 1 || pos[0] == "" || flags["--branch"] == "" {
		return usageError(c, e)
	}
	branch := flags["--branch"]
	if err := ops.CheckBranch(branch); err != nil {
		return textArgError(c, e, err)
	}
	// An unknown slug exits before the sweep, so it has no side effects.
	v, _, err := resolve(e, pos[0])
	if err != nil {
		return report(e, err)
	}
	// The sweep runs before the depends-on check so it sees specs whose pull requests just merged.
	if err := sweep(e, v, "", ops.SweepImplicit); err != nil {
		return report(e, err)
	}
	v, spec, err := resolve(e, pos[0])
	if err != nil {
		return report(e, err)
	}
	checkout := currentCheckout(e.dir, v, spec.Project)
	if err := ops.Start(v.root, v.all, spec, branch, checkout, time.Now()); err != nil {
		return report(e, err)
	}
	return ops.CodeOK
}
