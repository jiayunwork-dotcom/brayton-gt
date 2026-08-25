package compare

import (
	"brayton-gt/internal/actual"
	"brayton-gt/internal/gas"
	"brayton-gt/internal/ideal"
	"brayton-gt/internal/tit"
)

type Delta struct {
	IdealEta   float64
	ActualEta  float64
	EtaGap     float64
	IdealWNet  float64
	ActualWNet float64
	WNetGap    float64
	TITLimited bool
}

func At(rp, gamma, t1, t3, etaC, etaT float64) Delta {
	idEta := ideal.Efficiency(rp, gamma)
	g := gasFromGamma(gamma)
	rise := g.IsentropicTempRatio(rp)
	t2s := t1 * rise
	t4s := t3 / rise
	idWNet := g.CP * ((t3 - t4s) - (t2s - t1))
	ac := actual.Solve(actual.Input{
		RP: rp, Gamma: gamma, T1: t1, T3: t3, EtaC: etaC, EtaT: etaT, TITLim: tit.Limit{},
	})
	return Delta{
		IdealEta:   idEta,
		ActualEta:  ac.EtaThermal,
		EtaGap:     idEta - ac.EtaThermal,
		IdealWNet:  idWNet,
		ActualWNet: ac.WNet,
		WNetGap:    idWNet - ac.WNet,
		TITLimited: ac.TITLimited,
	}
}

func CollapsesToIdeal(rp, gamma, t1, t3 float64) bool {
	d := At(rp, gamma, t1, t3, 1, 1)
	return approxZero(d.EtaGap) && approxZero(d.WNetGap)
}

func approxZero(v float64) bool {
	if v < 0 {
		v = -v
	}
	return v < 1e-6
}

func gasFromGamma(gamma float64) gas.Properties {
	return gas.FromGamma(gamma)
}
