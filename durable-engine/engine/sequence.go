package engine

import "sync"

// SequenceManager maintains a logical clock for workflow steps.
type SequenceManager struct {
	counter int
	mu      sync.Mutex
}

// NewSequenceManager creates a new logical clock
func NewSequenceManager() *SequenceManager {
	return &SequenceManager{}
}

// Next returns the next sequence number in a thread-safe way
func (s *SequenceManager) Next() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.counter++
	return s.counter
}
