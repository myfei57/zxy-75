package feeder

import (
	"strconv"

	"glassmelt/internal/store"
)

func (f *Feeder) ConfirmCycle(moldClosedSeq uint64) error {
	if err := f.st.Put("feeder/cycle", "ready"); err != nil {
		return err
	}
	return f.st.Put("feeder/cycle-mold-seq", strconv.FormatUint(moldClosedSeq, 10))
}

func (f *Feeder) CycleReady() bool {
	raw, ok := f.st.Get("feeder/cycle")
	if !ok || raw != "ready" {
		return false
	}
	cycleMold, ok := f.st.Get("feeder/cycle-mold-seq")
	if !ok {
		return false
	}
	currentMold := f.st.Seq("mold/closed")
	return strconv.FormatUint(currentMold, 10) == cycleMold
}

func (f *Feeder) ClearCycle() error {
	if err := f.st.Delete("feeder/cycle"); err != nil {
		if err == store.ErrKeyNotFound {
			return nil
		}
		return err
	}
	return f.st.Delete("feeder/cycle-mold-seq")
}

func (f *Feeder) CycleState() string {
	raw, ok := f.st.Get("feeder/cycle")
	if !ok {
		return "idle"
	}
	return raw
}
