package water

import (
	"fmt"
	"mysticflow/internal/animation"
	"mysticflow/internal/svg"
)

const river = "M570 424Q686 409 774 423Q828 454 767 485Q794 509 902 523Q905 550 992 578Q1053 611 1180 630Q1130 684 1300 716L1430 775Q1280 811 1040 836Q857 757 730 846Q637 892 481 920L0 941 0 899Q179 819 372 813Q582 885 711 781Q662 740 682 712Q590 682 585 638Q663 620 602 560Q652 542 699 544Q672 518 685 494Q641 459 570 444Z"
const fall = "M1260 209Q1288 197 1327 195C1285 229 1270 286 1256 340C1230 435 1253 540 1213 616Q1181 638 1132 669Q1118 651 1135 618C1155 541 1161 451 1186 343C1203 265 1223 222 1260 209Z"

func Defs(s *svg.Scene) {
	s.Draw(`<clipPath id="river"><path d="%s"/></clipPath><clipPath id="cascade"><path d="%s"/></clipPath>
<linearGradient id="cascade-wisp"><stop stop-color="#b7eafa" stop-opacity="0"/><stop offset=".40" stop-color="#b7eafa" stop-opacity=".45"/><stop offset=".74" stop-color="#d8f3ff" stop-opacity=".73"/><stop offset="1" stop-color="#d8f3ff" stop-opacity="0"/></linearGradient>
<mask id="reflection"><ellipse cx="684" cy="617" rx="101" ry="293" fill="url(#mist)"/></mask>`, river, fall)
}

func Base(s *svg.Scene) {
	s.Draw(`<path d="%s" fill="url(#pool)"/><path d="%s" fill="url(#fall)"/><path d="M1340 205q-30 144-55 356" stroke="#4d94b8" stroke-width="9" opacity=".4" fill="none"/>`, river, fall)
}

func Draw(s *svg.Scene, vector bool) {
	drawFallsLedge(s)
	s.Draw(`<g id="cascade-flow" clip-path="url(#cascade)" fill="none" stroke-linecap="round">`)
	drawFallingTexture(s, vector)
	for i := 0; i < 34; i++ {
		x := s.Between(-33, 54)
		duration := s.Between(3.1, 5.9)
		length := s.Between(15, 51)
		strength := s.Between(.10, .30)
		if vector {
			strength += .11
		}
		s.Draw(`<path d="M%.1f -1.4q%.1f -1 %.1f .6Q2 2 7 -1Q1 1.2 %.1f -1.4Z" fill="url(#cascade-wisp)" opacity=".19">`,
			-length, length*.24, length*.54, -length)
		phase := s.Between(0, duration)
		if s.Intensity > 0 {
			track := fmt.Sprintf("M%.1f 187C%.1f 233 %.1f 306 %.1f 365C%.1f 474 %.1f 598 %.1f 680", 1281+x, 1249+x*.87, 1232+x, 1216+x*.84, 1192+x*.72, 1192+x*.74, 1134+x)
			s.Draw(`<animateMotion path="%s" rotate="auto" dur="%.2fs" begin="-%.2fs" repeatCount="indefinite"/>`, track, duration/s.Intensity, phase/s.Intensity)
		}
		animation.Value(s, "opacity", fmt.Sprintf("0;%.2f;%.2f;0", strength, strength*.36), duration, phase)
		s.Draw("</path>")
	}
	s.Draw(`</g><g clip-path="url(#river)" fill="none" stroke-linecap="round">`)
	for i := 0; i < 300; i++ {
		x, y := s.Between(65, 1390), s.Between(415, 929)
		if i%5 == 0 {
			x, y = s.Between(0, 620), s.Between(829, 940)
		}
		length := s.Between(4, 32) * (y / 700)
		s.Draw(`<path d="M%.1f %.1fq%.1f -1 %.1f 0t%.1f 0" stroke="%s" stroke-width="%.1f" opacity=".15">`, x, y, length*.25, length*.5, length*.55, []string{"#18c9c3", "#a7d8ff", "#69b7ce"}[i%3], s.Between(.55, 1.8))
		if i%3 == 0 {
			animation.Value(s, "opacity", ".02;.28;.08;.02", s.Between(3, 8), s.Between(0, 8))
			animation.Transform(s, "translate", "0 0;10 3;0 0", s.Between(6, 12), s.Between(0, 9))
		}
		s.Draw("</path>")
	}
	drawCurrent(s)
	drawRunoff(s)
	s.Draw(`<g id="moon-reflection" mask="url(#reflection)" stroke="#dbf6ff">`)
	for i := 0; i < 112; i++ {
		x, y := s.Between(590, 782), s.Between(423, 837)
		s.Draw(`<path d="M%.1f %.1fh%.1f" stroke-width="%.1f" opacity=".54">`, x, y, s.Between(3, 32), s.Between(.6, 2))
		animation.Value(s, "opacity", ".09;.73;.25;.09", s.Between(1.8, 5), s.Between(0, 6))
		s.Draw("</path>")
	}
	s.Draw("</g></g>")
	drawForegroundStream(s, vector)
	for i := 0; i < 15; i++ {
		x, y := s.Between(1070, 1230), s.Between(604, 677)
		s.Draw(`<ellipse cx="%.1f" cy="%.1f" rx="%.1f" ry="%.1f" fill="url(#mist)" opacity=".26">`, x, y, s.Between(51, 122), s.Between(12, 39))
		period, phase := s.Between(8, 16), s.Between(0, 15)
		animation.Transform(s, "translate", "-18 5;35 -13;94 -19", period, phase)
		animation.Value(s, "opacity", "0;.46;.23;0", period, phase)
		s.Draw("</ellipse>")
	}
	for i := 0; i < 24; i++ {
		x, y := s.Between(1138, 1209), s.Between(629, 661)
		s.Draw(`<g transform="translate(%.1f %.1f)"><circle r="%.1f" fill="#cbeeff" opacity=".25">`, x, y, s.Between(.5, 1.8))
		animation.Motion(s, fmt.Sprintf("M0 0q%.1f -25 %.1f 4", s.Between(-20, 8), s.Between(-36, 16)), s.Between(1.1, 3.2), s.Between(0, 4))
		animation.Value(s, "opacity", "0;.52;0", s.Between(1.2, 2.7), s.Between(0, 4))
		s.Draw("</circle></g>")
	}
	s.Draw(`<g clip-path="url(#river)" stroke="#b5eaff" fill="none">`)
	for i := 0; i < 12; i++ {
		s.Draw(`<ellipse cx="%.1f" cy="%.1f" rx="11" ry="2" opacity=".22">`, s.Between(964, 1164), s.Between(648, 685))
		animation.Value(s, "rx", "5;23", s.Between(2, 5), s.Between(0, 5))
		animation.Value(s, "opacity", "0;.36;0", s.Between(2, 5), s.Between(0, 5))
		s.Draw("</ellipse>")
	}
	s.Draw("</g>")
}
