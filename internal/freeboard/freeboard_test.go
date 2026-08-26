package freeboard

import (
	"testing"

	"archimedes-fb/internal/density"
)

func TestFreeboardEqualsDepthMinusDraft(t *testing.T) {
	fb, err := From(1, 0.6)
	if err != nil {
		t.Fatalf("From err=%v, want nil", err)
	}
	if !density.RelativelyEqual(fb, 0.4) {
		t.Fatalf("freeboard=%g, want 0.4", fb)
	}
}

func TestGroundedWhenRequiredExceedsDepth(t *testing.T) {
	g, err := Grounded(2, 1)
	if err != nil {
		t.Fatalf("Grounded err=%v, want nil", err)
	}
	if !g {
		t.Fatalf("Grounded(2,1)=false, want true")
	}
	marks, err := ClassifyMarks(2, 1, "sunk")
	if err != nil {
		t.Fatalf("ClassifyMarks err=%v, want nil", err)
	}
	if !marks.Grounded || !marks.FullyImmersed {
		t.Fatalf("marks=%+v, want grounded and fully immersed", marks)
	}
}

func TestRejectNonPositiveDepth(t *testing.T) {
	if _, err := From(0, 0.1); err == nil {
		t.Fatalf("From(0, 0.1) err=nil, want error")
	}
}
