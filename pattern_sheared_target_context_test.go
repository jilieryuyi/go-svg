package svg2image

import (
	"image"
	"testing"
)

func TestObjectBoundingBoxPatternRespectsShearedTargetContext(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="5" viewBox="0 0 10 5">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="50%" height="100%">
				<rect width="25%" height="100%" fill="red"/>
			</pattern>
		</defs>
		<g transform="skewX(45)">
			<rect width="4" height="2" fill="url(#p)"/>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 10, Height: 5})
	if err != nil {
		t.Fatal(err)
	}

	// A horizontal shear must preserve the pattern in target-local space:
	// the local X pattern alternation shifts diagonally with each output row.
	for _, point := range []image.Point{{0, 0}, {2, 0}, {2, 1}, {4, 1}} {
		if got := img.RGBAAt(point.X, point.Y); got.R < 240 || got.A < 240 {
			t.Fatalf("sheared target pattern content missing at %v: %#v", point, got)
		}
	}
	for _, point := range []image.Point{{1, 0}, {3, 0}, {3, 1}, {5, 1}} {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Fatalf("sheared target pattern gap lost at %v: %#v", point, got)
		}
	}
}
