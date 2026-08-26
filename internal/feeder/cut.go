package feeder

import (
	"strconv"

	"glassmelt/internal/event"
)

type FillChecker interface {
	FillConfirmed() bool
}

func (f *Feeder) Cut(fill FillChecker) error {
	if !f.GobFormed() || !fill.FillConfirmed() {
		return ErrGobNotFormed
	}
	count := f.CutCount() + 1
	if err := f.st.Put("feeder/cut", strconv.Itoa(count)); err != nil {
		return err
	}
	f.bus.Publish(event.TopicCut, "cut")
	return nil
}

func (f *Feeder) RecoveryCut(fill FillChecker) error {
	if !f.GobFormed() || !fill.FillConfirmed() {
		return ErrGobNotFormed
	}
	if err := f.st.Put("feeder/cut-mode", "recovery"); err != nil {
		return err
	}
	f.bus.Publish(event.TopicCut, "recovery")
	return nil
}

func (f *Feeder) CutCount() int {
	raw, ok := f.st.Get("feeder/cut")
	if !ok {
		return 0
	}
	count, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return count
}
