package burner

import (
	"time"

	"kilnfiring/internal/temp"
)

func (c *Controller) Close() error {
	if err := c.gas.Close(); err != nil {
		return err
	}
	if err := c.air.Close(); err != nil {
		return err
	}
	c.mu.Lock()
	c.ignited = false
	c.closedAt = time.Now()
	c.mu.Unlock()
	return nil
}

func (c *Controller) Shutdown(ex *temp.Exhaust) error {
	ex.Stop()
	return c.Close()
}
