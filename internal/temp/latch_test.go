package temp

import (
	"testing"

	"glassmelt/internal/burner"
	"glassmelt/internal/curve"
	"glassmelt/internal/event"
	"glassmelt/internal/store"
)

func newTempForTest(t *testing.T) *Temp {
	t.Helper()
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	c := curve.New("lehr-default", []curve.Point{
		{Elapsed: 0, Temp: 560},
		{Elapsed: 900, Temp: 480},
	})
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	burn := burner.New(st, bus)
	return New(st, bus, c, burn)
}

// TestAlarmClearReleasesBothLatches guards the regression where ClearAlarm
// released only the heater latch and left the belt latch held, so the belt
// stayed pinned at its slow speed even after the alarm was reset.
func TestAlarmClearReleasesBothLatches(t *testing.T) {
	tm := newTempForTest(t)

	if err := tm.RaiseAlarm("overtemp"); err != nil {
		t.Fatalf("RaiseAlarm: %v", err)
	}
	if tm.BeltLatch.State() != "hold" {
		t.Fatalf("belt latch should be held during alarm, got %q", tm.BeltLatch.State())
	}
	if tm.HeaterLatch.State() != "hold" {
		t.Fatalf("heater latch should be held during alarm, got %q", tm.HeaterLatch.State())
	}
	if tm.BeltLatch.IsReleased() {
		t.Fatal("belt latch should not report released during alarm")
	}

	if err := tm.ClearAlarm(); err != nil {
		t.Fatalf("ClearAlarm: %v", err)
	}

	// The core of the bug: the belt latch must be released once the alarm
	// is cleared, otherwise Belt.SetSpeed keeps the belt at slowSpeed.
	if !tm.BeltLatch.IsReleased() {
		t.Fatal("belt latch must be released after ClearAlarm (was left held)")
	}
	if !tm.HeaterLatch.IsReleased() {
		t.Fatal("heater latch must be released after ClearAlarm")
	}
}
