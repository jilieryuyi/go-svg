package svg2image

import (
	"image"
	"testing"
)

func TestUseContextFillPatternContentResolvesHrefGradient(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs>
			<linearGradient id="base" x1="0" y1="0" x2="1" y2="0">
				<stop offset="0" stop-color="red"/>
				<stop offset="1" stop-color="red"/>
			</linearGradient>
			<linearGradient id="derived" href="#base"/>
			<pattern id="paint" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				patternContentUnits="userSpaceOnUse">
				<rect width="2" height="4" fill="url(#derived)"/>
			</pattern>
			<g id="shape"><rect width="8" height="4" fill="context-fill"/></g>
		</defs>
		<use href="#shape" fill="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range []image.Point{{0, 2}, {1, 2}, {4, 2}, {5, 2}} {
		got := img.RGBAAt(point.X, point.Y)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("context-fill nested Gradient pixel at %v = %#v, want opaque red", point, got)
		}
	}
	for _, point := range []image.Point{{2, 2}, {3, 2}, {6, 2}, {7, 2}} {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Errorf("context-fill nested Gradient gap at %v = %#v, want transparent", point, got)
		}
	}
}

func TestUseContextStrokePatternContentResolvesHrefGradient(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<linearGradient id="base" x1="0" y1="0" x2="1" y2="0">
				<stop offset="0" stop-color="blue"/>
				<stop offset="1" stop-color="blue"/>
			</linearGradient>
			<linearGradient id="derived" href="#base"/>
			<pattern id="paint" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4"
				patternContentUnits="userSpaceOnUse">
				<rect width="2" height="4" fill="url(#derived)"/>
			</pattern>
			<g id="shape"><rect x="0" y="1" width="8" height="2" fill="none"
				stroke="context-stroke" stroke-width="1"/></g>
		</defs>
		<use href="#shape" stroke="url(#paint)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for _, point := range []image.Point{{0, 1}, {1, 1}, {4, 1}, {5, 1}} {
		got := img.RGBAAt(point.X, point.Y)
		if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
			t.Errorf("context-stroke nested Gradient pixel at %v = %#v, want opaque blue", point, got)
		}
	}
	for _, point := range []image.Point{{2, 1}, {3, 1}, {6, 1}, {7, 1}} {
		if got := img.RGBAAt(point.X, point.Y); got.A != 0 {
			t.Errorf("context-stroke nested Gradient gap at %v = %#v, want transparent", point, got)
		}
	}
}
