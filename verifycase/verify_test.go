package verifycase

import (
	"testing"

	"kilnfiring/internal/dryer"
	"kilnfiring/internal/event"
	"kilnfiring/internal/glaze"
	"kilnfiring/internal/store"
)

func TestCrkGlazeAfterDry(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	bus := event.New()
	dryerCtl := dryer.NewController(st, bus)
	glazeCtl := glaze.NewController(st, dryerCtl, bus)
	if err := glazeCtl.Start(); err == nil {
		t.Fatalf("glazing must fail while the body is not dried")
	}
	if err := glazeCtl.StartRetry(); err == nil {
		t.Fatalf("glazing retry must fail while the body is not dried")
	}
	dryerCtl.MarkDone()
	if err := glazeCtl.Start(); err != nil {
		t.Fatalf("glazing must succeed after drying: %v", err)
	}
}
