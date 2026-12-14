package svg2image

import "testing"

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
