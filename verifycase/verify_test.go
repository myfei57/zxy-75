package verifycase

import (
	"math"
	"testing"

	"glassmelt/internal/batch"
	"glassmelt/internal/event"
	"glassmelt/internal/furnace"
	"glassmelt/internal/store"
)

func TestGlfBatchBaselineFresh(t *testing.T) {
	st, err := store.New("")
	if err != nil {
		t.Fatal(err)
	}
	bus := event.New()
	scale := batch.NewScale(st, bus)
	mixer := furnace.NewMixer(st)
	if err := scale.Recalibrate(2.5); err != nil {
		t.Fatal(err)
	}
	weights, err := mixer.Mix(map[string]float64{"sand": 100})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(weights["sand"]-102.5) > 0.001 {
		t.Fatalf("mix must use the recalibrated offset, got %v", weights["sand"])
	}
	if err := scale.Recalibrate(-1); err != nil {
		t.Fatal(err)
	}
	weights, err = mixer.Mix(map[string]float64{"sand": 100})
	if err != nil {
		t.Fatal(err)
	}
	if math.Abs(weights["sand"]-99) > 0.001 {
		t.Fatalf("mix must follow the latest calibration, got %v", weights["sand"])
	}
}
