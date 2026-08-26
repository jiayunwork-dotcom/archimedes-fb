package stability

import (
	"testing"

	"archimedes-fb/internal/density"
	"archimedes-fb/internal/hull"
)

func TestSunkStatusNotFloatingAtMouldedDepth(t *testing.T) {
	st, err := FromDensities(2000, 1000)
	if err != nil {
		t.Fatalf("FromDensities err=%v, want nil", err)
	}
	if st != StatusSunk {
		t.Fatalf("status=%q, want sunk", st)
	}
	if !SunkIsNotFloatingAtDepth(st, 1, 1) {
		t.Fatalf("sunk at T=D treated as float")
	}
	if IsFloat(st) {
		t.Fatalf("IsFloat(sunk)=true, want false")
	}
}

func TestClassifyNeutral(t *testing.T) {
	st, err := FromDensities(1000, 1000)
	if err != nil {
		t.Fatalf("FromDensities err=%v, want nil", err)
	}
	if st != StatusNeutral {
		t.Fatalf("status=%q, want neutral", st)
	}
	if !NeutralAnyDepth(st) {
		t.Fatalf("neutral should be valid at any depth")
	}
}

func TestSmallHeelHintRejectsLargeAngle(t *testing.T) {
	p, err := hull.Rectangular(2, 1, 1)
	if err != nil {
		t.Fatalf("Rectangular err=%v, want nil", err)
	}
	_, err = SmallHeelHint(p, 0.6, 1.2, 0.3, 25)
	if err == nil {
		t.Fatalf("SmallHeelHint 25deg err=nil, want error")
	}
}

func TestMachineFloatToSunk(t *testing.T) {
	m, err := NewMachine(density.Body{Density: 600, Volume: 2, Mass: 1200}, density.Fluid{Density: 1000})
	if err != nil {
		t.Fatalf("NewMachine err=%v, want nil", err)
	}
	st, err := m.Status()
	if err != nil {
		t.Fatalf("Status err=%v, want nil", err)
	}
	if st != StatusFloat {
		t.Fatalf("status=%q, want float", st)
	}
	next, err := m.ScaleMass(4)
	if err != nil {
		t.Fatalf("ScaleMass err=%v, want nil", err)
	}
	st2, err := next.Status()
	if err != nil {
		t.Fatalf("next.Status err=%v, want nil", err)
	}
	if st2 != StatusSunk {
		t.Fatalf("after mass*4 status=%q, want sunk", st2)
	}
}
