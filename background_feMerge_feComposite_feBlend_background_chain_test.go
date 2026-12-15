package svg2image

import (
	"bytes"
	"image"
	"strings"
	"testing"
)

func TestDualBackgroundSnapshotAcrossFeMergeCompositeBlendChain(t *testing.T) {
	render := func(t *testing.T, explicitBlendInput bool) *image.RGBA {
		t.Helper()
		blendInput := ""
		if explicitBlendInput {
			blendInput = ` in="composited-backdrop"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
			<defs>
				<filter id="dual-background-chain">
					<feMerge result="merged-backdrop">
						<feMergeNode in="BackgroundImage"/>
						<feMergeNode in="BackgroundAlpha"/>
					</feMerge>
					<feComposite result="composited-backdrop"
						in2="BackgroundAlpha" operator="in"/>
					<feBlend` + blendInput + ` in2="BackgroundImage" mode="screen"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="3" height="2" fill="#d04020" opacity="0.5"/>
				<rect width="3" height="2" fill="#2860d0"
					filter="url(#dual-background-chain)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render dual-background feMerge/feComposite/feBlend chain (explicitBlendInput=%t): %v", explicitBlendInput, err)
		}
		return dst
	}

	implicit := render(t, false)
	explicit := render(t, true)
	if !bytes.Equal(implicit.Pix, explicit.Pix) {
		t.Fatalf("default feBlend input diverged from previous feComposite result: implicit=%v explicit=%v",
			implicit.Pix, explicit.Pix)
	}
	if implicit.RGBAAt(1, 0).A == 0 {
		t.Fatal("three-primitive dual-background chain unexpectedly produced transparent output")
	}
}
