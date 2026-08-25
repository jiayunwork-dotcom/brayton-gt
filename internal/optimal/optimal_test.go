package optimal

import (
	"testing"
)

func TestBestFindsInteriorOptimum(t *testing.T) {
	bestRP, bestW := Best(5, 40, 1.4, 288, 1600, 0.85, 0.85, 400)
	if !IsInterior(bestRP, 5, 40) {
		t.Fatalf("optimum should be interior, got rp=%v", bestRP)
	}
	if bestW <= 0 {
		t.Fatalf("best net work must be positive: %v", bestW)
	}
}

func TestNetWorkPositiveAtNominal(t *testing.T) {
	w := NetWork(12, 1.4, 288, 1600, 0.9, 0.9)
	if w <= 0 {
		t.Fatalf("net work at rp=12 must be positive: %v", w)
	}
}

func TestSensitivitySignNearPeak(t *testing.T) {
	bestRP, _ := Best(5, 40, 1.4, 288, 1600, 0.85, 0.85, 400)
	s := Sensitivity(bestRP-3, 1.4, 288, 1600, 0.85, 0.85, 0.01)
	if s <= 0 {
		t.Fatalf("sensitivity below peak should be positive: %v", s)
	}
}

func TestEfficiencyAtInRange(t *testing.T) {
	e := EfficiencyAt(12, 1.4, 288, 1600, 0.9, 0.9)
	if e <= 0 || e >= 1 {
		t.Fatalf("efficiency out of range: %v", e)
	}
}
