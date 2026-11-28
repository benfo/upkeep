// Package logview prints every app's output in one stream, for when devx runs without a terminal to draw in.
package logview

import (
	"fmt"
	"image/color"
	"io"
	"strings"
	"sync"

	"charm.land/lipgloss/v2"

	"devx/internal/apps"
	"devx/internal/runner"
	"devx/internal/textfmt"
)

var (
	colours = []color.Color{lipgloss.Color("6"), lipgloss.Color("5"), lipgloss.Color("3"), lipgloss.Color("2"), lipgloss.Color("4"), lipgloss.Color("1")}
	dim     = lipgloss.NewStyle().Faint(true)
	red     = lipgloss.NewStyle().Foreground(lipgloss.Color("1"))
	green   = lipgloss.NewStyle().Foreground(lipgloss.Color("2"))
	yellow  = lipgloss.NewStyle().Foreground(lipgloss.Color("3"))
	bold    = lipgloss.NewStyle().Bold(true)
)

const maxTagWidth = 24

// view tags each line with the app's name in its own colour, and prints a summary once every app has settled.
type view struct {
	out     io.Writer
	width   int
	mu      sync.Mutex
	tags    map[string]string
	pending map[string]bool
	summary []string
}

// Attach prints the runner's events to out from now on.
func Attach(r *runner.Runner, started []apps.App, out io.Writer) {
	v := &view{out: out, tags: map[string]string{}, pending: map[string]bool{}}
	for _, app := range started {
		v.width = max(v.width, len(app.Name))
		v.pending[app.ID] = true
	}
	v.width = min(v.width, maxTagWidth)
	r.Subscribe(v.handle)
}

func (v *view) handle(event runner.Event) {
	v.mu.Lock()
	defer v.mu.Unlock()
	app := event.Subject()
	tag := v.tag(app)

	switch e := event.(type) {
	case runner.Starting:
		// A dependency starts before its dependents can settle, so adding it here never comes too late.
		v.pending[app.ID] = true
		v.println(tag, dim.Render("starting "+app.ID))
	case runner.Output:
		line := e.Line
		if e.Stderr {
			line = red.Render(line)
		}
		v.println(tag, line)
	case runner.Ready:
		v.println(tag, green.Render("ready")+" "+e.URL)
		v.settle(app, fmt.Sprintf("%s %s %s", green.Render("●"), v.pad(app.Name), e.URL))
	case runner.AlreadyRunning:
		v.println(tag, yellow.Render(fmt.Sprintf("port %d is already in use, leaving it alone", app.Port)))
		v.settle(app, fmt.Sprintf("%s %s http://localhost:%d %s", yellow.Render("●"), v.pad(app.Name), app.Port, dim.Render("(already running)")))
	case runner.Exited:
		v.println(tag, red.Render("exited with code "+runner.CodeText(e.Code)))
		if v.pending[app.ID] {
			v.settle(app, fmt.Sprintf("%s %s %s", red.Render("●"), v.pad(app.Name), red.Render("exited ("+runner.CodeText(e.Code)+")")))
		}
	case runner.Restarting:
		v.println(tag, yellow.Render(fmt.Sprintf("restarting in %s (crash %d in a row)", textfmt.Seconds(e.Delay), e.Attempt)))
	case runner.GaveUp:
		v.println(tag, red.Render(fmt.Sprintf("crashed %d times in a row, not restarting again", e.Crashes+1)))
	case runner.Blocked:
		v.println(tag, red.Render("not started: "+e.Reason))
		v.settle(app, fmt.Sprintf("%s %s %s", red.Render("⊘"), v.pad(app.Name), red.Render(e.Reason)))
	}
}

// tag is made on first sight, because dependencies the runner starts weren't in the list Attach got.
func (v *view) tag(app apps.App) string {
	if tag, ok := v.tags[app.ID]; ok {
		return tag
	}
	name := app.Name
	if len(name) > v.width {
		name = name[:v.width]
	}
	style := lipgloss.NewStyle().Foreground(colours[len(v.tags)%len(colours)])
	tag := style.Render("[" + v.pad(name) + "]")
	v.tags[app.ID] = tag
	return tag
}

func (v *view) pad(name string) string { return fmt.Sprintf("%-*s", v.width, name) }

// println writes through lipgloss, which drops the colours when the output isn't a terminal.
func (v *view) println(tag, text string) { lipgloss.Fprintln(v.out, tag, text) }

func (v *view) settle(app apps.App, line string) {
	v.summary = append(v.summary, "  "+line)
	delete(v.pending, app.ID)
	if len(v.pending) == 0 {
		fmt.Fprintf(v.out, "\n%s\n%s\n%s\n\n", bold.Render("All up"), strings.Join(v.summary, "\n"), dim.Render("Ctrl+C stops everything devx started."))
	}
}
