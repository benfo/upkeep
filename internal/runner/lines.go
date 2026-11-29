package runner

import (
	"bytes"
	"sync"
)

// lineWriter hands each complete line written to it to emit, without its line ending.
// A carriage return inside a line is kept, so a progress line can later be shown in its last state.
type lineWriter struct {
	mu      sync.Mutex
	pending []byte
	emit    func(line string)
}

func (w *lineWriter) Write(p []byte) (int, error) {
	w.mu.Lock()
	w.pending = append(w.pending, p...)
	var lines []string
	for {
		end := bytes.IndexByte(w.pending, '\n')
		if end == -1 {
			break
		}
		lines = append(lines, string(bytes.TrimSuffix(w.pending[:end], []byte("\r"))))
		w.pending = w.pending[end+1:]
	}
	w.mu.Unlock()
	for _, line := range lines {
		w.emit(line)
	}
	return len(p), nil
}

// flush hands over a last line that had no line ending.
func (w *lineWriter) flush() {
	w.mu.Lock()
	rest := string(bytes.TrimSuffix(w.pending, []byte("\r")))
	w.pending = nil
	w.mu.Unlock()
	if rest != "" {
		w.emit(rest)
	}
}
