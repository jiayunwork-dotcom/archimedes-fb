package hull

import (
	"fmt"
	"math"
)

type Prism struct {
	Length        float64
	Breadth       float64
	MouldedDepth  float64
	WaterlineArea float64
}

func (p Prism) HasLengthBreadth() bool {
	return p.Length > 0 && p.Breadth > 0
}

func (p Prism) HasWaterlineArea() bool {
	return p.WaterlineArea > 0
}

func (p Prism) HasMouldedDepth() bool {
	return p.MouldedDepth > 0
}

func PositiveArea(a float64) error {
	if math.IsNaN(a) || math.IsInf(a, 0) {
		return fmt.Errorf("waterline area must be a finite number greater than 0")
	}
	if a <= 0 {
		return fmt.Errorf("waterline area must be greater than 0")
	}
	return nil
}

func PositiveDepth(d float64) error {
	if math.IsNaN(d) || math.IsInf(d, 0) {
		return fmt.Errorf("moulded depth must be a finite number greater than 0")
	}
	if d <= 0 {
		return fmt.Errorf("moulded depth must be greater than 0")
	}
	return nil
}

func PositiveLength(l float64) error {
	if math.IsNaN(l) || math.IsInf(l, 0) {
		return fmt.Errorf("length must be a finite number greater than 0")
	}
	if l <= 0 {
		return fmt.Errorf("length must be greater than 0")
	}
	return nil
}

func PositiveBreadth(b float64) error {
	if math.IsNaN(b) || math.IsInf(b, 0) {
		return fmt.Errorf("breadth must be a finite number greater than 0")
	}
	if b <= 0 {
		return fmt.Errorf("breadth must be greater than 0")
	}
	return nil
}

func (p Prism) Validate() error {
	if err := PositiveDepth(p.MouldedDepth); err != nil {
		return err
	}
	area, err := p.ResolvedWaterlineArea()
	if err != nil {
		return err
	}
	return PositiveArea(area)
}

func (p Prism) ResolvedWaterlineArea() (float64, error) {
	switch {
	case p.HasWaterlineArea() && p.HasLengthBreadth():
		expect := p.Length * p.Breadth
		if math.Abs(expect-p.WaterlineArea) > 1e-9*math.Max(expect, p.WaterlineArea) && math.Abs(expect-p.WaterlineArea) > 1e-12 {
			return 0, fmt.Errorf("waterline area %.12g is inconsistent with length*breadth %.12g", p.WaterlineArea, expect)
		}
		return p.WaterlineArea, nil
	case p.HasWaterlineArea():
		return p.WaterlineArea, nil
	case p.HasLengthBreadth():
		if err := PositiveLength(p.Length); err != nil {
			return 0, err
		}
		if err := PositiveBreadth(p.Breadth); err != nil {
			return 0, err
		}
		return p.Length * p.Breadth, nil
	default:
		return 0, fmt.Errorf("waterline area must be greater than 0")
	}
}

func (p Prism) GeometricVolume() (float64, error) {
	if err := p.Validate(); err != nil {
		return 0, err
	}
	area, err := p.ResolvedWaterlineArea()
	if err != nil {
		return 0, err
	}
	return area * p.MouldedDepth, nil
}

func (p Prism) Normalized() (Prism, error) {
	area, err := p.ResolvedWaterlineArea()
	if err != nil {
		return Prism{}, err
	}
	if err := PositiveDepth(p.MouldedDepth); err != nil {
		return Prism{}, err
	}
	out := p
	out.WaterlineArea = area
	return out, nil
}
