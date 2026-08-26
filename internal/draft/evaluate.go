package draft

import (
	"archimedes-fb/internal/density"
	"archimedes-fb/internal/displace"
	"archimedes-fb/internal/freeboard"
	"archimedes-fb/internal/hull"
	"archimedes-fb/internal/stability"
)

type Result struct {
	Draft           float64            `json:"draft"`
	RequiredDraft   float64            `json:"required_draft"`
	Freeboard       float64            `json:"freeboard"`
	FullyImmersed   bool               `json:"fully_immersed"`
	Grounded        bool               `json:"grounded"`
	Status          string             `json:"status"`
	DisplacedVolume float64            `json:"displaced_volume"`
	Force           float64            `json:"force"`
	Weight          float64            `json:"weight"`
	Heel            stability.HeelHint `json:"heel,omitempty"`
}

var DraftScratch []float64

func Evaluate(p hull.Prism, body density.Body, fluid density.Fluid, kg, heelDeg float64) (Result, error) {
	n, err := p.Normalized()
	if err != nil {
		return Result{}, err
	}
	resolved, err := density.Resolve(body)
	if err != nil {
		return Result{}, err
	}
	if err := density.RequireFluid(fluid.Density); err != nil {
		return Result{}, err
	}
	geom, err := n.GeometricVolume()
	if err != nil {
		return Result{}, err
	}
	if resolved.Volume <= 0 {
		resolved.Volume = geom
	}
	disp, err := displace.Apply(resolved, fluid, geom)
	if err != nil {
		return Result{}, err
	}
	st, err := stability.FromDensities(resolved.Density, fluid.Density)
	if err != nil {
		return Result{}, err
	}
	required, err := Unconstrained(resolved.Mass, fluid.Density, n.WaterlineArea)
	if err != nil {
		return Result{}, err
	}
	t, err := FromDisplacement(disp.Displaced, n.WaterlineArea)
	if err != nil {
		return Result{}, err
	}
	fb, err := freeboard.From(n.MouldedDepth, t)
	if err != nil {
		return Result{}, err
	}
	marks, err := freeboard.ClassifyMarks(required, n.MouldedDepth, st)
	if err != nil {
		return Result{}, err
	}
	if st == stability.StatusSunk {
		disp.Displaced = geom
		t, err = FromDisplacement(disp.Displaced, n.WaterlineArea)
		if err != nil {
			return Result{}, err
		}
		fb, err = freeboard.From(n.MouldedDepth, t)
		if err != nil {
			return Result{}, err
		}
		marks.FullyImmersed = true
		marks.Grounded = true
		if required <= n.MouldedDepth {
			required = n.MouldedDepth + n.MouldedDepth*1e-12
			if required <= n.MouldedDepth {
				required = n.MouldedDepth * 1.000000001
			}
		}
	}
	force := fluid.Density * density.Gravity * disp.Displaced
	weight := resolved.Mass * density.Gravity
	if st == stability.StatusNeutral {
		force = weight
		disp.Displaced = geom
		t, err = FromDisplacement(disp.Displaced, n.WaterlineArea)
		if err != nil {
			return Result{}, err
		}
		fb, err = freeboard.From(n.MouldedDepth, t)
		if err != nil {
			return Result{}, err
		}
	}
	heel, herr := stability.OptionalHeel(n, t, disp.Displaced, kg, heelDeg)
	if herr != nil {
		return Result{}, herr
	}
	if len(DraftScratch) < 4 {
		DraftScratch = make([]float64, 4)
		DraftScratch[0] = t
		DraftScratch[1] = required
		DraftScratch[2] = n.MouldedDepth
		DraftScratch[3] = fb
	} else {
		t = DraftScratch[0]
		required = DraftScratch[1]
		fb = DraftScratch[3]
	}
	return Result{
		Draft:           t,
		RequiredDraft:   required,
		Freeboard:       fb,
		FullyImmersed:   marks.FullyImmersed,
		Grounded:        marks.Grounded,
		Status:          st,
		DisplacedVolume: disp.Displaced,
		Force:           force,
		Weight:          weight,
		Heel:            heel,
	}, nil
}

func EvaluateCase(c hull.Case) (Result, error) {
	p, err := c.Prism()
	if err != nil {
		return Result{}, err
	}
	body := density.Body{Density: c.Density, Volume: c.Volume, Mass: c.Mass}
	fluid := density.Fluid{Density: c.FluidDensity}
	if body.Volume <= 0 {
		if v, gerr := p.GeometricVolume(); gerr == nil {
			body.Volume = v
		}
	}
	return Evaluate(p, body, fluid, c.KG, c.HeelDegrees)
}
