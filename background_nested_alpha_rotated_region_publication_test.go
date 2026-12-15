package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedBackgroundAlphaPublicationUsesRotatedExplicitRegion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="3" height="2" fill="red" opacity="0.5"/>
			<g transform="matrix(0 1 -1 0 2 0)" enable-background="new 0 0 1 1">
				<rect width="1" height="1" fill="lime" opacity="0.5"
					filter="url(#read-background-alpha)"/>
			</g>
			<rect width="3" height="2" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render rotated nested BackgroundAlpha publication: %v", err)
	}

	// The 90-degree affine transform maps the local [0,1) x [0,1)
	// background region to device-space [1,2) x [0,1). The outer sibling
	// must observe the nested contribution only at that transformed pixel.
	for _, sample := range []struct {
		x, y int
		want int
	}{
		{x: 0, y: 0, want: 192},
		{x: 1, y: 0, want: 220},
		{x: 2, y: 0, want: 192},
		{x: 1, y: 1, want: 192},
	} {
		if got := int(dst.RGBAAt(sample.x, sample.y).A); got < sample.want-3 || got > sample.want+3 {
			t.Errorf("alpha at (%d,%d) = %d, want approximately %d", sample.x, sample.y, got, sample.want)
		}
	}
}
