package roller

func (c *Controller) LineSpeed() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.gain * 1.25
}

func (c *Controller) Stop() error {
	c.mu.Lock()
	c.running = false
	c.mu.Unlock()
	return c.store.Write("roller/state", c.snapshot())
}
