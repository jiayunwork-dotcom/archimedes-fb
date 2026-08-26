package hull

import "fmt"

func (p Prism) Line() string {
	n, err := p.Normalized()
	if err != nil {
		return err.Error()
	}
	v, err := n.GeometricVolume()
	if err != nil {
		return err.Error()
	}
	return fmt.Sprintf("Awl=%.6g D=%.6g Vgeom=%.6g L=%.6g B=%.6g", n.WaterlineArea, n.MouldedDepth, v, n.Length, n.Breadth)
}

func (c Case) Line() string {
	return fmt.Sprintf("name=%s rho=%.6g V=%.6g m=%.6g rhof=%.6g Awl=%.6g D=%.6g", c.Name, c.Density, c.Volume, c.Mass, c.FluidDensity, c.WaterlineArea, c.MouldedDepth)
}

func (p Prism) HydrostaticLine(draft float64) (string, error) {
	n, err := p.Normalized()
	if err != nil {
		return "", err
	}
	vol, err := n.ImmersedVolumeAtDraft(draft)
	if err != nil {
		return "", err
	}
	kb, err := n.BuoyancyCenterAboveKeel(draft)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("T=%.6g Vdisp=%.6g KB=%.6g", draft, vol, kb), nil
}
