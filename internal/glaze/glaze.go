package glaze

import (
	"errors"
	"sync"

	"kilnfiring/internal/dryer"
	"kilnfiring/internal/event"
	"kilnfiring/internal/store"
)

var errDryerNotDone = errors.New("greenware drying is not complete")

type Controller struct {
	store    *store.Store
	dryerCtl *dryer.Controller
	bus      *event.Bus
	mu       sync.Mutex
	density  float64
	glazed   bool
}

func NewController(st *store.Store, dryerCtl *dryer.Controller, bus *event.Bus) *Controller {
	controller := &Controller{store: st, dryerCtl: dryerCtl, bus: bus, density: dryer.DefaultDensity}
	var stored float64
	if err := st.Read("glaze/density", &stored); err == nil && stored > 0 {
		controller.density = stored
	}
	return controller
}

func (c *Controller) Density() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.density
}

func (c *Controller) Glazed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.glazed
}
