package temp

func (c *Controller) setLatch(held bool) {
	c.latchHeld = held
}

func (c *Controller) LatchHeld() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.latchHeld
}
