package report

import (
	"strings"
	"testing"

	"brayton-gt/internal/state"
)

func TestBuilderRendersLines(t *testing.T) {
	var b Builder
	b.Add("eta", 0.401, 3)
	b.AddBool("limited", false)
	out := b.String()
	if !strings.Contains(out, "eta = 0.401") {
		t.Fatalf("render missing eta: %q", out)
	}
	if !strings.Contains(out, "limited = false") {
		t.Fatalf("render missing bool: %q", out)
	}
}

func TestRenderTemps(t *testing.T) {
	s := RenderTemps(288, 600, 1600, 900)
	if !strings.Contains(s, "T1=288.00") {
		t.Fatalf("temps render wrong: %q", s)
	}
}

func TestTSSummaryFourPoints(t *testing.T) {
	pts := [4]state.TSPoint{{T: 288, S: 0}, {T: 600, S: 0.2}, {T: 1600, S: 0.5}, {T: 900, S: 0.1}}
	out := TSSummary(pts)
	if !strings.Contains(out, "station 1") || !strings.Contains(out, "station 4") {
		t.Fatalf("TS summary incomplete: %q", out)
	}
}

func TestEfficiencyNote(t *testing.T) {
	if EfficiencyNote(0.7) != "high efficiency" {
		t.Fatalf("note wrong for 0.7")
	}
	if EfficiencyNote(-0.1) != "no useful work" {
		t.Fatalf("note wrong for negative")
	}
}
