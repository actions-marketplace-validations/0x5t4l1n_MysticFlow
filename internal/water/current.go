package water

import (
	"fmt"

	"mysticflow/internal/animation"
	"mysticflow/internal/svg"
)

func drawCurrent(s *svg.Scene) {
	if s.Intensity == 0 {
		return
	}
	s.Draw(`<defs>
<linearGradient id="current-glint" gradientUnits="userSpaceOnUse" x1="-29" x2="29"><stop stop-color="#79c3d9" stop-opacity="0"/><stop offset=".32" stop-color="#9de4ef" stop-opacity=".56"/><stop offset=".63" stop-color="#d2f5ff" stop-opacity=".9"/><stop offset="1" stop-color="#79c3d9" stop-opacity="0"/></linearGradient>
<g id="ripple-train" stroke="url(#current-glint)" stroke-linecap="round" fill="none">
<path d="M-27 0q7 1.2 14 .2t13 .2m4 .3q5 .4 11-.2t12 .2M-25 7q10 .9 17-.2m5 1q11 1.3 23 .4" stroke-width="1.3"/>
<path d="M-18-4q10 .7 19-.1m4 .3q8 1.1 18 .2M-13 3q7 1 13 .4t10 0M4 12q9 .7 18-.2" stroke-width=".75" opacity=".74"/>
</g></defs><g id="river-current">`)
	tracks := []struct {
		x, y, dx, dy, scale, opacity float64
		count                        int
	}{
		{679, 449, 26, 83, .47, .63, 5},
		{676, 569, 48, 139, .74, .68, 9},
		{757, 573, 93, 142, 1.11, .49, 8},
		{1044, 648, -124, 106, 1.57, .55, 11},
		{970, 702, -119, 121, 1.80, .46, 9},
		{311, 831, -167, 68, 1.32, .57, 7},
	}
	for _, track := range tracks {
		for i := 0; i < track.count; i++ {
			x := track.x + float64((i*29)%67-33)
			y := track.y + float64((i*13)%24-12)
			period := 8. + float64(i%4)*1.15 + 3.8/track.scale
			phase := float64(i) * 1.63
			crest := track.opacity * (.73 + .09*float64(i%4))
			s.Draw(`<g transform="translate(%.1f %.1f)"><g opacity="0">`, x, y)
			animation.Motion(s, fmt.Sprintf("M0 0q%.1f %.1f %.1f %.1f", track.dx*.26, track.dy*.63, track.dx, track.dy), period, phase)
			animation.Value(s, "opacity", fmt.Sprintf("0;%.2f;%.2f;0", crest, crest*.66), period, phase)
			s.Draw(`<g transform="scale(%.2f)">`, track.scale)
			animation.Transform(s, "scale", fmt.Sprintf("%.2f;%.2f;%.2f", track.scale*(.61+.05*float64(i%4)), track.scale*.9, track.scale*(1.09+.07*float64(i%3))), period, phase)
			s.Draw(`<use href="#ripple-train"/></g></g></g>`)
		}
	}
	s.Draw("</g>")
}
