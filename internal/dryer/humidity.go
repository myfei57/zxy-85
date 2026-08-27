package dryer

import "fmt"

func (c *Controller) SetMoisture(moisture float64) error {
	if moisture < 0 || moisture > 1 {
		return fmt.Errorf("moisture must be between 0 and 1")
	}
	c.mu.Lock()
	c.moisture = moisture
	c.mu.Unlock()
	return nil
}

func (c *Controller) Moisture() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.moisture
}
