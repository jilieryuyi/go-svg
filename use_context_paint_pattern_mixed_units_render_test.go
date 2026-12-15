package svg2image

import (
	"image"
	"testing"
)

func assertPatternPaintAt(t *testing.T, img *image.RGBA, points []image.Point, channel string) {
	t.Helper()
	for _, point := range points {
		got := img.RGBAAt(point.X, point.Y)
		switch channel {
		case "red":
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("pixel %v = %#v, want opaque red", point, got)
			}
		case "blue":
			if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
				t.Errorf("pixel %v = %#v, want opaque blue", point, got)
			}
		}
	}
}

func assertPatternGapsAt(t *testing.T, img *image.RGBA, points []image.Point) {
	t.Helper()
	for _, point := range points {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Errorf("pixel %v = %#v, want transparent Pattern gap", point, got)
		}
	}
}

func TestUseContextFillPatternObjectBBoxTileUserSpaceContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<pattern id="paint" patternUnits="objectBoundingBox"
				patternContentUnits="userSpaceOnUse"
				x="0" y="0" width="50%" height="100%">
				<rect x="0" y="0" width="1" height="4" fill="red"/>
			</pattern>
			<g id="shape"><rect width="8" height="4" fill="context-fill"/></g>
		</defs>
		<use href="#shape" fill="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertPatternPaintAt(t, img, []image.Point{{0, 2}, {4, 2}}, "red")
	assertPatternGapsAt(t, img, []image.Point{{1, 2}, {2, 2}, {3, 2}, {5, 2}, {6, 2}, {7, 2}})
}

func TestUseContextStrokePatternUserSpaceTileObjectBBoxContent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="0.25" height="1" fill="blue"/>
			</pattern>
			<g id="shape">
				<rect x="0" y="1" width="8" height="2" fill="none"
					stroke="context-stroke" stroke-width="2"/>
			</g>
		</defs>
		<use href="#shape" stroke="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertPatternPaintAt(t, img, []image.Point{{0, 1}, {4, 1}}, "blue")
	assertPatternGapsAt(t, img, []image.Point{{1, 1}, {2, 1}, {3, 1}, {5, 1}, {6, 1}, {7, 1}})
}
