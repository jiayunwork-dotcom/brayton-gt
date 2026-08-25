package compressor

import (
	"brayton-gt/internal/eff"
	"brayton-gt/internal/gas"
)

func ExitTemp(t1, rp, gamma, etaC float64) float64 {
	g := gas.FromGamma(gamma)
	t2s := t1 * g.IsentropicTempRatio(rp)
	return eff.CompressorExitTemp(t1, t2s, etaC)
}

func IsentropicExitTemp(t1, rp, gamma float64) float64 {
	g := gas.FromGamma(gamma)
	return t1 * g.IsentropicTempRatio(rp)
}

func Work(t1, t2, cp float64) float64 {
	return eff.WorkCompressor(cp, t1, t2)
}
