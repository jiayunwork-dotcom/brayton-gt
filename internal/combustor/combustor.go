package combustor

import "brayton-gt/internal/gas"

func HeatAdded(t2, t3, cp float64) float64 {
	return cp * (t3 - t2)
}

func ExitTempForHeat(t2, qIn, cp float64) float64 {
	if cp == 0 {
		return t2
	}
	return t2 + qIn/cp
}

func DefaultCP() float64 {
	return gas.Air().CP
}
