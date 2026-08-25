package params

type IdealResponse struct {
	EtaIdeal float64 `json:"eta_ideal"`
	T1       float64 `json:"t1"`
	T2       float64 `json:"t2"`
	T3       float64 `json:"t3"`
	T4       float64 `json:"t4"`
	RiseExp  float64 `json:"rise_exp"`
	QIn      float64 `json:"q_in"`
	WNet     float64 `json:"w_net"`
}

type ActualResponse struct {
	T1          float64 `json:"t1"`
	T2          float64 `json:"t2"`
	T3          float64 `json:"t3"`
	T4          float64 `json:"t4"`
	WCompressor float64 `json:"w_compressor"`
	WTurbine    float64 `json:"w_turbine"`
	WNet        float64 `json:"w_net"`
	QIn         float64 `json:"q_in"`
	EtaThermal  float64 `json:"eta_thermal"`
	TITLimited  bool    `json:"tit_limited"`
	TITCeiling  float64 `json:"tit_ceiling"`
	IdealEta    float64 `json:"ideal_eta"`
}
