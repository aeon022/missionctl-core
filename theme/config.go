package theme

import (
	"embed"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"
	"go.yaml.in/yaml/v4"
)

// colorOverride mirrors lipgloss.AdaptiveColor for YAML — either field left
// blank keeps that mode's default.
type colorOverride struct {
	Light string `yaml:"light"`
	Dark  string `yaml:"dark"`
}

type themeConfig struct {
	Preset     string         `yaml:"preset"`
	Blue       *colorOverride `yaml:"blue"`
	Green      *colorOverride `yaml:"green"`
	Red        *colorOverride `yaml:"red"`
	Amber      *colorOverride `yaml:"amber"`
	Muted      *colorOverride `yaml:"muted"`
	Subtle     *colorOverride `yaml:"subtle"`
	SelectedBg *colorOverride `yaml:"selected_bg"`
	SelectedFg *colorOverride `yaml:"selected_fg"`
	HoverBg    *colorOverride `yaml:"hover_bg"`
	OnAccent   *colorOverride `yaml:"on_accent"`
}

//go:embed presets/*.yaml
var presetFS embed.FS

// presets holds the built-in named palettes, keyed by lowercase filename
// without extension (e.g. "dracula"). Parsed once at package init since the
// embedded files never change at runtime.
var presets = loadPresets()

func loadPresets() map[string]themeConfig {
	entries, err := presetFS.ReadDir("presets")
	if err != nil {
		return nil
	}
	out := make(map[string]themeConfig, len(entries))
	for _, e := range entries {
		data, err := presetFS.ReadFile("presets/" + e.Name())
		if err != nil {
			continue
		}
		var cfg themeConfig
		if yaml.Unmarshal(data, &cfg) != nil {
			continue
		}
		name := strings.ToLower(strings.TrimSuffix(e.Name(), filepath.Ext(e.Name())))
		out[name] = cfg
	}
	return out
}

// loadOverrides reads ~/.config/missionctl/theme.yaml, if present, and
// resolves the palette in two tiers on top of the package defaults:
//
//  1. `preset:` — one of the built-in named palettes (currently catppuccin,
//     dracula, gruvbox, nord, one-dark, solarized, tokyo-night, ayu,
//     everforest, github, kanagawa, rose-pine, space, zen, amber, paper,
//     neon, synthwave, hologram, washi, matcha, ai, sakura, signal, and
//     terminal = your terminal's own ANSI palette), applied
//     wholesale first. An unknown/misspelled name is silently ignored, same
//     as a missing config file — not every user wants to customize.
//  2. Per-key overrides (`blue:`, `green:`, …) from the same file, applied
//     last so they win over anything the preset set — a user can pick a
//     preset and still tweak a single color.
//
// Silently does nothing when the file is missing or unreadable — same "not
// configured is not an error" convention diaryctl's notectl writeback uses.
func loadOverrides() {
	var cfg themeConfig
	if home, err := os.UserHomeDir(); err == nil {
		if data, err := os.ReadFile(filepath.Join(home, ".config", "missionctl", "theme.yaml")); err == nil {
			_ = yaml.Unmarshal(data, &cfg) // unreadable/invalid = no overrides
		}
	}
	name := strings.ToLower(cfg.Preset)
	if name == "" {
		name = DefaultPreset
	}
	preset, ok := presets[Resolve(name, time.Now())]
	if !ok { // misspelled name: behave like no preset rather than an odd palette
		preset = presets[DefaultPreset]
		name = DefaultPreset
	}
	applyConfig(preset)
	applyConfig(cfg)
	current = name
}

// Seasonal is the preset name that follows the year through the Zen variants.
const Seasonal = "zen-season"

// Resolve maps a preset name to the palette that is actually used: "zen-season" becomes
// zen-haru (Mar–May), zen-natsu (Jun–Aug), zen (autumn, Sep–Nov) or zen-fuyu (Dec–Feb);
// every other name is returned unchanged. A running TUI keeps its variant until restart.
func Resolve(name string, now time.Time) string {
	if name != Seasonal {
		return name
	}
	switch now.Month() {
	case time.March, time.April, time.May:
		return "zen-haru"
	case time.June, time.July, time.August:
		return "zen-natsu"
	case time.September, time.October, time.November:
		return "zen"
	}
	return "zen-fuyu"
}

// DefaultPreset is applied when theme.yaml names no preset (or doesn't exist):
// "terminal" — the terminal's own ANSI palette, so the suite follows whatever
// theme the terminal runs. `preset: classic` restores the original fixed
// 256-color palette.
const DefaultPreset = "terminal"

func applyConfig(cfg themeConfig) {
	apply(&Blue, cfg.Blue)
	apply(&Green, cfg.Green)
	apply(&Red, cfg.Red)
	apply(&Amber, cfg.Amber)
	apply(&Muted, cfg.Muted)
	apply(&Subtle, cfg.Subtle)
	apply(&SelectedBg, cfg.SelectedBg)
	apply(&SelectedFg, cfg.SelectedFg)
	apply(&HoverBg, cfg.HoverBg)
	apply(&OnAccent, cfg.OnAccent)
}

func apply(c *lipgloss.AdaptiveColor, o *colorOverride) {
	if o == nil {
		return
	}
	if o.Light != "" {
		c.Light = o.Light
	}
	if o.Dark != "" {
		c.Dark = o.Dark
	}
}
