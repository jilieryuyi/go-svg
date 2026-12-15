package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestNestedPatternFilterCannotEscapeUnavailableBackgroundScope(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="deepest-backdrop-read">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<pattern id="deepest-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="1" height="1">
				<rect width="1" height="1" fill="lime" filter="url(#deepest-backdrop-read)"/>
			</pattern>
			<pattern id="middle-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="1" height="1">
				<rect width="1" height="1" fill="url(#deepest-pattern)"/>
			</pattern>
		</defs>
		<g enable-background="new">
			<rect width="3" height="1" fill="red"/>
			<g enable-background="new 0 0 0 1">
				<rect width="3" height="1" fill="url(#middle-pattern)"/>
			</g>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested Pattern Filter in unavailable Background scope: %v", err)
	}
	for x := 0; x < 3; x++ {
		if got, want := dst.RGBAAt(x, 0), (color.RGBA{R: 255, A: 255}); got != want {
			t.Errorf("pixel (%d,0) = %#v, want unchanged ancestor red %#v; nested Pattern Filter must see transparent BackgroundAlpha",
				x, got, want)
		}
	}
}
