package draft

import (
	"fmt"

	"archimedes-fb/internal/density"
	"archimedes-fb/internal/displace"
	"archimedes-fb/internal/hull"
)

func FromDisplacement(displaced, waterlineArea float64) (float64, error) {
	if displaced < 0 {
		return 0, fmt.Errorf("displaced volume must be greater than or equal to 0")
	}
	if err := hull.PositiveArea(waterlineArea); err != nil {
		return 0, err
	}
	return displaced / waterlineArea, nil
}

func Unconstrained(mass, fluidDensity, waterlineArea float64) (float64, error) {
	wanted, err := displace.WantedByMass(mass, fluidDensity)
	if err != nil {
		return 0, err
	}
	return FromDisplacement(wanted, waterlineArea)
}

func CappedDraft(mass, fluidDensity, waterlineArea, mouldedDepth float64) (float64, error) {
	t, err := Unconstrained(mass, fluidDensity, waterlineArea)
	if err != nil {
		return 0, err
	}
	if err := hull.PositiveDepth(mouldedDepth); err != nil {
		return 0, err
	}
	if t > mouldedDepth {
		return mouldedDepth, nil
	}
	return t, nil
}

func FromPrism(p hull.Prism, displaced float64) (float64, error) {
	n, err := p.Normalized()
	if err != nil {
		return 0, err
	}
	return FromDisplacement(displaced, n.WaterlineArea)
}

func RequiredExceedsDepth(required, mouldedDepth float64) (bool, error) {
	if err := hull.PositiveDepth(mouldedDepth); err != nil {
		return false, err
	}
	if required < 0 {
		return false, fmt.Errorf("draft must be greater than or equal to 0")
	}
	return required > mouldedDepth, nil
}

func HalfWhenFluidDoubles(original float64) float64 {
	return original / 2.0
}

func DoubleUntilDepth(original, mouldedDepth float64) float64 {
	t := original * 2.0
	if t > mouldedDepth {
		return mouldedDepth
	}
	return t
}

func ProportionalToMass(baseDraft, baseMass, newMass float64) (float64, error) {
	if err := density.PositiveMass(baseMass); err != nil {
		return 0, err
	}
	if err := density.PositiveMass(newMass); err != nil {
		return 0, err
	}
	if baseDraft < 0 {
		return 0, fmt.Errorf("draft must be greater than or equal to 0")
	}
	return baseDraft * (newMass / baseMass), nil
}

func InverseToFluid(baseDraft, baseFluid, newFluid float64) (float64, error) {
	if err := density.RequireFluid(baseFluid); err != nil {
		return 0, err
	}
	if err := density.RequireFluid(newFluid); err != nil {
		return 0, err
	}
	if baseDraft < 0 {
		return 0, fmt.Errorf("draft must be greater than or equal to 0")
	}
	return baseDraft * (baseFluid / newFluid), nil
}
