package burner

func (c *Controller) SetLatchPower(held bool) {
	c.mu.Lock()
	c.lowPower = held
	c.mu.Unlock()
}

func (c *Controller) Power() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.lowPower {
		return 0.35
	}
	return 0.85
}
