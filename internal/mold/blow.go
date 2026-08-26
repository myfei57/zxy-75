package mold

import (
	"errors"
	"strconv"

	"glassmelt/internal/event"
	"glassmelt/internal/feeder"
)

// ErrMoldNotClosed guards against blowing before the mold halves are fully
// closed; blowing with an open parting line lets molten glass spray out of
// the seam and onto the machine surroundings.
var ErrMoldNotClosed = errors.New("mold: mold must be closed before blow")

func (m *Mold) Blow(f *feeder.Feeder) error {
	if !m.Closed() {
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
	if !m.Closed() {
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
