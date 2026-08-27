package burner

import (
	"sync"

	"kilnfiring/internal/event"
)

type AirValve struct {
	mu          sync.Mutex
	open        bool
	established bool
}

func NewAirValve() *AirValve {
	return &AirValve{}
}

func (v *AirValve) Open() error {
	v.mu.Lock()
	v.open = true
	v.established = true
	v.mu.Unlock()
	return nil
}

func (v *AirValve) Close() error {
	v.mu.Lock()
	v.open = false
	v.established = false
	v.mu.Unlock()
	return nil
}

func (v *AirValve) Established() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.established
}

func (c *Controller) AirOpen() error {
	return c.air.Open()
}

func (c *Controller) AirEstablished() bool {
	return c.air.Established()
}

func (c *Controller) Ignite() error {
	// Gas must not enter the chamber before combustion air is established:
	// otherwise unburnt gas pools ahead of the spark, causing a hard
	// light-off explosion and a kiln-pressure spike.
	if !c.air.Established() {
		return errNoAir
	}
	if err := c.gas.Open(c.air.Established()); err != nil {
		return err
	}
	c.mu.Lock()
	c.ignited = true
	c.mu.Unlock()
	c.bus.Publish(event.TopicBurnerIgnited, "")
	return nil
}

func (c *Controller) Relight() error {
	if c.interlock.Held() {
		return errInterlocked
	}
	return c.Ignite()
}
