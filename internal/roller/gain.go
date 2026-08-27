package roller

import "fmt"

func (c *Controller) Recalibrate(gain float64) error {
	if gain <= 0 || gain > 5 {
		return fmt.Errorf("speed gain must be greater than zero and at most five")
	}
	if err := c.store.Write("roller/gain", gain); err != nil {
		return err
	}
	c.mu.Lock()
	c.gain = gain
	c.mu.Unlock()
	return nil
}

func (c *Controller) SpeedGain() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.gain
}
