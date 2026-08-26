package temp

import (
	"glassmelt/internal/burner"
	"glassmelt/internal/event"
	"glassmelt/internal/store"
)

type Tripper struct {
	st     *store.Store
	bus    *event.Bus
	burner *burner.Burner
}

func NewTripper(st *store.Store, bus *event.Bus, b *burner.Burner) *Tripper {
	return &Tripper{st: st, bus: bus, burner: b}
}

func (t *Tripper) Trip(zone string) error {
	if err := t.burner.Trip(zone); err != nil {
		return err
	}
	t.bus.Publish(event.TopicTrip, zone)
	return nil
}
