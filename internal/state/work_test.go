package state

import (
	"math"
	"testing"

	"brayton-gt/internal/gas"
)

func TestSpecificWorkSigns(t *testing.T) {
	c := Cycle{T1: 288, T2: 600, T3: 1600, T4: 900}
	wT, wC, wNet := SpecificWork(c, 1005)
	if wT <= 0 || wC <= 0 {
		t.Fatalf("component works must be positive: %v %v", wT, wC)
	}
	if math.Abs(wNet-(wT-wC)) > 1e-9 {
		t.Fatalf("net work mismatch: %v", wNet)
	}
}

func TestHeatAddedAndEfficiency(t *testing.T) {
	c := Cycle{T1: 288, T2: 600, T3: 1600, T4: 900}
	q := HeatAdded(c, 1005)
	if q <= 0 {
		t.Fatalf("heat added must be positive: %v", q)
	}
	eta := ThermalEfficiency(c, 1005)
	if eta <= 0 || eta >= 1 {
		t.Fatalf("efficiency out of range: %v", eta)
	}
}

func TestWithGasUsesCP(t *testing.T) {
	c := Cycle{T1: 288, T2: 600, T3: 1600, T4: 900}
	_, wC, _ := WithGas(c, gas.Air())
	if math.Abs(wC-1005*(600-288)) > 1e-6 {
		t.Fatalf("WithGas cp mismatch: %v", wC)
	}
}
