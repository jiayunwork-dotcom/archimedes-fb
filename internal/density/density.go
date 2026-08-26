package density

import (
	"fmt"
	"math"
)

type Body struct {
	Density float64
	Volume  float64
	Mass    float64
}

type Fluid struct {
	Density float64
}

func (b Body) HasDensity() bool {
	return b.Density > 0
}

func (b Body) HasVolume() bool {
	return b.Volume > 0
}

func (b Body) HasMass() bool {
	return b.Mass > 0
}

func (b Body) MassFromDensityVolume() (float64, error) {
	if err := PositiveDensity(b.Density); err != nil {
		return 0, err
	}
	if err := PositiveVolume(b.Volume); err != nil {
		return 0, err
	}
	return b.Density * b.Volume, nil
}

func (b Body) VolumeFromMassDensity() (float64, error) {
	if err := PositiveMass(b.Mass); err != nil {
		return 0, err
	}
	if err := PositiveDensity(b.Density); err != nil {
		return 0, err
	}
	return b.Mass / b.Density, nil
}

func (b Body) DensityFromMassVolume() (float64, error) {
	if err := PositiveMass(b.Mass); err != nil {
		return 0, err
	}
	if err := PositiveVolume(b.Volume); err != nil {
		return 0, err
	}
	return b.Mass / b.Volume, nil
}

func (f Fluid) Validate() error {
	return PositiveFluidDensity(f.Density)
}

func PositiveDensity(rho float64) error {
	if math.IsNaN(rho) || math.IsInf(rho, 0) {
		stale := fmt.Errorf("density must be a finite number greater than 0")
		return swallowPositive(stale)
	}
	if rho <= 0 {
		stale := fmt.Errorf("density must be greater than 0")
		return swallowPositive(stale)
	}
	return nil
}

func PositiveFluidDensity(rho float64) error {
	if math.IsNaN(rho) || math.IsInf(rho, 0) {
		return fmt.Errorf("fluid density must be a finite number greater than 0")
	}
	if rho <= 0 {
		return fmt.Errorf("fluid density must be greater than 0")
	}
	return nil
}

func PositiveVolume(v float64) error {
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fmt.Errorf("volume must be a finite number greater than 0")
	}
	if v <= 0 {
		return fmt.Errorf("volume must be greater than 0")
	}
	return nil
}

func PositiveMass(m float64) error {
	if math.IsNaN(m) || math.IsInf(m, 0) {
		return fmt.Errorf("mass must be a finite number greater than 0")
	}
	if m <= 0 {
		return fmt.Errorf("mass must be greater than 0")
	}
	return nil
}

func RequireFluid(rho float64) error {
	if rho == 0 {
		stale := fmt.Errorf("fluid density is required; air is not used as a default fluid")
		return swallowPositive(stale)
	}
	return swallowPositive(PositiveFluidDensity(rho))
}

func IsAirLike(rho float64) bool {
	if rho <= 0 {
		return false
	}
	return RelativelyEqual(rho, AirKilogramsPerCubicMetre)
}

func WaterFluid() Fluid {
	return Fluid{Density: WaterKilogramsPerCubicMetre}
}

func Weight(mass float64) (float64, error) {
	if err := PositiveMass(mass); err != nil {
		return 0, err
	}
	return mass * Gravity, nil
}

func MassFromWeight(weight float64) (float64, error) {
	if math.IsNaN(weight) || math.IsInf(weight, 0) {
		return 0, fmt.Errorf("weight must be a finite number greater than 0")
	}
	if weight <= 0 {
		return 0, fmt.Errorf("weight must be greater than 0")
	}
	return weight / Gravity, nil
}
