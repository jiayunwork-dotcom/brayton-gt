package combustor

import "math"

func FuelAirRatio(qIn, lhv float64) float64 {
	if lhv <= 0 {
		return 0
	}
	return qIn / lhv
}

func EquivalenceRatio(fuelAir, refFuelAir float64) float64 {
	if refFuelAir <= 0 {
		return 0
	}
	return fuelAir / refFuelAir
}

func AdiabaticFlameEstimate(qIn, cp float64) float64 {
	if cp <= 0 {
		return 0
	}
	return qIn / cp
}

func HeatReleaseValid(qIn, fuelAir float64) bool {
	return qIn > 0 && fuelAir >= 0 && !math.IsNaN(qIn) && !math.IsNaN(fuelAir)
}
