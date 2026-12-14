package svg2image

import (
	"image"
	"testing"
)

func TestObjectBoundingBoxPatternRespectsRotatedTargetContext(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="50%" height="100%">
				<rect width="25%" height="100%" fill="red"/>
			</pattern>
		</defs>
		<g transform="translate(8 1)">
			<g transform="rotate(90)">
				<rect width="4" height="2" fill="url(#p)"/>
			</g>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// Rotation maps the target's local X axis onto device Y. The pattern's
	// half-width tile and quarter-width content must follow that local axis,
	// rather than being rebuilt from the axis-aligned device-space bounds.
	for _, point := range []image.Point{{7, 1}, {7, 3}} {
		if got := img.RGBAAt(point.X, point.Y); got.R < 240 || got.A < 240 {
			t.Fatalf("rotated target pattern content missing at %v: %#v", point, got)
		}
	}
	for _, point := range []image.Point{{7, 2}, {7, 4}} {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Fatalf("rotated target pattern gap lost at %v: %#v", point, got)
		}
	}
}
