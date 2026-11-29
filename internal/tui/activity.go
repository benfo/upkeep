package tui

import (
	"fmt"
	"path/filepath"
	"strings"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

// activity counts the services in each state that the tab and the spinner report on.
type activity struct{ starting, up, failed int }

func (m *Model) activity() activity {
	var a activity
	for _, app := range m.project.Apps {
		state, ok := m.runner.State(app.ID)
		switch {
		case !ok:
		case state.Active():
			a.up++
			if !state.Ready() {
				a.starting++
			}
		case state.Failed():
			a.failed++
		}
	}
	return a
}

// tabTitle names the terminal tab: the project, and how many services are up or failed.
func (m *Model) tabTitle() string {
	a := m.activity()
	parts := []string{"upkeep", filepath.Base(m.project.Root)}
	if a.up > 0 {
		parts = append(parts, fmt.Sprintf("%d up", a.up))
	}
	if a.failed > 0 {
		parts = append(parts, fmt.Sprintf("%d failed", a.failed))
	}
	return strings.Join(parts, " · ")
}

// progressBar is the terminal's own progress indicator, which Windows Terminal and others show on the tab:
// busy while services start, an error once one has failed, and nothing otherwise.
func (m *Model) progressBar() *tea.ProgressBar {
	switch a := m.activity(); {
	case a.starting > 0:
		return &tea.ProgressBar{State: tea.ProgressBarIndeterminate}
	case a.failed > 0:
		return &tea.ProgressBar{State: tea.ProgressBarError, Value: 100}
	default:
		return nil
	}
}

// startSpinner sets the spinner turning, unless it already is.
func (m *Model) startSpinner() {
	if !m.spinning {
		m.spinning = true
		m.do(m.spinner.Tick)
	}
}

// spin moves the spinner on a frame, and stops it once nothing is starting, so an idle screen isn't redrawn.
func (m *Model) spin(msg spinner.TickMsg) {
	var next tea.Cmd
	m.spinner, next = m.spinner.Update(msg)
	if m.activity().starting > 0 {
		m.do(next)
	} else {
		m.spinning = false
	}
}
