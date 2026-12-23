// Package tui is upkeep's full-screen service list and log viewer.
package tui

import (
	"fmt"
	"os"
	"sync"
	"time"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"

	"upkeep/internal/apps"
	"upkeep/internal/config"
	"upkeep/internal/desktop"
	"upkeep/internal/discovery"
	"upkeep/internal/logs"
	"upkeep/internal/ports"
	"upkeep/internal/runner"
	"upkeep/internal/textfmt"
)

const (
	// frameRate is the most redraws a second, however fast log lines arrive.
	frameRate = 30
	// recheckEvery is how often ports are checked for processes upkeep didn't start;
	// dotnet watch and nodemon also swap the server process without upkeep seeing it.
	recheckEvery = 3 * time.Second
	noticeFor    = 4 * time.Second
	// slowStart is how long a start takes to get a "ready" notification, since you've probably switched away.
	slowStart = 10 * time.Second
)

type pane int

const (
	listPane pane = iota
	logsPane
)

type overlay int

const (
	noOverlay overlay = iota
	helpOverlay
	settingsOverlay
	menuOverlay
	paletteOverlay
)

// listState is the service list's state that isn't saved.
type listState struct {
	filter    string
	filtering bool
	// selectedKey is the selected row by identity, so it stays put when sorting or filtering moves rows around.
	selectedKey string
	expanded    map[string]bool
	showHidden  bool
}

// logState is the log pane's state.
type logState struct {
	combined bool
	pinned   map[string]bool
	level    logs.Level
	// offset is how many of the newest lines are scrolled past.
	offset int
	// cursor is the highlighted line, counted up from the newest line on screen.
	cursor int
	// anchor is where a selection started, as a position among all lines in view (oldest is 0); -1 for none.
	anchor int
	// visual is V's mode: the selection grows with plain arrows until it's copied or cancelled.
	visual bool
	// part is the run of one line selected by dragging along it, instead of whole lines; nil for none.
	part *linePart
	// search is text searched for in the logs; matches stay highlighted until Esc.
	search       string
	searchTyping bool
	// jumpTarget is a line to highlight once the scroll that brings it on screen is drawn; -1 for none.
	jumpTarget int
}

// Model is the whole screen's state. Runner events arrive as messages, so everything runs on Bubble Tea's one goroutine.
type Model struct {
	project *discovery.Project
	runner  runner.Service
	logs    *logs.Store
	saver   *config.Saver
	config  config.Config
	theme   theme
	// tagIndex gives each service its colour in combined logs.
	tagIndex map[string]int

	width, height int
	focus         pane
	overlay       overlay
	palette       struct {
		query string
		index int
		// scope, when set, gives the only commands offered, such as one service's scripts, under title.
		scope func() []PaletteCommand
		title string
	}
	list    listState
	log     logState
	confirm *confirm
	// editor is the text field for whichever of the filter, search, prompt or palette is being typed in.
	editor    editor
	prompt    *prompt
	notice    string
	noticeSeq int
	stopping  bool
	// forced is set by a second Ctrl+C, which quits without waiting for services to stop.
	forced bool
	// leaving is how many services d left running when it closed the list; 0 when it didn't.
	leaving int
	// ended says why whatever runs the services went away, which closes the list.
	ended string

	// busy holds apps upkeep isn't running that run anyway: their port answers, or their compose service is up.
	// Each has the process or container behind it where the OS or Docker can say.
	busy map[string]*ports.Owner
	// listener is the pid serving the selected app's port: the server itself rather than the dotnet run or npm wrapper.
	listener struct{ port, pid int }
	// terminalFocused decides whether to send desktop notifications.
	terminalFocused bool
	// focusReported is set once the terminal has sent a focus report, after which its reports are trusted.
	focusReported bool
	startedAt     map[string]time.Time
	drag          drag
	// spinner turns beside starting services while any are starting.
	spinner   spinner.Model
	spinning  bool
	lastClick struct {
		key string
		at  time.Time
	}
	matches matchCache
	// drawnSelection is the selected row when the screen was last updated, to notice the selection changing
	// however it changed: by a key, or by a service stopping and dropping out of the list.
	drawnSelection string

	// cmds collects what this update wants run, so actions needn't pass commands back up.
	cmds []tea.Cmd
}

type (
	runnerMsg struct{ event runner.Event }
	// logsChangedMsg says new log lines arrived.
	logsChangedMsg struct{}
	busyMsg        struct {
		busy      map[string]*ports.Owner
		scheduled bool
	}
	busyTickMsg     struct{}
	listenerMsg     struct{ port, pid int }
	listenerTickMsg struct{}
	noticeMsg       string
	noticeOverMsg   int
	// portFreedMsg reports stopping whatever held a port, after which ports are checked again.
	portFreedMsg string
	quitMsg      struct{}
	// endedMsg says whatever runs the services has gone, and why.
	endedMsg string
)

// Run shows the screen, starts the initial apps, and returns the exit code when the screen closes.
// store holds the services' output and is kept up to date by whoever made it. ended, when set, gives the
// reason once whatever runs the services has gone away, which closes the screen.
func Run(project *discovery.Project, r runner.Service, store *logs.Store, initial []apps.App, ended <-chan string) int {
	model := newModel(project, r, store)

	program := tea.NewProgram(model, tea.WithFPS(frameRate))
	go func() {
		for range store.Changed() {
			program.Send(logsChangedMsg{})
			time.Sleep(time.Second / frameRate)
		}
	}()
	r.Subscribe(func(event runner.Event) {
		// Output is read from the store on each redraw; only state changes need the model.
		if _, isOutput := event.(runner.Output); !isOutput {
			program.Send(runnerMsg{event})
		}
	})
	if ended != nil {
		go func() { program.Send(endedMsg(<-ended)) }()
	}
	go r.Start(initial)

	final, err := program.Run()
	os.Stdout.WriteString(desktop.TitleSequence(""))
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	switch closed := final.(*Model); {
	case closed.forced:
		return 130
	case closed.ended != "":
		fmt.Fprintln(os.Stderr, closed.ended)
		return 1
	case closed.leaving > 0:
		fmt.Printf("Left %s running in the background. `up` opens the list again; `up stop` stops them.\n", textfmt.Plural(closed.leaving, "service"))
	}
	return 0
}

func newModel(project *discovery.Project, r runner.Service, store *logs.Store) *Model {
	tagIndex := map[string]int{}
	for i, app := range project.Apps {
		tagIndex[app.ID] = i
	}
	return &Model{
		project:         project,
		runner:          r,
		logs:            store,
		saver:           config.NewSaver(project.Root),
		config:          project.Config.Clone(),
		theme:           newTheme(true),
		tagIndex:        tagIndex,
		list:            listState{expanded: map[string]bool{}},
		log:             logState{pinned: map[string]bool{}, anchor: -1, jumpTarget: -1},
		busy:            map[string]*ports.Owner{},
		terminalFocused: true,
		editor:          newEditor(),
		spinner:         spinner.New(spinner.WithSpinner(spinner.MiniDot)),
		startedAt:       map[string]time.Time{},
	}
}

func (m *Model) Init() tea.Cmd {
	// Services may already be starting when the list opens on ones left running.
	if m.activity().starting > 0 {
		m.startSpinner()
	}
	started := m.cmds
	m.cmds = nil
	// The answer picks the theme: the deeper colours suit a light background.
	return tea.Batch(append(started, tea.RequestBackgroundColor, m.checkBusy(true), tea.Tick(recheckEvery, func(time.Time) tea.Msg { return listenerTickMsg{} }), configTick())...)
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case tea.KeyPressMsg:
		m.handleKey(keyOf(msg))
	case tea.PasteMsg:
		// Pasted text only means something in a text field; elsewhere its characters would run as commands.
		if m.typing() {
			m.handleKey(key{msg: msg})
		}
	case tea.MouseWheelMsg:
		m.handleWheel(msg.Mouse())
	case tea.MouseClickMsg:
		m.handleClick(msg.Mouse())
	case tea.MouseMotionMsg:
		m.handleMotion(msg.Mouse())
	case tea.MouseReleaseMsg:
		m.handleRelease()
	case tea.BackgroundColorMsg:
		m.theme = newTheme(msg.IsDark())
	case spinner.TickMsg:
		m.spin(msg)
	case tea.FocusMsg:
		m.terminalFocused, m.focusReported = true, true
	case tea.BlurMsg:
		m.terminalFocused, m.focusReported = false, true
	case runnerMsg:
		m.handleEvent(msg.event)
	case logsChangedMsg:
		// Nothing to change: the screen redraws from the store.
	case busyMsg:
		m.busy = msg.busy
		if msg.scheduled {
			m.do(tea.Tick(recheckEvery, func(time.Time) tea.Msg { return busyTickMsg{} }))
		}
	case busyTickMsg:
		m.do(m.checkBusy(true))
	case configTickMsg:
		m.syncConfig()
		m.do(configTick())
	case listenerTickMsg:
		m.do(m.findListener(m.listener.port), tea.Tick(recheckEvery, func(time.Time) tea.Msg { return listenerTickMsg{} }))
	case listenerMsg:
		if msg.port == m.listener.port {
			m.listener.pid = msg.pid
		}
	case noticeMsg:
		m.showNotice(string(msg))
	case noticeOverMsg:
		if int(msg) == m.noticeSeq {
			m.notice = ""
		}
	case portFreedMsg:
		m.showNotice(string(msg))
		m.do(m.checkBusy(false))
	case quitMsg:
		return m, tea.Quit
	case endedMsg:
		// When the list is closing anyway there is nothing to explain.
		if !m.stopping && m.leaving == 0 {
			m.ended = string(msg)
		}
		return m, tea.Quit
	default:
		// The text field's own messages, such as text pasted with ctrl+v.
		if m.typing() {
			m.typeInto(key{msg: msg})
		}
	}

	if m.forced {
		return m, tea.Quit
	}
	m.afterUpdate()
	cmds := m.cmds
	m.cmds = nil
	return m, tea.Batch(cmds...)
}

// afterUpdate does what follows from the new state: a fresh view of the newly selected service's logs,
// settling a jump into the logs, and which pid serves the selected service.
func (m *Model) afterUpdate() {
	if selected := m.listFrame().selectedKey(); selected != m.drawnSelection {
		m.drawnSelection = selected
		if !m.log.combined {
			m.log.offset = 0
		}
		m.resetLogCursor()
	}
	m.settleJump()

	if port := m.servingPort(m.frame()); port != m.listener.port {
		m.listener = struct{ port, pid int }{port, 0}
		m.do(m.findListener(port))
	}
}

// do queues commands to run after this update.
func (m *Model) do(cmds ...tea.Cmd) { m.cmds = append(m.cmds, cmds...) }

// async runs work off the screen's goroutine, such as starting or stopping apps.
func async(work func()) { go work() }

// configTickMsg is the regular look at whether .upkeep.json was changed elsewhere.
type configTickMsg struct{}

// configCheckEvery is how soon an edit to .upkeep.json takes effect.
const configCheckEvery = time.Second

func configTick() tea.Cmd {
	return tea.Tick(configCheckEvery, func(time.Time) tea.Msg { return configTickMsg{} })
}

// showNotice puts a short message in the footer that clears itself after a few seconds.
func (m *Model) showNotice(message string) {
	m.notice = message
	m.noticeSeq++
	seq := m.noticeSeq
	m.do(tea.Tick(noticeFor, func(time.Time) tea.Msg { return noticeOverMsg(seq) }))
}

func (m *Model) noticef(format string, args ...any) { m.showNotice(fmt.Sprintf(format, args...)) }

// updateConfig changes the settings and saves them, on top of any change made to the file elsewhere.
func (m *Model) updateConfig(change func(*config.Config)) {
	m.syncConfig()
	change(&m.config)
	m.saver.Save(m.config)
}

func (m *Model) setView(change func(*config.View)) {
	m.updateConfig(func(c *config.Config) { change(&c.View) })
}

// handleEvent tells you what happened to a service: in the footer, and on the desktop when you're looking elsewhere.
func (m *Model) handleEvent(event runner.Event) {
	app := event.Subject()
	name := app.Short()
	switch e := event.(type) {
	case runner.Starting:
		m.startSpinner()
		now := time.Now()
		m.startedAt[app.ID] = now
		m.updateConfig(func(c *config.Config) { c.RecordStart(app.ID, now.UnixMilli()) })
	case runner.Ready:
		started, ok := m.startedAt[app.ID]
		if took := time.Since(started); ok && took >= slowStart {
			detail := fmt.Sprintf("Took %ds", int(took.Round(time.Second).Seconds()))
			if e.URL != "" {
				detail += " · " + e.URL
			}
			m.tellDesktop(name+" is ready", detail)
		}
	case runner.Exited:
		if e.Code == 0 {
			return
		}
		code := runner.CodeText(e.Code)
		m.noticef("%s exited with code %s · e for errors · r starts it again", name, code)
		m.tellDesktop(name+" crashed", "Exited with code "+code)
	case runner.AlreadyRunning:
		port := app.Port
		m.do(func() tea.Msg {
			holder, hint := "another process", ""
			if owner := ports.FindOwners([]int{port})[port]; owner != nil {
				holder = owner.Describe()
				if owner.Stoppable() {
					hint = " · s stops it"
				}
			}
			return noticeMsg(fmt.Sprintf("%s not started: :%d is held by %s%s", name, port, holder, hint))
		})
	case runner.Blocked:
		m.noticef("%s not started: %s", name, e.Reason)
		m.tellDesktop(name+" didn't start", e.Reason)
	case runner.ScriptStarted:
		m.noticef("Running %s in %s · its output is in %s's log", e.Script, name, name)
	case runner.ScriptFinished:
		hint := ""
		if e.Failed() {
			hint = " · its log has the output"
		}
		m.noticef("%s: %s%s", name, e.Outcome(), hint)
		if !e.Stopped && e.Took >= slowStart {
			m.tellDesktop(name+": "+e.Script+map[bool]string{true: " failed", false: " finished"}[e.Failed()], e.Outcome())
		}
	}
}

// tellDesktop notifies only when you're looking elsewhere; on screen the notice and dots say it already.
func (m *Model) tellDesktop(title, message string) {
	focused := m.terminalFocused
	// Until the terminal has sent a focus report, as some never do, ask the OS where the user is looking.
	if asked, known := desktop.TerminalFocused(); known && !m.focusReported {
		focused = asked
	}
	if !focused && m.config.View.Notify {
		desktop.Notify(title, message)
	}
}

// checkBusy finds apps upkeep isn't running that run anyway. Only the scheduled check schedules the next.
func (m *Model) checkBusy(scheduled bool) tea.Cmd {
	list, r := m.project.Apps, m.runner
	return func() tea.Msg {
		// Probed all at once: a closed port can take the whole probe timeout to answer.
		open := make([]bool, len(list))
		var wg sync.WaitGroup
		for i, app := range list {
			if app.Port != 0 && !r.Active(app.ID) {
				wg.Go(func() { open[i] = ports.IsOpen(app.Port) })
			}
		}
		wg.Wait()
		var taken []apps.App
		var wanted []int
		for i, app := range list {
			if open[i] {
				taken = append(taken, app)
				wanted = append(wanted, app.Port)
			}
		}
		owners := ports.FindOwners(wanted)
		busy := map[string]*ports.Owner{}
		for _, app := range taken {
			busy[app.ID] = owners[app.Port]
		}
		addComposeContainers(busy, list, r.Active, ports.ComposeContainers)
		addImageContainers(busy, list, r.Active, ports.NamedContainers)
		return busyMsg{busy: busy, scheduled: scheduled}
	}
}

// addComposeContainers marks the compose services running in containers upkeep didn't start. Ports find most of them,
// but a service needn't publish one, so each compose project is asked which of its services run.
func addComposeContainers(busy map[string]*ports.Owner, list []apps.App, active func(id string) bool, running func(compose []string, dir string) map[string]ports.Container) {
	// unplaced are the compose apps no port has tied to a container or to another process.
	var unplaced []apps.App
	for _, app := range list {
		owner := busy[app.ID]
		if app.ComposeBase() != nil && !active(app.ID) && unplacedOwner(owner) {
			unplaced = append(unplaced, app)
		}
	}

	file := func(app apps.App) string { return app.ComposeBase()[3] }
	projects := map[string]map[string]ports.Container{}
	var mu sync.Mutex
	var wg sync.WaitGroup
	for _, app := range unplaced {
		if _, asked := projects[file(app)]; asked {
			continue
		}
		projects[file(app)] = nil
		wg.Go(func() {
			containers := running(app.ComposeBase(), app.Cwd)
			mu.Lock()
			projects[file(app)] = containers
			mu.Unlock()
		})
	}
	wg.Wait()

	for _, app := range unplaced {
		if container, ok := projects[file(app)][app.Name]; ok {
			busy[app.ID] = ports.ContainerOwner(container)
		}
	}
}

// unplacedOwner reports whether nothing is known to hold the app's port, or only that Docker does.
func unplacedOwner(owner *ports.Owner) bool {
	return owner == nil || owner.Docker && owner.Container == nil
}

// addImageContainers marks the Dockerfile services whose container runs without upkeep following it,
// such as one left behind when upkeep was killed.
func addImageContainers(busy map[string]*ports.Owner, list []apps.App, active func(id string) bool, running func() map[string]ports.Container) {
	var containers map[string]ports.Container
	for _, app := range list {
		if app.Kind != apps.Docker || active(app.ID) || !unplacedOwner(busy[app.ID]) {
			continue
		}
		if containers == nil {
			containers = running()
		}
		if container, ok := containers[app.Image.Name]; ok {
			busy[app.ID] = ports.ContainerOwner(container)
		}
	}
}

// findListener looks up the pid listening on the port, leaving Docker's forwarders out.
func (m *Model) findListener(port int) tea.Cmd {
	if port == 0 {
		return nil
	}
	return func() tea.Msg {
		pid := 0
		if owner := ports.FindOwners([]int{port})[port]; owner != nil && !owner.Docker {
			pid = owner.PID
		}
		return listenerMsg{port: port, pid: pid}
	}
}
