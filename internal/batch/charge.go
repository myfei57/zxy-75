package batch

import (
	"glassmelt/internal/event"
	"glassmelt/internal/furnace"
	"glassmelt/internal/store"
)

type Charger struct {
	st  *store.Store
	bus *event.Bus
}

func NewCharger(st *store.Store, bus *event.Bus) *Charger {
	return &Charger{st: st, bus: bus}
}

func (c *Charger) Start(probe *furnace.Probe) error {
	if err := furnace.RequireLevel(probe); err != nil {
		return err
	}
	if err := c.st.Put("batch/charge", "on"); err != nil {
		return err
	}
	if err := c.st.Put("batch/charge-mode", "start"); err != nil {
		return err
	}
	c.bus.Publish(event.TopicCharger, "start")
	return nil
}

func (c *Charger) Resume(probe *furnace.Probe) error {
	if err := furnace.RequireLevel(probe); err != nil {
		return err
	}
	if err := c.st.Put("batch/charge", "on"); err != nil {
		return err
	}
	if err := c.st.Put("batch/charge-mode", "resume"); err != nil {
		return err
	}
	c.bus.Publish(event.TopicCharger, "resume")
	return nil
}

func (c *Charger) Stop() error {
	if err := c.st.Put("batch/charge", "off"); err != nil {
		return err
	}
	c.bus.Publish(event.TopicCharger, "stop")
	return nil
}

func (c *Charger) IsCharging() bool {
	raw, ok := c.st.Get("batch/charge")
	return ok && raw == "on"
}

func (c *Charger) IsResumed() bool {
	raw, ok := c.st.Get("batch/charge-mode")
	return ok && raw == "resume"
}

func (c *Charger) Mode() string {
	raw, ok := c.st.Get("batch/charge-mode")
	if !ok {
		return "idle"
	}
	return raw
}
