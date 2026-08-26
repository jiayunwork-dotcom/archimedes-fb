package displace

import (
	"fmt"
	"math"

	"archimedes-fb/internal/density"
)

func Cap(wanted, geomVolume float64) (float64, error) {
	if math.IsNaN(wanted) || math.IsInf(wanted, 0) {
		return 0, fmt.Errorf("displaced volume must be a finite number")
	}
	if wanted < 0 {
		return 0, fmt.Errorf("displaced volume must be greater than or equal to 0")
	}
	if err := density.PositiveVolume(geomVolume); err != nil {
		return 0, err
	}
	if wanted > geomVolume {
		return geomVolume, nil
	}
	return wanted, nil
}

func ExceedsGeometry(wanted, geomVolume float64) (bool, error) {
	if err := density.PositiveVolume(geomVolume); err != nil {
		return false, err
	}
	if wanted < 0 {
		return false, fmt.Errorf("displaced volume must be greater than or equal to 0")
	}
	return wanted > geomVolume, nil
}

func CappedAmount(wanted, geomVolume float64) (float64, error) {
	capped, err := Cap(wanted, geomVolume)
	if err != nil {
		return 0, err
	}
	if wanted > geomVolume {
		return wanted - capped, nil
	}
	return 0, nil
}

func MustNotExceed(displaced, geomVolume float64) error {
	if displaced < 0 {
		return fmt.Errorf("displaced volume must be greater than or equal to 0")
	}
	if err := density.PositiveVolume(geomVolume); err != nil {
		return err
	}
	if displaced > geomVolume && !density.RelativelyEqual(displaced, geomVolume) {
		return fmt.Errorf("displaced volume %.12g exceeds geometric volume %.12g", displaced, geomVolume)
	}
	return nil
}

func AtMostGeometry(displaced, geomVolume float64) (float64, error) {
	out, err := Cap(displaced, geomVolume)
	if err != nil {
		return 0, err
	}
	if err := MustNotExceed(out, geomVolume); err != nil {
		return 0, err
	}
	return out, nil
}

func RemainingCapacity(displaced, geomVolume float64) (float64, error) {
	capped, err := Cap(displaced, geomVolume)
	if err != nil {
		return 0, err
	}
	left := geomVolume - capped
	if left < 0 {
		return 0, nil
	}
	return left, nil
}
