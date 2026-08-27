package glaze

import "fmt"

func (c *Controller) Recalibrate(density float64) error {
	if density <= 1 || density >= 2 {
		return fmt.Errorf("glaze density must be between 1 and 2")
	}
	c.mu.Lock()
	c.density = density
	c.mu.Unlock()
	return c.store.Write("glaze/density", density)
}
