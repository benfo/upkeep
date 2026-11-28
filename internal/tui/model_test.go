package tui

import (
	"image/color"
	"slices"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"github.com/charmbracelet/x/ansi"

	"devx/internal/apps"
	"devx/internal/config"
	"devx/internal/discovery"
	"devx/internal/fixtures"
	"devx/internal/logs"
	"devx/internal/runner"
)

// screen is a model drawn at 80x24, driven by key presses as a person would.
type screen struct {
	t *testing.T
	m *Model
}

func newScreen(t *testing.T, list ...apps.App) *screen {
	t.Helper()
	project := &discovery.Project{Root: t.TempDir(), Apps: list, Config: config.Default()}
	store := logs.NewStore()
	r := runner.New(runner.Options{})
	r.Subscribe(store.Handle)
	sc := &screen{t: t, m: newModel(project, r, store)}
	sc.send(tea.WindowSizeMsg{Width: 80, Height: 24})
	return sc
}

func (sc *screen) send(msg tea.Msg) { sc.m.Update(msg) }

// press types text, or presses a named key such as "tab", "enter", "esc", "up" or "shift+up".
func (sc *screen) press(keys ...string) *screen {
	named := map[string]tea.Key{
		"tab": {Code: tea.KeyTab}, "enter": {Code: tea.KeyEnter}, "esc": {Code: tea.KeyEscape}, "up": {Code: tea.KeyUp},
		"down": {Code: tea.KeyDown}, "shift+up": {Code: tea.KeyUp, Mod: tea.ModShift}, "backspace": {Code: tea.KeyBackspace},
		"right": {Code: tea.KeyRight}, "left": {Code: tea.KeyLeft}, "home": {Code: tea.KeyHome}, "end": {Code: tea.KeyEnd}, "ctrl+w": {Code: 'w', Mod: tea.ModCtrl},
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
	sc.press("?").shows("command palette: every service and action")
	sc.press("x").lacks("command palette: every service and action")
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
	sc.shows("View: wrap log lines")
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
	sc.shows("Stopping everything devx started")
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
	sc.shows("command palette: every service and action")
	sc.shows("Services · by folder")
}

func TestClickingAViewMenuEntryChangesItAndKeepsTheMenuOpen(t *testing.T) {
	sc := newScreen(t, web)
	sc.press("v")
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
	x, y := sc.lineOf("Cycle the log level")
	sc.click(x, y)
	if sc.m.log.level != logs.Warn || sc.m.overlay != noOverlay {
		t.Fatalf("level %v, overlay %v", sc.m.log.level, sc.m.overlay)
	}
}

func TestTheScreenStillFitsWithAnOverlayOpen(t *testing.T) {
	for _, keys := range []string{":", "?", "v", "m"} {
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
	deadline := time.Now().Add(5 * time.Second)
	for state, _ := sc.m.runner.State(crash.ID); !state.Failed() && time.Now().Before(deadline); state, _ = sc.m.runner.State(crash.ID) {
		time.Sleep(20 * time.Millisecond)
	}
	if bar := sc.m.View().ProgressBar; bar == nil || bar.State != tea.ProgressBarError {
		t.Fatalf("after a crash: %+v", bar)
	}
}
