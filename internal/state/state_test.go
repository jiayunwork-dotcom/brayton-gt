package state

import (
	"math"
	"testing"
)

func TestTemperaturesOrder(t *testing.T) {
	c := Cycle{T1: 288, T2: 600, T3: 1600, T4: 900}
	ts := c.Temperatures()
	if ts[0] != 288 || ts[3] != 900 {
		t.Fatalf("temperature order wrong: %v", ts)
	}
}

func TestMaxIsTIT(t *testing.T) {
	c := Cycle{T1: 288, T2: 600, T3: 1600, T4: 900}
	if c.Max() != 1600 {
		t.Fatalf("max should be T3 (TIT): %v", c.Max())
	}
}

func TestDimensionlessEntropyZeroForSame(t *testing.T) {
	s := DimensionlessEntropy(500, 500, 1, 1.4)
	if math.Abs(s) > 1e-12 {
		t.Fatalf("entropy diff must be 0: %v", s)
	}
}

func TestTSPathHasFourPoints(t *testing.T) {
	c := Cycle{T1: 288, T2: 600, T3: 1600, T4: 900}
	pts := TSPath(c, 12, 1.4)
	if len(pts) != 4 {
		t.Fatalf("expected 4 TS points, got %d", len(pts))
	}
	if pts[0].T != 288 {
		t.Fatalf("first point temperature wrong: %v", pts[0].T)
	}
}
