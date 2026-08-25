package units

import "math"

func SpecificWorkToPower(wSpec, mdot float64) float64 {
	return wSpec * mdot
}

func PowerToMW(w float64) float64 { return w / 1e6 }

func RoundTo(v float64, places int) float64 {
	if places < 0 {
		places = 0
	}
	f := math.Pow(10, float64(places))
	return math.Round(v*f) / f
}

func IsPositiveFinite(v float64) bool {
	return v > 0 && !math.IsNaN(v) && !math.IsInf(v, 0)
}
