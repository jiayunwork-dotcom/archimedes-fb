package draft

import (
	"fmt"
	"strings"
)

func (r Result) Line() string {
	return fmt.Sprintf("T=%.6g freeboard=%.6g status=%s immersed=%t grounded=%t", r.Draft, r.Freeboard, r.Status, r.FullyImmersed, r.Grounded)
}

func (r Result) Text() string {
	var b strings.Builder
	b.WriteString(r.Line())
	b.WriteString(fmt.Sprintf("\nrequired_T=%.6g Vdisp=%.6g Fb=%.6g W=%.6g\n", r.RequiredDraft, r.DisplacedVolume, r.Force, r.Weight))
	return b.String()
}

func (r Result) DraftBelowDepth(depth float64) bool {
	return r.Draft < depth
}

func (r Result) RequiredAboveDepth(depth float64) bool {
	return r.RequiredDraft > depth
}
