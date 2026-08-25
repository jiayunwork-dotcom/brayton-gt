package turbine

import (
	"math"

	"brayton-gt/internal/eff"
)

func EfficiencyFromTemps(t3, t4, t4s float64) float64 {
	denom := t3 - t4s
	if denom == 0 {
		return 0
	}
	return (t3 - t4) / denom
}

func DropRatio(t3, t4 float64) float64 {
	if t3 <= 0 {
		return 0
	}
	return t4 / t3
}

func WorkPenalty(t3, rp, gamma, etaT, cp float64) float64 {
	t4s := IsentropicExitTemp(t3, rp, gamma)
	t4 := ExitTemp(t3, rp, gamma, etaT)
	wIdeal := eff.WorkTurbine(cp, t3, t4s)
	wActual := eff.WorkTurbine(cp, t3, t4)
	return math.Max(0, wIdeal-wActual)
}
