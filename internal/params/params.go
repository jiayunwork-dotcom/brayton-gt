package params

import "brayton-gt/internal/validate"

type IdealRequest struct {
	RP    float64 `json:"rp"`
	Gamma float64 `json:"gamma"`
	T1    float64 `json:"t1"`
}

type ActualRequest struct {
	RP    float64 `json:"rp"`
	Gamma float64 `json:"gamma"`
	T1    float64 `json:"t1"`
	T3    float64 `json:"t3"`
	EtaC  float64 `json:"eta_c"`
	EtaT  float64 `json:"eta_t"`
}

func (r IdealRequest) ToInput() validate.Input {
	return validate.Input{RP: r.RP, Gamma: r.Gamma, T1: r.T1}
}

func (r ActualRequest) ToInput() validate.Input {
	return validate.Input{RP: r.RP, Gamma: r.Gamma, T1: r.T1, T3: r.T3, EtaC: r.EtaC, EtaT: r.EtaT}
}
