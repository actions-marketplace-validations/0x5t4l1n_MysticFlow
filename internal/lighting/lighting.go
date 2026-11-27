package lighting

import "mysticflow/internal/svg"

func Defs(s *svg.Scene, cool bool) {
	s.Draw(`<linearGradient id="sky" x2="0" y2="1"><stop stop-color="#041021"/><stop offset="1" stop-color="#275976"/></linearGradient>
<linearGradient id="stone" x1="0" x2="1" y1=".2" y2=".8"><stop stop-color="#050f1c"/><stop offset=".55" stop-color="#183b50"/><stop offset="1" stop-color="#37687b"/></linearGradient>
<linearGradient id="bank" x2=".2" y2="1"><stop stop-color="#264b37"/><stop offset=".44" stop-color="#06251b"/><stop offset="1" stop-color="#020c13"/></linearGradient>
<linearGradient id="pool" x2=".2" y2="1"><stop stop-color="#3c7693"/><stop offset=".52" stop-color="#0a424e"/><stop offset=".75" stop-color="#127b82"/><stop offset="1" stop-color="#051b31"/></linearGradient>
<linearGradient id="fall" x1="0" x2="1"><stop stop-color="#23495c" stop-opacity=".08"/><stop offset=".24" stop-color="#a7d8ff" stop-opacity=".65"/><stop offset=".58" stop-color="#e3f7ff" stop-opacity=".87"/><stop offset="1" stop-color="#478cbb" stop-opacity=".12"/></linearGradient>
<filter id="soft"><feGaussianBlur stdDeviation="4"/></filter>
<pattern id="grain" width="17" height="13" patternUnits="userSpaceOnUse"><path d="M1 9l3 -2m5 4 1 -1m3 -8 3 1" stroke="#acd3bf" opacity=".1" fill="none"/></pattern>
<radialGradient id="moon"><stop stop-color="#d6ecff" stop-opacity=".48"/><stop offset=".38" stop-color="#a7d8ff" stop-opacity=".18"/><stop offset="1" stop-color="#a7d8ff" stop-opacity="0"/></radialGradient>
<radialGradient id="mist"><stop stop-color="#a7d8ff" stop-opacity=".58"/><stop offset="1" stop-color="#a7d8ff" stop-opacity="0"/></radialGradient>
<radialGradient id="fire"><stop stop-color="#ffffd4" stop-opacity=".9"/><stop offset=".25" stop-color="%s" stop-opacity=".5"/><stop offset="1" stop-color="%s" stop-opacity="0"/></radialGradient>
<linearGradient id="wing" x2=".7" y2="1"><stop stop-color="#ffffed" stop-opacity=".9"/><stop offset="1" stop-color="#a58bff" stop-opacity=".22"/></linearGradient>
<linearGradient id="shell" x2=".65" y2="1"><stop stop-color="#f1edc8"/><stop offset=".4" stop-color="#168b68"/><stop offset="1" stop-color="#06251b"/></linearGradient>`, fire(cool), fire(cool))
}

func fire(cool bool) string {
	if cool {
		return "#55efff"
	}
	return "#e8e88a"
}
