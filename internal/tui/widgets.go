package tui

import (
	"fmt"
	"strings"

	"devx/internal/textfmt"
)

// Footer is the keys used most; ? lists the rest.
const Footer = "s start/stop · r restart · m menu · / filter · : commands · ? all keys · q quit"

// HelpSection is a group of keys in the help screen.
type HelpSection struct {
	Section string
	Keys    [][2]string
}

// Help lists every key, grouped; the section name sits beside its first row so headings cost no rows.
var Help = []HelpSection{
	{"Move", [][2]string{
		{"↑↓ · j k", "move in the list, or the highlighted log line"},
		{"→ l · ← h", "deeper: open a preset, into logs · back out"},
		{"tab · click · wheel", "switch pane · pick · scroll under the pointer"},
		{"pgup pgdn · ctrl+u/d", "a page · half a page"},
		{"home end · g G", "top · bottom; bottom follows new log lines"},
	}},
	{"Service", [][2]string{
		{"s · enter", "start or stop · start; yellow ●: free its port"},
		{"r", "restart (asks first for a preset)"},
		{"m", "menu: auto-restart ↻, watch ◉, hide, presets"},
		{"o", "open in browser · from the logs: in VS Code"},
		{"p · c", "pin · combined logs (only pinned ones, if any)"},
	}},
	{"Logs", [][2]string{
		{"e", "level: all → warnings and errors → errors"},
		{"/ · n N · esc", "filter list, search logs · next match · clear"},
		{"shift+↑↓ · V", "select lines · start a selection, then move"},
		{"y · Y", "copy selected or highlighted lines · screen"},
		{"shift+drag", "the terminal's own text selection"},
	}},
	{"More", [][2]string{
		{": · ctrl+p", "command palette: every service and action"},
		{"v", "view: group, sort, wrap, hidden, notifications"},
		{"z · [ ]", "hide the list · narrow or widen it"},
		{"q · ctrl+c", "quit (asks if services run) · quit now"},
	}},
}

// helpWidths are the columns the section names and keys take, with two spaces after each.
func helpWidths() (section, key int) {
	for _, h := range Help {
		section = max(section, len([]rune(h.Section)))
		for _, k := range h.Keys {
			key = max(key, len([]rune(k[0])))
		}
	}
	return section + 2, key + 2
}

func helpLines() []line {
	sectionWidth, keyWidth := helpWidths()
	var lines []line
	for _, h := range Help {
		for i, k := range h.Keys {
			section := ""
			if i == 0 {
				section = h.Section
			}
			lines = append(lines, line{styled(padRight(section, sectionWidth), bold), styled(padRight(k[0], keyWidth), fg(cyan)), unstyled(k[1])})
		}
	}
	return append(lines, line{styled("any key closes this", dim)})
}

// menuLines draws a titled list of one-key choices, with each choice's current state beside it.
func menuLines(title string, entries []MenuEntry, closeHint string) []line {
	width := 0
	for _, e := range entries {
		width = max(width, len([]rune(e.Label)))
	}
	lines := []line{{styled(title, bold)}}
	for _, e := range entries {
		lines = append(lines, line{styled(" "+e.Key+"  ", fg(cyan)), unstyled(padRight(e.Label, width) + "  "), styled(e.Value, fg(green))})
	}
	return append(lines, nil, line{styled(closeHint, dim)})
}

// confirm asks a yes/no question in the footer. yesKey is accepted alongside y/enter, so pressing q twice quits.
type confirm struct {
	message string
	yes     func()
	yesKey  string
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
	searching     string
	searchTyping  bool
	searchMatches int
}

func footerLine(f footerState) line {
	switch {
	case f.stopping:
		return line{styled("Stopping everything devx started… (Ctrl+C again to force)", dim)}
	case f.confirm != nil:
		return line{styled(f.confirm.message+" y/enter yes · any other key cancels", fg(yellow))}
	case f.prompt != nil:
		return promptLine(f.prompt)
	case f.searchTyping:
		hint := " · enter find · esc cancel"
		if f.searching != "" {
			hint = fmt.Sprintf(" · %s · enter find · esc cancel", textfmt.Plural(f.searchMatches, "match", "matches"))
		}
		return line{styled("/"+f.searching+"█", fg(cyan)), styled(hint, dim)}
	case f.selecting >= 0:
		return line{
			styled(" VISUAL ", plain.Foreground(black).Background(cyan)),
			styled(fmt.Sprintf(" %s · ↑↓ j k pgup pgdn extend · y copy · esc cancel", textfmt.Plural(f.selecting, "line")), dim),
		}
	case f.notice != "":
		return line{styled(f.notice, fg(green))}
	case f.filtering:
		return line{styled("type to filter · ↑↓ move · enter start · esc clear", dim)}
	default:
		return line{styled(Footer, dim)}
	}
}

func promptLine(p *prompt) line {
	l := line{styled(p.label+p.text+"█", fg(cyan))}
	if p.picking() {
		for i, c := range p.choices {
			style := plain
			if i == p.choice {
				style = inverse
			}
			l = append(l, styled(" "+c+" ", style))
		}
		return append(l, styled(" · ↑↓ pick · enter ok · or type a new name · esc cancel", dim))
	}
	if p.hint != nil {
		if hint := p.hint(strings.TrimSpace(p.text)); hint != "" {
			l = append(l, styled(" "+hint, fg(yellow)))
		}
	}
	return append(l, styled(" · enter ok · esc cancel", dim))
}

func padRight(text string, width int) string {
	if n := len([]rune(text)); n < width {
		return text + blank(width-n)
	}
	return text
}
