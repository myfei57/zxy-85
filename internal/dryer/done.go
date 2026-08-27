package dryer

func (c *Controller) Done() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if !c.done || c.moisture > 0.08 {
		return errNotDone
	}
	return nil
}
