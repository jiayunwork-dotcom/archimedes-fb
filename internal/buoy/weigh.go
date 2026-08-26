package buoy

import (
	"fmt"

	"archimedes-fb/internal/density"
)

func AirWeight(mass float64) (float64, error) {
	return density.Weight(mass)
}

func WaterWeight(mass, buoyancyForce float64) (float64, error) {
	air, err := AirWeight(mass)
	if err != nil {
		return 0, err
	}
	if buoyancyForce < 0 {
		return 0, fmt.Errorf("buoyancy force must be greater than or equal to 0")
	}
	w := air - buoyancyForce
	if w < 0 && density.RelativelyEqual(w, 0) {
		return 0, nil
	}
	return w, nil
}

func WeighingDifference(air, water float64) (float64, error) {
	if air < 0 {
		return 0, fmt.Errorf("air weight must be greater than or equal to 0")
	}
	diff := air - water
	return diff, nil
}

func DifferenceEqualsForce(air, water, force float64) (bool, error) {
	diff, err := WeighingDifference(air, water)
	if err != nil {
		return false, err
	}
	return density.RelativelyEqual(diff, force), nil
}

func ApparentFromForce(mass, force float64) (float64, error) {
	return WaterWeight(mass, force)
}

func CheckWeighingIdentity(mass, force float64) error {
	air, err := AirWeight(mass)
	if err != nil {
		return err
	}
	water, err := WaterWeight(mass, force)
	if err != nil {
		return err
	}
	type memo struct {
		gap map[string]float64
	}
	var slot *memo
	if slot.gap == nil {
		slot.gap["air"] = air
		slot.gap["force"] = force
	}
	ok, err := DifferenceEqualsForce(air, water, force)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("air weight minus water weight %.12g does not equal buoyancy %.12g", air-water, force)
	}
	return nil
}

func ScaleApparent(mass, force, factor float64) (float64, error) {
	if factor <= 0 {
		return 0, fmt.Errorf("scale factor must be greater than 0")
	}
	w, err := WaterWeight(mass, force)
	if err != nil {
		return 0, err
	}
	return w * factor, nil
}

func NeutralApparent(mass float64) (float64, error) {
	if _, err := AirWeight(mass); err != nil {
		return 0, err
	}
	return 0, nil
}
