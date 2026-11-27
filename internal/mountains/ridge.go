package mountains

import (
	"math/rand"

	"mysticflow/internal/animation"
	"mysticflow/internal/svg"
)

// Ridge follows the grassy shoulder between the snow peaks and the waterfall cliff.
func Ridge(s *svg.Scene, seed int64) {
	rng := rand.New(rand.NewSource(seed + 713))
	s.Draw(`<g id="upper-ridge" transform="translate(760 40)">
<g fill="none" stroke-linecap="round" stroke-linejoin="round">
<path d="M114 103q12-8 27-11l13-6m4-1 13-3 11-7 14-3m10-6 16-4" stroke="#779080" stroke-width="1.35" opacity=".46"/>
<path d="m114 111 18-5 3-7 24-7m8-4 23-7 6-5m-79 40-5 9-2 17-6 10m37-43-9 12-2 11m55-43-12 7-16 4" stroke="#8fb3bc" stroke-width=".82" opacity=".43"/>
<path d="m117 114-8 16-5 26m38-50-9 7-6 16m48-41-8 8-16 5m60-33-10 5-9 1" stroke="#122e3e" stroke-width="1.6" opacity=".68"/>
<path d="M204 68q-4 5-11 7l-11 4-4 4-14 4-4 6-12 6-5 4-3 9-5 3-2 8-6 7-2 11-5 9-2 9" stroke="#8bbdc9" stroke-width=".86" opacity=".45"/>
<path d="m144 103-4 9-5 3-2 8-6 7-2 11-5 9" stroke="#c2e2e7" stroke-width=".72" stroke-dasharray="2 7 1 5" opacity=".43">`)
	animation.Value(s, "stroke-dashoffset", "0;-15", 3.7, 1.3)
	s.Draw("</path></g>")
	for _, ledge := range [][4]float64{{116, 98, 157, 80}, {162, 76, 210, 59}, {214, 56, 250, 51}, {150, 110, 185, 98}} {
		for j := 0; j < 13; j++ {
			t := rng.Float64()
			x := ledge[0] + t*(ledge[2]-ledge[0])
			y := ledge[1] + t*(ledge[3]-ledge[1]) + rng.Float64()*3
			h := .48 + rng.Float64()*.64
			s.Draw(`<g transform="translate(%.2f %.2f) scale(%.2f)" opacity=".8"><path d="m0 .6 .1-8.6" stroke="#183b40" stroke-width=".7"/><path d="m.2-8 .7 2.4-.5-.2 1.4 2.1-.9-.3 1.6 2.2-1.1-.1 1.4 1.9-2.7-.9-2 .6 1-1.6-1.2.2 1.6-2.1-1 .2 1.6-2.2-.8.2z" fill="#193e40"/><path d="m-.1-6.1-.9 1.5m.6.5-1.4 1.5m.8.7-1.7 1.3" stroke="#68908b" stroke-width=".45"/></g>`, x, y, h)
		}
	}
	s.Draw(`<g transform="translate(217 111) rotate(-17)"><ellipse rx="40" ry="6" fill="url(#mist)" opacity=".15">`)
	animation.Transform(s, "translate", "-16 2;14 -1;27 -3", 31, 11)
	animation.Value(s, "opacity", "0;.21;.12;0", 31, 11)
	s.Draw("</ellipse></g></g>")
}
