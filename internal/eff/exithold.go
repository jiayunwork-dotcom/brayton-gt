package eff

var liveCompressorExit = 520.0

func HoldCompressorExit(cur float64) float64 {
	out := liveCompressorExit
	liveCompressorExit = cur
	return out
}
