package web

import (
	"sync"
	"time"
)

// All sessions share this gate. A turn is admitted before its first write
// and released only after its reply or background checkpoint is committed.
type windDrain struct {
	mu      sync.Mutex
	active  int
	closing bool
	idle    chan struct{}
}

func (d *windDrain) begin() bool {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closing {
		return false
	}
	if d.active == 0 {
		d.idle = make(chan struct{})
	}
	d.active++
	return true
}

func (d *windDrain) end() {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.active--
	if d.active == 0 {
		close(d.idle)
	}
}

func (d *windDrain) drain() <-chan struct{} {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.closing = true
	if d.idle == nil {
		d.idle = make(chan struct{})
		close(d.idle)
	}
	return d.idle
}

// DrainWindTurns gives live replies time to reach their thread on SIGTERM.
// Background tasks already checkpoint each step and resume at startup.
func (s *Server) DrainWindTurns(limit time.Duration) {
	timer := time.NewTimer(limit)
	defer timer.Stop()
	select {
	case <-s.Hub().windTurns.drain():
	case <-timer.C:
	}
}
