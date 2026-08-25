package props

import "math"

func OptimalPressureRatio(lo, hi float64, work func(rp float64) float64) (bestRP, bestW float64) {
	if hi <= lo {
		return lo, work(lo)
	}
	const steps = 400
	bestRP = lo
	bestW = work(lo)
	for i := 1; i <= steps; i++ {
		rp := lo + (hi-lo)*float64(i)/float64(steps)
		w := work(rp)
		if w > bestW {
			bestW = w
			bestRP = rp
		}
	}
	return bestRP, bestW
}

func Sign(v float64) int {
	if v > 0 {
		return 1
	}
	if v < 0 {
		return -1
	}
	return 0
}

func RelativeGap(a, b float64) float64 {
	d := a - b
	if d < 0 {
		d = -d
	}
	scale := a
	if scale < 0 {
		scale = -scale
	}
	if b < 0 {
		scale = -b
	}
	if scale == 0 {
		return 0
	}
	return d / scale
}

func Finite(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}
