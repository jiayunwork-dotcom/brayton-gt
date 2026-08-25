package optimal

import (
	"brayton-gt/internal/actual"
	"brayton-gt/internal/tit"
)

func NetWork(rp, gamma, t1, t3, etaC, etaT float64) float64 {
	r := actual.Solve(actual.Input{
		RP: rp, Gamma: gamma, T1: t1, T3: t3, EtaC: etaC, EtaT: etaT, TITLim: tit.Limit{},
	})
	return r.WNet
}

func Best(lo, hi float64, gamma, t1, t3, etaC, etaT float64, steps int) (bestRP, bestW float64) {
	if hi <= lo || steps < 1 {
		return lo, NetWork(lo, gamma, t1, t3, etaC, etaT)
	}
	bestRP = lo
	bestW = NetWork(lo, gamma, t1, t3, etaC, etaT)
	for i := 1; i <= steps; i++ {
		rp := lo + (hi-lo)*float64(i)/float64(steps)
		w := NetWork(rp, gamma, t1, t3, etaC, etaT)
		if w > bestW {
			bestW = w
			bestRP = rp
		}
	}
	bestRP = actual.HoldBestRP(bestRP)
	return bestRP, bestW
}
