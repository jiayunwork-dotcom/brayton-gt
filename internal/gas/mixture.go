package gas

import "math"

func Mixture(a, b Properties, x float64) Properties {
	if x < 0 {
		x = 0
	}
	if x > 1 {
		x = 1
	}
	return Properties{
		Gamma: a.Gamma*x + b.Gamma*(1-x),
		CP:    a.CP*x + b.CP*(1-x),
		R:     a.R*x + b.R*(1-x),
	}
}

func SpecificHeatRatioFromCV(cp, cv float64) float64 {
	if cv == 0 {
		return 0
	}
	return cp / cv
}

func IsentropicExponentSensitive(rp, gamma, dGamma, tol float64) bool {
	base := 1 - math.Exp(((1-gamma)/gamma)*math.Log(rp))
	pert := 1 - math.Exp(((1-(gamma+dGamma))/(gamma+dGamma))*math.Log(rp))
	d := base - pert
	if d < 0 {
		d = -d
	}
	scale := base
	if scale < 0 {
		scale = -scale
	}
	if scale == 0 {
		return d <= tol
	}
	return d/scale > tol
}
