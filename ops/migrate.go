package ops

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"spx/store"
)

// MigrateMessage is the commit message of the migration to the flat layout.
const MigrateMessage = "spx: migrate store to flat layout"

// finderFile is the folder metadata macOS writes.
const finderFile = ".DS_Store"

// oldFolders are the folders of the old layout, one per live stage.
var oldFolders = store.Statuses

// move is one spec of the old layout going to <project>/<slug>.md.
type move struct {
	project, stage, slug string
	data                 []byte // the new content
	resumed              bool   // the destination already holds exactly that
}

func (m move) from() string { return filepath.Join(m.project, m.stage, m.slug+".md") }
func (m move) to() string   { return filepath.Join(m.project, m.slug+".md") }

// Migration is the move of an old-layout store to the flat layout: every spec in a project's
// draft/, approved/ or started/ folder goes to <project>/<slug>.md with stage: set to the folder name.
type Migration struct {
	Specs    int // how many specs move
	Projects int // in how many projects
	moves    []move
}

// PlanMigration finds the specs of the old layout under root and reads them, changing nothing.
// It returns nil when there are none, so a store with the flat layout is not affected. Layout is
// the only evidence: an interrupted migration shows as the specs still in the old folders. It refuses with a
// store conflict when an old folder holds anything but spec files and hidden entries, or two specs would get the same path.
func PlanMigration(root string) (*Migration, error) {
	projects, err := store.Projects(root)
	if err != nil {
		return nil, NotFound(err)
	}
	m := &Migration{}
	for _, project := range projects {
		before := len(m.moves)
		for _, stage := range oldFolders {
			dir := filepath.Join(root, project, stage)
			entries, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			for _, e := range entries {
				name := e.Name()
				if strings.HasPrefix(name, ".") {
					continue // hidden entries (.DS_Store) are not specs, as Load treats them; they stay put
				}
				if !e.Type().IsRegular() || filepath.Ext(name) != ".md" {
					return nil, fail(CodeConflict, "%s/%s holds %s, which is not a spec file; migration moves only spec files. Move or remove it and run spx again",
						project, stage, name)
				}
				mv := move{project: project, stage: stage, slug: strings.TrimSuffix(name, ".md")}
				data, err := os.ReadFile(filepath.Join(dir, name))
				if err != nil {
					return nil, fail(CodeTool, "reading %s: %v", mv.from(), err)
				}
				if mv.data, err = stageData(data, stage); err != nil {
					return nil, fail(CodeConflict, "%s: %v; fix the file and run spx again", mv.from(), err)
				}
				m.moves = append(m.moves, mv)
			}
		}
		if len(m.moves) > before {
			m.Projects++
		}
	}
	if len(m.moves) == 0 {
		return nil, nil
	}
	m.Specs = len(m.moves)
	seen := map[string]string{}
	for i, mv := range m.moves {
		if other, dup := seen[mv.to()]; dup {
			return nil, fail(CodeConflict, "%s and %s would both become %s; rename one and run spx again", other, mv.from(), mv.to())
		}
		seen[mv.to()] = mv.from()
		existing, err := os.ReadFile(filepath.Join(root, mv.to()))
		switch {
		case err == nil && bytes.Equal(existing, mv.data):
			m.moves[i].resumed = true
		case err == nil:
			return nil, fail(CodeConflict, "%s and %s would both become %s; rename one and run spx again", mv.to(), mv.from(), mv.to())
		case !os.IsNotExist(err):
			return nil, fail(CodeTool, "reading %s: %v", mv.to(), err)
		}
	}
	return m, nil
}

// stageData is a spec's content with stage: set to stage, a file without frontmatter getting a
// block that holds only that.
func stageData(data []byte, stage string) ([]byte, error) {
	if closingFence(strings.Split(string(data), "\n")) < 0 {
		return append([]byte("---\nstage: "+stage+"\n---\n"), data...), nil
	}
	return SetField(data, "stage", stage)
}

// Migrate carries out m in one commit, MigrateMessage, then removes every project's
// old-layout folders that are empty or hold only an untracked .DS_Store, whether or not the project had specs to move. A
// store left half-migrated by an interrupted run is finished: the moves already made are kept.
// It refuses with a store conflict, changing nothing, when the store is not a git repo or not on main, has an
// index lock or has an uncommitted change under a project that is not part of the migration.
func Migrate(root string, m *Migration) error {
	s := Store{Root: root}
	defer s.lock()()
	if err := s.checkRepo(); err != nil {
		return err
	}
	var paths, projects []string
	for _, mv := range m.moves {
		paths = append(paths, mv.from(), mv.to())
		if !slices.Contains(projects, mv.project) {
			projects = append(projects, mv.project)
		}
	}
	extra, err := s.leftovers(m, projects)
	if err != nil {
		return err
	}
	paths = append(paths, extra...)
	// Moves an interrupted run had staged are unstaged, so the commit below takes them with the rest.
	if len(extra) > 0 {
		if _, err := s.git(append([]string{"reset", "-q", "--"}, extra...)...); err != nil {
			return fail(CodeTool, "git reset: %v", err)
		}
	}
	err = s.Apply(MigrateMessage, paths, func() error {
		for _, mv := range m.moves {
			if !mv.resumed {
				if err := os.WriteFile(filepath.Join(root, mv.to()), mv.data, 0o644); err != nil {
					return fail(CodeTool, "writing %s: %v", mv.to(), err)
				}
			}
			if err := os.Remove(filepath.Join(root, mv.from())); err != nil {
				return fail(CodeTool, "removing %s: %v", mv.from(), err)
			}
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.removeEmptyOldFolders()
	return nil
}

// removeEmptyOldFolders is best effort: the migration is already committed, and git tracks no
// empty folder.
func (s Store) removeEmptyOldFolders() {
	projects, err := store.Projects(s.Root)
	if err != nil {
		return
	}
	for _, project := range projects {
		for _, stage := range oldFolders {
			dir := filepath.Join(s.Root, project, stage)
			if info, err := os.Lstat(dir); err != nil || !info.IsDir() {
				continue
			}
			entries, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			if len(entries) == 1 && entries[0].Name() == finderFile {
				tracked, err := s.git("ls-files", "--", filepath.Join(project, stage, finderFile))
				if err == nil && tracked == "" {
					os.Remove(filepath.Join(dir, finderFile))
				}
			}
			os.Remove(dir) // fails unless empty
		}
	}
}

// leftovers checks the projects for uncommitted changes. What an interrupted migration left is
// not a change: a spec of an old folder deleted in the tree whose flat copy holds what the
// migration writes. It returns those paths, to be committed with the rest, and refuses with a store conflict on anything else.
func (s Store) leftovers(m *Migration, projects []string) ([]string, error) {
	out, err := s.gitRaw(append([]string{"status", "--porcelain", "-z", "--untracked-files=all", "--"}, projects...)...)
	if err != nil {
		return nil, fail(CodeTool, "git status: %v", err)
	}
	type entry struct{ xy, path string }
	var entries []entry
	recs := strings.Split(out, "\x00")
	for i := 0; i < len(recs); i++ {
		rec := recs[i]
		if len(rec) <= 3 {
			continue
		}
		if rec[0] == 'R' || rec[0] == 'C' {
			// A staged rename or copy is followed by its source path.
			if i+1 < len(recs) {
				i++
				if rec[0] == 'R' {
					entries = append(entries, entry{"D ", recs[i]})
				}
			}
			entries = append(entries, entry{"A ", rec[3:]})
			continue
		}
		entries = append(entries, entry{rec[:2], rec[3:]})
	}
	tolerated := map[string]bool{}
	var extra []string
	for _, e := range entries {
		dir, file := filepath.Split(e.path)
		project, stage := filepath.Split(strings.TrimSuffix(dir, "/"))
		project = strings.TrimSuffix(project, "/")
		if !strings.Contains(e.xy, "D") || !slices.Contains(oldFolders, stage) || strings.Contains(project, "/") || filepath.Ext(file) != ".md" {
			continue
		}
		old, err := s.git("show", "HEAD:"+e.path)
		if err != nil {
			continue
		}
		want, err := stageData([]byte(old+"\n"), stage)
		if err != nil {
			continue
		}
		dest := filepath.Join(project, file)
		if got, err := os.ReadFile(filepath.Join(s.Root, dest)); err == nil && bytes.Equal(bytes.TrimRight(got, "\n"), bytes.TrimRight(want, "\n")) {
			tolerated[e.path], tolerated[dest] = true, true
			extra = append(extra, e.path, dest)
		}
	}
	var dirty []string
	for _, e := range entries {
		untrackedFinder := e.xy == "??" && filepath.Base(e.path) == finderFile
		if !untrackedFinder && !tolerated[e.path] && !s.cleanPlanned(m, e.path) {
			dirty = append(dirty, e.xy+" "+e.path)
		}
	}
	if len(dirty) > 0 {
		return nil, fail(CodeConflict, "uncommitted changes in the store:\n%s", strings.Join(dirty, "\n"))
	}
	return extra, nil
}

// cleanPlanned reports whether a change at path is the migration's own: the flat copy of a spec
// already written and equal to what the migration would write.
func (s Store) cleanPlanned(m *Migration, path string) bool {
	for _, mv := range m.moves {
		if mv.to() == path && mv.resumed {
			return true
		}
	}
	return false
}
