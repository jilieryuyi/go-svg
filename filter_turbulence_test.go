package svg2image

import (
	"image"
	"testing"
)

func TestParseTurbulenceConfig(t *testing.T) {
	node := &svgNode{
		name: "feTurbulence",
		attrs: map[string]string{
			"baseFrequency": "0.125 0.25",
			"numOctaves":    "3",
			"seed":          "42",
			"type":          "fractalNoise",
			"stitchTiles":   "stitch",
		},
	}

	cfg, err := parseTurbulence(node, image.Rect(2, 3, 18, 19))
	if err != nil {
		t.Fatal(err)
	}
	if cfg.frequencyX != 0.125 || cfg.frequencyY != 0.25 {
		t.Fatalf("frequencies = (%v, %v), want (0.125, 0.25)", cfg.frequencyX, cfg.frequencyY)
	}
	if cfg.octaves != 3 || cfg.seed != 42 || !cfg.fractal {
		t.Fatalf("unexpected turbulence config: %+v", cfg)
	}
	if cfg.stitch {
		t.Fatal("parseTurbulence should leave stitch activation to the primitive region")
	}
}

func TestParseTurbulenceRejectsInvalidStitchMode(t *testing.T) {
	node := &svgNode{
		name:  "feTurbulence",
		attrs: map[string]string{"stitchTiles": "sometimes"},
	}
	if _, err := parseTurbulence(node, image.Rect(0, 0, 8, 8)); err == nil {
		t.Fatal("invalid stitchTiles value should be rejected")
	}
}
