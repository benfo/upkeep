package config

import (
	"bytes"
	"os"
	"sync"
)

// Saver writes the config in the background, always ending on the latest version:
// a slow earlier write can never land after, and overwrite, a later one.
//
// It also remembers the file as upkeep last read or wrote it, so it can tell when the file was changed
// elsewhere, such as in an editor, and it never writes over a change it hasn't read.
type Saver struct {
	root    string
	mu      sync.Mutex
	pending *Config
	writing bool
	done    sync.WaitGroup
	// known is the file's content as upkeep last read or wrote it, nil when there was no file.
	known []byte
	// reported is a broken version of the file already reported, so each is reported once.
	reported []byte
}

// NewSaver starts from the file as it is now, which is what upkeep loaded.
func NewSaver(root string) *Saver {
	known, _ := readFile(root)
	return &Saver{root: root, known: known}
}

// Save queues the config to be written. Write errors are dropped: settings are a convenience.
func (s *Saver) Save(config Config) {
	clone := config.Clone()
	s.mu.Lock()
	defer s.mu.Unlock()
	s.pending = &clone
	if s.writing {
		return
	}
	s.writing = true
	s.done.Add(1)
	go s.drain()
}

func (s *Saver) drain() {
	defer s.done.Done()
	for {
		s.mu.Lock()
		next := s.pending
		s.pending = nil
		if next == nil {
			s.writing = false
			s.mu.Unlock()
			return
		}
		s.write(*next)
		s.mu.Unlock()
	}
}

// write saves the config unless the file changed since upkeep last read or wrote it. The caller holds mu.
func (s *Saver) write(config Config) {
	data, err := encode(config)
	if err != nil {
		return
	}
	if current, err := readFile(s.root); err != nil || !bytes.Equal(current, s.known) {
		return
	}
	if os.WriteFile(Path(s.root), data, 0o644) == nil {
		s.known = data
	}
}

// Check reads the file and returns its config when it changed since upkeep last read or wrote it.
// A file that doesn't parse comes back as an error, once per version; upkeep keeps what it had.
// An empty file is taken as one being saved and is left for the next check.
func (s *Saver) Check() (Config, bool, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, err := readFile(s.root)
	if err != nil || (data != nil && len(data) == 0) || bytes.Equal(data, s.known) || bytes.Equal(data, s.reported) {
		return Config{}, false, nil
	}
	config, err := parse(data)
	if err != nil {
		s.reported = data
		return Config{}, false, err
	}
	s.known, s.reported = data, nil
	return config, true, nil
}

// Flush waits for queued writes to finish.
func (s *Saver) Flush() { s.done.Wait() }
