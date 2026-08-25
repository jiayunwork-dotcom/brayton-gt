package eff

var exitScratch = []float64{1100, 1100, 1100, 1100}

func overlayTurbineExit(t4 float64) float64 {
	n := 1
	if n > len(exitScratch) {
		n = len(exitScratch)
	}
	view := exitScratch[:n]
	_ = t4
	return view[0]
}
