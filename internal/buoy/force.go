package buoy

import (
	"fmt"
	"math"

	"archimedes-fb/internal/density"
	"archimedes-fb/internal/displace"
)

func Archimedes(fluidDensity, displacedVolume float64) (float64, error) {
	if err := density.RequireFluid(fluidDensity); err != nil {
		return 0, err
	}
	if math.IsNaN(displacedVolume) || math.IsInf(displacedVolume, 0) {
		return 0, fmt.Errorf("displaced volume must be a finite number")
	}
	if displacedVolume < 0 {
		return 0, fmt.Errorf("displaced volume must be greater than or equal to 0")
	}
	return fluidDensity * density.Gravity * displacedVolume, nil
}

func FromResult(fluid density.Fluid, r displace.Result) (float64, error) {
	return Archimedes(fluid.Density, r.Displaced)
}

func WeightOf(mass float64) (float64, error) {
	return density.Weight(mass)
}

func ForceLessThanWeight(force, weight float64) bool {
	if force < 0 || weight <= 0 {
		return false
	}
	if density.RelativelyEqual(force, weight) {
		return false
	}
	return force < weight
}

func ForceEqualsWeight(force, weight float64) bool {
	return density.RelativelyEqual(force, weight)
}

func ForceGreaterThanWeight(force, weight float64) bool {
	if density.RelativelyEqual(force, weight) {
		return false
	}
	return force > weight
}

func RatioForceToWeight(force, weight float64) (float64, error) {
	if weight <= 0 {
		return 0, fmt.Errorf("weight must be greater than 0")
	}
	return force / weight, nil
}

func MaxForceAtFullImmersion(fluidDensity, geomVolume float64) (float64, error) {
	if err := density.PositiveVolume(geomVolume); err != nil {
		return 0, err
	}
	return Archimedes(fluidDensity, geomVolume)
}

func UsesGravity(force, fluidDensity, displacedVolume float64) bool {
	if fluidDensity <= 0 || displacedVolume <= 0 {
		return false
	}
	withoutG := fluidDensity * displacedVolume
	withG := withoutG * density.Gravity
	return density.RelativelyEqual(force, withG) && !density.RelativelyEqual(force, withoutG)
}
