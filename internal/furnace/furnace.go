package furnace

import (
	"strconv"
	"strings"

	"glassmelt/internal/event"
	"glassmelt/internal/store"
)

type Status struct {
	LevelConfirmed bool     `json:"level_confirmed"`
	LevelMM        int      `json:"level_mm"`
	GasOpen        bool     `json:"gas_open"`
	DraftOn        bool     `json:"draft_on"`
	Zones          []string `json:"zones"`
	ZoneSeq        uint64   `json:"zone_seq"`
	MixBaseline    float64  `json:"mix_baseline"`
}

type Furnace struct {
	st    *store.Store
	bus   *event.Bus
	Probe *Probe
	Gas   *GasLine
	Mixer *Mixer
	Draft *Draft
}

func New(st *store.Store, bus *event.Bus) *Furnace {
	return &Furnace{
		st:    st,
		bus:   bus,
		Probe: NewProbe(st),
		Gas:   NewGasLine(st),
		Mixer: NewMixer(st),
		Draft: NewDraft(st),
	}
}

func (f *Furnace) Rebuild(zones []string) error {
	raw, err := store.EncodeJSON(zones)
	if err != nil {
		return err
	}
	seq := f.st.NextSeq("furnace/zone")
	if err := f.st.Put("furnace/zone-map", raw); err != nil {
		return err
	}
	f.st.Put("furnace/zone-seq", uint64String(seq))
	f.bus.Publish(event.TopicRebuild, strings.Join(zones, ","))
	return nil
}

func (f *Furnace) Zones() []string {
	raw, ok := f.st.Get("furnace/zone-map")
	if !ok {
		return []string{}
	}
	var zones []string
	if err := store.DecodeJSON(raw, &zones); err != nil {
		return []string{}
	}
	return zones
}

func (f *Furnace) ZoneSeq() uint64 {
	return f.st.Seq("furnace/zone")
}

func (f *Furnace) Status() Status {
	level, ok := f.Probe.Level()
	status := Status{
		LevelConfirmed: f.Probe.Confirmed(),
		GasOpen:        f.Gas.IsOpen(),
		DraftOn:        f.Draft.IsOn(),
		Zones:          f.Zones(),
		ZoneSeq:        f.ZoneSeq(),
		MixBaseline:    f.Mixer.Offset(),
	}
	if ok {
		status.LevelMM = level
	}
	return status
}

func uint64String(value uint64) string {
	return strconv.FormatUint(value, 10)
}
