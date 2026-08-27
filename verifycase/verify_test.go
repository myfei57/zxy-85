package verifycase

import (
	"testing"

	"kilnfiring/internal/burner"
	"kilnfiring/internal/event"
	"kilnfiring/internal/store"
	"kilnfiring/internal/temp"
)

func TestCrkTempLatchReset(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	bus := event.New()
	tempCtl := temp.NewController(st, nil, bus)
	ctl := burner.NewController(st, bus, tempCtl.Gas())
	ctl.SetTempCtl(tempCtl)
	tempCtl.RaiseAlarm("under temperature")
	ctl.SetLatchPower(tempCtl.LatchHeld())
	if got := ctl.Power(); got != 0.35 {
		t.Fatalf("burner must drop to low power during the alarm: got %v", got)
	}
	tempCtl.ClearAlarm()
	ctl.SetLatchPower(tempCtl.LatchHeld())
	if got := ctl.Power(); got != 0.85 {
		t.Fatalf("burner power must recover after the alarm clears: got %v", got)
	}
}
