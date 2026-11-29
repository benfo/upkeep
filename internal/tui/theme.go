package tui

import (
	"image/color"

	"charm.land/lipgloss/v2"

	"upkeep/internal/logs"
)

// theme is the screen's styles, chosen for a dark or a light terminal background.
// On a dark background it uses the terminal's own 16 colours, so it follows the user's palette;
// on a light one it uses deeper shades, because the bright yellows and cyans of most palettes wash out on white.
type theme struct {
	dim, bold, inverse lipgloss.Style
	// heading is a list section's header.
	heading lipgloss.Style
	// accent marks what has focus or is being typed; ok, warn and bad are statuses; pin marks pinned services.
	accent, ok, warn, bad, pin, muted lipgloss.Style
	// match highlights search matches; badge labels a mode, such as VISUAL.
	match, badge        lipgloss.Style
	focusBorder, border color.Color
	// tags colour each service's name in combined logs.
	tags []color.Color
}

type palette struct{ accent, ok, warn, bad, pin, muted, blue, matchBg, ink color.Color }

var (
	darkPalette = palette{
		accent: lipgloss.Color("6"), ok: lipgloss.Color("2"), warn: lipgloss.Color("3"), bad: lipgloss.Color("1"),
		pin: lipgloss.Color("5"), muted: lipgloss.Color("8"), blue: lipgloss.Color("4"), matchBg: lipgloss.Color("3"), ink: lipgloss.Color("0"),
	}
	lightPalette = palette{
		accent: lipgloss.Color("#0a6e8a"), ok: lipgloss.Color("#1a7f37"), warn: lipgloss.Color("#9a6700"), bad: lipgloss.Color("#cf222e"),
		pin: lipgloss.Color("#8250df"), muted: lipgloss.Color("#6e7781"), blue: lipgloss.Color("#0550ae"), matchBg: lipgloss.Color("#ffd33d"), ink: lipgloss.Color("#1f2328"),
	}
)

func newTheme(dark bool) theme {
	p := lightPalette
	if dark {
		p = darkPalette
	}
	fg := func(c color.Color) lipgloss.Style { return plain.Foreground(c) }
	return theme{
		dim:         plain.Faint(true),
		bold:        plain.Bold(true),
		inverse:     plain.Reverse(true),
		heading:     plain.Bold(true).Foreground(p.muted),
		accent:      fg(p.accent),
		ok:          fg(p.ok),
		warn:        fg(p.warn),
		bad:         fg(p.bad),
		pin:         fg(p.pin),
		muted:       fg(p.muted),
		match:       plain.Foreground(p.ink).Background(p.matchBg),
		badge:       plain.Foreground(p.ink).Background(p.accent),
		focusBorder: p.accent,
		border:      p.muted,
		tags:        []color.Color{p.accent, p.pin, p.warn, p.ok, p.blue, p.bad},
	}
}

// level is the style a log line of that level is drawn in.
func (th theme) level(l logs.Level) lipgloss.Style {
	switch l {
	case logs.Warn:
		return th.warn
	case logs.Error:
		return th.bad
	default:
		return plain
	}
}
