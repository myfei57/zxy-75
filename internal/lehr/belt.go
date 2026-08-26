package lehr

import (
	"errors"
	"strconv"

	"glassmelt/internal/event"
	"glassmelt/internal/store"
	"glassmelt/internal/temp"
)

var ErrSpeedInvalid = errors.New("lehr: belt speed out of range")

const slowSpeed = 1

type Belt struct {
	st    *store.Store
	bus   *event.Bus
	latch *temp.Latch
}

func NewBelt(st *store.Store, bus *event.Bus, t *temp.Temp) *Belt {
	return &Belt{st: st, bus: bus, latch: t.BeltLatch}
}

func (b *Belt) SetSpeed(speed int) (int, error) {
	if speed < 1 || speed > 12 {
		return 0, ErrSpeedInvalid
	}
	if !b.latch.IsReleased() {
		b.st.Put("lehr/belt-cache", "held")
		if err := b.st.Put("lehr/belt-speed", strconv.Itoa(slowSpeed)); err != nil {
			return 0, err
		}
		return slowSpeed, nil
	}
	// Alarm has been reset and the latch is released: drop any stale hold so
	// the requested speed can take effect. Without this the cached "held"
	// marker kept the belt clamped to slowSpeed even after the latch was
	// released.
	b.st.Delete("lehr/belt-cache")
	if err := b.st.Put("lehr/belt-speed", strconv.Itoa(speed)); err != nil {
		return 0, err
	}
	b.bus.Publish(event.TopicBelt, strconv.Itoa(speed))
	return speed, nil
}

func (b *Belt) Speed() (int, error) {
	raw, ok := b.st.Get("lehr/belt-speed")
	if !ok {
		return slowSpeed, nil
	}
	speed, err := strconv.Atoi(raw)
	if err != nil {
		return slowSpeed, nil
	}
	return speed, nil
}

func (b *Belt) Go() bool {
	raw, ok := b.st.Get("lehr/belt-go")
	return ok && raw == "on"
}
