package creatures

import (
	"fmt"
	"mysticflow/internal/animation"
	"mysticflow/internal/svg"
)

func Bugs(s *svg.Scene, count int, ivory string) {
	s.Draw(`<defs><symbol id="carapace" overflow="visible"><path d="M-5 1Q-7-5-1-6Q4-6 5-1Q4 4-2 4Z" fill="url(#shell)" stroke="#193733" stroke-width=".6"/><path d="M-4 2Q-2-2 1-4" fill="none" stroke="%s" stroke-width=".7"/><ellipse cx="4" cy="-1.2" rx="2.6" ry="2.5" fill="%s"/></symbol></defs>`, ivory, ivory)
	perches := [][2]float64{{232, 555}, {158, 644}, {1493, 788}, {612, 723}, {173, 597}, {987, 838}}
	for i := 0; i < count; i++ {
		kind := i % 5
		x, y := s.Between(130, 620), s.Between(683, 868)
		size := s.Between(.56, 1.16)
		path := "M0 0q11-6 23-3l0 0q-11 7-23 3"
		duration := s.Between(13, 32)
		switch kind {
		case 0:
			x, y = perches[(i/5)%len(perches)][0]+s.Between(-11, 11), perches[(i/5)%len(perches)][1]+s.Between(-4, 4)
			path = "M0 0q8-4 16-5l0 0q-6 4-16 5"
		case 1:
			y -= 75
			switch i / 5 {
			case 0:
				x, y, size = 204, 580, .59
			case 1:
				x, y, size = 249, 621, .52
			}
			path = "M0 0c-18-40 15-67 34-48q4 4 0 5l0 0c-27-14-4 53-34 43"
		case 2:
			x, y = s.Between(1350, 1610), s.Between(820, 905)
			if i == 2 {
				x, y, size = 255, 604, .65
			}
		case 3:
			x, y = s.Between(810, 1050), s.Between(653, 700)
			path = "M0 0q39-18 64-4q-29 14-64 4"
			if i == 3 {
				x, y, size = 681, 664, .59
				path = "M0 0q13-8 27-3q-13 7-27 3"
			}
		case 4:
			x, y = 35+s.Between(-8, 8), s.Between(210, 340)
			if i%2 == 0 {
				x, y = 1600+s.Between(-3, 15), s.Between(338, 471)
			}
			path = "M0 0q2-16 7-29q3 16-7 29"
		}
		rare := i == count-1
		if rare {
			kind, x, y, size, duration = 1, 987, 855, 1.65, 43
			path = "M0 0q24-35 58-25t62 6q-36 22-120 19"
		}
		s.Draw(`<g transform="translate(%.1f %.1f)"><g>`, x, y)
		phase := s.Between(0, duration)
		if rare {
			phase = 10
		}
		if kind == 0 || (kind == 1 && !rare) {
			animation.RestingMotion(s, path, duration, phase)
		} else {
			animation.Motion(s, path, duration, phase)
		}
		s.Draw(`<g transform="scale(%.2f)"><g>`, size)
		if rare {
			animation.Value(s, "opacity", "0;.9;1;.78;0;0;0;0;0", duration, phase)
		}
		if kind == 3 {
			s.Draw(`<ellipse cy="3" rx="10" ry="2" fill="none" stroke="#a7d8ff" stroke-width=".55" opacity=".42">`)
			animation.Value(s, "rx", "4;14", 2.9, phase)
			animation.Value(s, "opacity", ".64;0", 2.9, phase)
			s.Draw(`</ellipse><ellipse cy="4" rx="4" ry="1.3" fill="#a7d8ff" opacity=".25"/>`)
		}
		if kind == 1 {
			for j := 0; j < 2; j++ {
				sign := 1 - 2*j
				s.Draw(`<g transform="scale(1 %d)"><path d="M-1 0Q-12-4-10-11Q-5-13 1-2Z" fill="url(#wing)" stroke="%s" stroke-width=".35">`, sign, ivory)
				animation.Transform(s, "scale", "1 1;1 .25;1 1", s.Between(.2, .35), float64(j)*.055)
				s.Draw(`</path></g>`)
			}
			for j := 1; j <= 4; j++ {
				s.Draw(`<circle cx="%d" cy="%d" r="%.2f" fill="url(#fire)" opacity=".42">`, -6-j*4, j%3, 3-float64(j)*.32)
				animation.Value(s, "opacity", "0;.65;0", 1.8, float64(j)*.29)
				s.Draw("</circle>")
			}
		} else {
			for j := 0; j < 6; j++ {
				side := 1 - 2*(j%2)
				k := float64(j/2)*2 - 4
				s.Draw(`<path d="M%.1f %dl%.1f %d %.1f %d" stroke="%s" stroke-width=".55" fill="none">`, k, side, k*.45-1, side*2, -1.2, side*2, ivory)
				animation.Transform(s, "rotate", "-12;14;-12", s.Between(.45, .77), float64(j)*.14)
				s.Draw("</path>")
			}
		}
		s.Draw(`<g><use href="#carapace"/><path d="M4-2Q4-6 7-7M6-2q2-3 4-2" stroke="%s" stroke-width=".6" fill="none">`, ivory)
		animation.Transform(s, "rotate", "-6 5 -2;16 5 -2;-6 5 -2", 3.1, phase)
		s.Draw(`</path><ellipse cx="5.7" cy="-1.5" rx=".6" ry=".61" fill="#122922">`)
		animation.Value(s, "ry", ".61;.61;.1;.61;.61;.61;.61;.61;.61", s.Between(3.5, 8.2), phase)
		s.Draw("</ellipse>")
		if rare {
			s.Draw(`<ellipse cy="-9" rx="4.2" ry="1.4" transform="rotate(-13 0 -9)" fill="none" stroke="%s" stroke-width=".72"/><circle r="12" fill="url(#fire)" opacity=".36"/>`, ivory)
		}
		if kind == 2 {
			s.Draw(`<circle cx="-2" cy="-2" r="7" fill="#55efff" opacity=".13" filter="url(#soft)">`)
			animation.Value(s, "opacity", ".13;.67;.13", s.Between(3, 7), phase)
			s.Draw("</circle>")
		}
		animation.Transform(s, "scale", "1 1;1 1.08;1 1", s.Between(1.5, 3.1), phase)
		s.Draw("</g></g></g></g></g>")
	}
}

func Wildlife(s *svg.Scene, vector bool) {
	for i := 0; vector && i < 3; i++ {
		x, y := float64(819+i*16), float64(550-i*3)
		s.Draw(`<g transform="translate(%.0f %.0f) scale(%.2f)"><g><path d="M-9-2q-3-6 4-8l9 1 4-2 2 4-3 4-9 1Z" fill="#826950" stroke="#352e2c" stroke-width=".5"/><g><path d="M5-7 9-15 10-20 13-18 16-18 16-15 12-14 9-6Z" fill="#9d846a"/><path d="m10-19-2-4 4 2 3-3-1 5" fill="#72604f"/><path d="M11-17h1" stroke="#2e2928" stroke-width=".7"/>`, x, y, .53+float64(i)*.16)
		animation.Transform(s, "rotate", "0 7 -7;4 7 -7;68 7 -7;64 7 -7;65 7 -7;0 7 -7;0 7 -7", 17+float64(i)*4, float64(i)*3)
		s.Draw("</g>")
		for j := 0; j < 4; j++ {
			k := -7 + j*4
			s.Draw(`<path d="M%d-4l1 5-1 4" stroke="#856e57" fill="none" stroke-width=".9">`, k)
			animation.Transform(s, "rotate", fmt.Sprintf("-4 %d -4;16 %d -4;-13 %d -4;-4 %d -4;-4 %d -4;-4 %d -4", k, k, k, k, k, k), 4.2, float64(j)*.4)
			s.Draw("</path>")
		}
		animation.RestingMotion(s, "M0 0q3-1 7-1l0 0q-4 1-7 1", 27+float64(i)*9, float64(i)*3)
		s.Draw("</g></g>")
	}
	s.Draw(`<g clip-path="url(#river)">`)
	for i := 0; i < 7; i++ {
		s.Draw(`<g transform="translate(%.0f %.0f)"><path d="M-5 0Q0-3 4 0Q0 3-5 0l-3 2v-4z" fill="#83d0d1" opacity=".24">`, s.Between(772, 1160), s.Between(650, 706))
		animation.Motion(s, "M0 0q28-11 43 3q-23 14-43-3", s.Between(9, 19), s.Between(0, 21))
		animation.Value(s, "opacity", ".12;.31;.12", 4.8, s.Between(0, 5))
		s.Draw("</path></g>")
	}
	s.Draw("</g>")
	for i := 0; vector && i < 3; i++ {
		s.Draw(`<g transform="translate(%.0f %.0f)"><path d="M0 0Q-6-9-6-3Q-5 1 0 0Q6-9 6-3Q5 1 0 0" fill="#c9a9d4" opacity=".68">`, s.Between(1360, 1552), s.Between(727, 818))
		animation.Value(s, "d", "M0 0Q-6-9-6-3Q-5 1 0 0Q6-9 6-3Q5 1 0 0;M0 0Q-3-4-3-1Q-2 1 0 0Q3-4 3-1Q2 1 0 0;M0 0Q-6-9-6-3Q-5 1 0 0Q6-9 6-3Q5 1 0 0", .36, float64(i)*.12)
		animation.Motion(s, "M0 0q32-27 46-10q-13 29-46 10", s.Between(9, 15), s.Between(0, 10))
		s.Draw("</path></g>")
	}
	s.Draw(`<g transform="translate(709 180)"><g opacity=".64"><path d="M-3 2q-2-3-1-5l1 1 1-1h4l1 1 1-1q1 2-1 5l-3 2Z" fill="#182a37"/>`)
	for _, side := range []int{-1, 1} {
		s.Draw(`<g transform="scale(%d 1)"><path d="M2 0q5-5 13-1l2 2-4-1 1 2-4-1-2 1-6 1Z" fill="#1a2f40">`, side)
		animation.Transform(s, "scale", "1 1;1 .45;1 1;1 1;1 1", 1.7, 0)
		s.Draw("</path></g>")
	}
	s.Draw(`<path d="M-2-1h1m2 0h1" stroke="#e3d0a1" stroke-width=".45"/>`)
	animation.Motion(s, "M0 0Q76-18 143 23Q62 50 0 0", 83, 20)
	animation.Value(s, "opacity", "0;.68;.58;0;0;0;0;0", 83, 20)
	s.Draw("</g></g>")
	for i := 0; i < 3; i++ {
		s.Draw(`<g transform="translate(%d %d)"><path d="M-9-1Q-4-3-1-1l2-1Q5-3 10-1Q4 0 2 2L-2 2Q-5 0-9-1Z" fill="#0b2335" stroke="#8cb4cc" stroke-width=".3" opacity=".62">`, 520+i*19, 143+i*7)
		animation.Value(s, "d", "M-9-1Q-4-3-1-1l2-1Q5-3 10-1Q4 0 2 2L-2 2Q-5 0-9-1Z;M-9-5Q-4-4-1-1l2-1Q5-6 10-5Q4-1 2 2L-2 2Q-5-1-9-5Z;M-9-1Q-4-3-1-1l2-1Q5-3 10-1Q4 0 2 2L-2 2Q-5 0-9-1Z", s.Between(.9, 1.7), float64(i)*.23)
		animation.Motion(s, "M0 0Q140-57 314 4Q140 30 0 0", s.Between(60, 71), float64(i)*1.3)
		s.Draw("</path></g>")
	}
}
