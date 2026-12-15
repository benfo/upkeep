// Package logs keeps every app's output and finds, fits and exports lines of it.
package logs

import (
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"upkeep/internal/runner"
)

// Level is how serious a line looks.
type Level int

const (
	Info Level = iota
	Warn
	Error
)

// Next is the level e cycles to: all, then warnings and errors, then errors only.
func (l Level) Next() Level { return (l + 1) % 3 }

// Line is one line of output, or an event upkeep noted in the app's log.
type Line struct {
	AppID string
	Text  string
	Event bool
	Level Level
	// At is when the line arrived, since many services print no time of their own.
	At time.Time
}

// StampFormat is how a line's time is shown.
const StampFormat = "15:04:05"

// Stamp is the line's time as shown before it, with a space after.
func (l Line) Stamp() string { return l.At.Format(StampFormat) + " " }

const maxLines = 20_000

var (
	errorWord = regexp.MustCompile(`(?i)\b(error|errors|fail|failed|failure|fatal|crit|critical|exception|unhandled|panic)\b`)
	warnWord  = regexp.MustCompile(`(?i)\b(warn|warning|warnings)\b`)
	// zeroCount matches build summaries like "0 Error(s)", which mention errors without reporting any.
	zeroCount   = regexp.MustCompile(`(?i)\b0 (error|warning)`)
	oscSequence = regexp.MustCompile(`\x1b\][^\x07\x1b]*(?:\x07|\x1b\\)`)
	// nonColourCSI matches CSI sequences other than colours (ending in m): cursor moves, line clears and the like.
	nonColourCSI = regexp.MustCompile(`\x1b\[[0-9;?]*[A-Za-ln-z@\x60]`)
	// control matches C0 controls except ESC, which the colour codes still need.
	control  = regexp.MustCompile(`[\x00-\x1a\x1c-\x1f\x7f]`)
	trailing = regexp.MustCompile(`[\r\n]+$`)
)

// CleanLine makes a line safe to draw in a fixed-size pane. Tabs and cursor controls would otherwise
// move the terminal cursor and draw over the borders. A progress line rewritten with \r keeps its last state.
func CleanLine(raw string) string {
	parts := strings.Split(trailing.ReplaceAllString(raw, ""), "\r")
	text := parts[len(parts)-1]
	text = oscSequence.ReplaceAllString(text, "")
	text = nonColourCSI.ReplaceAllString(text, "")
	text = strings.ReplaceAll(text, "\t", "    ")
	return control.ReplaceAllString(text, "")
}

// LevelOf guesses a line's level from its text; stderr alone isn't trusted because many tools log everything there.
func LevelOf(text string, stderr bool) Level {
	switch {
	case zeroCount.MatchString(text):
		return Info
	case errorWord.MatchString(text):
		return Error
	case warnWord.MatchString(text) || stderr:
		return Warn
	default:
		return Info
	}
}

// Store keeps every app's output in arrival order, so one app's view and the combined view read from the same place.
type Store struct {
	mu          sync.Mutex
	lines       []Line
	errorCounts map[string]int
	// started is when each app last started, since errorCounts only counts lines from then on.
	started map[string]time.Time
	version uint64
	changed chan struct{}
}

func NewStore() *Store {
	return &Store{errorCounts: map[string]int{}, started: map[string]time.Time{}, changed: make(chan struct{}, 1)}
}

// Changed signals that lines were added or cleared since it was last read. Bursts of lines give one signal, not one each.
func (s *Store) Changed() <-chan struct{} { return s.changed }

// Handle records a runner event; subscribe it to the runner.
func (s *Store) Handle(event runner.Event) {
	app := event.Subject()
	switch e := event.(type) {
	case runner.Starting:
		s.mu.Lock()
		delete(s.errorCounts, app.ID)
		s.started[app.ID] = time.Now()
		s.mu.Unlock()
		s.add(app.ID, "starting "+app.ID, true, Info)
	case runner.Output:
		line := CleanLine(e.Line)
		s.add(app.ID, line, false, LevelOf(line, e.Stderr))
	case runner.Ready:
		s.add(app.ID, "ready "+e.URL, true, Info)
	case runner.AlreadyRunning:
		s.add(app.ID, fmt.Sprintf("port %d is already in use, leaving it alone", app.Port), true, Warn)
	case runner.Exited:
		level := Error
		if e.Code == 0 {
			level = Info
		}
		s.add(app.ID, "exited with code "+runner.CodeText(e.Code), true, level)
	case runner.Stopped:
		s.add(app.ID, "stopped", true, Info)
	case runner.Blocked:
		s.add(app.ID, "not started: "+e.Reason, true, Error)
	case runner.ScriptStarted:
		s.add(app.ID, "running "+e.Script+": "+strings.Join(e.Command, " "), true, Info)
	case runner.ScriptFinished:
		level := Info
		if e.Failed() {
			level = Error
		}
		s.add(app.ID, e.Outcome(), true, level)
	}
}

func (s *Store) add(appID, text string, event bool, level Level) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.lines = append(s.lines, Line{AppID: appID, Text: text, Event: event, Level: level, At: time.Now()})
	if len(s.lines) > maxLines*6/5 {
		s.lines = append([]Line(nil), s.lines[len(s.lines)-maxLines:]...)
	}
	if level == Error {
		s.errorCounts[appID]++
	}
	s.noteChange()
}

// noteChange marks the lines as changed; the caller holds the lock.
func (s *Store) noteChange() {
	s.version++
	select {
	case s.changed <- struct{}{}:
	default:
	}
}

// Clear drops every line of the given apps and says how many went.
func (s *Store) Clear(appIDs map[string]bool) int { return s.clear(appIDs, Info, -1) }

// ClearThrough drops the given apps' lines up to and including the one at index among All's lines,
// whatever their level, and says how many went.
func (s *Store) ClearThrough(appIDs map[string]bool, minLevel Level, index int) int {
	return s.clear(appIDs, minLevel, max(index, 0))
}

// clear drops the apps' lines through the one at last among those at minLevel or above, or all of them when last is negative.
func (s *Store) clear(appIDs map[string]bool, minLevel Level, last int) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	end := len(s.lines)
	if last >= 0 {
		seen := 0
		for i, line := range s.lines {
			if appIDs[line.AppID] && line.Level >= minLevel {
				if seen == last {
					end = i + 1
					break
				}
				seen++
			}
		}
	}

	kept := make([]Line, 0, len(s.lines))
	for i, line := range s.lines {
		if i >= end || !appIDs[line.AppID] {
			kept = append(kept, line)
			continue
		}
		// Errors from before the app last started were already left out of its count.
		if line.Level == Error && s.errorCounts[line.AppID] > 0 && !line.At.Before(s.started[line.AppID]) {
			s.errorCounts[line.AppID]--
		}
	}
	removed := len(s.lines) - len(kept)
	if removed > 0 {
		s.lines = kept
		s.noteChange()
	}
	return removed
}

// ErrorCount is how many error lines the app printed since it last started.
func (s *Store) ErrorCount(appID string) int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.errorCounts[appID]
}

// Version changes whenever lines are added or cleared, so the screen can tell whether it needs redrawing.
func (s *Store) Version() uint64 {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.version
}

// All is every line at minLevel or above from the given apps, oldest first.
func (s *Store) All(appIDs map[string]bool, minLevel Level) []Line {
	s.mu.Lock()
	defer s.mu.Unlock()
	var matching []Line
	for _, line := range s.lines {
		if appIDs[line.AppID] && line.Level >= minLevel {
			matching = append(matching, line)
		}
	}
	return matching
}

// Tail is the last count lines from All, skipping the newest offset, and how many lines All has.
func (s *Store) Tail(appIDs map[string]bool, minLevel Level, count, offset int) ([]Line, int) {
	matching := s.All(appIDs, minLevel)
	end := max(len(matching)-offset, 0)
	return matching[max(end-count, 0):end], len(matching)
}
