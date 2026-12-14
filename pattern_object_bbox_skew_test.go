package svg2image

import "testing"

// A skew changes both the tile basis and its content basis. Sampling at
// points that differ only by the target-local y coordinate catches an
// implementation that applies patternTransform to tile placement but not
// to the objectBoundingBox content mapping (or vice versa).
func TestPatternObjectBoundingBoxSkewTransformsTileAndContentTogether(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="0.5" height="1" patternTransform="skewX(45)">
				<rect width="0.25" height="1" fill="red"/>
			</pattern>
		</defs>
		<rect x="2" y="1" width="4" height="2" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	for _, y := range []int{1, 2} {
		for _, x := range []int{3, 5} {
			if got := img.RGBAAt(x, y); got.R < 240 || got.A < 240 {
				t.Fatalf("skewed objectBoundingBox Pattern content missing at (%d,%d): %#v", x, y, got)
			}
		}
		if got := img.RGBAAt(4, y); got.A != 0 {
			t.Fatalf("skewed objectBoundingBox Pattern tile/content basis mismatch at (%d,%d): %#v", 4, y, got)
		}
	}
}
