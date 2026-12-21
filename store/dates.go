package store

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// gitTimeout bounds each git process WithDates starts.
const gitTimeout = 10 * time.Second

// WithDates fills Created and Modified on specs from the store's git history, in place, and returns
// specs. Created is the date of the first commit that added the spec's file and Modified the date of
// the last commit that touched it, following renames; a file with uncommitted changes takes its mtime
// as Modified. The history is read in one pass, so the cost does not grow with the number of specs.
// When git is missing, fails or the store is not a repository, every date is the file's mtime. It
// writes nothing.
func WithDates(root string, specs []Spec) []Spec {
	hist, err := gitHistory(root)
	dirty := map[string]bool{}
	if err == nil {
		for _, p := range gitPaths(root, "diff", "--name-only", "--relative", "-z", "HEAD") {
			dirty[p] = true
		}
		for _, p := range gitPaths(root, "ls-files", "--others", "--exclude-standard", "-z") {
			dirty[p] = true
		}
	}
	for i := range specs {
		s := &specs[i]
		var mtime time.Time
		if info, err := os.Stat(s.Path); err == nil {
			mtime = info.ModTime()
		}
		s.Created, s.Modified = mtime, mtime
		rel, err := filepath.Rel(root, s.Path)
		if err != nil {
			continue
		}
		rel = filepath.ToSlash(rel)
		d, ok := hist[rel]
		if !ok {
			continue
		}
		s.Created, s.Modified = d.created, d.modified
		if dirty[rel] && !mtime.IsZero() {
			s.Modified = mtime
		}
	}
	return specs
}

type fileDates struct{ created, modified time.Time }

func git(root string, args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), gitTimeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, "git", append([]string{"-C", root, "-c", "core.quotepath=off"}, args...)...)
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0", "GIT_TERMINAL_PROMPT=0")
	return cmd.Output()
}

func gitPaths(root string, args ...string) []string {
	out, err := git(root, args...)
	if err != nil {
		return nil
	}
	var paths []string
	for _, p := range bytes.Split(out, []byte{0}) {
		if len(p) > 0 {
			paths = append(paths, string(p))
		}
	}
	return paths
}

// gitHistory reads the whole log once: for each path, when it was first added and last changed.
func gitHistory(root string) (map[string]fileDates, error) {
	out, err := git(root, "log", "--relative", "--name-status", "-M", "--format=@@%ct", "--", ".")
	if err != nil {
		return nil, err
	}
	// The log is newest first; replay it oldest first so a rename carries its created date forward.
	type change struct {
		when  time.Time
		lines []string
	}
	var commits []change
	for _, line := range strings.Split(string(out), "\n") {
		switch {
		case strings.HasPrefix(line, "@@"):
			sec, err := strconv.ParseInt(line[2:], 10, 64)
			if err != nil {
				return nil, err
			}
			commits = append(commits, change{when: time.Unix(sec, 0)})
		case line != "" && len(commits) > 0:
			c := &commits[len(commits)-1]
			c.lines = append(c.lines, line)
		}
	}
	hist := map[string]fileDates{}
	for i := len(commits) - 1; i >= 0; i-- {
		c := commits[i]
		for _, line := range c.lines {
			f := strings.Split(line, "\t")
			if len(f) < 2 || f[0] == "" {
				continue
			}
			path := f[len(f)-1]
			switch f[0][0] {
			case 'R', 'C':
				created := c.when
				if old, ok := hist[f[1]]; ok {
					created = old.created
				}
				if f[0][0] == 'R' {
					delete(hist, f[1])
				}
				hist[path] = fileDates{created, c.when}
			case 'D':
				if d, ok := hist[path]; ok {
					hist[path] = fileDates{d.created, c.when}
				}
			default:
				d, ok := hist[path]
				if !ok {
					d.created = c.when
				}
				hist[path] = fileDates{d.created, c.when}
			}
		}
	}
	return hist, nil
}
