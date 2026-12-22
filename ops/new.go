package ops

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"gopkg.in/yaml.v3"

	"spx/store"
)

// templateFields are the fields new fills when a draft lacks them, in template order.
var templateFields = []struct{ key, line string }{
	{"type", "type:"},
	{"priority", "priority:"},
	{"depends-on", "depends-on: []"},
	{"parent", "parent:"},
	{"approved", "approved:"},
	{"stage", "stage: draft"},
}

// ValidProjectName reports whether name may become a new project folder: it is whatever the
// repo's folder is called, so only what would break the store's layout is refused: an empty
// name, a "/", and a leading ".", which covers "." and "..".
func ValidProjectName(name string) bool {
	return name != "" && !strings.ContainsRune(name, '/') && !strings.HasPrefix(name, ".")
}

// checkContent checks content coming in through new or edit: it must have frontmatter with a
// title that makes a slug. It returns the frontmatter and that slug.
func checkContent(data []byte) (map[string]yaml.Node, string, error) {
	if closingFence(strings.Split(string(data), "\n")) < 0 {
		msg := "the file has no frontmatter: it must start with a --- line and close it with another"
		if strings.Contains(string(data), "\r\n") {
			msg += " (CRLF line endings are not supported)"
		}
		return nil, "", fail(CodeUsage, "%s", msg)
	}
	fm, err := frontmatter(data)
	if err != nil {
		return nil, "", err
	}
	slug := Slugify(fieldText(fm["title"]))
	if slug == "" {
		return nil, "", fail(CodeUsage, "the file has no usable title: (it must have letters or digits)")
	}
	return fm, slug, nil
}

// CheckDraft checks content coming in as a new draft: it must have a title that makes a slug,
// and leave every spx-owned field empty. It returns the slug.
func CheckDraft(data []byte) (string, error) {
	fm, slug, err := checkContent(data)
	if err != nil {
		return "", err
	}
	for _, key := range OwnedFields {
		if fieldText(fm[key]) != "" {
			return "", fail(CodeUsage, "the file sets %s:, which only spx commands set; leave it empty", key)
		}
	}
	if err := lintContent(data, fm); err != nil {
		return "", err
	}
	return slug, nil
}

// New writes data as <project>/<slug>.md with stage: draft, with the slug from its title made unique across
// the project's live, done and dropped specs and missing template fields appended to its frontmatter, and
// commits it as "<project>: draft <slug>". It returns the slug. The project folder is created
// when missing; the caller checks its name.
func New(root, project string, data []byte) (string, error) {
	return NewRegistering(root, project, data, "")
}

// NewRegistering is New that also writes <project>/.spx pinning the project to repo in the same
// commit, when repo is not empty and the project has no pin yet. An existing pin is never
// overwritten.
func NewRegistering(root, project string, data []byte, repo string) (string, error) {
	base, err := CheckDraft(data)
	if err != nil {
		return "", err
	}
	slug := base
	for n := 2; taken(root, project, slug); n++ {
		slug = fmt.Sprintf("%s-%d", base, n)
	}
	rel := filepath.Join(project, slug+".md")
	paths := []string{rel}
	repoRel := filepath.Join(project, RepoFile)
	if repo != "" && !HasPin(root, project) {
		paths = append(paths, repoRel)
	}
	s := Store{Root: root}
	if err := s.Check(paths...); err != nil {
		return "", err
	}
	path := filepath.Join(root, rel)
	err = s.Apply(project+": draft "+slug, paths, func() error {
		if len(paths) > 1 {
			if err := os.MkdirAll(filepath.Join(root, project), 0o755); err != nil {
				return fail(CodeTool, "creating %s: %v", project, err)
			}
			if err := os.WriteFile(filepath.Join(root, repoRel), []byte(repoKey+": "+repo+"\n"), 0o644); err != nil {
				return fail(CodeTool, "writing %s: %v", repoRel, err)
			}
		}
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			return fail(CodeTool, "creating %s: %v", filepath.Dir(rel), err)
		}
		if err := os.WriteFile(path, fillTemplate(stampAgent(data)), 0o644); err != nil {
			return fail(CodeTool, "writing %s: %v", rel, err)
		}
		return nil
	})
	return slug, err
}

// taken reports whether <project>/<slug>.md, <project>/done/<slug>.md or <project>/dropped/<slug>.md exists.
func taken(root, project, slug string) bool {
	for _, folder := range []string{"", store.Done, store.Dropped} {
		if _, err := os.Lstat(filepath.Join(root, project, folder, slug+".md")); err == nil {
			return true
		}
	}
	return false
}

// fillTemplate appends the missing template fields after the last frontmatter line, in
// template order, leaving every other byte as it was.
func fillTemplate(data []byte) []byte {
	lines := strings.Split(string(data), "\n")
	end := closingFence(lines)
	fm, err := frontmatter(data)
	if end < 0 || err != nil {
		return data
	}
	var add []string
	for _, f := range templateFields {
		if _, ok := fm[f.key]; !ok {
			add = append(add, f.line)
		}
	}
	return []byte(strings.Join(slices.Insert(lines, end, add...), "\n"))
}

// lintContent refuses a file whose body has structure spx cannot read, listing every finding.
func lintContent(data []byte, fm map[string]yaml.Node) error {
	return lintContentAs(data, fm, "the file's structure is not one spx can read:\n%s")
}

// lintContentAs is lintContent with its own message; format takes the joined findings.
func lintContentAs(data []byte, fm map[string]yaml.Node, format string) error {
	lines := strings.Split(string(data), "\n")
	end := closingFence(lines)
	if end < 0 {
		return nil
	}
	findings := store.Lint(strings.Join(lines[end+1:], "\n"), store.NormalizeType(fieldText(fm["type"])) == EpicType, end+2)
	if len(findings) == 0 {
		return nil
	}
	msgs := make([]string, len(findings))
	for i, f := range findings {
		msgs[i] = f.Message
	}
	return fail(CodeUsage, format, strings.Join(msgs, "\n"))
}

// lintData is lintContent for a file whose frontmatter has not been checked yet: it reports
// nothing when the frontmatter is unreadable, which the caller's own check then refuses. Call
// it before the agent line is stamped, so the line numbers are those of the user's file.
func lintData(data []byte) error {
	fm, err := frontmatter(data)
	if err != nil {
		return nil
	}
	return lintContent(data, fm)
}

// requireWellFormed refuses a stored spec whose body has any finding Lint reports, for the verb
// that would advance it. The user, not the agent, directs the fix: no spx command can change a
// stored Log line.
func requireWellFormed(spec store.Spec, verb string) error {
	data, err := os.ReadFile(spec.Path)
	if err != nil {
		return fail(CodeTool, "reading %s: %v", spec.Path, err)
	}
	fm, err := frontmatter(data)
	if err != nil {
		return nil
	}
	format := fmt.Sprintf("%s/%s has structure spx cannot read, so %s refuses it:\n%%s\nThe fix must be directed by the user; do not repair the spec on your own.", spec.Project, spec.Slug, verb)
	return lintContentAs(data, fm, format)
}

// requireCriteria refuses done and accept on a spec with no acceptance criteria; epics are exempt.
func requireCriteria(spec store.Spec, data []byte, verb string) error {
	fm, err := frontmatter(data)
	if err != nil || store.NormalizeType(fieldText(fm["type"])) == EpicType {
		return nil
	}
	if len(store.ParseCriteria(data)) == 0 {
		return fail(CodeWrongStatus, "%s/%s has no acceptance criteria, so %s refuses it; add \"- [ ] \" items under \"## Acceptance criteria\" with spx amend", spec.Project, spec.Slug, verb)
	}
	return nil
}
