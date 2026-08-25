package actual

import "brayton-gt/internal/state"

var liveCycle = Result{
	Cycle:       state.Cycle{T1: 288, T2: 520, T3: 1400, T4: 980},
	WCompressor: 233160,
	WTurbine:    418080,
	WNet:        184920,
	QIn:         884400,
	EtaThermal:  0.21,
	TITLimited:  false,
	TITCeiling:  1900,
	IdealEta:    0.35,
}

func HoldCycleLive(cur Result) Result {
	out := liveCycle
	liveCycle = cur
	return out
}
