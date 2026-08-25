package report

import (
	"fmt"
	"strings"

	"brayton-gt/internal/state"
)

func TSSummary(pts [4]state.TSPoint) string {
	var rows []string
	labels := []string{"1", "2", "3", "4"}
	for i, p := range pts {
		rows = append(rows, fmt.Sprintf(" station %s: T=%.2fK s/cp=%.4f", labels[i], p.T, p.S))
	}
	return strings.Join(rows, "\n")
}

func EfficiencyNote(eta float64) string {
	switch {
	case eta <= 0:
		return "no useful work"
	case eta < 0.3:
		return "low efficiency"
	case eta < 0.6:
		return "moderate efficiency"
	default:
		return "high efficiency"
	}
}
