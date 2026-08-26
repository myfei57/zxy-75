package lehr

import (
	"testing"

	"glassmelt/internal/burner"
	"glassmelt/internal/curve"
	"glassmelt/internal/event"
	"glassmelt/internal/store"
	"glassmelt/internal/temp"
)

func newLehrForTest(t *testing.T) (*Lehr, *temp.Temp) {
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
	tm := temp.New(st, bus, c, burn)
	return New(st, bus, tm, c), tm
}

// TestBeltSpeedRecoversAfterAlarmReset reproduces the field fault: once an
// overtemp alarm pins the belt to slow speed, clearing the alarm and
// resetting must allow SetSpeed to drive the belt back up. Before the fix,
// the belt latch was never released, so SetSpeed stayed clamped to slowSpeed
// even with the alarm cleared.
func TestBeltSpeedRecoversAfterAlarmReset(t *testing.T) {
	l, tm := newLehrForTest(t)

	// During an alarm the belt is forced down to slow speed regardless of the
	// requested speed.
	if err := tm.RaiseAlarm("overtemp"); err != nil {
		t.Fatalf("RaiseAlarm: %v", err)
	}
	got, err := l.Belt.SetSpeed(8)
	if err != nil {
		t.Fatalf("SetSpeed during alarm: %v", err)
	}
	if got != 1 {
		t.Fatalf("during alarm speed = %d, want slow speed 1", got)
	}

	// Clearing the alarm releases the belt latch and re-enables go, so a
	// subsequent speed command must actually take effect.
	if err := tm.ClearAlarm(); err != nil {
		t.Fatalf("ClearAlarm: %v", err)
	}
	got, err = l.Belt.SetSpeed(8)
	if err != nil {
		t.Fatalf("SetSpeed after reset: %v", err)
	}
	if got != 8 {
		t.Fatalf("after reset speed = %d, want 8 (belt still clamped to slow)", got)
	}
	if cur, _ := l.Belt.Speed(); cur != 8 {
		t.Fatalf("persisted belt speed = %d, want 8", cur)
	}
}
