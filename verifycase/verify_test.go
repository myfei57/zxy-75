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

func TestGlfLehrTempLatchRelease(t *testing.T) {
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
	power, err := l.Heater.SetPower(65)
	if err != nil {
		t.Fatal(err)
	}
	if power != 20 {
		t.Fatalf("heater must stay at low power while the alarm is active, got %d", power)
	}
	if err := tem.ClearAlarm(); err != nil {
		t.Fatal(err)
	}
	power, err = l.Heater.SetPower(65)
	if err != nil {
		t.Fatal(err)
	}
	if power != 65 {
		t.Fatalf("heater must return to control after the alarm clears, got %d", power)
	}
}
