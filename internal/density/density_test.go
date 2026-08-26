package density

import "testing"

func TestRejectNonPositiveDensity(t *testing.T) {
	if err := PositiveDensity(0); err == nil {
		t.Fatalf("PositiveDensity(0) err=nil, want error")
	}
	if err := PositiveDensity(-1); err == nil {
		t.Fatalf("PositiveDensity(-1) err=nil, want error")
	}
	if err := RequireFluid(0); err == nil {
		t.Fatalf("RequireFluid(0) err=nil, want error about required fluid")
	}
	if err := PositiveVolume(0); err == nil {
		t.Fatalf("PositiveVolume(0) err=nil, want error")
	}
	if err := PositiveMass(0); err == nil {
		t.Fatalf("PositiveMass(0) err=nil, want error")
	}
}

func TestNeutralDensitiesEqual(t *testing.T) {
	if !BodyMatchesFluid(1000, 1000) {
		t.Fatalf("BodyMatchesFluid(1000,1000)=false, want true")
	}
	near := 1000 * (1 + 1e-12)
	if !BodyMatchesFluid(near, 1000) {
		t.Fatalf("BodyMatchesFluid relative 1e-12 = false, want true")
	}
	if BodyMatchesFluid(600, 1000) {
		t.Fatalf("BodyMatchesFluid(600,1000)=true, want false")
	}
}

func TestResolveMassFromDensityVolume(t *testing.T) {
	got, err := Resolve(Body{Density: 600, Volume: 2})
	if err != nil {
		t.Fatalf("Resolve err=%v, want nil", err)
	}
	if !RelativelyEqual(got.Mass, 1200) {
		t.Fatalf("mass=%g, want 1200", got.Mass)
	}
}

func TestGravityIsNinePointEightOne(t *testing.T) {
	if Gravity != 9.81 {
		t.Fatalf("Gravity=%g, want 9.81", Gravity)
	}
	w, err := Weight(100)
	if err != nil {
		t.Fatalf("Weight err=%v, want nil", err)
	}
	if !RelativelyEqual(w, 981) {
		t.Fatalf("Weight(100)=%g, want 981", w)
	}
}
