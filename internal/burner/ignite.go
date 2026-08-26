package burner

import (
	"glassmelt/internal/event"
	"glassmelt/internal/furnace"
)

func (b *Burner) Ignite(gas *furnace.GasLine) error {
	if !b.AirEstablished() {
		return furnace.ErrAirNotEstablished
	}
	if err := gas.Open(b.GasGate()); err != nil {
		return err
	}
	if err := b.st.Put("burner/ignited", "on"); err != nil {
		return err
	}
	b.bus.Publish(event.TopicIgnite, "ignite")
	return nil
}

func (b *Burner) ReIgnite(gas *furnace.GasLine) error {
	if !b.AirEstablished() {
		return furnace.ErrAirNotEstablished
	}
	if err := gas.Open(b.GasGate()); err != nil {
		return err
	}
	if err := b.st.Put("burner/ignited", "on"); err != nil {
		return err
	}
	b.bus.Publish(event.TopicIgnite, "reignite")
	return nil
}
