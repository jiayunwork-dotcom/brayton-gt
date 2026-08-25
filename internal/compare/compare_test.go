package compare

import (
	"testing"
)

func TestCollapsesToIdeal(t *testing.T) {
	if !CollapsesToIdeal(12, 1.4, 288, 1600) {
		t.Fatalf("actual with unity efficiencies must equal ideal")
	}
}

func TestPenaltyTrend(t *testing.T) {
	if !PenaltyTrend(12, 1.4, 288, 1600) {
		t.Fatalf("degrading efficiencies must widen the gap")
	}
}

func TestDeltaFields(t *testing.T) {
	d := At(12, 1.4, 288, 1600, 0.9, 0.9)
	if d.IdealEta <= 0 {
		t.Fatalf("ideal eta must be positive: %v", d.IdealEta)
	}
	if d.ActualWNet <= 0 {
		t.Fatalf("actual net work must be positive: %v", d.ActualWNet)
	}
	if d.EtaGap < 0 {
		t.Fatalf("actual efficiency should not exceed ideal: %v", d.EtaGap)
	}
}

func TestGapFractionsInRange(t *testing.T) {
	d := At(12, 1.4, 288, 1600, 0.8, 0.8)
	f := d.EfficiencyGapFraction()
	if f < 0 || f > 1 {
		t.Fatalf("efficiency gap fraction out of range: %v", f)
	}
	wf := d.WorkGapFraction()
	if wf < 0 || wf > 1 {
		t.Fatalf("work gap fraction out of range: %v", wf)
	}
}
