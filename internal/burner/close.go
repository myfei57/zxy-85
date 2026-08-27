package burner

import (
	"fmt"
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
	if err := c.Close(); err != nil {
		return fmt.Errorf("close burners before stopping exhaust: %w", err)
	}
	ex.Stop()
	return nil
}
