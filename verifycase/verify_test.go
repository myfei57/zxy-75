package verifycase

import (
	"testing"

	"glassmelt/internal/burner"
	"glassmelt/internal/curve"
	"glassmelt/internal/event"
	"glassmelt/internal/lehr"
	"glassmelt/internal/store"
	"glassmelt/internal/temp"
)

func TestGlfLehrBeltLatchReset(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	burn := burner.New(st, bus)
	c := curve.New("test", []curve.Point{{Elapsed: 0, Temp: 600}, {Elapsed: 100, Temp: 400}})
	tem := temp.New(st, bus, c, burn)
	l := lehr.New(st, bus, tem, c)
	if err := tem.RaiseAlarm("overheat"); err != nil {
		t.Fatal(err)
	}
	speed, err := l.Belt.SetSpeed(5)
	if err != nil {
		t.Fatal(err)
	}
	if speed != 1 {
		t.Fatalf("belt must stay slow while the latch is held, got %d", speed)
	}
	if err := tem.ClearAlarm(); err != nil {
		t.Fatal(err)
	}
	speed, err = l.Belt.SetSpeed(5)
	if err != nil {
		t.Fatal(err)
	}
	if speed != 5 {
		t.Fatalf("belt must return to normal after the alarm clears, got %d", speed)
	}
}
