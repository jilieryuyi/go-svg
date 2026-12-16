package svg2image

import (
	"image"
	"image/color"
	"math"
	"testing"
)

// --- Consolidated from pattern_contextual_gradient_opacity_test.go ---
func TestContextualPatternOpacityComposesWithGradientStopOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<linearGradient id="context-gradient" x1="0" y1="0" x2="1" y2="0">
				<stop offset="0" stop-color="red" stop-opacity="0.5"/>
				<stop offset="1" stop-color="red" stop-opacity="0.5"/>
			</linearGradient>
			<pattern id="context-gradient-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<rect width="1" height="1" fill="url(#context-gradient)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#context-gradient-pattern)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 {
		t.Fatalf("expected red Gradient content in contextual Pattern, got %#v", got)
	}
	// Gradient stop opacity is applied while painting the contextual tile.
	// Pattern opacity is then applied once to the completed tile.
	if got.A < 60 || got.A > 68 {
		t.Fatalf("Gradient stop and contextual Pattern opacity should compose to about 25%% alpha, got %#v", got)
	}

	gap := img.RGBAAt(3, 1)
	if gap.A != 0 {
		t.Fatalf("transparent contextual Pattern area became opaque: %#v", gap)
	}
}

// --- Consolidated from pattern_contextual_href_style_inheritance_test.go ---
func TestContextualPatternHrefContentUsesDerivedHostStyles(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="4" viewBox="0 0 16 4">
		<g fill="green">
			<defs>
				<pattern id="base" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" width="4" height="4">
					<rect width="25%" height="100%"/>
				</pattern>
				<pattern id="derived" href="#base"/>
				<pattern id="blue-derived" href="#base" fill="blue"/>
			</defs>
		</g>
		<rect x="0" y="0" width="8" height="4" fill="url(#derived)"/>
		<rect x="8" y="0" width="8" height="4" fill="url(#blue-derived)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 16, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	for _, x := range []int{0, 1, 4, 5} {
		got := img.RGBAAt(x, 2)
		if got.G < 180 || got.R > 80 || got.B > 80 || got.A < 240 {
			t.Errorf("contextual inherited content should use derived host green at x=%d; got %#v", x, got)
		}
	}
	for _, x := range []int{8, 9, 12, 13} {
		got := img.RGBAAt(x, 2)
		if got.B < 180 || got.R > 80 || got.G > 80 || got.A < 240 {
			t.Errorf("derived Pattern fill should override host green for contextual content at x=%d; got %#v", x, got)
		}
	}
	for _, x := range []int{2, 3, 6, 7, 10, 11, 14, 15} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("contextual inherited tile gap should remain transparent at x=%d; got %#v", x, got)
		}
	}
}

// --- Consolidated from pattern_contextual_opacity_test.go ---
func TestContextualPatternOpacityComposesWithChildOpacityOnce(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="context" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<rect x="0" y="0" width="25%" height="100%"
					fill="red" opacity="0.5"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#context)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The child opacity (0.5) is applied while building the tile. Pattern
	// opacity (0.5) is a paint-server group effect and is applied once when
	// sampling the completed tile, yielding approximately 25% alpha.
	got := color.NRGBAModel.Convert(img.At(1, 2)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 {
		t.Fatalf("expected red contextual Pattern content, got %#v", got)
	}
	if got.A < 60 || got.A > 68 {
		t.Fatalf("child and Pattern opacity should compose to about 25%% alpha, got %#v", got)
	}

	gap := img.RGBAAt(3, 2)
	if gap.A != 0 {
		t.Fatalf("transparent contextual tile area became opaque: %#v", gap)
	}
}

func TestContextualPatternOpacityAppliesAfterChildCompositing(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="context" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<rect x="0" y="0" width="75%" height="100%" fill="red"/>
				<rect x="25%" y="0" width="75%" height="100%" fill="blue"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#context)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The second opaque child covers the first in the overlap. The completed
	// tile is opaque blue there; Pattern opacity is then applied once to the
	// composited result, so alpha remains about 50% rather than accumulating
	// as if opacity had been applied independently to both children.
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.B < 240 || got.R > 10 || got.G > 10 {
		t.Fatalf("expected the later blue child on top in the overlap, got %#v", got)
	}
	if got.A < 124 || got.A > 132 {
		t.Fatalf("Pattern opacity should be applied once after child compositing, got %#v", got)
	}
}

func TestContextualPatternAndNestedGroupOpacityComposeOnce(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="context" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<g opacity="0.5">
					<rect x="0" y="0" width="75%" height="100%" fill="red"/>
					<rect x="25%" y="0" width="75%" height="100%" fill="blue"/>
				</g>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#context)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The nested Group first composites its overlapping opaque children and
	// applies its 50% opacity once. The completed Pattern tile then receives
	// the Pattern's own 50% opacity, giving approximately 25% final alpha.
	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.B < 200 || got.R > 40 || got.G > 10 {
		t.Fatalf("expected the later blue child to remain visible, got %#v", got)
	}
	if got.A < 60 || got.A > 68 {
		t.Fatalf("nested Group and Pattern opacity should compose to about 25%% alpha, got %#v", got)
	}
}

func TestPatternOpacityComposesWithGradientStopOpacity(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<linearGradient id="translucent-red" x1="0" y1="0" x2="4" y2="0"
				gradientUnits="userSpaceOnUse">
				<stop offset="0" stop-color="red" stop-opacity="0.5"/>
				<stop offset="1" stop-color="red" stop-opacity="0.5"/>
			</linearGradient>
			<pattern id="gradient-pattern" patternUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<rect width="4" height="4" fill="url(#translucent-red)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#gradient-pattern)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	got := color.NRGBAModel.Convert(img.At(2, 2)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 {
		t.Fatalf("expected translucent red Gradient content in Pattern, got %#v", got)
	}
	// Gradient stop opacity contributes 50% alpha inside the tile. The
	// Pattern's 50% opacity is applied to the completed tile exactly once.
	if got.A < 60 || got.A > 68 {
		t.Fatalf("Gradient stop and Pattern opacity should compose to about 25%% alpha, got %#v", got)
	}
}

func TestNestedContextualPatternOpacityComposesAtEachLevel(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="inner" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="2" height="2" opacity="0.5">
				<rect width="1" height="1" fill="red"/>
			</pattern>
			<pattern id="outer" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4" opacity="0.5">
				<rect width="1" height="1" fill="url(#inner)"/>
			</pattern>
		</defs>
		<rect width="8" height="4" fill="url(#outer)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}
	got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
	if got.R < 240 || got.G > 10 || got.B > 10 {
		t.Fatalf("expected red nested contextual Pattern content, got %#v", got)
	}
	// The inner paint server contributes 50% alpha to the outer tile;
	// outer Pattern opacity is applied after that tile is complete.
	if got.A < 55 || got.A > 72 {
		t.Fatalf("nested contextual Pattern opacities should compose to about 25%% alpha, got %#v", got)
	}
}

// --- Consolidated from pattern_contextual_three_level_test.go ---
func TestThreeLevelContextualPatternContentKeepsNestedBoundsIsolated(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="12" height="4" viewBox="0 0 12 4">
		<defs>
			<pattern id="inner" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="2" height="4">
				<rect width="0.5" height="1" fill="blue"/>
			</pattern>
			<pattern id="middle" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="2" height="4">
				<rect width="0.5" height="1" fill="url(#inner)"/>
			</pattern>
			<pattern id="outer" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
				x="0" y="0" width="4" height="4">
				<rect width="0.5" height="1" fill="url(#middle)"/>
			</pattern>
		</defs>
		<rect width="12" height="4" fill="url(#outer)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 12, Height: 4})
	if err != nil {
		t.Fatalf("render three-level contextual Pattern chain: %v", err)
	}

	for _, x := range []int{0, 4, 8} {
		if got := img.RGBAAt(x, 2); got.B < 240 || got.A < 240 {
			t.Errorf("three-level contextual Pattern should paint opaque blue at x=%d, got %#v", x, got)
		}
	}
	for _, x := range []int{1, 2, 3, 5, 6, 7, 9, 10, 11} {
		if got := img.RGBAAt(x, 2); got.A != 0 {
			t.Errorf("three-level contextual Pattern should preserve nested transparent gaps at x=%d, got %#v", x, got)
		}
	}
}

// --- Consolidated from pattern_contextual_transform_test.go ---
func TestPatternContentTransformForTileMixedCoordinateModes(t *testing.T) {
	bounds := floatBounds{minX: 10, minY: 20, maxX: 14, maxY: 26, valid: true}
	target := matrix{a: 2, b: 0.25, c: -0.5, d: 3, e: 7, f: -9}
	tests := []struct {
		name string
		pattern *svgPattern
		points [][4]float64 // input x/y followed by expected tile pixel x/y
	}{
		{
			name: "user-space tile with object-bounding-box content",
			pattern: &svgPattern{units: "userSpaceOnUse", contentUnits: "objectBoundingBox", x: 2, y: 3, scaleX: 8, scaleY: 4},
			points: [][4]float64{{0, 0, 64, 68}, {1, 1, 96, 92}},
		},
		{
			name: "object-bounding-box tile with user-space content",
			pattern: &svgPattern{units: "objectBoundingBox", contentUnits: "userSpaceOnUse", x: .25, y: .5, scaleX: 4, scaleY: 8},
			points: [][4]float64{{10, 20, -1, -4}, {14, 26, 3, 4}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			transform, ok := tt.pattern.contentTransformForTile(bounds, target)
			if !ok {
				t.Fatal("valid mixed coordinate transform rejected")
			}
			for _, point := range tt.points {
				x, y := transform.point(point[0], point[1])
				if math.Abs(x-point[2]) > 1e-12 || math.Abs(y-point[3]) > 1e-12 {
					t.Errorf("mapped (%v,%v) = (%v,%v), want (%v,%v)", point[0], point[1], x, y, point[2], point[3])
				}
			}
		})
	}
}

func TestPatternContentTransformForTileMatchingModesPreservesSharedMapping(t *testing.T) {
	for _, units := range []string{"userSpaceOnUse", "objectBoundingBox"} {
		t.Run(units, func(t *testing.T) {
			pattern := &svgPattern{units: units, contentUnits: units, x: .25, y: .5, scaleX: 4, scaleY: 8}
			bounds := floatBounds{minX: 10, minY: 20, maxX: 14, maxY: 26, valid: true}
			got, ok := pattern.contentTransformForTile(bounds, identity())
			want := matrix{a: 4, d: 8, e: -1, f: -4}
			if !ok || got != want {
				t.Fatalf("contentTransformForTile = %#v, %v; want %#v, true", got, ok, want)
			}
		})
	}
}

func TestPatternContentTransformForTileRejectsInvalidContext(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	tests := []struct {
		name string
		pattern *svgPattern
		bounds floatBounds
		target matrix
	}{
		{name: "nil pattern", target: identity()},
		{name: "unknown tile units", pattern: &svgPattern{contentUnits: "userSpaceOnUse", scaleX: 1, scaleY: 1}, bounds: bounds, target: identity()},
		{name: "unknown content units", pattern: &svgPattern{units: "userSpaceOnUse", contentUnits: "invalid", scaleX: 1, scaleY: 1}, bounds: bounds, target: identity()},
		{name: "degenerate bounds", pattern: &svgPattern{units: "objectBoundingBox", contentUnits: "userSpaceOnUse", scaleX: 1, scaleY: 1}, bounds: floatBounds{minX: 0, minY: 0, maxX: 0, maxY: 4, valid: true}, target: identity()},
		{name: "non-finite target", pattern: &svgPattern{units: "userSpaceOnUse", contentUnits: "userSpaceOnUse", scaleX: 1, scaleY: 1}, bounds: bounds, target: matrix{a: math.NaN(), d: 1}},
		{name: "invalid scale", pattern: &svgPattern{units: "userSpaceOnUse", contentUnits: "userSpaceOnUse", scaleX: math.Inf(1), scaleY: 1}, bounds: bounds, target: identity()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, ok := tt.pattern.contentTransformForTile(tt.bounds, tt.target); ok {
				t.Fatalf("contentTransformForTile = %#v, true; want false", got)
			}
		})
	}
}

func TestPatternContentTransformForRasterOffsetsDeviceOriginToLocal(t *testing.T) {
	pattern := &svgPattern{
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		x: 2, y: 3, scaleX: 8, scaleY: 4,
	}
	bounds := floatBounds{minX: 10, minY: 20, maxX: 14, maxY: 26, valid: true}
	target := matrix{a: 2, b: .25, c: -.5, d: 3, e: 7, f: -9}
	raster := image.Rect(37, 19, 90, 80)
	got, ok := pattern.contentTransformForRaster(bounds, target, raster)
	if !ok {
		t.Fatal("valid offset raster transform rejected")
	}
	base, _ := pattern.contentTransformForTarget(bounds, target)
	for _, point := range [][2]float64{{0, 0}, {1, 1}, {0.25, 0.75}} {
		x, y := base.point(point[0], point[1])
		x -= float64(raster.Min.X)
		y -= float64(raster.Min.Y)
		gotX, gotY := got.point(point[0], point[1])
		if math.Abs(gotX-x) > 1e-12 || math.Abs(gotY-y) > 1e-12 {
			t.Errorf("mapped (%v,%v) = (%v,%v), want (%v,%v)", point[0], point[1], gotX, gotY, x, y)
		}
	}
}

func TestPatternContentTransformForRasterRejectsEmptyBounds(t *testing.T) {
	pattern := &svgPattern{units: "userSpaceOnUse", contentUnits: "userSpaceOnUse", scaleX: 1, scaleY: 1}
	bounds := floatBounds{minX: 0, minY: 0, maxX: 1, maxY: 1, valid: true}
	if got, ok := pattern.contentTransformForRaster(bounds, identity(), image.Rectangle{}); ok {
		t.Fatalf("empty raster produced transform %#v", got)
	}
}

func TestPatternContentTransformForRasterRendersIntoZeroBasedSurface(t *testing.T) {
	pattern := &svgPattern{
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		scaleX: 4, scaleY: 4,
	}
	targetBounds := floatBounds{minX: 10, minY: 20, maxX: 14, maxY: 26, valid: true}
	rasterBounds := image.Rect(10, 20, 14, 26)
	transform, ok := pattern.contentTransformForRaster(targetBounds, identity(), rasterBounds)
	if !ok {
		t.Fatal("valid contextual raster transform rejected")
	}

	dst := image.NewRGBA(image.Rect(0, 0, rasterBounds.Dx(), rasterBounds.Dy()))
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 6}
	node := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "1", "height": "1",
	}}
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	if err := renderNode(dst, node, parent, transform, nil, nil, nil, map[string]bool{}, map[string]bool{}, budget); err != nil {
		t.Fatalf("render contextual pattern content: %v", err)
	}
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{R: 0, G: 0, B: 0, A: 255}) {
				t.Fatalf("pixel (%d,%d) = %#v, want opaque black", x, y, got)
			}
		}
	}
}


func TestContextualPatternRendersIntoOffsetDestinationSurface(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 100, viewportHeight: 100}
	patternNode := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "offset-context", "patternUnits": "userSpaceOnUse",
		"patternContentUnits": "objectBoundingBox",
		"x": "0", "y": "0", "width": "4", "height": "4",
	}, children: []*svgNode{{
		name: "rect", attrs: map[string]string{
			"x": "0", "y": "0", "width": "0.25", "height": "1", "fill": "red",
		},
	}}}
	root := &svgNode{name: "svg", children: []*svgNode{
		{name: "defs", children: []*svgNode{patternNode}},
	}}
	patterns, releasePatterns := buildPatterns(root, nil, nil, budget)
	if releasePatterns != nil {
		defer releasePatterns()
	}
	pattern := patterns["offset-context"]
	if pattern == nil || !pattern.contextual {
		t.Fatal("mixed-coordinate Pattern was not retained for contextual rendering")
	}

	// Exercise the real node renderer against a destination whose device-space
	// origin is neither zero nor positive on both axes.
	dst := image.NewRGBA(image.Rect(40, -30, 48, -26))
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "8", "height": "4",
		"fill": "url(#offset-context)",
	}}
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	if err := renderNode(dst, target, parent, matrix{a: 1, d: 1, e: 40, f: -30}, nil, patterns, nil,
		make(map[string]bool), make(map[string]bool), budget); err != nil {
		t.Fatalf("render target with contextual Pattern: %v", err)
	}

	// The objectBoundingBox content occupies one quarter of the 8-unit
	// target width, which maps to half of each 4-unit Pattern tile. The
	// pattern therefore alternates two painted and two transparent pixels.
	for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
		got := dst.RGBAAt(x, -28)
		wantPainted := (x-dst.Bounds().Min.X)%4 < 2
		if wantPainted && (got.R < 240 || got.A < 240) {
			t.Errorf("expected painted Pattern pixel at (%d,-28), got %#v", x, got)
		}
		if !wantPainted && got.A != 0 {
			t.Errorf("expected transparent Pattern gap at (%d,-28), got %#v", x, got)
		}
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 1 {
		t.Fatalf("real render path did not publish exactly one contextual tile: %#v", cache)
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("offset destination render leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestContextualPatternCacheSeparatesDifferentTargetBounds(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 32, viewportHeight: 8}
	patternNode := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "shared-context", "patternUnits": "userSpaceOnUse",
		"patternContentUnits": "objectBoundingBox",
		"x": "0", "y": "0", "width": "4", "height": "4",
	}, children: []*svgNode{{
		name: "rect", attrs: map[string]string{
			"x": "0", "y": "0", "width": "0.25", "height": "1", "fill": "red",
		},
	}}}
	root := &svgNode{name: "svg", children: []*svgNode{
		{name: "defs", children: []*svgNode{patternNode}},
	}}
	patterns, releasePatterns := buildPatterns(root, nil, nil, budget)
	if releasePatterns != nil {
		defer releasePatterns()
	}
	if patterns["shared-context"] == nil || !patterns["shared-context"].contextual {
		t.Fatal("mixed-coordinate Pattern was not retained for contextual rendering")
	}

	dst := image.NewRGBA(image.Rect(0, 0, 20, 4))
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	targets := []*svgNode{
		{name: "rect", attrs: map[string]string{"x": "0", "y": "0", "width": "8", "height": "4", "fill": "url(#shared-context)"}},
		{name: "rect", attrs: map[string]string{"x": "12", "y": "0", "width": "4", "height": "4", "fill": "url(#shared-context)"}},
	}
	for _, target := range targets {
		if err := renderNode(dst, target, parent, identity(), nil, patterns, nil,
			make(map[string]bool), make(map[string]bool), budget); err != nil {
			t.Fatalf("render target with shared contextual Pattern: %v", err)
		}
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != 2 {
		t.Fatalf("different target bounds shared contextual cache entries: %#v; want two", cache)
	}

	// Both targets must receive independent immutable tiles even though they
	// share one Pattern definition and render-scoped cache. Their object boxes
	// differ in both origin and width, so reusing the first target's tile would
	// apply the wrong content-coordinate transform to the second target.
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("shared Pattern render leaked %d temporary pixels", budget.usedPixels)
	}
}


func TestContextualPatternRotatedAndSkewedTargetKeepsPaintAndTransparentGaps(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="64" height="48" viewBox="0 0 64 48">
		<defs>
			<pattern id="rotated-context" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" x="0" y="0" width="5" height="5">
				<rect x="0" y="0" width="50%" height="100%" fill="red"/>
			</pattern>
		</defs>
		<rect x="7" y="6" width="18" height="12"
			transform="translate(20 12) rotate(18) skewX(12)"
			fill="url(#rotated-context)"/>
	</svg>`)
	img, err := Render(src, Options{Width: 64, Height: 48})
	if err != nil {
		t.Fatal(err)
	}

	painted, transparent := 0, 0
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			got := img.RGBAAt(x, y)
			if got.A == 0 {
				transparent++
				continue
			}
			if got.R > 200 && got.G < 80 && got.B < 80 {
				painted++
			}
		}
	}
	if painted == 0 {
		t.Fatal("rotated and skewed contextual Pattern produced no red pixels")
	}
	if transparent == 0 {
		t.Fatal("rotated and skewed contextual Pattern unexpectedly covered the full viewport")
	}
}


func TestContextualPatternCacheSeparatesAffineTargetTransforms(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 32, viewportHeight: 24}
	patternNode := &svgNode{name: "pattern", attrs: map[string]string{
		"id": "affine-context", "patternUnits": "userSpaceOnUse",
		"patternContentUnits": "objectBoundingBox",
		"x": "0", "y": "0", "width": "4", "height": "4",
	}, children: []*svgNode{{
		name: "rect", attrs: map[string]string{
			"x": "0", "y": "0", "width": "0.5", "height": "1", "fill": "red",
		},
	}}}
	root := &svgNode{name: "svg", children: []*svgNode{
		{name: "defs", children: []*svgNode{patternNode}},
	}}
	patterns, releasePatterns := buildPatterns(root, nil, nil, budget)
	if releasePatterns != nil {
		defer releasePatterns()
	}
	if patterns["affine-context"] == nil || !patterns["affine-context"].contextual {
		t.Fatal("mixed-coordinate Pattern was not retained for contextual rendering")
	}

	dst := image.NewRGBA(image.Rect(0, 0, 32, 24))
	target := &svgNode{name: "rect", attrs: map[string]string{
		"x": "2", "y": "2", "width": "8", "height": "4",
		"fill": "url(#affine-context)",
	}}
	parent := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	transforms := []matrix{
		identity(),
		{a: 0, b: 1, c: -1, d: 0, e: 20, f: 0},
		{a: 1, b: 0.25, c: 0.5, d: 1, e: 4, f: 12},
	}
	for i, transform := range transforms {
		if err := renderNode(dst, target, parent, transform, nil, patterns, nil,
			make(map[string]bool), make(map[string]bool), budget); err != nil {
			t.Fatalf("render target with affine transform %d: %v", i, err)
		}
	}
	if cache := budget.patternContexts; cache == nil || len(cache.entries) != len(transforms) {
		t.Fatalf("distinct affine target transforms shared contextual cache entries: got %#v, want %d entries", cache, len(transforms))
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 {
		t.Fatalf("affine target renders leaked %d temporary pixels", budget.usedPixels)
	}
}
