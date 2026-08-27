package dryer

func (c *Controller) Thickness() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.cachedDensity*0.5 + 0.12
}
