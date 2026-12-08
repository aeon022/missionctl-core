package themepicker

import (
	"strings"
	"testing"
)

// The list is longer than a small terminal: it must scroll and keep the cursor visible.
func TestViewFitsAndFollowsCursor(t *testing.T) {
	var p Picker
	p.Open()
	if len(p.names) <= rows {
		t.Skip("list fits without scrolling")
	}
	for i := range p.names {
		p.cursor = i
		v := p.View()
		if h := strings.Count(v, "\n") + 1; h > 24 {
			t.Fatalf("popup is %d lines tall", h)
		}
		if !strings.Contains(v, "▌ "+p.names[i]) {
			t.Fatalf("cursor %d (%s) scrolled out of view", i, p.names[i])
		}
	}
}
