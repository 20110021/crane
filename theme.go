package main

import (
	s "github.com/egoist/mygo/style"
	"github.com/egoist/mygo/ui"
)

// Crane's look is plain: white paper, thin lines and black ink, with no
// brand color. Ink black is the one color for actions (primary buttons,
// checked controls); red, amber and green only say how something went.
// The values follow the light and dark palettes of the XCB DESIGN.md.

// lightTheme is the theme for a light appearance.
func lightTheme() *ui.Theme {
	return &ui.Theme{
		Background:      s.Hex("#ffffff"),
		Surface:         s.Hex("#ffffff"),
		SurfaceHover:    s.Hex("#f4f4f4"),
		SurfacePressed:  s.Hex("#e5e5e5"),
		Border:          s.Hex("#e5e5e5"),
		Text:            s.Hex("#171717"),
		TextMuted:       s.Hex("#6b6b6b"),
		Accent:          s.Hex("#171717"),
		AccentHover:     s.Hex("#2e2e2e"),
		AccentPressed:   s.Hex("#000000"),
		AccentText:      s.Hex("#fafafa"),
		Danger:          s.Hex("#dc2626"),
		Warning:         s.Hex("#d97706"),
		Success:         s.Hex("#16a34a"),
		Selection:       s.RGBA(23, 23, 23, 0.14),
		Focus:           s.RGBA(23, 23, 23, 0.35),
		FocusRingWidth:  2,
		FocusRingOffset: 1,
		Inverse:         s.Hex("#171717"),
		InverseText:     s.Hex("#fafafa"),
		Scrollbar:       s.RGBA(0, 0, 0, 0.25),
		Radius:          8,
		Spacing:         4,
		FontSize:        14,
	}
}

// darkTheme is the theme for a dark appearance: near-black paper, and the
// ink-black accent turned over to near white with dark text on it.
func darkTheme() *ui.Theme {
	return &ui.Theme{
		Dark:            true,
		Background:      s.Hex("#0b0b0c"),
		Surface:         s.Hex("#0b0b0c"),
		SurfaceHover:    s.Hex("#1c1c20"),
		SurfacePressed:  s.Hex("#26262a"),
		Border:          s.Hex("#26262a"),
		Text:            s.Hex("#f4f4f5"),
		TextMuted:       s.Hex("#9a9aa2"),
		Accent:          s.Hex("#f4f4f5"),
		AccentHover:     s.Hex("#dcdce0"),
		AccentPressed:   s.Hex("#c7c7cc"),
		AccentText:      s.Hex("#111113"),
		Danger:          s.Hex("#ef4444"),
		Warning:         s.Hex("#f59e0b"),
		Success:         s.Hex("#22c55e"),
		Selection:       s.RGBA(244, 244, 245, 0.2),
		Focus:           s.RGBA(244, 244, 245, 0.4),
		FocusRingWidth:  2,
		FocusRingOffset: 1,
		Inverse:         s.Hex("#f4f4f5"),
		InverseText:     s.Hex("#111113"),
		Scrollbar:       s.RGBA(255, 255, 255, 0.3),
		Radius:          8,
		Spacing:         4,
		FontSize:        14,
	}
}

// followTheme has the window wear Crane's theme for the system's
// appearance. It follows the desktop's text size and contrast settings but
// not its accent color, which would bring back a brand color.
func followTheme() {
	c := ui.Current()
	ui.Effect(func() {
		p := c.Preferences()
		p.Accent = s.Color{}
		c.SetThemes(lightTheme().WithPreferences(p), darkTheme().WithPreferences(p))
	})
}
