package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestPatternSamplingUsesFractionalObjectBounds(t *testing.T) {
	tile := image.NewRGBA(image.Rect(0, 0, 2, 1))
	tile.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	tile.SetRGBA(1, 0, color.RGBA{B: 255, A: 255})
	pattern := &svgPattern{
		width: 1, height: 1, scaleX: 2, scaleY: 1,
		units: "objectBoundingBox", transform: identity(), tile: tile,
	}
	bounds := floatBounds{minX: 0.75, minY: 0.6, maxX: 10.8, maxY: 4.2, valid: true}

	// With exact bounds, this sample maps just left of the tile midpoint.
	// Rounding the bounds to image.Rect(0, 0, 11, 5) moves it to the
	// opposite half and would incorrectly select the blue texel.
	got := color.NRGBAModel.Convert(pattern.sampleWithBounds(5.7, 0.8, bounds, identity())).(color.NRGBA)
	if got.R < 240 || got.B > 10 || got.A < 240 {
		t.Fatalf("fractional object bounds selected wrong tile texel: %#v", got)
	}
}

func TestPathPatternFillUsesAnalyticFractionalBounds(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="7" viewBox="0 0 14 7">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				width="0.5" height="1">
				<rect width="0.25" height="1" fill="red"/>
			</pattern>
		</defs>
		<path d="M1.9 0.7H12.7V5.3H1.9Z" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 14, Height: 7})
	if err != nil { t.Fatal(err) }
	// The exact first content edge is x=4.6. The former rounded rectangle
	// bounds would place it at x=4.0, making this pixel incorrectly transparent.
	if got := img.RGBAAt(4, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("fractional path object bounds were rounded before Pattern sampling: %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.A != 0 {
		t.Fatalf("Pattern content outside its fractional target-relative span should be transparent: %#v", got)
	}
}
