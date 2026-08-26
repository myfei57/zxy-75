package verifycase

import (
	"testing"

	"glassmelt/internal/burner"
	"glassmelt/internal/curve"
	"glassmelt/internal/event"
	"glassmelt/internal/feeder"
	"glassmelt/internal/forehearth"
	"glassmelt/internal/mold"
	"glassmelt/internal/store"
	"glassmelt/internal/temp"
)

func TestGlfMoldBlowOrder(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	burn := burner.New(st, bus)
	c := curve.New("test", []curve.Point{{Elapsed: 0, Temp: 600}})
	tem := temp.New(st, bus, c, burn)
	fore := forehearth.New(st, bus, tem)
	feed := feeder.New(st, bus, fore)
	moldCtl := mold.New(st, bus, feed)
	if err := moldCtl.Blow(feed); err == nil {
		t.Fatalf("blow must not start before the mold closes")
	}
	if err := moldCtl.RetryBlow(feed); err == nil {
		t.Fatalf("retry blow must also wait for the closed mold")
	}
	if err := moldCtl.CloseMold(); err != nil {
		t.Fatal(err)
	}
	if err := feed.ConfirmCycle(moldCtl.ClosedSeq()); err != nil {
		t.Fatal(err)
	}
	if err := moldCtl.Blow(feed); err != nil {
		t.Fatalf("blow after the mold closes should succeed: %v", err)
	}
	if err := moldCtl.OpenMold(); err != nil {
		t.Fatal(err)
	}
	if err := moldCtl.RetryBlow(feed); err == nil {
		t.Fatalf("retry blow must refuse after the mold reopens")
	}
	if err := moldCtl.CloseMold(); err != nil {
		t.Fatal(err)
	}
	if err := feed.ConfirmCycle(moldCtl.ClosedSeq()); err != nil {
		t.Fatal(err)
	}
	if err := moldCtl.Blow(feed); err != nil {
		t.Fatalf("blow after a fresh close should succeed: %v", err)
	}
}
