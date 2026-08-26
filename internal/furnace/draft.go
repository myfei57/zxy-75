package furnace

import (
	"errors"
	"strconv"

	"glassmelt/internal/store"
)

var ErrAirStillOpen = errors.New("furnace: combustion air must close before the draft stops")

type Draft struct {
	st *store.Store
}

func NewDraft(st *store.Store) *Draft {
	return &Draft{st: st}
}

func (d *Draft) Start() error {
	seq := d.st.NextSeq("furnace/draft")
	if err := d.st.Put("furnace/draft", "on"); err != nil {
		return err
	}
	return d.st.Put("furnace/draft-seq", uint64String(seq))
}

func (d *Draft) Stop() error {
	air, ok := d.st.Get("burner/air")
	if !ok || air != "off" {
		return ErrAirStillOpen
	}
	order := d.st.NextSeq("shutdown-order")
	if err := d.st.Put("furnace/draft", "off"); err != nil {
		return err
	}
	if err := d.st.Put("furnace/draft-off-order", uint64String(order)); err != nil {
		return err
	}
	return d.st.Put("furnace/draft-off-seq", uint64String(d.st.Seq("furnace/draft")))
}

func (d *Draft) IsOn() bool {
	raw, ok := d.st.Get("furnace/draft")
	if !ok {
		return false
	}
	return raw == "on"
}

func (d *Draft) OffOrder() uint64 {
	raw, ok := d.st.Get("furnace/draft-off-order")
	if !ok {
		return 0
	}
	value, err := strconv.ParseUint(raw, 10, 64)
	if err != nil {
		return 0
	}
	return value
}
