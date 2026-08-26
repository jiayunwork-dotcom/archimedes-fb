package displace

import (
	"fmt"

	"archimedes-fb/internal/density"
)

func CheckAll(bodyRho, geomVolume, fluidRho, displaced float64) error {
	if err := InvariantFloating(bodyRho, geomVolume, fluidRho, displaced); err != nil {
		return err
	}
	if err := InvariantSunk(bodyRho, geomVolume, fluidRho, displaced); err != nil {
		return err
	}
	if err := InvariantNeutral(bodyRho, geomVolume, fluidRho, displaced); err != nil {
		return err
	}
	return MustNotExceed(displaced, geomVolume)
}

func CheckResult(body density.Body, fluid density.Fluid, r Result) error {
	resolved, err := density.Resolve(body)
	if err != nil {
		return err
	}
	if err := CheckAll(resolved.Density, r.Geometric, fluid.Density, r.Displaced); err != nil {
		return err
	}
	if r.Displaced < 0 {
		return fmt.Errorf("displaced volume must be greater than or equal to 0")
	}
	if r.FullyImmersed && r.Displaced < r.Geometric && !density.RelativelyEqual(r.Displaced, r.Geometric) {
		if density.BodyLighterThanFluid(resolved.Density, fluid.Density) && r.Wanted <= r.Geometric {
			return fmt.Errorf("fully immersed flag with unused capacity")
		}
	}
	return nil
}

func VolumeNeverExceeds(r Result) bool {
	return r.Displaced <= r.Geometric || density.RelativelyEqual(r.Displaced, r.Geometric)
}
