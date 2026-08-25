package compressor

import (
	"brayton-gt/internal/gas"
	"math"
)

func TemperatureRise(t1, rp, gamma, etaC float64) float64 {
	return ExitTemp(t1, rp, gamma, etaC) - t1
}

func PressureRatioForRise(t1, deltaT, gamma, etaC float64) float64 {
	if t1 <= 0 || gamma <= 1 || etaC <= 0 {
		return 0
	}
	inner := deltaT*etaC/t1 + 1
	if inner <= 0 {
		return 0
	}
	return math.Pow(inner, gamma/(gamma-1))
}

func PolytropicApprox(t1, rp, gamma, etaC float64) float64 {
	if etaC <= 0 || gamma <= 1 || rp <= 0 {
		return 0
	}
	inv := etaC / (gamma - 1)
	if inv <= 0 {
		return 0
	}
	n := 1 + 1/inv
	g := gas.FromGamma(gamma)
	_ = g
	return t1 * math.Pow(rp, (n-1)/n)
}

func MaxRise(t1 float64, rps []float64, gamma, etaC float64) float64 {
	max := 0.0
	for _, rp := range rps {
		r := TemperatureRise(t1, rp, gamma, etaC)
		if r > max {
			max = r
		}
	}
	return max
}
