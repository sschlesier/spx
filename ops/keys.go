package ops

import (
	"sort"
	"strings"
)

// KnownKeys are the frontmatter keys spx reads or writes.
var KnownKeys = []string{"agent", "title", "type", "priority", "depends-on", "parent", "approved", "stage", "status", "accepted", "pr", "path"}

// UnknownKey is a frontmatter key spx does not know, with the known key it most likely meant.
type UnknownKey struct{ Key, Hint string }

// UnknownKeys lists the frontmatter keys of data that spx does not know, sorted by name. Hint is
// the closest known key, empty when none is close. Unreadable frontmatter has none.
func UnknownKeys(data []byte) []UnknownKey {
	fm, err := frontmatter(data)
	if err != nil {
		return nil
	}
	var out []UnknownKey
	for key := range fm {
		known := false
		for _, k := range KnownKeys {
			known = known || k == key
		}
		if !known {
			out = append(out, UnknownKey{key, closestKey(key)})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Key < out[j].Key })
	return out
}

// closestKey is the known key within edit distance 2 of key (1 for keys of four letters or
// fewer), ignoring case; empty when there is none.
func closestKey(key string) string {
	key = strings.ToLower(key)
	limit := 2
	if len(key) <= 4 {
		limit = 1
	}
	best, bestD := "", limit+1
	for _, k := range KnownKeys {
		if d := editDistance(key, k); d < bestD {
			best, bestD = k, d
		}
	}
	return best
}

func editDistance(a, b string) int {
	prev := make([]int, len(b)+1)
	for j := range prev {
		prev[j] = j
	}
	for i := 1; i <= len(a); i++ {
		cur := make([]int, len(b)+1)
		cur[0] = i
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i-1] == b[j-1] {
				cost = 0
			}
			cur[j] = min(prev[j]+1, cur[j-1]+1, prev[j-1]+cost)
		}
		prev = cur
	}
	return prev[len(b)]
}
