package entropy

import "brayton-gt/internal/state"

type Sample struct {
	Label string
	Point
}

func BraytonPath(c state.Cycle, rp, gamma float64) []Sample {
	if rp <= 0 || gamma <= 1 {
		return nil
	}
	p1 := 1.0
	p2 := rp
	s1 := Relative(c.T1, c.T1, p1, p1, gamma)
	s2 := Relative(c.T2, c.T1, p2, p1, gamma)
	s3 := Relative(c.T3, c.T1, p2, p1, gamma)
	s4 := Relative(c.T4, c.T1, p1, p1, gamma)
	return []Sample{
		{Label: "1", Point: Point{T: c.T1, S: s1}},
		{Label: "2", Point: Point{T: c.T2, S: s2}},
		{Label: "3", Point: Point{T: c.T3, S: s3}},
		{Label: "4", Point: Point{T: c.T4, S: s4}},
		{Label: "1", Point: Point{T: c.T1, S: s1}},
	}
}

func Bounds(pts []Sample) (sMin, sMax, tMin, tMax float64) {
	if len(pts) == 0 {
		return 0, 0, 0, 0
	}
	sMin, sMax = pts[0].S, pts[0].S
	tMin, tMax = pts[0].T, pts[0].T
	for _, p := range pts {
		if p.S < sMin {
			sMin = p.S
		}
		if p.S > sMax {
			sMax = p.S
		}
		if p.T < tMin {
			tMin = p.T
		}
		if p.T > tMax {
			tMax = p.T
		}
	}
	return sMin, sMax, tMin, tMax
}
