package dryer

func (c *Controller) Thickness() float64 {
	var stored float64
	if err := c.store.Read("glaze/density", &stored); err == nil && stored > 0 {
		c.mu.Lock()
		c.cachedDensity = stored
		c.mu.Unlock()
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cachedDensity*0.5 + 0.12
}
