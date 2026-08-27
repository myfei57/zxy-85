package glaze

import "kilnfiring/internal/event"

func (c *Controller) Start() error {
	if err := c.dryerCtl.Done(); err != nil {
		return err
	}
	return c.apply(true)
}

func (c *Controller) StartRetry() error {
	if err := c.dryerCtl.Done(); err != nil {
		return err
	}
	return c.apply(false)
}

func (c *Controller) apply(announce bool) error {
	c.mu.Lock()
	c.glazed = true
	c.mu.Unlock()
	if err := c.store.Write("glaze/state", true); err != nil {
		return err
	}
	if announce {
		c.bus.Publish(event.TopicGlazeStarted, "")
	}
	return nil
}
