package svg

import (
	"bytes"
	"encoding/xml"
	"fmt"
	"io"
	"math/rand"
	"regexp"
	"strings"
)

type Scene struct {
	strings.Builder
	Random    *rand.Rand
	Intensity float64
}

func (s *Scene) Draw(format string, args ...any) {
	fmt.Fprintf(&s.Builder, format, args...)
}

func (s *Scene) Between(low, high float64) float64 {
	return low + s.Random.Float64()*(high-low)
}

var paintReference = regexp.MustCompile(`url\(#([\w-]+)\)`)

func Validate(data []byte) error {
	d := xml.NewDecoder(bytes.NewReader(data))
	ids := map[string]bool{}
	var refs []string
	depth, roots := 0, 0
	for {
		token, err := d.Token()
		if err == io.EOF {
			break
		}
		if err != nil {
			return err
		}
		switch t := token.(type) {
		case xml.StartElement:
			if depth == 0 {
				roots++
				if t.Name.Local != "svg" || t.Name.Space != "http://www.w3.org/2000/svg" {
					return fmt.Errorf("expected SVG root")
				}
			}
			depth++
			switch t.Name.Local {
			case "script", "foreignObject", "a", "style":
				return fmt.Errorf("unsupported element %s", t.Name.Local)
			}
			for _, a := range t.Attr {
				if strings.HasPrefix(strings.ToLower(a.Name.Local), "on") {
					return fmt.Errorf("event attribute %s", a.Name.Local)
				}
				switch a.Name.Local {
				case "id":
					if a.Value == "" || ids[a.Value] {
						return fmt.Errorf("invalid or duplicate ID %q", a.Value)
					}
					ids[a.Value] = true
				case "href":
					switch {
					case strings.HasPrefix(a.Value, "#"):
						refs = append(refs, a.Value[1:])
					case t.Name.Local == "image" && (strings.HasPrefix(a.Value, "data:image/jpeg;base64,") || strings.HasPrefix(a.Value, "data:image/png;base64,")):
					default:
						return fmt.Errorf("external or unsupported href")
					}
				}
				for _, match := range paintReference.FindAllStringSubmatch(a.Value, -1) {
					refs = append(refs, match[1])
				}
			}
		case xml.EndElement:
			depth--
		case xml.CharData:
			if depth == 0 && strings.TrimSpace(string(t)) != "" {
				return fmt.Errorf("text outside SVG root")
			}
		}
	}
	if roots != 1 {
		return fmt.Errorf("expected one root")
	}
	for _, ref := range refs {
		if !ids[ref] {
			return fmt.Errorf("missing SVG ID %q", ref)
		}
	}
	return nil
}
