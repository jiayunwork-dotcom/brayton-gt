package units

import (
	"math"
	"testing"
)

func TestKelvinCelsiusRoundTrip(t *testing.T) {
	k := CelsiusToKelvin(25)
	if math.Abs(KelvinToCelsius(k)-25) > 1e-9 {
		t.Fatalf("round trip failed: %v", KelvinToCelsius(k))
	}
}

func TestJperKgScaling(t *testing.T) {
	if math.Abs(JperKgToKJperKg(1000)-1) > 1e-9 {
		t.Fatalf("1000 J/kg should be 1 kJ/kg")
	}
	if math.Abs(KJperKgToJperKg(1)-1000) > 1e-9 {
		t.Fatalf("1 kJ/kg should be 1000 J/kg")
	}
}

func TestSpecificWorkToPower(t *testing.T) {
	p := SpecificWorkToPower(KJperKgToJperKg(400), 10)
	if math.Abs(PowerToMW(p)-4) > 1e-9 {
		t.Fatalf("power=%v want 4 MW", PowerToMW(p))
	}
}

func TestRoundTo(t *testing.T) {
	if RoundTo(3.14159, 2) != 3.14 {
		t.Fatalf("round failed: %v", RoundTo(3.14159, 2))
	}
}

func TestIsPositiveFinite(t *testing.T) {
	if !IsPositiveFinite(1.5) {
		t.Fatalf("1.5 should be positive finite")
	}
	if IsPositiveFinite(math.NaN()) {
		t.Fatalf("NaN must not be positive finite")
	}
}
