package temp

import (
	"glassmelt/internal/burner"
	"glassmelt/internal/curve"
	"glassmelt/internal/event"
	"glassmelt/internal/store"
)

type Status struct {
	Target       int    `json:"target"`
	Stable       bool   `json:"stable"`
	Alarm        string `json:"alarm"`
	AlarmSeq     uint64 `json:"alarm_seq"`
	BeltLatch    string `json:"belt_latch"`
	HeaterLatch  string `json:"heater_latch"`
}

type Temp struct {
	st          *store.Store
	bus         *event.Bus
	curve       *curve.Curve
	BeltLatch   *Latch
	HeaterLatch *Latch
	Tripper     *Tripper
}

func New(st *store.Store, bus *event.Bus, c *curve.Curve, b *burner.Burner) *Temp {
	return &Temp{
		st:          st,
		bus:         bus,
		curve:       c,
		BeltLatch:   NewLatch(st, "belt"),
		HeaterLatch: NewLatch(st, "heater"),
		Tripper:     NewTripper(st, bus, b),
	}
}

func (t *Temp) Status() Status {
	alarm, seq, _ := t.Alarm()
	return Status{
		Target:      t.Target(),
		Stable:      t.Stable(),
		Alarm:       alarm,
		AlarmSeq:    seq,
		BeltLatch:   t.BeltLatch.State(),
		HeaterLatch: t.HeaterLatch.State(),
	}
}
