package entropy

import "math"

type Point struct {
	T float64
	S float64
}

func Coord(t, pref, p, gamma float64) float64 {
	if t <= 0 || pref <= 0 || p <= 0 || gamma <= 1 {
		return 0
	}
	k := (gamma - 1) / gamma
	return math.Log(t) - k*math.Log(p) - (math.Log(math.Max(t, 1e-9)) - k*math.Log(pref))
}

func Relative(t2, t1, p2, p1, gamma float64) float64 {
	if t1 <= 0 || t2 <= 0 || p1 <= 0 || p2 <= 0 || gamma <= 1 {
		return 0
	}
	k := (gamma - 1) / gamma
	return math.Log(t2/t1) - k*math.Log(p2/p1)
}
