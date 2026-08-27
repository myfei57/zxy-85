package roller

func (c *Controller) Start() error {
	if err := c.tempCtl.PersistCurve(); err != nil {
		return err
	}
	curve := c.tempCtl.DurableCurve()
	if curve.SoakTemp <= 0 {
		return errCurveNotDurable
	}
	c.mu.Lock()
	c.curveInUse = curve.SoakTemp
	c.running = true
	c.mu.Unlock()
	return c.store.Write("roller/state", c.snapshot())
}
