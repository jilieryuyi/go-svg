package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestBackgroundAlphaNamedResultPreservesPrimitiveSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
	<defs>
		<filter id="named-alpha">
			<feComposite in="BackgroundAlpha" in2="SourceGraphic" operator="in"
				x="1" y="1" width="2" height="2" result="backdrop-mask"/>
			<feComposite in="backdrop-mask" in2="SourceGraphic" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="6" height="4" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="6" height="4" fill="blue" filter="url(#named-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha named-result subregion fixture: %v", err)
	}

	if got := dst.RGBAAt(1, 1).A; got != 192 {
		t.Fatalf("alpha inside named-result subregion = %d, want 192", got)
	}
	for _, point := range [][2]int{{0, 0}, {3, 1}, {1, 3}} {
		if got := dst.RGBAAt(point[0], point[1]).A; got != 128 {
			t.Errorf("alpha outside named-result subregion (%d,%d) = %d, want unchanged backdrop alpha 128", point[0], point[1], got)
		}
	}
}
