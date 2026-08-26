package temp

import (
	"testing"

	"glassmelt/internal/burner"
	"glassmelt/internal/curve"
	"glassmelt/internal/event"
	"glassmelt/internal/store"
)

// newTestTemp wires a Temp backed by an in-memory store.
func newTestTemp() *Temp {
	st, _ := store.New("")
	bus := event.New()
	c := curve.New("anneal", []curve.Point{{Elapsed: 0, Temp: 560}, {Elapsed: 60, Temp: 460}})
	b := burner.New(st, bus)
	return New(st, bus, c, b)
}

// TestAlarmClearReleasesBeltLatch is the regression test for the
// "belt stays at slow speed after alarm reset" defect.
//
// RaiseAlarm must hold both latches; ClearAlarm must release BOTH.
// Previously ReleaseLatches only released the heater latch, so the
// belt latch stayed "hold" forever and Belt.SetSpeed could never
// climb back out of slowSpeed — the belt stayed slow even after the
// alarm was cleared, cooling product too fast and cracking it at
// the lehr exit.
func TestAlarmClearReleasesBeltLatch(t *testing.T) {
	tm := newTestTemp()

	if err := tm.RaiseAlarm("overtemp"); err != nil {
		t.Fatalf("RaiseAlarm: %v", err)
	}
	if tm.BeltLatch.IsReleased() {
		t.Fatal("belt latch should be held while alarm active")
	}
	if tm.HeaterLatch.IsReleased() {
		t.Fatal("heater latch should be held while alarm active")
	}

	if err := tm.ClearAlarm(); err != nil {
		t.Fatalf("ClearAlarm: %v", err)
	}

	// The crux: clearing the alarm must release the belt latch too.
	if !tm.BeltLatch.IsReleased() {
		t.Fatal("belt latch not released after ClearAlarm — belt cannot speed back up")
	}
	if !tm.HeaterLatch.IsReleased() {
		t.Fatal("heater latch not released after ClearAlarm")
	}
}
