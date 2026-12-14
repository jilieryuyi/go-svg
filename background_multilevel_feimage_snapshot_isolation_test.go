package svg2image

import (
	"image"
	"strings"
	"testing"
)

func TestMultiLevelFeImageBackgroundAlphaKeepsOuterBackdropSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedFilter bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		if nestedFilter {
			innerFilter = `<filter id="inner-mask">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			` + innerFilter + `
			<filter id="middle-filter">
				<feImage href="#inner-target" x="0" y="0" width="2" height="2"/>
			</filter>
			<filter id="outer-filter">
				<feImage href="#middle-target" x="0" y="0" width="2" height="2"/>
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<rect id="inner-target" x="0" y="0" width="2" height="2" fill="lime" ` + func() string {
				if nestedFilter {
					return `filter="url(#inner-mask)"`
				}
				return ""
			}() + `/>
			<rect id="middle-target" x="0" y="0" width="2" height="2" fill="yellow" filter="url(#middle-filter)"/>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render multi-level feImage fixture (nestedFilter=%t): %v", nestedFilter, err)
		}
		return dst
	}

	withNestedFilter := render(t, true)
	withoutNestedFilter := render(t, false)
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got, want := withNestedFilter.RGBAAt(x, y), withoutNestedFilter.RGBAAt(x, y)
			if got != want {
				t.Fatalf("pixel (%d,%d) with nested BackgroundAlpha = %#v, without nested filter = %#v; nested feImage must not replace or mutate the caller backdrop snapshot", x, y, got, want)
			}
		}
	}
}
