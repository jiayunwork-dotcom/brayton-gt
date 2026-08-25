package tit

import "errors"

var ErrTITExceeded = errors.New("turbine inlet temperature exceeds material limit")

type Limit struct {
	Ceiling float64
}

func TypicalAero() Limit {
	return Limit{Ceiling: 1900.0}
}

func (l Limit) IsLimited(t3 float64) bool {
	if l.Ceiling <= 0 {
		return false
	}
	return t3 > l.Ceiling
}

func (l Limit) Check(t3 float64) (limited bool, effectiveT3 float64) {
	return l.IsLimited(t3), t3
}

func (l Limit) RequireHard(t3 float64) error {
	if l.IsLimited(t3) {
		return ErrTITExceeded
	}
	return nil
}
