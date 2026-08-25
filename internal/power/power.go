package power

import "math"

func Pow(base, exp float64) float64 {
	if base <= 0 {
		return 0
	}
	return math.Exp(exp * math.Log(base))
}

func IsentropicFactor(rp, gamma float64) float64 {
	if gamma <= 0 {
		return 0
	}
	return Pow(rp, (1-gamma)/gamma)
}

func Exponent(gamma float64) float64 {
	if gamma <= 0 {
		return 0
	}
	return (gamma - 1) / gamma
}
