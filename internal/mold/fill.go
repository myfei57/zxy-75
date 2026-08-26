package mold

import (
	"strconv"
)

func (m *Mold) ConfirmFill(gobSeq uint64) error {
	if err := m.st.Put("mold/fill", "confirmed"); err != nil {
		return err
	}
	return m.st.Put("mold/fill-gob-seq", strconv.FormatUint(gobSeq, 10))
}

func (m *Mold) FillConfirmed() bool {
	raw, ok := m.st.Get("mold/fill")
	if !ok || raw != "confirmed" {
		return false
	}
	fillGob, ok := m.st.Get("mold/fill-gob-seq")
	if !ok {
		return false
	}
	currentGob := m.st.Seq("feeder/gob")
	return strconv.FormatUint(currentGob, 10) == fillGob
}
