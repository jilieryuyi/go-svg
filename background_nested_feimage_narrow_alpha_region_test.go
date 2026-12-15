package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestNestedFeImageNarrowBackgroundAlphaRegionDoesNotClipOuterSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedNarrowFilter bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		nestedFilter := ""
		if nestedNarrowFilter {
			innerFilter = `<filter id="inner-narrow" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="2" primitiveUnits="userSpaceOnUse">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"
					x="1" width="1"/>
			</filter>`
			nestedFilter = `filter="url(#inner-narrow)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + innerFilter + `
			<filter id="outer-read" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="2">
				<feImage href="#nested-target" x="0" y="0" width="4" height="2" result="nested"/>
				<feComposite in="nested" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<rect id="nested-target" width="4" height="2" fill="lime" ` + nestedFilter + `/>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.25"/>
			<rect x="2" y="0" width="2" height="2" fill="red" opacity="0.75"/>
			<rect width="4" height="2" fill="blue" filter="url(#outer-read)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested narrow BackgroundAlpha region (enabled=%t): %v", nestedNarrowFilter, err)
		}
		return dst
	}

	withNarrowNestedRegion := render(t, true)
	withoutNestedFilter := render(t, false)

	// The inner primitive specifies only x and width. Its omitted y and height
	// must inherit the full input-subregion bounds (the 4x2 Filter region).
	// The nested filter's offset 1x2 primitive region must not narrow or replace
	// the caller's 4x2 BackgroundAlpha snapshot. Both sides outside that
	// subregion must retain their respective backdrop values.
	for y := 0; y < 2; y++ {
		for _, x := range []int{0, 2, 3} {
			got := withNarrowNestedRegion.RGBAAt(x, y)
			want := withoutNestedFilter.RGBAAt(x, y)
			if got != want {
				t.Errorf("outside-region pixel (%d,%d) after nested narrow BackgroundAlpha = %#v, want outer full-region result %#v", x, y, got, want)
			}
		}
	}

	// The narrow inner primitive is active only on the offset column x=1. Its
	// clipped result must be observably different from the unfiltered target;
	// otherwise the outside-region equality above could pass without exercising
	// the nested primitive-region boundary at all.
	for y := 0; y < 2; y++ {
		got := withNarrowNestedRegion.RGBAAt(1, y)
		want := withoutNestedFilter.RGBAAt(1, y)
		if got == want {
			t.Errorf("inside-region pixel (1,%d) after nested narrow BackgroundAlpha = %#v, want a result distinct from unfiltered control %#v", y, got, want)
		}
	}
}
