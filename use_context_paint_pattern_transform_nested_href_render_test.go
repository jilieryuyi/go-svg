package svg2image

import (
	"image"
	"testing"
)

func assertUseContextPatternPixels(t *testing.T, img *image.RGBA, points []image.Point, wantRed bool) {
	t.Helper()
	for _, point := range points {
		got := img.RGBAAt(point.X, point.Y)
		if wantRed {
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("Pattern paint at %v = %#v, want opaque red", point, got)
			}
		} else if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
			t.Errorf("Pattern paint at %v = %#v, want opaque blue", point, got)
		}
	}
}

func assertUseContextPatternTransparent(t *testing.T, img *image.RGBA, points []image.Point) {
	t.Helper()
	for _, point := range points {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Errorf("Pattern gap at %v = %#v, want transparent", point, got)
		}
	}
}

func TestUseContextFillPatternTransformUsesPatternCoordinateFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				patternTransform="translate(2 0) scale(2)">
				<rect width="1" height="4" fill="red"/>
			</pattern>
			<g id="shape"><rect width="16" height="4" fill="context-fill"/></g>
		</defs>
		<use href="#shape" fill="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertUseContextPatternPixels(t, img, []image.Point{{2, 2}, {3, 2}, {10, 2}, {11, 2}}, true)
	assertUseContextPatternTransparent(t, img, []image.Point{{0, 2}, {1, 2}, {4, 2}, {8, 2}, {12, 2}, {15, 2}})
}

func TestUseContextStrokePatternTransformUsesPatternCoordinateFrame(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4">
		<defs>
			<pattern id="paint" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				patternTransform="translate(2 0) scale(2)">
				<rect width="1" height="4" fill="blue"/>
			</pattern>
			<g id="shape"><rect x="0" y="1" width="16" height="2" fill="none"
				stroke="context-stroke" stroke-width="1"/></g>
		</defs>
		<use href="#shape" stroke="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 16, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertUseContextPatternPixels(t, img, []image.Point{{2, 1}, {3, 1}, {10, 1}, {11, 1}}, false)
	assertUseContextPatternTransparent(t, img, []image.Point{{0, 1}, {1, 1}, {4, 1}, {8, 1}, {12, 1}, {15, 1}})
}

func TestUseContextFillPatternResolvesHrefDerivedNestedPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<pattern id="inner-base" patternUnits="userSpaceOnUse" x="0" y="0" width="2" height="4">
				<rect width="1" height="4" fill="blue"/>
			</pattern>
			<pattern id="inner-derived" href="#inner-base" width="4"/>
			<pattern id="outer" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect width="0.5" height="1" fill="url(#inner-derived)"/>
			</pattern>
			<g id="shape"><rect width="8" height="4" fill="context-fill"/></g>
		</defs>
		<use href="#shape" fill="url(#outer)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	assertUseContextPatternPixels(t, img, []image.Point{{0, 2}, {4, 2}}, false)
	assertUseContextPatternTransparent(t, img, []image.Point{{1, 2}, {2, 2}, {3, 2}, {5, 2}, {6, 2}, {7, 2}})
}

func TestNestedUseContextFillPatternComposesPatternAndUseTransforms(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="20" height="8">
		<defs>
			<pattern id="composed-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				patternTransform="translate(1 0) scale(2 1)">
				<rect x="0" y="0" width="1" height="4" fill="red"/>
			</pattern>
			<g id="composed-pattern-leaf">
				<rect width="8" height="4" fill="context-fill"/>
			</g>
			<g id="composed-pattern-wrapper">
				<use href="#composed-pattern-leaf" transform="scale(1.5 1)"/>
			</g>
		</defs>
		<use href="#composed-pattern-wrapper" transform="translate(2 1)"
			fill="url(#composed-context-pattern)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 20, Height: 8})
	if err != nil {
		t.Fatalf("Render(composed nested Pattern transforms): %v", err)
	}
	// The patternTransform maps the one-unit red stripe to two user units;
	// the nested use scales the target geometry, and the outer use translates it.
	for _, point := range []image.Point{{4, 2}, {5, 2}, {10, 2}, {11, 2}} {
		got := img.RGBAAt(point.X, point.Y)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("composed context Pattern at %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range []image.Point{{2, 2}, {3, 2}, {8, 2}, {9, 2}, {14, 2}} {
		got := img.RGBAAt(point.X, point.Y)
		if got.A != 0 {
			t.Errorf("composed context Pattern gap at %v = %#v, want transparent", point, got)
		}
	}
}
