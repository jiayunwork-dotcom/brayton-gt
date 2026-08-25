package power

import "math"

func AlmostEqual(a, b, tol float64) bool {
	if tol <= 0 {
		tol = 1e-9
	}
	d := math.Abs(a - b)
	scale := math.Max(math.Abs(a), math.Abs(b))
	if scale == 0 {
		return d <= tol
	}
	return d/scale <= tol
}

func Clamp(v, lo, hi float64) float64 {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}
