package water

import (
	"mysticflow/internal/animation"
	"mysticflow/internal/svg"
)

func drawFallsLedge(s *svg.Scene) {
	s.Draw(`<g id="waterfall-ledge" transform="translate(1060 45)">
<g stroke-linecap="round" stroke-linejoin="round" fill="none">
<path d="M97 142q13-5 24-8t19-8" stroke="#102726" stroke-width="3.4"/>
<path d="M97 140q16-5 25-8l17-7m-22 9-5-4m16-.7 3-5" stroke="#62786a" stroke-width="1.45"/>
<path d="m99 139 6-2m6-2 5-1m6-2 6-2" stroke="#acb7a0" stroke-width=".7"/>
<path d="m257 160 7-4 4-5m6-3 9-5 4-4m12-4 9-4 6-7" stroke="#afd9db" opacity=".57"/>
<path d="M309 132q-8 9-9 22t-4 19q-4 6-3 14m-2 6-2 17" stroke="#5991ab" stroke-width=".82" opacity=".61"/>
<path d="M309 132q-8 9-9 22t-4 19q-4 6-3 14" stroke="#b6dce8" stroke-width=".84" stroke-dasharray="2 9 1 5" opacity=".46">`)
	animation.Value(s, "stroke-dashoffset", "0;-17", 2.6, .9)
	s.Draw(`</path></g>`)
	for i, p := range [][3]float64{{89, 146, .92}, {109, 140, .64}, {136, 131, .78}, {146, 154, .69}, {164, 151, .83}, {178, 152, .60}, {274, 148, .53}, {319, 124, .68}} {
		s.Draw(`<g transform="translate(%.1f %.1f) scale(%.2f)"><g fill="none" stroke-linecap="round">
<path d="M0 1q5-4 9-4m-13 4q-2-3-5-4M0 1q2-6 6-9" stroke="#567950" stroke-width=".8"/>
<path d="m1-1 4 .1m-2-2 3-.3m-2-2 2-.8m-5 4-1-3m3 1-.8-3m-5 6-4-.8m10-.6 3-.8" stroke="#93a878" stroke-width=".64" opacity=".82"/>`, p[0], p[1], p[2])
		animation.Transform(s, "rotate", "-3;5;1;-3", 4.3+float64(i)*.32, float64(i)*.83)
		s.Draw("</g></g>")
	}
	s.Draw(`<g transform="translate(230 150) rotate(-12)"><ellipse rx="34" ry="3.7" fill="url(#mist)" opacity=".17">`)
	animation.Transform(s, "translate", "-9 1;7 -2;18 -3", 13, 3)
	animation.Value(s, "opacity", "0;.23;.13;0", 13, 3)
	s.Draw("</ellipse></g></g>")
}
