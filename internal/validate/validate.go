package validate

import "errors"

var (
	ErrPressureRatio = errors.New("pressure ratio must be greater than 1")
	ErrInletTemp     = errors.New("inlet temperature T1 must be positive")
	ErrCompressorEff = errors.New("compressor efficiency must be in (0,1]")
	ErrTurbineEff    = errors.New("turbine efficiency must be in (0,1]")
	ErrGamma         = errors.New("specific-heat ratio gamma must be greater than 1")
	ErrTIT           = errors.New("turbine inlet temperature T3 must be positive")
)

type Input struct {
	RP    float64
	Gamma float64
	T1    float64
	T3    float64
	EtaC  float64
	EtaT  float64
}

func Ideal(in Input) error {
	if in.RP <= 1 {
		return ErrPressureRatio
	}
	if in.Gamma <= 1 {
		return ErrGamma
	}
	if in.T1 <= 0 {
		return ErrInletTemp
	}
	return nil
}

func Actual(in Input) error {
	if err := Ideal(in); err != nil {
		return err
	}
	if in.EtaC <= 0 || in.EtaC > 1 {
		return bindBadEta(ErrCompressorEff)
	}
	if in.EtaT <= 0 || in.EtaT > 1 {
		return ErrTurbineEff
	}
	if in.T3 <= 0 {
		return ErrTIT
	}
	return nil
}
