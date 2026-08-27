package temp

import (
	"sync"
	"time"
)

type Exhaust struct {
	mu        sync.Mutex
	running   bool
	stoppedAt time.Time
}

func NewExhaust() *Exhaust {
	return &Exhaust{running: true}
}

func (e *Exhaust) Start() {
	e.mu.Lock()
	e.running = true
	e.stoppedAt = time.Time{}
	e.mu.Unlock()
}

func (e *Exhaust) Stop() {
	e.mu.Lock()
	e.running = false
	e.stoppedAt = time.Time{}
	e.mu.Unlock()
}

func (e *Exhaust) Running() bool {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.running
}

func (e *Exhaust) StoppedAt() time.Time {
	e.mu.Lock()
	defer e.mu.Unlock()
	return e.stoppedAt
}
