package temp

import (
	"sync"
)

type GasValve struct {
	mu               sync.Mutex
	open             bool
	openedWithoutAir bool
}

func NewGasValve() *GasValve {
	return &GasValve{}
}

func (v *GasValve) Open(airEstablished bool) error {
	v.mu.Lock()
	v.open = true
	v.openedWithoutAir = !airEstablished
	v.mu.Unlock()
	return nil
}

func (v *GasValve) Close() error {
	v.mu.Lock()
	v.open = false
	v.mu.Unlock()
	return nil
}

func (v *GasValve) IsOpen() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.open
}

func (v *GasValve) OpenedWithoutAir() bool {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.openedWithoutAir
}
