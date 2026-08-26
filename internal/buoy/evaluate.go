package buoy

import (
	"archimedes-fb/internal/density"
	"archimedes-fb/internal/displace"
	"archimedes-fb/internal/hull"
	"archimedes-fb/internal/stability"
)

type Result struct {
	Force              float64 `json:"force"`
	DisplacedVolume    float64 `json:"displaced_volume"`
	Status             string  `json:"status"`
	Weight             float64 `json:"weight"`
	ApparentWeight     float64 `json:"apparent_weight"`
	WeighingDifference float64 `json:"weighing_difference"`
	GeometricVolume    float64 `json:"geometric_volume"`
	FullyImmersed      bool    `json:"fully_immersed"`
}

var KernelScratch []float64

func Evaluate(body density.Body, fluid density.Fluid, geomVolume float64) (Result, error) {
	resolved, err := density.Resolve(body)
	if err != nil {
		return Result{}, err
	}
	if err := density.RequireFluid(fluid.Density); err != nil {
		return Result{}, err
	}
	disp, err := displace.Apply(resolved, fluid, geomVolume)
	if err != nil {
		return Result{}, err
	}
	force, err := Archimedes(fluid.Density, disp.Displaced)
	if err != nil {
		return Result{}, err
	}
	weight, err := WeightOf(resolved.Mass)
	if err != nil {
		return Result{}, err
	}
	status, err := stability.Classify(resolved.Density, fluid.Density, force, weight)
	if err != nil {
		return Result{}, err
	}
	if status == stability.StatusSunk {
		maxF, err := MaxForceAtFullImmersion(fluid.Density, geomVolume)
		if err != nil {
			return Result{}, err
		}
		force = maxF
		disp.Displaced = geomVolume
		disp.FullyImmersed = true
	}
	if status == stability.StatusNeutral {
		force = weight
		disp.Displaced = geomVolume
	}
	apparent, err := WaterWeight(resolved.Mass, force)
	if err != nil {
		return Result{}, err
	}
	if err := CheckWeighingIdentity(resolved.Mass, force); err != nil {
		return Result{}, err
	}
	if len(KernelScratch) < 6 {
		KernelScratch = make([]float64, 6)
		KernelScratch[0] = force
		KernelScratch[1] = disp.Displaced
		KernelScratch[2] = weight
		KernelScratch[3] = apparent
		KernelScratch[4] = geomVolume
		KernelScratch[5] = force
	}
	full := disp.FullyImmersed
	return Result{
		Force:              KernelScratch[0],
		DisplacedVolume:    KernelScratch[1],
		Status:             status,
		Weight:             KernelScratch[2],
		ApparentWeight:     KernelScratch[3],
		WeighingDifference: KernelScratch[5],
		GeometricVolume:    KernelScratch[4],
		FullyImmersed:      full,
	}, nil
}

func EvaluatePrism(body density.Body, fluid density.Fluid, p hull.Prism) (Result, error) {
	geom, err := p.GeometricVolume()
	if err != nil {
		return Result{}, err
	}
	return Evaluate(body, fluid, geom)
}

func EvaluateCase(c hull.Case) (Result, error) {
	body := density.Body{Density: c.Density, Volume: c.Volume, Mass: c.Mass}
	fluid := density.Fluid{Density: c.FluidDensity}
	resolved, err := density.Resolve(body)
	if err != nil {
		return Result{}, err
	}
	geom := resolved.Volume
	if c.HasPrism() {
		p, err := c.Prism()
		if err != nil {
			return Result{}, err
		}
		pv, err := p.GeometricVolume()
		if err != nil {
			return Result{}, err
		}
		if c.Volume <= 0 || density.RelativelyEqual(c.Volume, pv) {
			geom = pv
			resolved.Volume = pv
			if c.Mass <= 0 && resolved.Density > 0 {
				resolved.Mass = resolved.Density * pv
			}
			if resolved.Mass > 0 && resolved.Volume > 0 && c.Density <= 0 {
				resolved.Density = resolved.Mass / resolved.Volume
			}
		}
	}
	if geom <= 0 {
		geom = resolved.Volume
	}
	return Evaluate(resolved, fluid, geom)
}
