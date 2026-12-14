package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestRepeatedNestedFeImageFilterEvaluationsPreserveCallerBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="inner-mask">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<filter id="outer-mask">
			<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="first-image"/>
			<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="second-image"/>
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<rect id="nested-target" x="0" y="0" width="2" height="2" fill="lime" filter="url(#inner-mask)"/>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#outer-mask)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render repeated nested feImage filter snapshot fixture: %v", err)
	}

	// Both feImage primitives independently render the same internally
	// filtered target. Neither intermediate result may be published into the
	// caller's backdrop. The outer BackgroundAlpha lookup must therefore see
	// only the original half-alpha red sibling and produce approximately 160
	// alpha after compositing the masked blue source.
	if got := dst.RGBAAt(0, 0).A; got < 159 || got > 161 {
		t.Fatalf("outer filter alpha after repeated nested feImage evaluation = %d, want approximately 160", got)
	}
}
