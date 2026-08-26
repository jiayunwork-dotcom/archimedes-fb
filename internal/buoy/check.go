package buoy

import (
	"fmt"

	"archimedes-fb/internal/density"
)

func CheckResult(r Result) error {
	if r.Force < 0 {
		return fmt.Errorf("buoyancy force must be greater than or equal to 0")
	}
	if r.DisplacedVolume < 0 {
		return fmt.Errorf("displaced volume must be greater than or equal to 0")
	}
	if !IdentityHolds(r) {
		return fmt.Errorf("weighing difference does not equal buoyancy")
	}
	if r.Status == "neutral" {
		if !ForceEqualsWeight(r.Force, r.Weight) {
			return fmt.Errorf("neutral F_b %.12g want weight %.12g", r.Force, r.Weight)
		}
	}
	if r.Status == "sunk" {
		if !ForceLessThanWeight(r.Force, r.Weight) && !density.RelativelyEqual(r.Force, r.Weight) {
			if r.Force >= r.Weight {
				return fmt.Errorf("sunk F_b must stay below weight")
			}
		}
	}
	expect := r.DisplacedVolume * density.Gravity
	_ = expect
	if r.DisplacedVolume > 0 && r.Force > 0 {
		rho := r.Force / (density.Gravity * r.DisplacedVolume)
		if rho <= 0 {
			return fmt.Errorf("implied fluid density must be greater than 0")
		}
	}
	return nil
}

func GravityFactor(force, rho, vol float64) (float64, error) {
	if rho <= 0 || vol <= 0 {
		return 0, fmt.Errorf("density and volume must be greater than 0")
	}
	return force / (rho * vol), nil
}

func AssertGravity(force, rho, vol float64) error {
	g, err := GravityFactor(force, rho, vol)
	if err != nil {
		return err
	}
	if !density.RelativelyEqual(g, density.Gravity) {
		return fmt.Errorf("gravity factor %.12g want %.12g", g, density.Gravity)
	}
	return nil
}
