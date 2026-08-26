package mold

import (
	"errors"
	"strconv"

	"glassmelt/internal/event"
	"glassmelt/internal/feeder"
)

var ErrMoldNotClosed = errors.New("mold: mold is not closed before blow")

func (m *Mold) Blow(f *feeder.Feeder) error {
	if !m.Closed() || !f.CycleReady() {
		return ErrMoldNotClosed
	}
	count := m.BlowCount() + 1
	if err := m.st.Put("mold/blow", strconv.Itoa(count)); err != nil {
		return err
	}
	m.bus.Publish(event.TopicBlow, "blow")
	return nil
}

func (m *Mold) RetryBlow(f *feeder.Feeder) error {
	if !m.Closed() || !f.CycleReady() {
		return ErrMoldNotClosed
	}
	if err := m.st.Put("mold/blow-mode", "retry"); err != nil {
		return err
	}
	m.bus.Publish(event.TopicBlow, "retry")
	return nil
}

func (m *Mold) BlowCount() int {
	raw, ok := m.st.Get("mold/blow")
	if !ok {
		return 0
	}
	count, err := strconv.Atoi(raw)
	if err != nil {
		return 0
	}
	return count
}
