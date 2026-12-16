package store

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var oldSpecPath = regexp.MustCompile(`^(.*)/(draft|approved|started)/([^/]+\.md)$`)

// oldLayout maps a fixture written at <dir>/<stage>/<slug>.md to the flat path with stage: set
// in its frontmatter (a draft is the default and gets none).
func oldLayout(path string, data []byte) (string, []byte) {
	m := oldSpecPath.FindStringSubmatch(path)
	if m == nil {
		return path, data
	}
	text := string(data)
	if m[2] != "draft" && strings.HasPrefix(text, "---\n") && !strings.Contains(text, "\nstage:") {
		if end := strings.Index(text[4:], "\n---"); end >= 0 {
			text = text[:4+end] + "\nstage: " + m[2] + text[4+end:]
		}
	}
	return filepath.Join(m[1], m[3]), []byte(text)
}

func writeOld(path string, data []byte, perm os.FileMode) error {
	path, data = oldLayout(path, data)
	return os.WriteFile(path, data, perm)
}
