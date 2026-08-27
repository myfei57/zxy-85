package conv

import "kilnfiring/internal/event"

func (c *Controller) Feed(gapMeters float64) error {
	return c.advance(gapMeters, true)
}

func (c *Controller) Refill(gapMeters float64) error {
	return c.advance(gapMeters, false)
}

func (c *Controller) advance(gapMeters float64, announce bool) error {
	// 窑口间距确认前不得送料，否则前后坯体会在入口碰撞。
	if !c.rollerCtl.GapConfirmed() {
		return errGapNotConfirmed
	}
	c.mu.Lock()
	c.fedCount++
	c.lastGap = gapMeters
	c.mu.Unlock()
	if err := c.store.Write("conv/state", stateSnapshot{FedCount: c.fedCount, LastGap: c.lastGap}); err != nil {
		return err
	}
	if announce {
		c.bus.Publish(event.TopicFeedMoved, gapMeters)
	}
	return nil
}
