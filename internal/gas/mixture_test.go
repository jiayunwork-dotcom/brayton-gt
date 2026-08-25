package gas

import (
	"math"
	"testing"
)

func TestMixtureBlend(t *testing.T) {
	a := Properties{Gamma: 1.4, CP: 1005, R: 287}
	b := Properties{Gamma: 1.3, CP: 1100, R: 250}
	m := Mixture(a, b, 0.5)
	if math.Abs(m.Gamma-1.35) > 1e-9 {
		t.Fatalf("blended gamma=%v want 1.35", m.Gamma)
	}
}

func TestMixtureEndpoints(t *testing.T) {
	a := Air()
	b := Properties{Gamma: 1.3, CP: 1100, R: 250}
	if Mixture(a, b, 1).Gamma != a.Gamma {
		t.Fatalf("x=1 must return a")
	}
	if Mixture(a, b, 0).Gamma != b.Gamma {
		t.Fatalf("x=0 must return b")
	}
}

func TestRatioFromCV(t *testing.T) {
	if math.Abs(SpecificHeatRatioFromCV(1005, 718)-1.4) > 0.01 {
		t.Fatalf("cp/cv wrong")
	}
}

func TestExponentSensitive(t *testing.T) {
	if !IsentropicExponentSensitive(12, 1.4, 0.014, 1e-4) {
		t.Fatalf("efficiency should be sensitive to gamma sign")
	}
}
