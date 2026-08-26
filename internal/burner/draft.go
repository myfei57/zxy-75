package burner

import (
	"glassmelt/internal/event"
	"glassmelt/internal/furnace"
)

func (b *Burner) Shutdown(gas *furnace.GasLine, draft *furnace.Draft) error {
	if err := gas.Close(); err != nil {
		return err
	}
	if err := draft.Stop(); err != nil {
		return err
	}
	if err := b.CloseAir(); err != nil {
		return err
	}
	if err := b.st.Put("burner/shutdown", "ok"); err != nil {
		return err
	}
	b.bus.Publish(event.TopicDraftStop, "shutdown")
	return nil
}

func (b *Burner) ShutdownState() string {
	raw, ok := b.st.Get("burner/shutdown")
	if !ok {
		return "idle"
	}
	return raw
}
