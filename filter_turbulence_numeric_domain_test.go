package svg2image

import (
	"image"
	"testing"
)

func TestParseTurbulenceAcceptsFiniteFrequencyAboveLegacyLimit(t *testing.T) {
	node := &svgNode{
		name: "feTurbulence",
		attrs: map[string]string{
			"baseFrequency": "5 6",
			"numOctaves":    "2",
			"seed":          "17",
		},
	}
	cfg, err := parseTurbulence(node, image.Rect(0, 0, 16, 12))
	if err != nil {
		t.Fatalf("parseTurbulence rejected finite positive frequencies above 4: %v", err)
	}
	if cfg.frequencyX != 5 || cfg.frequencyY != 6 {
		t.Fatalf("frequencies = (%g,%g), want (5,6)", cfg.frequencyX, cfg.frequencyY)
	}
}

func TestParseTurbulenceNormalizesLargeAndFractionalSeeds(t *testing.T) {
	tests := []struct {
		name string
		raw string
		want int64
	}{
		{name: "fraction truncates toward zero", raw: "17.9", want: 17},
		{name: "negative fraction truncates toward zero before normalization", raw: "-1.9", want: 2},
		{name: "large positive seed clamps to modulus minus one", raw: "1000000000000", want: turbulenceRandomModulus - 1},
		{name: "large negative seed uses modulus remainder", raw: "-1000000000000", want: normalizeTurbulenceSeed(-1e12)},
		{name: "very large finite positive seed is normalized safely", raw: "1e300", want: turbulenceRandomModulus - 1},
		{name: "very large finite negative seed is normalized safely", raw: "-1e300", want: normalizeTurbulenceSeed(-1e300)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feTurbulence", attrs: map[string]string{"seed": tc.raw}}
			cfg, err := parseTurbulence(node, image.Rect(0, 0, 8, 8))
			if err != nil {
				t.Fatalf("parseTurbulence(seed=%q): %v", tc.raw, err)
			}
			if cfg.seed != tc.want {
				t.Fatalf("normalized seed = %d, want %d", cfg.seed, tc.want)
			}
		})
	}
}

func TestParseTurbulenceRejectsFrequencyThatWouldOverflowLatticeCoordinates(t *testing.T) {
	node := &svgNode{name: "feTurbulence", attrs: map[string]string{"baseFrequency": "1e300"}}
	if _, err := parseTurbulence(node, image.Rect(0, 0, 16, 16)); err == nil {
		t.Fatal("frequency that overflows integer lattice coordinates must be rejected")
	}
}
