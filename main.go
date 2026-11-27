package main

import (
	"bytes"
	_ "embed"
	"flag"
	"fmt"
	"image"
	"image/jpeg"
	_ "image/png"
	"log"
	"math"
	"os"
	"path/filepath"

	"mysticflow/internal/landscape"
	"mysticflow/internal/svg"
)

//go:embed assets/reference/valley.jpg
var valley []byte

//go:embed assets/reference/avatar.png
var avatar []byte

func main() {
	log.SetFlags(0)
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	o := landscape.Options{}
	flag.IntVar(&o.Width, "width", 1920, "output width in pixels")
	flag.IntVar(&o.Height, "height", 1080, "output height in pixels")
	flag.Int64Var(&o.Seed, "seed", 42, "procedural seed")
	flag.IntVar(&o.Creatures, "creatures", 20, "base number of magical bugs")
	density := flag.Float64("creature-density", 1, "multiplier for the base creature count")
	flag.IntVar(&o.Fireflies, "fireflies", 50, "number of fireflies")
	flag.Float64Var(&o.Intensity, "animation-intensity", 1, "animation speed multiplier (0 for static, up to 3)")
	flag.StringVar(&o.Theme, "theme", "moonlight", "moonlight or emerald")
	mode := flag.String("mode", "hybrid", "hybrid or vector")
	ref := flag.String("reference-image", "", "local PNG or JPEG landscape reference")
	profile := flag.String("profile-picture", "", "local PNG or JPEG used for creature highlight colours")
	output := flag.String("output", "assets/mysticflow.svg", "output SVG path")
	static := flag.String("static-output", "", "optional static fallback path (defaults to sibling for default output)")
	check := flag.String("validate", "", "validate an existing SVG and exit")
	flag.Parse()
	if flag.NArg() != 0 {
		return fmt.Errorf("unexpected positional arguments")
	}
	if *check != "" {
		data, err := os.ReadFile(*check)
		if err != nil {
			return err
		}
		return svg.Validate(data)
	}
	if o.Width < 1 || o.Width > 16384 || o.Height < 1 || o.Height > 16384 {
		return fmt.Errorf("width and height must be between 1 and 16384")
	}
	if o.Creatures < 0 || o.Creatures > 250 || !between(*density, 0, 5) || float64(o.Creatures)**density > 250 || o.Fireflies < 0 || o.Fireflies > 500 {
		return fmt.Errorf("use 0–250 creatures after density, density 0–5, and 0–500 fireflies")
	}
	if !between(o.Intensity, 0, 3) || (o.Intensity > 0 && o.Intensity < .05) {
		return fmt.Errorf("animation intensity must be zero or between 0.05 and 3")
	}
	if o.Theme != "moonlight" && o.Theme != "emerald" {
		return fmt.Errorf("unknown theme %q", o.Theme)
	}
	switch *mode {
	case "hybrid":
		o.Reference = valley
		if *ref != "" {
			raw, err := os.ReadFile(*ref)
			if err != nil {
				return err
			}
			img, format, err := decode(raw)
			if err != nil {
				return fmt.Errorf("landscape reference: %w", err)
			}
			if format == "jpeg" {
				o.Reference = raw
			} else {
				var encoded bytes.Buffer
				if err = jpeg.Encode(&encoded, img, &jpeg.Options{Quality: 87}); err != nil {
					return err
				}
				o.Reference = encoded.Bytes()
			}
		}
	case "vector", "pure-vector":
		if *ref != "" {
			return fmt.Errorf("reference image requires hybrid mode")
		}
	default:
		return fmt.Errorf("unknown mode %q", *mode)
	}
	palette := avatar
	if *profile != "" {
		var err error
		palette, err = os.ReadFile(*profile)
		if err != nil {
			return err
		}
	}
	img, _, err := decode(palette)
	if err != nil {
		return fmt.Errorf("profile picture: %w", err)
	}
	o.Ivory = highlight(img)
	o.Creatures = int(math.Round(float64(o.Creatures) * *density))
	if *static == "" && filepath.Clean(*output) == "assets/mysticflow.svg" {
		*static = "assets/mysticflow-static.svg"
	}
	if *static != "" {
		a, err := filepath.Abs(*output)
		if err != nil {
			return err
		}
		b, err := filepath.Abs(*static)
		if err != nil {
			return err
		}
		if a == b {
			return fmt.Errorf("output and static output must differ")
		}
	}
	if err := write(*output, landscape.Render(o)); err != nil {
		return err
	}
	if *static != "" {
		o.Intensity = 0
		return write(*static, landscape.Render(o))
	}
	return nil
}

func between(x, lo, hi float64) bool { return x >= lo && x <= hi }

func decode(data []byte) (image.Image, string, error) {
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, "", err
	}
	if cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 12000 || cfg.Height > 12000 || int64(cfg.Width)*int64(cfg.Height) > 36_000_000 {
		return nil, "", fmt.Errorf("image dimensions exceed supported limits")
	}
	return image.Decode(bytes.NewReader(data))
}

func highlight(img image.Image) string {
	b := img.Bounds()
	var r, g, blue, count uint64
	for y := b.Min.Y; y < b.Max.Y; y += max(1, b.Dy()/128) {
		for x := b.Min.X; x < b.Max.X; x += max(1, b.Dx()/128) {
			cr, cg, cb, a := img.At(x, y).RGBA()
			if a > 50000 && (cr+cg+cb)/3 > 35000 {
				r += uint64(cr >> 8)
				g += uint64(cg >> 8)
				blue += uint64(cb >> 8)
				count++
			}
		}
	}
	if count == 0 {
		return "#eee5cb"
	}
	return fmt.Sprintf("#%02x%02x%02x", (r/count+255)/2, (g/count+255)/2, (blue/count+255)/2)
}

func write(path string, data []byte) error {
	if err := svg.Validate(data); err != nil {
		return err
	}
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".mysticflow-*.svg")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	_, err = tmp.Write(data)
	closeErr := tmp.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Chmod(tmp.Name(), 0644); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}
