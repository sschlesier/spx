// Package store reads specs from the spec store: <root>/<project>/<slug>.md for a draft, approved or
// started spec (its stage: field says which), <root>/<project>/done/<slug>.md and
// <root>/<project>/dropped/<slug>.md for the rest.
package store

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Statuses are the stages of a live spec, in display order.
var Statuses = []string{"started", "approved", "draft"}

// Dropped is the folder of abandoned specs. Load reads it too and sorts it after the live
// statuses; other folders are ignored.
const Dropped = "dropped"

// Done is the folder of finished specs, kept as receipts. LoadDone reads it for dependency
// lookup; Load never lists it.
const Done = "done"

// NoPriority marks a spec whose priority is missing or not an int 0-4.
const NoPriority = -1

// Spec is one spec file in the store.
type Spec struct {
	Project   string
	Status    string
	Slug      string
	Path      string
	Title     string // falls back to Slug
	Type      string // empty when missing
	Priority  int    // NoPriority when missing
	DependsOn []string
	Parent    string // the parent: field as written; empty when missing
	Approved  string
	Progress  string      // the status: field of a started spec as written; empty when missing
	Body      string      // the file without its frontmatter
	LastLog   LogEntry    // the last Log entry; empty when there is none
	Criteria  []Criterion // the acceptance criteria of Body; nil when there are none; Line is a body line
	Created   time.Time   // set by WithDates, not Load; zero when unknown
	Modified  time.Time   // set by WithDates, not Load; zero when unknown
}

// Root returns $AGENT_SPECS_DIR when set and non-empty, otherwise ~/src/specs.
func Root() (string, error) {
	if dir := os.Getenv("AGENT_SPECS_DIR"); dir != "" {
		return dir, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, "src", "specs"), nil
}

// Load reads every live spec (<project>/*.md) and every dropped one under root, sorted. It fails only when
// root itself can't be read; a spec file that can't be read is listed as a draft with its slug as title.
func Load(root string) ([]Spec, error) {
	projects, err := Projects(root)
	if err != nil {
		return nil, err
	}
	var specs []Spec
	for _, project := range projects {
		specs = append(specs, readDir(root, project, "")...)
		specs = append(specs, readDir(root, project, Dropped)...)
	}
	Sort(specs)
	return specs, nil
}

// LoadDone reads the done receipts, <root>/<project>/done/*.md, in project then slug order.
// They are for resolving dependencies only: Load never lists them. It fails only when root
// itself can't be read.
func LoadDone(root string) ([]Spec, error) {
	projects, err := Projects(root)
	if err != nil {
		return nil, err
	}
	var specs []Spec
	for _, project := range projects {
		specs = append(specs, readDir(root, project, Done)...)
	}
	return specs, nil
}

// readDir reads the .md files of <root>/<project>/<folder> (the project folder itself when folder is
// empty, whose specs take their status from their stage: field), skipping hidden and non-regular
// files and an unreadable folder.
func readDir(root, project, folder string) []Spec {
	status := folder
	dir := filepath.Join(root, project, folder)
	files, err := os.ReadDir(dir)
	if err != nil {
		return nil
	}
	var specs []Spec
	for _, f := range files {
		name := f.Name()
		if hidden(name) || filepath.Ext(name) != ".md" {
			continue
		}
		path := filepath.Join(dir, name)
		if info, err := os.Stat(path); err != nil || !info.Mode().IsRegular() {
			continue
		}
		specs = append(specs, read(project, status, path))
	}
	return specs
}

// Projects lists the project folders under root, alphabetically: the non-hidden directories,
// whether or not they hold any specs. It fails only when root itself can't be read.
func Projects(root string) ([]string, error) {
	entries, err := os.ReadDir(root)
	if err != nil {
		return nil, fmt.Errorf("spec store not found: %s", root)
	}
	var names []string
	for _, e := range entries {
		if hidden(e.Name()) {
			continue
		}
		if info, err := os.Stat(filepath.Join(root, e.Name())); err != nil || !info.IsDir() {
			continue
		}
		names = append(names, e.Name())
	}
	sort.Strings(names)
	return names, nil
}

func hidden(name string) bool { return strings.HasPrefix(name, ".") }

func read(project, status, path string) Spec {
	slug := strings.TrimSuffix(filepath.Base(path), ".md")
	live := status == ""
	if live {
		status = "draft"
	}
	s := Spec{Project: project, Status: status, Slug: slug, Path: path, Title: slug, Priority: NoPriority}
	data, err := os.ReadFile(path)
	if err != nil {
		return s
	}
	front, body := splitFrontmatter(bytes.ReplaceAll(data, []byte("\r\n"), []byte("\n")))
	s.Body = string(body)
	s.LastLog = lastLog(s.Body)
	s.Criteria = ParseCriteria(body)
	var fm map[string]yaml.Node
	if front == nil || yaml.Unmarshal(front, &fm) != nil {
		return s
	}
	if t, ok := scalar(fm["title"]); ok && strings.TrimSpace(t) != "" {
		s.Title = strings.Join(strings.Fields(t), " ")
	}
	if t, ok := scalar(fm["type"]); ok {
		s.Type = NormalizeType(t)
	}
	if n := fm["priority"]; n.Kind == yaml.ScalarNode && n.Tag == "!!int" {
		if p, err := strconv.Atoi(n.Value); err == nil && p >= 0 && p <= 4 {
			s.Priority = p
		}
	}
	switch n := fm["depends-on"]; n.Kind {
	case yaml.SequenceNode:
		for _, d := range n.Content {
			if d, ok := scalar(*d); ok {
				s.DependsOn = append(s.DependsOn, d)
			}
		}
	case yaml.ScalarNode:
		if d, ok := scalar(n); ok && d != "" {
			s.DependsOn = []string{d}
		}
	}
	if p, ok := scalar(fm["parent"]); ok {
		s.Parent = p
	}
	if a, ok := scalar(fm["approved"]); ok {
		s.Approved = a
	}
	if p, ok := scalar(fm["status"]); ok {
		s.Progress = p
	}
	if st, ok := scalar(fm["stage"]); ok && live && slices.Contains(Statuses, st) {
		s.Status = st
	}
	return s
}

// NormalizeType trims and lowercases a spec's type so every comparison sees one spelling.
func NormalizeType(t string) string { return strings.ToLower(strings.TrimSpace(t)) }

// scalar returns a non-null scalar's text as written, so `title: 2024` reads as "2024".
func scalar(n yaml.Node) (string, bool) {
	if n.Kind != yaml.ScalarNode || n.Tag == "!!null" {
		return "", false
	}
	return n.Value, true
}

// splitFrontmatter returns the YAML between a leading "---" line and the next "---" line,
// and the rest of the file. Without a frontmatter block, front is nil and body is data.
func splitFrontmatter(data []byte) (front, body []byte) {
	first, rest, ok := cutLine(data)
	if !ok || !isFence(first) {
		return nil, data
	}
	start := len(data) - len(rest)
	for pos := start; pos < len(data); {
		line, next, _ := cutLine(data[pos:])
		if isFence(line) {
			return data[start:pos], bytes.TrimLeft(next, "\n")
		}
		pos = len(data) - len(next)
	}
	return nil, data
}

func cutLine(b []byte) (line, rest []byte, found bool) {
	return bytes.Cut(b, []byte("\n"))
}

func isFence(line []byte) bool { return string(bytes.TrimRight(line, " \t")) == "---" }

// Sort orders specs by status (Statuses order, then Dropped), priority ascending with missing last,
// then project, then slug.
func Sort(specs []Spec) {
	sort.SliceStable(specs, func(i, j int) bool {
		a, b := specs[i], specs[j]
		if ra, rb := statusRank(a.Status), statusRank(b.Status); ra != rb {
			return ra < rb
		}
		if pa, pb := priorityKey(a.Priority), priorityKey(b.Priority); pa != pb {
			return pa < pb
		}
		if a.Project != b.Project {
			return a.Project < b.Project
		}
		return a.Slug < b.Slug
	})
}

func statusRank(s string) int {
	for i, st := range Statuses {
		if st == s {
			return i
		}
	}
	return len(Statuses)
}

func priorityKey(p int) int {
	if p == NoPriority {
		return 99
	}
	return p
}
