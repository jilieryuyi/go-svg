package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestFeBlendCanConsumeBackgroundImageAndBackgroundAlphaWithoutSourceGraphic(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="blend-backdrop-inputs">
				<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="normal"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#blend-backdrop-inputs)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render feBlend with two backdrop inputs: %v", err)
	}

	got := dst.RGBAAt(0, 0)
	if got.A == 0 {
		t.Fatalf("feBlend output = %#v, want non-transparent backdrop-derived output", got)
	}
	if got.R <= got.B {
		t.Fatalf("feBlend output = %#v, want red-dominant result from BackgroundImage", got)
	}
}

func TestFilterNeedsSourceGraphicForBlendOnlyWhenOneInputRequestsIt(t *testing.T) {
	backdropOnly := &svgNode{name: "filter", children: []*svgNode{
		{name: "feBlend", attrs: map[string]string{"in": "BackgroundImage", "in2": "BackgroundAlpha"}},
	}}
	if filterNeedsSourceGraphic(backdropOnly) {
		t.Fatal("backdrop-only feBlend should not require SourceGraphic")
	}

	sourceInput := &svgNode{name: "filter", children: []*svgNode{
		{name: "feBlend", attrs: map[string]string{"in": "BackgroundImage", "in2": "SourceGraphic"}},
	}}
	if !filterNeedsSourceGraphic(sourceInput) {
		t.Fatal("feBlend with SourceGraphic as its second input must require SourceGraphic")
	}
}
