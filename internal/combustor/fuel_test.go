package combustor

import (
	"math"
	"testing"
)

func TestFuelAirRatio(t *testing.T) {
	f := FuelAirRatio(1e6, 42e6)
	if f <= 0 {
		t.Fatalf("fuel-air ratio must be positive: %v", f)
	}
	if FuelAirRatio(1e6, 0) != 0 {
		t.Fatalf("zero LHV must yield 0")
	}
}

func TestEquivalenceRatio(t *testing.T) {
	r := EquivalenceRatio(0.02, 0.04)
	if math.Abs(r-0.5) > 1e-9 {
		t.Fatalf("equivalence ratio=%v want 0.5", r)
	}
}

func TestAdiabaticFlameEstimate(t *testing.T) {
	d := AdiabaticFlameEstimate(1e6, 1005)
	if math.Abs(d-1e6/1005) > 1e-6 {
		t.Fatalf("flame rise wrong: %v", d)
	}
}

func TestHeatReleaseValid(t *testing.T) {
	if !HeatReleaseValid(1e6, 0.02) {
		t.Fatalf("valid release must pass")
	}
	if HeatReleaseValid(-1, 0.02) {
		t.Fatalf("negative heat must fail")
	}
}
