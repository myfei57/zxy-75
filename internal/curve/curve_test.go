package curve

import "testing"

func TestAnnealAtInterpolation(t *testing.T) {
	c := New("test", []Point{
		{Elapsed: 0, Temp: 600},
		{Elapsed: 600, Temp: 400},
	})
	if err := c.Validate(); err != nil {
		t.Fatal(err)
	}
	temp, ok := c.AnnealAt(300)
	if !ok || temp != 500 {
		t.Fatalf("expected 500, got %d (ok=%v)", temp, ok)
	}
	if got := c.EndTemp(); got != 400 {
		t.Fatalf("end temp = %d", got)
	}
}

func TestValidateRejectsBadPoints(t *testing.T) {
	c := New("bad", []Point{
		{Elapsed: 10, Temp: 600},
		{Elapsed: 5, Temp: 400},
	})
	if err := c.Validate(); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestPowerFor(t *testing.T) {
	c := New("power", []Point{{Elapsed: 0, Temp: 500}})
	if got := c.PowerFor(500, 400); got != 65 {
		t.Fatalf("power = %d", got)
	}
	if got := c.PowerFor(500, 470); got != 35 {
		t.Fatalf("power = %d", got)
	}
}
