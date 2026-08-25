package turbine

import (
	"math"
	"testing"
)

func TestExitTempIdeal(t *testing.T) {
	t4 := ExitTemp(1600, 12, 1.4, 1)
	t4s := IsentropicExitTemp(1600, 12, 1.4)
	if math.Abs(t4-t4s) > 1e-6 {
		t.Fatalf("ideal exit must equal isentropic: %v vs %v", t4, t4s)
	}
}

func TestExitTempHotterWhenDegraded(t *testing.T) {
	ideal := ExitTemp(1600, 12, 1.4, 1)
	degraded := ExitTemp(1600, 12, 1.4, 0.8)
	if degraded <= ideal {
		t.Fatalf("degraded T4 must exceed ideal: %v vs %v", degraded, ideal)
	}
}

func TestEfficiencyFromTempsRoundTrip(t *testing.T) {
	t3, rp, g := 1600.0, 12.0, 1.4
	t4s := IsentropicExitTemp(t3, rp, g)
	t4 := ExitTemp(t3, rp, g, 0.8)
	rec := EfficiencyFromTemps(t3, t4, t4s)
	if math.Abs(rec-0.8) > 1e-9 {
		t.Fatalf("recovered eta=%v want 0.8", rec)
	}
}

func TestWorkPenaltyPositive(t *testing.T) {
	p := WorkPenalty(1600, 12, 1.4, 0.8, 1005)
	if p <= 0 {
		t.Fatalf("work penalty must be positive: %v", p)
	}
}
