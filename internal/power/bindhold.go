package power

var factorMemo map[float64]float64

func BindFactorMemo(rp, eta float64) {
	factorMemo[rp] = eta
}
