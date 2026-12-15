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


func TestTurbulenceParkMillerSequence(t *testing.T) {
	seed := int64(1)
	for i := 0; i < 10000; i++ {
		seed = nextTurbulenceRandom(seed)
	}
	if seed != 1043618065 {
		t.Fatalf("10,000th Park-Miller value = %d, want 1043618065", seed)
	}
}

func TestSetupTurbulenceSeed(t *testing.T) {
	tests := []struct {
		name string
		seed int64
		want int64
	}{
		{name: "zero maps to one", seed: 0, want: 1},
		{name: "positive seed is preserved", seed: 42, want: 42},
		{name: "negative seed is normalized", seed: -1, want: 2},
		{name: "minimum signed seed is normalized safely", seed: -9223372036854775808, want: 1},
		{name: "large seed is capped", seed: turbulenceRandomModulus, want: turbulenceRandomModulus - 1},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := setupTurbulenceSeed(tt.seed); got != tt.want {
				t.Fatalf("setupTurbulenceSeed(%d) = %d, want %d", tt.seed, got, tt.want)
			}
		})
	}
}

func TestTurbulencePermutationIsDeterministicAndSeeded(t *testing.T) {
	first := turbulencePermutation(17)
	second := turbulencePermutation(17)
	other := turbulencePermutation(18)
	if first != second {
		t.Fatal("same seed produced different turbulence permutations")
	}
	if first == other {
		t.Fatal("different seeds produced the same turbulence permutation")
	}
	for i := 0; i < 256; i++ {
		if first[i] != first[i+256] {
			t.Fatalf("permutation extension differs at index %d", i)
		}
	}
}
