package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedBackgroundAlphaPublicationUsesTransformedExplicitRegion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="3" height="1" fill="red" opacity="0.5"/>
			<g transform="translate(1 0)" enable-background="new 0 0 1 1">
				<rect width="1" height="1" fill="lime" opacity="0.5"
					filter="url(#read-background-alpha)"/>
			</g>
			<rect width="3" height="1" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render transformed nested BackgroundAlpha publication: %v", err)
	}

	// The nested region is specified in its local user space and translated
	// one device pixel to the right. Its completed contribution must be
	// published to the parent only at x=1 before the outer sibling reads it.
	for x, want := range []int{192, 220, 192} {
		if got := int(dst.RGBAAt(x, 0).A); got < want-3 || got > want+3 {
			t.Errorf("alpha at x=%d = %d, want approximately %d", x, got, want)
		}
	}
}
