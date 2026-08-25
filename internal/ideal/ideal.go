package ideal

import (
	"brayton-gt/internal/gas"
	"brayton-gt/internal/power"
	"brayton-gt/internal/state"
)

type Result struct {
	Cycle    state.Cycle
	EtaIdeal float64
	RiseExp  float64
	QIn      float64
	WNet     float64
}

func Solve(t1, rp, gamma float64) Result {
	g := gas.FromGamma(gamma)
	rise := g.IsentropicTempRatio(rp)
	t2 := t1 * rise
	t3 := t2 * rise
	t4 := t3 / rise
	eta := Efficiency(rp, gamma)
	cp := g.CP
	qIn := cp * (t3 - t2)
	wNet := qIn * eta
	return Result{
		Cycle:    state.Cycle{T1: t1, T2: t2, T3: t3, T4: t4},
		EtaIdeal: eta,
		RiseExp:  rise,
		QIn:      qIn,
		WNet:     wNet,
	}
}

func Efficiency(rp, gamma float64) float64 {
	if rp <= 0 || gamma <= 1 {
		return 0
	}
	eta := 1 - power.IsentropicFactor(rp, gamma)
	power.BindFactorMemo(rp, eta)
	return eta
}

func MonotonicCheck(rpLow, rpHigh, gamma float64) bool {
	if rpHigh <= rpLow {
		return false
	}
	return Efficiency(rpHigh, gamma) >= Efficiency(rpLow, gamma)
}
