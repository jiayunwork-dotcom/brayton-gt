package tit

import (
	"math"
	"testing"
)

func TestTypicalAeroCeiling(t *testing.T) {
	l := TypicalAero()
	if l.Ceiling <= 0 {
		t.Fatalf("ceiling must be positive")
	}
}

func TestIsLimitedAboveCeiling(t *testing.T) {
	l := TypicalAero()
	if !l.IsLimited(l.Ceiling + 100) {
		t.Fatalf("T3 above ceiling must be limited")
	}
	if l.IsLimited(l.Ceiling - 100) {
		t.Fatalf("T3 below ceiling must not be limited")
	}
}

func TestCheckDoesNotClamp(t *testing.T) {
	l := Limit{Ceiling: 1900}
	limited, effT3 := l.Check(2000)
	if !limited {
		t.Fatalf("should be limited")
	}
	if effT3 != 2000 {
		t.Fatalf("TIT must NOT be silently clamped: got %v want 2000", effT3)
	}
}

func TestRequireHardFailsWhenOver(t *testing.T) {
	l := Limit{Ceiling: 1900}
	if err := l.RequireHard(2000); err == nil {
		t.Fatalf("over-limit T3 must error")
	}
	if err := l.RequireHard(1500); err != nil {
		t.Fatalf("within-limit T3 must pass: %v", err)
	}
}

func TestMarginAndUtilisation(t *testing.T) {
	l := Limit{Ceiling: 1900}
	if l.Margin(2000) >= 0 {
		t.Fatalf("over-limit margin must be negative")
	}
	if l.Utilisation(1900) != 1 {
		t.Fatalf("utilisation at ceiling must be 1")
	}
	if math.Abs(l.ClampToCeiling(2000)-1900) > 1e-9 {
		t.Fatalf("clamp helper should cap at ceiling (reporting only)")
	}
}
