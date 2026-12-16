package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"

	"spx/ops"
)

// stdin is where the migration prompt reads its answer, and stdinIsTerminal says whether that is a
// person at a terminal; tests replace both.
var (
	stdin           io.Reader = os.Stdin
	stdinIsTerminal           = func() bool {
		info, err := os.Stdin.Stat()
		if err != nil || info.Mode()&os.ModeCharDevice == 0 {
			return false
		}
		null, err := os.Stat(os.DevNull)
		return err != nil || !os.SameFile(info, null)
	}
)

const migrateAdvice = "to keep using the old layout, install the last 2.x release of spx"

// ensureFlatLayout makes sure the store at root has the flat layout before a command reads it. A
// store with specs in draft/, approved/ or started/ folders is migrated once the user confirms at
// the prompt; without a terminal, or when the user declines, nothing changes and the error is exit
// code 6. The prompt and messages go to stderr.
func ensureFlatLayout(root string, stderr io.Writer) error {
	m, err := ops.PlanMigration(root)
	if err != nil || m == nil {
		return err
	}
	summary := fmt.Sprintf("the store at %s uses the old layout (draft/, approved/ and started/ folders in each project). "+
		"%d %s in %d %s would move to <project>/<slug>.md with a stage: field, in one commit",
		root, m.Specs, plural(m.Specs, "spec", "specs"), m.Projects, plural(m.Projects, "project", "projects"))
	if !stdinIsTerminal() {
		return migrationError("%s. Nothing was changed: this run has no terminal, so the migration cannot be confirmed (an agent cannot confirm it). "+
			"Ask the user to run any spx command in a terminal and confirm the migration; %s", summary, migrateAdvice)
	}
	fmt.Fprintf(stderr, "spx: %s.\nA spx older than 3.0 cannot read the migrated store.\nMigrate now? [y/N] ", summary)
	answer, _ := bufio.NewReader(stdin).ReadString('\n')
	if a := strings.ToLower(strings.TrimSpace(answer)); a != "y" && a != "yes" {
		fmt.Fprintln(stderr)
		return migrationError("the store needs migrating to the flat layout and was not changed; %s", migrateAdvice)
	}
	if err := ops.Migrate(root, m); err != nil {
		return err
	}
	fmt.Fprintf(stderr, "spx: migrated %d %s\n", m.Specs, plural(m.Specs, "spec", "specs"))
	return nil
}

func plural(n int, one, many string) string {
	if n == 1 {
		return one
	}
	return many
}

func migrationError(format string, args ...any) error {
	return &ops.Error{Code: ops.CodeMigration, Msg: fmt.Sprintf(format, args...)}
}
