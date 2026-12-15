package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestThreeLevelFeImageInnermostFilterReadsBothBackdropInputs(t *testing.T) {
	render := func(t *testing.T, innerReadsBackdrop bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		innerFilterRef := ""
		if innerReadsBackdrop {
			innerFilter = `<filter id="inner-filter">
				<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in" result="image-read"/>
				<feComposite in="image-read" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			innerFilterRef = `filter="url(#inner-filter)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<pattern id="backdrop" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect width="1" height="1" fill="red" opacity="0.5"/>
			</pattern>
			` + innerFilter + `
			<filter id="middle-filter">
				<feImage href="#inner-target" x="0" y="0" width="2" height="2" result="inner-image"/>
				<feComposite in="inner-image" in2="BackgroundImage" operator="in"/>
			</filter>
			<filter id="outer-filter">
				<feImage href="#middle-target" x="0" y="0" width="2" height="2" result="middle-image"/>
				<feComposite in="middle-image" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<rect id="inner-target" width="2" height="2" fill="lime" ` + innerFilterRef + `/>
			<rect id="middle-target" width="2" height="2" fill="yellow" filter="url(#middle-filter)"/>
		</defs>
		<g enable-background="new">
			<rect width="2" height="2" fill="url(#backdrop)"/>
			<rect width="2" height="2" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render three-level feImage dual-backdrop fixture (inner read=%t): %v", innerReadsBackdrop, err)
		}
		return dst
	}

	withInnerReads := render(t, true)
	withoutInnerReads := render(t, false)
	different := false
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withInnerReads.RGBAAt(x, y)
			control := withoutInnerReads.RGBAAt(x, y)
			if got.A >= control.A {
				t.Errorf("pixel (%d,%d) alpha with innermost BackgroundImage+BackgroundAlpha reads = %d, want less than control %d", x, y, got.A, control.A)
			}
			if got.A == 0 || control.A == 0 {
				t.Errorf("pixel (%d,%d) unexpectedly transparent: nested=%#v control=%#v", x, y, got, control)
			}
			if got != control {
				different = true
			}
		}
	}
	if !different {
		t.Fatal("innermost dual backdrop reads did not affect the three-level feImage result")
	}
}
