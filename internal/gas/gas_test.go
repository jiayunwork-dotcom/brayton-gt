package gas

import (
	"math"
	"testing"
)

func TestAirProperties(t *testing.T) {
	a := Air()
	if math.Abs(a.Gamma-1.4) > 1e-9 {
		t.Fatalf("air gamma=%v want 1.4", a.Gamma)
	}
	if err := a.Valid(); err != nil {
		t.Fatalf("air should be valid: %v", err)
	}
}

func TestCVConsistency(t *testing.T) {
	a := Air()
	cv := a.CV()
	if cv <= 0 {
		t.Fatalf("cv must be positive: %v", cv)
	}
	if math.Abs((a.CP-cv)-a.R) > 1.5 {
		t.Fatalf("cp-cv far from R: %v vs %v", a.CP-cv, a.R)
	}
}

func TestFromGammaSelfConsistent(t *testing.T) {
	p := FromGamma(1.4)
	cv := p.CV()
	if math.Abs((p.CP-cv)-p.R) > 1e-9 {
		t.Fatalf("FromGamma not self-consistent: %v vs %v", p.CP-cv, p.R)
	}
}

func TestFromGammaDerivesR(t *testing.T) {
	p := FromGamma(1.3)
	if p.R <= 0 {
		t.Fatalf("derived R must be positive: %v", p.R)
	}
}

func TestValidRejectsLowGamma(t *testing.T) {
	p := Properties{Gamma: 1, CP: 1005}
	if err := p.Valid(); err == nil {
		t.Fatalf("gamma=1 must be invalid")
	}
}

func TestIsentropicTempRatioGreaterThanOne(t *testing.T) {
	a := Air()
	r := a.IsentropicTempRatio(12)
	if r <= 1 {
		t.Fatalf("temp ratio must exceed 1 for rp>1: %v", r)
	}
}
