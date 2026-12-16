package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"strings"
	"testing"
)

// Source: background_nested_alpha_composed_rotation_shear_publication_test.go
func TestNestedBackgroundAlphaPublicationUsesComposedRotationShearRegion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="3">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="6" height="3" fill="red" opacity="0.5"/>
			<g transform="matrix(0 1 -1 1 4 0)" enable-background="new 0 0 1 1">
				<rect width="1" height="1" fill="lime" opacity="0.5"
					filter="url(#read-background-alpha)"/>
			</g>
			<rect width="6" height="3" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 3))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render composed rotation/shear nested BackgroundAlpha publication: %v", err)
	}

	// The composed affine transform maps the local unit region to the
	// parallelogram x'=4-y, y'=x+y. Only device pixel center (3.5, 0.5)
	// lies inside it. The later outer sibling must see the nested
	// contribution at that pixel and the original ancestor backdrop elsewhere.
	for _, sample := range []struct {
		x, y int
		want int
	}{
		{x: 2, y: 0, want: 192},
		{x: 3, y: 0, want: 220},
		{x: 4, y: 0, want: 192},
		{x: 3, y: 1, want: 192},
		{x: 3, y: 2, want: 192},
	} {
		if got := int(dst.RGBAAt(sample.x, sample.y).A); got < sample.want-3 || got > sample.want+3 {
			t.Errorf("alpha at (%d,%d) = %d, want approximately %d", sample.x, sample.y, got, sample.want)
		}
	}
}

// Source: background_nested_alpha_disjoint_parent_child_regions_test.go
func TestNestedBackgroundAlphaPublicationDoesNotCrossDisjointRegions(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="1">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new 0 0 1 1">
			<rect width="4" height="1" fill="red" opacity="0.5"/>
			<g enable-background="new 2 0 1 1">
				<rect x="2" width="1" height="1" fill="lime" opacity="0.5"
					filter="url(#read-background-alpha)"/>
			</g>
			<rect width="4" height="1" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested BackgroundAlpha publication with disjoint regions: %v", err)
	}

	// The parent region [0,1) and child region [2,3) do not overlap.
	// The child therefore receives no ancestor backdrop pixels to read and
	// cannot publish a contribution into the parent snapshot. The outer
	// consumer sees only the original parent backdrop at x=0.
	for x, want := range []int{192, 128, 128, 128} {
		if got := int(dst.RGBAAt(x, 0).A); got < want-3 || got > want+3 {
			t.Errorf("alpha at x=%d = %d, want approximately %d", x, got, want)
		}
	}
}

// Source: background_nested_alpha_parent_child_region_intersection_test.go
func TestNestedBackgroundAlphaPublicationIntersectsParentAndChildRegions(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="1">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new 0 0 2 1">
			<rect width="4" height="1" fill="red" opacity="0.5"/>
			<g enable-background="new 1 0 2 1">
				<rect x="1" width="2" height="1" fill="lime" opacity="0.5"
					filter="url(#read-background-alpha)"/>
			</g>
			<rect width="4" height="1" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested BackgroundAlpha publication with overlapping regions: %v", err)
	}

	// The parent backdrop region is [0,2), while the child region is [1,3).
	// The child can read the parent's seeded backdrop only in their overlap
	// at x=1. Its completed contribution is then published to the parent,
	// whose own region clips publication to the same overlap. The final outer
	// sibling sees the updated alpha at x=1, the original parent alpha at x=0,
	// and no parent BackgroundAlpha outside x=[0,2).
	for x, want := range []int{192, 220, 128, 128} {
		if got := int(dst.RGBAAt(x, 0).A); got < want-3 || got > want+3 {
			t.Errorf("alpha at x=%d = %d, want approximately %d", x, got, want)
		}
	}
}

// Source: background_nested_alpha_rotated_region_publication_test.go
func TestNestedBackgroundAlphaPublicationUsesRotatedExplicitRegion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="3" height="2">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="3" height="2" fill="red" opacity="0.5"/>
			<g transform="matrix(0 1 -1 0 2 0)" enable-background="new 0 0 1 1">
				<rect width="1" height="1" fill="lime" opacity="0.5"
					filter="url(#read-background-alpha)"/>
			</g>
			<rect width="3" height="2" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 3, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render rotated nested BackgroundAlpha publication: %v", err)
	}

	// The 90-degree affine transform maps the local [0,1) x [0,1)
	// background region to device-space [1,2) x [0,1). The outer sibling
	// must observe the nested contribution only at that transformed pixel.
	for _, sample := range []struct {
		x, y int
		want int
	}{
		{x: 0, y: 0, want: 192},
		{x: 1, y: 0, want: 220},
		{x: 2, y: 0, want: 192},
		{x: 1, y: 1, want: 192},
	} {
		if got := int(dst.RGBAAt(sample.x, sample.y).A); got < sample.want-3 || got > sample.want+3 {
			t.Errorf("alpha at (%d,%d) = %d, want approximately %d", sample.x, sample.y, got, sample.want)
		}
	}
}

// Source: background_nested_alpha_scope_parent_publication_test.go
func TestNestedBackgroundAlphaScopePublishesCompletedBackdropToOuterSibling(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
		<defs>
			<filter id="read-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect width="1" height="1" fill="red" opacity="0.5"/>
			<g enable-background="new">
				<rect width="1" height="1" fill="lime" opacity="0.5"
					filter="url(#read-background-alpha)"/>
			</g>
			<rect width="1" height="1" fill="blue"
				filter="url(#read-background-alpha)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested BackgroundAlpha scope publication: %v", err)
	}

	// The nested scope starts from the parent's ~128 alpha backdrop. Its
	// half-alpha source is masked by that snapshot, then composited back into
	// the parent, advancing the parent's backdrop to roughly 160. The outer
	// sibling must consume that completed value; consuming the stale ~128
	// parent snapshot would leave the final alpha near 192 instead of ~220.
	if got := dst.RGBAAt(0, 0).A; got < 217 || got > 223 {
		t.Fatalf("final alpha after nested-scope publication = %d, want approximately 220", got)
	}
}

// Source: background_nested_feimage_alpha_failure_cleanup_test.go
func TestNestedFeImageBackgroundAlphaFailureReleasesCachesAndStacksForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	background := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		surface:   backdrop,
	}

	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			}},
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
		},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feImage", attrs: map[string]string{
				"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2",
			}},
		},
	}
	nestedTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}
	// Outer feImage output, nested SourceGraphic, BackgroundAlpha snapshot,
	// and the first nested primitive output consume 16 pixels. The following
	// nested primitive must fail at this exact budget boundary.
	baseline := maxTemporarySurfacePixels - 16
	budget := &temporarySurfaceBudget{
		background:  background,
		usedPixels:  baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested feImage filter error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after nested BackgroundAlpha failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after nested failure = %v, want empty", budget.filterStack)
	}
	if len(useStack) != 0 {
		t.Fatalf("feImage reference stack after nested failure = %v, want empty", useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after nested failure = %p, want original scope %p", budget.background, background)
	}

	innerFilter.children = innerFilter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("nested feImage retry after BackgroundAlpha cleanup = %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after nested retry = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after nested retry: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after nested retry = %p, want original scope %p", budget.background, background)
	}
}

// Source: background_nested_feimage_alpha_snapshot_allocation_failure_retry_test.go
func TestNestedFeImageBackgroundAlphaSnapshotAllocationFailureReleasesOuterAndNestedSurfacesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 17, B: 29, A: 128})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feComposite",
			attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			},
		}},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feImage",
			attrs: map[string]string{
				"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2",
			},
		}},
	}
	nestedTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}

	// The outer feImage result and nested SourceGraphic consume eight pixels.
	// Leave room for exactly those surfaces so the nested BackgroundAlpha
	// snapshot allocation itself fails before its first primitive can run.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline, filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	originalDestination := []color.RGBA{
		{R: 3, G: 5, B: 7, A: 11}, {R: 13, G: 17, B: 19, A: 23},
		{R: 29, G: 31, B: 37, A: 41}, {R: 43, G: 47, B: 53, A: 59},
	}
	for i, pixel := range originalDestination {
		dst.SetRGBA(i%2, i/2, pixel)
	}
	before := append([]byte(nil), dst.Pix...)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested BackgroundAlpha snapshot allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, before) {
		t.Fatal("nested BackgroundAlpha allocation failure partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after nested snapshot allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background {
		t.Fatal("nested snapshot allocation failure changed caller background context")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after nested snapshot allocation failure: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if got := backdrop.RGBAAt(0, 0); got != (color.RGBA{R: 255, G: 17, B: 29, A: 128}) {
		t.Fatalf("caller backdrop after nested snapshot allocation failure = %#v, want original pixel", got)
	}

	// Remove the synthetic pressure and retry the unchanged nested graph.
	// All reservations created by the failed attempt must have been released.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("nested feImage retry after BackgroundAlpha snapshot allocation failure = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful nested retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("state after successful nested retry: background=%p filter=%v feImage=%v", budget.background, budget.filterStack, useStack)
	}
	if dst.RGBAAt(0, 0).A == 0 {
		t.Fatal("successful nested retry produced no visible output")
	}
}

// Source: background_nested_feimage_background_image_failure_cleanup_test.go
func TestNestedFeImageBackgroundImageFailureReleasesSurfacesAndStacksForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	background := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		surface:   backdrop,
	}

	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundImage", "operator": "in",
			}},
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
		},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feImage", attrs: map[string]string{
				"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2",
			}},
		},
	}
	nestedTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}

	// The outer feImage output, nested SourceGraphic, and first nested
	// primitive output consume 12 pixels. The following primitive must fail.
	baseline := maxTemporarySurfacePixels - 12
	budget := &temporarySurfaceBudget{
		background:  background,
		usedPixels:  baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested BackgroundImage filter error = %v, want ErrTemporaryPixelLimit", err)
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after nested feImage failure = %#v, want transparent", x, y, got)
			}
		}
	}	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after nested BackgroundImage failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after nested failure = %v, want empty", budget.filterStack)
	}
	if len(useStack) != 0 {
		t.Fatalf("feImage reference stack after nested failure = %v, want empty", useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after nested failure = %p, want original scope %p", budget.background, background)
	}

	innerFilter.children = innerFilter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("nested feImage retry after BackgroundImage cleanup = %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after nested retry = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after nested retry: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after nested retry = %p, want original scope %p", budget.background, background)
	}
}

// Source: background_nested_feimage_background_image_snapshot_test.go
func TestNestedFeImageBackgroundImageReadDoesNotMutateCallerBackdrop(t *testing.T) {
	render := func(t *testing.T, readBackgroundImage bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		if readBackgroundImage {
			innerFilter = `<filter id="inner-image-read">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>`
		}
		nestedFilter := ""
		if readBackgroundImage {
			nestedFilter = `filter="url(#inner-image-read)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			` + innerFilter + `
			<filter id="outer-mask">
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="nested-image"/>
				<feComposite in="nested-image" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<rect id="nested-target" x="0" y="0" width="2" height="2" fill="lime" ` + nestedFilter + `/>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#outer-mask)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage BackgroundImage fixture (read=%t): %v", readBackgroundImage, err)
		}
		return dst
	}

	withNestedRead := render(t, true)
	withoutNestedRead := render(t, false)
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withNestedRead.RGBAAt(x, y)
			baseline := withoutNestedRead.RGBAAt(x, y)
			if got.A < 159 || got.A > 161 {
				t.Fatalf("pixel (%d,%d) alpha after nested BackgroundImage read = %d, want approximately 160", x, y, got.A)
			}
			if got.A != baseline.A {
				t.Fatalf("nested BackgroundImage read changed caller backdrop alpha: got %d, baseline %d", got.A, baseline.A)
			}
		}
	}
}

// Source: background_nested_feimage_combined_background_inputs_failure_cleanup_test.go
func TestNestedFeImageCombinedBackgroundInputsFailureRestoresScopesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	patternNode := &svgNode{
		name: "pattern",
		attrs: map[string]string{
			"id": "nested-backdrop-pattern",
			"patternUnits": "userSpaceOnUse",
			"patternContentUnits": "objectBoundingBox",
			"width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "0.5", "height": "1",
				"fill": "red", "opacity": "0.5",
			},
		}},
	}
	patternRoot := &svgNode{name: "svg", children: []*svgNode{patternNode}}
	patternIDs := map[string]*svgNode{"nested-backdrop-pattern": patternNode}
	patternBudget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	patterns, releasePatterns := buildPatterns(patternRoot, nil, patternIDs, patternBudget)
	backdropNode := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "url(#nested-backdrop-pattern)",
	}}
	baseStyle := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	if err := renderNode(backdrop, backdropNode, baseStyle, identity(), nil, patterns,
		patternIDs, make(map[string]bool), make(map[string]bool), patternBudget); err != nil {
		releasePatterns()
		t.Fatalf("render actual contextual Pattern backdrop for nested feImage: %v", err)
	}
	releasePatterns()
	patternBudget.closePatternContextCache()
	if patternBudget.usedPixels != 0 {
		t.Fatalf("Pattern backdrop construction retained %d temporary pixels", patternBudget.usedPixels)
	}
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode:      enableBackgroundNew,
		available: true,
		surface:   backdrop,
	}

	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-masked",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "alpha-masked", "in2": "BackgroundImage", "mode": "multiply",
			}},
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
		},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feImage", attrs: map[string]string{
				"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2",
			}},
		},
	}
	nestedTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}

	// Outer feImage output, nested SourceGraphic, BackgroundAlpha snapshot,
	// and first primitive output consume 16 pixels. BackgroundImage itself
	// reuses the active snapshot; the subsequent flood output must fail.
	baseline := maxTemporarySurfacePixels - 16
	budget := &temporarySurfaceBudget{
		background:  background,
		usedPixels:  baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested combined-background filter error = %v, want ErrTemporaryPixelLimit", err)
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after nested feImage failure = %#v, want transparent", x, y, got)
			}
		}
	}	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after combined-background failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after combined-background failure = %v, want empty", budget.filterStack)
	}
	if len(useStack) != 0 {
		t.Fatalf("feImage reference stack after combined-background failure = %v, want empty", useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after combined-background failure = %p, want original scope %p", budget.background, background)
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("nested feImage combined-background failure mutated caller backdrop pixels: got %v, want %v", backdrop.Pix, backdropPixels)
	}

	innerFilter.children = innerFilter.children[:2]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("nested combined-background retry after cleanup = %v", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixel budget after combined-background retry = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after combined-background retry: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if budget.background != background {
		t.Fatalf("active background after combined-background retry = %p, want original scope %p", budget.background, background)
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("nested feImage combined-background retry mutated caller backdrop pixels: got %v, want %v", backdrop.Pix, backdropPixels)
	}
}

// Source: background_nested_feimage_combined_background_inputs_snapshot_test.go
func TestNestedFeImageCombinedBackgroundInputsPreserveCallerSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedBackgroundReads bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		nestedFilter := ""
		if nestedBackgroundReads {
			innerFilter = `<filter id="inner-combined">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="image-combined"/>
				<feComposite in="image-combined" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			nestedFilter = `filter="url(#inner-combined)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			` + innerFilter + `
			<filter id="outer-mask">
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="nested-image"/>
				<feComposite in="nested-image" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<rect id="nested-target" x="0" y="0" width="2" height="2" fill="lime" ` + nestedFilter + `/>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#outer-mask)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage combined background inputs (nested reads=%t): %v", nestedBackgroundReads, err)
		}
		return dst
	}

	withNestedReads := render(t, true)
	withoutNestedReads := render(t, false)
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withNestedReads.RGBAAt(x, y)
			baseline := withoutNestedReads.RGBAAt(x, y)
			if got.A < 159 || got.A > 161 {
				t.Fatalf("pixel (%d,%d) alpha with nested combined background reads = %d, want approximately 160", x, y, got.A)
			}
			if baseline.A < 191 || baseline.A > 193 {
				t.Fatalf("control pixel (%d,%d) alpha = %d, want approximately 192", x, y, baseline.A)
			}
		}
	}
}

// Source: background_nested_feimage_combined_narrow_region_test.go
func TestNestedFeImageCombinedBackgroundInputsKeepFullSnapshotAcrossNarrowPrimitive(t *testing.T) {
	render := func(t *testing.T, nestedReads bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		nestedFilter := ""
		if nestedReads {
			innerFilter = `<filter id="inner-combined" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="2" primitiveUnits="userSpaceOnUse">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"
					result="mixed" x="1" width="1"/>
				<feComposite in="mixed" in2="BackgroundAlpha" operator="in"
					x="1" width="1"/>
			</filter>`
			nestedFilter = `filter="url(#inner-combined)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + innerFilter + `
			<filter id="outer-read" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="2">
				<feImage href="#nested-target" x="0" y="0" width="4" height="2" result="nested"/>
				<feComposite in="nested" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<rect id="nested-target" width="4" height="2" fill="lime" ` + nestedFilter + `/>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.25"/>
			<rect x="2" y="0" width="2" height="2" fill="red" opacity="0.75"/>
			<rect width="4" height="2" fill="blue" filter="url(#outer-read)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested combined backdrop inputs (enabled=%t): %v", nestedReads, err)
		}
		return dst
	}

	withNestedReads := render(t, true)
	withoutNestedReads := render(t, false)
	for y := 0; y < 2; y++ {
		for _, x := range []int{0, 2, 3} {
			got, want := withNestedReads.RGBAAt(x, y), withoutNestedReads.RGBAAt(x, y)
			if got != want {
				t.Errorf("outside nested primitive region pixel (%d,%d) = %#v, want control %#v", x, y, got, want)
			}
		}
		if got, want := withNestedReads.RGBAAt(1, y), withoutNestedReads.RGBAAt(1, y); got == want {
			t.Errorf("inside nested primitive region pixel (1,%d) = %#v, want observable combined-input effect relative to %#v", y, got, want)
		}
	}
}

// Source: background_nested_feimage_dual_input_cache_refresh_after_failure_test.go
func TestNestedFeImageDualBackdropCacheRefreshesAfterLateFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}

	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "SourceGraphic",
				"operator": "in", "result": "image-read",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "image-read", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-read",
			}},
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
		},
	}
	outerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "feImage",
			attrs: map[string]string{
				"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2",
			},
		}},
	}
	nestedTarget := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime", "filter": "url(#inner)",
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer": outerFilter, "inner": innerFilter, "nested-target": nestedTarget,
	}

	// Outer feImage, nested SourceGraphic, BackgroundAlpha, and the two
	// successful nested primitive outputs fit. The final flood output fails
	// only after both backdrop inputs have been read and cached.
	baseline := maxTemporarySurfacePixels - 20
	budget := &temporarySurfaceBudget{
		background: background, usedPixels: baseline, filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	useStack := make(map[string]bool)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested filter late dual-input failure = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after late dual-input failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 || budget.background != background {
		t.Fatalf("state after late dual-input failure: filter=%v feImage=%v background=%p", budget.filterStack, useStack, budget.background)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("destination after failed nested filter = %#v, want transparent", got)
	}

	// Change both backdrop color and alpha after failure. If either the
	// BackgroundImage borrow or the derived BackgroundAlpha surface survives
	// the failed invocation in a stale cache, the retry will not produce the
	// new opaque green pixel.
	backdrop.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	innerFilter.children = innerFilter.children[:2]
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("nested dual-input retry after backdrop mutation = %v", err)
	}
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{G: 255, A: 255}); got != want {
		t.Fatalf("nested dual-input retry pixel = %#v, want refreshed opaque green %#v", got, want)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful refreshed retry = %d, want 0", budget.usedPixels)
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 || budget.background != background {
		t.Fatalf("state after refreshed retry: filter=%v feImage=%v background=%p", budget.filterStack, useStack, budget.background)
	}
}
