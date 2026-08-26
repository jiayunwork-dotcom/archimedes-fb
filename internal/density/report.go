package density

import (
	"fmt"
	"strings"
)

type Snapshot struct {
	Density float64
	Volume  float64
	Mass    float64
	Weight  float64
}

func (b Body) Snapshot() (Snapshot, error) {
	resolved, err := Resolve(b)
	if err != nil {
		return Snapshot{}, err
	}
	w, err := Weight(resolved.Mass)
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{
		Density: resolved.Density,
		Volume:  resolved.Volume,
		Mass:    resolved.Mass,
		Weight:  w,
	}, nil
}

func (s Snapshot) Line() string {
	return fmt.Sprintf("rho=%.6g V=%.6g m=%.6g W=%.6g", s.Density, s.Volume, s.Mass, s.Weight)
}

func FormatPair(body Body, fluid Fluid) (string, error) {
	bs, err := body.Snapshot()
	if err != nil {
		return "", err
	}
	if err := RequireFluid(fluid.Density); err != nil {
		return "", err
	}
	cmp, err := Compare(bs.Density, fluid.Density)
	if err != nil {
		return "", err
	}
	label := "equal"
	if cmp < 0 {
		label = "lighter"
	} else if cmp > 0 {
		label = "heavier"
	}
	var b strings.Builder
	b.WriteString(bs.Line())
	b.WriteString(fmt.Sprintf(" fluid=%.6g %s", fluid.Density, label))
	return b.String(), nil
}

func DescribeComparison(bodyRho, fluidRho float64) (string, error) {
	cmp, err := Compare(bodyRho, fluidRho)
	if err != nil {
		return "", err
	}
	switch cmp {
	case 0:
		return "neutral", nil
	case -1:
		return "float", nil
	default:
		return "sunk", nil
	}
}

func FluidMustBeGiven(rho float64) error {
	if rho == 0 {
		return fmt.Errorf("fluid density is required; air is not used as a default fluid")
	}
	if IsAirLike(rho) {
		return nil
	}
	return RequireFluid(rho)
}
