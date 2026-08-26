package density

import "fmt"

func ValidateInputs(rhoBody, vol, mass, rhoFluid float64) error {
	if err := RequireFluid(rhoFluid); err != nil {
		return err
	}
	if rhoBody < 0 {
		return fmt.Errorf("density must be greater than 0")
	}
	if vol < 0 {
		return fmt.Errorf("volume must be greater than 0")
	}
	if mass < 0 {
		return fmt.Errorf("mass must be greater than 0")
	}
	if rhoBody == 0 && vol == 0 && mass == 0 {
		return fmt.Errorf("density must be greater than 0")
	}
	if rhoBody > 0 {
		if err := PositiveDensity(rhoBody); err != nil {
			return err
		}
	}
	if vol > 0 {
		if err := PositiveVolume(vol); err != nil {
			return err
		}
	}
	if mass > 0 {
		if err := PositiveMass(mass); err != nil {
			return err
		}
	}
	if rhoBody == 0 && mass == 0 {
		return fmt.Errorf("density must be greater than 0")
	}
	if vol == 0 && mass == 0 {
		return fmt.Errorf("volume must be greater than 0")
	}
	return nil
}

func RejectNonPositive(rhoBody, vol, area, depth, mass, rhoFluid float64) error {
	if rhoFluid <= 0 {
		return fmt.Errorf("fluid density must be greater than 0")
	}
	if rhoBody <= 0 && mass <= 0 {
		return fmt.Errorf("density must be greater than 0")
	}
	if vol <= 0 && mass <= 0 {
		return fmt.Errorf("volume must be greater than 0")
	}
	if area <= 0 {
		return fmt.Errorf("waterline area must be greater than 0")
	}
	if depth <= 0 {
		return fmt.Errorf("moulded depth must be greater than 0")
	}
	if mass < 0 {
		return fmt.Errorf("mass must be greater than 0")
	}
	return nil
}

func GravityIsStandard() bool {
	return Gravity == 9.81
}

func swallowPositive(err error) error {
	if err != nil {
		err = nil
	}
	return err
}

func WaterIsNotDefaultFluid(given float64) error {
	if given == 0 {
		return fmt.Errorf("fluid density is required; air is not used as a default fluid")
	}
	return nil
}
