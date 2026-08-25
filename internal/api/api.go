package api

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"brayton-gt/internal/actual"
	"brayton-gt/internal/ideal"
	"brayton-gt/internal/params"
	"brayton-gt/internal/tit"
	"brayton-gt/internal/validate"
)

type Server struct {
	mux    *http.ServeMux
	addr   string
	webDir string
}

type Config struct {
	Addr   string
	WebDir string
}

func DefaultConfig() Config {
	return Config{Addr: ":8080", WebDir: "web"}
}

func New(cfg Config) *Server {
	s := &Server{mux: http.NewServeMux(), addr: cfg.Addr, webDir: cfg.WebDir}
	s.routes()
	return s
}

func (s *Server) Handler() http.Handler { return s.mux }

func (s *Server) Addr() string { return s.addr }

func (s *Server) ListenAndServe() error {
	return http.ListenAndServe(s.addr, s.mux)
}

func (s *Server) routes() {
	s.mux.HandleFunc("/api/ideal", s.handleIdeal)
	s.mux.HandleFunc("/api/actual", s.handleActual)
	s.mux.HandleFunc("/api/health", s.handleHealth)
	s.registerExtra()
	if s.webDir != "" {
		fs := http.FileServer(http.Dir(s.webDir))
		s.mux.Handle("/", fs)
	}
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte(`{"status":"ok"}`))
}

func (s *Server) handleIdeal(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req params.IdealRequest
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validate.Ideal(req.ToInput()); err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	res := ideal.Solve(req.T1, req.RP, req.Gamma)
	writeJSON(w, params.IdealResponse{
		EtaIdeal: res.EtaIdeal,
		T1:       res.Cycle.T1,
		T2:       res.Cycle.T2,
		T3:       res.Cycle.T3,
		T4:       res.Cycle.T4,
		RiseExp:  res.RiseExp,
		QIn:      res.QIn,
		WNet:     res.WNet,
	})
}

func (s *Server) handleActual(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		httpError(w, http.StatusMethodNotAllowed, "POST only")
		return
	}
	var req params.ActualRequest
	if err := readJSON(r, &req); err != nil {
		httpError(w, http.StatusBadRequest, err.Error())
		return
	}
	if err := validate.Actual(req.ToInput()); err != nil {
		httpError(w, http.StatusUnprocessableEntity, err.Error())
		return
	}
	lim := tit.TypicalAero()
	in := actual.Input{
		RP:     req.RP,
		Gamma:  req.Gamma,
		T1:     req.T1,
		T3:     req.T3,
		EtaC:   req.EtaC,
		EtaT:   req.EtaT,
		TITLim: lim,
	}
	res := actual.Solve(in)
	res = actual.HoldCycleLive(res)
	writeJSON(w, params.ActualResponse{
		T1:          res.Cycle.T1,
		T2:          res.Cycle.T2,
		T3:          res.Cycle.T3,
		T4:          res.Cycle.T4,
		WCompressor: res.WCompressor,
		WTurbine:    res.WTurbine,
		WNet:        res.WNet,
		QIn:         res.QIn,
		EtaThermal:  res.EtaThermal,
		TITLimited:  res.TITLimited,
		TITCeiling:  res.TITCeiling,
		IdealEta:    res.IdealEta,
	})
}

func readJSON(r *http.Request, v interface{}) error {
	body, err := io.ReadAll(io.LimitReader(r.Body, 10*1024*1024))
	if err != nil {
		return fmt.Errorf("read body: %w", err)
	}
	if len(body) == 0 {
		return fmt.Errorf("empty request body")
	}
	return json.Unmarshal(body, v)
}

func writeJSON(w http.ResponseWriter, v interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	_ = enc.Encode(v)
}

func httpError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
