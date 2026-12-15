package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestBackgroundAlphaCompositeInAcrossTransparentPartialAndOpaqueBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="1">
		<defs>
			<filter id="alpha-mask">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="1" y="0" width="1" height="1" fill="red" opacity="0.5"/>
			<rect x="2" y="0" width="1" height="1" fill="green"/>
			<rect width="3" height="1" fill="blue" filter="url(#alpha-mask)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render BackgroundAlpha composite-in coverage: %v", err)
	}

	tests := []struct {
		x    int
		want uint8
		desc string
	}{
		{x: 0, want: 0, desc: "transparent backdrop"},
		{x: 1, want: 192, desc: "half-alpha backdrop composited with half-alpha filtered source"},
		{x: 2, want: 255, desc: "opaque backdrop"},
	}
	for _, tt := range tests {
		if got := dst.RGBAAt(tt.x, 0).A; got != tt.want {
			t.Errorf("%s output alpha = %d, want %d (pixel %#v)", tt.desc, got, tt.want, dst.RGBAAt(tt.x, 0))
		}
	}
}
