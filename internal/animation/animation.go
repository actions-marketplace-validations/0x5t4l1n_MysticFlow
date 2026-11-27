package animation

import "mysticflow/internal/svg"

func Value(s *svg.Scene, attr, values string, seconds, phase float64) {
	if s.Intensity > 0 {
		s.Draw(`<animate attributeName="%s" values="%s" dur="%.2fs" begin="-%.2fs" repeatCount="indefinite"/>`, attr, values, seconds/s.Intensity, phase/s.Intensity)
	}
}

func Transform(s *svg.Scene, kind, values string, seconds, phase float64) {
	if s.Intensity > 0 {
		s.Draw(`<animateTransform attributeName="transform" type="%s" values="%s" dur="%.2fs" begin="-%.2fs" repeatCount="indefinite"/>`, kind, values, seconds/s.Intensity, phase/s.Intensity)
	}
}

func Motion(s *svg.Scene, path string, seconds, phase float64) {
	if s.Intensity > 0 {
		s.Draw(`<animateMotion path="%s" dur="%.2fs" begin="-%.2fs" repeatCount="indefinite"/>`, path, seconds/s.Intensity, phase/s.Intensity)
	}
}

// RestingMotion holds at the turn of a closed path before returning to the start.
func RestingMotion(s *svg.Scene, path string, seconds, phase float64) {
	if s.Intensity > 0 {
		s.Draw(`<animateMotion path="%s" calcMode="linear" keyTimes="0;.39;.62;1" keyPoints="0;.5;.5;1" dur="%.2fs" begin="-%.2fs" repeatCount="indefinite"/>`, path, seconds/s.Intensity, phase/s.Intensity)
	}
}
