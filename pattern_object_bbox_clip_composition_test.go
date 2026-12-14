package svg2image

import "testing"

func TestObjectBoundingBoxPatternAndClipPathShareTargetCoordinates(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8" viewBox="0 0 14 8">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				width="50%" height="100%">
				<rect width="25%" height="100%" fill="red"/>
			</pattern>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect width="0.5" height="1"/>
			</clipPath>
		</defs>
		<rect x="2" y="2" width="8" height="4" fill="url(#p)" clip-path="url(#half)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 14, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// The target-local Pattern has a four-pixel tile with two pixels of
	// content. The object-bounding-box clip keeps only the first four
	// target-local pixels, so the second tile and the clipped half do not leak.
	for _, point := range [][2]int{{3, 3}, {7, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 {
			t.Errorf("expected Pattern content at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{5, 3}, {9, 3}, {11, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("expected transparent Pattern gap or clipped exterior at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
}
