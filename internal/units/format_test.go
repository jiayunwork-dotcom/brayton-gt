package units

import (
	"strings"
	"testing"
)

func TestFormatWorkKJ(t *testing.T) {
	s := FormatWork(400000)
	if !strings.Contains(s, "kJ/kg") {
		t.Fatalf("large work should be kJ/kg: %q", s)
	}
}

func TestFormatEfficiency(t *testing.T) {
	s := FormatEfficiency(0.508)
	if !strings.Contains(s, "%") {
		t.Fatalf("efficiency should be percentage: %q", s)
	}
}

func TestFormatTemp(t *testing.T) {
	if !strings.Contains(FormatTemp(288), "K") {
		t.Fatalf("temp should show K")
	}
}

func TestSummaryJoin(t *testing.T) {
	out := Summary(map[string]string{"a": "1", "b": "2"})
	if !strings.Contains(out, "a=1") || !strings.Contains(out, "b=2") {
		t.Fatalf("summary join wrong: %q", out)
	}
}
