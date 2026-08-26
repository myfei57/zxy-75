package lehr

import (
	"glassmelt/internal/curve"
	"glassmelt/internal/event"
	"glassmelt/internal/store"
	"glassmelt/internal/temp"
)

type Status struct {
	BeltSpeed   int  `json:"belt_speed"`
	BeltGo      bool `json:"belt_go"`
	HeaterPower int  `json:"heater_power"`
	HeaterGo    bool `json:"heater_go"`
}

type Lehr struct {
	st     *store.Store
	bus    *event.Bus
	temp   *temp.Temp
	curve  *curve.Curve
	Belt   *Belt
	Heater *Heater
}

func New(st *store.Store, bus *event.Bus, t *temp.Temp, c *curve.Curve) *Lehr {
	return &Lehr{
		st:     st,
		bus:    bus,
		temp:   t,
		curve:  c,
		Belt:   NewBelt(st, bus, t),
		Heater: NewHeater(st, bus, t),
	}
}

func (l *Lehr) Status() Status {
	speed, _ := l.Belt.Speed()
	power, _ := l.Heater.Power()
	return Status{
		BeltSpeed:   speed,
		BeltGo:      l.Belt.Go(),
		HeaterPower: power,
		HeaterGo:    l.Heater.Go(),
	}
}
