package temp

func (c *Controller) RelightAllowed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return !c.relightCache
}
