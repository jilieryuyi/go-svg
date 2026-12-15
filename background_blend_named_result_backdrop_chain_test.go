package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestFeBlendNamedResultCanFeedAnotherBackdropBlend(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="blend-backdrop-chain">
				<feBlend in="BackgroundImage" in2="BackgroundAlpha" mode="normal" result="first-backdrop"/>
				<feBlend in="first-backdrop" in2="BackgroundAlpha" mode="normal"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="blue" filter="url(#blend-backdrop-chain)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render chained feBlend backdrop graph: %v", err)
	}

	got := dst.RGBAAt(0, 0)
	if got.A == 0 || got.R == 0 || got.B != 0 {
		t.Fatalf("chained feBlend output = %#v, want non-transparent red backdrop-derived output without SourceGraphic blue", got)
	}
}

func TestFilterNeedsSourceGraphicForNamedResultBackdropBlendChain(t *testing.T) {
	filter := &svgNode{name: "filter", children: []*svgNode{
		{name: "feBlend", attrs: map[string]string{
			"in": "BackgroundImage", "in2": "BackgroundAlpha", "result": "first-backdrop",
		}},
		{name: "feBlend", attrs: map[string]string{
			"in": "first-backdrop", "in2": "BackgroundAlpha",
		}},
	}}
	if filterNeedsSourceGraphic(filter) {
		t.Fatal("named-result/backdrop-only feBlend chain should not require SourceGraphic")
	}
}
