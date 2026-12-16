package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"strings"
	"testing"
)

// Source: background_nested_test.go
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

// Source: background_nested_feimage_femerge_primitive_subregion_test.go
func TestNestedFeImageFeMergeHonorsExplicitPrimitiveSubregion(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs>
			<filter id="nested-read-alpha" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="outer-merge" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4">
				<feImage href="#nested-target" x="0" y="0" width="6" height="4" result="nested-image"/>
				<feMerge x="2" y="1" width="2" height="2" result="merged">
					<feMergeNode in="nested-image"/>
					<feMergeNode in="BackgroundImage"/>
				</feMerge>
			</filter>
			<g id="nested-target" enable-background="new">
				<rect width="6" height="4" fill="red" opacity="0.5"/>
				<rect width="6" height="4" fill="lime" filter="url(#nested-read-alpha)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect width="6" height="4" fill="red" opacity="0.5"/>
			<rect width="6" height="4" fill="blue" filter="url(#outer-merge)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 6, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested feImage/feMerge primitive subregion fixture: %v", err)
	}

	changedInside := 0
	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := dst.RGBAAt(x, y)
			if x >= 2 && x < 4 && y >= 1 && y < 3 {
				if got.A <= 128 {
					t.Errorf("pixel inside feMerge subregion (%d,%d) = %#v, want nested merge contribution over prior backdrop", x, y, got)
				} else {
					changedInside++
				}
				continue
			}
			if got.R < 250 || got.G != 0 || got.B != 0 || got.A < 127 || got.A > 129 {
				t.Errorf("pixel outside feMerge subregion (%d,%d) = %#v, want unchanged half-alpha red backdrop", x, y, got)
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("feMerge subregion did not publish any nested feImage contribution")
	}
}

// Source: background_nested_feimage_filter_snapshot_test.go
func TestNestedFeImageFilterDoesNotMutateCallerBackdropSnapshot(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="inner-mask">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<filter id="outer-mask">
			<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="nested-image"/>
			<feComposite in="nested-image" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<rect id="nested-target" x="0" y="0" width="2" height="2" fill="lime" filter="url(#inner-mask)"/>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#outer-mask)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested feImage filter snapshot fixture: %v", err)
	}

	// The referenced target is rendered into feImage's isolated intermediate
	// surface. Its own filter may read BackgroundAlpha, but its output must not
	// be published into the caller's backdrop. The outer composite therefore
	// still sees only the original half-alpha red sibling (~64 alpha source
	// contribution over that sibling, for ~160 final alpha).
	if got := dst.RGBAAt(0, 0).A; got < 159 || got > 161 {
		t.Fatalf("outer filter alpha after nested feImage evaluation = %d, want approximately 160", got)
	}
}

// Source: background_nested_feimage_image_then_alpha_allocation_failure_retry_test.go
func TestNestedFeImageBackgroundImageThenAlphaAllocationFailureReleasesScopesForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 17, B: 29, A: 128})
	backdropBefore := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}

	innerFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feBlend", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundImage", "mode": "multiply",
				"result": "image-read",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in",
			}},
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

	// Outer feImage output, nested SourceGraphic, and the first primitive
	// output (which has already consumed BackgroundImage) fit exactly. The
	// subsequent BackgroundAlpha snapshot allocation must fail.
	baseline := maxTemporarySurfacePixels - 12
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
	destinationBefore := append([]byte(nil), dst.Pix...)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested BackgroundImage-then-BackgroundAlpha allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if !bytes.Equal(dst.Pix, destinationBefore) {
		t.Fatal("nested dual-input allocation failure partially changed destination")
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after nested dual-input failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background {
		t.Fatal("nested dual-input failure changed caller background context")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("reference stacks after nested dual-input failure: filter=%v feImage=%v", budget.filterStack, useStack)
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("nested dual-input failure mutated caller backdrop pixels")
	}

	// Remove only synthetic budget pressure. Reuse the same filter graph and
	// reference stacks to ensure no failed first-input lookup remains cached.
	budget.usedPixels = 0
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "outer"); err != nil {
		t.Fatalf("nested dual-input retry after restoring budget = %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested dual-input retry = %d, want 0", budget.usedPixels)
	}
	if budget.background != background || len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("state after nested dual-input retry: background=%p filter=%v feImage=%v", budget.background, budget.filterStack, useStack)
	}
	if dst.RGBAAt(0, 0).A == 0 {
		t.Fatal("successful nested dual-input retry produced no visible output")
	}
	if !bytes.Equal(backdrop.Pix, backdropBefore) {
		t.Fatal("successful nested dual-input retry mutated caller backdrop pixels")
	}
}

// Source: background_nested_feimage_inside_mask_filter_preserves_caller_pair_test.go
func TestNestedFeImageInsideMaskFilterKeepsCallerBackgroundPairPinned(t *testing.T) {
	render := func(t *testing.T, nestedBackdropReads bool) *image.RGBA {
		t.Helper()
		nestedFilter, nestedFilterRef := "", ""
		if nestedBackdropReads {
			nestedFilter = `<filter id="mask-feimage-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
			</filter>`
			nestedFilterRef = `filter="url(#mask-feimage-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + nestedFilter + `
			<filter id="mask-content-feimage">
				<feImage href="#mask-feimage-target" x="0" y="0" width="4" height="4" result="nested-image"/>
				<feComposite in="nested-image" in2="SourceGraphic" operator="in"/>
			</filter>
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<rect width="4" height="4" fill="white" filter="url(#mask-content-feimage)"/>
			</mask>
			<filter id="outer-filter">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="caller-alpha"/>
				<feImage href="#outer-target" x="0" y="0" width="8" height="8" result="nested"/>
				<feBlend in="nested" in2="BackgroundImage" mode="multiply"/>
			</filter>
			<svg id="outer-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 4 4" overflow="hidden" enable-background="new">
				<rect width="4" height="4" fill="red" opacity="0.5"/>
				<rect width="4" height="4" fill="lime" mask="url(#nested-mask)"/>
			</svg>
			<rect id="mask-feimage-target" width="4" height="4" fill="blue" ` + nestedFilterRef + `/>
		</defs>
		<g enable-background="new">
			<rect width="8" height="8" fill="red" opacity="0.5"/>
			<rect width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage inside Mask-content Filter (nestedBackdropReads=%t): %v", nestedBackdropReads, err)
		}
		return dst
	}

	withNestedReads := render(t, true)
	withoutNestedReads := render(t, false)
	changed := false
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, baseline := withNestedReads.RGBAAt(x, y), withoutNestedReads.RGBAAt(x, y)
			if got.A != baseline.A {
				t.Errorf("caller alpha changed at (%d,%d) after nested Mask feImage Background reads: got %d, baseline %d", x, y, got.A, baseline.A)
			}
			if got != baseline {
				changed = true
			}
		}
	}
	if !changed {
		t.Fatal("nested target Filter did not affect the feImage rendered inside Mask content")
	}
}

// Source: background_nested_feimage_mask_filter_preserves_caller_pair_test.go
func TestNestedFeImageMaskFilterPreservesCallerBackgroundPair(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter, maskFilterRef := "", ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-background-inputs">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-background-inputs)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + maskFilter + `
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="4" height="4" fill="white" ` + maskFilterRef + `/>
			</mask>
			<filter id="outer-filter">
				<!-- Pin the caller frame before entering the nested SVG and Mask. -->
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="caller-alpha"/>
				<feImage href="#nested-target" x="0" y="0" width="8" height="8" result="nested"/>
				<feBlend in="nested" in2="BackgroundImage" mode="multiply"/>
			</filter>
			<svg id="nested-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 4 4" overflow="hidden" enable-background="new">
				<rect width="4" height="4" fill="red" opacity="0.5"/>
				<rect width="4" height="4" fill="lime" mask="url(#nested-mask)"/>
			</svg>
		</defs>
		<g enable-background="new">
			<rect width="8" height="8" fill="red" opacity="0.5"/>
			<rect width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage with combined-background Mask content Filter (filterMaskContent=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withMaskFilter := render(t, true)
	withoutMaskFilter := render(t, false)
	changedInside := false
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, baseline := withMaskFilter.RGBAAt(x, y), withoutMaskFilter.RGBAAt(x, y)
			if got.A != baseline.A {
				t.Errorf("pixel (%d,%d) caller alpha changed after nested Mask Filter: got %d, baseline %d", x, y, got.A, baseline.A)
			}
			if got != baseline {
				changedInside = true
			}
		}
	}
	if !changedInside {
		t.Fatal("nested Mask content Filter did not affect its feImage result")
	}
}

// Source: background_nested_feimage_narrow_alpha_region_test.go
func TestNestedFeImageNarrowBackgroundAlphaRegionDoesNotClipOuterSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedNarrowFilter bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		nestedFilter := ""
		if nestedNarrowFilter {
			innerFilter = `<filter id="inner-narrow" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="2" primitiveUnits="userSpaceOnUse">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"
					x="1" width="1"/>
			</filter>`
			nestedFilter = `filter="url(#inner-narrow)"`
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
			t.Fatalf("render nested narrow BackgroundAlpha region (enabled=%t): %v", nestedNarrowFilter, err)
		}
		return dst
	}

	withNarrowNestedRegion := render(t, true)
	withoutNestedFilter := render(t, false)

	// The inner primitive specifies only x and width. Its omitted y and height
	// must inherit the full input-subregion bounds (the 4x2 Filter region).
	// The nested filter's offset 1x2 primitive region must not narrow or replace
	// the caller's 4x2 BackgroundAlpha snapshot. Both sides outside that
	// subregion must retain their respective backdrop values.
	for y := 0; y < 2; y++ {
		for _, x := range []int{0, 2, 3} {
			got := withNarrowNestedRegion.RGBAAt(x, y)
			want := withoutNestedFilter.RGBAAt(x, y)
			if got != want {
				t.Errorf("outside-region pixel (%d,%d) after nested narrow BackgroundAlpha = %#v, want outer full-region result %#v", x, y, got, want)
			}
		}
	}

	// The narrow inner primitive is active only on the offset column x=1. Its
	// clipped result must be observably different from the unfiltered target;
	// otherwise the outside-region equality above could pass without exercising
	// the nested primitive-region boundary at all.
	for y := 0; y < 2; y++ {
		got := withNarrowNestedRegion.RGBAAt(1, y)
		want := withoutNestedFilter.RGBAAt(1, y)
		if got == want {
			t.Errorf("inside-region pixel (1,%d) after nested narrow BackgroundAlpha = %#v, want a result distinct from unfiltered control %#v", y, got, want)
		}
	}
}

// Source: background_nested_feimage_narrow_image_region_test.go
func TestNestedFeImageNarrowBackgroundImageRegionDoesNotClipOuterSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedNarrowFilter bool) *image.RGBA {
		t.Helper()
		innerFilter := ""
		nestedFilter := ""
		if nestedNarrowFilter {
			innerFilter = `<filter id="inner-narrow" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="2" primitiveUnits="userSpaceOnUse">
				<feComposite in="SourceGraphic" in2="BackgroundImage" operator="arithmetic"
					k3="1" x="1" width="1"/>
			</filter>`
			nestedFilter = `filter="url(#inner-narrow)"`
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
			t.Fatalf("render nested narrow BackgroundImage region (enabled=%t): %v", nestedNarrowFilter, err)
		}
		return dst
	}

	withNarrowNestedRegion := render(t, true)
	withoutNestedFilter := render(t, false)

	// Only the offset x=1 column belongs to the inner primitive region. The
	// inner Filter's BackgroundImage lookup must still use its full 4x2 filter
	// region and must not replace or narrow the caller's outer snapshot.
	for y := 0; y < 2; y++ {
		for _, x := range []int{0, 2, 3} {
			got := withNarrowNestedRegion.RGBAAt(x, y)
			want := withoutNestedFilter.RGBAAt(x, y)
			if got != want {
				t.Errorf("outside-region pixel (%d,%d) after nested narrow BackgroundImage = %#v, want outer full-region result %#v", x, y, got, want)
			}
		}
	}

	// k3=1 copies the BackgroundImage into the nested target on the selected
	// column, so this pixel must differ from the unfiltered green target.
	for y := 0; y < 2; y++ {
		got := withNarrowNestedRegion.RGBAAt(1, y)
		want := withoutNestedFilter.RGBAAt(1, y)
		if got == want {
			t.Errorf("inside-region pixel (1,%d) after nested narrow BackgroundImage = %#v, want a result distinct from unfiltered control %#v", y, got, want)
		}
	}
}

// Source: background_nested_feimage_pins_caller_background_pair_alpha_first_test.go
func TestNestedFeImageCannotSplitCallerBackgroundAlphaAndImageFramesWhenAlphaIsReadFirst(t *testing.T) {
	render := func(t *testing.T, nestedBackdropRead bool) *image.RGBA {
		t.Helper()
		innerFilter, innerRef := "", ""
		if nestedBackdropRead {
			innerFilter = `<filter id="inner-backdrop">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			innerRef = `filter="url(#inner-backdrop)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + innerFilter + `
			<filter id="outer-filter">
				<!-- Resolve BackgroundAlpha first, pinning the caller's frame. -->
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="caller-alpha"/>
				<feImage href="#nested-target" x="0" y="0" width="8" height="8" result="nested"/>
				<!-- BackgroundImage must still come from the same caller frame. -->
				<feBlend in="nested" in2="BackgroundImage" mode="multiply"/>
			</filter>
			<svg id="nested-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 2 2" transform="matrix(0 1 -1 0 6 0)"
				overflow="visible" enable-background="new 0 0 1 2">
				<rect x="0" y="0" width="2" height="2" fill="blue"/>
				<rect x="0" y="0" width="2" height="2" fill="lime" ` + innerRef + `/>
			</svg>
		</defs>
		<g enable-background="new">
			<rect width="8" height="8" fill="red" opacity="0.5"/>
			<rect width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage with caller BackgroundAlpha-first ordering (nestedBackdropRead=%t): %v", nestedBackdropRead, err)
		}
		return dst
	}

	withNestedRead := render(t, true)
	withoutNestedRead := render(t, false)
	changedPixels := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, baseline := withNestedRead.RGBAAt(x, y), withoutNestedRead.RGBAAt(x, y)
			if got.A != baseline.A {
				t.Errorf("pixel (%d,%d) caller BackgroundImage alpha changed after nested read: got %d, baseline %d", x, y, got.A, baseline.A)
			}
			if got != baseline {
				changedPixels++
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("nested Filter did not affect transformed feImage pixels when caller resolved BackgroundAlpha first")
	}
}

// Source: background_nested_feimage_pins_caller_background_pair_test.go
func TestNestedFeImageCannotSplitCallerBackgroundImageAndAlphaFrames(t *testing.T) {
	render := func(t *testing.T, nestedBackdropRead bool) *image.RGBA {
		t.Helper()
		innerFilter, innerRef := "", ""
		if nestedBackdropRead {
			innerFilter = `<filter id="inner-backdrop">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			innerRef = `filter="url(#inner-backdrop)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			` + innerFilter + `
			<filter id="outer-filter">
				<!-- Resolve and pin the caller's BackgroundImage before nested rendering. -->
				<feOffset in="BackgroundImage" dx="0" dy="0" result="caller-background"/>
				<feImage href="#nested-target" x="0" y="0" width="8" height="8" result="nested"/>
				<!-- BackgroundAlpha must still be derived from the caller's pinned frame. -->
				<feComposite in="nested" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<svg id="nested-target" x="1" y="1" width="4" height="4"
				viewBox="0 0 2 2" transform="matrix(0 1 -1 0 6 0)"
				overflow="visible" enable-background="new 0 0 1 2">
				<rect x="0" y="0" width="2" height="2" fill="blue"/>
				<rect x="0" y="0" width="2" height="2" fill="lime" ` + innerRef + `/>
			</svg>
		</defs>
		<g enable-background="new">
			<rect width="8" height="8" fill="red" opacity="0.5"/>
			<rect width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
		</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage with caller BackgroundImage/Alpha inputs (nestedBackdropRead=%t): %v", nestedBackdropRead, err)
		}
		return dst
	}

	withNestedRead := render(t, true)
	withoutNestedRead := render(t, false)
	changedPixels := 0
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			got, baseline := withNestedRead.RGBAAt(x, y), withoutNestedRead.RGBAAt(x, y)
			if got.A != baseline.A {
				t.Errorf("pixel (%d,%d) caller BackgroundAlpha changed after nested BackgroundImage read: got %d, baseline %d", x, y, got.A, baseline.A)
			}
			if got != baseline {
				changedPixels++
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("nested Filter did not affect transformed feImage pixels")
	}
}

// Source: background_nested_feimage_repeated_snapshot_test.go
func TestRepeatedNestedFeImageFilterEvaluationsPreserveCallerBackdrop(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<filter id="inner-mask">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<filter id="outer-mask">
			<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="first-image"/>
			<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="second-image"/>
			<feComposite in="second-image" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<rect id="nested-target" x="0" y="0" width="2" height="2" fill="lime" filter="url(#inner-mask)"/>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#outer-mask)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render repeated nested feImage filter snapshot fixture: %v", err)
	}

	// Both feImage primitives independently render the same internally
	// filtered target. Neither intermediate result may be published into the
	// caller's backdrop. The outer BackgroundAlpha lookup must therefore see
	// only the original half-alpha red sibling and produce approximately 160
	// alpha after compositing the masked blue source.
	if got := dst.RGBAAt(0, 0).A; got < 159 || got > 161 {
		t.Fatalf("outer filter alpha after repeated nested feImage evaluation = %d, want approximately 160", got)
	}
}

// Source: background_nested_feimage_sibling_background_image_progression_test.go
func TestNestedFeImageSiblingFilterReadsUpdatedBackgroundImage(t *testing.T) {
	render := func(t *testing.T, includeFirstSibling bool) [4]uint8 {
		t.Helper()
		first := ""
		if includeFirstSibling {
			first = `<rect width="2" height="2" fill="blue" filter="url(#read-alpha)"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="read-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
				<filter id="read-image">
					<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
				</filter>
				<filter id="capture">
					<feImage href="#nested-target" x="0" y="0" width="2" height="2"/>
				</filter>
				<g id="nested-target" enable-background="new">
					<rect width="2" height="2" fill="red" opacity="0.5"/>
					` + first + `
					<rect width="2" height="2" fill="lime" filter="url(#read-image)"/>
				</g>
			</defs>
			<rect width="2" height="2" fill="black" filter="url(#capture)"/>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage with first sibling=%t: %v", includeFirstSibling, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	withoutFirst := render(t, false)
	withFirst := render(t, true)
	if withFirst[3] <= withoutFirst[3]+25 {
		t.Fatalf("nested sibling BackgroundImage did not include the first sibling's published contribution: without first=%v with first=%v", withoutFirst, withFirst)
	}
	if withFirst[1] <= withoutFirst[1]+25 {
		t.Fatalf("nested sibling BackgroundImage green contribution did not advance: without first=%v with first=%v", withoutFirst, withFirst)
	}
}

// Source: background_nested_feimage_sibling_femerge_publication_test.go
func TestNestedFeImageSiblingFeMergePublishesBackdropForFollowingFilter(t *testing.T) {
	render := func(t *testing.T, includeMergeSibling bool) [4]uint8 {
		t.Helper()
		first := ""
		if includeMergeSibling {
			first = `<rect width="2" height="2" fill="blue" filter="url(#publish-merge)"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
			<defs>
				<filter id="publish-merge">
					<feMerge>
						<feMergeNode in="BackgroundAlpha"/>
						<feMergeNode in="SourceGraphic"/>
					</feMerge>
				</filter>
				<filter id="read-image">
					<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
				</filter>
				<filter id="capture">
					<feImage href="#nested-target" x="0" y="0" width="2" height="2"/>
				</filter>
				<g id="nested-target" enable-background="new">
					<rect width="2" height="2" fill="red" opacity="0.5"/>
					` + first + `
					<rect width="2" height="2" fill="lime" filter="url(#read-image)"/>
				</g>
			</defs>
			<rect width="2" height="2" fill="black" filter="url(#capture)"/>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage with feMerge sibling=%t: %v", includeMergeSibling, err)
		}
		got := dst.RGBAAt(0, 0)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	withoutMerge := render(t, false)
	withMerge := render(t, true)
	if withMerge[3] <= withoutMerge[3]+50 {
		t.Fatalf("following sibling Filter did not observe feMerge-published backdrop alpha: without merge=%v with merge=%v", withoutMerge, withMerge)
	}
	if withMerge[1] <= withoutMerge[1]+50 {
		t.Fatalf("following sibling Filter did not observe feMerge-published BackgroundImage: without merge=%v with merge=%v", withoutMerge, withMerge)
	}
}

// Source: background_nested_feimage_sibling_fetile_background_alpha_progression_test.go
func TestNestedFeImageSiblingFeTileReadsPublishedBackgroundAlpha(t *testing.T) {
	render := func(t *testing.T, includePublisher bool) [4]uint8 {
		t.Helper()
		publisher := ""
		if includePublisher {
			publisher = `<rect width="4" height="4" fill="blue" filter="url(#publish)"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
			<defs>
				<filter id="publish">
					<feMerge>
						<feMergeNode in="BackgroundAlpha"/>
						<feMergeNode in="SourceGraphic"/>
					</feMerge>
				</filter>
				<filter id="tile-alpha" x="0" y="0" width="4" height="4"
					filterUnits="userSpaceOnUse">
					<feTile in="BackgroundAlpha" result="tiled-alpha"/>
					<feComposite in="SourceGraphic" in2="tiled-alpha" operator="in"/>
				</filter>
				<filter id="capture">
					<feImage href="#nested-target" x="0" y="0" width="4" height="4"/>
				</filter>
				<g id="nested-target" enable-background="new">
					<rect width="4" height="4" fill="red" opacity="0.5"/>
					` + publisher + `
					<rect width="4" height="4" fill="lime" filter="url(#tile-alpha)"/>
				</g>
			</defs>
			<rect width="4" height="4" fill="black" filter="url(#capture)"/>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage BackgroundAlpha feTile publisher=%t: %v", includePublisher, err)
		}
		got := dst.RGBAAt(1, 1)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	before := render(t, false)
	after := render(t, true)
	if after[3] <= before[3]+40 {
		t.Fatalf("feTile BackgroundAlpha did not observe the preceding sibling's published alpha: before=%v after=%v", before, after)
	}
	if after[1] <= before[1]+40 {
		t.Fatalf("following composite did not apply the tiled updated alpha to green SourceGraphic: before=%v after=%v", before, after)
	}
}
