package actual

import (
	"math"
	"testing"

	"brayton-gt/internal/tit"
)

func TestSolveReturnsFourStations(t *testing.T) {
	r := Solve(Input{RP: 12, Gamma: 1.4, T1: 288, T3: 1600, EtaC: 0.9, EtaT: 0.9, TITLim: tit.Limit{}})
	if r.Cycle.T1 != 288 || r.Cycle.T3 != 1600 {
		t.Fatalf("boundary stations wrong: %+v", r.Cycle)
	}
}

func TestEfficiencyMatchesIdealWhenUnity(t *testing.T) {
	if !EfficiencyMatchesIdeal(12, 1.4, 288, 1600) {
		t.Fatalf("actual efficiency must equal ideal when efficiencies are unity")
	}
}

func TestNetWorkDropsWhenCompressorDegrades(t *testing.T) {
	if !NetWorkMonotonicInEfficiency(12, 1.4, 288, 1600, 0.9, 0.8) {
		t.Fatalf("net work must drop when etaC degrades")
	}
}

func TestNetWorkNonMonotonicInPressure(t *testing.T) {
	if !NetWorkNonMonotonicInPressure(5, 40, 1.4, 288, 1600, 0.85, 0.85) {
		t.Fatalf("expected a local optimum of net work vs rp")
	}
}

func TestNoHeatWhenT3EqualsT2(t *testing.T) {
	res := Solve(Input{RP: 12, Gamma: 1.4, T1: 288, T3: 288 * math.Pow(12, (1.4-1)/1.4), EtaC: 1, EtaT: 1})
	if res.QIn > 1e-6 {
		t.Fatalf("q_in must be ~0 when T3==T2, got %v", res.QIn)
	}
	if res.WNet > 1e-6 {
		t.Fatalf("w_net must be <=0 when T3==T2, got %v", res.WNet)
	}
}

func TestTITLimitedFlagSet(t *testing.T) {
	lim := tit.Limit{Ceiling: 1900}
	r := Solve(Input{RP: 12, Gamma: 1.4, T1: 288, T3: 2100, EtaC: 0.9, EtaT: 0.9, TITLim: lim})
	if !r.TITLimited {
		t.Fatalf("T3=2100 > 1900 must be TIT-limited")
	}
	if r.Cycle.T3 != 2100 {
		t.Fatalf("T3 must not be silently clamped: %v", r.Cycle.T3)
	}
}

func TestTITNotLimitedWhenBelow(t *testing.T) {
	lim := tit.Limit{Ceiling: 1900}
	r := Solve(Input{RP: 12, Gamma: 1.4, T1: 288, T3: 1500, EtaC: 0.9, EtaT: 0.9, TITLim: lim})
	if r.TITLimited {
		t.Fatalf("T3=1500 < 1900 must not be limited")
	}
}

func TestExampleCasePositiveNet(t *testing.T) {
	r := Solve(Input{RP: 12, Gamma: 1.4, T1: 288, T3: 1600, EtaC: 0.9, EtaT: 0.9})
	if r.WNet <= 0 {
		t.Fatalf("example net work must be positive: %v", r.WNet)
	}
}

func TestRisePowEqualsClosedForm(t *testing.T) {
	want := 1 - math.Pow(12, (1-1.4)/1.4)
	got := risePow(12, 1.4)
	if math.Abs(got-want) > 1e-9 {
		t.Fatalf("risePow=%v want %v", got, want)
	}
}
