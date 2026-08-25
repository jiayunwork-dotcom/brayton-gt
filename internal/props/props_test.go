package props

import (
	"math"
	"testing"
)

func TestFromWorksBasic(t *testing.T) {
	a := FromWorks(300, 700, 1000)
	if math.Abs(a.WNet-400) > 1e-9 {
		t.Fatalf("w_net=%v want 400", a.WNet)
	}
	if math.Abs(a.Eta-0.4) > 1e-9 {
		t.Fatalf("eta=%v want 0.4", a.Eta)
	}
}

func TestNoHeatZeroEfficiency(t *testing.T) {
	a := FromWorks(300, 300, 0)
	if a.Eta != 0 {
		t.Fatalf("eta must be 0 when q_in=0")
	}
	if a.PositiveNet() {
		t.Fatalf("zero net work is not positive")
	}
}

func TestOptimalPressureRatioFindsPeak(t *testing.T) {
	work := func(rp float64) float64 { return -(rp-20)*(rp-20) + 500 }
	bestRP, bestW := OptimalPressureRatio(5, 40, work)
	if math.Abs(bestRP-20) > 1 {
		t.Fatalf("optimum rp=%v want ~20", bestRP)
	}
	if bestW <= 490 {
		t.Fatalf("optimum work too low: %v", bestW)
	}
}

func TestEfficiencyInRange(t *testing.T) {
	a := FromWorks(300, 700, 1000)
	if !a.EfficiencyInRange() {
		t.Fatalf("eta=0.4 should be in range")
	}
}

func TestFiniteAndSign(t *testing.T) {
	if !Finite(1.5) {
		t.Fatalf("1.5 is finite")
	}
	if Sign(-3) != -1 || Sign(3) != 1 || Sign(0) != 0 {
		t.Fatalf("sign wrong")
	}
}
