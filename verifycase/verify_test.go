package verifycase

import (
	"testing"

	"kilnfiring/internal/burner"
	"kilnfiring/internal/event"
	"kilnfiring/internal/store"
	"kilnfiring/internal/temp"
)

func TestCrkBurnerLatchRelease(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	bus := event.New()
	ctl := burner.NewController(st, bus, temp.NewGasValve())
	tempCtl := temp.NewController(st, nil, bus)
	if err := ctl.FlameAlarm(true); err != nil {
		t.Fatalf("flame alarm: %v", err)
	}
	if tempCtl.RelightAllowed() {
		t.Fatalf("relight must be blocked while the flame alarm is active")
	}
	if err := ctl.FlameAlarm(false); err != nil {
		t.Fatalf("clear flame alarm: %v", err)
	}
	if !tempCtl.RelightAllowed() {
		t.Fatalf("relight must be allowed after the flame alarm clears")
	}
}
