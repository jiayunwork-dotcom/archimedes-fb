package stability

import "fmt"

func (h HeelHint) Line() string {
	return fmt.Sprintf("restore=%t KB=%.6g radius=%.6g KG=%.6g margin=%.6g", h.RestoreLikely, h.KB, h.Radius, h.KG, h.Margin)
}

func StatusLine(status string, force, weight float64) string {
	return fmt.Sprintf("status=%s Fb=%.6g W=%.6g", status, force, weight)
}

func (m Machine) Line() string {
	st, err := m.Status()
	if err != nil {
		return err.Error()
	}
	return fmt.Sprintf("body_rho=%.6g fluid_rho=%.6g status=%s mass=%.6g", m.Body.Density, m.Fluid.Density, st, m.Body.Mass)
}
