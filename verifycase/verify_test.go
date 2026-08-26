package verifycase

import (
	"testing"

	"glassmelt/internal/batch"
	"glassmelt/internal/event"
	"glassmelt/internal/furnace"
	"glassmelt/internal/store"
)

func TestGlfBatchAfterLevel(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	charger := batch.NewCharger(st, bus)
	probe := furnace.NewProbe(st)
	if err := charger.Start(probe); err == nil {
		t.Fatalf("charger must not start before the level is confirmed")
	}
	if err := probe.Confirm(1200); err != nil {
		t.Fatal(err)
	}
	if err := charger.Start(probe); err != nil {
		t.Fatalf("start after level confirm should succeed: %v", err)
	}
	if err := probe.Clear(); err != nil {
		t.Fatal(err)
	}
	if err := charger.Resume(probe); err == nil {
		t.Fatalf("resume path must also gate on the level check")
	}
}
