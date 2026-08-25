package api

import (
	"net/http"
)

type Endpoint struct {
	Method string `json:"method"`
	Path   string `json:"path"`
	Doc    string `json:"doc"`
}

type InfoResponse struct {
	Name     string   `json:"name"`
	Version  string   `json:"version"`
	Packages []string `json:"packages"`
}

func (s *Server) handleInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpError(w, http.StatusMethodNotAllowed, "GET only")
		return
	}
	writeJSON(w, InfoResponse{
		Name:    "brayton-gt",
		Version: "1.0.0",
		Packages: []string{
			"internal/ideal", "internal/actual", "internal/state",
			"internal/gas", "internal/eff", "internal/tit",
			"internal/props", "internal/validate", "internal/params",
			"internal/report", "internal/compressor", "internal/turbine",
			"internal/combustor", "internal/power",
		},
	})
}

func (s *Server) handleEndpoints(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		httpError(w, http.StatusMethodNotAllowed, "GET only")
		return
	}
	eps := []Endpoint{
		{Method: "POST", Path: "/api/ideal", Doc: "ideal Brayton efficiency and four station temperatures"},
		{Method: "POST", Path: "/api/actual", Doc: "actual cycle with component efficiencies and TIT flag"},
		{Method: "POST", Path: "/api/scan", Doc: "pressure ratio scan of actual-cycle net work"},
		{Method: "POST", Path: "/api/optimal", Doc: "best pressure ratio scan and peak net work"},
		{Method: "POST", Path: "/api/compare", Doc: "ideal-vs-actual efficiency and work gaps"},
		{Method: "POST", Path: "/api/tit", Doc: "turbine inlet temperature limit check"},
		{Method: "GET", Path: "/api/health", Doc: "liveness probe"},
		{Method: "GET", Path: "/api/info", Doc: "service metadata"},
		{Method: "GET", Path: "/api/endpoints", Doc: "route listing"},
	}
	writeJSON(w, eps)
}

func (s *Server) registerExtra() {
	s.mux.HandleFunc("/api/info", s.handleInfo)
	s.mux.HandleFunc("/api/endpoints", s.handleEndpoints)
	s.mux.HandleFunc("/api/scan", s.handleScan)
	s.mux.HandleFunc("/api/optimal", s.handleOptimal)
	s.mux.HandleFunc("/api/compare", s.handleCompare)
	s.mux.HandleFunc("/api/tit", s.handleTIT)
}
