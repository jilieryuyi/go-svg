package svg2image

import (
	"image/color"
	"testing"
)

func TestNestedSVGPercentageOriginDoesNotAddParentViewBoxMinimum(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="100" height="80" viewBox="10 20 100 80">
		<svg x="50%" y="25%" width="20" height="20">
			<rect width="10" height="10" fill="blue"/>
		</svg>
	</svg>`)
	img, err := Render(src, Options{Width: 100, Height: 80})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	blue := color.RGBA{B: 255, A: 255}
	// Percentages resolve to x=50 and y=20 user units. The root viewBox
	// then maps those coordinates by subtracting its (10,20) minimum,
	// placing the nested viewport at device-space (40,0).
	if got := img.RGBAAt(41, 1); got != blue {
		t.Fatalf("nested SVG percentage origin pixel = %#v, want %#v", got, blue)
	}
	// Adding the parent viewBox minimum a second time would incorrectly
	// place the nested viewport at device-space (50,20).
	if got := img.RGBAAt(51, 21); got != (color.RGBA{}) {
		t.Fatalf("pixel at double-offset viewport = %#v, want transparent", got)
	}
}
