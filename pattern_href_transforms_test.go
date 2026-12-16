package svg2image

import (
	"image"
	"testing"
)

// Pattern href transform inheritance and CSS transform interactions.

// ---- Merged from pattern_href_css_transform_test.go ----

func renderPatternHrefCSSTransformFixture(t *testing.T, baseAttrs, leafAttrs string) *image.RGBA {
	t.Helper()
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4" `+baseAttrs+`>
				<rect width="2" height="4" fill="#ff0000"/>
			</pattern>
			<pattern id="leaf" href="#base" `+leafAttrs+`/>
		</defs>
		<rect width="16" height="8" fill="url(#leaf)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 8
	img, err := Render(src, opts)
	if err != nil { t.Fatal(err) }
	return img
}

func TestPatternHrefDoesNotCopyReferencedInlineCSSTransform(t *testing.T) {
	img := renderPatternHrefCSSTransformFixture(t, `style="transform: translate(2px, 0px)"`, "")
	if got := img.RGBAAt(0, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("referencing Pattern should use its own default transform, got %#v at original tile origin", got)
	}
	if got := img.RGBAAt(2, 2); got.A != 0 {
		t.Fatalf("referenced Pattern inline style must not be copied through href, got %#v at translated position", got)
	}
}

func TestPatternHrefOwnInlineCSSTransformOverridesInheritedPatternTransform(t *testing.T) {
	img := renderPatternHrefCSSTransformFixture(t, `patternTransform="translate(6 0)"`, `style="transform: translate(2px, 0px)"`)
	if got := img.RGBAAt(0, 2); got.A != 0 {
		t.Fatalf("referencing Pattern CSS transform should move its tile, got %#v at original position", got)
	}
	if got := img.RGBAAt(2, 2); got.R < 240 || got.A < 240 {
		t.Fatalf("referencing Pattern CSS transform should override the inherited presentation attribute, got %#v", got)
	}
	if got := img.RGBAAt(6, 2); got.A != 0 {
		t.Fatalf("inherited patternTransform should not override the referencing Pattern CSS property, got %#v", got)
	}
}

// ---- Merged from pattern_href_multilevel_transform_test.go ----

func TestPatternHrefMultiLevelPatternTransformOverrides(t *testing.T) {
	tests := []struct {
		name            string
		baseTransform   string
		middleTransform string
		leafTransform   string
		redX            []int
		transparentX    []int
	}{
		{
			name:            "middle overrides base and leaf inherits middle",
			baseTransform:   "translate(1 0)",
			middleTransform: "translate(2 0)",
			redX:            []int{2, 6},
			transparentX:    []int{0, 1, 3, 4, 5, 7},
		},
		{
			name:          "leaf overrides base through an attribute-free middle",
			baseTransform: "translate(1 0)",
			leafTransform: "translate(3 0)",
			redX:          []int{3, 7},
			transparentX:  []int{0, 1, 2, 4, 5, 6},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			baseAttr := ""
			if tt.baseTransform != "" {
				baseAttr = ` patternTransform="` + tt.baseTransform + `"`
			}
			middleAttr := ""
			if tt.middleTransform != "" {
				middleAttr = ` patternTransform="` + tt.middleTransform + `"`
			}
			leafAttr := ""
			if tt.leafTransform != "" {
				leafAttr = ` patternTransform="` + tt.leafTransform + `"`
			}
			svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"` + baseAttr + `>
						<rect width="1" height="4" fill="red"/>
					</pattern>
					<pattern id="middle" href="#base"` + middleAttr + `/>
					<pattern id="leaf" href="#middle"` + leafAttr + `/>
				</defs>
				<rect width="8" height="4" fill="url(#leaf)"/>
			</svg>`

			img, err := Render([]byte(svg), Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range tt.redX {
				got := img.RGBAAt(x, 2)
				if got.R < 240 || got.A < 240 {
					t.Errorf("nearest inherited patternTransform should paint red at (%d,2), got %#v", x, got)
				}
			}
			for _, x := range tt.transparentX {
				if got := img.RGBAAt(x, 2); got.A != 0 {
					t.Errorf("overridden patternTransform painted unexpected pixel at (%d,2): %#v", x, got)
				}
			}
		})
	}
}

// ---- Merged from pattern_href_multilevel_transform_viewbox_test.go ----

func TestPatternHrefMultiLevelTransformComposesWithInheritedViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"
				viewBox="0 0 2 2">
				<rect width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" patternTransform="translate(2 0)"/>
			<pattern id="leaf" href="#middle"/>
		</defs>
		<rect width="8" height="4" fill="url(#leaf)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The base contributes the viewBox content mapping; the middle contributes
	// tile placement. The leaf must inherit both independently. The viewBox
	// scales the child to 2px wide, then patternTransform shifts the repeated
	// tile origin by 2px without changing the content mapping.
	for _, x := range []int{2, 3, 6, 7} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("inherited viewBox and patternTransform should paint red at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{0, 1, 4, 5} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("tile placement transform should leave x=%d transparent, got %#v", x, got)
		}
	}
}
