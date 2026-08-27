package temp

func (c *Controller) setLatch(held bool) {
	if held {
		c.latchHeld = true
		return
	}
	c.latchHeld = false
}

func (c *Controller) LatchHeld() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.latchHeld
}
