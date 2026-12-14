package svg2image

import (
	"image"
	"image/color"
	"strings"
	"testing"
)

func renderBackgroundCompositorFixture(t *testing.T, svg string, bounds image.Rectangle) *image.RGBA {
	t.Helper()
	dst := image.NewRGBA(bounds)
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render background compositor fixture: %v", err)
	}
	return dst
}

func TestBackgroundCaptureUsesFinalClipPathContribution(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<clipPath id="left"><rect x="0" y="0" width="2" height="2"/></clipPath>
		<filter id="blend"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="4" height="2" fill="blue" clip-path="url(#left)"/>
		<rect x="0" y="0" width="4" height="2" fill="lime" filter="url(#blend)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 4, 2))
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside clipped backdrop = %#v, want opaque black", got)
	}
	if got := dst.RGBAAt(3, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel outside clipped backdrop = %#v, want unmodified lime", got)
	}
}

func TestBackgroundCaptureUsesFinalMaskContribution(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<mask id="left" maskUnits="userSpaceOnUse" x="0" y="0" width="2" height="2" mask-type="alpha">
			<rect x="0" y="0" width="2" height="2" fill="white"/>
		</mask>
		<filter id="blend"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="4" height="2" fill="blue" mask="url(#left)"/>
		<rect x="0" y="0" width="4" height="2" fill="lime" filter="url(#blend)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 4, 2))
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside masked backdrop = %#v, want opaque black", got)
	}
	if got := dst.RGBAAt(3, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel outside masked backdrop = %#v, want unmodified lime", got)
	}
}

func TestBackgroundCaptureUsesFinalNestedSVGViewportContribution(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs><filter id="blend"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter></defs>
	<g enable-background="new">
		<svg x="0" y="0" width="2" height="2" overflow="hidden">
			<rect x="0" y="0" width="4" height="2" fill="blue"/>
		</svg>
		<rect x="0" y="0" width="4" height="2" fill="lime" filter="url(#blend)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 4, 2))
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside nested viewport backdrop = %#v, want opaque black", got)
	}
	if got := dst.RGBAAt(3, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel outside nested viewport backdrop = %#v, want unmodified lime", got)
	}
}


func TestBackgroundCaptureUsesFinalFilterOutput(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<filter id="flood"><feFlood flood-color="blue"/></filter>
		<filter id="blend"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="4" height="2" fill="red" filter="url(#flood)"/>
		<rect x="0" y="0" width="4" height="2" fill="lime" filter="url(#blend)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 4, 2))
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside filtered backdrop = %#v, want opaque black", got)
	}
}

func TestBackgroundCaptureIncludesUseInstanceContribution(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<rect id="paint" x="0" y="0" width="4" height="2" fill="blue"/>
		<filter id="blend"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<g enable-background="new">
		<use href="#paint"/>
		<rect x="0" y="0" width="4" height="2" fill="lime" filter="url(#blend)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 4, 2))
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside use backdrop = %#v, want opaque black", got)
	}
}

func TestBackgroundCaptureIncludesPatternPaintContribution(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<pattern id="paint" patternUnits="userSpaceOnUse" width="4" height="2">
			<rect x="0" y="0" width="4" height="2" fill="blue"/>
		</pattern>
		<filter id="blend"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="4" height="2" fill="url(#paint)"/>
		<rect x="0" y="0" width="4" height="2" fill="lime" filter="url(#blend)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 4, 2))
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside Pattern backdrop = %#v, want opaque black", got)
	}
}


func TestNestedNewScopePublishesFinalContributionToAncestorOnce(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="alpha"><feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/></filter>
	</defs>
	<g enable-background="new">
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="blue" opacity="0.5"/>
		</g>
		<rect x="0" y="0" width="2" height="2" fill="red" filter="url(#alpha)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 2, 2))
	if got := dst.RGBAAt(0, 0).A; got != 192 {
		t.Fatalf("pixel alpha after nested contribution = %d, want 192 (one 50%% contribution plus one 50%% filtered contribution)", got)
	}
}
