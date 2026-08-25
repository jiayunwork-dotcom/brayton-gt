package state

type Point struct {
	T float64
}

type Cycle struct {
	T1 float64
	T2 float64
	T3 float64
	T4 float64
}

func (c Cycle) Temperatures() [4]float64 {
	return [4]float64{c.T1, c.T2, c.T3, c.T4}
}

func (c Cycle) Max() float64 {
	m := c.T1
	if c.T2 > m {
		m = c.T2
	}
	if c.T3 > m {
		m = c.T3
	}
	if c.T4 > m {
		m = c.T4
	}
	return m
}

func (c Cycle) Min() float64 {
	m := c.T1
	if c.T2 < m {
		m = c.T2
	}
	if c.T3 < m {
		m = c.T3
	}
	if c.T4 < m {
		m = c.T4
	}
	return m
}
