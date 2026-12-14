package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestBackgroundInputsFilterRegionMaskAndClipComposeIndependently(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="backdrop-chain">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
			<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
		</filter>
		<mask id="middle-strip" mask-type="alpha" maskUnits="userSpaceOnUse"
			x="0" y="0" width="8" height="8">
			<rect x="2" y="2" width="2" height="4" fill="white"/>
		</mask>
		<clipPath id="right-strip">
			<rect x="3" y="2" width="2" height="4"/>
		</clipPath>
	</defs>
	<g enable-background="new 2 2 4 4">
		<rect x="0" y="0" width="8" height="8" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="8" height="8" fill="blue"
			filter="url(#backdrop-chain)" mask="url(#middle-strip)"
			clip-path="url(#right-strip)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render combined BackgroundAlpha/BackgroundImage Filter with Mask and ClipPath: %v", err)
	}

	// The backdrop region is [2,6)x[2,6), the alpha Mask is
	// [2,4)x[2,6), and the ClipPath is [3,5)x[2,6). Only
	// x=[3,4), y=[2,6) belongs to all three regions.
	if got, want := dst.RGBAAt(3, 3), (color.RGBA{A: 192}); got != want {
		t.Fatalf("pixel in background/Mask/ClipPath intersection = %#v, want %#v", got, want)
	}
	// These points independently exercise Mask-only, ClipPath-only,
	// background-region-only, and outside-all coverage.
	for _, point := range [][2]int{{2, 3}, {4, 3}, {5, 3}, {1, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 255, A: 128}); got != want {
			t.Errorf("pixel outside combined coverage (%d,%d) = %#v, want unchanged backdrop %#v", point[0], point[1], got, want)
		}
	}
}
