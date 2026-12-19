package main

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
)

func TestShippedSkillsMatchTheSourceTree(t *testing.T) {
	read := func(fsys fs.FS) map[string][]byte {
		files := map[string][]byte{}
		err := fs.WalkDir(fsys, "skills", func(path string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			files[path], err = fs.ReadFile(fsys, path)
			return err
		})
		if err != nil {
			t.Fatal(err)
		}
		return files
	}
	disk, shipped := read(os.DirFS(".")), read(shippedSkills)
	if len(disk) != len(shipped) {
		t.Errorf("%d files under skills/, %d embedded", len(disk), len(shipped))
	}
	for path, want := range disk {
		if got, ok := shipped[path]; !ok || !bytes.Equal(got, want) {
			t.Errorf("%s: embedded=%v, bytes differ or missing", path, ok)
		}
	}
}

func TestShippedSkillsHaveValidFrontmatter(t *testing.T) {
	skills, err := readSkills(shippedSkills)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, s := range skills {
		names = append(names, s.Name)
	}
	for _, want := range []string{"implement-spec", "pr-review", "spec-review"} {
		if !slices.Contains(names, want) {
			t.Errorf("shipped skills %v lack %s", names, want)
		}
	}
}

func TestReadSkills(t *testing.T) {
	file := func(data string) *fstest.MapFile { return &fstest.MapFile{Data: []byte(data)} }
	good := fstest.MapFS{
		"skills/b/SKILL.md": file("---\nname: b\ndescription: |\n  Two\n  lines.\n---\nbody\n"),
		"skills/a/SKILL.md": file("---\nname: a\ndescription: First.\n---\n"),
		"skills/a/more.md":  file("more"),
		"skills/README.md":  file("not a skill"),
	}
	got, err := readSkills(good)
	want := []skill{{"a", "First."}, {"b", "Two lines."}}
	if err != nil || !slices.Equal(got, want) {
		t.Errorf("good tree: %v, %v; want %v", got, err, want)
	}

	for name, c := range map[string]struct {
		path, data, err string
	}{
		"missing SKILL.md":    {"skills/x/other.md", "text", "SKILL.md"},
		"no frontmatter":      {"skills/x/SKILL.md", "name: x\n", "no frontmatter"},
		"unclosed fence":      {"skills/x/SKILL.md", "---\nname: x\ndescription: D.\n", "no frontmatter"},
		"no opening fence":    {"skills/x/SKILL.md", "name: x\ndescription: D.\n---\n", "no frontmatter"},
		"missing name":        {"skills/x/SKILL.md", "---\ndescription: D.\n---\n", "no name:"},
		"missing description": {"skills/x/SKILL.md", "---\nname: x\n---\n", "no description:"},
		"malformed YAML":      {"skills/x/SKILL.md", "---\nname: x\ndescription: D.\ndescription: E.\n---\n", "SKILL.md frontmatter:"},
		"other name":          {"skills/x/SKILL.md", "---\nname: y\ndescription: D.\n---\n", `named "y"`},
	} {
		_, err := readSkills(fstest.MapFS{c.path: file(c.data)})
		if err == nil || !strings.Contains(err.Error(), "skills/x: ") || !strings.Contains(err.Error(), c.err) {
			t.Errorf("%s: err = %v", name, err)
		}
	}
}

func TestSkillsListNeedsNoStoreAndStartsNoProcess(t *testing.T) {
	t.Setenv("AGENT_SPECS_DIR", filepath.Join(t.TempDir(), "nope"))
	bin := t.TempDir()
	marker := filepath.Join(bin, "ran")
	for _, name := range []string{"git", "gh"} {
		script := "#!/bin/sh\n: > '" + marker + "'\n"
		if err := os.WriteFile(filepath.Join(bin, name), []byte(script), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	t.Setenv("PATH", bin)

	r := runCLI(t, t.TempDir(), "skills", "list")
	if r.code != 0 || r.stderr != "" || r.model != nil {
		t.Fatalf("code=%d stderr=%q", r.code, r.stderr)
	}
	skills, err := readSkills(shippedSkills)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(r.stdout, "\n"); got != len(skills) {
		t.Errorf("%d lines for %d shipped skills: %q", got, len(skills), r.stdout)
	}
	rest := "\n" + r.stdout
	for _, prefix := range []string{"implement-spec  Implement an approved spec ", "pr-review  Review a spec'd change ", "spec-review  Refine a ticket "} {
		_, after, found := strings.Cut(rest, "\n"+prefix)
		if !found {
			t.Fatalf("stdout = %q, want a line starting %q after the ones before it", r.stdout, prefix)
		}
		rest = after
	}
	if _, err := os.Stat(marker); err == nil {
		t.Error("spx skills list started git or gh")
	}
}

func TestSkillsUsage(t *testing.T) {
	for _, args := range [][]string{{"skills"}, {"skills", "nope"}, {"skills", "list", "x"}} {
		r := runCLI(t, t.TempDir(), args...)
		if r.code != 2 || r.stdout != "" || r.stderr != skillsCommand.Usage+"\n" {
			t.Errorf("%q: code=%d stdout=%q stderr=%q", args, r.code, r.stdout, r.stderr)
		}
	}
	r := runCLI(t, t.TempDir(), "skills", "-h")
	if r.code != 0 || r.stdout != skillsCommand.Usage+"\n" {
		t.Errorf("-h: code=%d stdout=%q", r.code, r.stdout)
	}
}
