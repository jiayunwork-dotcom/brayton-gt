package combustor

import "math"

func NoHeatWhenEqual(t2, cp float64) bool {
	return HeatAdded(t2, t2, cp) == 0
}

func PositiveHeat(t2, t3, cp float64) bool {
	return HeatAdded(t2, t3, cp) > 0
}

func FractionOfTIT(t2, t3, cp, titCeiling float64) float64 {
	if titCeiling <= t2 {
		return 0
	}
	span := cp * (titCeiling - t2)
	if span == 0 {
		return 0
	}
	return HeatAdded(t2, t3, cp) / span
}

func Safe(qIn float64) bool {
	return !math.IsNaN(qIn) && !math.IsInf(qIn, 0)
}
