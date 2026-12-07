package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

func TestHelpPopupIsClippedToANarrowTerminal(t *testing.T) {
	m := press(t, start(t, fixture(5), 30, 24), "?")
	for i, l := range strings.Split(screen(m), "\n") {
		if w := ansi.StringWidth(l); w > 30 {
			t.Errorf("row %d is %d columns wide: %q", i, w, l)
		}
	}
}
