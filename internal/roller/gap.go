package roller

func (c *Controller) ConfirmGap(confirmed bool) error {
	return c.store.Write("roller/gap", confirmed)
}

func (c *Controller) GapConfirmed() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.gapConfirmed
}
