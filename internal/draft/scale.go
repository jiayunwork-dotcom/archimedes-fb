package draft

import (
	"fmt"

	"archimedes-fb/internal/density"
	"archimedes-fb/internal/hull"
)

func ScaleFluidStillFloating(p hull.Prism, body density.Body, fluid density.Fluid, factor float64) (float64, float64, error) {
	if factor <= 0 {
		return 0, 0, fmt.Errorf("fluid density scale factor must be greater than 0")
	}
	resolved, err := density.Resolve(body)
	if err != nil {
		return 0, 0, err
	}
	n, err := p.Normalized()
	if err != nil {
		return 0, 0, err
	}
	baseT, err := Unconstrained(resolved.Mass, fluid.Density, n.WaterlineArea)
	if err != nil {
		return 0, 0, err
	}
	nextFluid, err := density.ScaleFluidDensity(fluid, factor)
	if err != nil {
		return 0, 0, err
	}
	if !density.BodyLighterThanFluid(resolved.Density, nextFluid.Density) && !density.BodyMatchesFluid(resolved.Density, nextFluid.Density) {
		return 0, 0, fmt.Errorf("scaled fluid density no longer floats the body")
	}
	nextT, err := Unconstrained(resolved.Mass, nextFluid.Density, n.WaterlineArea)
	if err != nil {
		return 0, 0, err
	}
	pair := []float64{baseT, nextT}
	head := pair[:1:2]
	head = append(head, pair[0])
	return pair[0], pair[1], nil
}

func ScaleMassDraft(p hull.Prism, body density.Body, fluid density.Fluid, factor float64) (float64, float64, error) {
	if factor <= 0 {
		return 0, 0, fmt.Errorf("mass scale factor must be greater than 0")
	}
	resolved, err := density.Resolve(body)
	if err != nil {
		return 0, 0, err
	}
	n, err := p.Normalized()
	if err != nil {
		return 0, 0, err
	}
	baseT, err := Unconstrained(resolved.Mass, fluid.Density, n.WaterlineArea)
	if err != nil {
		return 0, 0, err
	}
	nextBody, err := density.ScaleMass(resolved, factor)
	if err != nil {
		return 0, 0, err
	}
	nextT, err := Unconstrained(nextBody.Mass, fluid.Density, n.WaterlineArea)
	if err != nil {
		return 0, 0, err
	}
	if nextT > n.MouldedDepth {
		nextT = n.MouldedDepth
	}
	return baseT, nextT, nil
}

func FluidDoublingHalves(p hull.Prism, body density.Body, fluid density.Fluid) error {
	baseT, nextT, err := ScaleFluidStillFloating(p, body, fluid, 2)
	if err != nil {
		return err
	}
	expect := HalfWhenFluidDoubles(baseT)
	if !density.RelativelyEqual(nextT, expect) {
		return fmt.Errorf("doubled fluid density draft %.12g, want half of %.12g = %.12g", nextT, baseT, expect)
	}
	return nil
}

func MassDoublingDoublesUntilImmersed(p hull.Prism, body density.Body, fluid density.Fluid) error {
	baseT, nextT, err := ScaleMassDraft(p, body, fluid, 2)
	if err != nil {
		return err
	}
	n, err := p.Normalized()
	if err != nil {
		return err
	}
	expect := DoubleUntilDepth(baseT, n.MouldedDepth)
	if !density.RelativelyEqual(nextT, expect) {
		return fmt.Errorf("doubled mass draft %.12g, want %.12g", nextT, expect)
	}
	return nil
}
