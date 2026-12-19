package main

import (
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

// uninstall removes every shipped skill from the target, printing one line each. A refused skill
// doesn't stop the others.
func (in skillInstaller) uninstall(e env) int {
	skills, err := readSkills(in.fsys)
	if err != nil {
		return report(e, err)
	}
	code := ops.CodeOK
	for _, s := range skills {
		state, reason, err := in.state(s.Name)
		if err != nil {
			return report(e, fmt.Errorf("%s: %w", s.Name, err))
		}
		dest := filepath.Join(in.target, s.Name)
		result := skillRemoved
		switch {
		case state == skillMissing:
			result = skillMissing
		case (state == skillModified || state == skillForeign) && !in.force:
			result = skillRefused
			fmt.Fprintf(e.stderr, "spx: %s: %s; --force removes it\n", dest, reason)
			code = ops.CodeWrongStatus
		default:
			if err := in.remove(e, dest); err != nil {
				return report(e, fmt.Errorf("%s: %w", s.Name, err))
			}
		}
		fmt.Fprintf(e.stdout, "%s\t%s\n", s.Name, result)
	}
	return code
}

// status prints the state of every shipped skill. It writes nothing.
func (in skillInstaller) status(e env) int {
	skills, err := readSkills(in.fsys)
	if err != nil {
		return report(e, err)
	}
	code := ops.CodeOK
	for _, s := range skills {
		state, reason, err := in.state(s.Name)
		if err != nil {
			return report(e, fmt.Errorf("%s: %w", s.Name, err))
		}
		fmt.Fprintf(e.stdout, "%s\t%s\n", s.Name, state)
		if reason != "" {
			fmt.Fprintf(e.stderr, "spx: %s: %s\n", filepath.Join(in.target, s.Name), reason)
		}
		if state != skillCurrent {
			code = ops.CodeWrongStatus
		}
	}
	return code
}

// state is inspectSkill for the shipped skill name in the target.
func (in skillInstaller) state(name string) (state, reason string, err error) {
	dest := filepath.Join(in.target, name)
	files, err := in.render(name, dest)
	if err != nil {
		return "", "", err
	}
	return inspectSkill(dest, in.record(files))
}

// remove renames dest to a hidden sibling before deleting it, so a failed delete leaves no partial
// skill under its name. The sibling stays in the target: moving a directory to another parent needs
// write permission on it.
func (in skillInstaller) remove(e env, dest string) error {
	tmp, err := os.MkdirTemp(in.target, "."+filepath.Base(dest)+".new-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp)
	old := tmp + ".old"
	if err := os.Rename(dest, old); err != nil {
		return err
	}
	// RemoveAll removes a symlink itself, never what it points to.
	if err := os.RemoveAll(old); err != nil {
		fmt.Fprintf(e.stderr, "spx: warning: the removed skill is left at %s: %v\n", old, err)
	}
	return nil
}
