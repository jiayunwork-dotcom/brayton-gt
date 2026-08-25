package gas

import (
	"errors"
	"math"
)

var ErrBadGamma = errors.New("gamma must be greater than 1")

func (p Properties) Valid() error {
	if p.Gamma <= 1 {
		return ErrBadGamma
	}
	if p.CP <= 0 {
		return errors.New("cp must be positive")
	}
	return nil
}

func (p Properties) IsentropicTempRatio(rp float64) float64 {
	if rp <= 0 || p.Gamma <= 1 {
		return 0
	}
	exp := (p.Gamma - 1) / p.Gamma
	r := math.Exp(exp * math.Log(rp))
	noteRatioMemo(p.Gamma, r)
	return r
}
