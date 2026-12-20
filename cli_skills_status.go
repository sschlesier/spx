package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"spx/ops"
)

// The result of uninstalling a skill that was there and is gone.
const skillRemoved = "removed"

func runSkillsStatus(c command, args []string, e env) int {
	in, code := parseSkillsTarget(c, args, e, false)
	if code != ops.CodeOK {
		return code
	}
	return in.status(e)
}

func runSkillsUninstall(c command, args []string, e env) int {
	in, code := parseSkillsTarget(c, args, e, true)
	if code != ops.CodeOK {
		return code
	}
	return in.uninstall(e)
}

// uninstall removes every shipped skill from the target, printing one line each. A refused or
// failed skill doesn't stop the others.
func (in skillInstaller) uninstall(e env) int {
	skills, err := readSkills(in.fsys)
	if err != nil {
		return report(e, err)
	}
	code := ops.CodeOK
	for _, s := range skills {
		state, reason, err := in.state(s.Name)
		if err != nil {
			fmt.Fprintf(e.stderr, "spx: %s: %v\n", s.Name, err)
			code = ops.CodeTool
			continue
		}
		dest := filepath.Join(in.target, s.Name)
		result := skillRemoved
		switch {
		case state == skillMissing:
			result = skillMissing
		case (state == skillModified || state == skillForeign) && !in.force:
			result = skillRefused
			fmt.Fprintf(e.stderr, "spx: %s: %s; --force removes it\n", dest, reason)
			code = max(code, ops.CodeWrongStatus)
		default:
			left, err := in.remove(dest)
			if err != nil {
				fmt.Fprintf(e.stderr, "spx: %s: %v\n", s.Name, err)
				code = ops.CodeTool
				continue
			}
			if left != nil {
				fmt.Fprintf(e.stderr, "spx: %s: files of the removed skill are left: %v\n", s.Name, left)
				code = ops.CodeTool
			}
		}
		fmt.Fprintf(e.stdout, "%s\t%s\n", s.Name, result)
	}
	return code
}

// status prints the state of every shipped skill. A skill that can't be checked is reported and
// doesn't stop the others. It writes nothing.
func (in skillInstaller) status(e env) int {
	skills, err := readSkills(in.fsys)
	if err != nil {
		return report(e, err)
	}
	code := ops.CodeOK
	for _, s := range skills {
		state, reason, err := in.state(s.Name)
		if err != nil {
			fmt.Fprintf(e.stderr, "spx: %s: %v\n", s.Name, err)
			code = ops.CodeTool
			continue
		}
		fmt.Fprintf(e.stdout, "%s\t%s\n", s.Name, state)
		if reason != "" {
			fmt.Fprintf(e.stderr, "spx: %s: %s\n", filepath.Join(in.target, s.Name), reason)
		}
		if state != skillCurrent {
			code = max(code, ops.CodeWrongStatus)
		}
	}
	return code
}

// state is inspectSkill for the shipped skill name in the target.
func (in skillInstaller) state(name string) (state, reason string, err error) {
	dest := filepath.Join(in.target, name)
	files, err := in.render(name, installedAs(dest))
	if err != nil {
		return "", "", err
	}
	return inspectSkill(dest, in.record(files))
}

// installedAs is the path the skill at dest records it was installed at, when that names the same
// directory as dest, as through a symlinked target, and dest otherwise.
func installedAs(dest string) string {
	marker := filepath.Join(dest, skillRecordName)
	if info, err := os.Lstat(marker); err != nil || !info.Mode().IsRegular() {
		return dest
	}
	data, err := os.ReadFile(marker)
	var record skillRecord
	if err != nil || json.Unmarshal(data, &record) != nil || record.Dir == "" {
		return dest
	}
	was, err := os.Stat(record.Dir)
	if err != nil {
		return dest
	}
	if is, err := os.Stat(dest); err != nil || !os.SameFile(was, is) {
		return dest
	}
	return record.Dir
}

// remove renames dest to a hidden sibling before deleting it, so a failed delete leaves no partial
// skill under its name. The sibling stays in the target: moving a directory to another parent needs
// write permission on it. err means dest is still there; left means it is gone but some of its
// files remain.
func (in skillInstaller) remove(dest string) (left, err error) {
	tmp, err := os.MkdirTemp(in.target, "."+filepath.Base(dest)+".new-*")
	if err != nil {
		return nil, err
	}
	defer os.Remove(tmp)
	old := tmp + ".old"
	if err := os.Rename(dest, old); err != nil {
		return nil, err
	}
	// RemoveAll removes a symlink itself, never what it points to.
	if err := os.RemoveAll(old); err != nil {
		return fmt.Errorf("in %s: %w", old, err), nil
	}
	return nil, nil
}
