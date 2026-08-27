package temp

import (
	"fmt"

	"kilnfiring/internal/event"
)

func (c *Controller) PersistCurve() error {
	c.mu.Lock()
	active := c.active
	err := c.store.Write("temp/curve", active)
	if err != nil {
		c.mu.Unlock()
		return fmt.Errorf("persist temperature curve: %w", err)
	}
	c.durable = active
	c.mu.Unlock()
	c.bus.Publish(event.TopicTempCurveDurable, active)
	return nil
}

func (c *Controller) RestoreCurve() error {
	var curve Curve
	if err := c.store.Read("temp/curve", &curve); err != nil {
		return fmt.Errorf("restore temperature curve: %w", err)
	}
	c.mu.Lock()
	c.active = curve
	c.durable = curve
	c.mu.Unlock()
	return nil
}
