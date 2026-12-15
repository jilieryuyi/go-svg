package svg2image

import (
	"bytes"
	"image"
	"strings"
	"testing"
)

func TestFeMergeDualBackgroundReadsKeepDefaultNodeInputAsPreviousResult(t *testing.T) {
	render := func(t *testing.T, explicitDefault bool) *image.RGBA {
		t.Helper()
		defaultInput := ""
		if explicitDefault {
			defaultInput = ` in="alpha-gated"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="merge-dual-background">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha"
						operator="in" result="alpha-gated"/>
					<feMerge>
						<feMergeNode in="BackgroundImage"/>
						<feMergeNode in="BackgroundAlpha"/>
						<feMergeNode` + defaultInput + `/>
					</feMerge>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="#2860d0"
					filter="url(#merge-dual-background)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render feMerge with explicitDefault=%t: %v", explicitDefault, err)
		}
		return dst
	}

	implicit := render(t, false)
	explicit := render(t, true)
	if !bytes.Equal(implicit.Pix, explicit.Pix) {
		t.Fatalf("omitted feMergeNode in did not reuse previous primitive result: implicit=%v explicit=%v",
			implicit.Pix, explicit.Pix)
	}
}
