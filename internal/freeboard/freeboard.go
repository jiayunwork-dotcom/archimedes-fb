package freeboard

import (
	"fmt"

	"archimedes-fb/internal/hull"
)

func From(mouldedDepth, draft float64) (float64, error) {
	if err := hull.PositiveDepth(mouldedDepth); err != nil {
		return 0, err
	}
	if draft < 0 {
		return 0, fmt.Errorf("draft must be greater than or equal to 0")
	}
	return mouldedDepth - draft, nil
}

func FromPrism(p hull.Prism, draft float64) (float64, error) {
	n, err := p.Normalized()
	if err != nil {
		return 0, err
	}
	return From(n.MouldedDepth, draft)
}

func IsDry(freeboard float64) bool {
	return freeboard > 0
}

func IsAwash(freeboard float64) bool {
	return freeboard == 0 || (freeboard < 0 && freeboard > -1e-12) || (freeboard > 0 && freeboard < 1e-12)
}

func NegativeMeansImmersed(freeboard float64) bool {
	return freeboard < 0
}

func ClampAtZero(freeboard float64) float64 {
	if freeboard < 0 {
		return 0
	}
	return freeboard
}

func ResidualToDeck(mouldedDepth, draft float64) (float64, error) {
	fb, err := From(mouldedDepth, draft)
	if err != nil {
		return 0, err
	}
	return ClampAtZero(fb), nil
}

func Ratio(mouldedDepth, draft float64) (float64, error) {
	fb, err := From(mouldedDepth, draft)
	if err != nil {
		return 0, err
	}
	if mouldedDepth == 0 {
		return 0, fmt.Errorf("moulded depth must be greater than 0")
	}
	return fb / mouldedDepth, nil
}
