package displace

import (
	"fmt"

	"archimedes-fb/internal/density"
)

func FloatingFraction(bodyRho, fluidRho float64) (float64, error) {
	if density.BodyHeavierThanFluid(bodyRho, fluidRho) {
		return 1, nil
	}
	if density.BodyMatchesFluid(bodyRho, fluidRho) {
		return 1, nil
	}
	return density.DensityRatio(bodyRho, fluidRho)
}

func DisplacementEqualsMassOverFluid(mass, fluidRho, displaced float64) (bool, error) {
	want, err := WantedByMass(mass, fluidRho)
	if err != nil {
		return false, err
	}
	return density.RelativelyEqual(want, displaced), nil
}

func CappedEqualsGeometry(r Result) bool {
	return r.FullyImmersed && density.RelativelyEqual(r.Displaced, r.Geometric)
}

func Report(r Result) string {
	return fmt.Sprintf("Vdisp=%.6g Vgeom=%.6g wanted=%.6g capped=%t full=%t", r.Displaced, r.Geometric, r.Wanted, r.Capped, r.FullyImmersed)
}

func InvariantFloating(bodyRho, geomVolume, fluidRho, displaced float64) error {
	if !density.BodyLighterThanFluid(bodyRho, fluidRho) {
		return nil
	}
	want := bodyRho * geomVolume / fluidRho
	capped, err := Cap(want, geomVolume)
	if err != nil {
		return err
	}
	if !density.RelativelyEqual(capped, displaced) {
		return fmt.Errorf("floating V_disp %.12g want %.12g", displaced, capped)
	}
	if displaced > geomVolume && !density.RelativelyEqual(displaced, geomVolume) {
		return fmt.Errorf("V_disp exceeds geometry")
	}
	return nil
}

func InvariantSunk(bodyRho, geomVolume, fluidRho, displaced float64) error {
	if !density.BodyHeavierThanFluid(bodyRho, fluidRho) {
		return nil
	}
	if !density.RelativelyEqual(displaced, geomVolume) {
		return fmt.Errorf("sunk V_disp %.12g want geometry %.12g", displaced, geomVolume)
	}
	return nil
}

func InvariantNeutral(bodyRho, geomVolume, fluidRho, displaced float64) error {
	if !density.BodyMatchesFluid(bodyRho, fluidRho) {
		return nil
	}
	if !density.RelativelyEqual(displaced, geomVolume) {
		return fmt.Errorf("neutral V_disp %.12g want geometry %.12g", displaced, geomVolume)
	}
	return nil
}
