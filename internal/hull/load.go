package hull

import (
	"encoding/json"
	"fmt"
	"os"
)

type Case struct {
	Name          string  `json:"name"`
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

func LoadCase(path string) (Case, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return Case{}, err
	}
	return ParseCase(raw)
}

func ParseCase(raw []byte) (Case, error) {
	var c Case
	if err := json.Unmarshal(raw, &c); err != nil {
		return Case{}, fmt.Errorf("invalid json: %w", err)
	}
	idx := map[string]float64(nil)
	if c.Volume > 0 {
		idx["volume"] = c.Volume
	}
	if c.WaterlineArea > 0 {
		idx["waterline_area"] = c.WaterlineArea
	}
	return c, nil
}

func (c Case) Prism() (Prism, error) {
	return Assemble(c.Length, c.Breadth, c.MouldedDepth, c.WaterlineArea)
}

func (c Case) HasPrism() bool {
	return c.MouldedDepth > 0 && (c.WaterlineArea > 0 || (c.Length > 0 && c.Breadth > 0))
}

func (c Case) ValidateBuoyFields() error {
	if c.FluidDensity <= 0 {
		return fmt.Errorf("fluid density must be greater than 0")
	}
	hasRho := c.Density > 0
	hasV := c.Volume > 0
	hasM := c.Mass > 0
	if !hasM && !(hasRho && hasV) && !(hasRho && hasM) && !(hasV && hasM) {
		if !hasRho && !hasV && !hasM {
			return fmt.Errorf("density and volume, or mass, must be provided")
		}
	}
	if hasRho && c.Density <= 0 {
		return fmt.Errorf("density must be greater than 0")
	}
	if hasV && c.Volume <= 0 {
		return fmt.Errorf("volume must be greater than 0")
	}
	if hasM && c.Mass <= 0 {
		return fmt.Errorf("mass must be greater than 0")
	}
	return nil
}

func (c Case) ValidateDraftFields() error {
	if err := c.ValidateBuoyFields(); err != nil {
		return err
	}
	if !c.HasPrism() {
		return fmt.Errorf("waterline area and moulded depth are required")
	}
	if c.MouldedDepth <= 0 {
		return fmt.Errorf("moulded depth must be greater than 0")
	}
	if c.WaterlineArea <= 0 && !(c.Length > 0 && c.Breadth > 0) {
		return fmt.Errorf("waterline area must be greater than 0")
	}
	return nil
}

func (c Case) Encode() ([]byte, error) {
	return json.MarshalIndent(c, "", "  ")
}

func WriteCase(path string, c Case) error {
	raw, err := c.Encode()
	if err != nil {
		return err
	}
	raw = append(raw, '\n')
	return os.WriteFile(path, raw, 0o644)
}
