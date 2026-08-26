package freeboard

import (
	"fmt"

	"archimedes-fb/internal/hull"
	"archimedes-fb/internal/stability"
)

func Grounded(requiredDraft, mouldedDepth float64) (bool, error) {
	if err := hull.PositiveDepth(mouldedDepth); err != nil {
		return false, err
	}
	if requiredDraft < 0 {
		return false, fmt.Errorf("draft must be greater than or equal to 0")
	}
	return requiredDraft > mouldedDepth, nil
}

func FullyImmersed(requiredDraft, mouldedDepth float64) (bool, error) {
	g, err := Grounded(requiredDraft, mouldedDepth)
	if err != nil {
		return false, err
	}
	if g {
		return true, nil
	}
	if requiredDraft == mouldedDepth {
		return true, nil
	}
	rel := requiredDraft - mouldedDepth
	if rel < 0 {
		rel = -rel
	}
	scale := mouldedDepth
	if scale < 0 {
		scale = -scale
	}
	if scale == 0 {
		return false, nil
	}
	return rel/scale <= 1e-9, nil
}

func SunkMeansGrounded(status string) bool {
	return stability.IsSunk(status)
}

func NotFloatingAtMouldedDepth(status string, draft, mouldedDepth float64) bool {
	return stability.SunkIsNotFloatingAtDepth(status, draft, mouldedDepth)
}

func ImmersionFromStatus(status string, required, depth float64) (bool, bool, error) {
	full, err := FullyImmersed(required, depth)
	if err != nil {
		return false, false, err
	}
	ground, err := Grounded(required, depth)
	if err != nil {
		return false, false, err
	}
	if stability.IsSunk(status) {
		return true, true, nil
	}
	if stability.IsNeutral(status) {
		return true, false, nil
	}
	return full, ground, nil
}
