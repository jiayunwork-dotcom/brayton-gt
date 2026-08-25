package eff

import "math"

func WorkCompressor(cp, t1, t2 float64) float64 {
	return cp * (t2 - t1)
}

func WorkTurbine(cp, t3, t4 float64) float64 {
	return cp * (t3 - t4)
}

func CompressorEnthalpyRatio(t1, t2, t2s float64) float64 {
	denom := t2 - t1
	if denom == 0 {
		return 0
	}
	return (t2s - t1) / denom
}

func TurbineEnthalpyRatio(t3, t4, t4s float64) float64 {
	denom := t3 - t4s
	if denom == 0 {
		return 0
	}
	return (t3 - t4) / denom
}

func IsUnity(eta, tol float64) bool {
	if tol <= 0 {
		tol = 1e-12
	}
	return math.Abs(eta-1) <= tol
}
