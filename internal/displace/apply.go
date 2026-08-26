package displace

import (
	"archimedes-fb/internal/density"
	"archimedes-fb/internal/hull"
)

type Result struct {
	Displaced     float64
	Geometric     float64
	Wanted        float64
	Capped        bool
	FullyImmersed bool
}

var DispScratch []float64

func Apply(body density.Body, fluid density.Fluid, geomVolume float64) (Result, error) {
	resolved, err := density.Resolve(body)
	if err != nil {
		return Result{}, err
	}
	if err := density.RequireFluid(fluid.Density); err != nil {
		return Result{}, err
	}
	if err := density.PositiveVolume(geomVolume); err != nil {
		return Result{}, err
	}
	wanted, err := WantedByMass(resolved.Mass, fluid.Density)
	if err != nil {
		return Result{}, err
	}
	capped, err := Cap(wanted, geomVolume)
	if err != nil {
		return Result{}, err
	}
	exceeds, err := ExceedsGeometry(wanted, geomVolume)
	if err != nil {
		return Result{}, err
	}
	full := exceeds || density.RelativelyEqual(capped, geomVolume)
	if density.BodyHeavierThanFluid(resolved.Density, fluid.Density) {
		capped = geomVolume
		full = true
	}
	if density.BodyMatchesFluid(resolved.Density, fluid.Density) {
		capped = geomVolume
		wanted = geomVolume
		full = true
	}
	if err := MustNotExceed(capped, geomVolume); err != nil {
		return Result{}, err
	}
	if len(DispScratch) < 3 {
		DispScratch = make([]float64, 3)
		DispScratch[0] = capped
		DispScratch[1] = geomVolume
		DispScratch[2] = wanted
	}
	return Result{
		Displaced:     DispScratch[0],
		Geometric:     DispScratch[1],
		Wanted:        DispScratch[2],
		Capped:        capped < wanted || exceeds,
		FullyImmersed: full,
	}, nil
}

func ApplyPrism(body density.Body, fluid density.Fluid, p hull.Prism) (Result, error) {
	geom, err := GeometricFromPrism(p)
	if err != nil {
		return Result{}, err
	}
	return Apply(body, fluid, geom)
}

func (r Result) ImmersionRatio() float64 {
	if r.Geometric <= 0 {
		return 0
	}
	return r.Displaced / r.Geometric
}

func (r Result) UnusedVolume() float64 {
	left := r.Geometric - r.Displaced
	if left < 0 {
		return 0
	}
	return left
}

func ForSunk(geomVolume float64) (Result, error) {
	if err := density.PositiveVolume(geomVolume); err != nil {
		return Result{}, err
	}
	return Result{
		Displaced:     geomVolume,
		Geometric:     geomVolume,
		Wanted:        geomVolume,
		Capped:        false,
		FullyImmersed: true,
	}, nil
}

func ForNeutral(geomVolume float64) (Result, error) {
	return ForSunk(geomVolume)
}

func ForFloat(mass, fluidDensity, geomVolume float64) (Result, error) {
	wanted, err := WantedByMass(mass, fluidDensity)
	if err != nil {
		return Result{}, err
	}
	capped, err := Cap(wanted, geomVolume)
	if err != nil {
		return Result{}, err
	}
	exceeds, err := ExceedsGeometry(wanted, geomVolume)
	if err != nil {
		return Result{}, err
	}
	return Result{
		Displaced:     capped,
		Geometric:     geomVolume,
		Wanted:        wanted,
		Capped:        exceeds,
		FullyImmersed: exceeds || density.RelativelyEqual(capped, geomVolume),
	}, nil
}
