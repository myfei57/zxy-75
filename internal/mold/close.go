package mold

import (
	"strconv"
)

func (m *Mold) CloseMold() error {
	seq := m.st.NextSeq("mold/closed")
	if err := m.st.Put("mold/closed", "on"); err != nil {
		return err
	}
	return m.st.Put("mold/closed-seq", strconv.FormatUint(seq, 10))
}

func (m *Mold) OpenMold() error {
	seq := m.st.NextSeq("mold/closed")
	if err := m.st.Put("mold/closed", "off"); err != nil {
		return err
	}
	return m.st.Put("mold/closed-seq", strconv.FormatUint(seq, 10))
}

func (m *Mold) Closed() bool {
	raw, ok := m.st.Get("mold/closed")
	return ok && raw == "on"
}

func (m *Mold) ClosedSeq() uint64 {
	return m.st.Seq("mold/closed")
}
