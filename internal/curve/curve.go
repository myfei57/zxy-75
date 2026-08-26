package curve

import (
	"errors"
	"sort"
)

var (
	ErrTooFewPoints     = errors.New("curve: at least two points are required")
	ErrElapsedNotSorted = errors.New("curve: elapsed must be strictly increasing")
	ErrTempOutOfRange   = errors.New("curve: temperature out of range")
)

type Point struct {
	Elapsed int `json:"elapsed"`
	Temp    int `json:"temp"`
}

type Curve struct {
	Name   string  `json:"name"`
	Points []Point `json:"points"`
}

func New(name string, points []Point) *Curve {
	return &Curve{Name: name, Points: append([]Point(nil), points...)}
}

func (c *Curve) Validate() error {
	if len(c.Points) < 2 {
		return ErrTooFewPoints
	}
	last := -1
	for _, point := range c.Points {
		if point.Elapsed <= last {
			return ErrElapsedNotSorted
		}
		if point.Temp < 100 || point.Temp > 2000 {
			return ErrTempOutOfRange
		}
		last = point.Elapsed
	}
	return nil
}

func (c *Curve) AnnealAt(elapsed int) (int, bool) {
	if len(c.Points) == 0 {
		return 0, false
	}
	first := c.Points[0]
	if elapsed <= first.Elapsed {
		return first.Temp, elapsed == first.Elapsed
	}
	last := c.Points[len(c.Points)-1]
	if elapsed >= last.Elapsed {
		return last.Temp, elapsed == last.Elapsed
	}
	index := sort.Search(len(c.Points), func(i int) bool {
		return c.Points[i].Elapsed >= elapsed
	})
	upper := c.Points[index]
	lower := c.Points[index-1]
	span := upper.Elapsed - lower.Elapsed
	if span == 0 {
		return lower.Temp, true
	}
	ratio := float64(elapsed-lower.Elapsed) / float64(span)
	temp := lower.Temp + int(float64(upper.Temp-lower.Temp)*ratio)
	return temp, true
}

func (c *Curve) EndTemp() int {
	if len(c.Points) == 0 {
		return 0
	}
	return c.Points[len(c.Points)-1].Temp
}

func (c *Curve) Duration() int {
	if len(c.Points) == 0 {
		return 0
	}
	return c.Points[len(c.Points)-1].Elapsed
}

func (c *Curve) PowerFor(target, current int) int {
	if current >= target {
		return 0
	}
	delta := target - current
	if delta >= 120 {
		return 100
	}
	if delta >= 60 {
		return 65
	}
	if delta >= 20 {
		return 35
	}
	return 15
}
