package burner

import (
	"glassmelt/internal/event"
	"glassmelt/internal/store"
)

type Status struct {
	AirOn   bool     `json:"air_on"`
	GasOpen bool     `json:"gas_open"`
	Ignited bool     `json:"ignited"`
	Zones   []string `json:"zones"`
	ZoneSeq uint64   `json:"zone_seq"`
	Tripped string   `json:"tripped"`
}

type Burner struct {
	st  *store.Store
	bus *event.Bus
}

func New(st *store.Store, bus *event.Bus) *Burner {
	return &Burner{st: st, bus: bus}
}

func (b *Burner) Status() Status {
	airRaw, _ := b.st.Get("burner/air")
	gasRaw, _ := b.st.Get("furnace/gas")
	ignRaw, _ := b.st.Get("burner/ignited")
	return Status{
		AirOn:   airRaw == "on",
		GasOpen: gasRaw != "" && gasRaw != "0",
		Ignited: ignRaw == "on",
		Zones:   b.ZoneMap(),
		ZoneSeq: b.ZoneSeq(),
		Tripped: b.Tripped(),
	}
}
