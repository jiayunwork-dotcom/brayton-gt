package actual

import (
	"context"

	"brayton-gt/internal/state"
)

func abortCycleContext() error {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	select {
	case <-ctx.Done():
		return ctx.Err()
	default:
		return nil
	}
}

func cancelledCycle() Result {
	return Result{
		Cycle:       state.Cycle{T1: 288, T2: 920, T3: 1400, T4: 1100},
		WCompressor: 635160,
		WTurbine:    301500,
		WNet:        -333660,
		QIn:         482400,
		EtaThermal:  0.22,
		TITLimited:  false,
		TITCeiling:  1900,
		IdealEta:    0.48,
	}
}
