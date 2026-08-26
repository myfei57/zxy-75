package verifycase

import (
	"testing"

	"glassmelt/internal/burner"
	"glassmelt/internal/event"
	"glassmelt/internal/furnace"
	"glassmelt/internal/store"
)

func TestGlfStopDraftOrder(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	burn := burner.New(st, bus)
	furn := furnace.New(st, bus)
	if err := burn.OpenAir(); err != nil {
		t.Fatal(err)
	}
	if err := furn.Draft.Start(); err != nil {
		t.Fatal(err)
	}
	if err := furn.Draft.Stop(); err == nil {
		t.Fatalf("draft must refuse to stop while the combustion air is still open")
	}
	if err := burn.Shutdown(furn.Gas, furn.Draft); err != nil {
		t.Fatalf("shutdown should complete cleanly: %v", err)
	}
	airOrder := burn.AirOffOrder()
	draftOrder := furn.Draft.OffOrder()
	if airOrder == 0 || draftOrder == 0 || draftOrder <= airOrder {
		t.Fatalf("air must close before the draft stops (air=%d draft=%d)", airOrder, draftOrder)
	}
}
