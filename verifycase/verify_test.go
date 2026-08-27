package verifycase

import (
	"testing"

	"kilnfiring/internal/event"
	"kilnfiring/internal/roller"
	"kilnfiring/internal/store"
	"kilnfiring/internal/temp"
)

func TestCrkRollerSpeedBaselineFresh(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	bus := event.New()
	tempCtl := temp.NewController(st, nil, bus)
	rollerCtl := roller.NewController(st, tempCtl)
	tempCtl.SetGainSource(rollerCtl)
	if err := rollerCtl.Recalibrate(2.0); err != nil {
		t.Fatalf("recalibrate gain: %v", err)
	}
	got, err := tempCtl.DwellFor(20)
	if err != nil {
		t.Fatalf("dwell: %v", err)
	}
	if got != 10 {
		t.Fatalf("dwell still uses the old gain: got %v want 10", got)
	}
}
