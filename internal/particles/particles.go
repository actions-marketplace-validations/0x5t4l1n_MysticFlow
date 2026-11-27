package particles

import (
	"fmt"
	"math"
	"mysticflow/internal/animation"
	"mysticflow/internal/svg"
)

func Sky(s *svg.Scene, vector bool) {
	s.Draw(`<g id="sky-motion" clip-path="url(#open-sky)" fill="#d4ecff">`)
	for i := 0; i < 2300; i++ {
		x, y := s.Between(262, 1140), s.Between(0, 332)
		r, opacity := s.Between(.27, 1.05), s.Between(.09, .43)
		if !vector {
			opacity *= .65
		}
		if i%16 != 0 {
			s.Draw(`<circle cx="%.1f" cy="%.1f" r="%.2f" opacity="%.2f"/>`, x, y, r, opacity)
			continue
		}
		s.Draw(`<circle cx="%.1f" cy="%.1f" r="%.2f" opacity="%.2f">`, x, y, r, opacity)
		animation.Value(s, "opacity", fmt.Sprintf("%.2f;%.2f;%.2f", opacity*.28, opacity*1.85, opacity*.28), s.Between(2, 8), s.Between(0, 8))
		s.Draw("</circle>")
	}
	s.Draw(`<circle cx="590" cy="88" r="122" fill="url(#moon)" opacity=".48">`)
	animation.Value(s, "opacity", ".28;.62;.28", 18, 6)
	s.Draw("</circle>")
	if vector {
		s.Draw(`<circle cx="590" cy="88" r="34" fill="#e0f4ff"/><g fill="#679ab9" opacity=".39"><path d="M574 60q13 3 11 9t9 8l10-8 8 9-4 12-9 3-2 10-12-7-3-8-11-1-5-9z"/><path d="M610 97l11-5-2 11-13 11-8-2zM563 91l10 7-2 11-6-4z"/>`)
		for i := 0; i < 100; i++ {
			dx, dy := s.Between(-30, 30), s.Between(-30, 30)
			if dx*dx+dy*dy < 920 {
				s.Draw(`<circle cx="%.1f" cy="%.1f" r="%.1f" opacity=".36"/>`, 590+dx, 88+dy, s.Between(.35, 2.9))
			}
		}
		s.Draw("</g>")
	}
	clouds(s, vector)
	for i := 0; i < 26; i++ {
		s.Draw(`<ellipse cx="%.1f" cy="%.1f" rx="%.1f" ry="%.1f" fill="url(#mist)" opacity=".14">`, s.Between(339, 1080), s.Between(75, 238), s.Between(34, 111), s.Between(4, 15))
		animation.Transform(s, "translate", "-25 0;26 4;-25 0", s.Between(35, 74), s.Between(0, 70))
		s.Draw("</ellipse>")
	}
	for i := 0; i < 2; i++ {
		s.Draw(`<path d="M0 0l37 -15" stroke="#daefff" stroke-linecap="round" opacity="0">`)
		animation.Motion(s, fmt.Sprintf("M%d %d l-620 247", 910+i*124, 34+i*37), 47+float64(i)*17, 13+float64(i)*8)
		animation.Value(s, "opacity", "0;0;0;0;0;0;0;0;0;.95;0;0;0;0;0;0;0;0;0;0;0;0;0;0;0;0;0;0;0;0;0;0;0", 47+float64(i)*17, 13+float64(i)*8)
		s.Draw("</path>")
	}
	s.Draw("</g>")
}

func Fog(s *svg.Scene) {
	s.Draw(`<g id="mountain-fog">`)
	for i := 0; i < 17; i++ {
		x := s.Between(353, 1090)
		y := 360 - math.Abs(x-716)*.17 + s.Between(-5, 37)
		s.Draw(`<g transform="translate(%.1f %.1f) rotate(%.1f)"><ellipse rx="%.1f" ry="%.1f" fill="url(#mist)" opacity=".16">`, x, y, (716-x)*.052, s.Between(45, 128), s.Between(6, 18))
		animation.Transform(s, "translate", "-32 1;39 -6;-32 1", s.Between(23, 53), s.Between(0, 48))
		animation.Value(s, "opacity", ".04;.27;.04", s.Between(15, 32), s.Between(0, 30))
		s.Draw("</ellipse></g>")
	}
	s.Draw("</g>")
}

func Foreground(s *svg.Scene, count int) {
	s.Draw(`<g id="fireflies">`)
	for i := 0; i < count; i++ {
		x := s.Between(60, 650)
		if i%3 == 0 {
			x = s.Between(1210, 1640)
		}
		y := s.Between(575, 925)
		s.Draw(`<g transform="translate(%.1f %.1f)"><g opacity=".64"><circle r="%.1f" fill="url(#fire)"/><circle r="%.1f" fill="#ffffcf"/>`, x, y, s.Between(4, 8), s.Between(.6, 1.25))
		animation.Value(s, "opacity", ".07;.85;.38;.07", s.Between(2.1, 6.2), s.Between(0, 8))
		animation.Motion(s, "M0 0q14 -24 23 -8t-23 8", s.Between(7, 17), s.Between(0, 16))
		s.Draw("</g></g>")
	}
	s.Draw("</g>")
	for i := 0; i < 12; i++ {
		s.Draw(`<g transform="translate(%.0f %.0f)"><path d="M-2 0q2-5 5-2Q2 1-2 0" fill="#76955a" opacity=".4">`, s.Between(35, 415), s.Between(205, 555))
		animation.Motion(s, "M0 0q25 28 8 55t28 70", s.Between(12, 25), s.Between(0, 23))
		animation.Value(s, "opacity", "0;.58;.35;0", s.Between(10, 22), s.Between(0, 17))
		s.Draw("</path></g>")
	}
}
