package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestBackgroundFilterInputsAreTransparentWithoutNewScope(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs>
			<filter id="backdrop-only">
				<feComposite in="BackgroundImage" in2="BackgroundAlpha" operator="over"/>
			</filter>
		</defs>
		<rect width="3" height="2" fill="blue" filter="url(#backdrop-only)"/>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render filter without an enable-background new scope: %v", err)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 3; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Errorf("pixel (%d,%d) = %#v, want transparent black when no new backdrop scope is active", x, y, got)
			}
		}
	}
}

func TestBackgroundFilterInputsDoNotFallBackToSourceGraphicWithoutNewScope(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{
			"in": "BackgroundImage", "in2": "BackgroundAlpha", "operator": "over",
		}},
	}}
	if filterNeedsSourceGraphic(filter) {
		t.Fatal("backdrop-only filter must not allocate SourceGraphic when no new scope is active")
	}
}
