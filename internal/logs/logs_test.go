package logs

import (
	"slices"
	"strings"
	"testing"
	"time"

	"upkeep/internal/apps"
	"upkeep/internal/fixtures"
	"upkeep/internal/runner"
)

func TestLevelOfReadsErrorsAndWarningsFromTheText(t *testing.T) {
	cases := []struct {
		text   string
		stderr bool
		want   Level
	}{
		{"fail: Microsoft.AspNetCore.Server[1] Unhandled exception", false, Error},
		{"warn: retrying connection", false, Warn},
		{"info: Now listening on http://localhost:5010", false, Info},
		// Build summaries with zero errors are info.
		{"Build succeeded. 0 Warning(s) 0 Error(s)", false, Info},
		// Plain stderr is only raised to a warning, since many tools log everything there.
		{"npm notice New minor version available", true, Warn},
	}
	for _, c := range cases {
		if got := LevelOf(c.text, c.stderr); got != c.want {
			t.Errorf("%q: got %v, want %v", c.text, got, c.want)
		}
	}
}

func TestCleanLine(t *testing.T) {
	cases := map[string]string{
		// A progress line rewritten with carriage returns keeps its last state.
		"10%\r50%\r100% done\r": "100% done",
		// Cursor movement and title sequences go; colours stay.
		"\x1b[2K\x1b[1G\x1b]0;title\x07\x1b[32mok\x1b[0m": "\x1b[32mok\x1b[0m",
		// Tabs become spaces so they can't push text past a pane's edge.
		"a\tb": "a    b",
	}
	for raw, want := range cases {
		if got := CleanLine(raw); got != want {
			t.Errorf("%q: got %q, want %q", raw, got, want)
		}
	}
}

var (
	api = fixtures.App("dotnet:Api", apps.Dotnet, "backend/Api/Api.csproj")
	web = fixtures.App("node:web", apps.Node, "frontend/web/package.json")
)

func storeWith(lines ...any) *Store {
	store := NewStore()
	for i := 0; i < len(lines); i += 2 {
		store.Handle(runner.Output{App: lines[i].(apps.App), Line: lines[i+1].(string)})
	}
	return store
}

func texts(lines []Line) []string {
	var out []string
	for _, l := range lines {
		out = append(out, l.Text)
	}
	return out
}

func TestTailReturnsLinesAtOrAboveTheLevelFromTheRequestedApps(t *testing.T) {
	store := storeWith(api, "info: up", api, "fail: boom", web, "fail: other")
	lines, total := store.Tail(map[string]bool{api.ID: true}, Error, 10, 0)
	if !slices.Equal(texts(lines), []string{"fail: boom"}) || total != 1 {
		t.Fatalf("got %v, %d", texts(lines), total)
	}
}

func TestTailSkipsTheNewestLinesByTheOffset(t *testing.T) {
	store := storeWith(api, "one", api, "two", api, "three")
	lines, _ := store.Tail(map[string]bool{api.ID: true}, Info, 2, 1)
	if !slices.Equal(texts(lines), []string{"one", "two"}) {
		t.Fatalf("got %v", texts(lines))
	}
}

func TestCountsErrorsPerAppAndResetsWhenItStartsAgain(t *testing.T) {
	store := storeWith(api, "fail: one", api, "error: two")
	if store.ErrorCount(api.ID) != 2 {
		t.Fatalf("got %d", store.ErrorCount(api.ID))
	}
	store.Handle(runner.Starting{App: api})
	if store.ErrorCount(api.ID) != 0 {
		t.Fatalf("got %d", store.ErrorCount(api.ID))
	}
}

func TestClearDropsOnlyTheGivenAppsLinesAndTheirErrorCount(t *testing.T) {
	store := storeWith(api, "fail: one", web, "fail: other", api, "two")
	if removed := store.Clear(map[string]bool{api.ID: true}); removed != 2 {
		t.Fatalf("removed %d", removed)
	}
	all := store.All(map[string]bool{api.ID: true, web.ID: true}, Info)
	if !slices.Equal(texts(all), []string{"fail: other"}) {
		t.Fatalf("left %v", texts(all))
	}
	if store.ErrorCount(api.ID) != 0 || store.ErrorCount(web.ID) != 1 {
		t.Fatalf("errors: api %d, web %d", store.ErrorCount(api.ID), store.ErrorCount(web.ID))
	}
	if store.Clear(map[string]bool{api.ID: true}) != 0 {
		t.Fatal("cleared lines from an empty log")
	}
}

func TestClearThroughCountsLinesAtTheLevelShownAndDropsOlderOnesOfAnyLevel(t *testing.T) {
	store := storeWith(api, "info: up", api, "fail: one", web, "fail: other", api, "info: busy", api, "fail: two", api, "fail: three")
	// With errors only shown, position 1 is "fail: two".
	if removed := store.ClearThrough(map[string]bool{api.ID: true}, Error, 1); removed != 4 {
		t.Fatalf("removed %d", removed)
	}
	all := store.All(map[string]bool{api.ID: true, web.ID: true}, Info)
	if !slices.Equal(texts(all), []string{"fail: other", "fail: three"}) {
		t.Fatalf("left %v", texts(all))
	}
	if store.ErrorCount(api.ID) != 1 {
		t.Fatalf("api errors: %d", store.ErrorCount(api.ID))
	}
}

func TestClearingErrorsFromBeforeTheLastStartLeavesTheCountAlone(t *testing.T) {
	store := storeWith(api, "fail: old")
	time.Sleep(2 * time.Millisecond)
	store.Handle(runner.Starting{App: api})
	store.Handle(runner.Output{App: api, Line: "fail: new"})
	// Positions: "fail: old", "starting", "fail: new".
	store.ClearThrough(map[string]bool{api.ID: true}, Info, 0)
	if store.ErrorCount(api.ID) != 1 {
		t.Fatalf("got %d", store.ErrorCount(api.ID))
	}
}

func line(text string) Line { return Line{AppID: "a", Text: text} }

func TestFindMatchesIgnoresCaseAndColourCodes(t *testing.T) {
	lines := []Line{line("Timeout calling RS"), line("ok"), line("\x1b[31mtime\x1b[0mout again")}
	if got := FindMatches(lines, "TIMEOUT"); !slices.Equal(got, []int{0, 2}) {
		t.Fatalf("got %v", got)
	}
}

func TestNextMatchStepsAndWrapsAround(t *testing.T) {
	matches := []int{2, 5, 9}
	for _, c := range []struct {
		from  int
		newer bool
		want  int
	}{{5, false, 2}, {5, true, 9}, {2, false, 9}, {9, true, 2}} {
		if got, _ := NextMatch(matches, c.from, c.newer); got != c.want {
			t.Errorf("from %d newer %v: got %d", c.from, c.newer, got)
		}
	}
}

func TestMatchAtOrBeforeStartsFromTheCursor(t *testing.T) {
	if got, _ := MatchAtOrBefore([]int{2, 5, 9}, 5); got != 5 {
		t.Fatalf("got %d", got)
	}
	if got, _ := MatchAtOrBefore([]int{2, 5, 9}, 1); got != 9 {
		t.Fatalf("got %d", got)
	}
	if _, ok := MatchAtOrBefore(nil, 1); ok {
		t.Fatal("found a match in none")
	}
}

func TestSplitOnMatchesSplitsEveryOccurrenceOut(t *testing.T) {
	want := []Part{{"a ", false}, {"Foo", true}, {" b ", false}, {"foo", true}}
	if got := SplitOnMatches("a Foo b foo", "foo"); !slices.Equal(got, want) {
		t.Fatalf("got %v", got)
	}
}

func TestRowsOfCountsVisibleWidth(t *testing.T) {
	if RowsOf(strings.Repeat("x", 25), 10) != 3 || RowsOf("\x1b[31m"+strings.Repeat("x", 10)+"\x1b[0m", 10) != 1 {
		t.Fatal("wrong row count")
	}
}

func TestFitToHeightKeepsTheNewestLinesThatFit(t *testing.T) {
	rows := func(s string) int { return RowsOf(s, 10) }
	long := strings.Repeat("x", 25)
	kept, counts := FitToHeight([]string{"old", long, "new"}, rows, 4)
	if !slices.Equal(kept, []string{long, "new"}) || !slices.Equal(counts, []int{3, 1}) {
		t.Fatalf("got %v %v", kept, counts)
	}
	huge := strings.Repeat("x", 100)
	if kept, _ := FitToHeight([]string{huge}, rows, 4); !slices.Equal(kept, []string{huge}) {
		t.Fatal("a line taller than the pane was dropped")
	}
}

func TestLineAtRowMapsARowInsideAWrappedLine(t *testing.T) {
	for row, want := range map[int]int{0: 0, 3: 1, 4: 2} {
		if got, ok := LineAtRow([]int{1, 3, 1}, row); !ok || got != want {
			t.Errorf("row %d: got %d", row, got)
		}
	}
	if _, ok := LineAtRow([]int{1, 3, 1}, 5); ok {
		t.Fatal("row past the end matched")
	}
}

func TestPlainTextDropsColourAndTagsAppsWhenSeveralAreInView(t *testing.T) {
	lines := []Line{{AppID: "dotnet:Api", Text: "\x1b[31mfail:\x1b[0m boom", Level: Error}, {AppID: "node:web", Text: "ready"}}
	if got := PlainText(lines[:1], TextOptions{NameOf: apps.ShortName}); got != "fail: boom" {
		t.Fatalf("got %q", got)
	}
	if got := PlainText(lines, TextOptions{Tagged: true, NameOf: apps.ShortName}); got != "[Api] fail: boom\n[web] ready" {
		t.Fatalf("got %q", got)
	}
}

func TestSignalsNewLinesOnceForABurst(t *testing.T) {
	store := storeWith(api, "one", api, "two", api, "three")
	select {
	case <-store.Changed():
	default:
		t.Fatal("no signal for new lines")
	}
	select {
	case <-store.Changed():
		t.Fatal("a second signal for the same burst")
	default:
	}
}

func TestLinesRecordWhenTheyArrivedAndPlainTextShowsItOnlyWhenAsked(t *testing.T) {
	before := time.Now()
	store := storeWith(api, "boom")
	line := store.All(map[string]bool{api.ID: true}, Info)[0]
	if line.At.Before(before) || time.Since(line.At) > time.Minute {
		t.Fatalf("arrived at %v", line.At)
	}

	stamped := PlainText([]Line{line}, TextOptions{Stamped: true, NameOf: apps.ShortName})
	if stamped != line.At.Format(StampFormat)+" boom" {
		t.Fatalf("stamped %q", stamped)
	}
	if plain := PlainText([]Line{line}, TextOptions{NameOf: apps.ShortName}); plain != "boom" {
		t.Fatalf("unstamped %q", plain)
	}
}

func TestNotesWhenAScriptStartsAndHowItEnded(t *testing.T) {
	store := NewStore()
	store.Handle(runner.ScriptStarted{App: api, Script: "build", Command: []string{"pnpm", "run", "build"}})
	store.Handle(runner.ScriptFinished{App: api, Script: "build", Code: 0, Took: 12300 * time.Millisecond})
	store.Handle(runner.ScriptFinished{App: api, Script: "lint", Code: 1, Took: 2340 * time.Millisecond})
	store.Handle(runner.ScriptFinished{App: api, Script: "watch", Code: 1, Stopped: true})

	lines := store.All(map[string]bool{api.ID: true}, Info)
	want := []string{"running build: pnpm run build", "build finished in 12s", "lint failed with code 1 after 2.3s", "watch stopped"}
	if !slices.Equal(texts(lines), want) {
		t.Fatalf("got %v", texts(lines))
	}
	if lines[2].Level != Error || lines[3].Level != Info {
		t.Fatalf("levels: %v, %v", lines[2].Level, lines[3].Level)
	}
}
