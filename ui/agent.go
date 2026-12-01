package ui

import (
	"bufio"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// defaultAgent is the command a session runs when none is configured.
const defaultAgent = "claude --name {name} {prompt}"

// lookPath finds the configured program on PATH; a variable so tests need no real tool.
var lookPath = exec.LookPath

// agentSetting is the configured agent command: $SPX_AGENT, else the agent line of the config
// file, else defaultAgent. Environment variables and a leading ~/ in a word are expanded.
func agentSetting() string {
	v := strings.TrimSpace(os.Getenv("SPX_AGENT"))
	if v == "" {
		v = configValue("agent")
	}
	v = strings.TrimSpace(os.ExpandEnv(v))
	if v == "" {
		return defaultAgent
	}
	return v
}

// configPath is $XDG_CONFIG_HOME/spx/config, or ~/.config/spx/config when it is unset or empty.
func configPath() string {
	dir := os.Getenv("XDG_CONFIG_HOME")
	if dir == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return ""
		}
		dir = filepath.Join(home, ".config")
	}
	return filepath.Join(dir, "spx", "config")
}

// configValue is the value of key in the config file: `key = value` lines, blank lines and
// lines starting with # ignored. A missing or unreadable file, or an absent key, gives "".
func configValue(key string) string {
	path := configPath()
	if path == "" {
		return ""
	}
	f, err := os.Open(path)
	if err != nil {
		return ""
	}
	defer f.Close()
	value := ""
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, ok := strings.Cut(line, "=")
		if ok && strings.TrimSpace(k) == key {
			value = strings.TrimSpace(v)
		}
	}
	return value
}

// agentArgv splits setting on whitespace and replaces {name}, {prompt} and {dir} in each word,
// so a prompt with spaces stays one word. With no {prompt} in setting, the prompt is appended.
func agentArgv(setting, dir, name, prompt string) []string {
	words := strings.Fields(setting)
	hasPrompt := false
	r := strings.NewReplacer("{name}", name, "{prompt}", prompt, "{dir}", dir)
	home, _ := os.UserHomeDir()
	for i, w := range words {
		if strings.Contains(w, "{prompt}") {
			hasPrompt = true
		}
		if strings.HasPrefix(w, "~/") && home != "" {
			w = filepath.Join(home, w[2:])
		}
		words[i] = r.Replace(w)
	}
	if !hasPrompt {
		words = append(words, prompt)
	}
	return words
}

// agentProgram is the program of the configured command.
func agentProgram() string {
	w := strings.Fields(agentSetting())
	if len(w) == 0 {
		return "claude"
	}
	if strings.HasPrefix(w[0], "~/") {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(home, w[0][2:])
		}
	}
	return w[0]
}

// agentNotice is "" when the configured program is on PATH, else the notice saying it is not.
func agentNotice() string {
	p := agentProgram()
	if _, err := lookPath(p); err != nil {
		return "agent not found: " + p
	}
	return ""
}
