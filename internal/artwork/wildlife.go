package artwork

import (
	"mysticflow/internal/animation"
	"mysticflow/internal/svg"
)

func Bugs(s *svg.Scene, count int, ivory string) {
	habitats := []struct {
		x, y float64
		name string
	}{
		{218, 556, "moth"}, {240, 602, "beetle"}, {179, 611, "butterfly"}, {157, 641, "beetle"},
		{251, 562, "butterfly"}, {410, 715, "beetle"}, {289, 678, "moth"}, {685, 676, "beetle"},
		{580, 747, "butterfly"}, {1378, 757, "moth"}, {1498, 805, "beetle"}, {1446, 812, "butterfly"},
		{1558, 842, "beetle"}, {1620, 775, "moth"}, {985, 831, "beetle"}, {1210, 832, "butterfly"},
		{824, 550, "moth"}, {445, 779, "beetle"}, {331, 574, "butterfly"}, {1547, 732, "moth"},
	}
	for i := 0; i < count; i++ {
		p := habitats[i%len(habitats)]
		x, y := p.x+s.Between(-7, 7), p.y+s.Between(-5, 5)
		w := s.Between(3.9, 6.2)
		t := s.Between(11, 25)
		phase := s.Between(0, t)
		s.Draw(`<g transform="translate(%.2f %.2f)"><g opacity=".8">`, x, y)
		if p.name == "beetle" {
			animation.RestingMotion(s, "M0 0q6-3 10-2q-4 4-10 2", t, phase)
		} else {
			animation.RestingMotion(s, "M0 0q-8-11 6-17q15-8 19-2q-5 9-25 19", t, phase)
		}
		s.Draw(`<ellipse rx="5" ry="3.5" fill="url(#fire)" opacity=".31">`)
		animation.Value(s, "opacity", ".11;.46;.23;.11", t*.39, phase)
		s.Draw(`</ellipse><g>`)
		if p.name != "beetle" {
			animation.Transform(s, "scale", "1 1;.47 .92;1 1", s.Between(.27, .43), phase)
		} else {
			animation.Transform(s, "rotate", "-4;3;-4", s.Between(.85, 1.3), phase)
		}
		sprite(s, p.name, -w*.5, -w*.62, w, w*.82)
		s.Draw(`</g><circle cx="1.4" cy="-1.6" r=".43" fill="%s" opacity=".45"/></g></g>`, ivory)
	}
}

func ForestLife(s *svg.Scene) {
	s.Draw(`<g clip-path="url(#fox-cover)" opacity=".54">`)
	sprite(s, "fox", 323, 717, 26, 15)
	s.Draw(`</g><g transform="translate(526 610)" opacity=".53"><g>`)
	animation.RestingMotion(s, "M0 0q3-2 7-2q-3 2-7 2", 40, 6)
	animation.Value(s, "opacity", ".42;.87;.73;.42", 37, 5)
	s.Draw(`<ellipse cy="0" rx="10.3" ry="2" fill="#02151a" opacity=".55"/>`)
	sprite(s, "deer", -9, -16, 18, 16.5)
	s.Draw(`</g></g><g transform="translate(251 599)" opacity=".7"><g>`)
	animation.Value(s, "opacity", ".12;.28;.79;.43;.12", 39, 6)
	animation.Transform(s, "translate", "0 0;2 -1;0 0", 4.4, 1)
	sprite(s, "spirit", -3, -7, 6, 7)
	s.Draw(`</g></g><g transform="translate(236 581)"><path d="M1 5v-12l-4-2" stroke="#493f33" stroke-width=".9" fill="none"/><circle cx="-3" cy="-7" r="5" fill="url(#fire)" opacity=".32"/><path d="M-4-8h2v3h-2z" fill="#edd09b" opacity=".74"/></g>`)
}
