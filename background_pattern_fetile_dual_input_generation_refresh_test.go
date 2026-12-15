package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestPatternContentFeTileRefreshesBothBackgroundInputsAfterBackdropChanges(t *testing.T) {
	render := func(t *testing.T, mutateBackdrop bool) *image.RGBA {
		t.Helper()
		mutation := ""
		if mutateBackdrop {
			mutation = `<rect width="2" height="2" fill="white"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="pattern-background-tile">
					<feTile in="BackgroundImage" result="tiled-image"/>
					<feComposite in="SourceGraphic" in2="tiled-image" operator="in"
						result="image-gated"/>
					<feComposite in="image-gated" in2="BackgroundAlpha" operator="in"/>
				</filter>
				<pattern id="tile-filtered-pattern" patternUnits="userSpaceOnUse"
					x="0" y="0" width="2" height="2">
					<rect width="2" height="2" fill="blue"
						filter="url(#pattern-background-tile)"/>
				</pattern>
			</defs>
			<g enable-background="new">
				<rect width="2" height="2" fill="red" opacity="0.5"/>
				<rect width="2" height="2" fill="url(#tile-filtered-pattern)"/>
				` + mutation + `
				<rect width="2" height="2" fill="url(#tile-filtered-pattern)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render Pattern feTile BackgroundImage/BackgroundAlpha refresh fixture (mutation=%t): %v", mutateBackdrop, err)
		}
		return dst
	}

	withoutMutation := render(t, false)
	withMutation := render(t, true)
	before, after := withoutMutation.RGBAAt(0, 0), withMutation.RGBAAt(0, 0)
	if before == after {
		t.Fatalf("Pattern-content feTile Filter reused identical output after backdrop generation changed: %#v", after)
	}
	if after.B < 240 || after.A < 240 {
		t.Fatalf("Pattern-content feTile Filter after opaque backdrop = %#v, want opaque blue output", after)
	}
}
