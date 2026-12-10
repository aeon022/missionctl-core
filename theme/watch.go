package theme

import (
	"time"

	tea "charm.land/bubbletea/v2"
)

const watchEvery = 5 * time.Second

func askBackground() tea.Msg { return tea.RequestBackgroundColor() }

// WatchCmd starts the light/dark watcher: add it to the model's Init batch and call Watch first
// thing in Update. Terminals (macOS auto appearance) can switch while a TUI keeps running.
func WatchCmd() tea.Cmd {
	return tea.Tick(watchEvery, func(time.Time) tea.Msg { return askBackground() })
}

// Watch consumes the terminal's background-color answer: it re-resolves the theme and re-arms the
// next query. Returns handled=false for every other message.
func Watch(msg tea.Msg) (cmd tea.Cmd, handled bool) {
	bg, ok := msg.(tea.BackgroundColorMsg)
	if !ok {
		return nil, false
	}
	SetDark(bg.IsDark())
	return WatchCmd(), true
}
