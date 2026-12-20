// Package ops holds the commands that write to the spec store: exit codes, spec resolution,
// line-level edits and the single-commit machinery they share. store/ stays read-only.
package ops

import "fmt"

// Exit codes, the same for every command.
const (
	CodeOK          = 0
	CodeNotFound    = 1
	CodeUsage       = 2
	CodeWrongStatus = 3
	CodeConflict    = 4
	CodeTool        = 5
	CodeMigration   = 6
)

// ExitCode describes one exit code.
type ExitCode struct {
	Code    int
	Name    string
	Meaning string
	Brief   string // what to do on this code, for `spx help --brief`
}

// ExitCodes lists every exit code once. The CLI maps errors with it and the agent guide renders it.
var ExitCodes = []ExitCode{
	{CodeOK, "success", "the command did what it says", "carry on"},
	{CodeNotFound, "not found", "the store, project, slug, or an input file given to a command does not exist", "check the slug or path with the user"},
	{CodeUsage, "usage error", "the arguments are wrong; the command's usage is printed", "fix the arguments and rerun"},
	{CodeWrongStatus, "wrong status", "the transition isn't allowed from the spec's current status, a precondition on the spec fails, or `skills install` or `uninstall` refused a skill, or `skills status` found one not current", "report it; the status or the skill's files don't allow the step"},
	{CodeConflict, "store conflict", "the store isn't a git repo, isn't on main, has a .git/index.lock, a touched path has an uncommitted change, or a --base is not the spec's current revision", "stale --base: rerun `spx rev`, reread, redo; else report"},
	{CodeTool, "tool failure", "git is missing, fails for another reason, or lacks configuration a command needs (such as user.name), or a file operation fails, such as on the `--target` of a `skills` command", "report it; git or the file system needs fixing first"},
	{CodeMigration, "migration required", "the store uses the old layout (draft/, approved/ and started/ folders) and the user has not confirmed migrating it, or spx cannot ask because stdin is not a terminal", "tell the user to run any spx command in a terminal and confirm the migration, or to install the last 2.x release of spx to keep the old layout; do not retry"},
}

// Error is a failure that carries the exit code the CLI reports.
type Error struct {
	Code int
	Msg  string
}

func (e *Error) Error() string { return e.Msg }

func fail(code int, format string, args ...any) *Error {
	return &Error{Code: code, Msg: fmt.Sprintf(format, args...)}
}

// CodeOf is the exit code for err: its own for an *Error, tool failure otherwise.
func CodeOf(err error) int {
	if err == nil {
		return CodeOK
	}
	if e, ok := err.(*Error); ok {
		for _, c := range ExitCodes {
			if c.Code == e.Code {
				return c.Code
			}
		}
	}
	return CodeTool
}

// NotFound wraps err as a not-found failure.
func NotFound(err error) error { return fail(CodeNotFound, "%v", err) }
