package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestSharedFilterRefreshesBackgroundAlphaBetweenSiblingEvaluations(t *testing.T) {
	render := func(t *testing.T, insertBackdropMutation bool) uint8 {
		t.Helper()
		mutation := ""
		if insertBackdropMutation {
			mutation = `<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.5"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="shared-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.25"/>
				<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#shared-alpha)"/>
				` + mutation + `
				<rect x="0" y="0" width="2" height="2" fill="lime" filter="url(#shared-alpha)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render shared filter with intermediate backdrop mutation=%t: %v", insertBackdropMutation, err)
		}
		return dst.RGBAAt(0, 0).A
	}

	withoutMutation := render(t, false)
	withMutation := render(t, true)
	if withMutation <= withoutMutation+40 {
		t.Fatalf("second shared-filter evaluation did not observe updated same-scope backdrop alpha: without mutation=%d with mutation=%d", withoutMutation, withMutation)
	}
	if withMutation < 230 {
		t.Fatalf("final alpha after same-scope backdrop mutation = %d, want >=230", withMutation)
	}
}
