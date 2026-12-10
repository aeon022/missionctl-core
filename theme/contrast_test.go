package theme

import (
	"math"
	"strconv"
	"testing"
)

func luminance(hex string) float64 {
	var c [3]float64
	for i := range c {
		v, _ := strconv.ParseUint(hex[1+2*i:3+2*i], 16, 8)
		x := float64(v) / 255
		if x <= 0.03928 {
			c[i] = x / 12.92
		} else {
			c[i] = math.Pow((x+0.055)/1.055, 2.4)
		}
	}
	return 0.2126*c[0] + 0.7152*c[1] + 0.0722*c[2]
}

func contrast(a, b string) float64 {
	la, lb := luminance(a), luminance(b)
	if la < lb {
		la, lb = lb, la
	}
	return (la + 0.05) / (lb + 0.05)
}

// Every accent must stay readable (WCAG AA, 4.5:1) on the preset's background
// (on_accent is the background colour), muted at least 3:1. A new or edited
// preset that fails here would be unreadable in one of the two modes.
// Published third-party palettes stay faithful to their originals and are
// exempt; every palette of our own must pass.
var faithfulPresets = map[string]bool{"solarized": true, "catppuccin": true, "everforest": true, "kanagawa": true,
	"gruvbox": true, "nord": true, "one-dark": true, "tokyo-night": true, "rose-pine": true}

func TestPresetContrast(t *testing.T) {
	for name, p := range presets {
		if p.OnAccent == nil || faithfulPresets[name] {
			continue // terminal/classic: colours come from the terminal
		}
		for _, mode := range []string{"light", "dark"} {
			bg := pick(p.OnAccent, mode)
			for key, c := range map[string]*colorOverride{"blue": p.Blue, "green": p.Green, "red": p.Red, "amber": p.Amber, "muted": p.Muted} {
				fg := pick(c, mode)
				if len(fg) != 7 || len(bg) != 7 {
					continue
				}
				min := 4.5
				if key == "muted" {
					min = 3
				}
				if r := contrast(fg, bg); r < min {
					t.Errorf("%s %s %s %s on %s = %.2f (< %.1f)", name, mode, key, fg, bg, r, min)
				}
			}
		}
	}
}

func pick(c *colorOverride, mode string) string {
	if c == nil {
		return ""
	}
	if mode == "light" {
		return c.Light
	}
	return c.Dark
}
