package svg2image

import "testing"

func TestPatternMaskAndObjectBoundingBoxClipCompose(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8" viewBox="0 0 14 8">
		<defs>
			<pattern id="p" patternUnits="objectBoundingBox" patternContentUnits="objectBoundingBox"
				width="50%" height="100%">
				<rect width="25%" height="100%" fill="red"/>
			</pattern>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect width="75%" height="100%"/>
			</clipPath>
			<mask id="right" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="14" height="8">
				<rect x="6" y="0" width="4" height="8" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="2" width="8" height="4" fill="url(#p)"
			clip-path="url(#half)" mask="url(#right)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 14, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// The object-bounding-box clip covers x=[2,8], while the user-space
	// alpha mask covers x=[6,10]. Their intersection is x=[6,8].
	// The target-local Pattern paints the second tile in that intersection.
	for _, point := range [][2]int{{6, 3}, {7, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 {
			t.Errorf("expected masked Pattern paint inside both clip and mask at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{3, 3}, {5, 3}, {8, 3}, {9, 3}, {11, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("expected transparent output outside Pattern/clip/mask intersection at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
}


func TestContextualPatternMaskAndObjectBoundingBoxClipCompose(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8" viewBox="0 0 14 8">
		<defs>
			<pattern id="context" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect x="25%" y="0" width="25%" height="100%" fill="red"/>
			</pattern>
			<clipPath id="half" clipPathUnits="objectBoundingBox">
				<rect width="75%" height="100%"/>
			</clipPath>
			<mask id="right" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="14" height="8">
				<rect x="6" y="0" width="4" height="8" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="2" width="8" height="4" fill="url(#context)"
			clip-path="url(#half)" mask="url(#right)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 14, Height: 8})
	if err != nil {
		t.Fatal(err)
	}

	// The mixed-coordinate Pattern paints tile-local x=[2,4). The
	// object-bounding-box clip covers target x=[2,8], and the user-space
	// alpha mask covers x=[6,10]. Their intersection with the Pattern paint
	// is x=[6,8), so only those two columns should remain visible.
	for _, point := range [][2]int{{6, 3}, {7, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 {
			t.Errorf("expected contextual Pattern paint inside clip and mask at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{2, 3}, {5, 3}, {8, 3}, {9, 3}, {11, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("expected transparent output outside contextual Pattern/clip/mask intersection at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
}
