package svg2image

import (
	"fmt"
	"image/color"
	"testing"
)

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
