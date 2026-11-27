package water

import (
	_ "embed"
	"encoding/base64"
	"fmt"

	"mysticflow/internal/animation"
	"mysticflow/internal/svg"
)

//go:embed textures/falling-water.png
var fallingWater []byte

func drawFallingTexture(s *svg.Scene, vector bool) {
	if vector || s.Intensity == 0 {
		return
	}
	s.Draw(`<defs><image id="falling-water-texture" x="-30" y="-60" width="60" height="121" href="data:image/png;base64,%s"/></defs><g id="falling-water-textures">`, base64.StdEncoding.EncodeToString(fallingWater))
	for i := 0; i < 21; i++ {
		x := float64((i*19)%81 - 39)
		period := 3.9 + float64(i%5)*.28
		phase := float64(i) * .68
		scale := .72 + float64(i%4)*.14
		s.Draw(`<g opacity="0">`)
		s.Draw(`<animateMotion path="M%.1f 170C%.1f 240 %.1f 354 %.1f 452S%.1f 601 %.1f 705" calcMode="linear" keyPoints="0;.16;.49;1" keyTimes="0;.26;.63;1" dur="%.2fs" begin="-%.2fs" repeatCount="indefinite"/>`, 1297+x*.62, 1262+x, 1216+x*.83, 1210+x*.87, 1190+x, 1141+x*.78, period/s.Intensity, phase/s.Intensity)
		animation.Value(s, "opacity", "0;.9;.76;.64;0", period, phase)
		s.Draw(`<use href="#falling-water-texture" transform="rotate(12) scale(%.2f %.2f)"/></g>`, scale*.74, scale)
	}
	s.Draw("</g>")
}

func drawRunoff(s *svg.Scene) {
	if s.Intensity == 0 {
		return
	}
	s.Draw(`<g id="waterfall-runoff" fill="none" stroke-linecap="round">`)
	for i := 0; i < 16; i++ {
		x, y := 1138+float64((i*17)%86), 646+float64((i*13)%25)
		period := 5.7 + float64(i%6)*.61
		phase := float64(i) * .81
		s.Draw(`<g transform="translate(%.0f %.0f)"><g opacity="0">`, x, y)
		animation.Motion(s, fmt.Sprintf("M0 0q-36 %.0f %.0f %.0f", 10+float64(i%10), -112-float64(i%5)*17, 22+float64(i%7)*6), period, phase)
		animation.Value(s, "opacity", "0;.68;.42;.18;0", period, phase)
		s.Draw(`<g>`)
		animation.Transform(s, "scale", ".30;.78;1.05;1.4", period, phase)
		s.Draw(`<path d="M-22 0q7-2 16 0m3 2q11 2 25 0M-15 5q4 1 10 .5m8 1q10 1 15-.2" stroke="url(#current-glint)" stroke-width="1.2"/></g></g></g>`)
	}
	s.Draw("</g>")
}
