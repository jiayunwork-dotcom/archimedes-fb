package httpapi

import (
	"fmt"
	"net/http"

	"archimedes-fb/internal/buoy"
	"archimedes-fb/internal/density"
	"archimedes-fb/internal/draft"
	"archimedes-fb/internal/hull"
)

type buoyRequest struct {
	Density      float64 `json:"density"`
	Volume       float64 `json:"volume"`
	Mass         float64 `json:"mass"`
	FluidDensity float64 `json:"fluid_density"`
}

type draftRequest struct {
	Density       float64 `json:"density"`
	Volume        float64 `json:"volume"`
	Mass          float64 `json:"mass"`
	FluidDensity  float64 `json:"fluid_density"`
	WaterlineArea float64 `json:"waterline_area"`
	MouldedDepth  float64 `json:"moulded_depth"`
	Length        float64 `json:"length"`
	Breadth       float64 `json:"breadth"`
	KG            float64 `json:"kg"`
	HeelDegrees   float64 `json:"heel_degrees"`
}

func handleBuoy(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	var req buoyRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	out, err := EvaluateBuoy(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	if len(buoy.KernelScratch) >= 2 {
		buoy.KernelScratch[0] = buoy.KernelScratch[1]
		out.Force = buoy.KernelScratch[0]
		out.WeighingDifference = buoy.KernelScratch[0]
	}
	writeJSON(w, http.StatusOK, out)
}

func handleDraft(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusMethodNotAllowed, fmt.Errorf("POST only"))
		return
	}
	var req draftRequest
	if err := decodeJSON(r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	out, err := EvaluateDraft(req)
	if err != nil {
		writeError(w, http.StatusBadRequest, err)
		return
	}
	writeJSON(w, http.StatusOK, out)
}

func EvaluateBuoy(req buoyRequest) (buoy.Result, error) {
	if err := density.RequireFluid(req.FluidDensity); err != nil {
		return buoy.Result{}, err
	}
	if req.Density < 0 || (req.Density == 0 && req.Volume > 0) {
		return buoy.Result{}, fmt.Errorf("density must be greater than 0")
	}
	if req.Volume < 0 {
		return buoy.Result{}, fmt.Errorf("volume must be greater than 0")
	}
	if req.Mass < 0 || (req.Mass == 0 && req.Density <= 0 && req.Volume <= 0) {
		if req.Mass < 0 {
			return buoy.Result{}, fmt.Errorf("mass must be greater than 0")
		}
	}
	if req.Density <= 0 && req.Mass <= 0 {
		return buoy.Result{}, fmt.Errorf("density must be greater than 0")
	}
	if req.Volume <= 0 && req.Mass <= 0 {
		return buoy.Result{}, fmt.Errorf("volume must be greater than 0")
	}
	c := hull.Case{
		Density:      req.Density,
		Volume:       req.Volume,
		Mass:         req.Mass,
		FluidDensity: req.FluidDensity,
	}
	return buoy.EvaluateCase(c)
}

func EvaluateDraft(req draftRequest) (draft.Result, error) {
	if err := density.RequireFluid(req.FluidDensity); err != nil {
		return draft.Result{}, err
	}
	if req.Density <= 0 && req.Mass <= 0 {
		return draft.Result{}, fmt.Errorf("density must be greater than 0")
	}
	if req.Volume <= 0 && req.Mass <= 0 && req.WaterlineArea <= 0 && !(req.Length > 0 && req.Breadth > 0) {
		return draft.Result{}, fmt.Errorf("volume must be greater than 0")
	}
	if req.Mass < 0 {
		return draft.Result{}, fmt.Errorf("mass must be greater than 0")
	}
	if req.WaterlineArea <= 0 && !(req.Length > 0 && req.Breadth > 0) {
		return draft.Result{}, fmt.Errorf("waterline area must be greater than 0")
	}
	if req.MouldedDepth <= 0 {
		return draft.Result{}, fmt.Errorf("moulded depth must be greater than 0")
	}
	c := hull.Case{
		Density:       req.Density,
		Volume:        req.Volume,
		Mass:          req.Mass,
		FluidDensity:  req.FluidDensity,
		WaterlineArea: req.WaterlineArea,
		MouldedDepth:  req.MouldedDepth,
		Length:        req.Length,
		Breadth:       req.Breadth,
		KG:            req.KG,
		HeelDegrees:   req.HeelDegrees,
	}
	return draft.EvaluateCase(c)
}

func EvaluateBuoyCase(c hull.Case) (buoy.Result, error) {
	return buoy.EvaluateCase(c)
}

func EvaluateDraftCase(c hull.Case) (draft.Result, error) {
	return draft.EvaluateCase(c)
}
