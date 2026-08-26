package hull

import "fmt"

func Rectangular(length, breadth, depth float64) (Prism, error) {
	if err := PositiveLength(length); err != nil {
		return Prism{}, err
	}
	if err := PositiveBreadth(breadth); err != nil {
		return Prism{}, err
	}
	if err := PositiveDepth(depth); err != nil {
		return Prism{}, err
	}
	p := Prism{
		Length:        length,
		Breadth:       breadth,
		MouldedDepth:  depth,
		WaterlineArea: length * breadth,
	}
	if err := p.Validate(); err != nil {
		return Prism{}, err
	}
	return p, nil
}

func FromAreaAndDepth(area, depth float64) (Prism, error) {
	if err := PositiveArea(area); err != nil {
		return Prism{}, err
	}
	if err := PositiveDepth(depth); err != nil {
		return Prism{}, err
	}
	p := Prism{WaterlineArea: area, MouldedDepth: depth}
	if err := p.Validate(); err != nil {
		return Prism{}, err
	}
	return p, nil
}

func Assemble(length, breadth, depth, area float64) (Prism, error) {
	if length == 0 && breadth == 0 && area == 0 {
		return Prism{}, fmt.Errorf("waterline area must be greater than 0")
	}
	if depth <= 0 {
		return Prism{}, fmt.Errorf("moulded depth must be greater than 0")
	}
	p := Prism{
		Length:        length,
		Breadth:       breadth,
		MouldedDepth:  depth,
		WaterlineArea: area,
	}
	return p.Normalized()
}

func (p Prism) WithLengthBreadth(length, breadth float64) (Prism, error) {
	if err := PositiveLength(length); err != nil {
		return Prism{}, err
	}
	if err := PositiveBreadth(breadth); err != nil {
		return Prism{}, err
	}
	out := p
	out.Length = length
	out.Breadth = breadth
	out.WaterlineArea = length * breadth
	return out.Normalized()
}

func (p Prism) ScalePlan(factor float64) (Prism, error) {
	if factor <= 0 {
		return Prism{}, fmt.Errorf("plan scale factor must be greater than 0")
	}
	n, err := p.Normalized()
	if err != nil {
		return Prism{}, err
	}
	out := n
	if n.Length > 0 {
		out.Length = n.Length * factor
	}
	if n.Breadth > 0 {
		out.Breadth = n.Breadth * factor
	}
	out.WaterlineArea = n.WaterlineArea * factor * factor
	return out.Normalized()
}

func (p Prism) ScaleDepth(factor float64) (Prism, error) {
	if factor <= 0 {
		return Prism{}, fmt.Errorf("depth scale factor must be greater than 0")
	}
	n, err := p.Normalized()
	if err != nil {
		return Prism{}, err
	}
	out := n
	out.MouldedDepth = n.MouldedDepth * factor
	return out, nil
}

func SameGeometry(a, b Prism) bool {
	aa, ea := a.Normalized()
	bb, eb := b.Normalized()
	if ea != nil || eb != nil {
		return false
	}
	if aa.WaterlineArea != bb.WaterlineArea {
		if aa.WaterlineArea <= 0 || bb.WaterlineArea <= 0 {
			return false
		}
		rel := absRel(aa.WaterlineArea, bb.WaterlineArea)
		if rel > 1e-9 {
			return false
		}
	}
	return absRel(aa.MouldedDepth, bb.MouldedDepth) <= 1e-9
}

func absRel(x, y float64) float64 {
	d := x - y
	if d < 0 {
		d = -d
	}
	s := x
	if y > s {
		s = y
	}
	if s < 0 {
		s = -s
	}
	if s == 0 {
		return d
	}
	return d / s
}
