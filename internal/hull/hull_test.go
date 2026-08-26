package hull

import (
	"testing"

	"archimedes-fb/internal/density"
)

func TestPrismGeometricVolume(t *testing.T) {
	p, err := Rectangular(2, 1, 1)
	if err != nil {
		t.Fatalf("Rectangular err=%v, want nil", err)
	}
	v, err := p.GeometricVolume()
	if err != nil {
		t.Fatalf("GeometricVolume err=%v, want nil", err)
	}
	if !density.RelativelyEqual(v, 2) {
		t.Fatalf("V_geom=%g, want A_wl*D=2", v)
	}
	if err := CheckPrism(p); err != nil {
		t.Fatalf("CheckPrism err=%v, want nil", err)
	}
}

func TestTimberCaseConsistent(t *testing.T) {
	c, err := LoadCase("../../example/timber.json")
	if err != nil {
		t.Fatalf("LoadCase err=%v, want nil", err)
	}
	if err := CheckCase(c); err != nil {
		t.Fatalf("CheckCase err=%v, want nil", err)
	}
	if err := c.ConsistentMass(); err != nil {
		t.Fatalf("ConsistentMass err=%v, want nil", err)
	}
	p, err := c.Prism()
	if err != nil {
		t.Fatalf("Prism err=%v, want nil", err)
	}
	v, err := p.GeometricVolume()
	if err != nil {
		t.Fatalf("GeometricVolume err=%v, want nil", err)
	}
	if !density.RelativelyEqual(v, c.Volume) {
		t.Fatalf("V_geom=%g volume field=%g, want equal", v, c.Volume)
	}
}

func TestRejectNonPositiveAreaAndDepth(t *testing.T) {
	if _, err := FromAreaAndDepth(0, 1); err == nil {
		t.Fatalf("FromAreaAndDepth(0,1) err=nil, want error")
	}
	if _, err := FromAreaAndDepth(1, 0); err == nil {
		t.Fatalf("FromAreaAndDepth(1,0) err=nil, want error")
	}
}
