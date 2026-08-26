package batch

import (
	"errors"
	"testing"

	"glassmelt/internal/event"
	"glassmelt/internal/furnace"
	"glassmelt/internal/store"
)

func newCharger() (*Charger, *furnace.Probe) {
	st, _ := store.New("")
	bus := event.New()
	probe := furnace.NewProbe(st)
	return NewCharger(st, bus), probe
}

func TestStartRejectedWithoutConfirmedLevel(t *testing.T) {
	charger, probe := newCharger()
	err := charger.Start(probe)
	if !errors.Is(err, furnace.ErrLevelNotConfirmed) {
		t.Fatalf("expected ErrLevelNotConfirmed, got %v", err)
	}
	if charger.IsCharging() {
		t.Fatal("charger must not be charging without a confirmed level")
	}
}

func TestResumeRejectedWithoutConfirmedLevel(t *testing.T) {
	charger, probe := newCharger()
	err := charger.Resume(probe)
	if !errors.Is(err, furnace.ErrLevelNotConfirmed) {
		t.Fatalf("expected ErrLevelNotConfirmed, got %v", err)
	}
	if charger.IsCharging() {
		t.Fatal("charger must not be charging without a confirmed level")
	}
}

func TestStartAllowedAfterConfirm(t *testing.T) {
	charger, probe := newCharger()
	if err := probe.Confirm(1200); err != nil {
		t.Fatal(err)
	}
	if err := charger.Start(probe); err != nil {
		t.Fatalf("start after confirm failed: %v", err)
	}
	if !charger.IsCharging() {
		t.Fatal("charger should be charging after confirmed start")
	}
}

func TestStartRejectedAfterClear(t *testing.T) {
	charger, probe := newCharger()
	if err := probe.Confirm(1200); err != nil {
		t.Fatal(err)
	}
	if err := probe.Clear(); err != nil {
		t.Fatal(err)
	}
	if probe.Confirmed() {
		t.Fatal("clear must drop the confirmed flag")
	}
	err := charger.Start(probe)
	if !errors.Is(err, furnace.ErrLevelNotConfirmed) {
		t.Fatalf("expected ErrLevelNotConfirmed after clear, got %v", err)
	}
	if charger.IsCharging() {
		t.Fatal("charger must not be charging after clear")
	}
}
