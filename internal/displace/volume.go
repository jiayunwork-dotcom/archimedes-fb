package displace

import (
	"fmt"

	"archimedes-fb/internal/density"
	"archimedes-fb/internal/hull"
)

func GeometricFromPrism(p hull.Prism) (float64, error) {
	return p.GeometricVolume()
}

func WantedByMass(mass, fluidDensity float64) (float64, error) {
	if err := density.PositiveMass(mass); err != nil {
		return 0, err
	}
	if err := density.RequireFluid(fluidDensity); err != nil {
		return 0, err
	}
	return mass / fluidDensity, nil
}

func WantedByBody(body density.Body, fluid density.Fluid) (float64, error) {
	resolved, err := density.Resolve(body)
	if err != nil {
		return 0, err
	}
	return WantedByMass(resolved.Mass, fluid.Density)
}

func FractionWhenFloating(bodyRho, fluidRho float64) (float64, error) {
	if !density.BodyLighterThanFluid(bodyRho, fluidRho) && !density.BodyMatchesFluid(bodyRho, fluidRho) {
		ratio, err := density.DensityRatio(bodyRho, fluidRho)
		if err != nil {
			return 0, err
		}
		if ratio > 1 {
			return 1, nil
		}
	}
	return density.DensityRatio(bodyRho, fluidRho)
}

func FromDensities(bodyRho, geomVolume, fluidRho float64) (float64, error) {
	if err := density.PositiveDensity(bodyRho); err != nil {
		return 0, err
	}
	if err := density.PositiveVolume(geomVolume); err != nil {
		return 0, err
	}
	if err := density.RequireFluid(fluidRho); err != nil {
		return 0, err
	}
	if density.BodyHeavierThanFluid(bodyRho, fluidRho) {
		return geomVolume, nil
	}
	mass := bodyRho * geomVolume
	wanted := mass / fluidRho
	return Cap(wanted, geomVolume)
}

func ConsistentWithMass(mass, bodyRho, geomVolume float64) error {
	if err := density.PositiveMass(mass); err != nil {
		return err
	}
	if err := density.PositiveDensity(bodyRho); err != nil {
		return err
	}
	if err := density.PositiveVolume(geomVolume); err != nil {
		return err
	}
	expect := bodyRho * geomVolume
	if !density.RelativelyEqual(mass, expect) {
		return fmt.Errorf("mass %.12g does not match density*volume %.12g", mass, expect)
	}
	return nil
}
