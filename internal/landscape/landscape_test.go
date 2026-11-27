package landscape

import (
	"bytes"
	"testing"

	"mysticflow/internal/svg"
)

func TestRenderModes(t *testing.T) {
	for _, tc := range []struct {
		name      string
		reference []byte
		intensity float64
	}{
		{"vector", nil, 1},
		{"hybrid", []byte{1, 2, 3}, 1},
		{"static vector", nil, 0},
		{"static hybrid", []byte{1, 2, 3}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			o := Options{Width: 3840, Height: 1600, Seed: 42, Intensity: tc.intensity, Creatures: 20, Fireflies: 50, Ivory: "#eee5cb", Reference: tc.reference}
			out := Render(o)
			if err := svg.Validate(out); err != nil {
				t.Fatal(err)
			}
			if !bytes.Equal(out, Render(o)) {
				t.Fatal("same seed produced different output")
			}
			if bytes.Contains(out, []byte("<animate")) != (tc.intensity > 0) {
				t.Fatal("unexpected animation state")
			}
			if bytes.Contains(out, []byte("<image")) != (tc.reference != nil) {
				t.Fatal("unexpected embedded image state")
			}
			for _, marker := range []string{"data:image/png;base64,", `id="sprite-rowboat"`, `id="hillside-village"`} {
				if bytes.Contains(out, []byte(marker)) != (tc.reference != nil) {
					t.Fatalf("unexpected hybrid artwork marker %s", marker)
				}
			}
			o.Seed++
			if bytes.Equal(out, Render(o)) {
				t.Fatal("seed did not change output")
			}
		})
	}
}
