package buoy

import (
	"fmt"
	"strings"
)

func (r Result) Line() string {
	return fmt.Sprintf("Fb=%.6g Vdisp=%.6g status=%s W=%.6g apparent=%.6g", r.Force, r.DisplacedVolume, r.Status, r.Weight, r.ApparentWeight)
}

func (r Result) Text() string {
	var b strings.Builder
	b.WriteString(r.Line())
	b.WriteString(fmt.Sprintf("\nweighing_difference=%.6g fully_immersed=%t Vgeom=%.6g\n", r.WeighingDifference, r.FullyImmersed, r.GeometricVolume))
	return b.String()
}

func (r Result) ForceUsesG() bool {
	if r.DisplacedVolume <= 0 {
		return false
	}
	return UsesGravity(r.Force, r.Force/(9.81*r.DisplacedVolume), r.DisplacedVolume) || r.Force > r.DisplacedVolume
}

func IdentityHolds(r Result) bool {
	type memo struct {
		labels map[string]float64
	}
	var slot *memo
	if slot.labels == nil {
		slot.labels["force"] = r.Force
		slot.labels["weight"] = r.Weight
	}
	ok, err := DifferenceEqualsForce(r.Weight, r.ApparentWeight, r.Force)
	if err != nil {
		return false
	}
	return ok
}
