package conv

import "kilnfiring/internal/event"

func (c *Controller) Feed(gapMeters float64) error {
	if !c.rollerCtl.GapConfirmed() {
		return errGapNotConfirmed
	}
	return c.advance(gapMeters, true)
}

func (c *Controller) Refill(gapMeters float64) error {
	if !c.rollerCtl.GapConfirmed() {
		return errGapNotConfirmed
	}
	return c.advance(gapMeters, false)
}

func (c *Controller) advance(gapMeters float64, announce bool) error {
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
