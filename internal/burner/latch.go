package burner

import (
	"sync"
)

type Latch struct {
	mu   sync.Mutex
	held bool
}

func NewLatch() *Latch {
	return &Latch{}
}

func (l *Latch) Hold() {
	l.mu.Lock()
	l.held = true
	l.mu.Unlock()
}

func (l *Latch) Release() {
	l.mu.Lock()
	l.held = false
	l.mu.Unlock()
}

func (l *Latch) Held() bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	return l.held
}

func (c *Controller) InterlockHeld() bool {
	return c.interlock.Held()
}

func (c *Controller) FlameAlarm(active bool) error {
	if active {
		c.interlock.Hold()
	} else {
		c.interlock.Release()
	}
	return c.store.Write("burner/interlock", active)
}
