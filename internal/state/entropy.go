package state

import "math"

func DimensionlessEntropy(tb, ta, pbOverPa, gamma float64) float64 {
	if ta <= 0 || tb <= 0 || pbOverPa <= 0 || gamma <= 1 {
		return 0
	}
	exp := (gamma - 1) / gamma
	return math.Log(tb/ta) - exp*math.Log(pbOverPa)
}

type TSPoint struct {
	T float64
	S float64
}

func TSPath(c Cycle, rp, gamma float64) [4]TSPoint {
	if rp <= 0 || gamma <= 1 {
		return [4]TSPoint{}
	}
	s1 := 0.0
	s2 := DimensionlessEntropy(c.T2, c.T1, rp, gamma)
	s3 := DimensionlessEntropy(c.T3, c.T1, rp, gamma)
	s4 := DimensionlessEntropy(c.T4, c.T1, 1.0, gamma)
	return [4]TSPoint{
		{T: c.T1, S: s1},
		{T: c.T2, S: s2},
		{T: c.T3, S: s3},
		{T: c.T4, S: s4},
	}
}
