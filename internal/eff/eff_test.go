package eff

import (
	"math"
	"testing"
)

func TestValidCompressor(t *testing.T) {
	if err := ValidCompressor(0.9); err != nil {
		t.Fatalf("0.9 should be valid: %v", err)
	}
	if err := ValidCompressor(1); err != nil {
		t.Fatalf("1 should be valid: %v", err)
	}
	if err := ValidCompressor(0); err == nil {
		t.Fatalf("0 must be invalid")
	}
	if err := ValidCompressor(1.1); err == nil {
		t.Fatalf("1.1 must be invalid")
	}
}

func TestValidTurbine(t *testing.T) {
	if err := ValidTurbine(0.85); err != nil {
		t.Fatalf("0.85 should be valid: %v", err)
	}
	if err := ValidTurbine(-0.1); err == nil {
		t.Fatalf("-0.1 must be invalid")
	}
}

func TestCompressorExitTempIdeal(t *testing.T) {
	got := CompressorExitTemp(288, 600, 1)
	if math.Abs(got-600) > 1e-9 {
		t.Fatalf("ideal compressor exit=%v want 600", got)
	}
}

func TestCompressorExitHotterWhenDegraded(t *testing.T) {
	ideal := CompressorExitTemp(288, 600, 1)
	degraded := CompressorExitTemp(288, 600, 0.8)
	if degraded <= ideal {
		t.Fatalf("degraded T2 (%v) must exceed ideal T2 (%v)", degraded, ideal)
	}
}

func TestTurbineExitTempIdeal(t *testing.T) {
	got := TurbineExitTemp(1600, 900, 1)
	if math.Abs(got-900) > 1e-9 {
		t.Fatalf("ideal turbine exit=%v want 900", got)
	}
}

func TestTurbineExitHotterWhenDegraded(t *testing.T) {
	ideal := TurbineExitTemp(1600, 900, 1)
	degraded := TurbineExitTemp(1600, 900, 0.8)
	if degraded <= ideal {
		t.Fatalf("degraded T4 (%v) must exceed ideal T4 (%v)", degraded, ideal)
	}
}

func TestEnthalpyRatioEqualsEfficiency(t *testing.T) {
	t2 := CompressorExitTemp(288, 600, 0.8)
	r := CompressorEnthalpyRatio(288, t2, 600)
	if math.Abs(r-0.8) > 1e-9 {
		t.Fatalf("compressor enthalpy ratio=%v want 0.8", r)
	}
	t4 := TurbineExitTemp(1600, 900, 0.8)
	rt := TurbineEnthalpyRatio(1600, t4, 900)
	if math.Abs(rt-0.8) > 1e-9 {
		t.Fatalf("turbine enthalpy ratio=%v want 0.8", rt)
	}
}
