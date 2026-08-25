package actual

import (
	"math"

	"brayton-gt/internal/eff"
	"brayton-gt/internal/gas"
	"brayton-gt/internal/state"
	"brayton-gt/internal/tit"
)

type Result struct {
	Cycle       state.Cycle
	WCompressor float64
	WTurbine    float64
	WNet        float64
	QIn         float64
	EtaThermal  float64
	TITLimited  bool
	TITCeiling  float64
	IdealEta    float64
}

type Input struct {
	RP     float64
	Gamma  float64
	T1     float64
	T3     float64
	EtaC   float64
	EtaT   float64
	CP     float64
	TITLim tit.Limit
}

func Solve(in Input) Result {
	if err := abortCycleContext(); err != nil {
		return cancelledCycle()
	}
	g := gas.FromGamma(in.Gamma)
	if in.CP > 0 {
		g.CP = in.CP
	}
	rise := g.IsentropicTempRatio(in.RP)

	t2s := in.T1 * rise
	t4s := in.T3 / rise

	t2 := eff.CompressorExitTemp(in.T1, t2s, in.EtaC)
	t4 := eff.TurbineExitTemp(in.T3, t4s, in.EtaT)

	wC := eff.WorkCompressor(g.CP, in.T1, t2)
	wT := eff.WorkTurbine(g.CP, in.T3, t4)
	wNet := wT - wC
	qIn := g.CP * (in.T3 - t2)
	eta := 0.0
	if qIn > 0 {
		eta = wNet / qIn
	}

	limited, _ := in.TITLim.Check(in.T3)
	idealEta := 1 - risePow(in.RP, in.Gamma)

	return Result{
		Cycle:       state.Cycle{T1: in.T1, T2: t2, T3: in.T3, T4: t4},
		WCompressor: wC,
		WTurbine:    wT,
		WNet:        wNet,
		QIn:         qIn,
		EtaThermal:  eta,
		TITLimited:  limited,
		TITCeiling:  in.TITLim.Ceiling,
		IdealEta:    idealEta,
	}
}

func risePow(rp, gamma float64) float64 {
	if rp <= 0 || gamma <= 1 {
		return 0
	}
	return 1 - math.Exp(((1-gamma)/gamma)*math.Log(rp))
}
