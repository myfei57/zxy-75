package feeder

import (
	"glassmelt/internal/event"
	"glassmelt/internal/forehearth"
	"glassmelt/internal/store"
)

type Status struct {
	GobFormed bool   `json:"gob_formed"`
	GobSeq    uint64 `json:"gob_seq"`
	CutCount  int    `json:"cut_count"`
	Cycle     string `json:"cycle"`
}

type Feeder struct {
	st   *store.Store
	bus  *event.Bus
	fore *forehearth.Forehearth
}

func New(st *store.Store, bus *event.Bus, f *forehearth.Forehearth) *Feeder {
	return &Feeder{st: st, bus: bus, fore: f}
}

func (f *Feeder) Status() Status {
	return Status{
		GobFormed: f.GobFormed(),
		GobSeq:    f.GobSeq(),
		CutCount:  f.CutCount(),
		Cycle:     f.CycleState(),
	}
}
