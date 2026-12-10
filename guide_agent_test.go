package main

import (
	"strings"
	"testing"
)

func TestGuideNamesTheAgentFieldAmongThoseSpxFills(t *testing.T) {
	got := skillGuide(false)
	if !strings.Contains(got, "`agent` is the first frontmatter line") || !strings.Contains(got, "`spx help <command>`") || !strings.Contains(got, "`spx help --brief`") || strings.Contains(got, "first frontmatter line, an instruction to run `spx help --skill`") {
		t.Errorf("guide does not describe the agent field:\n%s", got)
	}
}
