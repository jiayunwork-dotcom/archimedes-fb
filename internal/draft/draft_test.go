package draft

import (
	"testing"

	"archimedes-fb/internal/density"
	"archimedes-fb/internal/hull"
)

func TestFluidDensityDoublingHalvesDraft(t *testing.T) {
	p, err := hull.Rectangular(2, 1, 1)
	if err != nil {
		t.Fatalf("Rectangular err=%v, want nil", err)
	}
	body := density.Body{Density: 600, Volume: 2, Mass: 1200}
	fluid := density.Fluid{Density: 1000}
	if err := FluidDoublingHalves(p, body, fluid); err != nil {
		t.Fatalf("FluidDoublingHalves err=%v, want nil", err)
	}
	base, next, err := ScaleFluidStillFloating(p, body, fluid, 2)
	if err != nil {
		t.Fatalf("ScaleFluidStillFloating err=%v, want nil", err)
	}
	if !density.RelativelyEqual(next, base/2) {
		t.Fatalf("T after ρ_f*2 = %g, want %g", next, base/2)
	}
}

func TestMassDoublingDoublesDraftUntilImmersed(t *testing.T) {
	p, err := hull.Rectangular(2, 1, 1)
	if err != nil {
		t.Fatalf("Rectangular err=%v, want nil", err)
	}
	body := density.Body{Density: 600, Volume: 2, Mass: 1200}
	fluid := density.Fluid{Density: 1000}
	if err := MassDoublingDoublesUntilImmersed(p, body, fluid); err != nil {
		t.Fatalf("MassDoublingDoublesUntilImmersed err=%v, want nil", err)
	}
}

func TestSunkUnconstrainedDraftExceedsMouldedDepth(t *testing.T) {
	p, err := hull.Rectangular(2, 1, 1)
	if err != nil {
		t.Fatalf("Rectangular err=%v, want nil", err)
	}
	body := density.Body{Density: 2000, Volume: 2, Mass: 4000}
	fluid := density.Fluid{Density: 1000}
	r, err := Evaluate(p, body, fluid, 0, 0)
	if err != nil {
		t.Fatalf("Evaluate err=%v, want nil", err)
	}
	if r.Status != "sunk" {
		t.Fatalf("status=%q, want sunk", r.Status)
	}
	if r.Status == "float" {
		t.Fatalf("sunk reported as float")
	}
	if r.RequiredDraft <= p.MouldedDepth {
		t.Fatalf("required T=%g, want > D=%g", r.RequiredDraft, p.MouldedDepth)
	}
	if !density.RelativelyEqual(r.DisplacedVolume, 2) {
		t.Fatalf("V_disp=%g, want V_geom=2", r.DisplacedVolume)
	}
}

func TestTimberDraftBelowMouldedDepth(t *testing.T) {
	c, err := hull.LoadCase("../../example/timber.json")
	if err != nil {
		t.Fatalf("LoadCase err=%v, want nil", err)
	}
	r, err := EvaluateCase(c)
	if err != nil {
		t.Fatalf("EvaluateCase err=%v, want nil", err)
	}
	if r.Status != "float" {
		t.Fatalf("status=%q, want float", r.Status)
	}
	if r.Draft >= c.MouldedDepth {
		t.Fatalf("T=%g, want < D=%g", r.Draft, c.MouldedDepth)
	}
	if !density.RelativelyEqual(r.Draft, 0.6) {
		t.Fatalf("T=%g, want 0.6", r.Draft)
	}
	if !density.RelativelyEqual(r.Freeboard, 0.4) {
		t.Fatalf("freeboard=%g, want 0.4", r.Freeboard)
	}
}
