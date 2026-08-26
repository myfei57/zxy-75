package mold

import (
	"glassmelt/internal/event"
	"glassmelt/internal/feeder"
	"glassmelt/internal/store"
)

type Status struct {
	Closed    bool   `json:"closed"`
	ClosedSeq uint64 `json:"closed_seq"`
	BlowCount int    `json:"blow_count"`
	Fill      bool   `json:"fill_confirmed"`
}

type Mold struct {
	st     *store.Store
	bus    *event.Bus
	feeder *feeder.Feeder
}

func New(st *store.Store, bus *event.Bus, f *feeder.Feeder) *Mold {
	return &Mold{st: st, bus: bus, feeder: f}
}

func (m *Mold) Status() Status {
	return Status{
		Closed:    m.Closed(),
		ClosedSeq: m.ClosedSeq(),
		BlowCount: m.BlowCount(),
		Fill:      m.FillConfirmed(),
	}
}
