package svg2image

import "testing"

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
