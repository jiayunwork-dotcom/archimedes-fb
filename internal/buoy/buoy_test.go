package buoy

import (
	"testing"

	"archimedes-fb/internal/density"
	"archimedes-fb/internal/hull"
)

func TestNeutralBuoyancyForceEqualsWeight(t *testing.T) {
	body := density.Body{Density: 1000, Volume: 2, Mass: 2000}
	fluid := density.Fluid{Density: 1000}
	r, err := Evaluate(body, fluid, 2)
	if err != nil {
		t.Fatalf("Evaluate err=%v, want nil", err)
	}
	if r.Status != "neutral" {
		t.Fatalf("status=%q, want %q", r.Status, "neutral")
	}
	if !ForceEqualsWeight(r.Force, r.Weight) {
		t.Fatalf("F_b=%g W=%g, want equal", r.Force, r.Weight)
	}
	want := 2000 * density.Gravity
	if !density.RelativelyEqual(r.Force, want) {
		t.Fatalf("F_b=%g, want m*g=%g", r.Force, want)
	}
}

func TestWeighingDifferenceEqualsBuoyancy(t *testing.T) {
	body := density.Body{Density: 600, Volume: 2, Mass: 1200}
	fluid := density.Fluid{Density: 1000}
	r, err := Evaluate(body, fluid, 2)
	if err != nil {
		t.Fatalf("Evaluate err=%v, want nil", err)
	}
	if !IdentityHolds(r) {
		t.Fatalf("air-water=%g F_b=%g, want equal", r.WeighingDifference, r.Force)
	}
	if !density.RelativelyEqual(r.Weight-r.ApparentWeight, r.Force) {
		t.Fatalf("W_air-W_water=%g, want F_b=%g", r.Weight-r.ApparentWeight, r.Force)
	}
}

func TestArchimedesUsesGravity(t *testing.T) {
	fb, err := Archimedes(1000, 1.2)
	if err != nil {
		t.Fatalf("Archimedes err=%v, want nil", err)
	}
	want := 1000 * density.Gravity * 1.2
	if !density.RelativelyEqual(fb, want) {
		t.Fatalf("F_b=%g, want ρ g V=%g", fb, want)
	}
	if density.RelativelyEqual(fb, 1000*1.2) {
		t.Fatalf("F_b omitted g: got %g", fb)
	}
	if err := AssertGravity(fb, 1000, 1.2); err != nil {
		t.Fatalf("AssertGravity err=%v, want nil", err)
	}
}

func TestEvaluateTimberCase(t *testing.T) {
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
	if !density.RelativelyEqual(r.DisplacedVolume, 1.2) {
		t.Fatalf("V_disp=%g, want 1.2", r.DisplacedVolume)
	}
}
