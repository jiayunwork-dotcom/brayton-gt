package compressor

import "math"

func EfficiencyFromTemps(t1, t2, t2s float64) float64 {
	denom := t2 - t1
	if denom == 0 {
		return 0
	}
	return (t2s - t1) / denom
}

func RiseRatio(t1, t2 float64) float64 {
	if t1 <= 0 {
		return 0
	}
	return t2 / t1
}

func DegradationPenalty(t1, rp, gamma, etaC float64) float64 {
	t2s := IsentropicExitTemp(t1, rp, gamma)
	t2 := ExitTemp(t1, rp, gamma, etaC)
	return math.Max(0, t2-t2s)
}
