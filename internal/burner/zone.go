package burner

import (
	"errors"
	"strconv"

	"glassmelt/internal/store"
)

var (
	ErrZoneUnknown  = errors.New("burner: unknown burner zone")
	ErrZoneMapStale = errors.New("burner: zone map is stale")
)

func (b *Burner) RefreshMap(zones []string) error {
	raw, err := store.EncodeJSON(zones)
	if err != nil {
		return err
	}
	seq := b.st.NextSeq("burner/zone")
	if err := b.st.Put("burner/zone-map", raw); err != nil {
		return err
	}
	return b.st.Put("burner/zone-seq", strconv.FormatUint(seq, 10))
}

func (b *Burner) ZoneMap() []string {
	raw, ok := b.st.Get("burner/zone-map")
	if !ok {
		return []string{}
	}
	var zones []string
	if err := store.DecodeJSON(raw, &zones); err != nil {
		return []string{}
	}
	return zones
}

func (b *Burner) ZoneSeq() uint64 {
	return b.st.Seq("burner/zone")
}

func (b *Burner) TripWith(zone string, zones []string) error {
	found := false
	for _, item := range zones {
		if item == zone {
			found = true
			break
		}
	}
	if !found {
		return ErrZoneUnknown
	}
	return b.st.Put("burner/tripped", zone)
}

func (b *Burner) Trip(zone string) error {
	if b.st.Seq("burner/zone") != b.st.Seq("furnace/zone") {
		return ErrZoneMapStale
	}
	return b.TripWith(zone, b.ZoneMap())
}

func (b *Burner) Tripped() string {
	raw, ok := b.st.Get("burner/tripped")
	if !ok {
		return ""
	}
	return raw
}
