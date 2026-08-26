package httpapi

import (
	"fmt"

	"archimedes-fb/internal/density"
)

func rejectNonPositive(rho, vol, mass, rhoF, area, depth float64, needGeom bool) error {
	if err := density.RequireFluid(rhoF); err != nil {
		return err
	}
	if rho <= 0 && mass <= 0 {
		return fmt.Errorf("density must be greater than 0")
	}
	if vol <= 0 && mass <= 0 && !needGeom {
		return fmt.Errorf("volume must be greater than 0")
	}
	if mass < 0 {
		return fmt.Errorf("mass must be greater than 0")
	}
	if needGeom {
		if area <= 0 {
			return fmt.Errorf("waterline area must be greater than 0")
		}
		if depth <= 0 {
			return fmt.Errorf("moulded depth must be greater than 0")
		}
	}
	return nil
}

func validateBuoyReq(req buoyRequest) error {
	return rejectNonPositive(req.Density, req.Volume, req.Mass, req.FluidDensity, 1, 1, false)
}

func validateDraftReq(req draftRequest) error {
	area := req.WaterlineArea
	if area <= 0 && req.Length > 0 && req.Breadth > 0 {
		area = req.Length * req.Breadth
	}
	vol := req.Volume
	if vol <= 0 && area > 0 && req.MouldedDepth > 0 {
		vol = area * req.MouldedDepth
	}
	return rejectNonPositive(req.Density, vol, req.Mass, req.FluidDensity, area, req.MouldedDepth, true)
}
