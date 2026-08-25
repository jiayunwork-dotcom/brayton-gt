package gas

type Properties struct {
	Gamma float64
	CP    float64
	R     float64
}

func Air() Properties {
	return Properties{Gamma: 1.4, CP: 1005.0, R: 287.0}
}

func (p Properties) CV() float64 {
	if p.Gamma <= 0 {
		return 0
	}
	return p.CP / p.Gamma
}

func (p Properties) RSpecific() float64 {
	if p.R > 0 {
		return p.R
	}
	return p.CP - p.CV()
}

func FromGamma(gamma float64) Properties {
	p := Air()
	p.Gamma = gamma
	p.R = p.CP * (1 - 1/gamma)
	return p
}
