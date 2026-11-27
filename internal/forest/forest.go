package forest

import (
	"math"
	"mysticflow/internal/animation"
	"mysticflow/internal/svg"
)

func Terrain(s *svg.Scene) {
	s.Draw(`<path fill="url(#bank)" d="M0 258Q133 304 227 339T429 390Q512 397 563 423Q616 432 636 473Q660 478 684 514L658 547Q718 557 694 570Q630 566 629 595Q562 622 626 659Q708 683 669 709Q756 793 702 822Q619 866 544 885L0 941Z"/>
<path fill="url(#bank)" d="M1672 362V941H797Q848 787 917 798Q970 796 1033 830Q1131 839 1221 793Q1327 760 1388 727Q1304 679 1202 670Q1268 593 1325 573Q1420 508 1482 443Z"/>
<path fill="url(#bank)" d="M742 468Q789 429 812 410Q914 379 985 320L1070 296 1024 372 986 543Q960 580 911 555Q859 525 813 532L847 494Q797 490 742 484Z"/>
<path fill="#183b2d" d="M644 550q34-11 62-14t61 15q-21 15-61 7t-62-8zM1060 771q22-8 43-18 28 0 48 17-37 18-91 1z"/>
<path fill="url(#grain)" d="M0 471Q167 476 280 613T663 748L604 860H0ZM1672 524V941H820V873Q1152 865 1359 756Z"/>`)
}

func VectorDetail(s *svg.Scene) {
	s.Draw(`<defs><symbol id="crown" overflow="visible"><path d="M-1 0Q-7 0-8-3Q-7-5-5-6Q-8-7-5-10L-3-12Q-4-16 0-17Q3-16 4-13Q7-14 7-10Q10-8 7-6Q10-4 8-2Q5 1-1 0Z" fill="currentColor"/><path d="M-6-9q3-2 6-1m-4-3q2-3 5-3m0 7q3-2 5-1m-7 8q4-3 8-2" stroke="#6c9864" stroke-width=".55" opacity=".33" fill="none"/></symbol></defs>`)
	for i := 0; i < 3300; i++ {
		x, y := s.Between(0, 1672), s.Between(310, 817)
		left := x < 649 && y > 309+x*.24 && y < 650+x*.16
		right := x > 785 && x < 1050 && y > 491-(x-785)*.62 && y < 486+(x-785)*.31
		farRight := x > 1386 && y > 555-(x-1386)*.56
		if !left && !right && !farRight {
			continue
		}
		h := s.Between(6, 21) * (y / 470)
		c := []string{"#0c2226", "#123125", "#173e2c", "#204835", "#285540"}[i%5]
		s.Draw(`<g transform="translate(%.1f %.1f) scale(%.2f)" color="%s"><path d="M0 1l1-12" stroke="#16272a" stroke-width=".75"/><use href="#crown"/></g>`, x, y, h/16, c)
	}
	for i := 0; i < 150; i++ {
		x, y := s.Between(0, 1672), s.Between(660, 945)
		if (x > 630 && y < 855 && x < 1450) || (x < 690 && y > 862 && y < 915) {
			continue
		}
		w := s.Between(8, 104)
		s.Draw(`<path d="M%.0f %.0fl%.0f %.0f %.0f %.0f %.0f %.0f %.0f %.0fZ" fill="url(#stone)"/><path d="M%.0f %.0fl%.0f %.0f %.0f %.0f %.0f %.0f" fill="none" stroke="#45684a" opacity=".55"/>`, x, y, w*.2, -w*.25, w*.43, -w*.1, w*.37, w*.2, -w*.21, w*.23, x, y, w*.2, -w*.25, w*.43, -w*.1, w*.32, w*.17)
	}
	tree(s, 23, 392, 1.2)
	tree(s, 1654, 579, -1.32)
}

func Foreground(s *svg.Scene, vector bool) {
	walkingPath(s, vector)
	for i := 0; i < 157; i++ {
		x := s.Between(70, 605)
		if i%2 == 0 {
			x = s.Between(1090, 1675)
		}
		y := s.Between(824, 945)
		if x > 1090 {
			y -= (x - 1090) * .23
		}
		h := s.Between(3, 16)
		s.Draw(`<g transform="translate(%.1f %.1f)"><g><path d="M0 0q%.1f %.1f %.1f %.1fM0 0q%.1f %.1f %.1f %.1f" stroke="%s" stroke-width=".75" fill="none"/>`, x, y, h*.21, -h*.7, h*.47, -h, -h*.22, -h*.38, -h*.37, -h*.54, []string{"#365c39", "#51845c", "#69824a"}[i%3])
		if i%5 == 0 {
			s.Draw(`<circle cx="%.1f" cy="%.1f" r="1.1" fill="%s"/>`, h*.47, -h, []string{"#b68ba8", "#a286c5", "#dcadb8"}[i%3])
		}
		if i%3 == 0 {
			animation.Transform(s, "rotate", "-6;12;7;17;-6", s.Between(3, 6), s.Between(0, 6))
		}
		s.Draw("</g></g>")
	}
	for i := 0; i < 15; i++ {
		x, y := s.Between(277, 438), s.Between(737, 770)
		if i > 8 {
			x, y = s.Between(1462, 1540), s.Between(778, 803)
		}
		h := s.Between(3, 8)
		mushroom(s, x, y, h/6)
	}
	for i := 0; i < 11; i++ {
		x, y := s.Between(63, 498), s.Between(773, 841)
		if i%2 == 0 {
			x, y = s.Between(1440, 1660), s.Between(805, 919)
		}
		s.Draw(`<g transform="translate(%.1f %.1f) rotate(%.1f)" stroke="#57905c" stroke-width=".65" fill="none" opacity=".74"><path d="M0 0Q4-17 18-22"/>`, x, y, s.Between(-47, 27))
		for j := 1; j < 7; j++ {
			t := float64(j) / 7
			a, b := 4*t+14*t*t, -17*t-5*t*t
			l := 5 * math.Sin(t*math.Pi)
			s.Draw(`<path d="M%.1f %.1fq%.1f %.1f %.1f %.1fm%.1f %.1fq%.1f %.1f %.1f %.1f"/>`, a, b, -l, -l*.6, -l*1.5, -l*.8, l*1.5, l*.8, l*.5, l*.07, l*1.18, -l*.42)
		}
		s.Draw("</g>")
	}
	// A few moonlit leaves move at the tips of the existing canopy.
	for i := 0; i < 8; i++ {
		x, y := s.Between(155, 320), s.Between(176, 239)
		if i%2 == 0 {
			x, y = s.Between(1475, 1580), s.Between(164, 223)
		}
		s.Draw(`<g transform="translate(%.1f %.1f)"><path d="M0 0q14-7 26-5m-13 2q3-5 8-5-2 3-8 5m7-2q6 1 8 4-6 0-8-4" fill="#498256" stroke="#52784e" stroke-width=".5" opacity=".58">`, x, y)
		animation.Transform(s, "rotate", "-3;7;3;10;-3", s.Between(4, 9), s.Between(0, 8))
		s.Draw("</path></g>")
	}
}

func tree(s *svg.Scene, x, y, scale float64) {
	s.Draw(`<g transform="translate(%.0f %.0f) scale(%.2f %.2f)"><path fill="#030c13" d="M-11 0Q4-94-11-185L-46-242-36-247-7-214Q-13-263-28-292L-19-302Q0-274 8-231Q39-279 87-294L92-285Q34-263 15-196Q79-233 136-223L141-218Q82-223 14-171Q21-94 6 0Z"/>`, x, y, scale, math.Abs(scale))
	for i := 0; i < 730; i++ {
		cx, cy := s.Between(-86, 177), s.Between(-329, -183)
		if math.Pow((cx-22)/125, 2)+math.Pow((cy+270)/69, 2) > 1 && math.Pow((cx-113)/67, 2)+math.Pow((cy+221)/28, 2) > 1 {
			continue
		}
		r := s.Between(1, 9)
		s.Draw(`<path d="M%.1f %.1fq%.1f %.1f %.1f %.1f q%.1f %.1f %.1f %.1f" fill="%s"/>`, cx, cy, r*.4, -r, r*1.75, -r, r*.15, r*.85, -r*1.75, r, []string{"#0b211f", "#163429", "#1f4434", "#305941", "#3b6344", "#10282a"}[i%6])
	}
	s.Draw("</g>")
}

func walkingPath(s *svg.Scene, vector bool) {
	if vector {
		s.Draw(`<path d="M151 516q58 26 64 63t-37 53q-12 13-8 26" fill="none" stroke="#3c544b" stroke-width="12" opacity=".85"/>
<path d="M151 516q58 26 64 63t-37 53q-12 13-8 26" fill="none" stroke="#a1b2ac" stroke-width="2" stroke-dasharray="4 5 1 8" opacity=".4"/>`)
	}
	for _, verge := range [][2]float64{{184, 558}, {238, 576}, {244, 609}, {208, 632}, {159, 618}, {164, 654}} {
		for i := 0; i < 7; i++ {
			x, y := verge[0]+s.Between(-9, 9), verge[1]+s.Between(-4, 4)
			h := s.Between(3, 10)
			s.Draw(`<g transform="translate(%.1f %.1f)"><path d="M-3 1q4-1 8-.6" stroke="#a7d8ff" opacity=".16" fill="none"/>
<path d="M0 0q1 -%.1f 4 -%.1fM0 0q-1 -%.1f-4 -%.1f" stroke="#749669" stroke-width=".58" opacity=".71" fill="none">`, x, y, h*.7, h, h*.35, h*.62)
			if i%3 == 0 {
				animation.Transform(s, "rotate", "-5;7;-5", s.Between(3, 6), s.Between(0, 5))
			}
			s.Draw("</path></g>")
		}
	}
	for _, cap := range [][3]float64{{234, 573, .61}, {238, 571, .47}, {246, 607, .77}, {252, 610, .49}, {154, 637, .55}, {159, 635, .68}} {
		mushroom(s, cap[0], cap[1], cap[2])
	}
}

func mushroom(s *svg.Scene, x, y, scale float64) {
	s.Draw(`<g transform="translate(%.1f %.1f) scale(%.2f)"><path d="M0 0q2-3 0-7" stroke="#a8cbb4" fill="none"/><path d="M-4-6q3-8 9-1Q1-4-4-6" fill="#83c4b9"/><circle cy="-7" r="11" fill="url(#fire)" opacity=".23">`, x, y, scale)
	animation.Value(s, "opacity", ".16;.53;.16", s.Between(4, 8), s.Between(0, 8))
	s.Draw("</circle></g>")
}
