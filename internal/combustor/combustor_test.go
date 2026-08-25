package combustor

import (
	"math"
	"testing"
)

func TestHeatAddedPositive(t *testing.T) {
	q := HeatAdded(600, 1600, 1005)
	if q <= 0 {
		t.Fatalf("heat added must be positive: %v", q)
	}
}

func TestHeatAddedZeroWhenEqual(t *testing.T) {
	if !NoHeatWhenEqual(600, 1005) {
		t.Fatalf("T3==T2 must give zero heat")
	}
}

func TestExitTempForHeatInverse(t *testing.T) {
	t3 := ExitTempForHeat(600, 1e6, 1005)
	q := HeatAdded(600, t3, 1005)
	if math.Abs(q-1e6) > 1e-3 {
		t.Fatalf("round-trip heat mismatch: %v", q)
	}
}

func TestPositiveHeatFlag(t *testing.T) {
	if !PositiveHeat(600, 1600, 1005) {
		t.Fatalf("should be positive heat")
	}
	if PositiveHeat(600, 600, 1005) {
		t.Fatalf("equal temps must not be positive heat")
	}
}

func TestFractionOfTIT(t *testing.T) {
	f := FractionOfTIT(600, 1600, 1005, 1900)
	if f <= 0 || f > 1 {
		t.Fatalf("fraction out of range: %v", f)
	}
	if !Safe(HeatAdded(600, 1600, 1005)) {
		t.Fatalf("heat must be safe/finite")
	}
}
