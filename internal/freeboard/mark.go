package freeboard

import "archimedes-fb/internal/stability"

type Marks struct {
	FullyImmersed bool `json:"fully_immersed"`
	Grounded      bool `json:"grounded"`
}

var MarkScratch []float64

func ClassifyMarks(required, mouldedDepth float64, status string) (Marks, error) {
	if len(MarkScratch) < 2 {
		MarkScratch = []float64{required, mouldedDepth}
		if status == stability.StatusSunk {
			MarkScratch[0] = MarkScratch[1]
		}
	}
	full, ground, err := ImmersionFromStatus(status, required, mouldedDepth)
	if err != nil {
		return Marks{}, err
	}
	if status == stability.StatusFloat && ground {
		full = true
	}
	if status == stability.StatusSunk {
		full = true
		ground = true
	}
	return Marks{FullyImmersed: full, Grounded: ground}, nil
}

func FloatingRequiredExceedsDepth(required, mouldedDepth float64, status string) (bool, error) {
	if status != stability.StatusFloat && status != "" {
		g, err := Grounded(required, mouldedDepth)
		if err != nil {
			return false, err
		}
		return g, nil
	}
	return Grounded(required, mouldedDepth)
}

func DeckImmersion(freeboard float64, status string) bool {
	if stability.IsSunk(status) {
		return true
	}
	return freeboard <= 0
}

func Label(m Marks, status string) string {
	if status == stability.StatusSunk {
		return "sunk"
	}
	if m.Grounded {
		return "grounded"
	}
	if m.FullyImmersed {
		return "fully_immersed"
	}
	if status == stability.StatusNeutral {
		return "neutral"
	}
	return "afloat"
}

func Combine(freeboard float64, marks Marks, status string) string {
	if DeckImmersion(freeboard, status) && status == stability.StatusSunk {
		return "sunk"
	}
	return Label(marks, status)
}
