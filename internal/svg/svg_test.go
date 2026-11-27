package svg

import "testing"

func TestValidateRejectsBrokenOrActiveSVG(t *testing.T) {
	for _, content := range []string{
		`<g id="same"/><g id="same"/>`,
		`<use href="#missing"/>`,
		`<path fill="url(#missing)"/>`,
		`<image href="https://example.com/p.png"/>`,
		`<g onload="run()"/>`,
		`<script/>`,
		`<foreignObject/>`,
		`<g>`,
	} {
		data := []byte(`<svg xmlns="http://www.w3.org/2000/svg">` + content + `</svg>`)
		if Validate(data) == nil {
			t.Errorf("accepted %s", content)
		}
	}
}
