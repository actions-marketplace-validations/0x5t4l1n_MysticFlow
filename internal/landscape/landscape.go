package landscape

import (
	"encoding/base64"
	"math/rand"

	"mysticflow/internal/artwork"
	"mysticflow/internal/creatures"
	"mysticflow/internal/forest"
	"mysticflow/internal/lighting"
	"mysticflow/internal/mountains"
	"mysticflow/internal/particles"
	"mysticflow/internal/svg"
	"mysticflow/internal/water"
)

type Options struct {
	Width, Height, Creatures, Fireflies int
	Seed                                int64
	Intensity                           float64
	Theme, Ivory                        string
	Reference                           []byte
}

func Render(o Options) []byte {
	s := &svg.Scene{Random: rand.New(rand.NewSource(o.Seed)), Intensity: o.Intensity}
	vector := len(o.Reference) == 0
	framing := "xMidYMid slice"
	// Preserve the moon and foreground in wide wallpapers.
	if float64(o.Width)/float64(o.Height) > 1.9 {
		framing = "none"
	}
	s.Draw(`<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 1672 941" preserveAspectRatio="%s" overflow="hidden"><defs>
<clipPath id="open-sky"><path d="M280 0H1140L1093 63 1066 95 1014 88 930 114 873 162 844 200 804 206 774 205 737 231 700 226 671 246 625 244 589 223 559 215 531 191 511 159 480 170 447 148 419 94 373 82 338 88 310 46Z"/></clipPath>`, o.Width, o.Height, framing)
	lighting.Defs(s, o.Theme == "emerald")
	water.Defs(s)
	if !vector {
		artwork.Defs(s, o.Creatures > 0)
	}
	if vector {
		s.Draw(`<filter id="terrain-texture" x="0" y="0" width="1" height="1" color-interpolation-filters="sRGB">
<feTurbulence type="fractalNoise" baseFrequency=".078 .19" numOctaves="4" seed="18"/>
<feColorMatrix type="saturate" values="0"/>
<feComponentTransfer><feFuncA type="linear" slope=".32"/></feComponentTransfer>
<feBlend in2="SourceGraphic" mode="soft-light"/>
<feComposite in2="SourceAlpha" operator="in"/>
</filter>`)
	}
	s.Draw("</defs>")
	if vector {
		s.Draw(`<rect width="1672" height="941" fill="url(#sky)"/><g filter="url(#terrain-texture)">`)
		mountains.Draw(s)
		water.Base(s)
		forest.Terrain(s)
		forest.VectorDetail(s)
		s.Draw("</g>")
	} else {
		s.Draw(`<image id="valley-plate" width="1672" height="941" preserveAspectRatio="none" href="data:image/jpeg;base64,%s"/>`, base64.StdEncoding.EncodeToString(o.Reference))
	}
	if o.Theme == "emerald" {
		s.Draw(`<rect width="1672" height="941" fill="#168b68" opacity=".14"/>`)
	}
	particles.Sky(s, vector)
	mountains.Ridge(s, o.Seed)
	if !vector {
		artwork.Village(s)
	}
	particles.Fog(s)
	water.Draw(s, vector)
	if !vector {
		artwork.Boat(s)
	}
	creatures.Wildlife(s, vector)
	forest.Foreground(s, vector)
	if !vector {
		artwork.ForestLife(s)
	}
	s.Draw(`<g id="magical-bugs">`)
	if vector {
		creatures.Bugs(s, o.Creatures, o.Ivory)
	} else {
		artwork.Bugs(s, o.Creatures, o.Ivory)
	}
	s.Draw("</g>")
	particles.Foreground(s, o.Fireflies)
	s.Draw("</svg>\n")
	return []byte(s.String())
}
