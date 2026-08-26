package forehearth

import (
	"glassmelt/internal/event"
	"glassmelt/internal/store"
	"glassmelt/internal/temp"
)

type Status struct {
	Gate   string `json:"gate"`
	Target int    `json:"target"`
	Stable bool   `json:"stable"`
}

type Forehearth struct {
	st   *store.Store
	bus  *event.Bus
	temp *temp.Temp
}

func New(st *store.Store, bus *event.Bus, t *temp.Temp) *Forehearth {
	return &Forehearth{st: st, bus: bus, temp: t}
}

func (f *Forehearth) Status() Status {
	return Status{
		Gate:   f.Gate(),
		Target: f.Target(),
		Stable: f.temp.Stable(),
	}
}
