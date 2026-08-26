package lehr

import (
	"errors"
	"strconv"

	"glassmelt/internal/event"
	"glassmelt/internal/store"
	"glassmelt/internal/temp"
)

var ErrPowerInvalid = errors.New("lehr: heater power out of range")

const lowPower = 20

type Heater struct {
	st   *store.Store
	bus  *event.Bus
	temp *temp.Temp
}

func NewHeater(st *store.Store, bus *event.Bus, t *temp.Temp) *Heater {
	return &Heater{st: st, bus: bus, temp: t}
}

func (h *Heater) SetPower(power int) (int, error) {
	if power < 0 || power > 100 {
		return 0, ErrPowerInvalid
	}
	if !h.temp.HeaterLatch.IsReleased() {
		if err := h.st.Put("lehr/heater-power", strconv.Itoa(lowPower)); err != nil {
			return 0, err
		}
		return lowPower, nil
	}
	goRaw, ok := h.st.Get("lehr/heater-go")
	if !ok || goRaw != "on" {
		if err := h.st.Put("lehr/heater-power", strconv.Itoa(lowPower)); err != nil {
			return 0, err
		}
		return lowPower, nil
	}
	if err := h.st.Put("lehr/heater-power", strconv.Itoa(power)); err != nil {
		return 0, err
	}
	h.bus.Publish(event.TopicHeater, strconv.Itoa(power))
	return power, nil
}

func (h *Heater) AnnealPower(elapsed int) int {
	return h.temp.CurvePower(elapsed)
}

func (h *Heater) Power() (int, error) {
	raw, ok := h.st.Get("lehr/heater-power")
	if !ok {
		return lowPower, nil
	}
	power, err := strconv.Atoi(raw)
	if err != nil {
		return lowPower, nil
	}
	return power, nil
}

func (h *Heater) Go() bool {
	raw, ok := h.st.Get("lehr/heater-go")
	return ok && raw == "on"
}
