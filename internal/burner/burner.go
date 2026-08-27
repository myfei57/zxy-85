package burner

import (
	"errors"
	"sync"
	"time"

	"kilnfiring/internal/event"
	"kilnfiring/internal/store"
	"kilnfiring/internal/temp"
)

var errInterlocked = errors.New("ignition interlock is held")
var errNoBurner = errors.New("no burner is mapped for the zone")
var errNoAir = errors.New("combustion air not established before ignition")

type Controller struct {
	store     *store.Store
	bus       *event.Bus
	tempCtl   *temp.Controller
	gas       *temp.GasValve
	air       *AirValve
	interlock *Latch
	mu        sync.Mutex
	ignited   bool
	lowPower  bool
	closedAt  time.Time
	adjusts   map[string]float64
	zoneMap   map[string]string
}

func NewController(st *store.Store, bus *event.Bus, gas *temp.GasValve) *Controller {
	return &Controller{
		store:     st,
		bus:       bus,
		gas:       gas,
		air:       NewAirValve(),
		interlock: NewLatch(),
		adjusts:   make(map[string]float64),
		zoneMap:   make(map[string]string),
	}
}

func (c *Controller) SetTempCtl(ctl *temp.Controller) {
	c.tempCtl = ctl
	c.mu.Lock()
	c.lowPower = ctl.LatchHeld()
	c.zoneMap = ctl.ZoneMap()
	c.mu.Unlock()
}

func (c *Controller) Ignited() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.ignited
}

func (c *Controller) LowPower() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.lowPower
}

func (c *Controller) ClosedAt() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.closedAt
}
