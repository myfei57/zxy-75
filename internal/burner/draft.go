package burner

import (
	"errors"
	"fmt"

	"glassmelt/internal/event"
	"glassmelt/internal/furnace"
)

var ErrShutdownOrder = errors.New("burner: combustion air must close before the draft fan stops")

func (b *Burner) Shutdown(gas *furnace.GasLine, draft *furnace.Draft) error {
	if err := gas.Close(); err != nil {
		return err
	}
	if err := b.CloseAir(); err != nil {
		return err
	}
	if err := draft.Stop(); err != nil {
		return err
	}
	airOrder := b.AirOffOrder()
	draftOrder := draft.OffOrder()
	if airOrder == 0 || draftOrder == 0 || draftOrder <= airOrder {
		return ErrShutdownOrder
	}
	if err := b.st.Put("burner/shutdown", "ok"); err != nil {
		return err
	}
	b.bus.Publish(event.TopicDraftStop, fmt.Sprintf("air=%d draft=%d", airOrder, draftOrder))
	return nil
}

func (b *Burner) ShutdownState() string {
	raw, ok := b.st.Get("burner/shutdown")
	if !ok {
		return "idle"
	}
	return raw
}
