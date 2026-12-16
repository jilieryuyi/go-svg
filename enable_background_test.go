package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestParseEnableBackground(t *testing.T) {
	tests := []struct {
		name string
		value string
		mode enableBackgroundMode
		region enableBackgroundRegion
		hasRegion bool
		enabled bool
		wantErr bool
	}{
		{name: "empty defaults to accumulate", mode: enableBackgroundAccumulate},
		{name: "accumulate", value: "accumulate", mode: enableBackgroundAccumulate},
		{name: "new without region", value: "new", mode: enableBackgroundNew, enabled: true},
		{name: "new with region", value: "new -2 3 40 50", mode: enableBackgroundNew, region: enableBackgroundRegion{x:-2,y:3,width:40,height:50}, hasRegion:true, enabled:true},
		{name: "new with comma separators", value: "new 1, 2, 30, 40", mode: enableBackgroundNew, region: enableBackgroundRegion{x:1,y:2,width:30,height:40}, hasRegion:true, enabled:true},
		{name: "new zero width disables access", value: "new 0 0 0 10", mode: enableBackgroundNew, region: enableBackgroundRegion{width:0,height:10}, hasRegion:true},
		{name: "new zero height disables access", value: "new 0 0 10 0", mode: enableBackgroundNew, region: enableBackgroundRegion{width:10,height:0}, hasRegion:true},
		{name: "explicit inherit", value: "inherit", mode: enableBackgroundInherit},
		{name: "partial region disables access", value: "new 0 0 10", mode: enableBackgroundNew},
		{name: "negative width rejected", value: "new 0 0 -1 10", wantErr:true},
		{name: "negative height rejected", value: "new 0 0 10 -1", wantErr:true},
		{name: "non finite coordinate rejected", value: "new NaN 0 10 10", wantErr:true},
		{name: "unknown keyword rejected", value: "sometimes", wantErr:true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseEnableBackground(tt.value)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseEnableBackground(%q) error = %v, wantErr %v", tt.value, err, tt.wantErr)
			}
			if err != nil { return }
			if got.mode != tt.mode || got.region != tt.region || got.hasRegion != tt.hasRegion {
				t.Fatalf("parseEnableBackground(%q) = %#v, want mode=%v region=%#v hasRegion=%v", tt.value, got, tt.mode, tt.region, tt.hasRegion)
			}
			if got.enabled() != tt.enabled {
				t.Fatalf("parseEnableBackground(%q).enabled() = %v, want %v", tt.value, got.enabled(), tt.enabled)
			}
		})
	}
}

func TestEnableBackgroundReadsPresentationAttributeAndStyle(t *testing.T) {
	node := &svgNode{name:"g", attrs:map[string]string{"enable-background":"new"}}
	value, ok := styleProperty(node, "enable-background")
	if !ok { t.Fatal("enable-background presentation attribute was not found") }
	parsed, err := parseEnableBackground(value)
	if err != nil || !parsed.enabled() { t.Fatalf("presentation attribute parse = %#v, %v", parsed, err) }

	node.attrs["style"] = "fill:red; enable-background:new 1 2 30 40"
	value, ok = styleProperty(node, "enable-background")
	if !ok { t.Fatal("enable-background style declaration was not found") }
	parsed, err = parseEnableBackground(value)
	if err != nil || !parsed.enabled() || !parsed.hasRegion || parsed.region != (enableBackgroundRegion{x:1,y:2,width:30,height:40}) {
		t.Fatalf("style declaration parse = %#v, %v", parsed, err)
	}
}

func TestBackgroundSnapshotBudgetFailureDoesNotStartCapture(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	budget, restore := backgroundCaptureTestBudget()
	defer restore()
	budget.usedPixels = maxTemporarySurfacePixels

	err := renderBackgroundCaptureTestNode(t, dst, budget, &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red",
		},
	})
	if err != ErrTemporaryPixelLimit {
		t.Fatalf("capture error = %v, want %v", err, ErrTemporaryPixelLimit)
	}
	if budget.background.surface != nil {
		t.Fatal("failed backdrop allocation published a surface")
	}
	if budget.backgroundCaptureOwner != nil {
		t.Fatal("failed backdrop allocation started a capture owner")
	}
	if budget.usedPixels != maxTemporarySurfacePixels {
		t.Fatalf("failed backdrop allocation changed pixel accounting: %d", budget.usedPixels)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("failed backdrop allocation changed visible destination: %#v", got)
	}
}

func TestBackgroundCaptureLayerBudgetFailureDoesNotPublishChild(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	dst := image.NewRGBA(bounds)
	budget, restore := backgroundCaptureTestBudget()

	// The backdrop snapshot fits exactly, leaving no capacity for the
	// foreground transaction surface. The child must not be rendered directly
	// into the visible destination or published to the snapshot.
	const pixels = int64(4)
	budget.usedPixels = maxTemporarySurfacePixels - pixels

	err := renderBackgroundCaptureTestNode(t, dst, budget, &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red",
		},
	})
	if err != ErrTemporaryPixelLimit {
		t.Fatalf("capture error = %v, want %v", err, ErrTemporaryPixelLimit)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("budget failure changed visible destination: %#v", got)
	}
	if budget.background.surface == nil {
		t.Fatal("expected the successfully reserved backdrop snapshot")
	}
	if got := budget.background.surface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("budget failure published child pixels: %#v", got)
	}
	if budget.backgroundCaptureOwner != nil {
		t.Fatal("budget failure leaked active capture owner")
	}
	if budget.usedPixels != maxTemporarySurfacePixels {
		t.Fatalf("used pixels after failed foreground allocation = %d, want %d", budget.usedPixels, maxTemporarySurfacePixels)
	}

	restore()
	if budget.usedPixels != maxTemporarySurfacePixels-pixels {
		t.Fatalf("scope cleanup did not release backdrop reservation: used=%d", budget.usedPixels)
	}
}

func TestRenderNodeClipPathCloneRestoresBackgroundScope(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{background: root}
	target := &svgNode{
		name: "g",
		attrs: map[string]string{
			"clip-path": "url(#clip)",
			"enable-background": "new",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "1", "y": "1", "width": "4", "height": "4"},
		}},
	}
	clip := &svgNode{
		name: "clipPath",
		attrs: map[string]string{"id": "clip"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "0", "y": "0", "width": "8", "height": "8"},
		}},
	}
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 10, 10))
	if err := renderNode(dst, target, base, identity(), nil, nil, map[string]*svgNode{"clip": clip}, nil, make(map[string]bool), budget); err != nil {
		t.Fatalf("renderNode() with clip-path error = %v", err)
	}
	if budget.background != root {
		t.Fatal("clip-path target clone leaked its background scope")
	}
	if got := dst.RGBAAt(2, 2); got != (color.RGBA{A: 255}) {
		t.Fatalf("clipped target pixel = %#v, want opaque black", got)
	}
}

func TestRenderNodeOpacityGroupRestoresBackgroundScope(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{background: root, viewportWidth: 10, viewportHeight: 10}
	group := &svgNode{
		name: "g",
		attrs: map[string]string{"opacity": "0.5", "enable-background": "new"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "1", "y": "1", "width": "4", "height": "4"},
		}},
	}
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 10, 10))
	if err := renderNode(dst, group, base, identity(), nil, nil, nil, nil, make(map[string]bool), budget); err != nil {
		t.Fatalf("renderNode() opacity group error = %v", err)
	}
	if budget.background != root {
		t.Fatal("opacity group leaked its background scope")
	}
	if got := dst.RGBAAt(2, 2); got.A < 126 || got.A > 129 {
		t.Fatalf("opacity group pixel alpha = %d, want approximately 128", got.A)
	}
}

func TestRenderNodeNestedViewportClipRestoresBackgroundScope(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{background: root, viewportWidth: 10, viewportHeight: 10}
	nested := &svgNode{
		name: "svg",
		attrs: map[string]string{
			"x": "1", "y": "1", "width": "3", "height": "3",
			"enable-background": "new",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"width": "6", "height": "6"},
		}},
	}
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 10, 10))
	if err := renderNode(dst, nested, base, identity(), nil, nil, nil, nil, make(map[string]bool), budget); err != nil {
		t.Fatalf("renderNode() nested viewport error = %v", err)
	}
	if budget.background != root {
		t.Fatal("nested viewport leaked its background scope")
	}
	if got := dst.RGBAAt(2, 2); got.A != 255 {
		t.Fatalf("inside nested viewport alpha = %d, want 255", got.A)
	}
	if got := dst.RGBAAt(5, 2); got.A != 0 {
		t.Fatalf("outside nested viewport alpha = %d, want 0", got.A)
	}
}

func TestComputedEnableBackground(t *testing.T) {
	parentNew := enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 2, y: 3, width: 40, height: 50},
		hasRegion: true,
		regionValid: true,
	}
	parentAccumulate := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}

	tests := []struct {
		name string
		attrs map[string]string
		parent enableBackground
		want enableBackground
		wantErr bool
	}{
		{
			name: "absent declaration uses initial accumulate, not parent",
			attrs: map[string]string{},
			parent: parentNew,
			want: parentAccumulate,
		},
		{
			name: "explicit inherit copies parent new region",
			attrs: map[string]string{"enable-background": "inherit"},
			parent: parentNew,
			want: parentNew,
		},
		{
			name: "explicit inherit copies parent accumulate",
			attrs: map[string]string{"style": "enable-background: inherit"},
			parent: parentAccumulate,
			want: parentAccumulate,
		},
		{
			name: "explicit new overrides parent",
			attrs: map[string]string{"enable-background": "new"},
			parent: parentNew,
			want: enableBackground{mode: enableBackgroundNew, regionValid: true},
		},
		{
			name: "invalid declaration is rejected",
			attrs: map[string]string{"enable-background": "new 0 0 -1 10"},
			parent: parentAccumulate,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := computedEnableBackground(&svgNode{name: "g", attrs: tt.attrs}, tt.parent)
			if (err != nil) != tt.wantErr {
				t.Fatalf("computedEnableBackground() error = %v, wantErr %v", err, tt.wantErr)
			}
			if err == nil && got != tt.want {
				t.Fatalf("computedEnableBackground() = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestApplySVGFilterSourceCloneRestoresBackgroundScope(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{background: root, viewportWidth: 10, viewportHeight: 10}
	target := &svgNode{
		name: "g",
			attrs: map[string]string{"enable-background": "new"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "1", "y": "1", "width": "3", "height": "3"},
		}},
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{"id": "f"},
		children: []*svgNode{{name: "feOffset", attrs: map[string]string{"dx": "2", "dy": "1"}}},
	}
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 10, 10))
	if err := applySVGFilter(dst, target, base, identity(), nil, nil, map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("applySVGFilter() error = %v", err)
	}
	if budget.background != root {
		t.Fatal("filter source clone leaked its background scope")
	}
	if got := dst.RGBAAt(4, 3); got != (color.RGBA{A: 255}) {
		t.Fatalf("filtered group pixel = %#v, want opaque black", got)
	}
}

func TestRenderNodeMaskCloneRestoresBackgroundScope(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{background: root}
	target := &svgNode{
		name: "g",
		attrs: map[string]string{
			"mask": "url(#mask)",
			"enable-background": "new",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "1", "y": "1", "width": "4", "height": "4"},
		}},
	}
	mask := &svgNode{
		name: "mask",
		attrs: map[string]string{"id": "mask", "mask-type": "alpha"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "0", "y": "0", "width": "10", "height": "10", "fill": "white"},
		}},
	}
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 10, 10))
	if err := renderNode(dst, target, base, identity(), nil, nil, map[string]*svgNode{"mask": mask}, nil, make(map[string]bool), budget); err != nil {
		t.Fatalf("renderNode() with mask error = %v", err)
	}
	if budget.background != root {
		t.Fatal("mask target clone leaked its background scope")
	}
	if got := dst.RGBAAt(2, 2); got != (color.RGBA{A: 255}) {
		t.Fatalf("masked target pixel = %#v, want opaque black", got)
	}
}
