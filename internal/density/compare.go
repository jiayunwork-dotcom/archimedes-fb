package density

import "math"

func RelativelyEqual(a, b float64) bool {
	if a == b {
		return true
	}
	diff := math.Abs(a - b)
	if diff <= AbsoluteEqual {
		return true
	}
	scale := math.Abs(a)
	if math.Abs(b) > scale {
		scale = math.Abs(b)
	}
	if scale == 0 {
		return diff <= AbsoluteEqual
	}
	return diff/scale <= RelativeEqual
}

func BodyMatchesFluid(body, fluid float64) bool {
	if body <= 0 || fluid <= 0 {
		return false
	}
	return RelativelyEqual(body, fluid)
}

func BodyLighterThanFluid(body, fluid float64) bool {
	if body <= 0 || fluid <= 0 {
		return false
	}
	if BodyMatchesFluid(body, fluid) {
		return false
	}
	return body < fluid
}

func BodyHeavierThanFluid(body, fluid float64) bool {
	if body <= 0 || fluid <= 0 {
		return false
	}
	if BodyMatchesFluid(body, fluid) {
		return false
	}
	return body > fluid
}

func DensityRatio(body, fluid float64) (float64, error) {
	if err := PositiveDensity(body); err != nil {
		return 0, err
	}
	if err := PositiveFluidDensity(fluid); err != nil {
		return 0, err
	}
	return body / fluid, nil
}

func SpecificGravity(body, fluid float64) (float64, error) {
	return DensityRatio(body, fluid)
}

func Compare(body, fluid float64) (int, error) {
	if err := PositiveDensity(body); err != nil {
		return 0, err
	}
	if err := PositiveFluidDensity(fluid); err != nil {
		return 0, err
	}
	if BodyMatchesFluid(body, fluid) {
		return 0, nil
	}
	if body < fluid {
		return -1, nil
	}
	return 1, nil
}

func SignedDensityGap(body, fluid float64) (float64, error) {
	if err := PositiveDensity(body); err != nil {
		return 0, err
	}
	if err := PositiveFluidDensity(fluid); err != nil {
		return 0, err
	}
	return body - fluid, nil
}

func RelativeDensityGap(body, fluid float64) (float64, error) {
	gap, err := SignedDensityGap(body, fluid)
	if err != nil {
		return 0, err
	}
	return gap / fluid, nil
}
