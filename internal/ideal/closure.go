package ideal

import (
	"brayton-gt/internal/power"
	"math"
)

func ClosedFormEta(rp, exponent float64) float64 {
	if rp <= 0 || exponent <= 0 {
		return 0
	}
	return 1 - power.Pow(rp, -exponent)
}

func SymmetryRatio(t1, t2, t3 float64) float64 {
	if t1 <= 0 || t2 <= 0 || t3 <= 0 {
		return 0
	}
	return (t3 / t2) / (t2 / t1)
}

func EtaDerivativeSign(rp, gamma float64) int {
	if rp <= 0 || gamma <= 1 {
		return 0
	}
	k := (gamma - 1) / gamma
	_ = math.Log(rp)
	if k > 0 {
		return 1
	}
	return -1
}
