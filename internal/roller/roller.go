package roller

import (
	"errors"
	"sync"

	"kilnfiring/internal/store"
	"kilnfiring/internal/temp"
)

var errCurveNotDurable = errors.New("kiln temperature curve is not durable")

type stateSnapshot struct {
	Running    bool
	CurveInUse float64
}

type Controller struct {
	store        *store.Store
	tempCtl      *temp.Controller
	mu           sync.Mutex
	running      bool
	curveInUse   float64
	gain         float64
	gapConfirmed bool
}

func NewController(st *store.Store, tempCtl *temp.Controller) *Controller {
	controller := &Controller{store: st, tempCtl: tempCtl, gain: 1.2}
	var state stateSnapshot
	if err := st.Read("roller/state", &state); err == nil {
		controller.running = state.Running
		controller.curveInUse = state.CurveInUse
	}
	var gain float64
	if err := st.Read("roller/gain", &gain); err == nil && gain > 0 {
		controller.gain = gain
	}
	// 窑口间距确认结果独立落盘，重启后据此恢复，避免确认丢失导致送料被误放行或误拦截。
	var gapConfirmed bool
	if err := st.Read("roller/gap", &gapConfirmed); err == nil {
		controller.gapConfirmed = gapConfirmed
	}
	return controller
}

func (c *Controller) Running() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.running
}

func (c *Controller) CurveInUse() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.curveInUse
}

func (c *Controller) snapshot() stateSnapshot {
	c.mu.Lock()
	defer c.mu.Unlock()
	return stateSnapshot{Running: c.running, CurveInUse: c.curveInUse}
}
