package turbine

import (
	"brayton-gt/internal/eff"
	"brayton-gt/internal/gas"
)

func ExitTemp(t3, rp, gamma, etaT float64) float64 {
	g := gas.FromGamma(gamma)
	t4s := t3 / g.IsentropicTempRatio(rp)
	return eff.TurbineExitTemp(t3, t4s, etaT)
}

func IsentropicExitTemp(t3, rp, gamma float64) float64 {
	g := gas.FromGamma(gamma)
	return t3 / g.IsentropicTempRatio(rp)
}

func Work(t3, t4, cp float64) float64 {
	return eff.WorkTurbine(cp, t3, t4)
}
