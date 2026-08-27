package temp

import "fmt"

func (c *Controller) DwellFor(distance float64) (float64, error) {
	if distance <= 0 {
		return 0, fmt.Errorf("dwell distance must be positive")
	}
	c.mu.Lock()
	gain := c.gainCache
	c.mu.Unlock()
	if gain <= 0 {
		return 0, fmt.Errorf("speed gain must be positive")
	}
	return distance / gain, nil
}
