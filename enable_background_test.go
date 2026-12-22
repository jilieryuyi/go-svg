package svg2image

import (
	"errors"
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
	// Internal render adapters and unit fixtures may construct SVG nodes
	// without an XML namespace field. They must retain the same presentation
	// attribute behavior as parser-resolved SVG nodes.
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

	foreign := &svgNode{name:"g", foreignNamespace:true, attrs:map[string]string{"enable-background":"new"}}
	if _, ok := styleProperty(foreign, "enable-background"); ok {
		t.Fatal("an explicitly no-namespace foreign node must not acquire SVG presentation attributes")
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
	if budget.background.surface != nil {
		t.Fatalf("budget failure retained an uncommitted backdrop surface: %#v", budget.background.surface.Bounds())
	}
	if budget.backgroundCaptureOwner != nil {
		t.Fatal("budget failure leaked active capture owner")
	}
	if budget.usedPixels != maxTemporarySurfacePixels-pixels {
		t.Fatalf("used pixels after failed foreground allocation = %d, want rolled-back reservation %d", budget.usedPixels, maxTemporarySurfacePixels-pixels)
	}

	restore()
	if budget.usedPixels != maxTemporarySurfacePixels-pixels {
		t.Fatalf("scope cleanup changed pre-existing pixel reservation: used=%d", budget.usedPixels)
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
		attrs: map[string]string{
			"id": "f", "filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "10", "height": "10",
		},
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

func TestRenderNodeMaskAndClipFailuresRestoreBackgroundScopeForRetry(t *testing.T) {
	tests := []struct {
		name      string
		attribute string
		definition *svgNode
	}{
		{
			name:      "mask",
			attribute: "mask",
			definition: &svgNode{
				name: "mask",
				attrs: map[string]string{"id": "effect", "mask-type": "alpha"},
				children: []*svgNode{{
					name: "rect",
					attrs: map[string]string{"width": "10", "height": "10", "fill": "white"},
				}},
			},
		},
		{
			name:      "clip-path",
			attribute: "clip-path",
			definition: &svgNode{
				name: "clipPath",
				attrs: map[string]string{"id": "effect"},
				children: []*svgNode{{
					name: "rect",
					attrs: map[string]string{"width": "10", "height": "10"},
				}},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rootValue := enableBackground{
				mode: enableBackgroundAccumulate, regionValid: true,
			}
			root := &backgroundContext{
				mode: rootValue.mode,
				value: rootValue,
			}
			target := &svgNode{
				name: "g",
				attrs: map[string]string{
					tt.attribute: "url(#effect)",
					"enable-background": "new",
				},
				children: []*svgNode{{
					name: "rect",
					attrs: map[string]string{
						"x": "1", "y": "1", "width": "4", "height": "4",
					},
				}},
			}
			base := svgStyle{
				fill: color.Black, visibility: "visible", opacity: 1,
				fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
				lineCap: "butt", lineJoin: "miter", miterLimit: 4,
			}
			dst := image.NewRGBA(image.Rect(0, 0, 10, 10))
			baseline := int64(maxTemporarySurfacePixels) - 1
			budget := &temporarySurfaceBudget{
				background: root,
				usedPixels: baseline,
			}
			ids := map[string]*svgNode{"effect": tt.definition}

			err := renderNode(dst, target, base, identity(), nil, nil,
				ids, nil, make(map[string]bool), budget)
			if !errors.Is(err, ErrTemporaryPixelLimit) {
				t.Fatalf("renderNode() error = %v, want ErrTemporaryPixelLimit", err)
			}
			if budget.background != root {
				t.Fatal("failed effect evaluation leaked its cloned Background scope")
			}
			if budget.usedPixels != baseline {
				t.Fatalf("pixel budget after failed effect = %d, want baseline %d", budget.usedPixels, baseline)
			}

			// Retry the exact same node after restoring available capacity.
			// The previous failure must not leave a stale scope or reservation.
			budget.usedPixels = 0
			if err := renderNode(dst, target, base, identity(), nil, nil,
				ids, nil, make(map[string]bool), budget); err != nil {
				t.Fatalf("renderNode() retry after %s allocation failure = %v", tt.name, err)
			}
			if budget.background != root {
				t.Fatal("successful retry leaked its cloned Background scope")
			}
			if budget.usedPixels != 0 {
				t.Fatalf("pixel budget after successful retry = %d, want 0", budget.usedPixels)
			}
			if got := dst.RGBAAt(2, 2).A; got == 0 {
				t.Fatal("successful retry produced no visible target pixel")
			}
		})
	}
}

func TestRenderNodeContentNestedBackgroundScopesRestoreOnError(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{background: root}
	node := &svgNode{
		name: "g",
		attrs: map[string]string{"enable-background": "new"},
		children: []*svgNode{
			{
				name: "svg",
				attrs: map[string]string{"enable-background": "inherit"},
				children: []*svgNode{{name: "text", attrs: map[string]string{}}},
			},
		},
	}
	base := svgStyle{fill: color.Black, visibility: "visible", opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	err := renderNodeContent(image.NewRGBA(image.Rect(0, 0, 10, 10)), node, base, identity(), nil, nil, nil, nil, nil, budget)
	if err == nil {
		t.Fatal("renderNodeContent() error = nil, want unsupported text descendant error")
	}
	if budget.background != root {
		t.Fatal("nested container scopes were not fully restored after descendant error")
	}
}

func TestPushBackgroundScopeRestoresParent(t *testing.T) {
	root := &backgroundContext{mode: enableBackgroundAccumulate}
	budget := &temporarySurfaceBudget{background: root}

	restoreNew := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 1, y: 2, width: 30, height: 40},
		hasRegion: true,
		regionValid: true,
	})
	newScope := budget.background
	if newScope == root || newScope.parent != root {
		t.Fatalf("new scope = %#v, want child of root %#v", newScope, root)
	}
	if !newScope.available || newScope.region != (enableBackgroundRegion{x: 1, y: 2, width: 30, height: 40}) {
		t.Fatalf("new scope lost availability or region: %#v", newScope)
	}

	restoreAccumulate := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	accumulateScope := budget.background
	if accumulateScope.parent != newScope || !accumulateScope.available {
		t.Fatalf("accumulate scope did not retain active ancestor availability: %#v", accumulateScope)
	}
	restoreAccumulate()
	if budget.background != newScope {
		t.Fatal("restoring nested scope did not restore exact parent pointer")
	}
	restoreNew()
	if budget.background != root {
		t.Fatal("restoring new scope did not restore root pointer")
	}
}

func TestPushBackgroundScopeDoesNotEnableInvalidNewRegion(t *testing.T) {
	root := &backgroundContext{mode: enableBackgroundAccumulate}
	budget := &temporarySurfaceBudget{background: root}
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{width: 0, height: 10},
		hasRegion: true,
		regionValid: true,
	})
	defer restore()
	if budget.background.available {
		t.Fatal("zero-area new region unexpectedly enabled background access")
	}
	if budget.background.surface != nil {
		t.Fatal("structural scope unexpectedly allocated a background surface")
	}
}

func TestPushBackgroundScopeRestoreIsOneShot(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 2, 2)); err != nil {
		t.Fatalf("allocate outer Background surface: %v", err)
	}
	if budget.usedPixels == 0 {
		t.Fatal("outer Background surface did not reserve pixels")
	}

	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 || outer.surface != nil || outer.release != nil {
		t.Fatal("first restore did not fully release the outer scope")
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	restoreOuter() // Simulate an explicit restore followed by a deferred restore.
	if budget.background != inner {
		t.Fatal("repeated outer restore popped a newer active scope")
	}
	restoreInner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("inner restore left scope state: background=%p reserved=%d", budget.background, budget.usedPixels)
	}
}

func TestPushBackgroundScopeRestoreWaitsForChildScope(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 2, 2)); err != nil {
		t.Fatalf("allocate outer Background surface: %v", err)
	}
	outerSurface := outer.surface
	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	inner := budget.background
	if inner.surface != outerSurface {
		t.Fatal("inner accumulate scope did not share the outer Background surface")
	}

	// An out-of-order restore must not release the shared surface or pop
	// the active child. The same closure remains usable after the child exits.
	restoreOuter()
	if budget.background != inner || outer.surface != outerSurface ||
		budget.usedPixels != 4 || outer.release == nil {
		t.Fatal("outer restore disturbed resources while its child was active")
	}

	restoreInner()
	if budget.background != outer {
		t.Fatal("child restore did not return to the outer frame")
	}
	restoreOuter()
	if budget.background != nil || outer.surface != nil ||
		outer.release != nil || budget.usedPixels != 0 {
		t.Fatalf("outer restore after child exit failed: background=%p surface=%p release=%v reserved=%d",
			budget.background, outer.surface, outer.release != nil, budget.usedPixels)
	}
}

func TestSiblingBackgroundScopesAreIsolatedAndOrderIndependent(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{background: root}

	firstValue := enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 1, y: 2, width: 10, height: 11},
		hasRegion: true,
		regionValid: true,
	}
	restoreFirst := budget.pushBackgroundScope(firstValue)
	first := budget.background
	if first.parent != root || !first.available {
		t.Fatalf("first sibling scope = %#v, want independent active scope under root", first)
	}
	restoreFirst()
	if budget.background != root {
		t.Fatal("first sibling did not restore root before next sibling")
	}

	secondValue := enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 20, y: 30, width: 40, height: 50},
		hasRegion: true,
		regionValid: true,
	}
	restoreSecond := budget.pushBackgroundScope(secondValue)
	second := budget.background
	if second.parent != root {
		t.Fatalf("second sibling parent = %p, want root %p; sibling scope leaked", second.parent, root)
	}
	if second == first || second.region == first.region {
		t.Fatalf("second sibling reused first sibling scope/region: first=%#v second=%#v", first, second)
	}
	restoreSecond()
	if budget.background != root {
		t.Fatal("second sibling did not restore root")
	}
}

func TestRenderNodeContentSiblingContainersRestoreScopeDuringTraversal(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{background: root}
	first := &svgNode{
		name: "g",
		attrs: map[string]string{"enable-background": "new 0 0 2 2"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red"},
		}},
	}
	second := &svgNode{
		name: "g",
		attrs: map[string]string{"enable-background": "new 4 4 2 2"},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{"x": "4", "y": "4", "width": "2", "height": "2", "fill": "blue"},
		}},
	}
	parent := &svgNode{name: "g", children: []*svgNode{first, second}}
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if err := renderNodeContent(dst, parent, base, identity(), nil, nil, nil, nil, nil, budget); err != nil {
		t.Fatalf("renderNodeContent() sibling traversal error = %v", err)
	}
	if budget.background != root {
		t.Fatal("parent or sibling container scope leaked after renderer traversal")
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("first sibling pixel = %#v, want opaque red", got)
	}
	if got := dst.RGBAAt(4, 4); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("second sibling pixel = %#v, want opaque blue", got)
	}
}

func TestRenderNodeContentNestedBackgroundScopesRestoreAfterSuccess(t *testing.T) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	root := &backgroundContext{mode: rootValue.mode, value: rootValue}
	budget := &temporarySurfaceBudget{
		background: root,
		viewportWidth: 10,
		viewportHeight: 10,
	}
	node := &svgNode{
		name: "g",
		attrs: map[string]string{"enable-background": "new"},
		children: []*svgNode{
			{
				name: "svg",
				attrs: map[string]string{
					"x": "0", "y": "0", "width": "10", "height": "10",
					"enable-background": "inherit",
				},
				children: []*svgNode{
					{name: "rect", attrs: map[string]string{"x": "1", "y": "1", "width": "3", "height": "3"}},
				},
			},
		},
	}
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(image.Rect(0, 0, 10, 10))
	if err := renderNodeContent(dst, node, base, identity(), nil, nil, nil, nil, nil, budget); err != nil {
		t.Fatalf("renderNodeContent() error = %v", err)
	}
	if budget.background != root {
		t.Fatal("nested container scopes were not fully restored after successful rendering")
	}
	if got := dst.RGBAAt(2, 2); got != (color.RGBA{A: 255}) {
		t.Fatalf("nested child was not rendered; pixel = %#v, want black", got)
	}
}

func TestEnsureBackgroundSurfaceOwnsBudgetedTransparentPixels(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	bounds := image.Rect(2, 3, 6, 8)
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("ensureBackgroundSurface() error = %v", err)
	}
	frame := budget.background
	if frame.surface == nil || frame.surface.Bounds() != bounds {
		t.Fatalf("owned surface = %#v, want bounds %v", frame.surface, bounds)
	}
	if frame.release == nil || budget.usedPixels != int64(bounds.Dx()*bounds.Dy()) {
		t.Fatalf("surface budget = %d, release present = %v", budget.usedPixels, frame.release != nil)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := frame.surface.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("new background pixel (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
	restore()
	if budget.usedPixels != 0 || frame.surface != nil || frame.release != nil {
		t.Fatalf("scope restore did not release owned surface: used=%d surface=%v release=%v", budget.usedPixels, frame.surface, frame.release != nil)
	}
}

func TestAccumulateBackgroundSurfaceSharesNearestNewOwner(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restoreNew := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 2, 2)); err != nil {
		t.Fatal(err)
	}
	owned := budget.background.surface
	restoreAccumulate := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	if budget.background.surface != owned {
		t.Fatal("accumulate scope did not share its nearest new ancestor surface")
	}
	foreground := image.NewRGBA(image.Rect(0, 0, 2, 2))
	foreground.SetRGBA(1, 1, color.RGBA{R: 255, A: 255})
	budget.accumulateBackgroundSurface(foreground, 1)
	if got := owned.RGBAAt(1, 1); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("accumulated pixel = %#v, want opaque red", got)
	}
	restoreAccumulate()
	if budget.background.surface != owned {
		t.Fatal("restoring accumulate scope lost ancestor surface")
	}
	restoreNew()
	if budget.usedPixels != 0 {
		t.Fatalf("new scope surface leaked %d budgeted pixels", budget.usedPixels)
	}
}

func TestInvalidNewBackgroundOwnsChildCanvasWithoutExposingInput(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{width: 0, height: 5},
		hasRegion: true, regionValid: true,
	})
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 4, 4)); err != nil {
		t.Fatal(err)
	}
	if budget.background.available {
		t.Fatal("zero-width new region unexpectedly exposes a Background input")
	}
	if budget.background.surface == nil || budget.background.surface.Bounds() != image.Rect(0, 0, 4, 4) {
		t.Fatalf("unavailable new scope child canvas = %v, want destination-sized surface", budget.background.surface)
	}
	if budget.usedPixels != 16 {
		t.Fatalf("child canvas reservation = %d, want 16", budget.usedPixels)
	}
	restore()
	if budget.usedPixels != 0 {
		t.Fatalf("invalid new scope leaked child canvas reservation: %d", budget.usedPixels)
	}
}

func TestNestedNewBackgroundSurfacesHaveIndependentOwners(t *testing.T) {
	budget := &temporarySurfaceBudget{}
	restoreOuter := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 2, 2)); err != nil {
		t.Fatal(err)
	}
	outer := budget.background.surface
	restoreInner := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 3, 2)); err != nil {
		t.Fatal(err)
	}
	inner := budget.background.surface
	if inner == nil || inner == outer {
		t.Fatal("nested new scope did not receive an independent surface")
	}
	if budget.usedPixels != 10 {
		t.Fatalf("nested surface budget = %d, want 10", budget.usedPixels)
	}
	restoreInner()
	if budget.background.surface != outer || budget.usedPixels != 4 {
		t.Fatalf("inner unwind did not restore outer owner: surface=%p want=%p used=%d", budget.background.surface, outer, budget.usedPixels)
	}
	restoreOuter()
	if budget.usedPixels != 0 {
		t.Fatalf("outer surface leaked %d budgeted pixels", budget.usedPixels)
	}
}

func TestEnsureBackgroundSurfaceAllocationFailureDoesNotAttachSurface(t *testing.T) {
	budget := &temporarySurfaceBudget{usedPixels: maxTemporarySurfacePixels}
	restore := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	defer restore()
	if err := budget.ensureBackgroundSurface(image.Rect(0, 0, 1, 1)); err != ErrTemporaryPixelLimit {
		t.Fatalf("ensureBackgroundSurface() error = %v, want %v", err, ErrTemporaryPixelLimit)
	}
	if budget.background.surface != nil || budget.background.release != nil {
		t.Fatal("failed allocation left a partially initialized background owner")
	}
}

func TestAccumulateBackgroundScopeSharesAncestorSurfaceWithoutOwningIt(t *testing.T) {
	surface := image.NewRGBA(image.Rect(0, 0, 2, 2))
	root := &backgroundContext{
		mode: enableBackgroundNew,
		value: enableBackground{mode: enableBackgroundNew, regionValid: true},
		surface: surface,
		available: true,
	}
	budget := &temporarySurfaceBudget{background: root}
	restore := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	defer restore()
	if budget.background.surface != surface {
		t.Fatal("accumulate scope did not expose the active ancestor's background surface")
	}
	if budget.background.parent != root {
		t.Fatal("accumulate scope lost its ancestor link")
	}
}

func TestNewBackgroundScopeStartsWithoutAliasingAncestorSurface(t *testing.T) {
	surface := image.NewRGBA(image.Rect(0, 0, 2, 2))
	root := &backgroundContext{
		mode: enableBackgroundNew,
		value: enableBackground{mode: enableBackgroundNew, regionValid: true},
		surface: surface,
		available: true,
	}
	budget := &temporarySurfaceBudget{background: root}
	restore := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	defer restore()
	if budget.background.surface != nil {
		t.Fatal("new scope unexpectedly aliases ancestor background surface")
	}
	if budget.background.parent != root {
		t.Fatal("new scope lost its ancestor link")
	}
}

func TestRenderNodeContentBackgroundScopeRestoresAfterChildError(t *testing.T) {
	parentValue := enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 1, y: 2, width: 8, height: 7},
		hasRegion: true,
		regionValid: true,
	}
	parent := &backgroundContext{mode: parentValue.mode, region: parentValue.region, hasRegion: parentValue.hasRegion, value: parentValue, available: true}
	budget := &temporarySurfaceBudget{background: parent}
	node := &svgNode{
		name: "g",
		attrs: map[string]string{"enable-background": "new 0 0 5 5"},
		children: []*svgNode{{name: "text", attrs: map[string]string{}}},
	}
	base := svgStyle{fill: color.Black, visibility: "visible", opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	err := renderNodeContent(image.NewRGBA(image.Rect(0, 0, 10, 10)), node, base, identity(), nil, nil, nil, nil, nil, budget)
	if err == nil {
		t.Fatal("renderNodeContent() error = nil, want unsupported text child error")
	}
	if budget.background != parent {
		t.Fatal("container scope was not restored after child rendering failed")
	}
}

func TestRenderNodeContentNonContainerDoesNotPushBackgroundScope(t *testing.T) {
	parentValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	parent := &backgroundContext{mode: parentValue.mode, value: parentValue}
	budget := &temporarySurfaceBudget{background: parent}
	node := &svgNode{name: "rect", attrs: map[string]string{"width": "1", "height": "1"}}
	base := svgStyle{fill: color.Black, visibility: "visible", opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4}
	if err := renderNodeContent(image.NewRGBA(image.Rect(0, 0, 2, 2)), node, base, identity(), nil, nil, nil, nil, nil, budget); err != nil {
		t.Fatalf("renderNodeContent() error = %v", err)
	}
	if budget.background != parent {
		t.Fatal("non-container element changed the active background scope")
	}
}

func backgroundCaptureTestStyle() svgStyle {
	return svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
}

func backgroundCaptureTestBudget() (*temporarySurfaceBudget, func()) {
	rootValue := enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	budget := &temporarySurfaceBudget{background: &backgroundContext{mode: rootValue.mode, value: rootValue}}
	restore := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	return budget, restore
}

func renderBackgroundCaptureTestNode(t *testing.T, dst *image.RGBA, budget *temporarySurfaceBudget, node *svgNode) error {
	t.Helper()
	return renderNodeWithBackgroundCapture(dst, node, backgroundCaptureTestStyle(), identity(), nil, nil, nil, nil, nil, budget)
}

func TestRenderNodeWithBackgroundCapturePublishesCompletedSiblingPixelsInOrder(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 2)
	dst := image.NewRGBA(bounds)
	budget, restore := backgroundCaptureTestBudget()
	defer restore()

	first := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red",
	}}
	second := &svgNode{name: "rect", attrs: map[string]string{
		"x": "1", "y": "0", "width": "2", "height": "2", "fill": "blue",
	}}
	if err := renderBackgroundCaptureTestNode(t, dst, budget, first); err != nil {
		t.Fatalf("render first sibling: %v", err)
	}
	if err := renderBackgroundCaptureTestNode(t, dst, budget, second); err != nil {
		t.Fatalf("render second sibling: %v", err)
	}
	snapshot := budget.background.surface
	if snapshot == nil || snapshot.Bounds() != bounds {
		t.Fatalf("backdrop snapshot = %#v, want bounds %v", snapshot, bounds)
	}
	for _, x := range []int{0, 1, 2} {
		if got, want := dst.RGBAAt(x, 0), snapshot.RGBAAt(x, 0); got != want {
			t.Fatalf("visible/backdrop pixel at x=%d differs: visible=%#v backdrop=%#v", x, got, want)
		}
	}
	if got := snapshot.RGBAAt(0, 0); got != (color.RGBA{R: 255, A: 255}) {
		t.Fatalf("first sibling backdrop pixel = %#v, want opaque red", got)
	}
	if got := snapshot.RGBAAt(1, 0); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("overlap backdrop pixel = %#v, want later opaque blue", got)
	}
}

func TestRenderNodeWithBackgroundCaptureDoesNotPublishFailedChild(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	budget, restore := backgroundCaptureTestBudget()
	defer restore()
	failed := &svgNode{name: "g", children: []*svgNode{
		{name: "rect", attrs: map[string]string{"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red"}},
		{name: "text", attrs: map[string]string{"x": "0", "y": "1"}},
	}}
	if err := renderBackgroundCaptureTestNode(t, dst, budget, failed); err == nil {
		t.Fatal("render failed child: expected unsupported text error")
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("failed child changed visible destination: %#v", got)
	}
	if budget.background.surface != nil {
		t.Fatalf("failed child retained an uncommitted backdrop surface: %#v", budget.background.surface.Bounds())
	}
	if budget.backgroundCaptureOwner != nil {
		t.Fatal("failed child leaked active capture owner")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("failed child leaked temporary surfaces: used=%d, want 0", budget.usedPixels)
	}
}

func TestNestedNewScopePublishesOnlyFinalContributionToAncestor(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 3, 3))
	budget, restore := backgroundCaptureTestBudget()
	defer restore()
	nested := &svgNode{name: "g", attrs: map[string]string{"enable-background": "new"}, children: []*svgNode{
		{name: "rect", attrs: map[string]string{"x": "1", "y": "1", "width": "1", "height": "1", "fill": "green"}},
	}}
	if err := renderBackgroundCaptureTestNode(t, dst, budget, nested); err != nil {
		t.Fatalf("render nested new scope: %v", err)
	}
	if got := budget.background.surface.RGBAAt(1, 1); got != (color.RGBA{G: 128, A: 255}) {
		t.Fatalf("ancestor backdrop pixel = %#v, want opaque CSS green contribution", got)
	}
	if budget.backgroundCaptureOwner != nil {
		t.Fatal("background capture owner leaked after nested render")
	}
}

func TestNestedNewFailureReleasesInnerSnapshotAndDoesNotPublishToOuter(t *testing.T) {
	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	budget, restore := backgroundCaptureTestBudget()
	defer restore()
	failed := &svgNode{name: "g", attrs: map[string]string{"enable-background": "new"}, children: []*svgNode{
		{name: "rect", attrs: map[string]string{"x": "0", "y": "0", "width": "2", "height": "2", "fill": "red"}},
		{name: "text"},
	}}
	if err := renderBackgroundCaptureTestNode(t, dst, budget, failed); err == nil {
		t.Fatal("nested render: expected unsupported text error")
	}
	if budget.background.surface != nil {
		t.Fatalf("failed nested scope retained an uncommitted ancestor backdrop: %#v", budget.background.surface.Bounds())
	}
	if budget.backgroundCaptureOwner != nil {
		t.Fatal("nested error leaked active capture owner")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("nested error leaked inner/foreground surfaces: used=%d, want 0", budget.usedPixels)
	}
}

func TestInvalidNewScopeKeepsDirectChildInOwnCanvas(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	dst := image.NewRGBA(bounds)
	budget, restore := backgroundCaptureTestBudget()
	defer restore()
	outer := budget.background

	restoreInvalid := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{width: 0, height: 2},
		hasRegion: true,
		regionValid: true,
	})
	defer restoreInvalid()

	child := &svgNode{name: "rect", attrs: map[string]string{
		"x": "0", "y": "0", "width": "1", "height": "1", "fill": "green",
	}}
	if err := renderBackgroundCaptureTestNode(t, dst, budget, child); err != nil {
		t.Fatalf("render child under invalid new scope: %v", err)
	}
	invalidCanvas := budget.background.surface
	if invalidCanvas == nil {
		t.Fatal("invalid new scope did not retain its own capture canvas")
	}
	if got := invalidCanvas.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("zero-width scope canvas pixel = %#v, want transparent due to empty region", got)
	}
	if outer.surface != nil {
		t.Fatal("direct child under invalid new scope unexpectedly allocated the outer backdrop")
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{G: 128, A: 255}) {
		t.Fatalf("visible destination pixel = %#v, want opaque CSS green", got)
	}
	if budget.backgroundCaptureOwner != nil {
		t.Fatal("invalid new scope leaked the capture owner")
	}
	restoreInvalid()
	if budget.usedPixels != 0 {
		t.Fatalf("invalid new-scope canvas leaked temporary pixels after restore: used=%d", budget.usedPixels)
	}
}

func TestInvalidNewContainerPublishesCompletedGroupToOuterCapture(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	dst := image.NewRGBA(bounds)
	budget, restore := backgroundCaptureTestBudget()
	defer restore()
	outer := budget.background

	invalid := &svgNode{name: "g", attrs: map[string]string{
		"enable-background": "new 0 0 0 2",
	}, children: []*svgNode{
		{name: "rect", attrs: map[string]string{
			"x": "0", "y": "0", "width": "1", "height": "1", "fill": "green",
		}},
	}}
	if err := renderBackgroundCaptureTestNode(t, dst, budget, invalid); err != nil {
		t.Fatalf("render group with zero-width background region: %v", err)
	}
	if outer.surface == nil {
		t.Fatal("invalid new container did not publish its child into the available outer backdrop")
	}
	if got := outer.surface.RGBAAt(0, 0); got != (color.RGBA{G: 128, A: 255}) {
		t.Fatalf("outer backdrop pixel = %#v, want opaque CSS green", got)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{G: 128, A: 255}) {
		t.Fatalf("visible destination pixel = %#v, want opaque CSS green", got)
	}
	if budget.backgroundCaptureOwner != nil {
		t.Fatal("invalid new container leaked the capture owner")
	}
}
