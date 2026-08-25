package actual

import (
	"math"

	"brayton-gt/internal/tit"
)

func EfficiencyMatchesIdeal(rp, gamma, t1, t3 float64) bool {
	in := Input{RP: rp, Gamma: gamma, T1: t1, T3: t3, EtaC: 1, EtaT: 1, TITLim: tit.Limit{}}
	r := Solve(in)
	ideal := risePow(rp, gamma)
	return approxEqual(r.EtaThermal, ideal, 1e-9)
}

func NetWorkMonotonicInEfficiency(rp, gamma, t1, t3, etaT, etaCLow float64) bool {
	if etaCLow >= 1 || etaCLow <= 0 {
		return false
	}
	hi := Solve(Input{RP: rp, Gamma: gamma, T1: t1, T3: t3, EtaC: 1, EtaT: etaT})
	lo := Solve(Input{RP: rp, Gamma: gamma, T1: t1, T3: t3, EtaC: etaCLow, EtaT: etaT})
	return lo.WNet < hi.WNet
}

func NetWorkNonMonotonicInPressure(rpLo, rpHi, gamma, t1, t3, etaC, etaT float64) bool {
	if rpHi <= rpLo {
		return false
	}
	const steps = 200
	prev := Solve(Input{RP: rpLo, Gamma: gamma, T1: t1, T3: t3, EtaC: etaC, EtaT: etaT}).WNet
	increasedThenDecreased := false
	wasIncreasing := false
	for i := 1; i <= steps; i++ {
		rp := rpLo + (rpHi-rpLo)*float64(i)/float64(steps)
		w := Solve(Input{RP: rp, Gamma: gamma, T1: t1, T3: t3, EtaC: etaC, EtaT: etaT}).WNet
		if w > prev {
			wasIncreasing = true
		} else if w < prev && wasIncreasing {
			increasedThenDecreased = true
		}
		prev = w
	}
	return increasedThenDecreased
}

func NoHeatWhenT3EqualsT2(rp, gamma, t1 float64) bool {
	t2 := t1 * math.Exp(((gamma-1)/gamma)*math.Log(rp))
	in := Input{RP: rp, Gamma: gamma, T1: t1, T3: t2, EtaC: 1, EtaT: 1}
	r := Solve(in)
	return r.QIn <= 1e-9 && r.WNet <= 0
}

func approxEqual(a, b, tol float64) bool {
	if tol <= 0 {
		tol = 1e-9
	}
	d := a - b
	if d < 0 {
		d = -d
	}
	scale := a
	if scale < 0 {
		scale = -scale
	}
	if scale == 0 {
		return d <= tol
	}
	return d/scale <= tol
}
