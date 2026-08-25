package params

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestIdealRequestToInput(t *testing.T) {
	r := IdealRequest{RP: 12, Gamma: 1.4, T1: 288}
	in := r.ToInput()
	if in.RP != 12 || in.Gamma != 1.4 || in.T1 != 288 {
		t.Fatalf("conversion lost fields: %+v", in)
	}
}

func TestActualRequestToInput(t *testing.T) {
	r := ActualRequest{RP: 12, Gamma: 1.4, T1: 288, T3: 1600, EtaC: 0.9, EtaT: 0.9}
	in := r.ToInput()
	if in.EtaC != 0.9 || in.EtaT != 0.9 || in.T3 != 1600 {
		t.Fatalf("conversion lost fields: %+v", in)
	}
}

func TestLoadExampleRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "rp.json")
	caseData := ExampleCase{RP: 12, Gamma: 1.4, T1: 288, T3: 1600, EtaC: 0.9, EtaT: 0.9}
	b, _ := json.Marshal(caseData)
	if err := os.WriteFile(path, b, 0o644); err != nil {
		t.Fatal(err)
	}
	c, err := LoadExample(path)
	if err != nil {
		t.Fatalf("load failed: %v", err)
	}
	req := c.ToActualRequest()
	if req.RP != 12 || req.EtaC != 0.9 {
		t.Fatalf("example conversion wrong: %+v", req)
	}
}

func TestLoadExampleMissingFile(t *testing.T) {
	if _, err := LoadExample("/no/such/file.json"); err == nil {
		t.Fatalf("missing file must error")
	}
}
