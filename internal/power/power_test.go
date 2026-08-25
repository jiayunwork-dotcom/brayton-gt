package power

import (
	"math"
	"testing"
)

func TestPowBasic(t *testing.T) {
	got := Pow(2, 3)
	if math.Abs(got-8) > 1e-9 {
		t.Fatalf("Pow(2,3)=%v want 8", got)
	}
}

func TestPowNegativeBase(t *testing.T) {
	if Pow(-2, 2) != 0 {
		t.Fatalf("negative base must return 0")
	}
}

func TestIsentropicFactorSign(t *testing.T) {
	got := IsentropicFactor(10, 1.4)
	if got >= 1 {
		t.Fatalf("isentropic factor >=1: %v", got)
	}
	if got <= 0 {
		t.Fatalf("isentropic factor must be positive: %v", got)
	}
}

func TestExponentPositive(t *testing.T) {
	e := Exponent(1.4)
	if e <= 0 {
		t.Fatalf("exponent must be positive: %v", e)
	}
	if math.Abs(e-0.285714) > 1e-4 {
		t.Fatalf("exponent=%.6f want ~0.285714", e)
	}
}

func TestAlmostEqualTolerance(t *testing.T) {
	if !AlmostEqual(1.0, 1.0+1e-12, 1e-9) {
		t.Fatalf("near-equal values should match")
	}
	if AlmostEqual(1.0, 2.0, 1e-9) {
		t.Fatalf("different values should not match")
	}
}

func TestClampBounds(t *testing.T) {
	if Clamp(2, 0, 1) != 1 {
		t.Fatalf("clamp upper failed")
	}
	if Clamp(-1, 0, 1) != 0 {
		t.Fatalf("clamp lower failed")
	}
}
