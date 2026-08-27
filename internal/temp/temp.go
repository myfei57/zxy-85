package temp

import (
	"sync"

	"kilnfiring/internal/event"
	"kilnfiring/internal/sensor"
	"kilnfiring/internal/store"
)

type Curve struct {
	SoakTemp    float64
	SoakMinutes float64
	PreheatTemp float64
}

type GainSource interface {
	SpeedGain() float64
}

type Controller struct {
	store        *store.Store
	sensors      *sensor.Registry
	bus          *event.Bus
	mu           sync.Mutex
	active       Curve
	durable      Curve
	alarm        string
	latchHeld    bool
	zoneMap      map[string]string
	mapRev       int
	gainSource   GainSource
	gainCache    float64
	relightCache bool
	exhaust      *Exhaust
	gas          *GasValve
}

func NewController(st *store.Store, sensors *sensor.Registry, bus *event.Bus) *Controller {
	return &Controller{
		store:     st,
		sensors:   sensors,
		bus:       bus,
		zoneMap:   make(map[string]string),
		gainCache: 1.2,
		exhaust:   NewExhaust(),
		gas:       NewGasValve(),
	}
}

func (c *Controller) SetCurve(curve Curve) {
	c.mu.Lock()
	c.active = curve
	c.mu.Unlock()
}

func (c *Controller) ActiveCurve() Curve {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.active
}

func (c *Controller) DurableCurve() Curve {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.durable
}

func (c *Controller) SetGainSource(source GainSource) {
	c.mu.Lock()
	c.gainSource = source
	if source != nil {
		c.gainCache = source.SpeedGain()
	}
	c.mu.Unlock()
}

func (c *Controller) RaiseAlarm(reason string) {
	c.mu.Lock()
	c.alarm = reason
	c.setLatch(true)
	c.mu.Unlock()
	c.bus.Publish(event.TopicAlarmRaised, reason)
}

func (c *Controller) ClearAlarm() {
	c.mu.Lock()
	c.alarm = ""
	c.setLatch(false)
	c.mu.Unlock()
	c.bus.Publish(event.TopicAlarmCleared, "")
}

func (c *Controller) Alarm() string {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.alarm
}

func (c *Controller) Gas() *GasValve {
	return c.gas
}

func (c *Controller) Exhaust() *Exhaust {
	return c.exhaust
}

func (c *Controller) ZoneAverage(zone string) float64 {
	readings := c.sensors.ZoneValues(zone)
	if len(readings) == 0 {
		return 0
	}
	var total float64
	for _, reading := range readings {
		if value, ok := c.sensors.AdjustedValue(reading.SensorID); ok {
			total += value
		} else {
			total += reading.Value
		}
	}
	return total / float64(len(readings))
}
