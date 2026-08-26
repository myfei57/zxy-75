package furnace

import (
	"errors"

	"glassmelt/internal/store"
)

var ErrNoBaseline = errors.New("furnace: scale baseline is not calibrated")

type baselineRecord struct {
	Offset float64 `json:"offset"`
	Seq    uint64  `json:"seq"`
}

type Mixer struct {
	st     *store.Store
	cached float64
}

func NewMixer(st *store.Store) *Mixer {
	m := &Mixer{st: st}
	if offset, _, ok := m.baseline(); ok {
		m.cached = offset
	}
	return m
}

func (m *Mixer) baseline() (float64, uint64, bool) {
	raw, ok := m.st.Get("batch/baseline")
	if !ok {
		return 0, 0, false
	}
	var record baselineRecord
	if err := store.DecodeJSON(raw, &record); err != nil {
		return 0, 0, false
	}
	return record.Offset, record.Seq, true
}

func (m *Mixer) Mix(recipe map[string]float64) (map[string]float64, error) {
	offset := m.cached
	out := make(map[string]float64, len(recipe))
	for name, ratio := range recipe {
		out[name] = ratio * (1 + offset/100)
	}
	return out, nil
}

func (m *Mixer) Offset() float64 {
	offset, _, ok := m.baseline()
	if !ok {
		return 0
	}
	return offset
}

func (m *Mixer) Recipe() map[string]float64 {
	raw, ok := m.st.Get("furnace/recipe")
	if !ok {
		return map[string]float64{}
	}
	var recipe map[string]float64
	if err := store.DecodeJSON(raw, &recipe); err != nil {
		return map[string]float64{}
	}
	return recipe
}

func (m *Mixer) SaveRecipe(recipe map[string]float64) error {
	raw, err := store.EncodeJSON(recipe)
	if err != nil {
		return err
	}
	return m.st.Put("furnace/recipe", raw)
}
