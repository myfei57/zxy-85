package burner

func (c *Controller) RefreshMap(zoneMap map[string]string) {
	c.mu.Lock()
	refreshed := make(map[string]string, len(zoneMap))
	for zone, burnerID := range zoneMap {
		refreshed[zone] = burnerID
	}
	c.zoneMap = refreshed
	c.mu.Unlock()
}

func (c *Controller) Adjust(zone string, power float64) error {
	c.mu.Lock()
	burnerID, ok := c.zoneMap[zone]
	c.mu.Unlock()
	if !ok || burnerID == "" {
		return errNoBurner
	}
	c.mu.Lock()
	c.adjusts[burnerID] = power
	c.mu.Unlock()
	return nil
}

func (c *Controller) PowerFor(burnerID string) float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.adjusts[burnerID]
}
