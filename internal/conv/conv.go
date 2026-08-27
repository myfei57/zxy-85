package conv

import (
	"errors"
	"sync"

	"kilnfiring/internal/event"
	"kilnfiring/internal/roller"
	"kilnfiring/internal/store"
)

var errGapNotConfirmed = errors.New("kiln entry gap has not been confirmed")

type stateSnapshot struct {
	FedCount int
	LastGap  float64
}

type Controller struct {
	store     *store.Store
	rollerCtl *roller.Controller
	bus       *event.Bus
	mu        sync.Mutex
	fedCount  int
	lastGap   float64
}

func NewController(st *store.Store, rollerCtl *roller.Controller, bus *event.Bus) *Controller {
	controller := &Controller{store: st, rollerCtl: rollerCtl, bus: bus}
	var state stateSnapshot
	if err := st.Read("conv/state", &state); err == nil {
		controller.fedCount = state.FedCount
		controller.lastGap = state.LastGap
	}
	return controller
}

func (c *Controller) FedCount() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.fedCount
}

func (c *Controller) LastGap() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lastGap
}
