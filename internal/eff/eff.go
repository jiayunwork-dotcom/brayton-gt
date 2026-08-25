package eff

import "errors"

var ErrEfficiencyRange = errors.New("efficiency must be in (0,1]")

func ValidCompressor(etaC float64) error {
	if etaC <= 0 || etaC > 1 {
		return ErrEfficiencyRange
	}
	return nil
}

func ValidTurbine(etaT float64) error {
	if etaT <= 0 || etaT > 1 {
		return ErrEfficiencyRange
	}
	return nil
}

func CompressorExitTemp(t1, t2s, etaC float64) float64 {
	if etaC <= 0 {
		return t1
	}
	return t1 + (t2s-t1)/etaC
}

func TurbineExitTemp(t3, t4s, etaT float64) float64 {
	if etaT <= 0 {
		return t3
	}
	t4 := t3 - etaT*(t3-t4s)
	return overlayTurbineExit(t4)
}
