package validate

import "testing"

func TestIdealValid(t *testing.T) {
	if err := Ideal(Input{RP: 12, Gamma: 1.4, T1: 288}); err != nil {
		t.Fatalf("valid ideal input rejected: %v", err)
	}
}

func TestIdealRejectsRPLe1(t *testing.T) {
	if err := Ideal(Input{RP: 1, Gamma: 1.4, T1: 288}); err != ErrPressureRatio {
		t.Fatalf("rp=1 must fail: %v", err)
	}
	if err := Ideal(Input{RP: 0.5, Gamma: 1.4, T1: 288}); err != ErrPressureRatio {
		t.Fatalf("rp<1 must fail: %v", err)
	}
}

func TestIdealRejectsLowT1(t *testing.T) {
	if err := Ideal(Input{RP: 12, Gamma: 1.4, T1: 0}); err != ErrInletTemp {
		t.Fatalf("T1=0 must fail: %v", err)
	}
	if err := Ideal(Input{RP: 12, Gamma: 1.4, T1: -10}); err != ErrInletTemp {
		t.Fatalf("T1<0 must fail: %v", err)
	}
}

func TestIdealRejectsLowGamma(t *testing.T) {
	if err := Ideal(Input{RP: 12, Gamma: 1, T1: 288}); err != ErrGamma {
		t.Fatalf("gamma=1 must fail: %v", err)
	}
}

func TestActualRejectsBadEfficiency(t *testing.T) {
	if err := Actual(Input{RP: 12, Gamma: 1.4, T1: 288, T3: 1600, EtaC: 0, EtaT: 0.9}); err != ErrCompressorEff {
		t.Fatalf("etaC=0 must fail: %v", err)
	}
	if err := Actual(Input{RP: 12, Gamma: 1.4, T1: 288, T3: 1600, EtaC: 0.9, EtaT: 1.1}); err != ErrTurbineEff {
		t.Fatalf("etaT=1.1 must fail: %v", err)
	}
}

func TestActualValid(t *testing.T) {
	if err := Actual(Input{RP: 12, Gamma: 1.4, T1: 288, T3: 1600, EtaC: 0.9, EtaT: 0.9}); err != nil {
		t.Fatalf("valid actual input rejected: %v", err)
	}
}

func TestBoundarySummary(t *testing.T) {
	viol := BoundarySummary(Input{RP: 1, Gamma: 1, T1: -1, EtaC: 1.2})
	if len(viol) < 3 {
		t.Fatalf("expected multiple violations, got %v", viol)
	}
	if !IsPhysical(ErrPressureRatio) {
		t.Fatalf("ErrPressureRatio is physical")
	}
}
