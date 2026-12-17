package tui

import (
	"fmt"
	"slices"
	"strings"

	"upkeep/internal/textfmt"
)

// Footer is the keys used most; ? lists the rest. It is built from the key bindings.
var Footer = footerText()

// helpKeyWidth and helpColumnGap size the help's two columns: key labels, then descriptions.
const (
	helpKeyWidth  = 14
	helpColumnGap = 2
)

// helpLines draws the help: each column's sections, a heading and then one key per row, side by side.
func helpLines(th theme) []line {
	columns := make([][]line, len(helpColumns))
	width := 0
	for i, sections := range helpColumns {
		for j, section := range sections {
			if j > 0 {
				columns[i] = append(columns[i], nil)
			}
			columns[i] = append(columns[i], line{styled(section.heading, th.heading)})
			for _, b := range section.bindings {
				if b.label != "" {
					columns[i] = append(columns[i], line{styled(padRight(b.label, helpKeyWidth), th.accent), unstyled(b.does)})
				}
			}
		}
		for _, l := range columns[i] {
			width = max(width, l.width())
		}
	}

	var lines []line
	for row := range slices.Max([]int{len(columns[0]), len(columns[1])}) {
		var l line
		for i, column := range columns {
			var cell line
			if row < len(column) {
				cell = column[row]
			}
			if i < len(columns)-1 {
				cell = append(cell, unstyled(blank(width-cell.width()+helpColumnGap)))
			}
			l = append(l, cell...)
		}
		lines = append(lines, l)
	}
	return append(lines, line{styled("any key closes this", th.dim)})
}

// menuLines draws a titled list of one-key choices under their section headings, with each choice's
// current state beside it. actions line up with the lines, so a click on a line runs its entry.
func menuLines(th theme, title string, entries []MenuEntry, closeHint string) (lines []line, actions []func()) {
	width := 0
	for _, e := range entries {
		width = max(width, len([]rune(e.Label)))
	}
	add := func(l line, action func()) {
		lines = append(lines, l)
		actions = append(actions, action)
	}
	add(line{styled(title, th.bold)}, nil)
	section := ""
	for _, e := range entries {
		if e.Section != section {
			section = e.Section
			add(line{styled(section, th.heading)}, nil)
		}
		add(line{styled(" "+e.Key+"  ", th.accent), unstyled(padRight(e.Label, width) + "  "), styled(e.Value, th.ok)}, e.Run)
	}
	add(nil, nil)
	add(line{styled(closeHint, th.dim)}, nil)
	return lines, actions
}

// confirm asks a yes/no question in the footer. yesKey is accepted alongside y/enter, so pressing q twice quits.
type confirm struct {
	message string
	yes     func()
	yesKey  string
	// other is a third answer the question offers, when it has one.
	other *choice
}

// choice is an answer to a question besides yes and no: its key, what it does in a few words, and the doing.
type choice struct {
	key, label string
	run        func()
}

// hint says how to answer the question.
func (c *confirm) hint() string {
	if c.other == nil {
		return " y/enter yes · any other key cancels"
	}
	// Kept short: with the question it has to fit a terminal 80 wide.
	return fmt.Sprintf(" y yes · %s %s · n no", c.other.key, c.other.label)
}

// prompt asks for text in the footer.
type prompt struct {
	label  string
	text   string
	submit func(string)
	// hint gives extra context after the typed text, such as whether a name already exists.
	hint func(string) string
	// choices are existing values to pick with ↑↓ while nothing is typed; Enter then submits the highlighted one.
	choices []string
	choice  int
}

func (p *prompt) picking() bool { return len(p.choices) > 0 && p.text == "" }

// footerState is what the footer may show, most urgent first.
type footerState struct {
	stopping  bool
	confirm   *confirm
	prompt    *prompt
	notice    string
	filtering bool
	// selecting is the lines selected in visual mode, or -1 outside it.
	selecting int
	// searching is the log search being typed, when searchTyping.
	searching    string
	searchTyping bool
	// field is the text field being typed in, drawn with its cursor.
	field         string
	searchMatches int
}

func footerLine(th theme, f footerState) line {
	switch {
	case f.stopping:
		return line{styled("Stopping everything upkeep started… (Ctrl+C again to force)", th.dim)}
	case f.confirm != nil:
		return line{styled(f.confirm.message+f.confirm.hint(), th.warn)}
	case f.prompt != nil:
		return promptLine(th, f.prompt, f.field)
	case f.searchTyping:
		hint := " · enter find · esc cancel"
		if f.searching != "" {
			hint = fmt.Sprintf(" · %s · enter find · esc cancel", textfmt.Plural(f.searchMatches, "match", "matches"))
		}
		return line{styled("/", th.accent), unstyled(f.field), styled(hint, th.dim)}
	case f.selecting >= 0:
		return line{
			styled(" VISUAL ", th.badge),
			styled(fmt.Sprintf(" %s · ↑↓ j k pgup pgdn extend · y copy · esc cancel", textfmt.Plural(f.selecting, "line")), th.dim),
		}
	case f.notice != "":
		return line{styled(f.notice, th.ok)}
	case f.filtering:
		return line{styled("type to filter · ↑↓ move · enter start · esc clear", th.dim)}
	default:
		return line{styled(Footer, th.dim)}
	}
}

// promptLine shows the prompt's label and its text field.
func promptLine(th theme, p *prompt, field string) line {
	l := line{styled(p.label, th.accent), unstyled(field)}
	if p.picking() {
		for i, c := range p.choices {
			style := plain
			if i == p.choice {
				style = th.inverse
			}
			l = append(l, styled(" "+c+" ", style))
		}
		return append(l, styled(" · ↑↓ pick · enter ok · or type a new name · esc cancel", th.dim))
	}
	if p.hint != nil {
		if hint := p.hint(strings.TrimSpace(p.text)); hint != "" {
			l = append(l, styled(" "+hint, th.warn))
		}
	}
	return append(l, styled(" · enter ok · esc cancel", th.dim))
}

func padRight(text string, width int) string {
	if n := len([]rune(text)); n < width {
		return text + blank(width-n)
	}
	return text
}
