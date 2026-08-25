package compressor

import (
	"math"
	"testing"
)

func TestExitTempIdeal(t *testing.T) {
	t2 := ExitTemp(288, 12, 1.4, 1)
	t2s := IsentropicExitTemp(288, 12, 1.4)
	if math.Abs(t2-t2s) > 1e-6 {
		t.Fatalf("ideal exit must equal isentropic: %v vs %v", t2, t2s)
	}
}

func TestExitTempHotterWhenDegraded(t *testing.T) {
	ideal := ExitTemp(288, 12, 1.4, 1)
	degraded := ExitTemp(288, 12, 1.4, 0.8)
	if degraded <= ideal {
		t.Fatalf("degraded T2 must exceed ideal: %v vs %v", degraded, ideal)
	}
}

func TestEfficiencyFromTempsRoundTrip(t *testing.T) {
	t1, rp, g := 288.0, 12.0, 1.4
	t2s := IsentropicExitTemp(t1, rp, g)
	t2 := ExitTemp(t1, rp, g, 0.8)
	rec := EfficiencyFromTemps(t1, t2, t2s)
	if math.Abs(rec-0.8) > 1e-9 {
		t.Fatalf("recovered eta=%v want 0.8", rec)
	}
}

func TestDegradationPenaltyPositive(t *testing.T) {
	p := DegradationPenalty(288, 12, 1.4, 0.8)
	if p <= 0 {
		t.Fatalf("penalty must be positive: %v", p)
	}
}
