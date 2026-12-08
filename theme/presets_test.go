package theme

import "testing"

// Presets that promise both modes must set every colour in both, or a light
// terminal silently mixes in another palette.
func TestBothModePresetsAreComplete(t *testing.T) {
	for _, name := range []string{"ayu", "everforest", "github", "kanagawa", "rose-pine",
		"space", "zen", "amber", "paper", "neon", "synthwave", "hologram", "washi", "matcha", "ai", "sakura", "signal"} {
		p, ok := presets[name]
		if !ok {
			t.Fatalf("%s: preset missing", name)
		}
		for i, c := range []*colorOverride{p.Blue, p.Green, p.Red, p.Amber, p.Muted, p.Subtle, p.SelectedBg, p.SelectedFg, p.HoverBg, p.OnAccent} {
			if c == nil || len(c.Light) != 7 || len(c.Dark) != 7 {
				t.Errorf("%s: colour %d incomplete", name, i)
			}
		}
	}
}
