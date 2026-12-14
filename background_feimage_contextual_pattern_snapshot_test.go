package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestFeImageNestedSVGUsesContextualPatternContent(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<pattern id="feimage-context-pattern" patternUnits="userSpaceOnUse"
			patternContentUnits="objectBoundingBox" x="0" y="0" width="2" height="2">
			<rect x="0" y="0" width="0.25" height="1" fill="red"/>
		</pattern>
		<svg id="feimage-context-target" x="0" y="0" width="4" height="4"
			viewBox="0 0 4 4" overflow="hidden">
			<rect x="0" y="0" width="4" height="4" fill="url(#feimage-context-pattern)"/>
		</svg>
		<filter id="nested-context-image" filterUnits="userSpaceOnUse"
			x="0" y="0" width="8" height="8">
			<feImage href="#feimage-context-target" x="0" y="0" width="8" height="8"/>
		</filter>
	</defs>
	<rect x="0" y="0" width="8" height="8" fill="blue"
		filter="url(#nested-context-image)"/>
</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feImage nested contextual Pattern fixture: %v", err)
	}

	// The referenced nested SVG is scaled from 4x4 to 8x8. Its contextual
	// Pattern paints half of each 2-user-unit tile, yielding 2-pixel marks
	// followed by 2-pixel transparent gaps in device space.
	for _, point := range [][2]int{{0, 0}, {1, 3}, {4, 0}, {5, 7}} {
		if got := dst.RGBAAt(point[0], point[1]); got.R < 240 || got.A < 240 {
			t.Errorf("feImage contextual Pattern mark at (%d,%d) = %#v, want opaque red", point[0], point[1], got)
		}
	}
	for _, point := range [][2]int{{2, 0}, {3, 3}, {6, 0}, {7, 7}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("feImage contextual Pattern gap at (%d,%d) = %#v, want transparent %#v", point[0], point[1], got, want)
		}
	}
}
