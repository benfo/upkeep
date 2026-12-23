package tui

import (
	"image/color"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"upkeep/internal/apps"
	"upkeep/internal/config"
	"upkeep/internal/discovery"
	"upkeep/internal/fixtures"
	"upkeep/internal/logs"
	"upkeep/internal/ports"
	"upkeep/internal/runner"
)

// screen is a model drawn at 80x24, driven by key presses as a person would.
type screen struct {
	t *testing.T
	m *Model
	// msgs carries events and command results back to the screen once live is on.
	msgs chan tea.Msg
}

func newScreen(t *testing.T, list ...apps.App) *screen {
	t.Helper()
	project := discovery.NewProject(t.TempDir(), list, config.Default())
	store := logs.NewStore()
	r := runner.New(runner.Options{})
	r.Subscribe(store.Handle)
	sc := &screen{t: t, m: newModel(project, r, store)}
	// Settings are saved in the background; wait for that before the temp folder is removed.
	t.Cleanup(sc.m.saver.Flush)
	sc.send(tea.WindowSizeMsg{Width: 80, Height: 24})
	return sc
}

func (sc *screen) send(msg tea.Msg) {
	_, cmd := sc.m.Update(msg)
	sc.perform(cmd)
}

// press types text, or presses a named key such as "tab", "enter", "esc", "up" or "shift+up".
func (sc *screen) press(keys ...string) *screen {
	named := map[string]tea.Key{
		"tab": {Code: tea.KeyTab}, "enter": {Code: tea.KeyEnter}, "esc": {Code: tea.KeyEscape}, "up": {Code: tea.KeyUp},
		"down": {Code: tea.KeyDown}, "shift+up": {Code: tea.KeyUp, Mod: tea.ModShift}, "backspace": {Code: tea.KeyBackspace},
		"right": {Code: tea.KeyRight}, "left": {Code: tea.KeyLeft}, "home": {Code: tea.KeyHome}, "end": {Code: tea.KeyEnd}, "ctrl+w": {Code: 'w', Mod: tea.ModCtrl},
		"ctrl+l": {Code: 'l', Mod: tea.ModCtrl},
	}
	for _, k := range keys {
		if pressed, ok := named[k]; ok {
			sc.send(tea.KeyPressMsg(pressed))
			continue
		}
		for _, r := range k {
			sc.send(tea.KeyPressMsg{Code: r, Text: string(r)})
		}
	}
	return sc
}

func (sc *screen) text() string { return ansi.Strip(sc.m.View().Content) }

func (sc *screen) shows(want string) {
	sc.t.Helper()
	if !strings.Contains(sc.text(), want) {
		sc.t.Fatalf("screen lacks %q:\n%s", want, sc.text())
	}
}

func (sc *screen) lacks(unwanted string) {
	sc.t.Helper()
	if strings.Contains(sc.text(), unwanted) {
		sc.t.Fatalf("screen shows %q:\n%s", unwanted, sc.text())
	}
}

func (sc *screen) output(app apps.App, lines ...string) {
	for _, l := range lines {
		sc.m.logs.Handle(runner.Output{App: app, Line: l})
	}
}

func TestTheScreenFillsTheTerminalExactly(t *testing.T) {
	sc := newScreen(t, allApps...)
	sc.output(rs, strings.Repeat("a very long line ", 20))
	for _, wrap := range []bool{false, true} {
		sc.m.config.View.Wrap = wrap
		rows := strings.Split(sc.m.View().Content, "\n")
		if len(rows) != 24 {
			t.Fatalf("wrap %v: %d rows", wrap, len(rows))
		}
		for i, row := range rows {
			if w := ansi.StringWidth(row); w != 80 {
				t.Fatalf("wrap %v: row %d is %d wide: %q", wrap, i, w, ansi.Strip(row))
			}
		}
	}
}

func TestShowsTheSelectedServicesLogs(t *testing.T) {
	sc := newScreen(t, web, pg)
	sc.output(web, "web says hi")
	sc.output(pg, "pg says hi")

	sc.shows("frontend/apps")
	sc.shows("web says hi")
	sc.lacks("pg says hi")

	sc.press("j")
	sc.shows("pg says hi")
	sc.lacks("web says hi")

	sc.press("c")
	sc.shows("Combined · all")
	sc.shows("[web] web says hi")
	sc.shows("[pg] pg says hi")
}

func TestHelpOpensAndAnyKeyClosesIt(t *testing.T) {
	sc := newScreen(t, web)
	sc.press("?").shows("command palette")
	sc.press("x").lacks("command palette")
}

func TestFilteringTheList(t *testing.T) {
	sc := newScreen(t, allApps...)
	sc.press("/", "dash")
	sc.shows("/ dash")
	sc.shows("· 1 match")
	sc.lacks("Platform.Api.RS")
	sc.press("esc")
	sc.shows("Platform.Api.RS")
}

func TestAddingAServiceToANewPresetSavesIt(t *testing.T) {
	sc := newScreen(t, web, pg)
	sc.press("m").shows("add to a preset")
	sc.press("p", "dev")
	sc.shows("creates preset dev")
	sc.press("enter")
	sc.shows("Added web to dev")
	sc.shows("▸ dev 0/1")

	sc.m.saver.Flush()
	saved, err := config.Load(sc.m.project.Root)
	if err != nil {
		t.Fatal(err)
	}
	if ids, _ := saved.Presets.Get("dev"); !slices.Equal(ids, []string{web.ID}) {
		t.Fatalf("saved %v", ids)
	}
}

func TestPresetsExpandAndCollapseWithTheArrows(t *testing.T) {
	sc := newScreen(t, web, pg)
	sc.m.config.Presets.Set("dev", []string{web.ID, pg.ID})
	sc.press("right").shows("▾ dev")
	sc.press("right")
	if key := sc.m.listFrame().selectedKey(); key != "m:dev:"+web.ID {
		t.Fatalf("selected %q", key)
	}
	sc.press("left", "left").shows("▸ dev")
}

func TestThePaletteRunsWhatItFinds(t *testing.T) {
	sc := newScreen(t, web)
	sc.press(":", "wrap log")
	sc.shows("Settings: wrap log lines")
	sc.press("enter")
	if !sc.m.config.View.Wrap {
		t.Fatal("wrap not turned on")
	}
}

func TestSearchingTheLogsHighlightsAndCountsMatches(t *testing.T) {
	sc := newScreen(t, web)
	sc.output(web, "starting", "boom one", "fine", "boom two", "done")
	sc.press("tab", "/", "boom")
	sc.shows("/boom")
	sc.shows("· 2 matches · enter find")
	sc.press("enter")
	sc.shows("/boom · 2 of 2 matches")
	sc.press("N")
	sc.shows("/boom · 1 of 2 matches")
}

func TestVisualModeSelectsLines(t *testing.T) {
	sc := newScreen(t, web)
	sc.output(web, "one", "two", "three", "four")
	sc.press("tab", "V", "k", "k")
	sc.shows("VISUAL  3 lines")
	sc.press("esc")
	sc.lacks("VISUAL")
}

func TestQuittingWithNothingRunningStopsAtOnce(t *testing.T) {
	sc := newScreen(t, web)
	_, cmd := sc.m.Update(tea.KeyPressMsg{Code: 'q', Text: "q"})
	if !sc.m.stopping || cmd == nil {
		t.Fatal("q didn't start quitting")
	}
	sc.shows("Stopping everything upkeep started")
}

func TestDClosesTheListAndLeavesTheServicesRunning(t *testing.T) {
	site := fixtures.Script("site", "sleep")
	sc := newScreen(t, site)
	t.Cleanup(sc.m.runner.Stop)
	sc.m.runner.Start([]apps.App{site})

	_, cmd := sc.m.Update(tea.KeyPressMsg{Code: 'd', Text: "d"})
	if sc.m.leaving != 1 || sc.m.stopping {
		t.Fatalf("d left %d services running and stopping is %v", sc.m.leaving, sc.m.stopping)
	}
	if _, quits := cmd().(quitMsg); !quits {
		t.Fatal("d didn't close the list")
	}
	if !sc.m.runner.Active(site.ID) {
		t.Fatal("d stopped the service")
	}
}

func TestQuittingOffersToLeaveTheServicesRunning(t *testing.T) {
	site := fixtures.Script("site", "sleep")
	sc := newScreen(t, site)
	t.Cleanup(sc.m.runner.Stop)
	sc.m.runner.Start([]apps.App{site})

	sc.press("q").shows("Stop 1 running service and quit? y yes · d leave them running · n no")
	sc.press("d")
	if sc.m.leaving != 1 || sc.m.stopping || !sc.m.runner.Active(site.ID) {
		t.Fatalf("answering d left %d services running, stopping is %v", sc.m.leaving, sc.m.stopping)
	}
}

func TestDWithNothingRunningQuitsAsQDoes(t *testing.T) {
	sc := newScreen(t, web)
	sc.press("d")
	if !sc.m.stopping || sc.m.leaving != 0 {
		t.Fatal("d with nothing to leave running didn't quit")
	}
}

func TestTheListClosesSayingWhyWhenWhatRunsTheServicesGoesAway(t *testing.T) {
	sc := newScreen(t, web)
	_, cmd := sc.m.Update(endedMsg("stopped from elsewhere"))
	if _, quits := cmd().(tea.QuitMsg); !quits || sc.m.ended != "stopped from elsewhere" {
		t.Fatalf("the list didn't close with the reason; it has %q", sc.m.ended)
	}

	// A list that is quitting anyway has nothing to explain.
	quitting := newScreen(t, web)
	quitting.press("q")
	quitting.m.Update(endedMsg("stopped from elsewhere"))
	if quitting.m.ended != "" {
		t.Fatalf("a list that was quitting says %q", quitting.m.ended)
	}
}

func TestTheListCanBeHiddenAndResized(t *testing.T) {
	sc := newScreen(t, web)
	before := sc.m.frame().sidebarWidth
	sc.press("]")
	if sc.m.frame().sidebarWidth != before+sidebarStep {
		t.Fatal("] didn't widen the list")
	}
	sc.press("z")
	sc.lacks("Services · by folder")
	sc.press("[").shows("z shows the list first")
}

func TestTheLogsStartFreshWhenTheSelectionChangesWithoutAKey(t *testing.T) {
	sc := newScreen(t, web, pg)
	for range 40 {
		sc.output(web, "web line")
	}
	sc.press("tab", "k", "k", "pgup")
	if sc.m.log.offset == 0 {
		t.Fatal("didn't scroll back")
	}

	// As when a stopped service drops out of the running-only list and the next one is selected.
	sc.m.list.selectedKey = pg.ID
	sc.send(logsChangedMsg{})

	if sc.m.log.offset != 0 || sc.m.log.cursor != 0 {
		t.Fatalf("offset %d, cursor %d", sc.m.log.offset, sc.m.log.cursor)
	}
}

func TestAltGrCharactersCanBeTyped(t *testing.T) {
	sc := newScreen(t, web)
	sc.press("/")
	sc.send(tea.KeyPressMsg{Code: '@', Text: "@", Mod: tea.ModAlt})
	if sc.m.list.filter != "@" {
		t.Fatalf("filter %q", sc.m.list.filter)
	}
}

func TestALightBackgroundSwitchesToDeeperColours(t *testing.T) {
	sc := newScreen(t, web)
	if sc.m.theme.warn.GetForeground() != darkPalette.warn {
		t.Fatal("not the dark theme to begin with")
	}
	sc.send(tea.BackgroundColorMsg{Color: color.White})
	if sc.m.theme.warn.GetForeground() != lightPalette.warn {
		t.Fatal("still the dark theme on a white background")
	}
}

func TestTextFieldsEditInPlaceAndTakePastes(t *testing.T) {
	sc := newScreen(t, allApps...)
	sc.press("/", "dah", "left", "s")
	if sc.m.list.filter != "dash" {
		t.Fatalf("typing after ← gave %q", sc.m.list.filter)
	}
	sc.press("end", "ctrl+w")
	if sc.m.list.filter != "" {
		t.Fatalf("ctrl+w left %q", sc.m.list.filter)
	}
	sc.send(tea.PasteMsg{Content: "web"})
	if sc.m.list.filter != "web" {
		t.Fatalf("paste gave %q", sc.m.list.filter)
	}
}

func TestPastingOutsideATextFieldRunsNothing(t *testing.T) {
	sc := newScreen(t, web)
	sc.send(tea.PasteMsg{Content: "q"})
	if sc.m.confirm != nil || sc.m.stopping {
		t.Fatal("pasted q ran the quit command")
	}
}

func (sc *screen) click(x, y int) { sc.send(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft}) }

// lineOf finds the screen row and column where text is drawn.
func (sc *screen) lineOf(text string) (x, y int) {
	sc.t.Helper()
	for y, row := range strings.Split(sc.text(), "\n") {
		if i := strings.Index(row, text); i >= 0 {
			return ansi.StringWidth(row[:i]), y
		}
	}
	sc.t.Fatalf("screen lacks %q:\n%s", text, sc.text())
	return 0, 0
}

func TestOverlaysOpenOverTheScreenAndKeepTheListInView(t *testing.T) {
	sc := newScreen(t, web, pg)
	sc.send(tea.WindowSizeMsg{Width: 140, Height: 30})
	sc.press("?")
	sc.shows("command palette")
	sc.shows("Services · by folder")
}

func TestClickingASettingChangesItAndKeepsSettingsOpen(t *testing.T) {
	sc := newScreen(t, web)
	sc.press(",")
	x, y := sc.lineOf("wrap log lines")
	sc.click(x, y)
	if !sc.m.config.View.Wrap {
		t.Fatal("click didn't turn wrap on")
	}
	sc.shows("desktop notifications")

	sc.click(0, 0)
	sc.lacks("desktop notifications")
}

func TestClickingAPaletteMatchRunsIt(t *testing.T) {
	sc := newScreen(t, web)
	sc.press(":", "level")
	x, y := sc.lineOf("Settings: level")
	sc.click(x, y)
	if sc.m.log.level != logs.Warn || sc.m.overlay != noOverlay {
		t.Fatalf("level %v, overlay %v", sc.m.log.level, sc.m.overlay)
	}
}

func TestTheScreenStillFitsWithAnOverlayOpen(t *testing.T) {
	for _, keys := range []string{":", "?", ",", "m"} {
		sc := newScreen(t, allApps...)
		sc.press(keys)
		rows := strings.Split(sc.m.View().Content, "\n")
		if len(rows) != 24 {
			t.Fatalf("%s: %d rows", keys, len(rows))
		}
		for i, row := range rows {
			if w := ansi.StringWidth(row); w != 80 {
				t.Fatalf("%s: row %d is %d wide: %q", keys, i, w, ansi.Strip(row))
			}
		}
	}
}

func TestClearingTheLogsEmptiesOnlyTheOnesInView(t *testing.T) {
	sc := newScreen(t, web, pg)
	sc.output(web, "web one", "web two")
	sc.output(pg, "pg says hi")

	sc.press("ctrl+l")
	sc.shows("Cleared 2 lines")
	sc.lacks("web one")
	sc.press("ctrl+l").shows("No log lines to clear")

	sc.output(web, "web three")
	sc.shows("web three")
	sc.press("j").shows("pg says hi")

	// In combined view every service shown is cleared, here from the palette.
	sc.press("c", ":", "clear the logs", "enter")
	sc.shows("Cleared 2 lines")
	sc.lacks("pg says hi")
	sc.lacks("web three")
}

func TestClearingWithLinesSelectedKeepsWhatCameAfterThem(t *testing.T) {
	sc := newScreen(t, web, pg)
	sc.output(web, "one", "two", "three", "four", "five")
	sc.output(pg, "pg says hi")

	// The cursor starts on the newest line: move to four, then select up to three.
	sc.press("tab", "k", "V", "k", "ctrl+l")
	sc.shows("Cleared 4 lines")
	sc.shows("five")
	for _, gone := range []string{"one", "two", "three", "four", "VISUAL"} {
		sc.lacks(gone)
	}
	sc.press("tab", "j").shows("pg says hi")
}

func (sc *screen) drag(fromX, fromY, toX, toY int) {
	sc.send(tea.MouseClickMsg{X: fromX, Y: fromY, Button: tea.MouseLeft})
	sc.send(tea.MouseMotionMsg{X: toX, Y: toY, Button: tea.MouseLeft})
	sc.send(tea.MouseReleaseMsg{X: toX, Y: toY, Button: tea.MouseLeft})
}

func TestDraggingOverLogLinesSelectsThem(t *testing.T) {
	sc := newScreen(t, web)
	sc.output(web, "one", "two", "three", "four")
	_, from := sc.lineOf("two")
	_, to := sc.lineOf("four")
	sc.drag(60, from, 60, to)

	f := sc.m.frame()
	if f.selection == nil || f.selection.count() != 3 {
		t.Fatalf("selection %+v", f.selection)
	}
}

// reversedOn is what the log pane draws in reverse video on the screen row holding text.
func (sc *screen) reversedOn(text string) string {
	sc.t.Helper()
	_, y := sc.lineOf(text)
	row := strings.Split(sc.m.View().Content, "\n")[y]
	// The list's selected row is in reverse too, so only the log pane's half of the row counts.
	pane := ansi.Cut(row, sc.m.frame().logLeft, 80)
	var runs strings.Builder
	for _, found := range regexp.MustCompile(`\x1b\[[0-9;]*\b7m([^\x1b]*)`).FindAllStringSubmatch(pane, -1) {
		runs.WriteString(found[1])
	}
	return runs.String()
}

func TestDraggingAlongALogLineSelectsPartOfItToCopy(t *testing.T) {
	sc := newScreen(t, web)
	sc.output(web, "first", "up at http://localhost:3000 ok", "last")
	x, y := sc.lineOf("http://localhost:3000")
	sc.drag(x, y, x+len("http://localhost:3000")-1, y)

	if got := sc.reversedOn("up at"); got != "http://localhost:3000" {
		t.Fatalf("highlighted %q", got)
	}
	if text, what := sc.m.textToCopy(sc.m.frame(), true); text != "http://localhost:3000" || what != "21 characters" {
		t.Fatalf("copies %q, %s", text, what)
	}

	// Dragging backwards selects the same way, and esc drops it for the highlighted line.
	sc.drag(x+3, y, x, y)
	if text, _ := sc.m.textToCopy(sc.m.frame(), true); text != "http" {
		t.Fatalf("backwards copies %q", text)
	}
	sc.press("esc")
	if text, _ := sc.m.textToCopy(sc.m.frame(), true); text != "up at http://localhost:3000 ok" {
		t.Fatalf("after esc copies %q", text)
	}

	// Leaving the line selects whole lines, as before.
	sc.send(tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	sc.send(tea.MouseMotionMsg{X: x + 4, Y: y, Button: tea.MouseLeft})
	sc.send(tea.MouseMotionMsg{X: x + 4, Y: y + 1, Button: tea.MouseLeft})
	if f := sc.m.frame(); f.part != nil || f.selection == nil || f.selection.count() != 2 {
		t.Fatalf("part %+v, selection %+v", f.part, f.selection)
	}
}

func TestAPartOfALineIncludesItsTimeAndTagAndGoesWhenTheCursorMoves(t *testing.T) {
	sc := newScreen(t, web, pg)
	sc.output(web, "web says hi")
	sc.output(pg, "pg says hi")
	sc.press("c")
	x, y := sc.lineOf("[web] web says hi")
	sc.drag(x+1, y, x+8, y)
	if text, _ := sc.m.textToCopy(sc.m.frame(), true); text != "web] web" {
		t.Fatalf("copies %q", text)
	}

	sc.press("k")
	if sc.m.log.part != nil {
		t.Fatal("moving the cursor kept the part")
	}
}

func TestAPartOfAWrappedOrCutLineFollowsItsRows(t *testing.T) {
	long := strings.Repeat("0123456789", 12)
	sc := newScreen(t, web)
	sc.output(web, long)
	sc.m.config.View.Wrap = true
	f := sc.m.frame()
	x, y := sc.lineOf("0123456789")

	// From the fourth cell of the first row to the third of the second.
	sc.drag(x+3, y, x+2, y+1)
	want := long[3 : f.logWidth+3]
	if text, _ := sc.m.textToCopy(sc.m.frame(), true); text != want {
		t.Fatalf("wrapped copies %q, want %q", text, want)
	}
	rows := strings.Split(sc.m.View().Content, "\n")
	if first, second := rows[y], rows[y+1]; !strings.Contains(first, "\x1b[7m"+long[3:f.logWidth]) || !strings.Contains(second, "\x1b[7m"+long[f.logWidth:f.logWidth+3]) {
		t.Fatalf("highlight doesn't follow the rows:\n%q\n%q", first, second)
	}
	for i, row := range rows {
		if w := ansi.StringWidth(row); w != 80 {
			t.Fatalf("row %d is %d wide", i, w)
		}
	}

	// Cut to one row, a drag past its end stops at the last cell shown.
	sc.press("esc")
	sc.m.config.View.Wrap = false
	sc.drag(x+f.logWidth-3, y, 79, y)
	if text, _ := sc.m.textToCopy(sc.m.frame(), true); text != long[f.logWidth-3:f.logWidth] {
		t.Fatalf("cut copies %q", text)
	}
}

func TestDraggingTheBorderResizesTheListAndSavesIt(t *testing.T) {
	sc := newScreen(t, web)
	border := sc.m.frame().sidebarWidth - 1
	sc.drag(border, 5, border+6, 5)

	if got := sc.m.frame().sidebarWidth; got != border+7 {
		t.Fatalf("width %d, want %d", got, border+7)
	}
	sc.m.saver.Flush()
	saved, _ := config.Load(sc.m.project.Root)
	if saved.View.SidebarWidth != border+7 {
		t.Fatalf("saved %d", saved.View.SidebarWidth)
	}
}

func TestTheTabShowsProgressWhileStartingAndAnErrorAfterACrash(t *testing.T) {
	slow := fixtures.Script("slow", "sleep")
	slow.Port = fixtures.FreePort() // never opens, so it stays starting
	crash := fixtures.Script("crash", "exit", "1")
	sc := newScreen(t, slow, crash)
	defer sc.m.runner.Stop()

	sc.m.runner.Start([]apps.App{slow})
	sc.send(runnerMsg{runner.Starting{App: slow}})
	if bar := sc.m.View().ProgressBar; bar == nil || bar.State != tea.ProgressBarIndeterminate {
		t.Fatalf("while starting: %+v", bar)
	}
	if !sc.m.spinning {
		t.Fatal("the spinner isn't turning")
	}

	sc.m.runner.StopApp(slow)
	sc.m.runner.Start([]apps.App{crash})
	// Generous, because starting a process is slow when the machine is busy, as with tests run in parallel.
	deadline := time.Now().Add(30 * time.Second)
	for state, _ := sc.m.runner.State(crash.ID); !state.Failed() && time.Now().Before(deadline); state, _ = sc.m.runner.State(crash.ID) {
		time.Sleep(20 * time.Millisecond)
	}
	if bar := sc.m.View().ProgressBar; bar == nil || bar.State != tea.ProgressBarError {
		t.Fatalf("after a crash: %+v", bar)
	}
}

func TestAnEmptyListSaysWhyAndWhatFillsIt(t *testing.T) {
	sc := newScreen(t, web, pg)
	sc.m.config.View.RunningOnly = true
	sc.shows("Nothing upkeep started is")
	sc.shows(", then u lists every")

	sc.m.config.View.RunningOnly = false
	sc.press("/", "zzz")
	sc.shows(`No services match "zzz".`)

	sc.press("esc")
	sc.m.config.Hidden = []string{web.ID, pg.ID}
	sc.shows("Every service is hidden.")

	empty := newScreen(t)
	empty.shows("upkeep found no services")
}

func TestAnEmptyLogPaneSaysWhy(t *testing.T) {
	sc := newScreen(t, web)
	sc.shows("web hasn't been started.")
	sc.shows("s or enter starts it.")

	sc.press("e")
	sc.shows("No warnings or errors so far.")
	sc.press("e", "e", "c")
	sc.shows("No output from any service yet.")
}

func TestTShowsAndHidesWhenEachLineArrived(t *testing.T) {
	sc := newScreen(t, web)
	sc.output(web, "hello")
	stamp := regexp.MustCompile(`\d\d:\d\d:\d\d hello`)
	if stamp.MatchString(sc.text()) {
		t.Fatal("times shown before t")
	}
	sc.press("t")
	if !stamp.MatchString(sc.text()) || !sc.m.config.View.Timestamps {
		t.Fatalf("no time before the line:\n%s", sc.text())
	}
	sc.press("t")
	if stamp.MatchString(sc.text()) {
		t.Fatal("times still shown after a second t")
	}
}

func TestCommaOpensSettingsInSectionsAndLetterKeysChangeThem(t *testing.T) {
	sc := newScreen(t, web)
	sc.press(",")
	for _, heading := range []string{"Settings", "List", "Logs", "upkeep", "new preset from everything running"} {
		sc.shows(heading)
	}
	sc.press("e")
	if sc.m.log.level != logs.Warn {
		t.Fatal("e in Settings didn't change the level")
	}
	sc.shows("warnings and errors")
	sc.press("t")
	if !sc.m.config.View.Timestamps {
		t.Fatal("t in Settings didn't turn on line times")
	}
	sc.press(",")
	sc.lacks("restore last session")
}

func TestLowercaseVSelectsLinesLikeUppercase(t *testing.T) {
	sc := newScreen(t, web)
	sc.output(web, "one", "two")
	sc.press("tab", "v", "k")
	sc.shows("VISUAL  2 lines")
}

func TestNoLetterMeansTwoThingsAcrossTheMenus(t *testing.T) {
	sc := newScreen(t, web)
	used := map[string]string{}
	claim := func(menu string, entries []MenuEntry) {
		for _, e := range entries {
			if other, taken := used[e.Key]; taken && other != e.Label {
				t.Errorf("%s: %q means both %q and %q", menu, e.Key, other, e.Label)
			}
			used[e.Key] = e.Label
		}
	}
	_, actions := recorder()
	everything := storefront
	everything.Modes = []apps.Mode{{Name: "hosted api"}}
	everything.Scripts = []apps.Script{{Name: "build"}}
	for _, item := range []*Item{&ordersRow, &checkoutRow, &checkout, {Type: AppItem, App: everything}} {
		entries := SelectionMenu(item, menuState(), actions)
		for i := range entries {
			// Remove-from labels name the preset; one meaning all the same.
			if entries[i].Key == "x" {
				entries[i].Label = "remove from a preset"
			}
		}
		claim("m", entries)
	}
	claim("settings", sc.m.settingsMenu(sc.m.frame()))
}

func TestSwitchingModeSavesItShowsItAndRestartsARunningService(t *testing.T) {
	site := fixtures.Script("site", "sleep")
	site.Modes = []apps.Mode{{Name: "hosted api"}, {Name: "local api"}}
	sc := newScreen(t, site)
	t.Cleanup(sc.m.runner.Stop)
	sc.shows("site · hosted api")

	sc.m.runner.Start([]apps.App{site})
	sc.press("m").shows("mode")
	sc.press("v")

	sc.shows("site · local api")
	sc.shows("site runs in local api mode · restarting it")
	if got := sc.m.config.Overrides[site.ID].Mode; got != "local api" {
		t.Fatalf("saved mode: %q", got)
	}
	if got := sc.m.runner.ModeOf(site); got != "local api" {
		t.Fatalf("runner mode: %q", got)
	}
}

// writeConfig saves .upkeep.json the way an editor would, behind upkeep's back.
func (sc *screen) writeConfig(text string) {
	sc.t.Helper()
	if err := os.WriteFile(config.Path(sc.m.project.Root), []byte(text), 0o644); err != nil {
		sc.t.Fatal(err)
	}
}

func (sc *screen) readConfig() string {
	sc.t.Helper()
	sc.m.saver.Flush()
	data, err := os.ReadFile(config.Path(sc.m.project.Root))
	if err != nil {
		sc.t.Fatal(err)
	}
	return string(data)
}

func TestAnEditToTheConfigFileTakesEffectWithoutARestart(t *testing.T) {
	sc := newScreen(t, web, pg)
	sc.writeConfig(`{
		"custom": [{"id": "worker", "command": "run-worker"}],
		"overrides": {"node:web": {"modes": [{"name": "hosted api"}, {"name": "local api"}], "mode": "local api"}},
		"hidden": ["compose:pg"]
	}`)
	sc.send(configTickMsg{})

	sc.shows("Reloaded .upkeep.json")
	sc.shows("web · local api")
	sc.shows("worker")
	sc.lacks("pg")
	if app, _ := sc.m.project.Find(web.ID); sc.m.runner.ModeOf(app) != "local api" {
		t.Fatalf("runner mode: %q", sc.m.runner.ModeOf(app))
	}
}

func TestAChangeInUpkeepKeepsAnEditMadeElsewhere(t *testing.T) {
	sc := newScreen(t, web, pg)
	sc.writeConfig(`{"hidden": ["compose:pg"]}`)
	sc.press(",", "u")

	text := sc.readConfig()
	if !strings.Contains(text, `"compose:pg"`) || !strings.Contains(text, `"runningOnly": true`) {
		t.Fatalf("lost a change:\n%s", text)
	}
}

func TestABrokenConfigFileIsReportedAndTheLastSettingsKept(t *testing.T) {
	sc := newScreen(t, web, pg)
	sc.writeConfig(`{"hidden": [`)
	sc.send(configTickMsg{})
	sc.shows(".upkeep.json has a mistake")
	sc.shows("pg")

	sc.press(",", "u")
	if text := sc.readConfig(); text != `{"hidden": [` {
		t.Fatalf("wrote over the broken file:\n%s", text)
	}
}

func TestEditingTheConfigCreatesItPointedAtTheSchema(t *testing.T) {
	sc := newScreen(t, web)
	sc.press(",").shows("edit .upkeep.json")
	sc.press("f")
	if text := sc.readConfig(); !strings.Contains(text, `"$schema": "file:///`) || !strings.Contains(text, "upkeep.schema.json") {
		t.Fatalf("no schema:\n%s", text)
	}
}

func TestPickingAScriptRunsItIntoTheServicesLogAndSaysHowItEnded(t *testing.T) {
	site := fixtures.Script("site", "sleep")
	site.Scripts = []apps.Script{
		{Name: "build", Command: fixtures.Program("", "print", "compiled").Command},
		{Name: "lint", Command: fixtures.Program("", "exit", "3").Command},
	}
	sc := newScreen(t, site)
	t.Cleanup(sc.m.runner.Stop)

	sc.live()
	sc.press("m", "g").shows("scripts in site")
	sc.shows("Run lint")
	sc.press("enter")
	sc.waitFor("site: build finished in")
	sc.shows("running build:")
	sc.shows("compiled")
	if _, ok := sc.m.runner.State(site.ID); ok {
		t.Fatal("running a script started the service")
	}

	sc.press("m", "g", "lint", "enter")
	sc.waitFor("site: lint failed with code 3")
}

// live makes the screen run like Run does: the runner's events and the screen's commands come back as messages,
// one at a time, once waitFor takes them. Like a real program, an event waits until the screen takes it,
// so sending one while the screen is busy updating hangs, and fails here.
func (sc *screen) live() {
	sc.msgs = make(chan tea.Msg)
	sc.m.runner.Subscribe(func(e runner.Event) {
		if _, isOutput := e.(runner.Output); isOutput {
			return
		}
		select {
		case sc.msgs <- runnerMsg{e}:
		case <-time.After(5 * time.Second):
			sc.t.Errorf("the screen never took %T; was it sent while the screen was updating?", e)
		}
	})
}

// perform runs a command the screen returned, off its goroutine, handing back what it produces.
func (sc *screen) perform(cmd tea.Cmd) {
	if cmd == nil || sc.msgs == nil {
		return
	}
	go func() {
		switch msg := cmd().(type) {
		case nil:
		case tea.BatchMsg:
			for _, c := range msg {
				sc.perform(c)
			}
		default:
			sc.msgs <- msg
		}
	}()
}

// waitFor hands the screen its events and command results until it shows the text.
func (sc *screen) waitFor(want string) {
	sc.t.Helper()
	timeout := time.After(10 * time.Second)
	for !strings.Contains(sc.text(), want) {
		select {
		case msg := <-sc.msgs:
			sc.send(msg)
		case <-timeout:
			sc.t.Fatalf("screen never showed %q:\n%s", want, sc.text())
		}
	}
}

// composeApp is a compose service as discovery makes it, with the docker compose command its project is asked through.
func composeApp(id, file string, port int) apps.App {
	app := fixtures.App(id, apps.Compose, file)
	app.Port = port
	app.Command = []string{"docker", "compose", "-f", file, "up", "-d", app.Name}
	return app
}

func TestComposeServicesRunningElsewhereAreFoundWithoutAPort(t *testing.T) {
	worker, mailer := composeApp("compose:worker", "compose.yml", 0), composeApp("compose:mailer", "compose.yml", 0)
	queue, cache := composeApp("compose:queue", "compose.yml", 5672), composeApp("compose:cache", "compose.yml", 6379)
	other := composeApp("compose:tools:worker", "tools/compose.yml", 0)
	list := []apps.App{web, worker, mailer, queue, cache, other}

	forwarder, process, placed := ports.NewOwner(1, "wslrelay.exe"), ports.NewOwner(2, "redis-server"), ports.ContainerOwner(ports.Container{ID: "p", Name: "found-by-port"})
	busy := map[string]*ports.Owner{queue.ID: &forwarder, cache.ID: &process}
	asked := map[string]int{}
	var mu sync.Mutex
	running := func(compose []string, _ string) map[string]ports.Container {
		mu.Lock()
		asked[compose[3]]++
		mu.Unlock()
		if compose[3] != "compose.yml" {
			return nil
		}
		return map[string]ports.Container{"worker": {ID: "w", Name: "shop-worker-1"}, "mailer": {ID: "m", Name: "shop-mailer-1"}, "queue": {ID: "q", Name: "shop-queue-1"}, "cache": {ID: "c", Name: "shop-cache-1"}}
	}
	addComposeContainers(busy, list, func(id string) bool { return id == mailer.ID }, running)

	if owner := busy[worker.ID]; owner == nil || owner.Describe() != "container shop-worker-1" || !owner.Stoppable() {
		t.Errorf("worker: got %+v", owner)
	}
	if owner := busy[queue.ID]; owner.Describe() != "container shop-queue-1" {
		t.Errorf("a forwarded port with no container named should take the compose container: got %s", owner.Describe())
	}
	if busy[cache.ID] != &process {
		t.Error("a port held by another process was replaced")
	}
	for _, app := range []apps.App{web, mailer, other} {
		if _, found := busy[app.ID]; found {
			t.Errorf("%s marked as running elsewhere", app.ID)
		}
	}
	if asked["compose.yml"] != 1 || asked["tools/compose.yml"] != 1 {
		t.Errorf("each project should be asked once: %v", asked)
	}

	busy = map[string]*ports.Owner{queue.ID: placed}
	addComposeContainers(busy, []apps.App{queue}, func(string) bool { return false }, func([]string, string) map[string]ports.Container {
		t.Error("asked compose about a service a port already placed")
		return nil
	})
}

func TestDockerfileContainersLeftRunningAreFoundByName(t *testing.T) {
	image := func(id string) apps.App {
		app := fixtures.App(id, apps.Docker, "Dockerfile")
		app.Image = &apps.Image{Name: "upkeep-" + app.Name}
		return app
	}
	left, ours, stopped, taken := image("docker:left"), image("docker:ours"), image("docker:stopped"), image("docker:taken")
	process := ports.NewOwner(2, "redis-server")
	busy := map[string]*ports.Owner{taken.ID: &process}
	addImageContainers(busy, []apps.App{web, left, ours, stopped, taken}, func(id string) bool { return id == ours.ID }, func() map[string]ports.Container {
		return map[string]ports.Container{"upkeep-left": {ID: "l", Name: "upkeep-left"}, "upkeep-ours": {ID: "o", Name: "upkeep-ours"}, "upkeep-taken": {ID: "t", Name: "upkeep-taken"}}
	})
	if owner := busy[left.ID]; len(busy) != 2 || owner == nil || owner.Describe() != "container upkeep-left" || busy[taken.ID] != &process {
		t.Fatalf("got %+v", busy)
	}

	addImageContainers(busy, []apps.App{web}, func(string) bool { return false }, func() map[string]ports.Container {
		t.Error("asked Docker with no Dockerfile service to place")
		return nil
	})
}

func TestSStopsAPortlessComposeServiceRunningElsewhereAfterAsking(t *testing.T) {
	worker := composeApp("compose:worker", "compose.yml", 0)
	sc := newScreen(t, worker, web)
	sc.lacks("●")
	sc.send(busyMsg{busy: map[string]*ports.Owner{worker.ID: ports.ContainerOwner(ports.Container{ID: "w", Name: "shop-worker-1"})}})

	sc.press("j").shows("●")
	sc.shows("running in container")
	sc.shows("s stops it, after asking.")
	sc.send(tea.WindowSizeMsg{Width: 120, Height: 24})
	sc.shows("compose:worker  running in container shop-worker-1 · s stops it")
	sc.press(":").press("stop")
	sc.shows("Stop container shop-worker-1, running worker")
	sc.press("esc")

	sc.press("s").shows("Stop container shop-worker-1, which runs worker?")
	if sc.m.runner.Active(worker.ID) {
		t.Fatal("s started the service")
	}
	sc.press("n").lacks("which runs worker?")
}
