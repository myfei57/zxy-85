package roller

func (c *Controller) LineSpeed() float64 {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.gain * 1.25
}

func (c *Controller) Stop() error {
	c.mu.Lock()
	c.running = false
	c.mu.Unlock()
	return c.store.Write("roller/state", c.snapshot())
}

// Reset 清除窑口间距确认，使送料重新回到拦截状态。配合 handleReset 删除 roller/gap 落盘数据使用，
// 避免重置后内存里仍残留已确认标记而把坯体继续送进未确认间距的窑口。
func (c *Controller) Reset() {
	c.mu.Lock()
	c.gapConfirmed = false
	c.mu.Unlock()
}
