package tit

import "math"

var (
	AeroDerivative = Limit{Ceiling: 1900}
	Industrial     = Limit{Ceiling: 1500}
	Research       = Limit{Ceiling: 2100}
)

func FromCeiling(ceiling float64) Limit {
	return Limit{Ceiling: ceiling}
}

func ClosestPreset(t3 float64) Limit {
	presets := []Limit{AeroDerivative, Industrial, Research}
	best := presets[0]
	bestD := math.Abs(presets[0].Ceiling - t3)
	for _, p := range presets[1:] {
		d := math.Abs(p.Ceiling - t3)
		if d < bestD {
			bestD = d
			best = p
		}
	}
	return best
}
