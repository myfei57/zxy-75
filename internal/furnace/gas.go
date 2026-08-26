package furnace

import (
	"errors"

	"glassmelt/internal/store"
)

var (
	ErrAirNotEstablished = errors.New("furnace: combustion air is not established")
	ErrStaleAirRecord    = errors.New("furnace: air record is older than the last purge")
)

type GasLine struct {
	st *store.Store
}

func NewGasLine(st *store.Store) *GasLine {
	return &GasLine{st: st}
}

func (g *GasLine) Open(airEstablished bool) error {
	if !airEstablished {
		return ErrAirNotEstablished
	}
	airSeq := g.st.Seq("burner/air")
	purgeSeq := g.st.Seq("furnace/purge")
	if purgeSeq > airSeq {
		return ErrStaleAirRecord
	}
	seq := g.st.NextSeq("furnace/gas")
	if err := g.st.Put("furnace/gas", uint64String(seq)); err != nil {
		return err
	}
	return g.st.Put("furnace/gas-seq", uint64String(seq))
}

func (g *GasLine) Close() error {
	seq := g.st.NextSeq("furnace/purge")
	if err := g.st.Put("furnace/gas", "0"); err != nil {
		return err
	}
	return g.st.Put("furnace/purge-seq", uint64String(seq))
}

func (g *GasLine) IsOpen() bool {
	raw, ok := g.st.Get("furnace/gas")
	if !ok {
		return false
	}
	return raw != "0"
}
