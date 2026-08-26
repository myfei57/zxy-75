package forehearth

import (
	"errors"

	"glassmelt/internal/event"
)

var ErrTempNotStable = errors.New("forehearth: temperature is not stable")

func (f *Forehearth) OpenGate() error {
	if !f.StableGate() {
		return ErrTempNotStable
	}
	if err := f.st.Put("forehearth/gate", "open"); err != nil {
		return err
	}
	f.bus.Publish(event.TopicGate, "open")
	return nil
}

func (f *Forehearth) ReheatOpen() error {
	if !f.StableGate() {
		return ErrTempNotStable
	}
	if err := f.st.Put("forehearth/gate", "reopen"); err != nil {
		return err
	}
	f.bus.Publish(event.TopicGate, "reopen")
	return nil
}

func (f *Forehearth) CloseGate() error {
	if err := f.st.Put("forehearth/gate", "closed"); err != nil {
		return err
	}
	f.bus.Publish(event.TopicGate, "closed")
	return nil
}

func (f *Forehearth) Gate() string {
	raw, ok := f.st.Get("forehearth/gate")
	if !ok {
		return "closed"
	}
	return raw
}

func (f *Forehearth) IsOpen() bool {
	gate := f.Gate()
	return gate == "open" || gate == "reopen"
}
