package tui

import (
	"slices"
	"testing"

	"github.com/charmbracelet/x/ansi"

	"devx/internal/logs"
)

func TestHelpFitsAn80x24TerminalWithItsClosingHint(t *testing.T) {
	// The footer takes one row and the help pane's border two; border and padding take 3 of the 80 columns.
	const rows, columns = 24 - 1 - 2, 80 - 3
	lines := helpLines(newTheme(true))
	if len(lines) > rows {
		t.Fatalf("%d rows", len(lines))
	}
	for _, l := range lines {
		if l.width() > columns {
			t.Errorf("row too wide: %q", ansi.Strip(l.render(200, plain)))
		}
	}
}

func TestHelpListsEachKeyOnce(t *testing.T) {
	var keys []string
	for _, h := range Help {
		for _, k := range h.Keys {
			keys = append(keys, k[0])
		}
	}
	slices.Sort(keys)
	if len(slices.Compact(slices.Clone(keys))) != len(keys) {
		t.Fatalf("a key is listed twice: %v", keys)
	}
}

func TestFooterFits80Columns(t *testing.T) {
	if width := ansi.StringWidth(Footer); width > 80 {
		t.Fatalf("%d columns", width)
	}
}

func command(label string) PaletteCommand { return PaletteCommand{Label: label, Run: func() {}} }

var paletteCommands = []PaletteCommand{
	command("Start Platform.Api.RS"), command("Restart Platform.Api.RS"), command("Stop Platform.Dashboard"), command("Wrap long log lines"),
}

func labels(matches []PaletteMatch) []string {
	var out []string
	for _, m := range matches {
		out = append(out, m.Command.Label)
	}
	return out
}

func TestSearchCommandsListsEveryCommandInOrderWhenNothingIsTyped(t *testing.T) {
	if got := labels(SearchCommands(paletteCommands, "", 10)); !slices.Equal(got, labels(SearchCommands(paletteCommands, " ", 10))) || len(got) != 4 || got[0] != "Start Platform.Api.RS" {
		t.Fatalf("got %v", got)
	}
}

func TestSearchCommandsFindsCommandsFromAbbreviations(t *testing.T) {
	if got := labels(SearchCommands(paletteCommands, "rest rs", 10)); len(got) == 0 || got[0] != "Restart Platform.Api.RS" {
		t.Fatalf("got %v", got)
	}
	if got := labels(SearchCommands(paletteCommands, "rs rest", 10)); len(got) == 0 || got[0] != "Restart Platform.Api.RS" {
		t.Fatalf("words in any order: got %v", got)
	}
}

func TestSearchCommandsMarksTheMatchedCharacters(t *testing.T) {
	matches := SearchCommands(paletteCommands, "wrap", 10)
	if len(matches) == 0 || !slices.Equal(matches[0].Parts[:2], []logs.Part{{Text: "W", Match: true}, {Text: "r", Match: true}}) {
		t.Fatalf("got %+v", matches)
	}
}

func TestLineRenderCutsWithAnEllipsisAndPads(t *testing.T) {
	l := line{unstyled("hello "), styled("world", newTheme(true).bold)}
	if got := ansi.Strip(l.render(8, plain)); got != "hello w…" {
		t.Fatalf("got %q", got)
	}
	if got := ansi.Strip(l.render(14, plain)); got != "hello world   " {
		t.Fatalf("got %q", got)
	}
}
