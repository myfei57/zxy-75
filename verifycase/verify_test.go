package verifycase

import (
	"testing"

	"glassmelt/internal/burner"
	"glassmelt/internal/curve"
	"glassmelt/internal/event"
	"glassmelt/internal/furnace"
	"glassmelt/internal/store"
	"glassmelt/internal/temp"
)

func TestGlfBurnerMapFresh(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	burn := burner.New(st, bus)
	c := curve.New("test", []curve.Point{{Elapsed: 0, Temp: 600}})
	tem := temp.New(st, bus, c, burn)
	furn := furnace.New(st, bus)
	if err := furn.Rebuild([]string{"A", "B", "C"}); err != nil {
		t.Fatal(err)
	}
	if err := burn.RefreshMap(furn.Zones()); err != nil {
		t.Fatal(err)
	}
	if err := tem.Tripper.Trip("C"); err != nil {
		t.Fatalf("trip against the fresh map should succeed: %v", err)
	}
	if burn.Tripped() != "C" {
		t.Fatalf("wrong burner tripped: %s", burn.Tripped())
	}
	if err := furn.Rebuild([]string{"X", "Y"}); err != nil {
		t.Fatal(err)
	}
	if err := burn.RefreshMap(furn.Zones()); err != nil {
		t.Fatal(err)
	}
	if err := tem.Tripper.Trip("C"); err == nil {
		t.Fatalf("trip must use the refreshed map and reject the retired zone")
	}
}
