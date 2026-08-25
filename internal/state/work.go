package state

import "brayton-gt/internal/gas"

func SpecificWork(c Cycle, cp float64) (wTurbine, wCompressor, wNet float64) {
	wTurbine = cp * (c.T3 - c.T4)
	wCompressor = cp * (c.T2 - c.T1)
	wNet = wTurbine - wCompressor
	return wTurbine, wCompressor, wNet
}

func HeatAdded(c Cycle, cp float64) float64 {
	return cp * (c.T3 - c.T2)
}

func ThermalEfficiency(c Cycle, cp float64) float64 {
	q := HeatAdded(c, cp)
	if q <= 0 {
		return 0
	}
	_, _, wNet := SpecificWork(c, cp)
	return wNet / q
}

func WithGas(c Cycle, g gas.Properties) (wTurbine, wCompressor, wNet float64) {
	return SpecificWork(c, g.CP)
}
