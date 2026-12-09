package ops

import (
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// RepoFile is the name of the file under <root>/<project>/ that pins the project to its main
// checkout, as a "repo: <path>" line. LegacyRepoFile is the older name, one bare path line, still
// read when there is no RepoFile.
const (
	RepoFile       = ".spx"
	LegacyRepoFile = ".repo"
	repoKey        = "repo"
)

// ExpandHome expands a leading "~" or "~/" in p to home. "~user" is left alone.
func ExpandHome(p, home string) string {
	switch {
	case p == "~":
		return home
	case strings.HasPrefix(p, "~/"):
		return filepath.Join(home, p[2:])
	}
	return p
}

func isDir(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}

// repoLineKey reports whether line is the repo: line of a .spx file, and its value.
func repoLineKey(line string) (string, bool) {
	key, val, ok := strings.Cut(strings.TrimSuffix(line, "\r"), ":")
	if !ok || strings.TrimSpace(key) != repoKey {
		return "", false
	}
	return strings.TrimSpace(val), true
}

// recordedRepo is the path pinned for project, as written, and whether there is one: the repo:
// line of <root>/<project>/.spx, else the first line of .repo when there is no .spx.
func recordedRepo(root, project string) (string, bool) {
	if data, err := os.ReadFile(filepath.Join(root, project, RepoFile)); err == nil {
		for _, line := range strings.Split(string(data), "\n") {
			if val, ok := repoLineKey(line); ok {
				return val, true
			}
		}
		return "", false
	}
	data, err := os.ReadFile(filepath.Join(root, project, LegacyRepoFile))
	if err != nil {
		return "", false
	}
	line, _, _ := strings.Cut(string(data), "\n")
	return strings.TrimSpace(strings.TrimSuffix(line, "\r")), true
}

// usablePin is the directory project is pinned to, when its pin names an existing directory.
func usablePin(root, project, home string) (string, bool) {
	line, ok := recordedRepo(root, project)
	if !ok {
		return "", false
	}
	path := ExpandHome(line, home)
	if !filepath.IsAbs(path) || !isDir(path) {
		return "", false
	}
	return path, true
}

func sameDir(a, b string) bool {
	ia, err := os.Stat(a)
	if err != nil {
		return false
	}
	ib, err := os.Stat(b)
	return err == nil && os.SameFile(ia, ib)
}

// CurrentProject is the project, among projects, for the main checkout at main: the one pinned to
// that same directory, else the one named for the checkout's folder when it has no usable pin.
// Two projects pinned to one directory match nothing, and a warning on warn names both. It reads
// files only.
func CurrentProject(root string, projects []string, main, home string, warn io.Writer) string {
	if main == "" {
		return ""
	}
	var pinned []string
	for _, p := range projects {
		if dir, ok := usablePin(root, p, home); ok && sameDir(dir, main) {
			pinned = append(pinned, p)
		}
	}
	switch len(pinned) {
	case 1:
		return pinned[0]
	case 0:
		name := filepath.Base(main)
		if slices.Contains(projects, name) {
			if _, ok := usablePin(root, name, home); !ok {
				return name
			}
		}
		return ""
	}
	fmt.Fprintf(warn, "spx: projects %s are pinned to the same directory, %s; none is the current project\n", strings.Join(pinned, " and "), main)
	return ""
}

// IsCurrentProject reports whether project, which may not be in the store yet, is the current
// project for the main checkout at main.
func IsCurrentProject(root string, projects []string, project, main, home string) bool {
	if !slices.Contains(projects, project) {
		projects = append(slices.Clone(projects), project)
	}
	return CurrentProject(root, projects, main, home, io.Discard) == project
}

// HasPin reports whether project already has a pin file, of either name.
func HasPin(root, project string) bool {
	for _, name := range []string{RepoFile, LegacyRepoFile} {
		if _, err := os.Lstat(filepath.Join(root, project, name)); err == nil {
			return true
		}
	}
	return false
}

// Repo is the main checkout of a project in the store: the pinned path, or
// <home>/src/<project> when there is no pin and that directory exists. A pinned path that is
// relative, empty or not a directory fails with "repo path missing"; no path at all fails with
// "repo not found". Both exit 1.
func Repo(root, project, home string) (string, error) {
	if !isDir(filepath.Join(root, project)) {
		return "", fail(CodeNotFound, "repo not found for %s", project)
	}
	if line, ok := recordedRepo(root, project); ok {
		path := ExpandHome(line, home)
		if !filepath.IsAbs(path) || !isDir(path) {
			return "", fail(CodeNotFound, "repo path missing: %s", line)
		}
		return path, nil
	}
	if path := filepath.Join(home, "src", project); isDir(path) {
		return path, nil
	}
	return "", fail(CodeNotFound, "repo not found for %s", project)
}

// SetRepo records path (absolute, an existing directory; the caller checks) as the project's
// main checkout in <project>/.spx and commits it as "<project>: map repo". It replaces the repo:
// line of an existing .spx and keeps its other lines, and does nothing when the file is already
// as wanted.
func SetRepo(root, project, path string) error {
	rel := filepath.Join(project, RepoFile)
	old, err := os.ReadFile(filepath.Join(root, rel))
	content := setRepoLine(string(old), path)
	if err == nil && string(old) == content {
		return nil
	}
	s := Store{Root: root}
	if err := s.Check(rel); err != nil {
		return err
	}
	return s.Apply(project+": map repo", []string{rel}, func() error {
		if err := os.WriteFile(filepath.Join(root, rel), []byte(content), 0o644); err != nil {
			return fail(CodeTool, "writing %s: %v", rel, err)
		}
		return nil
	})
}

// setRepoLine is a .spx file's text with its repo: line set to path, added when there is none.
func setRepoLine(text, path string) string {
	line := repoKey + ": " + path
	lines := strings.Split(text, "\n")
	for i, l := range lines {
		if _, ok := repoLineKey(l); ok {
			lines[i] = line
			return strings.Join(lines, "\n")
		}
	}
	if text == "" {
		return line + "\n"
	}
	if !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	return text + line + "\n"
}

// RepoGuess is the path Repo looks for: the path pinned in .spx (or .repo), else ~/src/<project>.
func RepoGuess(root, project string) string {
	if line, ok := recordedRepo(root, project); ok {
		return line
	}
	return "~/src/" + project
}

// migration is one project's legacy .repo moving to .spx in a commit. An empty .repo is only
// deleted: there is no path to carry over.
type migration struct {
	project string
	empty   bool
}

// migratingProjects are the projects among paths whose pin is still in the legacy .repo file and
// can be moved to .spx in the commit: no .spx, and no uncommitted change on either file. A .repo
// that holds something other than an absolute path (after ~ expansion) fails with a store
// conflict naming the file, so the commit is refused.
func (s Store) migratingProjects(paths []string) ([]migration, error) {
	var out []migration
	seen := map[string]bool{}
	for _, p := range paths {
		project, _, nested := strings.Cut(filepath.ToSlash(p), "/")
		if !nested || project == "" || seen[project] {
			continue
		}
		seen[project] = true
		if _, err := os.Lstat(filepath.Join(s.Root, project, LegacyRepoFile)); err != nil {
			continue
		}
		if _, err := os.Lstat(filepath.Join(s.Root, project, RepoFile)); err == nil {
			continue
		}
		legacy, current := filepath.Join(project, LegacyRepoFile), filepath.Join(project, RepoFile)
		if status, err := s.git("status", "--porcelain", "--untracked-files=all", "--", legacy, current); err != nil || status != "" {
			continue
		}
		line, _ := recordedRepo(s.Root, project)
		if line == "" {
			out = append(out, migration{project: project, empty: true})
			continue
		}
		home, _ := os.UserHomeDir()
		if !filepath.IsAbs(ExpandHome(line, home)) && !slices.Contains(paths, current) {
			return nil, fail(CodeConflict, "%s is not a path: %q; put an absolute path in it (spx repo --set %s <path>) or delete the file", legacy, line, project)
		}
		out = append(out, migration{project: project})
	}
	return out, nil
}

// migrate moves project's .repo to .spx as a repo: line, or just deletes an empty .repo.
func (s Store) migrate(m migration) error {
	legacy := filepath.Join(s.Root, m.project, LegacyRepoFile)
	if !m.empty {
		line, _ := recordedRepo(s.Root, m.project)
		current := filepath.Join(s.Root, m.project, RepoFile)
		if _, err := os.Lstat(current); err != nil {
			if err := os.WriteFile(current, []byte(repoKey+": "+line+"\n"), 0o644); err != nil {
				return fail(CodeTool, "writing %s: %v", filepath.Join(m.project, RepoFile), err)
			}
		}
	}
	if err := os.Remove(legacy); err != nil {
		return fail(CodeTool, "removing %s: %v", filepath.Join(m.project, LegacyRepoFile), err)
	}
	return nil
}
