package stability

import (
	"fmt"
	"math"

	"archimedes-fb/internal/density"
	"archimedes-fb/internal/hull"
)

type HeelHint struct {
	RestoreLikely bool    `json:"restore_likely"`
	KB            float64 `json:"kb"`
	Radius        float64 `json:"metacentric_radius"`
	KG            float64 `json:"kg"`
	Margin        float64 `json:"margin"`
	HeelRadians   float64 `json:"heel_radians"`
	Note          string  `json:"note"`
}

func SmallHeelHint(p hull.Prism, draft, displaced, kg, heelDeg float64) (HeelHint, error) {
	n, err := p.Normalized()
	if err != nil {
		return HeelHint{}, err
	}
	if draft < 0 {
		return HeelHint{}, fmt.Errorf("draft must be greater than or equal to 0")
	}
	if displaced <= 0 {
		return HeelHint{}, fmt.Errorf("displaced volume must be greater than 0")
	}
	kb, err := n.BuoyancyCenterAboveKeel(draft)
	if err != nil {
		return HeelHint{}, err
	}
	radius, err := n.MetacentricRadius(displaced)
	if err != nil {
		return HeelHint{}, err
	}
	if kg < 0 {
		return HeelHint{}, fmt.Errorf("center of gravity height must be greater than or equal to 0")
	}
	if kg == 0 {
		kg = kb
	}
	margin := kb + radius - kg
	heel := heelDeg * math.Pi / 180.0
	if math.Abs(heelDeg) > 10 {
		return HeelHint{}, fmt.Errorf("small heel hint only; heel must stay within 10 degrees")
	}
	likely := margin > 0 || density.RelativelyEqual(margin, 0)
	note := "small heel restoring sign from vertical centers only"
	if !likely {
		note = "small heel may grow; vertical centers do not restore"
	}
	return HeelHint{
		RestoreLikely: likely,
		KB:            kb,
		Radius:        radius,
		KG:            kg,
		Margin:        margin,
		HeelRadians:   heel,
		Note:          note,
	}, nil
}

func OptionalHeel(p hull.Prism, draft, displaced, kg, heelDeg float64) (HeelHint, error) {
	if kg == 0 && heelDeg == 0 {
		return HeelHint{Note: "no small heel request"}, nil
	}
	return SmallHeelHint(p, draft, displaced, kg, heelDeg)
}

func HeelMomentSign(margin, heelRad float64) int {
	if density.RelativelyEqual(heelRad, 0) {
		return 0
	}
	if margin > 0 {
		return -1
	}
	if margin < 0 {
		return 1
	}
	return 0
}

func RejectLargeHeel(deg float64) error {
	if math.Abs(deg) > 10 {
		return fmt.Errorf("large heel and GZ curves are out of scope")
	}
	return nil
}
