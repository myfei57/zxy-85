package verifycase

import (
	"testing"

	"kilnfiring/internal/burner"
	"kilnfiring/internal/event"
	"kilnfiring/internal/store"
	"kilnfiring/internal/temp"
)

func TestCrkStopDraftOrder(t *testing.T) {
	dir := t.TempDir()
	st, err := store.New(dir)
	if err != nil {
		t.Fatalf("open store: %v", err)
	}
	bus := event.New()
	tempCtl := temp.NewController(st, nil, bus)
	ex := tempCtl.Exhaust()
	ctl := burner.NewController(st, bus, tempCtl.Gas())
	if err := ctl.Shutdown(ex); err != nil {
		t.Fatalf("shutdown: %v", err)
	}
	if ex.Running() {
		t.Fatalf("exhaust must stop during shutdown")
	}
	closed := ctl.ClosedAt()
	stopped := ex.StoppedAt()
	if stopped.IsZero() || stopped.Before(closed) {
		t.Fatalf("exhaust must stop only after the burners close")
	}
}
