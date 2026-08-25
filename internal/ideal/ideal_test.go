package ideal

import (
	"math"
	"testing"
)

func TestEfficiencyClosedForm(t *testing.T) {
	eta := Efficiency(12, 1.4)
	want := 1 - math.Pow(12, (1-1.4)/1.4)
	if math.Abs(eta-want) > 1e-9 {
		t.Fatalf("eta=%v want %v", eta, want)
	}
}

func TestEfficiencyMonotonicInRP(t *testing.T) {
	if !MonotonicCheck(8, 20, 1.4) {
		t.Fatalf("ideal efficiency must rise with rp")
	}
	if Efficiency(20, 1.4) <= Efficiency(8, 1.4) {
		t.Fatalf("eta(20) must exceed eta(8)")
	}
}

func TestSolveStationsSymmetric(t *testing.T) {
	res := Solve(288, 12, 1.4)
	ratio := SymmetryRatio(res.Cycle.T1, res.Cycle.T2, res.Cycle.T3)
	if math.Abs(ratio-1) > 1e-6 {
		t.Fatalf("ideal symmetry ratio=%v want 1", ratio)
	}
}

func TestEtaDerivativePositive(t *testing.T) {
	if EtaDerivativeSign(12, 1.4) != 1 {
		t.Fatalf("ideal efficiency derivative must be positive")
	}
}

func TestEfficiencyInvalidInput(t *testing.T) {
	if Efficiency(0, 1.4) != 0 {
		t.Fatalf("rp<=0 must yield 0")
	}
	if Efficiency(12, 1) != 0 {
		t.Fatalf("gamma<=1 must yield 0")
	}
}

func TestClosedFormMatchesEfficiency(t *testing.T) {
	a := Efficiency(15, 1.33)
	b := ClosedFormEta(15, (1.33-1)/1.33)
	if math.Abs(a-b) > 1e-9 {
		t.Fatalf("closed-form mismatch: %v vs %v", a, b)
	}
}
