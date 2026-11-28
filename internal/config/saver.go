package config

import "sync"

// Saver writes the config in the background, always ending on the latest version:
// a slow earlier write can never land after, and overwrite, a later one.
type Saver struct {
	root    string
	mu      sync.Mutex
	pending *Config
	writing bool
	done    sync.WaitGroup
}

func NewSaver(root string) *Saver { return &Saver{root: root} }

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
		s.mu.Unlock()
		_ = Save(s.root, *next)
	}
}

// Flush waits for queued writes to finish.
func (s *Saver) Flush() { s.done.Wait() }
