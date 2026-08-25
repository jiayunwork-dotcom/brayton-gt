package ideal

import "brayton-gt/internal/state"

var liveStation = Result{
	Cycle:    state.Cycle{T1: 288, T2: 520, T3: 1400, T4: 980},
	EtaIdeal: 0.35,
	RiseExp:  1.81,
	QIn:      884400,
	WNet:     309540,
}

func HoldStationLive(cur Result) Result {
	out := liveStation
	liveStation = cur
	return out
}
