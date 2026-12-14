package svg2image

import "testing"

func TestPatternFilterMaskAndClipPathCompose(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8" viewBox="0 0 14 8">
		<defs>
			<pattern id="tiles" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="2">
				<rect width="2" height="2" fill="red"/>
			</pattern>
			<filter id="shift" filterUnits="userSpaceOnUse" x="0" y="0" width="14" height="8">
				<feOffset dx="1" dy="0"/>
			</filter>
			<clipPath id="clip" clipPathUnits="userSpaceOnUse">
				<rect x="2" y="1" width="6" height="6"/>
			</clipPath>
			<mask id="mask" mask-type="alpha" maskUnits="userSpaceOnUse" x="0" y="0" width="14" height="8">
				<rect x="5" y="0" width="4" height="8" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="2" width="8" height="4" fill="url(#tiles)"
			filter="url(#shift)" clip-path="url(#clip)" mask="url(#mask)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 14, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The filter shifts the Pattern-painted target one pixel right. The
	// user-space clip then limits output to x=[2,8), while the alpha mask
	// limits it to x=[5,9). The visible intersection is therefore x=[5,8).
	for _, point := range [][2]int{{5, 3}, {6, 3}, {7, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 200 || got.A < 200 {
			t.Errorf("expected filtered Pattern paint inside mask and clip at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{3, 3}, {4, 3}, {8, 3}, {9, 3}, {11, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("expected transparent output outside Pattern/filter/mask/clip intersection at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
}


func TestContextualPatternFilterMaskAndClipPathCompose(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="8" viewBox="0 0 14 8">
		<defs>
			<pattern id="context" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect x="25%" y="0" width="25%" height="100%" fill="red"/>
			</pattern>
			<filter id="shift" filterUnits="userSpaceOnUse" x="0" y="0" width="14" height="8">
				<feOffset dx="1" dy="0"/>
			</filter>
			<clipPath id="clip" clipPathUnits="objectBoundingBox">
				<rect width="75%" height="100%"/>
			</clipPath>
			<mask id="mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="14" height="8">
				<rect x="6" y="0" width="4" height="8" fill="white"/>
			</mask>
		</defs>
		<rect x="2" y="2" width="8" height="4" fill="url(#context)"
			filter="url(#shift)" clip-path="url(#clip)" mask="url(#mask)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 14, Height: 8})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The contextual Pattern paints target-local x=[2,4). The filter shifts
	// that paint one pixel right; the object-bounding-box clip ends at x=8,
	// and the user-space alpha mask begins at x=6. Their visible intersection
	// is x=[6,8).
	for _, point := range [][2]int{{6, 3}, {7, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.R < 240 || got.A < 240 {
			t.Errorf("expected contextual filtered Pattern paint inside mask and clip at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{2, 3}, {5, 3}, {8, 3}, {9, 3}, {11, 3}} {
		got := img.RGBAAt(point[0], point[1])
		if got.A != 0 {
			t.Errorf("expected transparent output outside contextual Pattern/filter/mask/clip intersection at (%d,%d), got %#v", point[0], point[1], got)
		}
	}
}
