package roller

func (c *Controller) ConfirmGap(confirmed bool) error {
	if err := c.store.Write("roller/gap", confirmed); err != nil {
		return err
	}
	c.mu.Lock()
	c.gapConfirmed = confirmed
	c.mu.Unlock()
	return nil
}

func (c *Controller) GapConfirmed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.gapConfirmed
}
