package svg2image

import "testing"

func TestSharedNestedContextualPatternRendersForDifferentTargets(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="4" viewBox="0 0 20 4">
		<defs>
			<pattern id="inner" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="2" height="4">
				<rect width="0.5" height="1" fill="blue"/>
			</pattern>
			<pattern id="outer" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect width="0.5" height="1" fill="url(#inner)"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="8" height="4" fill="url(#outer)"/>
		<rect x="12" y="0" width="4" height="4" fill="url(#outer)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 4})
	if err != nil {
		t.Fatalf("render shared nested contextual Pattern definitions: %v", err)
	}

	for _, region := range []struct {
		name string
		minX int
		maxX int
	}{{"wide target", 0, 8}, {"narrow target", 12, 16}} {
		bluePixels := 0
		for y := 0; y < img.Bounds().Dy(); y++ {
			for x := region.minX; x < region.maxX; x++ {
				got := img.RGBAAt(x, y)
				if got.B > 200 && got.R < 80 && got.A > 200 {
					bluePixels++
				}
			}
		}
		if bluePixels == 0 {
			t.Errorf("%s received no nested contextual Pattern paint", region.name)
		}
	}

	// The gap between the two target shapes must not be painted by either
	// target's nested Pattern context.
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 8; x < 12; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("nested Pattern leaked paint into the gap at (%d,%d): %#v", x, y, got)
			}
		}
	}
}
