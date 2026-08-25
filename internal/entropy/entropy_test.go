package entropy

import (
	"math"
	"testing"

	"brayton-gt/internal/state"
)

func TestRelativeZeroSameState(t *testing.T) {
	if math.Abs(Relative(500, 500, 1, 1, 1.4)) > 1e-12 {
		t.Fatalf("same state entropy diff must be 0")
	}
}

func TestRelativeCompressionPositive(t *testing.T) {
	s := Relative(600, 288, 12, 1, 1.4)
	if s <= 0 {
		t.Fatalf("compression entropy must be positive: %v", s)
	}
}

func TestCoordReference(t *testing.T) {
	c := Coord(288, 1, 1, 1.4)
	if math.Abs(c) > 1e-12 {
		t.Fatalf("reference coord must be 0: %v", c)
	}
}

func TestBraytonPathFourPlusOne(t *testing.T) {
	c := state.Cycle{T1: 288, T2: 600, T3: 1600, T4: 900}
	pts := BraytonPath(c, 12, 1.4)
	if len(pts) != 5 {
		t.Fatalf("expected 5 path points (closed loop), got %d", len(pts))
	}
	sMin, sMax, tMin, tMax := Bounds(pts)
	if tMin != 288 || tMax != 1600 {
		t.Fatalf("bounds wrong: %v %v %v %v", sMin, sMax, tMin, tMax)
	}
	if sMax <= sMin {
		t.Fatalf("entropy must span a positive range")
	}
}
