package artwork

import (
	"embed"
	"encoding/base64"

	"mysticflow/internal/animation"
	"mysticflow/internal/svg"
)

//go:embed sprites/*.png
var sprites embed.FS

var names = []string{
	"boat",
	"oar", "village", "beetle", "moth", "butterfly", "spirit", "deer", "fox",
}

func Defs(s *svg.Scene, bugs bool) {
	for _, name := range names {
		if !bugs && (name == "beetle" || name == "moth" || name == "butterfly") {
			continue
		}
		data, err := sprites.ReadFile("sprites/" + name + ".png")
		if err != nil {
			panic(err)
		}
		s.Draw(`<image id="art-%s" width="100" height="100" preserveAspectRatio="none" href="data:image/png;base64,%s"/>`,
			name, base64.StdEncoding.EncodeToString(data))
	}
	s.Draw(`<radialGradient id="amber-sprite-light"><stop stop-color="#fff0c9" stop-opacity=".8"/><stop offset=".25" stop-color="#ffd195" stop-opacity=".42"/><stop offset="1" stop-color="#df9e5a" stop-opacity="0"/></radialGradient>
<linearGradient id="village-ground" x1="0" y1=".15" x2=".28" y2="1"><stop offset=".54" stop-color="white"/><stop offset=".81" stop-color="white" stop-opacity=".77"/><stop offset="1" stop-color="white" stop-opacity="0"/></linearGradient>
<radialGradient id="ground-contact"><stop stop-color="#010b13" stop-opacity=".87"/><stop offset=".55" stop-color="#010b13" stop-opacity=".52"/><stop offset="1" stop-color="#010b13" stop-opacity="0"/></radialGradient>
<filter id="hull-grade" x="-.08" y="-.12" width="1.16" height="1.24" color-interpolation-filters="sRGB"><feComponentTransfer><feFuncR type="linear" slope=".75" intercept=".026"/><feFuncG type="linear" slope=".91" intercept=".050"/><feFuncB type="linear" slope=".92" intercept=".073"/></feComponentTransfer></filter>
<filter id="village-grade" x="-.03" y="-.06" width="1.06" height="1.12" color-interpolation-filters="sRGB"><feGaussianBlur stdDeviation=".40"/><feComponentTransfer><feFuncR type="linear" slope=".64" intercept=".045"/><feFuncG type="linear" slope=".80" intercept=".085"/><feFuncB type="linear" slope=".88" intercept=".119"/></feComponentTransfer></filter>
<filter id="water-reflection-soft" x="-.14" width="1.28" color-interpolation-filters="sRGB"><feGaussianBlur stdDeviation=".90 .33"/></filter>
<linearGradient id="hull-reflection-fade" x2="0" y2="1"><stop stop-color="white" stop-opacity=".77"/><stop offset=".42" stop-color="white" stop-opacity=".57"/><stop offset="1" stop-color="white" stop-opacity="0"/></linearGradient>
<mask id="hull-reflection-edge"><rect x="-19" y="2.6" width="38" height="7" fill="url(#hull-reflection-fade)"/></mask>
<linearGradient id="wake-fade" gradientUnits="userSpaceOnUse" x1="0" y1="0" x2="0" y2="22"><stop stop-color="#a6dce5" stop-opacity=".52"/><stop offset=".58" stop-color="#96cfdb" stop-opacity=".27"/><stop offset="1" stop-color="#96cfdb" stop-opacity="0"/></linearGradient>
<mask id="village-ledge"><rect x="0" y="0" width="94" height="54" fill="url(#village-ground)"/></mask>
<clipPath id="boat-channel"><path d="M695 427Q721 416 767 430L785 447 767 465 770 486Q784 519 809 539L815 551Q872 562 1000 612L1150 652 1162 729 1120 755 1086 763 1079 784 1123 793 1086 819Q1008 809 990 792L924 788 850 797 753 822 708 752 707 720 670 682 657 644 663 590 749 570 766 553 754 534 683 540 677 498 657 449Z"/></clipPath>
<clipPath id="fox-cover"><path d="M300 698H370V729l-13-2-10 4-7-2-11 5-13-2-16 4Z"/></clipPath>`)
}

func sprite(s *svg.Scene, name string, x, y, w, h float64) {
	s.Draw(`<use href="#art-%s" transform="translate(%.2f %.2f) scale(%.4f %.4f)"/>`, name, x, y, w/100, h/100)
}

func Boat(s *svg.Scene) {
	const duration, phase = 134., 14.
	s.Draw(`<g id="sprite-rowboat" clip-path="url(#boat-channel)"><g transform="translate(916 720)"><g opacity=".88">`)
	animation.Motion(s, "M0 0C-32-28-78-72-104-107S-120-157-134-182C-151-207-176-243-193-288", duration, phase)
	if s.Intensity > 0 {
		s.Draw(`<animate attributeName="opacity" values="0;.97;.95;.61;0;0" keyTimes="0;.065;.56;.83;.96;1" dur="%.2fs" begin="-%.2fs" repeatCount="indefinite"/>`, duration/s.Intensity, phase/s.Intensity)
	}
	s.Draw(`<g transform="scale(6.94)">`)
	if s.Intensity > 0 {
		s.Draw(`<animateTransform attributeName="transform" type="scale" values="7.12;6.64;1.48;.72;.34;.12" keyTimes="0;.28;.50;.65;.83;1" dur="%.2fs" begin="-%.2fs" repeatCount="indefinite"/>`, duration/s.Intensity, phase/s.Intensity)
	}
	s.Draw(`<ellipse rx="16" ry="1.25" cy="1.0" fill="url(#ground-contact)" opacity=".52"/>
<g mask="url(#hull-reflection-edge)" opacity=".18"><g filter="url(#water-reflection-soft)" transform="translate(0 2.8) scale(1 -.47)">`)
	sprite(s, "boat", -17, -10.8, 34, 11.6)
	s.Draw(`</g></g><ellipse cx="15" cy="4" rx="3.1" ry="1.1" fill="url(#amber-sprite-light)" opacity=".39"/>
<g fill="none" stroke="#b1e6eb" stroke-linecap="round">
<path d="M10 1q6 1 13 1t12 3M12 2q4 2 9 4t10 4" stroke="url(#wake-fade)" stroke-width=".20" stroke-dasharray="2.7 1.6 .5 1.4" opacity=".37">`)
	animation.Value(s, "stroke-dashoffset", "0;-12", 3.1, .7)
	s.Draw("</path>")
	for i, x := range []int{-15, 15} {
		s.Draw(`<path transform="translate(%d 2)" d="M-2 .4q2 .8 4 .1m.7-.1 1-.3" opacity=".15" stroke-width=".16">`, x)
		animation.Value(s, "d", "M-1 .2q1 .4 2 .1m.4-.1 .6-.2;M-4 .8q4 1 7 .2m1-.2 2-.4", 2.9, float64(i)*.25)
		animation.Value(s, "opacity", "0;.22;0;0", 2.9, float64(i)*.25)
		s.Draw("</path>")
	}
	s.Draw(`</g><g filter="url(#hull-grade)">`)
	animation.Transform(s, "rotate", "-1.25;1.65;-1.25", 4.7, .2)
	for i, side := range []int{-1, 1} {
		s.Draw(`<g transform="translate(%d -3.5) scale(%d 1)"><g>`, side*4, side)
		animation.Transform(s, "rotate", "-10;2;19;13;-10", 2.9, float64(i)*.16)
		s.Draw("<g>")
		animation.Transform(s, "scale", "1 1;.95 1;.69 .8;.82 .85;1 1", 2.9, float64(i)*.16)
		sprite(s, "oar", -3, -.55, 16, 1.15)
		s.Draw("</g></g></g>")
	}
	sprite(s, "boat", -17, -10.8, 34, 11.6)
	s.Draw(`</g><path d="M-16-1q4 1 8 2m3 .2q5 .7 12 .4m3-.4q3-.4 6-1.1" fill="none" stroke="#a4dae4" stroke-width=".48" stroke-linecap="round" opacity=".19">`)
	animation.Value(s, "opacity", ".10;.24;.14;.10", 3.9, 1.2)
	s.Draw("</path></g></g></g></g>")
}

func Village(s *svg.Scene) {
	s.Draw(`<g id="hillside-village" transform="translate(865 355) scale(1.12)" opacity=".83">`)
	s.Draw(`<g mask="url(#village-ledge)" filter="url(#village-grade)">`)
	sprite(s, "village", 0, 0, 94, 54)
	s.Draw("</g>")
	for i, p := range [][2]float64{{16, 32}, {27, 24}, {51, 23}, {65, 14}, {77, 30}, {88, 11}} {
		s.Draw(`<circle cx="%.1f" cy="%.1f" r="1.7" fill="url(#amber-sprite-light)" opacity=".32">`, p[0], p[1])
		animation.Value(s, "opacity", ".1;.33;.62;.27;.48;.1", 7.2+float64(i)*1.2, float64(i)*1.7)
		s.Draw("</circle>")
	}
	for i, p := range [][2]float64{{17, 31}, {28, 23}, {49, 18}, {66, 8}, {80, 23}} {
		s.Draw(`<g transform="translate(%.1f %.1f)"><ellipse rx="2.8" ry="1.3" fill="url(#mist)" opacity=".2">`, p[0], p[1])
		period := 8.3 + float64(i)*.8
		animation.Motion(s, "M0 0q-3-3 1-7t-4-7", period, float64(i)*1.6)
		animation.Value(s, "opacity", "0;.36;.15;0", period, float64(i)*1.6)
		s.Draw("</ellipse></g>")
	}
	s.Draw(`<g transform="translate(56 34)"><g><path d="M0 0v2" stroke="#583f29" stroke-width=".45"/><circle cy="2" r=".65" fill="#ffe0a0"/>`)
	animation.Transform(s, "rotate", "-12;11;-12", 6.8, 1.4)
	s.Draw(`</g></g><ellipse cx="55" cy="34" rx="49" ry="10" fill="url(#mist)" opacity=".16">`)
	animation.Transform(s, "translate", "-24 4;21 -4;-24 4", 41, 6)
	animation.Value(s, "opacity", ".12;.38;.12", 41, 6)
	s.Draw("</ellipse>")
	for i, p := range [][2]float64{{21, 41}, {37, 29}, {64, 39}, {79, 23}} {
		s.Draw(`<g transform="translate(%.1f %.1f)"><circle r=".46" fill="#f5ddb2" opacity=".29">`, p[0], p[1])
		animation.Motion(s, "M0 0q5-7 3-11t7-13", 14+float64(i)*3, float64(i)*4)
		animation.Value(s, "opacity", "0;.49;.17;0", 14+float64(i)*3, float64(i)*4)
		s.Draw("</circle></g>")
	}
	s.Draw("</g>")
}
