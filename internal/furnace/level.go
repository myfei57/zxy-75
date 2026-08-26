package furnace

import (
	"errors"
	"fmt"
	"time"

	"glassmelt/internal/store"
)

var ErrLevelNotConfirmed = errors.New("furnace: glass level is not confirmed")

type levelRecord struct {
	LevelMM int    `json:"level_mm"`
	Seq     uint64 `json:"seq"`
	At      string `json:"at"`
}

type Probe struct {
	st *store.Store
}

func NewProbe(st *store.Store) *Probe {
	return &Probe{st: st}
}

func (p *Probe) Confirm(levelMM int) error {
	if levelMM <= 0 || levelMM > 3000 {
		return fmt.Errorf("furnace: invalid level %d", levelMM)
	}
	seq := p.st.NextSeq("furnace/level")
	record := levelRecord{
		LevelMM: levelMM,
		Seq:     seq,
		At:      time.Now().Format(time.RFC3339),
	}
	raw, err := store.EncodeJSON(record)
	if err != nil {
		return err
	}
	if err := p.st.Put("furnace/level", raw); err != nil {
		return err
	}
	return p.st.Put("furnace/level-seq", uint64String(seq))
}

func (p *Probe) Confirmed() bool {
	raw, ok := p.st.Get("furnace/level")
	if !ok {
		return false
	}
	var record levelRecord
	if err := store.DecodeJSON(raw, &record); err != nil {
		return false
	}
	return record.Seq > 0
}

func (p *Probe) Level() (int, bool) {
	raw, ok := p.st.Get("furnace/level")
	if !ok {
		return 0, false
	}
	var record levelRecord
	if err := store.DecodeJSON(raw, &record); err != nil {
		return 0, false
	}
	return record.LevelMM, true
}

func (p *Probe) Clear() error {
	if err := p.st.Delete("furnace/level"); err != nil {
		if err == store.ErrKeyNotFound {
			return nil
		}
		return err
	}
	return nil
}

func RequireLevel(p *Probe) error {
	if p == nil || !p.Confirmed() {
		return ErrLevelNotConfirmed
	}
	raw, ok := p.st.Get("furnace/level")
	if !ok {
		return ErrLevelNotConfirmed
	}
	var record levelRecord
	if err := store.DecodeJSON(raw, &record); err != nil {
		return err
	}
	if record.Seq != p.st.Seq("furnace/level") {
		return ErrLevelNotConfirmed
	}
	return nil
}
