package optimal

import "math"

func EfficiencyAt(rp, gamma, t1, t3, etaC, etaT float64) float64 {
	rise := math.Exp(((gamma - 1) / gamma) * math.Log(rp))
	t2s := t1 * rise
	t4s := t3 / rise
	t2 := t1 + (t2s-t1)/etaC
	t4 := t3 - etaT*(t3-t4s)
	wC := 1005 * (t2 - t1)
	wT := 1005 * (t3 - t4)
	wNet := wT - wC
	qIn := 1005 * (t3 - t2)
	if qIn <= 0 {
		return 0
	}
	return wNet / qIn
}

func Sensitivity(rp, gamma, t1, t3, etaC, etaT, delta float64) float64 {
	if rp <= 0 || delta == 0 {
		return 0
	}
	w0 := NetWork(rp, gamma, t1, t3, etaC, etaT)
	w1 := NetWork(rp*(1+delta), gamma, t1, t3, etaC, etaT)
	if w0 == 0 {
		return 0
	}
	return (w1 - w0) / w0 / delta
}

func IsInterior(bestRP, lo, hi float64) bool {
	return bestRP > lo+1e-9 && bestRP < hi-1e-9
}
