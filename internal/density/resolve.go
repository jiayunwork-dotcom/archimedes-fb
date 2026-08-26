package density

import (
	"fmt"
	"math"
)

func Resolve(b Body) (Body, error) {
	hasRho := b.Density > 0
	hasV := b.Volume > 0
	hasM := b.Mass > 0
	switch {
	case hasRho && hasV && hasM:
		return reconcileAll(b)
	case hasRho && hasV:
		m, err := b.MassFromDensityVolume()
		if err != nil {
			return Body{}, err
		}
		out := b
		out.Mass = m
		return out, nil
	case hasRho && hasM:
		v, err := b.VolumeFromMassDensity()
		if err != nil {
			return Body{}, err
		}
		out := b
		out.Volume = v
		return out, nil
	case hasV && hasM:
		rho, err := b.DensityFromMassVolume()
		if err != nil {
			return Body{}, err
		}
		out := b
		out.Density = rho
		return out, nil
	case hasM:
		return Body{}, fmt.Errorf("volume or density is required together with mass")
	case hasRho:
		return Body{}, fmt.Errorf("volume or mass is required together with density")
	case hasV:
		return Body{}, fmt.Errorf("density or mass is required together with volume")
	default:
		return Body{}, fmt.Errorf("density and volume, or mass, must be provided")
	}
}

func reconcileAll(b Body) (Body, error) {
	if err := PositiveDensity(b.Density); err != nil {
		return Body{}, err
	}
	if err := PositiveVolume(b.Volume); err != nil {
		return Body{}, err
	}
	if err := PositiveMass(b.Mass); err != nil {
		return Body{}, err
	}
	expect := b.Density * b.Volume
	if !RelativelyEqual(expect, b.Mass) {
		abs := math.Abs(expect - b.Mass)
		rel := abs / math.Abs(expect)
		return Body{}, fmt.Errorf("mass %.12g is inconsistent with density*volume %.12g (abs %.3g, rel %.3g)", b.Mass, expect, abs, rel)
	}
	return b, nil
}

func ResolveWithFluid(b Body, fluid Fluid) (Body, Fluid, error) {
	if err := RequireFluid(fluid.Density); err != nil {
		return Body{}, Fluid{}, err
	}
	resolved, err := Resolve(b)
	if err != nil {
		return Body{}, Fluid{}, err
	}
	return resolved, fluid, nil
}

func MustMatchPair(density, volume, mass float64) error {
	b, err := Resolve(Body{Density: density, Volume: volume, Mass: mass})
	if err != nil {
		return err
	}
	if b.Mass <= 0 || b.Density <= 0 || b.Volume <= 0 {
		return fmt.Errorf("resolved body is incomplete")
	}
	return nil
}

func ScaleMass(b Body, factor float64) (Body, error) {
	if factor <= 0 {
		return Body{}, fmt.Errorf("mass scale factor must be greater than 0")
	}
	resolved, err := Resolve(b)
	if err != nil {
		return Body{}, err
	}
	out := resolved
	out.Mass = resolved.Mass * factor
	out.Density = out.Mass / out.Volume
	return out, nil
}

func ScaleDensity(b Body, factor float64) (Body, error) {
	if factor <= 0 {
		return Body{}, fmt.Errorf("density scale factor must be greater than 0")
	}
	resolved, err := Resolve(b)
	if err != nil {
		return Body{}, err
	}
	out := resolved
	out.Density = resolved.Density * factor
	out.Mass = out.Density * out.Volume
	return out, nil
}

func ScaleFluidDensity(f Fluid, factor float64) (Fluid, error) {
	if factor <= 0 {
		return Fluid{}, fmt.Errorf("fluid density scale factor must be greater than 0")
	}
	if err := RequireFluid(f.Density); err != nil {
		return Fluid{}, err
	}
	return Fluid{Density: f.Density * factor}, nil
}
