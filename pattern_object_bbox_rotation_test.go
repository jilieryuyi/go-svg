package svg2image

import "testing"

func TestPatternObjectBoundingBoxRotationTransformsTileAndContentTogether(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8" viewBox="0 0 8 8">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="0.5" height="1" patternTransform="rotate(90)">
				<rect width="0.25" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect x="2" y="2" width="4" height="4" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// Rotation turns the Pattern's fractional x interval into a vertical
	// interval in target space. The content occupies every other row band.
	for _, y := range []int{2, 4} {
		if got := img.RGBAAt(3, y); got.R < 240 || got.A < 240 {
			t.Fatalf("rotated objectBoundingBox Pattern content missing at (%d,%d): %#v", 3, y, got)
		}
	}
	for _, y := range []int{3, 5} {
		if got := img.RGBAAt(3, y); got.A != 0 {
			t.Fatalf("rotated objectBoundingBox Pattern tile/content should leave (%d,%d) transparent: %#v", 3, y, got)
		}
	}
}
