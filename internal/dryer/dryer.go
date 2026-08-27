package dryer

import (
	"errors"
	"sync"

	"kilnfiring/internal/event"
	"kilnfiring/internal/store"
)

const DefaultDensity = 1.36

var errNotDone = errors.New("body is not fully dried")

type Controller struct {
	store         *store.Store
	bus           *event.Bus
	mu            sync.Mutex
	done          bool
	cachedDensity float64
	moisture      float64
}

func NewController(st *store.Store, bus *event.Bus) *Controller {
	controller := &Controller{store: st, bus: bus, cachedDensity: DefaultDensity}
	var stored float64
	if err := st.Read("glaze/density", &stored); err == nil && stored > 0 {
		controller.cachedDensity = stored
	}
	return controller
}

func (c *Controller) MarkDone() {
	c.mu.Lock()
	c.done = true
	c.mu.Unlock()
	c.bus.Publish(event.TopicDryerDone, "")
}

func (c *Controller) Reset() {
	c.mu.Lock()
	c.done = false
	c.mu.Unlock()
}

func (c *Controller) IsDone() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.done
}
