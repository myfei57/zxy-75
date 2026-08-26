package batch

import (
	"glassmelt/internal/event"
	"glassmelt/internal/store"
)

type Status struct {
	Charging     bool    `json:"charging"`
	Resumed      bool    `json:"resumed"`
	Mode         string  `json:"mode"`
	Baseline     float64 `json:"baseline"`
	BaselineSeq  uint64  `json:"baseline_seq"`
}

type Batch struct {
	st      *store.Store
	bus     *event.Bus
	Charger *Charger
	Scale   *Scale
}

func New(st *store.Store, bus *event.Bus) *Batch {
	return &Batch{
		st:      st,
		bus:     bus,
		Charger: NewCharger(st, bus),
		Scale:   NewScale(st, bus),
	}
}

func (b *Batch) Status() Status {
	offset, seq, _ := b.Scale.Current()
	return Status{
		Charging:    b.Charger.IsCharging(),
		Resumed:     b.Charger.IsResumed(),
		Mode:        b.Charger.Mode(),
		Baseline:    offset,
		BaselineSeq: seq,
	}
}
