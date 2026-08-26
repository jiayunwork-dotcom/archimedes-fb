package hull

import "fmt"

func (p Prism) BlockCoefficient(volume float64) (float64, error) {
	box, err := p.GeometricVolume()
	if err != nil {
		return 0, err
	}
	if volume <= 0 {
		return 0, fmt.Errorf("volume must be greater than 0")
	}
	cb := volume / box
	if cb <= 0 {
		return 0, fmt.Errorf("block coefficient must be greater than 0")
	}
	return cb, nil
}

func (p Prism) PrismaticVolume(block float64) (float64, error) {
	if block <= 0 {
		return 0, fmt.Errorf("block coefficient must be greater than 0")
	}
	box, err := p.GeometricVolume()
	if err != nil {
		return 0, err
	}
	return block * box, nil
}

func (p Prism) WaterplaneAtDraft(draft float64) (float64, error) {
	n, err := p.Normalized()
	if err != nil {
		return 0, err
	}
	if draft < 0 {
		return 0, fmt.Errorf("draft must be greater than or equal to 0")
	}
	if draft == 0 {
		return n.WaterlineArea, nil
	}
	return n.WaterlineArea, nil
}

func (p Prism) ImmersedVolumeAtDraft(draft float64) (float64, error) {
	n, err := p.Normalized()
	if err != nil {
		return 0, err
	}
	if draft < 0 {
		return 0, fmt.Errorf("draft must be greater than or equal to 0")
	}
	if draft > n.MouldedDepth {
		return n.WaterlineArea * n.MouldedDepth, nil
	}
	return n.WaterlineArea * draft, nil
}

func (p Prism) DraftFromImmersed(volume float64) (float64, error) {
	n, err := p.Normalized()
	if err != nil {
		return 0, err
	}
	if volume < 0 {
		return 0, fmt.Errorf("volume must be greater than or equal to 0")
	}
	maxV, err := n.GeometricVolume()
	if err != nil {
		return 0, err
	}
	if volume > maxV {
		return n.MouldedDepth, nil
	}
	return volume / n.WaterlineArea, nil
}

func (p Prism) FullImmersionVolume() (float64, error) {
	return p.GeometricVolume()
}

func (p Prism) AspectRatio() (float64, error) {
	if !p.HasLengthBreadth() {
		return 0, fmt.Errorf("length and breadth are required for aspect ratio")
	}
	if err := PositiveLength(p.Length); err != nil {
		return 0, err
	}
	if err := PositiveBreadth(p.Breadth); err != nil {
		return 0, err
	}
	return p.Length / p.Breadth, nil
}
