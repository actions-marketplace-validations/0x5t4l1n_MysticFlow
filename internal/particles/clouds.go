package particles

import (
	_ "embed"
	"encoding/base64"
	"fmt"

	"mysticflow/internal/animation"
	"mysticflow/internal/svg"
)

//go:embed textures/moon-cloud.png
var moonCloud []byte

func clouds(s *svg.Scene, vector bool) {
	s.Draw(`<defs>`)
	if vector {
		s.Draw(`<g id="cloud-texture" fill="url(#mist)"><ellipse cx="33" cy="31" rx="31" ry="9"/><ellipse cx="52" cy="28" rx="44" ry="12"/><ellipse cx="75" cy="24" rx="28" ry="19"/><ellipse cx="99" cy="27" rx="32" ry="12"/><ellipse cx="113" cy="34" rx="23" ry="8"/></g>`)
	} else {
		s.Draw(`<image id="cloud-texture" width="136" height="54" href="data:image/png;base64,%s"/>`, base64.StdEncoding.EncodeToString(moonCloud))
	}
	s.Draw(`</defs><g id="drifting-clouds">`)
	for _, bank := range []struct {
		x, y, scaleX, scaleY, travel, period, offset, opacity float64
	}{
		{381, 84, 1.03, .83, 115, 57, 18, .62},
		{574, 146, 1.48, 1.05, 163, 68, 27, .73},
		{753, 100, 1.19, .58, 175, 75, 23, .61},
		{846, 49, 1.25, .57, 137, 81, 33, .57},
	} {
		s.Draw(`<g transform="translate(%.0f %.0f)"><g opacity="%.2f">`, bank.x, bank.y, bank.opacity*.47)
		animation.Motion(s, fmt.Sprintf("M-30 3q%.0f -5 %.0f -3", bank.travel*.5, bank.travel), bank.period, bank.offset)
		animation.Value(s, "opacity", fmt.Sprintf("0;%.2f;%.2f;%.2f;0", bank.opacity*.77, bank.opacity, bank.opacity*.73), bank.period, bank.offset)
		s.Draw(`<use href="#cloud-texture" transform="scale(%.2f %.2f)"/></g></g>`, bank.scaleX, bank.scaleY)
	}
	s.Draw("</g>")
}
