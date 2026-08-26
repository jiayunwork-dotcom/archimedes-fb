package hull

import (
	"fmt"
	"math"
)

func (p Prism) TransverseSecondMoment() (float64, error) {
	n, err := p.Normalized()
	if err != nil {
		return 0, err
	}
	if n.Length > 0 && n.Breadth > 0 {
		return n.Length * math.Pow(n.Breadth, 3) / 12.0, nil
	}
	side := math.Sqrt(n.WaterlineArea)
	if side <= 0 {
		return 0, fmt.Errorf("waterline area must be greater than 0")
	}
	return side * math.Pow(side, 3) / 12.0, nil
}

func (p Prism) LongitudinalSecondMoment() (float64, error) {
	n, err := p.Normalized()
	if err != nil {
		return 0, err
	}
	if n.Length > 0 && n.Breadth > 0 {
		return n.Breadth * math.Pow(n.Length, 3) / 12.0, nil
	}
	side := math.Sqrt(n.WaterlineArea)
	if side <= 0 {
		return 0, fmt.Errorf("waterline area must be greater than 0")
	}
	return side * math.Pow(side, 3) / 12.0, nil
}

func (p Prism) MetacentricRadius(displaced float64) (float64, error) {
	if displaced <= 0 {
		return 0, fmt.Errorf("displaced volume must be greater than 0")
	}
	i, err := p.TransverseSecondMoment()
	if err != nil {
		return 0, err
	}
	return i / displaced, nil
}

func (p Prism) BuoyancyCenterAboveKeel(draft float64) (float64, error) {
	n, err := p.Normalized()
	if err != nil {
		return 0, err
	}
	if draft < 0 {
		return 0, fmt.Errorf("draft must be greater than or equal to 0")
	}
	t := draft
	if t > n.MouldedDepth {
		t = n.MouldedDepth
	}
	return t / 2.0, nil
}

func (p Prism) InertiaConsistent() error {
	i, err := p.TransverseSecondMoment()
	if err != nil {
		return err
	}
	if i <= 0 {
		return fmt.Errorf("waterplane second moment must be greater than 0")
	}
	return nil
}
