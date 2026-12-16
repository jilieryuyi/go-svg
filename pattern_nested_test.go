package svg2image

import (
	"testing"
)

// --- Consolidated from pattern_nested_failure_cache_retry_test.go ---
func TestOuterContextualPatternDoesNotCacheFailedNestedPatternAndCanRetry(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	brokenFilter := &svgNode{
		name: "filter",
		children: []*svgNode{{name: "feUnsupported"}},
	}
	innerChild := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "0.25", "height": "1",
			"fill": "blue", "filter": "url(#broken-filter)",
		},
	}
	inner := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "inner-failing-pattern",
		content: []*svgNode{innerChild},
		ids: map[string]*svgNode{"broken-filter": brokenFilter},
		budget: budget,
	}
	outer := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		contextual: true, definitionID: "outer-pattern",
		content: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "1", "height": "1",
				"fill": "url(#inner)",
			},
		}},
		patterns: map[string]*svgPattern{"inner": inner},
		budget: budget,
	}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}

	if tile := outer.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("outer Pattern published a tile after its nested Pattern failed")
	}
	cache := budget.patternContextCacheForRender()
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("failed nested build left published resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if len(cache.buildingDefinitions) != 0 {
		t.Fatalf("failed nested build left active definitions: %v", cache.buildingDefinitions)
	}

	// Repair only the nested definition and retry with the same outer Pattern,
	// budget, and target context. A cached transparent outer tile would make
	// this retry remain blank.
	delete(innerChild.attrs, "filter")
	tile := outer.contextualTile(bounds, identity())
	if tile == nil {
		t.Fatal("outer Pattern did not recover after nested Pattern was repaired")
	}
	painted := false
	for y := 0; y < tile.Bounds().Dy(); y++ {
		for x := 0; x < tile.Bounds().Dx(); x++ {
			if tile.RGBAAt(x, y).A != 0 {
				painted = true
				break
			}
		}
	}
	if !painted {
		t.Fatal("retried outer Pattern tile remained transparent")
	}
	if len(cache.entries) != 2 || cache.pixels != 32 || budget.usedPixels != 32 {
		t.Fatalf("successful nested retry accounting: entries=%d cachePixels=%d reserved=%d, want 2/32/32",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("closing cache retained %d temporary pixels", budget.usedPixels)
	}
}

// --- Consolidated from pattern_nested_invalid_sampling_retry_test.go ---
func TestInvalidNestedContextualPatternSamplingAbortsOuterCache(t *testing.T) {
	tests := []struct {
		name    string
		breakIt func(*svgPattern)
		repair  func(*svgPattern)
	}{
		{
			name: "unsupported tile units",
			breakIt: func(p *svgPattern) { p.units = "unsupportedUnits" },
			repair:  func(p *svgPattern) { p.units = "userSpaceOnUse" },
		},
		{
			name: "non-positive tile dimensions",
			breakIt: func(p *svgPattern) { p.width = 0 },
			repair:  func(p *svgPattern) { p.width = 2 },
		},
		{
			name: "invalid viewport percentage",
			breakIt: func(p *svgPattern) {
				p.dynamicViewportCoordinates = true
				p.rawWidth = "invalid%"
				p.rawHeight = "50%"
			},
			repair: func(p *svgPattern) { p.rawWidth = "50%"; p.rawHeight = "50%" },
		},
		{
			name: "unsupported content units",
			breakIt: func(p *svgPattern) { p.contentUnits = "unsupportedContentUnits" },
			repair:  func(p *svgPattern) { p.contentUnits = "objectBoundingBox" },
		},
		{
			name: "non-invertible pattern transform",
			breakIt: func(p *svgPattern) { p.transform = matrix{} },
			repair:  func(p *svgPattern) { p.transform = identity() },
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			budget := &temporarySurfaceBudget{
				viewportWidth:  4,
				viewportHeight: 4,
			}
			inner := &svgPattern{
				width: 2, height: 2, scaleX: 1, scaleY: 1,
				units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
				transform: identity(),
				contextual: true, definitionID: "invalid-inner-" + tt.name,
				content: []*svgNode{{
					name: "rect",
					attrs: map[string]string{"width": "1", "height": "1", "fill": "blue"},
				}},
				budget: budget,
			}
			tt.breakIt(inner)
			outer := &svgPattern{
				width: 2, height: 2, scaleX: 1, scaleY: 1,
				units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
				transform: identity(),
				contextual: true, definitionID: "outer-around-" + tt.name,
				content: []*svgNode{{
					name: "rect",
					attrs: map[string]string{"width": "1", "height": "1", "fill": "url(#inner)"},
				}},
				patterns: map[string]*svgPattern{"inner": inner},
				budget: budget,
			}
			bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}

			if tile := outer.contextualTile(bounds, identity()); tile != nil {
				t.Fatal("outer tile was published after invalid nested Pattern sampling")
			}
			cache := budget.patternContextCacheForRender()
			if len(cache.entries) != 0 || budget.usedPixels != 0 || len(cache.buildingDefinitions) != 0 {
				t.Fatalf("invalid nested sampling leaked cache state: entries=%d reserved=%d building=%d", len(cache.entries), budget.usedPixels, len(cache.buildingDefinitions))
			}

			// Repair the nested definition and retry the exact same outer context.
			tt.repair(inner)
			tile := outer.contextualTile(bounds, identity())
			if tile == nil {
				t.Fatal("outer tile did not recover after nested Pattern was repaired")
			}
			painted := false
			for y := 0; y < tile.Bounds().Dy(); y++ {
				for x := 0; x < tile.Bounds().Dx(); x++ {
					if _, _, _, a := tile.At(x, y).RGBA(); a != 0 {
						painted = true
						break
					}
				}
			}
			if !painted {
				t.Fatal("recovered outer tile remained transparent")
			}
			if len(cache.entries) != 2 {
				t.Fatalf("successful nested recovery cached %d entries, want 2", len(cache.entries))
			}
			if len(cache.buildingDefinitions) != 0 {
				t.Fatalf("successful nested recovery retained %d active build markers", len(cache.buildingDefinitions))
			}
			budget.closePatternContextCache()
			if budget.usedPixels != 0 {
				t.Fatalf("cache close retained %d temporary pixels", budget.usedPixels)
			}
		})
	}
}

// --- Consolidated from pattern_nested_viewport_percent_meet_slice_render_test.go ---
func TestPatternPercentagesWithNestedViewBoxMeetAndSlice(t *testing.T) {
	tests := []struct {
		name, preserve string
		marks, gaps [][2]int
	}{
		{
			name: "meet letterboxes vertically",
			preserve: "xMidYMid meet",
			// The 16x8 viewBox is centered in a 16x12 viewport.
			// Percentage tile geometry is 8x4 at user coordinate (4,2).
			marks: [][2]int{{10, 6}, {18, 6}, {10, 10}, {18, 10}},
			gaps: [][2]int{{14, 6}, {10, 8}, {16, 10}},
		},
		{
			name: "slice crops horizontally",
			preserve: "xMidYMid slice",
			// Slice scales the viewBox by 1.5 and crops 4 viewport
			// units from each horizontal side. Tile period becomes 12x6.
			marks: [][2]int{{20, 6}, {20, 12}},
			gaps: [][2]int{{16, 6}, {20, 9}, {23, 6}},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="28" viewBox="0 0 48 28">
				<defs>
					<pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="userSpaceOnUse"
						x="25%" y="25%" width="50%" height="50%">
						<rect width="2" height="2" fill="red"/>
					</pattern>
				</defs>
				<svg x="8" y="2" width="16" height="12" viewBox="10 20 16 8"
					preserveAspectRatio="` + tt.preserve + `" overflow="hidden">
					<rect x="10" y="20" width="16" height="8" fill="url(#p)"/>
				</svg>
			</svg>`)
			img, err := Render(src, Options{Width: 48, Height: 28})
			if err != nil {
				t.Fatalf("Render failed: %v", err)
			}

			isRed := func(x, y int) bool {
				got := img.RGBAAt(x, y)
				return got.R >= 240 && got.G <= 15 && got.B <= 15 && got.A >= 240
			}
			isClear := func(x, y int) bool { return img.RGBAAt(x, y).A == 0 }

			for _, point := range tt.marks {
				if !isRed(point[0], point[1]) {
					t.Errorf("Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
				}
			}
			for _, point := range tt.gaps {
				if !isClear(point[0], point[1]) {
					t.Errorf("Pattern tile gap unexpectedly painted at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
				}
			}

			// The nested SVG viewport is [8,24) x [2,14), regardless
			// of whether its viewBox content is letterboxed or sliced.
			for y := 2; y < 14; y++ {
				for x := 0; x < 8; x++ {
					if !isClear(x, y) {
						t.Fatalf("Pattern escaped nested viewport to left at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
					}
				}
				for x := 24; x < 48; x++ {
					if !isClear(x, y) {
						t.Fatalf("Pattern escaped nested viewport to right at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
					}
				}
			}
			for y := 0; y < 2; y++ {
				for x := 0; x < 48; x++ {
					if !isClear(x, y) {
						t.Fatalf("Pattern escaped nested viewport to top at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
					}
				}
			}
			for y := 14; y < 28; y++ {
				for x := 0; x < 48; x++ {
					if !isClear(x, y) {
						t.Fatalf("Pattern escaped nested viewport to bottom at (%d,%d): %#v", x, y, img.RGBAAt(x, y))
					}
				}
			}
		})
	}
}

// --- Consolidated from pattern_nested_viewport_test.go ---
func TestPatternSkewedContentRespectsTransformedNestedSVGViewportClip(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="48" height="28" viewBox="0 0 48 28">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="10" y="20" width="4" height="4">
				<g transform="skewX(45)">
					<rect width="2" height="6" fill="red"/>
				</g>
			</pattern>
		</defs>
		<g transform="translate(3 1) scale(1.5)">
			<svg x="8" y="2" width="16" height="12" viewBox="10 20 16 12" overflow="hidden">
				<rect x="10" y="20" width="16" height="12" fill="url(#p)"/>
			</svg>
		</g>
	</svg>`)
	img, err := Render(src, Options{Width: 48, Height: 28})
	if err != nil {
		t.Fatal(err)
	}

	// The ancestor transform maps the nested viewport to device pixels
	// [15,39) x [4,22). Pattern overflow must be clipped after all
	// transforms, not merely against the untransformed nested viewport.
	for y := 4; y < 22; y++ {
		for x := 0; x < 15; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("transformed nested Pattern escaped viewport to left at (%d,%d): %#v", x, y, got)
			}
		}
		for x := 39; x < 48; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("transformed nested Pattern escaped viewport to right at (%d,%d): %#v", x, y, got)
			}
		}
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 48; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("transformed nested Pattern escaped viewport to top at (%d,%d): %#v", x, y, got)
			}
		}
	}
	for y := 22; y < 28; y++ {
		for x := 0; x < 48; x++ {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Fatalf("transformed nested Pattern escaped viewport to bottom at (%d,%d): %#v", x, y, got)
			}
		}
	}
	if got := img.RGBAAt(17, 4); got.R < 240 || got.A < 240 {
		t.Fatalf("transformed nested Pattern did not paint its viewport at (17,4): %#v", got)
	}
}

// --- Consolidated from pattern_nested_viewport_xy_percent_test.go ---
func TestUserSpacePatternXYAndSizePercentagesUseNestedViewBox(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="40" height="24" viewBox="0 0 40 24">
		<defs>
			<pattern id="p" patternUnits="userSpaceOnUse" x="25%" y="25%" width="50%" height="50%">
				<rect width="2" height="2" fill="red"/>
			</pattern>
		</defs>
		<svg x="20" y="0" width="12" height="12" viewBox="10 20 12 12">
			<rect x="10" y="20" width="12" height="12" fill="url(#p)"/>
		</svg>
		<rect x="0" y="0" width="16" height="12" fill="url(#p)"/>
		<rect x="0" y="12" width="16" height="12" fill="url(#p)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 40, Height: 24})
	if err != nil {
		t.Fatal(err)
	}

	red := func(x, y int) bool {
		got := img.RGBAAt(x, y)
		return got.R >= 240 && got.A >= 240
	}
	transparent := func(x, y int) bool {
		return img.RGBAAt(x, y).A == 0
	}

	// Root viewport: x=10, y=6, tile size=20x12.
	for _, point := range [][2]int{{10, 6}, {11, 7}, {10, 18}} {
		if !red(point[0], point[1]) {
			t.Errorf("root viewport Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	for _, point := range [][2]int{{10, 2}, {10, 13}} {
		if !transparent(point[0], point[1]) {
			t.Errorf("root viewport Pattern gap unexpectedly painted at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}

	// Nested viewBox 10 20 12 12: x=3, y=3, tile size=6x6.
	// The viewBox transform maps visible repeated marks to device positions (25,1) and (31,7).
	for _, point := range [][2]int{{25, 1}, {26, 2}, {31, 7}} {
		if !red(point[0], point[1]) {
			t.Errorf("nested viewBox Pattern mark missing at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
	for _, point := range [][2]int{{28, 1}, {25, 4}, {31, 4}} {
		if !transparent(point[0], point[1]) {
			t.Errorf("nested viewBox Pattern gap unexpectedly painted at (%d,%d): %#v", point[0], point[1], img.RGBAAt(point[0], point[1]))
		}
	}
}
