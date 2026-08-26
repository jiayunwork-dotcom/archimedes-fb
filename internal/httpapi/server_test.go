package httpapi

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"archimedes-fb/internal/density"
	"archimedes-fb/internal/hull"
)

func TestBuoyRejectsNonPositiveDensity(t *testing.T) {
	mux := NewMux()
	rec := ServeJSON(mux, http.MethodPost, "/api/buoy", map[string]float64{
		"density":       0,
		"volume":        2,
		"fluid_density": 1000,
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want %d body=%s", rec.Code, http.StatusBadRequest, rec.Body.String())
	}
	if !HasErrorPrefix(rec.Body.Bytes(), "density") {
		t.Fatalf("error body=%s, want density error", rec.Body.String())
	}
}

func TestBuoyTimberOK(t *testing.T) {
	c := hull.TimberDefaults()
	mux := NewMux()
	rec := ServeJSON(mux, http.MethodPost, "/api/buoy", map[string]float64{
		"density":       c.Density,
		"volume":        c.Volume,
		"mass":          c.Mass,
		"fluid_density": c.FluidDensity,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, want 200 body=%s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("json err=%v body=%s", err, rec.Body.String())
	}
	st, _ := out["status"].(string)
	if st != "float" {
		t.Fatalf("status=%q, want float", st)
	}
	fb, _ := out["force"].(float64)
	want := 1000 * density.Gravity * 1.2
	if !density.RelativelyEqual(fb, want) {
		t.Fatalf("force=%g, want %g", fb, want)
	}
}

func TestDraftTimberOK(t *testing.T) {
	c := hull.TimberDefaults()
	mux := NewMux()
	rec := ServeJSON(mux, http.MethodPost, "/api/draft", map[string]float64{
		"density":        c.Density,
		"volume":         c.Volume,
		"mass":           c.Mass,
		"fluid_density":  c.FluidDensity,
		"waterline_area": c.WaterlineArea,
		"moulded_depth":  c.MouldedDepth,
		"length":         c.Length,
		"breadth":        c.Breadth,
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, want 200 body=%s", rec.Code, rec.Body.String())
	}
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("json err=%v body=%s", err, rec.Body.String())
	}
	draft, _ := out["draft"].(float64)
	if !density.RelativelyEqual(draft, 0.6) {
		t.Fatalf("draft=%g, want 0.6", draft)
	}
}

func TestHealth(t *testing.T) {
	mux := NewMux()
	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d, want 200", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "ok") {
		t.Fatalf("body=%s, want ok", rec.Body.String())
	}
}

func TestBuoyMissingFluidDensity(t *testing.T) {
	mux := NewMux()
	rec := ServeJSON(mux, http.MethodPost, "/api/buoy", map[string]float64{
		"density": 600,
		"volume":  2,
	})
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status=%d, want 400 body=%s", rec.Code, rec.Body.String())
	}
}
