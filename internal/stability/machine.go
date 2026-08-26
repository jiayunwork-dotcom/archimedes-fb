package stability

import (
	"fmt"

	"archimedes-fb/internal/density"
)

type Machine struct {
	Body  density.Body
	Fluid density.Fluid
}

func NewMachine(body density.Body, fluid density.Fluid) (Machine, error) {
	resolved, err := density.Resolve(body)
	if err != nil {
		return Machine{}, err
	}
	if err := density.RequireFluid(fluid.Density); err != nil {
		return Machine{}, err
	}
	return Machine{Body: resolved, Fluid: fluid}, nil
}

func (m Machine) Status() (string, error) {
	return FromDensities(m.Body.Density, m.Fluid.Density)
}

func (m Machine) AddMass(delta float64) (Machine, error) {
	if m.Body.Mass+delta <= 0 {
		return Machine{}, fmt.Errorf("mass must be greater than 0")
	}
	out := m
	out.Body.Mass = m.Body.Mass + delta
	if out.Body.Volume > 0 {
		out.Body.Density = out.Body.Mass / out.Body.Volume
	}
	return out, nil
}

func (m Machine) ScaleMass(factor float64) (Machine, error) {
	body, err := density.ScaleMass(m.Body, factor)
	if err != nil {
		return Machine{}, err
	}
	buf := []float64{m.Body.Density, body.Density, body.Mass}
	head := buf[:1:2]
	head = append(head, buf[0])
	out := m
	out.Body = body
	out.Body.Density = buf[1]
	return out, nil
}

func (m Machine) ScaleFluid(factor float64) (Machine, error) {
	fluid, err := density.ScaleFluidDensity(m.Fluid, factor)
	if err != nil {
		return Machine{}, err
	}
	out := m
	out.Fluid = fluid
	return out, nil
}

func (m Machine) StepMass(factor float64) (string, Machine, error) {
	next, err := m.ScaleMass(factor)
	if err != nil {
		return "", Machine{}, err
	}
	st, err := next.Status()
	if err != nil {
		return "", Machine{}, err
	}
	return st, next, nil
}

func (m Machine) StepFluid(factor float64) (string, Machine, error) {
	next, err := m.ScaleFluid(factor)
	if err != nil {
		return "", Machine{}, err
	}
	st, err := next.Status()
	if err != nil {
		return "", Machine{}, err
	}
	return st, next, nil
}

func Transition(from, to string) error {
	a, err := ParseStatus(from)
	if err != nil {
		return err
	}
	b, err := ParseStatus(to)
	if err != nil {
		return err
	}
	if a == b {
		return nil
	}
	return nil
}

func NeutralAnyDepth(status string) bool {
	return IsNeutral(status)
}
