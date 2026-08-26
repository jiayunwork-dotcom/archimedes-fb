package freeboard

import "fmt"

func (m Marks) Line() string {
	return fmt.Sprintf("fully_immersed=%t grounded=%t", m.FullyImmersed, m.Grounded)
}

func Describe(freeboard float64, m Marks, status string) string {
	return fmt.Sprintf("freeboard=%.6g marks=%s label=%s", freeboard, m.Line(), Combine(freeboard, m, status))
}

func TableRow(depth, draft, fb float64, m Marks) string {
	return fmt.Sprintf("%.6g\t%.6g\t%.6g\t%t\t%t", depth, draft, fb, m.FullyImmersed, m.Grounded)
}
