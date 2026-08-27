package verifycase

import (
	"testing"

	"kilnfiring/internal/burner"
	"kilnfiring/internal/event"
	"kilnfiring/internal/store"
	"kilnfiring/internal/temp"
)

func TestCrkBurnerIgniteOrder(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	bus := event.New()
	gas := temp.NewGasValve()
	ctl := burner.NewController(st, bus, gas)
	if err := ctl.Ignite(); err == nil {
		t.Fatalf("ignition must fail before the combustion air is established")
	}
	if gas.IsOpen() {
		t.Fatalf("gas opened before the combustion air")
	}
	if err := ctl.Relight(); err == nil {
		t.Fatalf("re-ignition must fail before the combustion air is established")
	}
	if gas.IsOpen() {
		t.Fatalf("re-ignition opened gas before the combustion air")
	}
	if err := ctl.AirOpen(); err != nil {
		t.Fatalf("open air: %v", err)
	}
	if err := ctl.Ignite(); err != nil {
		t.Fatalf("ignition must succeed after the air is established: %v", err)
	}
	if !gas.IsOpen() {
		t.Fatalf("gas did not open after the combustion air")
	}
}
