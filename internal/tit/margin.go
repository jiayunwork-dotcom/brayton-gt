package tit

import "math"

func (l Limit) Margin(t3 float64) float64 {
	if l.Ceiling <= 0 {
		return math.Inf(1)
	}
	return l.Ceiling - t3
}

func (l Limit) Utilisation(t3 float64) float64 {
	if l.Ceiling <= 0 {
		return 0
	}
	return t3 / l.Ceiling
}

func (l Limit) ClampToCeiling(t3 float64) float64 {
	if l.Ceiling > 0 && t3 > l.Ceiling {
		return l.Ceiling
	}
	return t3
}
