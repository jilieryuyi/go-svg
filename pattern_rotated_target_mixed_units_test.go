package svg2image

import (
	"image"
	"testing"
)

func TestMixedUnitPatternWithObjectBoundingBoxTilesRespectsRotatedTarget(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
		<defs>
			<pattern id="mixed" patternUnits="objectBoundingBox"
				patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="50%" height="100%">
				<rect x="0" y="0" width="1" height="2" fill="red"/>
			</pattern>
		</defs>
		<g transform="translate(8 1) rotate(90)">
			<rect width="4" height="2" fill="url(#mixed)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 12, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The objectBoundingBox tile is half the target's local width. Its
	// user-space content paints the first half of each tile. Rotation maps
	// that local X alternation onto device Y; it must not be rebuilt from
	// the axis-aligned device-space bounds.
	for _, point := range []image.Point{{7, 1}, {7, 3}} {
		if got := img.RGBAAt(point.X, point.Y); got.R < 240 || got.A < 240 {
			t.Errorf("expected mixed-unit Pattern paint at %v, got %#v", point, got)
		}
	}
	for _, point := range []image.Point{{7, 2}, {7, 4}} {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Errorf("expected mixed-unit Pattern gap at %v, got %#v", point, got)
		}
	}
}
