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


func TestBackgroundCaptureFailureRollsBackPixelsAndTemporarySurface(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{}
	backdrop, releaseBackdrop, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate backdrop: %v", err)
	}
	defer releaseBackdrop()
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	owner := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: backdrop,
	}
	budget.background = owner
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	beforeDestination := dst.RGBAAt(0, 0)
	beforeBackdrop := backdrop.RGBAAt(0, 0)
	beforeUsedPixels := budget.usedPixels
	beforeCaptureOwner := budget.backgroundCaptureOwner

	badNode := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "-1", "height": "2",
	}}
	err = renderNodeWithBackgroundCapture(
		dst, badNode, svgStyle{}, identity(),
		nil, nil, nil, nil, nil, budget,
	)
	if err == nil {
		t.Fatal("invalid child unexpectedly rendered successfully")
	}
	if got := dst.RGBAAt(0, 0); got != beforeDestination {
		t.Fatalf("destination changed after failed capture: %#v, want %#v", got, beforeDestination)
	}
	if got := backdrop.RGBAAt(0, 0); got != beforeBackdrop {
		t.Fatalf("backdrop changed after failed capture: %#v, want %#v", got, beforeBackdrop)
	}
	if budget.usedPixels != beforeUsedPixels {
		t.Fatalf("temporary surface budget after failed capture = %d, want %d", budget.usedPixels, beforeUsedPixels)
	}
	if budget.backgroundCaptureOwner != beforeCaptureOwner {
		t.Fatalf("capture owner after failed render = %p, want %p", budget.backgroundCaptureOwner, beforeCaptureOwner)
	}
}


func TestNestedBackgroundCaptureErrorRestoresScopeAndBudget(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{}
	backdrop, releaseBackdrop, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate outer backdrop: %v", err)
	}
	defer releaseBackdrop()
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 255})
	outer := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}
	budget.background = outer
	dst := image.NewRGBA(bounds)
	beforeUsedPixels := budget.usedPixels
	beforeCaptureOwner := budget.backgroundCaptureOwner
	badChild := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "-1", "height": "2",
	}}
	group := &svgNode{
		name: "g",
		attrs: map[string]string{"enable-background": "new", "opacity": "0.5"},
		children: []*svgNode{badChild},
	}
	err = renderNodeWithBackgroundCapture(
		dst, group, svgStyle{}, identity(),
		nil, nil, nil, nil, nil, budget,
	)
	if err == nil {
		t.Fatal("nested invalid child unexpectedly rendered successfully")
	}
	if budget.background != outer {
		t.Fatalf("background scope after nested failure = %p, want outer scope %p", budget.background, outer)
	}
	if budget.backgroundCaptureOwner != beforeCaptureOwner {
		t.Fatalf("capture owner after nested failure = %p, want %p", budget.backgroundCaptureOwner, beforeCaptureOwner)
	}
	if budget.usedPixels != beforeUsedPixels {
		t.Fatalf("temporary surface budget after nested failure = %d, want %d", budget.usedPixels, beforeUsedPixels)
	}
	if got := backdrop.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("outer backdrop mutated by failed nested render: %#v", got)
	}
}


func TestNestedGroupFilterPublishesCompletedBackgroundDependentOutput(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="nested">
			<feFlood flood-color="blue" result="paint"/>
			<feBlend in="paint" in2="BackgroundImage" mode="multiply"/>
		</filter>
		<filter id="observe">
			<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red"/>
		<g filter="url(#nested)">
			<rect x="0" y="0" width="2" height="2" fill="white"/>
		</g>
		<rect x="0" y="0" width="2" height="2" fill="lime" filter="url(#observe)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 2, 2))
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel after nested group filter publication = %#v, want opaque black", got)
	}
}


func TestNestedGroupFilterCanReadAncestorBackgroundAlpha(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="mask-by-backdrop">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.5"/>
		<g filter="url(#mask-by-backdrop)">
			<rect x="0" y="0" width="2" height="2" fill="red"/>
		</g>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 2, 2))
	if got := dst.RGBAAt(0, 0).A; got != 192 {
		t.Fatalf("pixel alpha after nested group BackgroundAlpha filter = %d, want 192 (half-alpha backdrop plus half-alpha filtered group)", got)
	}
}


func TestBackgroundCaptureUsesFinalFilterMaskAndClipIntersection(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<clipPath id="left-clip"><rect x="0" y="0" width="3" height="2"/></clipPath>
		<mask id="left-mask" maskUnits="userSpaceOnUse" x="0" y="0" width="4" height="2" mask-type="alpha">
			<rect x="0" y="0" width="2" height="2" fill="white"/>
		</mask>
		<filter id="paint-blue"><feFlood flood-color="blue"/></filter>
		<filter id="observe"><feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/></filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="4" height="2" fill="red"
			filter="url(#paint-blue)" mask="url(#left-mask)" clip-path="url(#left-clip)"/>
		<rect x="0" y="0" width="4" height="2" fill="lime" filter="url(#observe)"/>
	</g></svg>`
	dst := renderBackgroundCompositorFixture(t, svg, image.Rect(0, 0, 4, 2))
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{A: 255}) {
		t.Fatalf("pixel inside filter/mask/clip intersection = %#v, want opaque black", got)
	}
	if got := dst.RGBAAt(2, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel outside mask but inside clip = %#v, want unmodified lime", got)
	}
	if got := dst.RGBAAt(3, 0); got != (color.RGBA{G: 255, A: 255}) {
		t.Fatalf("pixel outside clip = %#v, want unmodified lime", got)
	}
}
