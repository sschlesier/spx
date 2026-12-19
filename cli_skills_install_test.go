package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"testing"
	"testing/fstest"
	"time"

	"gopkg.in/yaml.v3"
)

// stubSkills is an embedded set of two skills, a and b, with extra files added to it.
func stubSkills(extra map[string]string) fstest.MapFS {
	m := fstest.MapFS{}
	files := map[string]string{
		"skills/a/SKILL.md": "---\nname: a\ndescription: A.\n---\nold\n",
		"skills/b/SKILL.md": "---\nname: b\ndescription: B.\n---\n",
	}
	for name, data := range extra {
		files[name] = data
	}
	for name, data := range files {
		m[name] = &fstest.MapFile{Data: []byte(data)}
	}
	return m
}

func installStub(fsys fs.FS, target string, force bool) result {
	var stdout, stderr bytes.Buffer
	in := skillInstaller{fsys: fsys, target: target, version: "v", force: force, writeFile: os.WriteFile}
	code := in.run(env{stdout: &stdout, stderr: &stderr})
	return result{code: code, stdout: stdout.String(), stderr: stderr.String()}
}

// tree is every entry under dir, keyed by relative path: a file's content, a link's destination.
func tree(t *testing.T, dir string) map[string]string {
	t.Helper()
	got := map[string]string{}
	err := filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil || p == dir {
			return err
		}
		rel, _ := filepath.Rel(dir, p)
		switch {
		case d.IsDir():
			got[rel] = "dir"
		case d.Type()&fs.ModeSymlink != 0:
			got[rel], err = os.Readlink(p)
		default:
			var data []byte
			data, err = os.ReadFile(p)
			got[rel] = string(data)
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	return got
}

func writeFixture(t *testing.T, name, data string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(name), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(name, []byte(data), 0o644); err != nil {
		t.Fatal(err)
	}
}

func wantResult(t *testing.T, r result, code int, stdout string) {
	t.Helper()
	if r.code != code || r.stdout != stdout {
		t.Fatalf("code=%d stdout=%q stderr=%q; want %d %q", r.code, r.stdout, r.stderr, code, stdout)
	}
}

const shippedResults = "implement-spec\t%\npr-review\t%\nspec-review\t%\n"

func allShipped(word string) string { return strings.ReplaceAll(shippedResults, "%", word) }

func TestSkillsInstallThenAgainRewritesNothing(t *testing.T) {
	t.Setenv("AGENT_SPECS_DIR", filepath.Join(t.TempDir(), "nope"))
	t.Setenv("PATH", t.TempDir())
	target := filepath.Join(t.TempDir(), "new", "skills")
	old := syscall.Umask(0o077)
	defer syscall.Umask(old)
	r := runCLI(t, t.TempDir(), "skills", "install", "--target", target)
	wantResult(t, r, 0, allShipped("installed"))

	shipped, err := fs.Glob(shippedSkills, "skills/*/SKILL.md")
	if err != nil || len(shipped) != 3 {
		t.Fatal(shipped, err)
	}
	data, err := os.ReadFile(filepath.Join(target, "pr-review", skillRecordName))
	var record skillRecord
	if err != nil || json.Unmarshal(data, &record) != nil || record.Version != version {
		t.Errorf("record = %s, %v; want version %q", data, err, version)
	}
	past := time.Now().Add(-time.Hour).Truncate(time.Second)
	var files []string
	filepath.WalkDir(target, func(p string, d fs.DirEntry, err error) error {
		info, err := d.Info()
		if err != nil {
			t.Fatal(err)
		}
		want := fs.FileMode(0o644)
		if d.IsDir() || filepath.Base(filepath.Dir(p)) == "scripts" {
			want = 0o755
		}
		if p != target && p != filepath.Dir(target) && info.Mode().Perm() != want {
			t.Errorf("%s: mode %v, want %v", p, info.Mode().Perm(), want)
		}
		if !d.IsDir() {
			files = append(files, p)
			os.Chtimes(p, past, past)
		}
		return nil
	})

	r = runCLI(t, t.TempDir(), "skills", "install", "--target="+target)
	wantResult(t, r, 0, allShipped("unchanged"))
	for _, p := range files {
		if info, err := os.Stat(p); err != nil || !info.ModTime().Equal(past) {
			t.Errorf("%s was rewritten: %v", p, err)
		}
	}
}

func TestSkillsInstallPlaceholder(t *testing.T) {
	binary := "\x00{{skill_dir}}"
	fsys := stubSkills(map[string]string{
		"skills/a/doc.md": "{{skill_dir}}/x {{skill_dir}}",
		"skills/a/bin":    binary,
		"skills/a/plain":  "as is\r\n",
	})
	for _, target := range []string{t.TempDir(), t.TempDir()} {
		wantResult(t, installStub(fsys, target, false), 0, "a\tinstalled\nb\tinstalled\n")
		got := tree(t, target)
		dir := filepath.Join(target, "a")
		if want := dir + "/x " + dir; got["a/doc.md"] != want {
			t.Errorf("doc.md = %q, want %q", got["a/doc.md"], want)
		}
		if got["a/bin"] != binary || got["a/plain"] != "as is\r\n" {
			t.Errorf("copies differ: %q %q", got["a/bin"], got["a/plain"])
		}
		var record skillRecord
		if err := json.Unmarshal([]byte(got["a/.spx-skill"]), &record); err != nil {
			t.Fatal(err)
		}
		if record.Version != "v" || len(record.Files) != 4 || record.Files["doc.md"] != hashHex([]byte(got["a/doc.md"])) {
			t.Errorf("record = %+v", record)
		}
	}
}

// A skill directory copied or renamed to another target holds the old path, so it is upgraded.
func TestSkillsInstallIntoAMovedDirectoryUpgrades(t *testing.T) {
	fsys := stubSkills(map[string]string{"skills/a/doc.md": "{{skill_dir}}"})
	first, second := t.TempDir(), filepath.Join(t.TempDir(), "moved")
	wantResult(t, installStub(fsys, first, false), 0, "a\tinstalled\nb\tinstalled\n")
	if err := os.Rename(first, second); err != nil {
		t.Fatal(err)
	}
	wantResult(t, installStub(fsys, second, false), 0, "a\tupgraded\nb\tunchanged\n")
}

func TestShippedHookRunsTheInstalledScript(t *testing.T) {
	if _, err := exec.LookPath("python3"); err != nil {
		t.Skip("python3 not installed")
	}
	target := filepath.Join(t.TempDir(), "a $dir `with` \"odd\" 'names' \\ here")
	wantResult(t, runCLI(t, t.TempDir(), "skills", "install", "--target", target), 0, allShipped("installed"))
	data, err := os.ReadFile(filepath.Join(target, "pr-review", "SKILL.md"))
	if err != nil {
		t.Fatal(err)
	}
	var front struct {
		Hooks map[string][]struct {
			Hooks []struct {
				Command string `yaml:"command"`
			} `yaml:"hooks"`
		} `yaml:"hooks"`
	}
	_, rest, _ := bytes.Cut(data, []byte("---\n"))
	block, _, _ := bytes.Cut(rest, []byte("\n---\n"))
	if err := yaml.Unmarshal(block, &front); err != nil {
		t.Fatal(err)
	}
	command := front.Hooks["PostToolUse"][0].Hooks[0].Command
	script := filepath.Join(target, "pr-review", "scripts", "record-answers.py")
	if !strings.Contains(command, script) {
		t.Fatalf("command = %q, want it to run %s", command, script)
	}
	root := t.TempDir()
	cmd := exec.Command("sh", "-c", command)
	cmd.Env = append(os.Environ(), "AGENT_SPECS_DIR="+root)
	cmd.Stdin = strings.NewReader(`{"tool_input":{"questions":[{"header":"PR accept","question":"Q?","options":[{"label":"Yes"}]}],"answers":{"Q?":"Yes"}}}`)
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatal(err, string(out))
	}
	answers, err := os.ReadFile(filepath.Join(root, "pr-review-answers.jsonl"))
	if err != nil {
		t.Fatal("the hook recorded nothing:", err)
	}
	var line struct {
		Version string `json:"plugin_version"`
	}
	if err := json.Unmarshal(answers, &line); err != nil || line.Version != version {
		t.Errorf("answer = %s, %v; want version %q", answers, err, version)
	}
}

func TestShippedSkillsNameNoFixedHomePath(t *testing.T) {
	err := fs.WalkDir(shippedSkills, "skills", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(shippedSkills, p)
		for _, bad := range []string{"~/.claude", ".config/claude", ".agents", "/Users/"} {
			if bytes.Contains(data, []byte(bad)) {
				t.Errorf("%s names %s", p, bad)
			}
		}
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestSkillsInstallUsage(t *testing.T) {
	// Neither a variable nor a config file supplies the directory.
	home, dir := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("CLAUDE_CONFIG_DIR", home)
	for _, args := range [][]string{
		{}, {"--target"}, {"--target", ""}, {"--target="}, {"--force"},
		{"--target", "--force"}, {"--target", "x", "y"}, {"--target", "x", "--target", "y"},
		{"--target", "x", "--force", "--force"}, {"--target", "x", "--nope", "y"},
		{"--target", "--force", "x"}, {"--target=--force"}, {"--target", "x", "--force=1"},
	} {
		r := runCLI(t, dir, append([]string{"skills", "install"}, args...)...)
		if r.code != 2 || r.stdout != "" || r.stderr != skillsCommand.Usage+"\n" {
			t.Errorf("%q: code=%d stdout=%q stderr=%q", args, r.code, r.stdout, r.stderr)
		}
	}
	if got := len(tree(t, dir)) + len(tree(t, home)); got != 0 {
		t.Errorf("%d entries written", got)
	}
}

func TestSkillsInstallTargetPaths(t *testing.T) {
	home, dir := t.TempDir(), t.TempDir()
	t.Setenv("HOME", home)
	for arg, want := range map[string]string{
		"~/s":    filepath.Join(home, "s"),
		"~":      home,
		"rel/s":  filepath.Join(dir, "rel", "s"),
		"./here": filepath.Join(dir, "here"),
	} {
		r := runCLI(t, dir, "skills", "install", "--target", arg, "--force")
		if r.code != 0 {
			t.Fatalf("%s: code=%d stderr=%q", arg, r.code, r.stderr)
		}
		data, err := os.ReadFile(filepath.Join(want, "pr-review", "SKILL.md"))
		if err != nil || !strings.Contains(string(data), filepath.Join(want, "pr-review")+"/scripts/") {
			t.Errorf("%s: not installed at %s: %v", arg, want, err)
		}
	}
}

func TestSkillsInstallUnwritableTargetExits5(t *testing.T) {
	file := filepath.Join(t.TempDir(), "file")
	writeFixture(t, file, "x")
	r := runCLI(t, t.TempDir(), "skills", "install", "--target", file)
	if r.code != 5 || r.stdout != "" || r.stderr == "" {
		t.Errorf("code=%d stdout=%q stderr=%q", r.code, r.stdout, r.stderr)
	}
}

func TestSkillsInstallUpgradeReplacesTheWholeSkill(t *testing.T) {
	target := t.TempDir()
	older := stubSkills(map[string]string{"skills/a/gone/old.md": "old"})
	wantResult(t, installStub(older, target, false), 0, "a\tinstalled\nb\tinstalled\n")
	newer := stubSkills(map[string]string{"skills/a/SKILL.md": "---\nname: a\ndescription: A.\n---\nnew\n"})
	wantResult(t, installStub(newer, target, false), 0, "a\tupgraded\nb\tunchanged\n")
	got := tree(t, target)
	if !strings.HasSuffix(got["a/SKILL.md"], "new\n") || got["a/gone"] != "" || got["a/gone/old.md"] != "" || len(got) != 6 {
		t.Errorf("after upgrade: %v", got)
	}
}

func TestSkillsInstallRefusals(t *testing.T) {
	older := stubSkills(map[string]string{"skills/a/more.md": "more"})
	newer := stubSkills(map[string]string{"skills/a/more.md": "newer", "skills/b/added.md": "added"})
	elsewhere := t.TempDir()
	writeFixture(t, filepath.Join(elsewhere, "SKILL.md"), "mine")

	for name, change := range map[string]func(dir string) error{
		"modified": func(dir string) error { return os.WriteFile(filepath.Join(dir, "more.md"), []byte("mine"), 0o644) },
		"extra":    func(dir string) error { return os.WriteFile(filepath.Join(dir, "mine.md"), []byte("mine"), 0o644) },
		"removed":  func(dir string) error { return os.Remove(filepath.Join(dir, "more.md")) },
		"file made a link": func(dir string) error {
			p := filepath.Join(dir, "more.md")
			return errors.Join(os.Remove(p), os.Symlink(filepath.Join(elsewhere, "SKILL.md"), p))
		},
		"foreign":    func(dir string) error { return os.Remove(filepath.Join(dir, ".spx-skill")) },
		"bad record": func(dir string) error { return os.WriteFile(filepath.Join(dir, ".spx-skill"), []byte("?"), 0o644) },
		"a file": func(dir string) error {
			return errors.Join(os.RemoveAll(dir), os.WriteFile(dir, []byte("mine"), 0o644))
		},
		"symlink": func(dir string) error { return errors.Join(os.RemoveAll(dir), os.Symlink(elsewhere, dir)) },
	} {
		t.Run(name, func(t *testing.T) {
			target := t.TempDir()
			wantResult(t, installStub(older, target, false), 0, "a\tinstalled\nb\tinstalled\n")
			if err := change(filepath.Join(target, "a")); err != nil {
				t.Fatal(err)
			}
			before := tree(t, target)

			r := installStub(newer, target, false)
			wantResult(t, r, 3, "a\trefused\nb\tupgraded\n")
			if !strings.Contains(r.stderr, filepath.Join(target, "a")+": ") {
				t.Errorf("stderr = %q", r.stderr)
			}
			after := tree(t, target)
			for p, was := range before {
				if (p == "a" || strings.HasPrefix(p, "a/")) && after[p] != was {
					t.Errorf("refused skill changed at %s", p)
				}
			}

			wantResult(t, installStub(newer, target, true), 0, "a\tupgraded\nb\tunchanged\n")
			got := tree(t, target)
			if got["a"] != "dir" || got["a/more.md"] != "newer" || got["a/mine.md"] != "" {
				t.Errorf("after --force: %v", got)
			}
			if link := tree(t, elsewhere); len(link) != 1 || link["SKILL.md"] != "mine" {
				t.Errorf("--force changed what a symlink pointed to: %v", link)
			}
		})
	}
}

func TestSkillsInstallFailedCopyKeepsThePreviousVersion(t *testing.T) {
	target := t.TempDir()
	wantResult(t, installStub(stubSkills(nil), target, false), 0, "a\tinstalled\nb\tinstalled\n")
	before := tree(t, target)

	var stdout, stderr bytes.Buffer
	written := 0
	in := skillInstaller{
		fsys:   stubSkills(map[string]string{"skills/a/z.md": "z"}),
		target: target,
		writeFile: func(name string, data []byte, perm os.FileMode) error {
			if written++; written == 3 {
				return errors.New("disk full")
			}
			return os.WriteFile(name, data, perm)
		},
	}
	if code := in.run(env{stdout: &stdout, stderr: &stderr}); code != 5 || !strings.Contains(stderr.String(), "disk full") {
		t.Fatalf("code=%d stderr=%q", code, stderr.String())
	}
	after := tree(t, target)
	if len(after) != len(before) {
		t.Errorf("entries: %v, want %v", after, before)
	}
	for p, was := range before {
		if after[p] != was {
			t.Errorf("%s changed", p)
		}
	}
}

func TestSkillsInstallCommandRefusesAnEditedSkillWithoutForce(t *testing.T) {
	target := t.TempDir()
	install := func(extra ...string) result {
		return runCLI(t, t.TempDir(), append([]string{"skills", "install", "--target", target}, extra...)...)
	}
	wantResult(t, install(), 0, allShipped("installed"))
	edited := filepath.Join(target, "spec-review", "SKILL.md")
	writeFixture(t, edited, "mine")

	// The shipped version has not changed since the install.
	wantResult(t, install(), 3, "implement-spec\tunchanged\npr-review\tunchanged\nspec-review\trefused\n")
	if data, err := os.ReadFile(edited); err != nil || string(data) != "mine" {
		t.Errorf("edited file = %q, %v", data, err)
	}
	wantResult(t, install("--force"), 0, "implement-spec\tunchanged\npr-review\tunchanged\nspec-review\tupgraded\n")
}

func TestSkillsInstallRefusesWhatOnlyLooksInstalled(t *testing.T) {
	for name, change := range map[string]func(skill, elsewhere string) error{
		"record is a symlink": func(skill, elsewhere string) error {
			record, moved := filepath.Join(skill, skillRecordName), filepath.Join(elsewhere, "record")
			return errors.Join(os.Rename(record, moved), os.Symlink(moved, record))
		},
		"file is a link to the same content": func(skill, elsewhere string) error {
			file, moved := filepath.Join(skill, "SKILL.md"), filepath.Join(elsewhere, "SKILL.md")
			return errors.Join(os.Rename(file, moved), os.Symlink(moved, file))
		},
		"empty record": func(skill, _ string) error {
			return errors.Join(os.Remove(filepath.Join(skill, "SKILL.md")),
				os.WriteFile(filepath.Join(skill, skillRecordName), []byte("{}"), 0o644))
		},
	} {
		t.Run(name, func(t *testing.T) {
			target := t.TempDir()
			wantResult(t, installStub(stubSkills(nil), target, false), 0, "a\tinstalled\nb\tinstalled\n")
			if err := change(filepath.Join(target, "a"), t.TempDir()); err != nil {
				t.Fatal(err)
			}
			wantResult(t, installStub(stubSkills(nil), target, false), 3, "a\trefused\nb\tunchanged\n")
		})
	}
}

func TestSkillsInstallCopiesNonUTF8AsIs(t *testing.T) {
	data := "\xff{{skill_dir}}"
	target := t.TempDir()
	wantResult(t, installStub(stubSkills(map[string]string{"skills/a/latin1": data}), target, false), 0, "a\tinstalled\nb\tinstalled\n")
	if got := tree(t, target)["a/latin1"]; got != data {
		t.Errorf("latin1 = %q", got)
	}
}

func TestSkillsInstallRefusesAnUnreadableSkill(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root reads every file")
	}
	for _, name := range []string{"SKILL.md", skillRecordName} {
		target := t.TempDir()
		wantResult(t, installStub(stubSkills(nil), target, false), 0, "a\tinstalled\nb\tinstalled\n")
		if err := os.Chmod(filepath.Join(target, "a", name), 0); err != nil {
			t.Fatal(err)
		}
		newer := stubSkills(map[string]string{"skills/b/added.md": "added"})
		r := installStub(newer, target, false)
		wantResult(t, r, 3, "a\trefused\nb\tupgraded\n")
		if !strings.Contains(r.stderr, "can't be read: ") {
			t.Errorf("%s: stderr = %q", name, r.stderr)
		}
		wantResult(t, installStub(newer, target, true), 0, "a\tupgraded\nb\tunchanged\n")
		if got := tree(t, target); !strings.HasSuffix(got["a/SKILL.md"], "old\n") {
			t.Errorf("%s: after --force: %v", name, got)
		}
	}
}

func TestSkillsInstallRejectsATargetWithALineBreak(t *testing.T) {
	for _, brk := range []string{"\n", "\r"} {
		dir := t.TempDir()
		r := runCLI(t, dir, "skills", "install", "--target", "a"+brk+"b")
		if r.code != 2 || r.stdout != "" || !strings.Contains(r.stderr, "line break") {
			t.Errorf("%q: code=%d stdout=%q stderr=%q", brk, r.code, r.stdout, r.stderr)
		}
		if got := tree(t, dir); len(got) != 0 {
			t.Errorf("%q wrote %v", brk, got)
		}
	}
}
