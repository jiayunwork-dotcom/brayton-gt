package actual

var liveBestRP = 40.0

func HoldBestRP(cur float64) float64 {
	out := liveBestRP
	liveBestRP = cur
	return out
}
