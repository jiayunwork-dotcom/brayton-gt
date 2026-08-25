package compressor

import (
	"math"
	"testing"
)

func TestTemperatureRisePositive(t *testing.T) {
	r := TemperatureRise(288, 12, 1.4, 0.9)
	if r <= 0 {
		t.Fatalf("compressor rise must be positive: %v", r)
	}
}

func TestPressureRatioForRiseInverse(t *testing.T) {
	rp := PressureRatioForRise(288, 312, 1.4, 1)
	t2 := ExitTemp(288, rp, 1.4, 1)
	if math.Abs((t2-288)-312) > 1e-3 {
		t.Fatalf("inverse rise mismatch: %v", t2-288)
	}
}

func TestPolytropicApproxAboveIsentropic(t *testing.T) {
	poly := PolytropicApprox(288, 12, 1.4, 0.9)
	iso := IsentropicExitTemp(288, 12, 1.4)
	if poly <= iso {
		t.Fatalf("polytropic approx should exceed isentropic: %v vs %v", poly, iso)
	}
}

func TestMaxRiseSelectsLargest(t *testing.T) {
	max := MaxRise(288, []float64{5, 12, 20}, 1.4, 0.9)
	if max <= 0 {
		t.Fatalf("max rise must be positive: %v", max)
	}
}
