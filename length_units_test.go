package svg2image

import (
	"testing"
)

func TestNumberAbsoluteCSSLengthUnits(t *testing.T) {
	tests := []struct {
		input string
		want  float64
	}{
		{"12", 12},
		{"12px", 12},
		{"1in", 96},
		{"2.54cm", 96},
		{"25.4mm", 96},
		{"101.6q", 96},
		{"72pt", 96},
		{"6pc", 96},
	}
	for _, tt := range tests {
		got := number(tt.input, -1)
		if diff := got - tt.want; diff < -1e-9 || diff > 1e-9 {
			t.Errorf("number(%q) = %v, want %v", tt.input, got, tt.want)
		}
	}
}

func TestNumberRejectsUnsupportedLengthUnits(t *testing.T) {
	for _, input := range []string{"10em", "50%", "10rem", "1vw", "NaNpx", "1e999in"} {
		if got := number(input, -7); got != -7 {
			t.Errorf("number(%q) = %v, want fallback -7", input, got)
		}
	}
}

func TestRenderPhysicalViewportUnits(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1in" height="25.4mm"><rect width="100%" height="100%" fill="red"/></svg>`)
	opts := DefaultOptions()
	opts.Width = 0
	opts.Height = 96
	img, err := Render(src, opts)
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	if got := img.Bounds().Dx(); got != 96 {
		t.Fatalf("image width = %d, want 96", got)
	}
	if got := img.Bounds().Dy(); got != 96 {
		t.Fatalf("image height = %d, want 96", got)
	}
}
