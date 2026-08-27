package glaze

import "kilnfiring/internal/event"

func (c *Controller) Start() error {
	return c.apply(true)
}

func (c *Controller) StartRetry() error {
	return c.apply(false)
}

func (c *Controller) apply(announce bool) error {
	if !c.dryerCtl.IsDone() {
		return errDryerNotDone
	}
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
