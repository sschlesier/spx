package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"unicode/utf8"

	"spx/ops"
)

const (
	// skillRecordName is the file in an installed skill that records what spx wrote there.
	skillRecordName     = ".spx-skill"
	skillDirPlaceholder = "{{skill_dir}}"
)

// skillRecord is the content of a skillRecordName file. Dir is the path the skill was installed
// at, as written into its files. Files maps each installed file's slash-separated path within the
// skill to the SHA-256 of its installed bytes.
type skillRecord struct {
	Version string            `json:"version"`
	Dir     string            `json:"dir"`
	Files   map[string]string `json:"files"`
}

// The states of an installed skill, compared with what this spx would install there.
const (
	skillCurrent  = "current"
	skillOutdated = "outdated"
	skillModified = "modified"
	skillForeign  = "foreign"
	skillMissing  = "missing"
)

// The results of installing one skill.
const (
	skillInstalled = "installed"
	skillUpgraded  = "upgraded"
	skillUnchanged = "unchanged"
	skillRefused   = "refused"
)

// skillInstaller copies the skills under skills/ in fsys into the directory target.
type skillInstaller struct {
	fsys      fs.FS
	target    string // absolute
	version   string
	force     bool
	writeFile func(name string, data []byte, perm os.FileMode) error
}

func runSkillsInstall(c command, args []string, e env) int {
	in, code := parseSkillsTarget(c, args, e, true)
	if code != ops.CodeOK {
		return code
	}
	return in.run(e)
}

// parseSkillsTarget reads `--target <dir>`, and --force when allowForce is set. A code other than
// CodeOK means the arguments were refused and reported.
func parseSkillsTarget(c command, args []string, e env, allowForce bool) (skillInstaller, int) {
	var in skillInstaller
	// --force is taken out before splitFlags, which only knows options that take a value, but not
	// from where it stands as --target's value.
	rest, forced := slices.Clone(args), false
	if i := slices.Index(rest, "--force"); allowForce && i >= 0 && (i == 0 || rest[i-1] != "--target") {
		rest, forced = slices.Delete(rest, i, i+1), true
	}
	pos, flags, ok := splitFlags(rest, "--target")
	if !ok || len(pos) != 0 || flags["--target"] == "" || flags["--target"] == "--force" {
		return in, usageError(c, e)
	}
	target, err := targetDir(e, flags["--target"])
	if err != nil {
		return in, report(e, err)
	}
	// The path is written into skill files, where a line break would split the line holding it.
	if strings.ContainsAny(target, "\n\r") {
		fmt.Fprintf(e.stderr, "spx: --target can't contain a line break: %q\n", target)
		return in, usageError(c, e)
	}
	in = skillInstaller{fsys: shippedSkills, target: target, version: version, force: forced, writeFile: os.WriteFile}
	return in, ops.CodeOK
}

// targetDir is dir as an absolute path: a leading ~ is the home directory, and a relative path is
// relative to the directory spx was run from. Symlinks are not resolved.
func targetDir(e env, dir string) (string, error) {
	if dir == "~" || strings.HasPrefix(dir, "~/") {
		home, err := os.UserHomeDir()
		if err != nil {
			return "", err
		}
		dir = ops.ExpandHome(dir, home)
	}
	return filepath.Abs(inputPath(e, dir))
}

// run installs every skill, printing one line each. A refused skill doesn't stop the others.
func (in skillInstaller) run(e env) int {
	skills, err := readSkills(in.fsys)
	if err != nil {
		return report(e, err)
	}
	if err := os.MkdirAll(in.target, 0o755); err != nil {
		return report(e, err)
	}
	code := ops.CodeOK
	for _, s := range skills {
		result, reason, err := in.install(e, s.Name)
		if err != nil {
			return report(e, fmt.Errorf("%s: %w", s.Name, err))
		}
		fmt.Fprintf(e.stdout, "%s\t%s\n", s.Name, result)
		if result == skillRefused {
			fmt.Fprintf(e.stderr, "spx: %s: %s; --force replaces it\n", filepath.Join(in.target, s.Name), reason)
			code = ops.CodeWrongStatus
		}
	}
	return code
}

// install brings <target>/<name> up to date. reason says why a skill was refused.
func (in skillInstaller) install(e env, name string) (result, reason string, err error) {
	dest := filepath.Join(in.target, name)
	state, reason, err := in.state(name)
	if err != nil {
		return "", "", err
	}
	switch state {
	case skillCurrent:
		return skillUnchanged, "", nil
	case skillMissing:
		result = skillInstalled
	case skillOutdated:
		result = skillUpgraded
	default:
		if !in.force {
			return skillRefused, reason, nil
		}
		result = skillUpgraded
	}
	files, err := in.render(name, dest)
	if err != nil {
		return "", "", err
	}
	record := in.record(files)
	record.Dir = dest
	return result, "", in.write(e, dest, files, record, state != skillMissing)
}

// record is the record of an install of files.
func (in skillInstaller) record(files map[string][]byte) skillRecord {
	record := skillRecord{Version: in.version, Files: map[string]string{}}
	for rel, data := range files {
		record.Files[rel] = hashHex(data)
	}
	return record
}

// inspectSkill is the state of the skill at dest, where want records what would be installed
// there. reason says why a modified or foreign skill is one.
func inspectSkill(dest string, want skillRecord) (state, reason string, err error) {
	info, err := os.Lstat(dest)
	if os.IsNotExist(err) {
		return skillMissing, "", nil
	} else if err != nil {
		return "", "", err
	}
	installed, reason, err := installedSkill(dest, info)
	if err != nil {
		reason = "can't be read: " + err.Error()
	}
	switch {
	// Without a record read, nothing shows that spx installed it.
	case reason != "" && len(installed.Files) == 0:
		return skillForeign, reason, nil
	case reason != "":
		return skillModified, reason, nil
	case maps.Equal(installed.Files, want.Files):
		return skillCurrent, "", nil
	}
	return skillOutdated, "", nil
}

// render reads the skill's files, keyed by slash-separated path, with the placeholder in text
// files replaced by dest.
func (in skillInstaller) render(name, dest string) (map[string][]byte, error) {
	files := map[string][]byte{}
	root := path.Join("skills", name)
	err := fs.WalkDir(in.fsys, root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(in.fsys, p)
		if err != nil {
			return err
		}
		if utf8.Valid(data) && bytes.IndexByte(data, 0) < 0 {
			data = bytes.ReplaceAll(data, []byte(skillDirPlaceholder), []byte(dest))
		}
		files[strings.TrimPrefix(p, root+"/")] = data
		return nil
	})
	return files, err
}

// installedSkill reads the record of the skill at dest. reason is empty when dest is a directory
// spx installed whose files are all as recorded, and otherwise says how it differs.
func installedSkill(dest string, info os.FileInfo) (record skillRecord, reason string, err error) {
	switch {
	case info.Mode()&os.ModeSymlink != 0:
		return record, "is a symlink", nil
	case !info.IsDir():
		return record, "was not installed by spx", nil
	}
	marker := filepath.Join(dest, skillRecordName)
	if info, err := os.Lstat(marker); os.IsNotExist(err) || err == nil && !info.Mode().IsRegular() {
		return record, "was not installed by spx", nil
	} else if err != nil {
		return record, "", err
	}
	data, err := os.ReadFile(marker)
	if err != nil {
		return record, "", err
	}
	if json.Unmarshal(data, &record) != nil || len(record.Files) == 0 {
		return record, "was not installed by spx", nil
	}
	seen := 0
	err = filepath.WalkDir(dest, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || p == marker {
			return err
		}
		rel, err := filepath.Rel(dest, p)
		if err != nil {
			return err
		}
		rel = filepath.ToSlash(rel)
		want, ok := record.Files[rel]
		if !ok {
			reason = "has a file added since install: " + rel
			return fs.SkipAll
		}
		seen++
		if d.Type().IsRegular() {
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			if hashHex(data) == want {
				return nil
			}
		}
		reason = "has a file changed since install: " + rel
		return fs.SkipAll
	})
	if err == nil && reason == "" && seen != len(record.Files) {
		reason = "has a file removed since install"
	}
	return record, reason, err
}

// write builds the skill in a temporary sibling of dest and renames it into place, so a failure
// leaves what was at dest as it was.
func (in skillInstaller) write(e env, dest string, files map[string][]byte, record skillRecord, exists bool) error {
	tmp, err := os.MkdirTemp(in.target, "."+filepath.Base(dest)+".new-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)
	marker, err := json.MarshalIndent(record, "", "  ")
	if err != nil {
		return err
	}
	all := maps.Clone(files)
	all[skillRecordName] = append(marker, '\n')
	// MkdirTemp, Mkdir and WriteFile are subject to the umask, so every mode is set explicitly.
	if err := os.Chmod(tmp, 0o755); err != nil {
		return err
	}
	for _, rel := range slices.Sorted(maps.Keys(all)) {
		parts := strings.Split(rel, "/")
		dir := tmp
		for _, part := range parts[:len(parts)-1] {
			dir = filepath.Join(dir, part)
			if err := os.Mkdir(dir, 0o755); err != nil && !os.IsExist(err) {
				return err
			}
			if err := os.Chmod(dir, 0o755); err != nil {
				return err
			}
		}
		mode := os.FileMode(0o644)
		if strings.HasPrefix(rel, "scripts/") {
			mode = 0o755
		}
		name := filepath.Join(dir, parts[len(parts)-1])
		if err := in.writeFile(name, all[rel], mode); err != nil {
			return err
		}
		if err := os.Chmod(name, mode); err != nil {
			return err
		}
	}
	if !exists {
		return os.Rename(tmp, dest)
	}
	old := tmp + ".old"
	if err := os.Rename(dest, old); err != nil {
		return err
	}
	if err := os.Rename(tmp, dest); err != nil {
		if restore := os.Rename(old, dest); restore != nil {
			return fmt.Errorf("%w; the previous version is at %s", err, old)
		}
		return err
	}
	// RemoveAll removes a symlink itself, never what it points to.
	if err := os.RemoveAll(old); err != nil {
		fmt.Fprintf(e.stderr, "spx: warning: the previous version is left at %s: %v\n", old, err)
	}
	return nil
}

func hashHex(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}
