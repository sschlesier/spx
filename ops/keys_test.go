package ops

import (
	"reflect"
	"testing"

	"spx/store"
)

func keysOf(us []UnknownKey) []string {
	var out []string
	for _, u := range us {
		out = append(out, u.Key+"="+u.Hint)
	}
	return out
}

func TestUnknownKeys(t *testing.T) {
	cases := []struct {
		name, fm string
		want     []string
	}{
		{"underscore", "depends_on: []", []string{"depends_on=depends-on"}},
		{"missing hyphen", "dependson: []", []string{"dependson=depends-on"}},
		{"no close match", "flavor: mint", []string{"flavor="}},
		{"case", "Title: x", []string{"Title=title"}},
		{"short key limit 1", "typo: x\nprio: 1\nabc: 1", []string{"abc=", "prio=", "typo=type"}},
		{"sorted", "zeta: 1\nalpha: 1", []string{"alpha=", "zeta="}},
		{"none", "title: x\ntype: bug", nil},
	}
	for _, c := range cases {
		got := keysOf(UnknownKeys([]byte("---\n" + c.fm + "\n---\n\nbody\n")))
		if !reflect.DeepEqual(got, c.want) {
			t.Errorf("%s: got %v, want %v", c.name, got, c.want)
		}
	}
}

func TestEveryKnownKeyIsKnown(t *testing.T) {
	for _, k := range KnownKeys {
		if got := UnknownKeys([]byte("---\n" + k + ": x\n---\n")); len(got) != 0 {
			t.Errorf("%s warned: %v", k, got)
		}
	}
}

func TestUnknownKeysOfUnreadableFrontmatter(t *testing.T) {
	if got := UnknownKeys([]byte("---\n: : [\n---\n")); got != nil {
		t.Errorf("got %v", got)
	}
}

func TestNewTreatsAnyCaseOfEpicAsAnEpic(t *testing.T) {
	for _, typ := range []string{"epic", "Epic", `"epic "`} {
		root := newStore(t)
		in := "---\ntitle: Big\ntype: " + typ + "\n---\n\nOutcome.\n"
		if _, err := New(root, "p", []byte(in)); err != nil {
			t.Errorf("type %s: %v", typ, err)
		}
	}
}

func TestRequireCriteriaExemptsAnyCaseOfEpic(t *testing.T) {
	for _, typ := range []string{"epic", "Epic", `"epic "`} {
		data := []byte("---\ntitle: Big\ntype: " + typ + "\n---\n\nOutcome.\n")
		if err := requireCriteria(store.Spec{Project: "p", Slug: "big"}, data, "done"); err != nil {
			t.Errorf("type %s: %v", typ, err)
		}
	}
	data := []byte("---\ntitle: T\ntype: Task\n---\n\nOutcome.\n")
	if err := requireCriteria(store.Spec{Project: "p", Slug: "t"}, data, "done"); err == nil {
		t.Error("a task with no criteria was not refused")
	}
}
