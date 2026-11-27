package water

import (
	"mysticflow/internal/animation"
	"mysticflow/internal/svg"
)

// The foreground stream bends around an exposed boulder outside the main river clip.
func drawForegroundStream(s *svg.Scene, vector bool) {
	if s.Intensity == 0 {
		return
	}
	s.Draw(`<g id="foreground-stream" transform="translate(0 776)">`)
	reaches := []struct {
		bed, drift string
		period     float64
	}{
		{"M242 36Q307 43 346 54Q379 49 399 40Q447 45 497 48T601 49L668 60 635 78Q563 76 509 89L435 103Q405 83 368 79Q313 61 262 65L235 63Z", "0 0;-17 2", 1.7},
		{"M236 40Q213 48 188 59T122 84L97 98 117 103 151 97 164 108 181 103Q187 84 218 77L245 62Z", "0 0;-13 6", 1.35},
		{"M175 96L196 86Q183 110 194 128L204 146 200 164H181Q184 150 172 141L174 123 160 115Z", "0 0;-2 9", 1.12},
		{"M100 109L134 106 115 120 105 134 91 147 99 152 68 164H0V145L31 147 53 139 78 139Z", "0 0;-14 5", 1.55},
	}
	for i, r := range reaches {
		s.Draw(`<defs><mask id="stream-bed-%d" maskUnits="userSpaceOnUse" x="0" y="0" width="680" height="166"><path d="%s" fill="white" filter="url(#soft)"/></mask></defs><g mask="url(#stream-bed-%d)">`, i, r.bed, i)
		for _, phase := range []float64{.15, .65} {
			s.Draw(`<g>`)
			animation.Transform(s, "translate", r.drift, r.period, phase*r.period)
			animation.Value(s, "opacity", "0;.94;0", r.period, phase*r.period)
			if vector {
				for j := 0; j < 25; j++ {
					s.Draw(`<use href="#ripple-train" transform="translate(%d %d) scale(1.15 .8)"/>`, (j*71+i*27)%675, 39+(j*31)%121)
				}
			} else {
				s.Draw(`<use href="#valley-plate" transform="translate(0 -776)"/>`)
			}
			s.Draw("</g>")
		}
		s.Draw("</g>")
	}
	s.Draw("</g>")
}
