package verifycase

import (
	"testing"

	"kilnfiring/internal/dryer"
	"kilnfiring/internal/event"
	"kilnfiring/internal/glaze"
	"kilnfiring/internal/store"
)

func TestCrkGlazeBaselineFresh(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	bus := event.New()
	dryerCtl := dryer.NewController(st, bus)
	glazeCtl := glaze.NewController(st, dryerCtl, bus)
	if err := glazeCtl.Recalibrate(1.42); err != nil {
		t.Fatalf("recalibrate density: %v", err)
	}
	want := 1.42*0.5 + 0.12
	if got := dryerCtl.Thickness(); got != want {
		t.Fatalf("thickness still uses the old density: got %v want %v", got, want)
	}
}
