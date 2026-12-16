package svg2image

import (
	"fmt"
	"image"
	"image/color"
	"testing"
)

// Pattern href template inheritance, coordinate modes, and child/style semantics.

// ---- Merged from pattern_href_descriptive_children_inheritance_test.go ----

func TestPatternHrefDescriptiveChildrenInheritContentButDrawableChildrenReplaceIt(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="descriptive" href="#base">
				<title>Inherited drawing remains active</title>
				<desc>Descriptive children do not replace paint content</desc>
				<metadata>metadata payload</metadata>
			</pattern>
			<pattern id="drawable" href="#base">
				<title>Own drawing replaces inherited drawing</title>
				<rect width="2" height="4" fill="blue"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#descriptive)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#drawable)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	if got := img.RGBAAt(1, 2); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("descriptive-only children should inherit the base red drawing, got %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.R > 15 || got.A < 240 {
		t.Fatalf("own drawable child should replace inherited content with blue, got %#v", got)
	}
	if got := img.RGBAAt(7, 2); got.A != 0 {
		t.Fatalf("replacing content should not retain the inherited full-tile red rectangle, got %#v", got)
	}
}


func TestPatternHrefMultiLevelShadowContentUsesNearestNonDescriptiveTemplate(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base">
				<title>Middle has no drawable children</title>
				<metadata>Descriptive content does not replace base drawing</metadata>
			</pattern>
			<pattern id="leaf" href="#middle"/>
			<pattern id="override" href="#base">
				<rect width="2" height="4" fill="blue"/>
			</pattern>
			<pattern id="leaf-override" href="#override"/>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#leaf)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#leaf-override)"/>
		<rect x="8" y="0" width="4" height="4" fill="url(#base)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	if got := img.RGBAAt(1, 2); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Errorf("leaf should recursively clone base content through descriptive-only middle, got %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.R > 15 || got.A < 240 {
		t.Errorf("leaf should clone nearest template with drawable content, got %#v", got)
	}
	if got := img.RGBAAt(7, 2); got.A != 0 {
		t.Errorf("nearest template's own content should replace base content, got %#v", got)
	}
	if got := img.RGBAAt(9, 2); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Errorf("base template should remain independently renderable, got %#v", got)
	}
}

// ---- Merged from pattern_href_geometry_test.go ----

func TestPatternHrefInheritsTileGeometryAndTransform(t *testing.T) {
	tests := []struct {
		name         string
		derivedAttrs string
		paintedX     []int
		transparentX []int
		paintedY     []int
		transparentY []int
		sampleYAtX   int
	}{
		{
			name:         "inherits x y width height and patternTransform",
			paintedX:     []int{2, 3, 6, 7, 10, 11},
			transparentX: []int{0, 1, 4, 5, 8, 9},
			paintedY:     []int{2, 3, 6, 7},
			transparentY: []int{0, 1, 4, 5},
			sampleYAtX:   2,
		},
		{
			name:         "derived x and patternTransform override inherited values",
			derivedAttrs: ` x="0" patternTransform="translate(0 0)"`,
			paintedX:     []int{0, 1, 4, 5, 8, 9},
			transparentX: []int{2, 3, 6, 7, 10, 11},
			paintedY:     []int{2, 6},
			transparentY: []int{0, 3, 4, 7},
			sampleYAtX:   0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="8" viewBox="0 0 12 8">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" x="1" y="1" width="4" height="4" patternTransform="translate(1 1)">
						<rect width="2" height="2" fill="red"/>
					</pattern>
					<pattern id="derived" href="#base"` + tt.derivedAttrs + `/>
				</defs>
				<rect width="12" height="8" fill="url(#derived)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 12, Height: 8})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range tt.paintedX {
				got := img.RGBAAt(x, 2)
				if got.R < 240 || got.A < 240 {
					t.Errorf("expected inherited Pattern content at x=%d, got %#v", x, got)
				}
			}
			for _, x := range tt.transparentX {
				got := img.RGBAAt(x, 2)
				if got.A != 0 {
					t.Errorf("expected transparent Pattern gap at x=%d, got %#v", x, got)
				}
			}
			for _, y := range tt.paintedY {
				got := img.RGBAAt(tt.sampleYAtX, y)
				if got.R < 240 || got.A < 240 {
					t.Errorf("expected inherited Pattern content at y=%d, got %#v", y, got)
				}
			}
			for _, y := range tt.transparentY {
				got := img.RGBAAt(tt.sampleYAtX, y)
				if got.A != 0 {
					t.Errorf("expected transparent Pattern gap at y=%d, got %#v", y, got)
				}
			}
		})
	}
}

// ---- Merged from pattern_href_mixed_coordinate_modes_test.go ----

func TestPatternHrefInheritsMixedCoordinateModes(t *testing.T) {
	tests := []struct {
		name          string
		svg           string
		width         int
		height        int
		paintedX      []int
		transparentX  []int
		y             int
		red           bool
	}{
		{
			name: "user-space tile with inherited object-bounding-box content",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox" width="4" height="4">
						<rect width="0.25" height="1" fill="blue"/>
					</pattern>
					<pattern id="derived" href="#base"/>
				</defs>
				<rect width="8" height="4" fill="url(#derived)"/>
			</svg>`,
			width: 8, height: 4,
			paintedX: []int{0, 4},
			transparentX: []int{2, 6},
			y: 2,
		},
		{
			name: "object-bounding-box tile with inherited user-space content",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
				<defs>
					<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse" width="0.5" height="1">
						<rect width="2" height="4" fill="red"/>
					</pattern>
					<pattern id="derived" href="#base"/>
				</defs>
				<rect x="2" y="1" width="8" height="4" fill="url(#derived)"/>
			</svg>`,
			width: 12, height: 6,
			paintedX: []int{2, 6},
			transparentX: []int{4, 8},
			y: 2,
			red: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := Render([]byte(tt.svg), Options{Width: tt.width, Height: tt.height})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range tt.paintedX {
				got := img.RGBAAt(x, tt.y)
				if got.A < 240 {
					t.Errorf("inherited mixed-coordinate Pattern did not paint at (%d,%d): %#v", x, tt.y, got)
					continue
				}
				if tt.red && got.R < 240 {
					t.Errorf("expected inherited red content at (%d,%d): %#v", x, tt.y, got)
				}
				if !tt.red && got.B < 240 {
					t.Errorf("expected inherited blue content at (%d,%d): %#v", x, tt.y, got)
				}
			}
			for _, x := range tt.transparentX {
				if got := img.RGBAAt(x, tt.y); got.A != 0 {
					t.Errorf("expected transparent inherited tile gap at (%d,%d): %#v", x, tt.y, got)
				}
			}
		})
	}
}

// ---- Merged from pattern_href_multilevel_attribute_overrides_test.go ----

func TestPatternHrefMultiLevelAttributeOverridesComposeByNearestDefinition(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6" viewBox="0 0 8 6">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" x="0" y="0" width="4" height="4">
				<rect width="1" height="1" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" x="1" width="3"/>
			<pattern id="leaf" href="#middle" y="1" height="2"/>
		</defs>
		<rect width="8" height="6" fill="url(#leaf)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 6})
	if err != nil {
		t.Fatal(err)
	}

	for y := 0; y < 6; y++ {
		for x := 0; x < 8; x++ {
			wantPaint := x%3 == 1 && y%2 == 1
			got := img.RGBAAt(x, y)
			if wantPaint {
				if got.R < 240 || got.A < 240 {
					t.Errorf("nearest inherited x/width/y/height values should paint at (%d,%d), got %#v", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("overridden multi-level tile should be transparent at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}


func TestPatternHrefMultiLevelViewBoxAndAspectRatioInheritByNearestDefinition(t *testing.T) {
	base := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "base", "viewBox": "10 20 30 40", "preserveAspectRatio": "xMinYMin meet",
	}}
	middle := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "middle", "href": "#base", "preserveAspectRatio": "xMaxYMax slice",
	}}
	leaf := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "leaf", "href": "#middle", "viewBox": "1 2 3 4",
	}}
	ids := map[string]*svgNode{"base": base, "middle": middle, "leaf": leaf}

	resolved, ok := resolvePatternDefinition(leaf, ids, make(map[string]bool))
	if !ok || resolved == nil {
		t.Fatal("multi-level Pattern viewBox/aspect-ratio inheritance failed")
	}
	if got, want := resolved.attrs["viewBox"], "1 2 3 4"; got != want {
		t.Fatalf("nearest viewBox = %q, want %q", got, want)
	}
	if got, want := resolved.attrs["preserveAspectRatio"], "xMaxYMax slice"; got != want {
		t.Fatalf("nearest preserveAspectRatio = %q, want %q", got, want)
	}
}

func TestPatternHrefInheritsViewBoxAndAspectRatioFromBase(t *testing.T) {
	base := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "base", "viewBox": "10 20 30 40", "preserveAspectRatio": "xMidYMid meet",
	}}
	leaf := &svgNode{name: "pattern", attrs: map[string]string{"id": "leaf", "href": "#base"}}
	resolved, ok := resolvePatternDefinition(leaf, map[string]*svgNode{"base": base}, make(map[string]bool))
	if !ok || resolved == nil {
		t.Fatal("Pattern failed to inherit base definition")
	}
	if got := resolved.attrs["viewBox"]; got != "10 20 30 40" {
		t.Fatalf("inherited viewBox = %q, want %q", got, "10 20 30 40")
	}
	if got := resolved.attrs["preserveAspectRatio"]; got != "xMidYMid meet" {
		t.Fatalf("inherited preserveAspectRatio = %q, want %q", got, "xMidYMid meet")
	}
}


func TestPatternHrefMultiLevelAttributeResolutionPreservesLeafContent(t *testing.T) {
	baseContent := &svgNode{name: "rect", attrs: map[string]string{"fill": "red"}}
	leafContent := &svgNode{name: "circle", attrs: map[string]string{"fill": "blue"}}
	base := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "base", "x": "1", "y": "2", "width": "8", "height": "9",
		"patternUnits": "userSpaceOnUse", "patternContentUnits": "objectBoundingBox",
	}, children: []*svgNode{baseContent}}
	middle := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "middle", "href": "#base", "x": "3",
	}, children: []*svgNode{{name: "title"}}}
	leaf := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "leaf", "href": "#middle", "y": "4",
	}, children: []*svgNode{leafContent}}

	resolved, ok := resolvePatternDefinition(leaf, map[string]*svgNode{
		"base": base, "middle": middle, "leaf": leaf,
	}, make(map[string]bool))
	if !ok || resolved == nil {
		t.Fatal("multi-level Pattern template resolution failed")
	}
	want := map[string]string{
		"x": "3", "y": "4", "width": "8", "height": "9",
		"patternUnits": "userSpaceOnUse", "patternContentUnits": "objectBoundingBox",
	}
	for key, value := range want {
		if got := resolved.attrs[key]; got != value {
			t.Errorf("resolved %s = %q, want nearest template value %q", key, got, value)
		}
	}
	if len(resolved.children) != 1 || resolved.children[0] != leafContent {
		t.Fatalf("leaf drawable content must replace inherited template content: %#v", resolved.children)
	}
}

func TestPatternInvalidOptionalHrefKeepsOwnContentWhenAttributesAreMissing(t *testing.T) {
	content := &svgNode{name: "rect", attrs: map[string]string{"fill": "red"}}
	node := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "self", "href": "#missing", "width": "4", "height": "4",
		"patternUnits": "userSpaceOnUse",
	}, children: []*svgNode{content}}

	resolved, ok := resolvePatternDefinition(node, map[string]*svgNode{"self": node}, make(map[string]bool))
	if !ok || resolved == nil {
		t.Fatal("an invalid optional template reference must not invalidate the Pattern")
	}
	if len(resolved.children) != 1 || resolved.children[0] != content {
		t.Fatalf("own drawable content must survive an invalid optional href: %#v", resolved.children)
	}
	if _, exists := resolved.attrs["x"]; exists {
		t.Fatal("missing x must remain absent so the initial value is applied")
	}
}

// ---- Merged from pattern_href_multilevel_coordinate_units_test.go ----

func TestPatternHrefMultiLevelCoordinateUnitOverrides(t *testing.T) {
	tests := []struct {
		name string
		svg string
		width, height int
		paintedX []int
		transparentX []int
		wantRed bool
	}{
		{
			name: "middle overrides inherited patternUnits while content units remain inherited",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
				<defs>
					<pattern id="base" patternUnits="objectBoundingBox" patternContentUnits="userSpaceOnUse"
						x="0" y="0" width="50%" height="100%">
						<rect x="0" y="0" width="2" height="4" fill="red"/>
					</pattern>
					<pattern id="middle" href="#base" patternUnits="userSpaceOnUse" width="4" height="4"/>
					<pattern id="leaf" href="#middle"/>
				</defs>
				<rect x="2" y="1" width="8" height="4" fill="url(#leaf)"/>
			</svg>`,
			width: 12, height: 6,
			paintedX: []int{4, 5, 8, 9},
			transparentX: []int{2, 3, 6, 7},
			wantRed: true,
		},
		{
			name: "middle overrides inherited patternContentUnits while tile units remain inherited",
			svg: `<svg xmlns="http://www.w3.org/2000/svg" width="12" height="6" viewBox="0 0 12 6">
				<defs>
					<pattern id="base" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
						x="0" y="0" width="4" height="4">
						<rect x="0" y="0" width="25%" height="100%" fill="blue"/>
					</pattern>
					<pattern id="middle" href="#base" patternContentUnits="userSpaceOnUse"/>
					<pattern id="leaf" href="#middle"/>
				</defs>
				<rect x="2" y="1" width="8" height="4" fill="url(#leaf)"/>
			</svg>`,
			width: 12, height: 6,
			paintedX: []int{2, 4, 5, 6, 8, 9},
			transparentX: []int{3, 7},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			img, err := Render([]byte(tt.svg), Options{Width: tt.width, Height: tt.height})
			if err != nil {
				t.Fatal(err)
			}
			for _, x := range tt.paintedX {
				got := img.RGBAAt(x, 2)
				if got.A < 240 {
					t.Errorf("inherited coordinate units did not paint at (%d,2): %#v", x, got)
					continue
				}
				if tt.wantRed && got.R < 240 {
					t.Errorf("expected inherited red content at (%d,2): %#v", x, got)
				}
				if !tt.wantRed && got.B < 240 {
					t.Errorf("expected overridden blue content at (%d,2): %#v", x, got)
				}
			}
			for _, x := range tt.transparentX {
				if got := img.RGBAAt(x, 2); got.A != 0 {
					t.Errorf("coordinate-unit override painted unexpected pixel at (%d,2): %#v", x, got)
				}
			}
		})
	}
}

// ---- Merged from pattern_href_multilevel_inheritance_test.go ----

func TestPatternHrefMultiLevelInheritanceCombinesNearestAttributesAndBaseChildren(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" width="2"/>
			<pattern id="leaf" href="#middle"/>
		</defs>
		<rect width="8" height="4" fill="url(#leaf)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	for _, x := range []int{0, 1, 2, 3, 4, 7} {
		if got := img.RGBAAt(x, 2); got.R < 240 || got.A < 240 {
			t.Fatalf("multi-level Pattern should inherit nearest width and base children; pixel x=%d = %#v", x, got)
		}
	}
}

// ---- Merged from pattern_href_style_inheritance_test.go ----

func TestPatternHrefDoesNotCopyTemplatePresentationAttributes(t *testing.T) {
	tests := []struct {
		name        string
		derivedFill string
		want        string
	}{
		{name: "inherits from derived Pattern ancestors", want: "green"},
		{name: "derived Pattern presentation attribute wins", derivedFill: ` fill="blue"`, want: "blue"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
				<g fill="green">
					<defs>
						<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4" fill="red">
							<rect width="2" height="4"/>
						</pattern>
						<pattern id="derived" href="#base"` + tt.derivedFill + `/>
				</defs>
				</g>
				<rect width="8" height="4" fill="url(#derived)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			got := img.RGBAAt(0, 2)
			switch tt.want {
			case "green":
				if got.G < 180 || got.R > 80 || got.B > 80 || got.A < 240 {
					t.Fatalf("template fill must not override derived Pattern ancestor fill; got %#v", got)
				}
			case "blue":
				if got.B < 180 || got.R > 80 || got.G > 80 || got.A < 240 {
					t.Fatalf("derived Pattern fill should override its ancestor; got %#v", got)
				}
			}
			if gap := img.RGBAAt(3, 2); gap.A != 0 {
				t.Fatalf("transparent template tile gap was unexpectedly painted: %#v", gap)
			}
		})
	}
}

func TestPatternHrefMultiLevelShadowContentUsesLeafHostStyles(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<g fill="green" color="#00aa00">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4" fill="red" color="red">
					<rect x="0" width="1" height="4"/>
					<rect x="1" width="1" height="4" fill="currentColor"/>
					<rect x="2" width="1" height="4" fill="blue"/>
				</pattern>
				<pattern id="middle" href="#base" style="fill: purple; color: purple"/>
				<pattern id="leaf" href="#middle"/>
			</defs>
		</g>
		<rect width="8" height="4" fill="url(#leaf)" color="red"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	cases := []struct {
		x    int
		want string
	}{
		{x: 0, want: "green"},
		{x: 1, want: "currentColor from leaf ancestor"},
		{x: 2, want: "explicit child blue"},
	}
	for _, tc := range cases {
		got := img.RGBAAt(tc.x, 2)
		switch tc.want {
		case "green":
			if got.G < 180 || got.R > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("multi-level template content should inherit leaf ancestor fill at x=%d; got %#v", tc.x, got)
			}
		case "currentColor from leaf ancestor":
			if got.G < 150 || got.R > 80 || got.B > 80 || got.A < 240 {
				t.Errorf("currentColor in cloned content should resolve against leaf host ancestry at x=%d; got %#v", tc.x, got)
			}
		case "explicit child blue":
			if got.B < 180 || got.R > 80 || got.G > 80 || got.A < 240 {
				t.Errorf("explicit child presentation attribute should override inherited host style at x=%d; got %#v", tc.x, got)
			}
		}
	}
	if gap := img.RGBAAt(3, 2); gap.A != 0 {
		t.Fatalf("unpainted area of the cloned template tile should remain transparent: %#v", gap)
	}
}

// --- Consolidated from pattern_href_multilevel_viewbox_render_test.go ---
func TestPatternHrefMultiLevelViewBoxAndPreserveAspectRatioRender(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="none">
				<rect width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" preserveAspectRatio="xMidYMid meet"/>
			<pattern id="leaf" href="#middle"/>
		</defs>
		<rect width="8" height="4" fill="url(#leaf)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The base supplies viewBox through two href edges. The middle overrides
	// preserveAspectRatio, so the 4x2 viewBox is centered vertically in the
	// 4x4 tile (meet), rather than stretched vertically (none).
	for _, x := range []int{0, 4} {
		for _, y := range []int{1, 2} {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("inherited viewBox with nearest preserveAspectRatio should paint at (%d,%d), got %#v", x, y, got)
			}
		}
		for _, y := range []int{0, 3} {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("meet alignment should leave vertical tile margin at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}


func TestPatternHrefLeafPreserveAspectRatioOverridesMiddleViewBox(t *testing.T) {
	inherited := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8"><defs>
		<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"
			viewBox="10 20 4 2" preserveAspectRatio="none">
			<rect x="20" y="30" width="1" height="1" fill="red"/>
			<rect x="21" y="31" width="1" height="1" fill="blue"/>
		</pattern>
		<pattern id="middle" href="#base" viewBox="20 30 2 4"/>
		<pattern id="leaf" href="#middle" preserveAspectRatio="xMaxYMin slice"/>
	</defs><rect width="16" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" width="4" height="4"
			viewBox="20 30 2 4" preserveAspectRatio="xMaxYMin slice">
			<rect x="20" y="30" width="1" height="1" fill="red"/>
			<rect x="21" y="31" width="1" height="1" fill="blue"/>
		</pattern>
	</defs><rect width="16" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(explicit effective definition): %v", err) }
	got, err := Render(inherited, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(multi-level href definition): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternNegativeViewBoxExtentActsAsUnspecified(t *testing.T) {
	cases := []struct {
		name, viewBox string
	}{
		{name: "negative width", viewBox: "0 0 -4 4"},
		{name: "negative height", viewBox: "0 0 4 -4"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withInvalidViewBox := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" viewBox="` + tc.viewBox + `">
					<rect width="2" height="2" fill="red"/>
				</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
			</svg>`)
			withoutViewBox := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4">
					<rect width="2" height="2" fill="red"/>
				</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
			</svg>`)
			want, err := Render(withoutViewBox, Options{Width: 8, Height: 4})
			if err != nil { t.Fatalf("Render(without viewBox): %v", err) }
			got, err := Render(withInvalidViewBox, Options{Width: 8, Height: 4})
			if err != nil { t.Fatalf("Render(negative viewBox extent): %v", err) }
			assertUseContextPatternImagesEqual(t, want, got)
		})
	}
}

func TestPatternNegativeViewBoxExtentFallsBackToContextualContentUnits(t *testing.T) {
	withInvalidViewBox := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
			width="4" height="4" viewBox="0 0 -4 4">
			<rect width="0.5" height="0.5" fill="blue"/>
		</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	withoutViewBox := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
			width="4" height="4">
			<rect width="0.5" height="0.5" fill="blue"/>
		</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	want, err := Render(withoutViewBox, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(without viewBox): %v", err) }
	got, err := Render(withInvalidViewBox, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(negative viewBox extent): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternInvalidPreserveAspectRatioUsesInitialValue(t *testing.T) {
	cases := []struct { name, preserve string }{
		{name: "removed defer keyword", preserve: "defer xMaxYMax slice"},
		{name: "invalid meet-or-slice keyword", preserve: "xMaxYMax stretch"},
		{name: "too many tokens", preserve: "xMaxYMax slice extra"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withInvalidPAR := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
					viewBox="0 0 2 4" preserveAspectRatio="` + tc.preserve + `">
					<rect width="2" height="4" fill="red"/>
				</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
			</svg>`)
			defaultPAR := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
					viewBox="0 0 2 4">
					<rect width="2" height="4" fill="red"/>
				</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
			</svg>`)
			want, err := Render(defaultPAR, Options{Width: 8, Height: 4})
			if err != nil { t.Fatalf("Render(default preserveAspectRatio): %v", err) }
			got, err := Render(withInvalidPAR, Options{Width: 8, Height: 4})
			if err != nil { t.Fatalf("Render(invalid preserveAspectRatio): %v", err) }
			assertUseContextPatternImagesEqual(t, want, got)
		})
	}
}

func TestPatternPreserveAspectRatioNoneIgnoresMeetOrSlice(t *testing.T) {
	withSlice := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
			viewBox="0 0 2 4" preserveAspectRatio="none slice">
			<rect width="2" height="4" fill="blue"/>
		</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	withoutMode := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
			viewBox="0 0 2 4" preserveAspectRatio="none">
			<rect width="2" height="4" fill="blue"/>
		</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	want, err := Render(withoutMode, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(none): %v", err) }
	got, err := Render(withSlice, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(none slice): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

// ---- Merged from pattern_href_multilevel_viewbox_content_units_test.go ----

func TestPatternHrefMultiLevelViewBoxOverridesInheritedContentUnits(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"
				patternContentUnits="objectBoundingBox">
				<rect width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" viewBox="0 0 4 2" preserveAspectRatio="none"/>
			<pattern id="leaf" href="#middle"/>
		</defs>
		<rect width="8" height="4" fill="url(#leaf)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// patternContentUnits comes from the base, while viewBox comes from the
	// middle. The inherited viewBox establishes the child coordinate system,
	// so the 1-unit-wide rectangle stays 1px wide instead of being scaled to
	// the full 4px object-bounding-box tile.
	for _, x := range []int{0, 4} {
		for y := 0; y < 4; y++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("viewBox content should paint the narrow inherited child at (%d,%d), got %#v", x, y, got)
			}
		}
		for _, dx := range []int{1, 2, 3} {
			if got := img.RGBAAt(x+dx, 2); got.A != 0 {
				t.Errorf("inherited patternContentUnits must not scale content under viewBox at (%d,2): %#v", x+dx, got)
			}
		}
	}
}

// --- Consolidated from pattern_href_references_test.go ---
// Pattern href reference validity, precedence, cycle, depth, and fallback behavior.

// ---- Merged from pattern_href_initial_values_test.go ----

func TestPatternHrefInvalidTailUsesPatternInitialValues(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
		width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" href="#missing" width="50%" height="100%">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<pattern id="derived" href="#base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	// With no inherited patternUnits, the initial value is objectBoundingBox:
	// 50% of the 8px target gives a 4px tile. patternContentUnits defaults to
	// userSpaceOnUse, so the 2px child occupies half of each tile.
	for _, x := range []int{0, 1, 4, 5} {
		got := img.RGBAAt(x, 2)
		if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
			t.Errorf("initial-value tile should paint red at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("initial-value content coordinate system should leave tile gap at x=%d transparent, got %#v", x, got)
		}
	}
}

// ---- Merged from pattern_href_invalid_intermediate_reference_test.go ----

func TestPatternHrefInvalidIntermediateReferencePreservesOwnContentAndIndependentPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="blue"/>
			</pattern>
			<pattern id="broken" href="#missing" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="green"/>
			</pattern>
			<pattern id="derived" href="#broken" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="independent" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="blue"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#derived)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#independent)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render should tolerate an invalid intermediate Pattern reference: %v", err)
	}
	if got := img.RGBAAt(1, 2); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("invalid intermediate template href must not discard the derived Pattern's own red content: %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("independent Pattern should remain renderable, got %#v", got)
	}
}

// ---- Merged from pattern_href_invalid_precedence_test.go ----

func TestPatternInvalidHrefDoesNotFallBackToXLinkHref(t *testing.T) {
	tests := []struct {
		name  string
		href  string
		extra string
	}{
		{name: "missing local target", href: "#missing"},
		{name: "empty href attribute", href: ""},
		{name: "whitespace-only href attribute", href: "   "},
		{name: "wrong element type", href: "#shape", extra: `<rect id="shape" width="4" height="4" fill="red"/>`},
		{name: "external target", href: "https://example.invalid/pattern.svg#base"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
				xmlns:xlink="http://www.w3.org/1999/xlink"
				width="8" height="4" viewBox="0 0 8 4">
				<defs>
					` + tt.extra + `
					<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
						<rect width="4" height="4" fill="blue"/>
					</pattern>
					<pattern id="derived" href="` + tt.href + `" xlink:href="#base"/>
				</defs>
				<rect width="8" height="4" fill="url(#derived)"/>
			</svg>`)

			img, err := Render(src, Options{Width: 8, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			for y := 0; y < img.Bounds().Dy(); y++ {
				for x := 0; x < img.Bounds().Dx(); x++ {
					if got := img.RGBAAt(x, y); got.A != 0 {
						t.Fatalf("invalid authoritative href must not fall back to xlink:href; pixel (%d,%d) = %#v", x, y, got)
					}
				}
			}
		})
	}
}

// ---- Merged from pattern_href_invalid_reference_test.go ----

func TestPatternHrefRejectsUnresolvedReferences(t *testing.T) {
	tests := []struct {
		name  string
		href  string
		extra string
	}{
		{name: "missing local target", href: "#missing"},
		{name: "target is not a pattern", href: "#shape", extra: `<rect id="shape" width="4" height="4" fill="blue"/>`},
		{name: "external target is unsupported", href: "https://example.invalid/pattern.svg#base"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4" viewBox="0 0 4 4">
				<defs>
					` + tt.extra + `
					<pattern id="derived" href="` + tt.href + `" patternUnits="userSpaceOnUse" width="4" height="4">
						<rect width="4" height="4" fill="red"/>
					</pattern>
				</defs>
				<rect width="4" height="4" fill="url(#derived)"/>
			</svg>`)
			img, err := Render(src, Options{Width: 4, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			if got := img.RGBAAt(2, 2); got.A != 0 {
				t.Fatalf("unresolved Pattern href must fail closed, got %#v", got)
			}
		})
	}
}

// ---- Merged from pattern_href_precedence_test.go ----

func TestPatternHrefTakesPrecedenceOverXLinkHref(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
		xmlns:xlink="http://www.w3.org/1999/xlink"
		width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="href-base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="red"/>
			</pattern>
			<pattern id="xlink-base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived" href="#href-base" xlink:href="#xlink-base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}

	got := color.NRGBAModel.Convert(img.At(0, 2)).(color.NRGBA)
	if got.R < 240 || got.B > 10 || got.A < 240 {
		t.Fatalf("unprefixed href should take precedence over xlink:href: %#v", got)
	}
	gap := img.RGBAAt(3, 2)
	if gap.A != 0 {
		t.Fatalf("inherited tile gap should remain transparent: %#v", gap)
	}
}

// ---- Merged from pattern_href_reference_depth_test.go ----

func makePatternHrefChain(length int) (*svgNode, map[string]*svgNode) {
	ids := make(map[string]*svgNode, length)
	for i := 0; i < length; i++ {
		attrs := map[string]string{"id": fmt.Sprintf("p%d", i)}
		if i+1 < length {
			attrs["href"] = fmt.Sprintf("#p%d", i+1)
		}
		ids[attrs["id"]] = &svgNode{name: "pattern", attrs: attrs}
	}
	return ids["p0"], ids
}

func TestPatternHrefReferenceDepthAcceptsLimitAndStopsInheritanceBeyondLimit(t *testing.T) {
	t.Run("at limit", func(t *testing.T) {
		root, ids := makePatternHrefChain(maxSVGReferenceDepth)
		resolved, ok := resolvePatternDefinition(root, ids, make(map[string]bool))
		if !ok || resolved == nil {
			t.Fatalf("Pattern href chain at depth limit %d should resolve", maxSVGReferenceDepth)
		}
	})

	t.Run("over limit", func(t *testing.T) {
		root, ids := makePatternHrefChain(maxSVGReferenceDepth + 1)
		visiting := make(map[string]bool)
		resolved, ok := resolvePatternDefinition(root, ids, visiting)
		if !ok || resolved == nil {
			t.Fatalf("local Pattern should remain usable when its optional href chain exceeds depth %d", maxSVGReferenceDepth)
		}
		if _, exists := resolved.attrs["width"]; exists {
			t.Fatal("width must remain unresolved after the over-depth template chain is stopped")
		}
		if len(visiting) != 0 {
			t.Fatalf("resolution leaked %d entries in the visiting set", len(visiting))
		}

		independent := &svgNode{name: "pattern", attrs: map[string]string{"id": "independent"}}
		ids["independent"] = independent
		resolved, ok = resolvePatternDefinition(independent, ids, visiting)
		if !ok || resolved == nil {
			t.Fatal("independent Pattern should resolve after an over-depth chain is rejected")
		}
	})
}


func FuzzResolvePatternDefinitionTerminatesAndCleansVisiting(f *testing.F) {
	f.Add([]byte{0})
	f.Add([]byte{1, 2, 3, 0, 4, 5, 6, 7})
	f.Add([]byte{255, 254, 253, 252, 251, 250, 249, 248})
	f.Add([]byte{0, 0, 0, 0, 0, 0, 0, 0})

	f.Fuzz(func(t *testing.T, edges []byte) {
		// Bound graph construction so fuzzing explores resolver behavior,
		// rather than spending time allocating enormous synthetic documents.
		if len(edges) > maxSVGReferenceDepth*2 {
			t.Skip()
		}
		count := len(edges)
		if count == 0 {
			count = 1
		}
		ids := make(map[string]*svgNode, count)
		nodes := make([]*svgNode, count)
		for i := range nodes {
			id := fmt.Sprintf("fuzz-%d", i)
			nodes[i] = &svgNode{name: "pattern", attrs: map[string]string{"id": id}}
			ids[id] = nodes[i]
		}
		for i := range nodes {
			if i >= len(edges) || edges[i] == 0 {
				continue
			}
			target := int(edges[i]) % count
			nodes[i].attrs["href"] = "#fuzz-" + fmt.Sprint(target)
		}

		visiting := make(map[string]bool)
		resolved, ok := resolvePatternDefinition(nodes[0], ids, visiting)
		if len(visiting) != 0 {
			t.Fatalf("resolver leaked %d visiting entries after resolution (ok=%v resolved=%v)", len(visiting), ok, resolved != nil)
		}
		if ok != (resolved != nil) {
			t.Fatalf("resolver returned inconsistent result: ok=%v resolved=%v", ok, resolved != nil)
		}

		// Reusing the same visiting map must not inherit stale cycle state.
		resolvedAgain, okAgain := resolvePatternDefinition(nodes[0], ids, visiting)
		if len(visiting) != 0 {
			t.Fatalf("second resolution leaked %d visiting entries", len(visiting))
		}
		if okAgain != ok || (resolvedAgain != nil) != (resolved != nil) {
			t.Fatalf("resolution changed across identical calls: first=(%v,%v) second=(%v,%v)",
				ok, resolved != nil, okAgain, resolvedAgain != nil)
		}
	})
}

// ---- Merged from pattern_href_self_contained_test.go ----

func TestSelfContainedPatternDoesNotRequireHrefResolution(t *testing.T) {
	tests := []struct {
		name string
		href string
		extra string
	}{
		{name: "missing local target", href: "#missing"},
		{name: "wrong element type", href: "#shape", extra: `<rect id="shape" width="1" height="1"/>`},
		{name: "external target", href: "https://example.invalid/pattern.svg#base"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
				width="4" height="4" viewBox="0 0 4 4">
				<defs>
					` + tt.extra + `
					<pattern id="self" href="` + tt.href + `"
						x="0" y="0" width="4" height="4"
						patternUnits="userSpaceOnUse"
						patternContentUnits="userSpaceOnUse"
						patternTransform="translate(0 0)"
						viewBox="0 0 4 4"
						preserveAspectRatio="none">
						<rect width="4" height="4" fill="red"/>
					</pattern>
				</defs>
				<rect width="4" height="4" fill="url(#self)"/>
			</svg>`)

			img, err := Render(src, Options{Width: 4, Height: 4})
			if err != nil {
				t.Fatal(err)
			}
			got := img.RGBAAt(2, 2)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Fatalf("self-contained Pattern must render without resolving optional href: %#v", got)
			}
		})
	}
}

// ---- Merged from pattern_href_three_node_cycle_test.go ----

func TestPatternHrefThreeNodeCyclePreservesOwnContentAndIndependentPattern(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="a" href="#b" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="4" height="4" fill="red"/>
			</pattern>
			<pattern id="b" href="#c"/>
			<pattern id="c" href="#a"/>
			<pattern id="independent" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="blue"/>
			</pattern>
		</defs>
		<rect x="0" y="0" width="4" height="4" fill="url(#a)"/>
		<rect x="4" y="0" width="4" height="4" fill="url(#independent)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("three-node Pattern href cycle should fail safely: %v", err)
	}
	if got := img.RGBAAt(1, 2); got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
		t.Fatalf("cyclic optional href must not discard the current Pattern's own red content: %#v", got)
	}
	if got := img.RGBAAt(5, 2); got.B < 240 || got.A < 240 {
		t.Fatalf("independent Pattern should still paint after cycle resolution: %#v", got)
	}
	if got := img.RGBAAt(7, 2); got.A != 0 {
		t.Fatalf("independent Pattern transparent tile gap was lost: %#v", got)
	}
}

// ---- Merged from pattern_href_whitespace_fallback_test.go ----

func TestPatternWhitespaceHrefDoesNotFallBackToXLinkHref(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
		xmlns:xlink="http://www.w3.org/1999/xlink"
		width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived" href="   " xlink:href="#base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("present whitespace href must suppress legacy fallback; pixel (%d,%d) = %#v", x, y, got)
			}
		}
	}
}

func TestPatternUsesXLinkHrefWhenHrefAttributeIsAbsent(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg"
		xmlns:xlink="http://www.w3.org/1999/xlink"
		width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4">
				<rect width="2" height="4" fill="blue"/>
			</pattern>
			<pattern id="derived" xlink:href="#base"/>
		</defs>
		<rect width="8" height="4" fill="url(#derived)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatal(err)
	}
	got := img.RGBAAt(0, 2)
	if got.B < 240 || got.A < 240 {
		t.Fatalf("xlink:href should be used when href is absent: %#v", got)
	}
	if gap := img.RGBAAt(3, 2); gap.A != 0 {
		t.Fatalf("inherited tile gap should remain transparent: %#v", gap)
	}
}

// --- Consolidated from pattern_href_transforms_test.go ---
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
