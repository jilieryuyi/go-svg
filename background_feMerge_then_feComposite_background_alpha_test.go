package svg2image

import (
	"bytes"
	"image"
	"strings"
	"testing"
)

func TestFeMergeDualBackgroundSnapshotIsSharedWithFollowingFeComposite(t *testing.T) {
	render := func(t *testing.T, explicitPrimary bool) *image.RGBA {
		t.Helper()
		primary := ""
		if explicitPrimary {
			primary = ` in="merged-backdrop"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="merge-then-composite">
					<feMerge result="merged-backdrop">
						<feMergeNode in="BackgroundImage"/>
						<feMergeNode in="BackgroundAlpha"/>
					</feMerge>
					<feComposite` + primary + ` in2="BackgroundAlpha"
						operator="in"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="#d04020" opacity="0.5"/>
				<rect width="2" height="2" fill="#2860d0"
					filter="url(#merge-then-composite)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feMerge followed by feComposite (explicitPrimary=%t): %v", explicitPrimary, err)
		}
		return dst
	}

	implicit := render(t, false)
	explicit := render(t, true)
	if !bytes.Equal(implicit.Pix, explicit.Pix) {
		t.Fatalf("default feComposite input diverged from named feMerge result: implicit=%v explicit=%v",
			implicit.Pix, explicit.Pix)
	}
	if implicit.RGBAAt(0, 0).A == 0 {
		t.Fatal("feMerge/feComposite pipeline unexpectedly produced a transparent result")
	}
}
