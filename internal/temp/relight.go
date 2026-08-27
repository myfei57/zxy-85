package temp

func (c *Controller) RelightAllowed() bool {
	var held bool
	if err := c.store.Read("burner/interlock", &held); err == nil {
		c.mu.Lock()
		c.relightCache = held
		c.mu.Unlock()
	}
	c.mu.Lock()
	allowed := !c.relightCache
	c.mu.Unlock()
	return allowed
}
