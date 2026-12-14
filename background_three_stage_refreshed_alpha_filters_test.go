package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestThreeStageSiblingFiltersConsumeRefreshedBackgroundAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="stage-one">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="stage-two">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="stage-three">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="red" opacity="0.5"/>
			<rect width="2" height="2" fill="lime" filter="url(#stage-one)"/>
			<rect width="2" height="2" fill="blue" filter="url(#stage-two)"/>
			<rect width="2" height="2" fill="yellow" filter="url(#stage-three)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render three-stage BackgroundAlpha sibling chain: %v", err)
	}

	// Each filtered sibling must publish its completed composited output before
	// the next Filter captures BackgroundAlpha. The expected progression is
	// approximately 128 -> 192 -> 240 -> 255; a stale first-stage snapshot
	// would leave the final alpha materially below full coverage.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got := dst.RGBAAt(x, y).A; got < 253 {
				t.Errorf("final alpha at (%d,%d) = %d, want >=253 after three refreshed BackgroundAlpha stages", x, y, got)
			}
		}
	}
}
