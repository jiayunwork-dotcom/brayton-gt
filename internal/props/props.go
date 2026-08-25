package props

type Aggregates struct {
	WCompressor float64
	WTurbine    float64
	WNet        float64
	QIn         float64
	Eta         float64
	BackWork    float64
}

func FromWorks(wC, wT, qIn float64) Aggregates {
	wNet := wT - wC
	eta := 0.0
	if qIn > 0 {
		eta = wNet / qIn
	}
	back := 0.0
	if wT != 0 {
		back = wC / wT
	}
	return Aggregates{
		WCompressor: wC,
		WTurbine:    wT,
		WNet:        wNet,
		QIn:         qIn,
		Eta:         eta,
		BackWork:    back,
	}
}

func (a Aggregates) PositiveNet() bool {
	return a.WNet > 0
}

func (a Aggregates) EfficiencyInRange() bool {
	return a.Eta >= 0 && a.Eta < 1
}
