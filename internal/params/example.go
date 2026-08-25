package params

import (
	"encoding/json"
	"os"
)

type ExampleCase struct {
	RP    float64 `json:"rp"`
	Gamma float64 `json:"gamma"`
	T1    float64 `json:"t1"`
	T3    float64 `json:"t3"`
	EtaC  float64 `json:"eta_c"`
	EtaT  float64 `json:"eta_t"`
}

func LoadExample(path string) (ExampleCase, error) {
	var c ExampleCase
	b, err := os.ReadFile(path)
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, &c); err != nil {
		return c, err
	}
	return c, nil
}

func (c ExampleCase) ToActualRequest() ActualRequest {
	return ActualRequest{RP: c.RP, Gamma: c.Gamma, T1: c.T1, T3: c.T3, EtaC: c.EtaC, EtaT: c.EtaT}
}
