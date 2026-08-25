package units

import (
	"fmt"
	"strings"
)

func FormatWork(j float64) string {
	if j >= 1000 || j <= -1000 {
		return fmt.Sprintf("%.2f kJ/kg", JperKgToKJperKg(j))
	}
	return fmt.Sprintf("%.1f J/kg", j)
}

func FormatTemp(k float64) string {
	return fmt.Sprintf("%.1f K", k)
}

func FormatEfficiency(eta float64) string {
	return fmt.Sprintf("%.2f%%", eta*100)
}

func Summary(pairs map[string]string) string {
	var parts []string
	for k, v := range pairs {
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, " ")
}
