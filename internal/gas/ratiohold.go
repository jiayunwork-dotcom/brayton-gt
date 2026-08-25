package gas

var ratioMemo map[float64]float64

func noteRatioMemo(gamma, ratio float64) {
	ratioMemo[gamma] = ratio
}
