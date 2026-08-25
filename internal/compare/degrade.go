package compare

import "math"

func PenaltyTrend(rp, gamma, t1, t3 float64) bool {
	perfect := At(rp, gamma, t1, t3, 1, 1)
	degraded := At(rp, gamma, t1, t3, 0.8, 0.8)
	return degraded.EtaGap > perfect.EtaGap
}

func (d Delta) EfficiencyGapFraction() float64 {
	if d.IdealEta == 0 {
		return 0
	}
	g := d.EtaGap
	if g < 0 {
		g = -g
	}
	return g / d.IdealEta
}

func (d Delta) WorkGapFraction() float64 {
	if d.IdealWNet == 0 {
		return 0
	}
	g := d.WNetGap
	if g < 0 {
		g = -g
	}
	return g / math.Abs(d.IdealWNet)
}
