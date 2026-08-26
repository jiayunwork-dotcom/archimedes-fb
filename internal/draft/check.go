package draft

import (
	"fmt"

	"archimedes-fb/internal/density"
	"archimedes-fb/internal/hull"
)

func CheckResult(p hull.Prism, r Result) error {
	n, err := p.Normalized()
	if err != nil {
		return err
	}
	expect, err := FromDisplacement(r.DisplacedVolume, n.WaterlineArea)
	if err != nil {
		return err
	}
	if !density.RelativelyEqual(expect, r.Draft) {
		return fmt.Errorf("draft %.12g want V_disp/A_wl %.12g", r.Draft, expect)
	}
	fb := n.MouldedDepth - r.Draft
	if !density.RelativelyEqual(fb, r.Freeboard) {
		return fmt.Errorf("freeboard %.12g want D-T %.12g", r.Freeboard, fb)
	}
	if r.Status == "float" && r.Grounded && r.Draft <= n.MouldedDepth && r.RequiredDraft <= n.MouldedDepth {
		return fmt.Errorf("floating case marked grounded without required T>D")
	}
	return nil
}

func CheckScaleFluid(p hull.Prism, body density.Body, fluid density.Fluid) error {
	return FluidDoublingHalves(p, body, fluid)
}

func CheckScaleMass(p hull.Prism, body density.Body, fluid density.Fluid) error {
	return MassDoublingDoublesUntilImmersed(p, body, fluid)
}
