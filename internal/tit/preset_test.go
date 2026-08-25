package tit

import (
	"testing"
)

func TestPresetCeilings(t *testing.T) {
	if AeroDerivative.Ceiling != 1900 {
		t.Fatalf("aero ceiling=%v want 1900", AeroDerivative.Ceiling)
	}
	if Industrial.Ceiling != 1500 {
		t.Fatalf("industrial ceiling=%v want 1500", Industrial.Ceiling)
	}
}

func TestFromCeiling(t *testing.T) {
	l := FromCeiling(1700)
	if !l.IsLimited(1800) {
		t.Fatalf("1800 should be limited by 1700")
	}
}

func TestClosestPreset(t *testing.T) {
	got := ClosestPreset(1950)
	if got.Ceiling != 1900 {
		t.Fatalf("closest preset=%v want 1900", got.Ceiling)
	}
}
