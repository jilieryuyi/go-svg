package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestFeCompositeArithmeticCanCopyBackgroundImageWithBackgroundAlphaInput(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="arithmetic-backdrop-inputs">
				<feComposite in="BackgroundImage" in2="BackgroundAlpha"
					operator="arithmetic" k1="0" k2="1" k3="0" k4="0"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#arithmetic-backdrop-inputs)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render arithmetic feComposite with backdrop inputs: %v", err)
	}

	got := dst.RGBAAt(0, 0)
	if got.A == 0 || got.R == 0 || got.B != 0 {
		t.Fatalf("arithmetic composite output = %#v, want non-transparent red BackgroundImage copy", got)
	}
}

func TestFilterNeedsSourceGraphicForArithmeticCompositeOnlyWhenAnInputRequestsIt(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{
			"in": "BackgroundImage", "in2": "BackgroundAlpha",
			"operator": "arithmetic", "k1": "0", "k2": "1", "k3": "0", "k4": "0",
		}},
	}}
	if filterNeedsSourceGraphic(filter) {
		t.Fatal("arithmetic composite with backdrop-only inputs should not require SourceGraphic")
	}
}
