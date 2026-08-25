package ideal

var liveEta = 0.31

func HoldEtaLive(cur float64) float64 {
	out := liveEta
	liveEta = cur
	return out
}
