package main

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"strings"

	"gopkg.in/yaml.v3"

	"spx/ops"
)

// shippedSkills holds the files under skills/, leaving out those starting with . or _.
//
//go:embed skills
var shippedSkills embed.FS

var skillsCommand = command{
	Name:     "skills",
	Brief:    "list, install, status or uninstall the agent skills this spx ships",
	Synopsis: "spx skills list | spx skills install --target <dir> [--force] | spx skills status --target <dir> | spx skills uninstall --target <dir> [--force]",
	Effect:   "Print the agent skills this version of spx ships, or copy them into, check them in or remove them from a skill directory.",
	Rule:     "Use to see which skills match this spx, and to check the installed ones. `list` prints one line per skill, sorted by name. `install --target <dir>` copies every shipped skill into `<dir>/<name>/` and prints each as installed, upgraded, unchanged or refused; run it again after upgrading spx. `status --target <dir>` prints each as current, outdated (installed by an spx that shipped other content), modified, foreign (not installed by spx, a symlink, or with an install record that can't be read) or missing, and exits 3 unless all are current. `uninstall --target <dir>` removes each shipped skill and prints it as removed, missing or refused, leaving everything else in `<dir>`. There is no default directory: pass the one your agent reads. `install` and `uninstall` refuse a skill changed since it was installed, not installed by spx, unreadable, or a symlink: it is left alone, the others are still done, and they exit 3; `--force` replaces or removes it, so pass that only after the user said yes. `status` and `uninstall` report a skill they can't check or remove, do the others and exit 5; `uninstall` also exits 5 when files of a removed skill are left behind. A symlink to the directory skills were installed into counts as that directory. None of these reads the store.",
	Usage: "usage: spx skills list\n" +
		"       spx skills install --target <dir> [--force]\n" +
		"       spx skills status --target <dir>\n" +
		"       spx skills uninstall --target <dir> [--force]\n" +
		"list prints one line per shipped skill: its name, a tab, then its description.\n" +
		"install copies every shipped skill into <dir>/<name>/, creating <dir>, and prints each name,\n" +
		"a tab, then installed, upgraded, unchanged or refused.\n" +
		"status prints each name, a tab, then current, outdated, modified, foreign or missing,\n" +
		"and exits 3 unless every skill is current.\n" +
		"uninstall removes each shipped skill's directory and prints each name, a tab, then removed,\n" +
		"missing or refused.\n" +
		"status and uninstall report a skill they can't check or remove, do the others and exit 5.\n" +
		"--force replaces or removes a skill that was changed, can't be read, was not installed by spx,\n" +
		"or is a symlink.",
	Run: runSkills,
}

func runSkills(c command, args []string, e env) int {
	if len(args) > 0 && args[0] == "install" {
		return runSkillsInstall(c, args[1:], e)
	}
	if len(args) > 0 && args[0] == "status" {
		return runSkillsStatus(c, args[1:], e)
	}
	if len(args) > 0 && args[0] == "uninstall" {
		return runSkillsUninstall(c, args[1:], e)
	}
	if len(args) != 1 || args[0] != "list" {
		return usageError(c, e)
	}
	skills, err := readSkills(shippedSkills)
	if err != nil {
		return report(e, err)
	}
	for _, s := range skills {
		fmt.Fprintf(e.stdout, "%s\t%s\n", s.Name, s.Description)
	}
	return ops.CodeOK
}

// skill is the frontmatter of a skill's SKILL.md.
type skill struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
}

// readSkills reads each directory under skills/ in fsys, sorted by name, with its description on
// one line. It reports every directory whose SKILL.md is missing, lacks a name or description, or
// names a different skill.
func readSkills(fsys fs.FS) ([]skill, error) {
	entries, err := fs.ReadDir(fsys, "skills")
	if err != nil {
		return nil, err
	}
	var skills []skill
	var errs []error
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		s, err := readSkill(fsys, entry.Name())
		if err != nil {
			errs = append(errs, fmt.Errorf("skills/%s: %w", entry.Name(), err))
			continue
		}
		skills = append(skills, s)
	}
	return skills, errors.Join(errs...)
}

func readSkill(fsys fs.FS, dir string) (skill, error) {
	var s skill
	data, err := fs.ReadFile(fsys, "skills/"+dir+"/SKILL.md")
	if err != nil {
		return s, err
	}
	rest, opened := bytes.CutPrefix(data, []byte("---\n"))
	front, _, closed := bytes.Cut(rest, []byte("\n---\n"))
	if !opened || !closed {
		return s, errors.New("SKILL.md has no frontmatter")
	}
	if err := yaml.Unmarshal(front, &s); err != nil {
		return s, fmt.Errorf("SKILL.md frontmatter: %w", err)
	}
	s.Description = strings.Join(strings.Fields(s.Description), " ")
	switch {
	case s.Name == "":
		return s, errors.New("SKILL.md has no name:")
	case s.Description == "":
		return s, errors.New("SKILL.md has no description:")
	case s.Name != dir:
		return s, fmt.Errorf("SKILL.md is named %q, not %q", s.Name, dir)
	}
	return s, nil
}
