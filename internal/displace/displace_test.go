package displace

import (
	"testing"

	"archimedes-fb/internal/density"
	"archimedes-fb/internal/hull"
)

func TestFloatDisplacedVolumeEqualsMassOverFluid(t *testing.T) {
	body := density.Body{Density: 600, Volume: 2, Mass: 1200}
	fluid := density.Fluid{Density: 1000}
	r, err := Apply(body, fluid, 2)
	if err != nil {
		t.Fatalf("Apply err=%v, want nil", err)
	}
	want := 1200.0 / 1000.0
	if !density.RelativelyEqual(r.Displaced, want) {
		t.Fatalf("V_disp=%g, want m/ρ_f=%g", r.Displaced, want)
	}
	if err := InvariantFloating(600, 2, 1000, r.Displaced); err != nil {
		t.Fatalf("InvariantFloating err=%v, want nil", err)
	}
}

func TestImmersedVolumeIsCappedAtGeometry(t *testing.T) {
	capped, err := Cap(5, 2)
	if err != nil {
		t.Fatalf("Cap err=%v, want nil", err)
	}
	if !density.RelativelyEqual(capped, 2) {
		t.Fatalf("Cap(5,2)=%g, want 2", capped)
	}
	body := density.Body{Density: 2000, Volume: 2, Mass: 4000}
	fluid := density.Fluid{Density: 1000}
	r, err := Apply(body, fluid, 2)
	if err != nil {
		t.Fatalf("Apply sunk err=%v, want nil", err)
	}
	if !density.RelativelyEqual(r.Displaced, 2) {
		t.Fatalf("sunk V_disp=%g, want V_geom=2", r.Displaced)
	}
	if !r.FullyImmersed {
		t.Fatalf("FullyImmersed=false, want true")
	}
}

func TestPrismGeometricDisplacement(t *testing.T) {
	p, err := hull.Rectangular(2, 1, 1)
	if err != nil {
		t.Fatalf("Rectangular err=%v, want nil", err)
	}
	v, err := GeometricFromPrism(p)
	if err != nil {
		t.Fatalf("GeometricFromPrism err=%v, want nil", err)
	}
	if !density.RelativelyEqual(v, 2) {
		t.Fatalf("V_geom=%g, want 2", v)
	}
}
