package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestNestedFeImageCannotMakeUnavailableCallerBackgroundAvailable(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="nested-backdrop">
			<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
		</filter>
		<filter id="outer-filter">
			<!-- Pin the caller's unavailable Background frame before nested rendering. -->
			<feOffset in="BackgroundImage" dx="0" dy="0" result="caller-background"/>
			<feImage href="#nested-target" x="0" y="0" width="8" height="8" result="nested"/>
			<!-- A nested available frame must not become the caller's BackgroundAlpha. -->
			<feComposite in="nested" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<svg id="nested-target" x="1" y="1" width="4" height="4"
			viewBox="0 0 2 2" overflow="visible" enable-background="new 0 0 2 2">
			<rect width="2" height="2" fill="red"/>
			<rect width="2" height="2" fill="lime" filter="url(#nested-backdrop)"/>
		</svg>
	</defs>
	<!-- No enabled new-scope ancestor: the caller has no Background snapshot. -->
	<rect width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested feImage with unavailable caller Background: %v", err)
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent: nested Background scope leaked into caller", x, y, got)
			}
		}
	}
}
