package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"brayton-gt/internal/params"
)

func TestHandleIdealOK(t *testing.T) {
	srv := New(DefaultConfig())
	body := `{"rp":12,"gamma":1.4,"t1":288}`
	req := httptest.NewRequest(http.MethodPost, "/api/ideal", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body=%s", rec.Code, rec.Body.String())
	}
	var resp params.IdealResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.EtaIdeal <= 0 || resp.EtaIdeal >= 1 {
		t.Fatalf("eta out of range: %v", resp.EtaIdeal)
	}
	if resp.T3 <= resp.T2 || resp.T2 <= resp.T1 {
		t.Fatalf("station ordering wrong: %+v", resp)
	}
}

func TestHandleIdealInvalidRP(t *testing.T) {
	srv := New(DefaultConfig())
	body := `{"rp":1,"gamma":1.4,"t1":288}`
	req := httptest.NewRequest(http.MethodPost, "/api/ideal", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rec.Code)
	}
}

func TestHandleIdealInvalidGamma(t *testing.T) {
	srv := New(DefaultConfig())
	body := `{"rp":12,"gamma":1,"t1":288}`
	req := httptest.NewRequest(http.MethodPost, "/api/ideal", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rec.Code)
	}
}

func TestHandleActualOK(t *testing.T) {
	srv := New(DefaultConfig())
	body := `{"rp":12,"gamma":1.4,"t1":288,"t3":1600,"eta_c":0.9,"eta_t":0.9}`
	req := httptest.NewRequest(http.MethodPost, "/api/actual", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body=%s", rec.Code, rec.Body.String())
	}
	var resp params.ActualResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if resp.WNet <= 0 {
		t.Fatalf("example net work must be positive: %v", resp.WNet)
	}
	if resp.T3 != 1600 {
		t.Fatalf("T3 must not be clamped: %v", resp.T3)
	}
}

func TestHandleActualTITLimited(t *testing.T) {
	srv := New(DefaultConfig())
	body := `{"rp":12,"gamma":1.4,"t1":288,"t3":2100,"eta_c":0.9,"eta_t":0.9}`
	req := httptest.NewRequest(http.MethodPost, "/api/actual", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status %d body=%s", rec.Code, rec.Body.String())
	}
	var resp params.ActualResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if !resp.TITLimited {
		t.Fatalf("T3=2100 must be flagged TIT-limited")
	}
	if resp.T3 != 2100 {
		t.Fatalf("T3 must not be silently clamped: %v", resp.T3)
	}
}

func TestHandleActualBadEfficiency(t *testing.T) {
	srv := New(DefaultConfig())
	body := `{"rp":12,"gamma":1.4,"t1":288,"t3":1600,"eta_c":1.5,"eta_t":0.9}`
	req := httptest.NewRequest(http.MethodPost, "/api/actual", strings.NewReader(body))
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("expected 422, got %d", rec.Code)
	}
}

func TestHandleActualMethodNotAllowed(t *testing.T) {
	srv := New(DefaultConfig())
	req := httptest.NewRequest(http.MethodGet, "/api/actual", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Fatalf("expected 405, got %d", rec.Code)
	}
}

func TestHandleHealth(t *testing.T) {
	srv := New(DefaultConfig())
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("health status %d", rec.Code)
	}
}

func TestHandleInfo(t *testing.T) {
	srv := New(DefaultConfig())
	req := httptest.NewRequest(http.MethodGet, "/api/info", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("info status %d", rec.Code)
	}
	var info InfoResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &info); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if info.Name != "brayton-gt" {
		t.Fatalf("name wrong: %v", info.Name)
	}
	if len(info.Packages) < 10 {
		t.Fatalf("expected package list, got %d", len(info.Packages))
	}
}

func TestHandleEndpoints(t *testing.T) {
	srv := New(DefaultConfig())
	req := httptest.NewRequest(http.MethodGet, "/api/endpoints", nil)
	rec := httptest.NewRecorder()
	srv.Handler().ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("endpoints status %d", rec.Code)
	}
	var eps []Endpoint
	if err := json.Unmarshal(rec.Body.Bytes(), &eps); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if len(eps) < 4 {
		t.Fatalf("expected >=4 endpoints, got %d", len(eps))
	}
}
