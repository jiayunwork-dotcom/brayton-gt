package api

import (
	"net/http"

	"brayton-gt/internal/actual"
	"brayton-gt/internal/compare"
	"brayton-gt/internal/tit"
	"brayton-gt/internal/validate"
)

type cycleScanRequest struct {
	RP0   float64 `json:"rp0"`
	RP1   float64 `json:"rp1"`
	Gamma float64 `json:"gamma"`
	T1    float64 `json:"t1"`
	T3    float64 `json:"t3"`
	EtaC  float64 `json:"eta_c"`
	EtaT  float64 `json:"eta_t"`
	Steps int     `json:"steps"`
}

type scanRow struct {
	RP          float64 `json:"rp"`
	WNet        float64 `json:"w_net"`
	EtaThermal  float64 `json:"eta_thermal"`
	WCompressor float64 `json:"w_compressor"`
	WTurbine    float64 `json:"w_turbine"`
	TITLimited  bool    `json:"tit_limited"`
}

type optimalResponse struct {
	BestRP      float64   `json:"best_rp"`
	BestWNet    float64   `json:"best_w_net"`
	EtaThermal  float64   `json:"eta_thermal"`
	WCompressor float64   `json:"w_compressor"`
	WTurbine    float64   `json:"w_turbine"`
	TITLimited  bool      `json:"tit_limited"`
	Interior    bool      `json:"interior"`
	Rows        []scanRow `json:"rows"`
}

type compareResponse struct {
	IdealEta   float64 `json:"ideal_eta"`
	ActualEta  float64 `json:"actual_eta"`
	EtaGap     float64 `json:"eta_gap"`
	IdealWNet  float64 `json:"ideal_w_net"`
	ActualWNet float64 `json:"actual_w_net"`
	WNetGap    float64 `json:"w_net_gap"`
	EtaGapPct  float64 `json:"eta_gap_pct"`
	WNetGapPct float64 `json:"w_net_gap_pct"`
	TITLimited bool    `json:"tit_limited"`
}

type titRequest struct {
	T3      float64 `json:"t3"`
	Ceiling float64 `json:"ceiling"`
}

type titResponse struct {
	Limited     bool    `json:"limited"`
	Ceiling     float64 `json:"ceiling"`
	Margin      float64 `json:"margin"`
	Utilisation float64 `json:"utilisation"`
}

type paramsLike struct {
	RP    float64 `json:"rp"`
	Gamma float64 `json:"gamma"`
	T1    float64 `json:"t1"`
	T3    float64 `json:"t3"`
	EtaC  float64 `json:"eta_c"`
	EtaT  float64 `json:"eta_t"`
}

func (r cycleScanRequest) input() validate.Input {
	return validate.Input{RP: r.RP0, Gamma: r.Gamma, T1: r.T1, T3: r.T3, EtaC: r.EtaC, EtaT: r.EtaT}
}

func (r paramsLike) input() validate.Input {
	return validate.Input{RP: r.RP, Gamma: r.Gamma, T1: r.T1, T3: r.T3, EtaC: r.EtaC, EtaT: r.EtaT}
}

func (s *Server) handleScan(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req cycleScanRequest
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validate.Actual(req.input()); err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	lo, hi := req.RP0, req.RP1
	if hi <= lo {
		hi = lo * 1.2
	}
	steps := req.Steps
	if steps < 2 {
		steps = 20
	}
	if steps > 200 {
		steps = 200
	}
	lim := tit.TypicalAero()
	rows := make([]scanRow, 0, steps)
	for i := 0; i < steps; i++ {
		rp := lo + (hi-lo)*float64(i)/float64(steps-1)
		res := actual.Solve(actual.Input{RP: rp, Gamma: req.Gamma, T1: req.T1, T3: req.T3, EtaC: req.EtaC, EtaT: req.EtaT, TITLim: lim})
		rows = append(rows, scanRow{
			RP:          rp,
			WNet:        res.WNet,
			EtaThermal:  res.EtaThermal,
			WCompressor: res.WCompressor,
			WTurbine:    res.WTurbine,
			TITLimited:  res.TITLimited,
		})
	}
	writeJSON(w, rows)
}

func (s *Server) handleOptimal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req cycleScanRequest
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validate.Actual(req.input()); err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	lo, hi := req.RP0, req.RP1
	if hi <= lo {
		hi = lo * 1.5
	}
	steps := req.Steps
	if steps < 2 {
		steps = 60
	}
	if steps > 500 {
		steps = 500
	}
	lim := tit.TypicalAero()
	rows := make([]scanRow, 0, steps)
	best := scanRow{RP: lo, WNet: -1e300}
	for i := 0; i < steps; i++ {
		rp := lo + (hi-lo)*float64(i)/float64(steps-1)
		res := actual.Solve(actual.Input{RP: rp, Gamma: req.Gamma, T1: req.T1, T3: req.T3, EtaC: req.EtaC, EtaT: req.EtaT, TITLim: lim})
		row := scanRow{
			RP:          rp,
			WNet:        res.WNet,
			EtaThermal:  res.EtaThermal,
			WCompressor: res.WCompressor,
			WTurbine:    res.WTurbine,
			TITLimited:  res.TITLimited,
		}
		rows = append(rows, row)
		if row.WNet > best.WNet {
			best = row
		}
	}
	writeJSON(w, optimalResponse{
		BestRP:      best.RP,
		BestWNet:    best.WNet,
		EtaThermal:  best.EtaThermal,
		WCompressor: best.WCompressor,
		WTurbine:    best.WTurbine,
		TITLimited:  best.TITLimited,
		Interior:    best.RP > lo+1e-9 && best.RP < hi-1e-9,
		Rows:        rows,
	})
}

func (s *Server) handleCompare(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req paramsLike
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validate.Actual(req.input()); err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	d := compare.At(req.RP, req.Gamma, req.T1, req.T3, req.EtaC, req.EtaT)
	writeJSON(w, compareResponse{
		IdealEta:   d.IdealEta,
		ActualEta:  d.ActualEta,
		EtaGap:     d.EtaGap,
		IdealWNet:  d.IdealWNet,
		ActualWNet: d.ActualWNet,
		WNetGap:    d.WNetGap,
		EtaGapPct:  d.EfficiencyGapFraction(),
		WNetGapPct: d.WorkGapFraction(),
		TITLimited: d.TITLimited,
	})
}

func (s *Server) handleTIT(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req titRequest
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	lim := tit.Limit{Ceiling: req.Ceiling}
	if req.Ceiling <= 0 {
		lim = tit.TypicalAero()
	}
	limited, _ := lim.Check(req.T3)
	writeJSON(w, titResponse{
		Limited:     limited,
		Ceiling:     lim.Ceiling,
		Margin:      lim.Margin(req.T3),
		Utilisation: lim.Utilisation(req.T3),
	})
}
