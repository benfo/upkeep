package tui

import (
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/charmbracelet/x/ansi"
)

// Colours, as the terminal's own 16-colour palette so they follow its theme.
var (
	black   = lipgloss.Color("0")
	red     = lipgloss.Color("1")
	green   = lipgloss.Color("2")
	yellow  = lipgloss.Color("3")
	blue    = lipgloss.Color("4")
	magenta = lipgloss.Color("5")
	cyan    = lipgloss.Color("6")
	gray    = lipgloss.Color("8")

	plain    = lipgloss.NewStyle()
	dim      = plain.Faint(true)
	bold     = plain.Bold(true)
	inverse  = plain.Reverse(true)
	fg       = func(c lipgloss.Color) lipgloss.Style { return plain.Foreground(c) }
	tagStyle = []lipgloss.Color{cyan, magenta, yellow, green, blue, red}
)

const reset = "\x1b[0m"

// span is a run of text in one style.
type span struct {
	text  string
	style lipgloss.Style
}

func styled(text string, style lipgloss.Style) span { return span{text, style} }
func unstyled(text string) span                     { return span{text, plain} }

// line is a row of styled spans.
type line []span

func (l line) width() int {
	total := 0
	for _, sp := range l {
		total += ansi.StringWidth(sp.text)
	}
	return total
}

// render draws the line in exactly width columns, cut with … when it doesn't fit.
// base is laid under every span, such as inverse for the selected row.
func (l line) render(width int, base lipgloss.Style) string {
	if width <= 0 {
		return ""
	}
	spans := l
	if l.width() > width {
		spans = l.cut(width - 1)
		spans = append(spans, styled("…", plain))
	}
	var b strings.Builder
	for _, sp := range spans {
		if sp.text != "" {
			b.WriteString(sp.style.Inherit(base).Render(sp.text))
		}
	}
	return pad(b.String(), width)
}

// cut keeps the first width columns.
func (l line) cut(width int) line {
	var kept line
	left := width
	for _, sp := range l {
		w := ansi.StringWidth(sp.text)
		if w <= left {
			kept = append(kept, sp)
			left -= w
			continue
		}
		if left > 0 {
			kept = append(kept, span{ansi.Truncate(sp.text, left, ""), sp.style})
		}
		break
	}
	return kept
}

// pad fills a rendered row with spaces up to width columns, ending any style it left open.
func pad(rendered string, width int) string {
	if gap := width - ansi.StringWidth(rendered); gap > 0 {
		return rendered + reset + strings.Repeat(" ", gap)
	}
	return rendered + reset
}

// blank is an empty row width columns wide.
func blank(width int) string { return strings.Repeat(" ", max(width, 0)) }

// box draws content inside a rounded border of the given size, with one column of padding on the left.
// Content rows are padded or clipped to the width-3 columns inside.
func box(width, height int, border lipgloss.Color, content []string) []string {
	style := fg(border)
	inner := width - 2
	rows := make([]string, 0, height)
	rows = append(rows, style.Render("╭"+strings.Repeat("─", inner)+"╮"))
	side := style.Render("│")
	for i := range height - 2 {
		row := blank(inner - 1)
		if i < len(content) {
			row = pad(ansi.Truncate(content[i], inner-1, ""), inner-1)
		}
		rows = append(rows, side+" "+row+side)
	}
	return append(rows, style.Render("╰"+strings.Repeat("─", inner)+"╯"))
}

// besideEachOther joins two columns of rows side by side.
func besideEachOther(left, right []string) []string {
	rows := make([]string, max(len(left), len(right)))
	for i := range rows {
		if i < len(left) {
			rows[i] = left[i]
		}
		if i < len(right) {
			rows[i] += right[i]
		}
	}
	return rows
}

// scrollbar is a one-column track with a thumb sized and placed by how much of total is on screen. Blank when it all fits.
func scrollbar(height, total, start int) []string {
	cells := make([]string, height)
	if total <= height {
		for i := range cells {
			cells[i] = " "
		}
		return cells
	}
	thumb := max(1, roundDiv(height*height, total))
	top := roundDiv((height-thumb)*start, total-height)
	for i := range cells {
		if i >= top && i < top+thumb {
			cells[i] = fg(cyan).Render("┃")
		} else {
			cells[i] = dim.Render("│")
		}
	}
	return cells
}

func roundDiv(a, b int) int { return (2*a + b) / (2 * b) }
