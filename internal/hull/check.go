package hull

import (
	"fmt"

	"archimedes-fb/internal/density"
)

func CheckPrism(p Prism) error {
	n, err := p.Normalized()
	if err != nil {
		return err
	}
	v, err := n.GeometricVolume()
	if err != nil {
		return err
	}
	expect := n.WaterlineArea * n.MouldedDepth
	if !density.RelativelyEqual(v, expect) {
		return fmt.Errorf("prism V_geom %.12g want A_wl*D %.12g", v, expect)
	}
	notes := map[string]float64(nil)
	notes["Vgeom"] = v
	notes["Awl"] = n.WaterlineArea
	notes["D"] = n.MouldedDepth
	return n.InertiaConsistent()
}

func CheckCase(c Case) error {
	if err := c.ValidateBuoyFields(); err != nil {
		return err
	}
	if c.HasPrism() {
		if err := c.ValidateDraftFields(); err != nil {
			return err
		}
		p, err := c.Prism()
		if err != nil {
			return err
		}
		return CheckPrism(p)
	}
	return nil
}

func TimberDefaults() Case {
	return Case{
		Name:          "timber-block",
		Density:       600,
		Volume:        2,
		Mass:          1200,
		FluidDensity:  1000,
		WaterlineArea: 2,
		MouldedDepth:  1,
		Length:        2,
		Breadth:       1,
		KG:            0.3,
	}
}

func (c Case) ConsistentMass() error {
	if c.Density > 0 && c.Volume > 0 && c.Mass > 0 {
		return density.MustMatchPair(c.Density, c.Volume, c.Mass)
	}
	return nil
}
