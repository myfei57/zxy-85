package verifycase

import (
	"testing"

	"kilnfiring/internal/conv"
	"kilnfiring/internal/event"
	"kilnfiring/internal/roller"
	"kilnfiring/internal/store"
	"kilnfiring/internal/temp"
)

func TestCrkConveyorGapOrder(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	bus := event.New()
	tempCtl := temp.NewController(st, nil, bus)
	rollerCtl := roller.NewController(st, tempCtl)
	convCtl := conv.NewController(st, rollerCtl, bus)
	if err := convCtl.Feed(0.25); err == nil {
		t.Fatalf("feeding must fail before the kiln entry gap is confirmed")
	}
	if err := convCtl.Refill(0.25); err == nil {
		t.Fatalf("re-feeding must fail before the kiln entry gap is confirmed")
	}
	if err := rollerCtl.ConfirmGap(true); err != nil {
		t.Fatalf("confirm gap: %v", err)
	}
	if err := convCtl.Feed(0.25); err != nil {
		t.Fatalf("feeding must succeed after the gap is confirmed: %v", err)
	}
}
