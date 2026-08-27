package temp

func (c *Controller) TargetPower(zone string) float64 {
	average := c.ZoneAverage(zone)
	if average <= 0 {
		return 0
	}
	curve := c.DurableCurve()
	if curve.SoakTemp <= 0 {
		return 0
	}
	deviation := average - curve.SoakTemp
	if deviation < -8 {
		return 0.95
	}
	if deviation > 8 {
		return 0.55
	}
	return 0.85
}
