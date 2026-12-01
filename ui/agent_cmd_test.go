package ui

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestMain keeps the developer's own agent setting, config file and PATH out of the tests.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "spx-ui-test-")
	if err != nil {
		panic(err)
	}
	os.Setenv("XDG_CONFIG_HOME", dir)
	os.Unsetenv("SPX_AGENT")
	lookPath = func(string) (string, error) { return "/bin/agent", nil }
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// agentConfig points the config file at a fresh directory holding text, or at none when text is "".
func agentConfig(t *testing.T, text string) {
	t.Helper()
	dir := t.TempDir()
	t.Setenv("XDG_CONFIG_HOME", dir)
	if text == "" {
		return
	}
	if err := os.MkdirAll(filepath.Join(dir, "spx"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "spx", "config"), []byte(text), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestAgentSettingPrecedence(t *testing.T) {
	cases := []struct {
		name, env, file, want string
	}{
		{"nothing", "", "", defaultAgent},
		{"blank env and file", "  ", "agent =\n", defaultAgent},
		{"file", "", "agent = codex\n", "codex"},
		{"env over file", "claude --x", "agent = codex\n", "claude --x"},
		{"blank env falls to file", " ", "agent = codex\n", "codex"},
		{"comments, blanks, unknown keys", "", "# agent = no\n\nother = 1\n  agent  =  agent --workspace {dir}  \n", "agent --workspace {dir}"},
		{"a line without =", "", "agent codex\n", defaultAgent},
	}
	for _, c := range cases {
		agentConfig(t, c.file)
		t.Setenv("SPX_AGENT", c.env)
		if got := agentSetting(); got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestConfigPathFollowsXDG(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "/xdg")
	if got := configPath(); got != "/xdg/spx/config" {
		t.Errorf("with XDG_CONFIG_HOME: %q", got)
	}
	t.Setenv("XDG_CONFIG_HOME", "")
	t.Setenv("HOME", "/home/me")
	if got := configPath(); got != "/home/me/.config/spx/config" {
		t.Errorf("without XDG_CONFIG_HOME: %q", got)
	}
}

func TestAgentSettingExpandsEnvironmentVariables(t *testing.T) {
	agentConfig(t, "")
	t.Setenv("PLUGINS", "/plugins")
	t.Setenv("SPX_AGENT", "claude --plugin-dir $PLUGINS/a --add-dir ${PLUGINS}/b --name {name}")
	want := "claude --plugin-dir /plugins/a --add-dir /plugins/b --name {name}"
	if got := agentSetting(); got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}

func TestAgentArgv(t *testing.T) {
	t.Setenv("HOME", "/home/me")
	cases := []struct {
		name, setting string
		want          string
	}{
		{"default", defaultAgent, "claude|--name|p/s|do it now"},
		{"alias-like", "claude --plugin-dir /x --name {name}", "claude|--plugin-dir|/x|--name|p/s|do it now"},
		{"prompt appended", "codex", "codex|do it now"},
		{"prompt in the middle", "tool -p {prompt} --name={name}", "tool|-p|do it now|--name=p/s"},
		{"prompt inside a word", "tool --prompt={prompt}", "tool|--prompt=do it now"},
		{"dir", "agent --workspace {dir}", "agent|--workspace|/r|do it now"},
		{"tilde", "claude --plugin-dir ~/plug", "claude|--plugin-dir|/home/me/plug|do it now"},
	}
	for _, c := range cases {
		got := strings.Join(agentArgv(c.setting, "/r", "p/s", "do it now"), "|")
		if got != c.want {
			t.Errorf("%s: got %q, want %q", c.name, got, c.want)
		}
	}
}

func TestAgentArgvKeepsAPromptWithSpacesAndPlaceholdersAsOneWord(t *testing.T) {
	prompt := "mind {name} and {dir}  here"
	got := agentArgv("codex {prompt}", "/r", "p/s", prompt)
	if len(got) != 2 || got[1] != prompt {
		t.Errorf("got %q, want the prompt untouched as one word", got)
	}
}

func TestClaudeExecRunsTheConfiguredCommandInTheDir(t *testing.T) {
	agentConfig(t, "")
	t.Setenv("SPX_AGENT", "agent --workspace {dir}")
	c := claudeExec("/r", "p/s", "do it")
	if got := strings.Join(c.Args, "|"); got != "agent|--workspace|/r|do it" || c.Dir != "/r" {
		t.Errorf("args %q dir %q", got, c.Dir)
	}
}

func TestReviewExecUsesTheConfiguredCommand(t *testing.T) {
	agentConfig(t, "agent = codex --cd {dir}\n")
	sc := &scratch{spec: oneSpec("draft", "")[0], base: "/b", edit: "/e"}
	c := reviewExec("/repo", sc)
	if len(c.Args) != 4 || c.Args[0] != "codex" || c.Args[2] != "/repo" || c.Args[3] != reviewPrompt(sc.spec, sc) || c.Dir != "/repo" {
		t.Errorf("args %q dir %q", c.Args, c.Dir)
	}
}

func TestAgentNoticeNamesAMissingProgram(t *testing.T) {
	agentConfig(t, "")
	old := lookPath
	t.Cleanup(func() { lookPath = old })
	lookPath = func(p string) (string, error) {
		if p == "present" {
			return "/bin/present", nil
		}
		return "", errors.New("not found")
	}
	t.Setenv("SPX_AGENT", "present --x")
	if got := agentNotice(); got != "" {
		t.Errorf("present program: %q", got)
	}
	t.Setenv("SPX_AGENT", "nope --x")
	if got := agentNotice(); got != "agent not found: nope" {
		t.Errorf("missing program: %q", got)
	}
	t.Setenv("SPX_AGENT", "")
	if got := agentNotice(); got != "agent not found: claude" {
		t.Errorf("default program: %q", got)
	}
}

func TestSessionKeysShowTheNotFoundNoticeAndStartNothing(t *testing.T) {
	agentConfig(t, "")
	t.Setenv("SPX_AGENT", "nope --x")
	old := lookPath
	t.Cleanup(func() { lookPath = old })
	lookPath = func(string) (string, error) { return "", errors.New("not found") }

	for _, key := range []string{"c", "C"} {
		e := newClaudeEnv(t)
		m := e.model(t, oneSpec("draft", ""))
		next, cmd := m.Update(keys[key])
		if want := "agent not found: nope"; next.(Model).notice != want || !isNotice(cmd) {
			t.Errorf("%s: notice %q, want %q and no session", key, next.(Model).notice, want)
		}
	}

	e := newClaudeEnv(t)
	m := e.model(t, oneSpec("draft", ""))
	next, _ := m.promptEdited(promptEditedMsg{dir: t.TempDir(), path: writeTemp(t, "go"), sessionDir: e.repo, name: "p/s"})
	if want := "agent not found: nope"; next.(Model).notice != want {
		t.Errorf("after the editor: notice %q, want %q and no session", next.(Model).notice, want)
	}
}

func TestReviewWithClaudeShowsTheNotFoundNoticeAndStartsNothing(t *testing.T) {
	agentConfig(t, "")
	t.Setenv("SPX_AGENT", "nope --x")
	old := lookPath
	t.Cleanup(func() { lookPath = old })
	lookPath = func(string) (string, error) { return "", errors.New("not found") }

	e := newClaudeEnv(t)
	m := e.model(t, oneSpec("draft", ""))
	m.sc = &scratch{spec: m.specs[0]}
	next, cmd := m.reviewWithClaude()
	got := next.(Model)
	if want := "agent not found: nope"; got.notice != want || !isNotice(cmd) || got.sc != nil {
		t.Errorf("notice %q, scratch %v; want %q and no session", got.notice, got.sc, want)
	}
}

func TestAgentProgramExpandsATildeProgram(t *testing.T) {
	agentConfig(t, "")
	t.Setenv("HOME", "/home/me")
	t.Setenv("SPX_AGENT", "~/bin/agent --x")
	if got := agentProgram(); got != "/home/me/bin/agent" {
		t.Errorf("got %q", got)
	}
}

func TestClaudeDoneNamesTheConfiguredProgramInTheFailureNotice(t *testing.T) {
	agentConfig(t, "")
	t.Setenv("SPX_AGENT", "codex")
	m := start(t, draftSpecs(1), 120, 20)
	next, _ := m.Update(claudeDoneMsg{errors.New("boom")})
	if want := "codex failed: boom"; next.(Model).notice != want {
		t.Errorf("notice %q, want %q", next.(Model).notice, want)
	}
	exit := exec.Command("false").Run()
	next, _ = m.Update(claudeDoneMsg{exit})
	if next.(Model).notice != "" {
		t.Errorf("a non-zero exit: notice %q", next.(Model).notice)
	}
}

func writeTemp(t *testing.T, text string) string {
	t.Helper()
	p := filepath.Join(t.TempDir(), "prompt.md")
	if err := os.WriteFile(p, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	return p
}
