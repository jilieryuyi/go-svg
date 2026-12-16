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
// Source: background_nested_test.go
// Source: background_nested_test.go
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

// Source: background_nested_feimage_sibling_fetile_background_image_progression_test.go
func TestNestedFeImageSiblingFeTileReadsPublishedBackgroundImage(t *testing.T) {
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
				<filter id="tile-backdrop" x="0" y="0" width="4" height="4"
					filterUnits="userSpaceOnUse">
					<feTile in="BackgroundImage"/>
				</filter>
				<filter id="capture">
					<feImage href="#nested-target" x="0" y="0" width="4" height="4"/>
				</filter>
				<g id="nested-target" enable-background="new">
					<rect width="4" height="4" fill="red" opacity="0.5"/>
					` + publisher + `
					<rect width="4" height="4" fill="lime" filter="url(#tile-backdrop)"/>
				</g>
			</defs>
			<rect width="4" height="4" fill="black" filter="url(#capture)"/>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage feTile publisher=%t: %v", includePublisher, err)
		}
		got := dst.RGBAAt(1, 1)
		return [4]uint8{got.R, got.G, got.B, got.A}
	}

	before := render(t, false)
	after := render(t, true)
	if after[3] <= before[3]+40 {
		t.Fatalf("feTile did not observe the preceding sibling's published alpha: before=%v after=%v", before, after)
	}
	if after[2] <= before[2]+40 {
		t.Fatalf("feTile did not observe the preceding sibling's blue BackgroundImage contribution: before=%v after=%v", before, after)
	}
}

// Source: background_nested_feimage_sibling_filters_backdrop_snapshot_test.go
func TestNestedFeImageSiblingFiltersKeepBackdropSnapshotConsistent(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
		<defs>
			<filter id="read-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
			<filter id="read-image">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="screen"/>
			</filter>
			<filter id="compare-references">
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="first"/>
				<feImage href="#nested-target" x="0" y="0" width="2" height="2" result="second"/>
				<feComposite in="first" in2="second" operator="xor"/>
			</filter>
			<g id="nested-target" enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="white" opacity="0.5"/>
				<rect x="0" y="0" width="2" height="2" fill="red" filter="url(#read-alpha)"/>
				<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#read-image)"/>
			</g>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
			<rect x="0" y="0" width="2" height="2" fill="blue" filter="url(#compare-references)"/>
		</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested feImage sibling-filter fixture: %v", err)
	}

	// The nested target has two independent child filters: the first reads
	// BackgroundAlpha and the second reads BackgroundImage. Both repeated
	// feImage evaluations must observe the same target-scope backdrop state.
	// Their identical outputs cancel through XOR, without publishing either
	// nested rendering into the caller's half-alpha red backdrop.
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := dst.RGBAAt(x, y)
			if got.R < 126 || got.R > 129 || got.G != 0 || got.B != 0 || got.A < 127 || got.A > 129 {
				t.Errorf("pixel (%d,%d) after repeated sibling-filter feImage references = %#v, want half-alpha red caller backdrop", x, y, got)
			}
		}
	}
}

// Source: background_nested_feimage_sibling_snapshot_progression_test.go
func TestNestedFeImageSiblingFiltersObservePublishedBackdropProgression(t *testing.T) {
	render := func(t *testing.T, includeFirstSibling bool) uint8 {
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
				<filter id="capture">
					<feImage href="#nested-target" x="0" y="0" width="2" height="2"/>
				</filter>
				<g id="nested-target" enable-background="new">
					<rect width="2" height="2" fill="white" opacity="0.5"/>
					` + first + `
					<rect width="2" height="2" fill="lime" filter="url(#read-alpha)"/>
				</g>
			</defs>
			<rect width="2" height="2" fill="black" filter="url(#capture)"/>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested feImage with first sibling=%t: %v", includeFirstSibling, err)
		}
		return dst.RGBAAt(0, 0).A
	}

	withoutFirst := render(t, false)
	withFirst := render(t, true)
	if withFirst <= withoutFirst+30 {
		t.Fatalf("second nested sibling Filter did not observe the first sibling's published backdrop: without first=%d with first=%d", withoutFirst, withFirst)
	}
	if withoutFirst < 185 || withoutFirst > 200 {
		t.Fatalf("single-sibling nested backdrop alpha = %d, want approximately 192", withoutFirst)
	}
	if withFirst < 225 {
		t.Fatalf("two-sibling nested backdrop alpha = %d, want at least 225", withFirst)
	}
}

// Source: background_nested_feimage_unavailable_caller_frame_test.go
func TestNestedFeImageCannotMakeUnavailableCallerBackgroundAvailable(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
	<defs>
		<filter id="nested-backdrop">
			<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
		</filter>
		<filter id="outer-filter">
			<!-- Pin the caller's unavailable Background frame before nested rendering. -->
			<feOffset in="BackgroundImage" dx="0" dy="0" result="caller-background"/>
			<feImage href="#nested-target" x="0" y="0" width="8" height="8" result="nested"/>
			<!-- A nested available frame must not become the caller's BackgroundAlpha. -->
			<feComposite in="nested" in2="BackgroundAlpha" operator="in"/>
		</filter>
		<svg id="nested-target" x="1" y="1" width="4" height="4"
			viewBox="0 0 2 2" overflow="visible" enable-background="new 0 0 2 2">
			<rect width="2" height="2" fill="red"/>
			<rect width="2" height="2" fill="lime" filter="url(#nested-backdrop)"/>
		</svg>
	</defs>
	<!-- No enabled new-scope ancestor: the caller has no Background snapshot. -->
	<rect width="8" height="8" fill="blue" filter="url(#outer-filter)"/>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 8))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested feImage with unavailable caller Background: %v", err)
	}
	for y := 0; y < 8; y++ {
		for x := 0; x < 8; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent: nested Background scope leaked into caller", x, y, got)
			}
		}
	}
}

// Source: background_nested_mask_feimage_failure_restores_caller_test.go
func TestNestedMaskFeImageLateFailureRestoresCallerBackgroundForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 255, A: 96})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 255, A: 192})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 255, A: 224})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{mode: enableBackgroundNew, available: true, surface: backdrop}

	innerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{
		{name: "feComposite", attrs: map[string]string{"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in", "result": "alpha"}},
		{name: "feBlend", attrs: map[string]string{"in": "alpha", "in2": "BackgroundImage", "mode": "multiply"}},
		{name: "feUnsupported", attrs: map[string]string{}},
	}}
	maskFeImageFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{
		{name: "feImage", attrs: map[string]string{"href": "#mask-feimage-target", "x": "0", "y": "0", "width": "2", "height": "2", "result": "nested"}},
		{name: "feComposite", attrs: map[string]string{"in": "nested", "in2": "SourceGraphic", "operator": "in"}},
	}}
	mask := &svgNode{name: "mask", attrs: map[string]string{
		"id": "outer-mask", "mask-type": "alpha", "maskUnits": "userSpaceOnUse",
		"x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "white", "filter": "url(#mask-feimage-filter)",
	}}}}
	nestedTarget := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "lime",
	}}
	maskFeImageTarget := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "blue", "filter": "url(#inner-filter)",
	}}
	outerFilter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "2", "height": "2",
	}, children: []*svgNode{
		{name: "feImage", attrs: map[string]string{"href": "#nested-target", "x": "0", "y": "0", "width": "2", "height": "2"}},
	}}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	ids := map[string]*svgNode{
		"outer-filter": outerFilter,
		"inner-filter": innerFilter,
		"mask-feimage-filter": maskFeImageFilter,
		"outer-mask": mask,
		"nested-target": nestedTarget,
		"mask-feimage-target": maskFeImageTarget,
	}
	for _, node := range ids {
		if node.name == "filter" || node.name == "mask" {
			for _, child := range node.children {
				child.parent = node
			}
		}
	}
	// Attach the nested target's Mask so the outer feImage traversal enters
	// Mask content, whose Filter then performs another feImage reference.
	nestedTarget.attrs["mask"] = "url(#outer-mask)"
	root := &svgNode{name: "svg"}
	gradients := map[string]*svgGradient{}
	budget := &temporarySurfaceBudget{
		background: background,
		filterStack: make(map[string]bool),
		viewportWidth: 2, viewportHeight: 2,
	}
	patterns, releasePatterns := buildPatterns(root, gradients, ids, budget)
	defer releasePatterns()
	dst := image.NewRGBA(bounds)
	useStack, clipStack := make(map[string]bool), make(map[string]bool)
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	err := applySVGFilter(dst, target, base, identity(), gradients, patterns, ids, useStack, clipStack, budget, "outer-filter")
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("nested Mask feImage late failure = %v, want ErrUnsupportedElement", err)
	}
	if got := dst.Pix; !bytes.Equal(got, make([]byte, len(got))) {
		t.Fatalf("destination after nested Mask feImage failure = %v, want transparent", got)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("nested Mask feImage failure changed caller Background scope or pixels")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 || len(clipStack) != 0 || len(budget.maskStack) != 0 {
		t.Fatalf("scope state after nested failure: filter=%v use=%v clip=%v mask=%v", budget.filterStack, useStack, clipStack, budget.maskStack)
	}

	// Change the caller's existing surface in place before retrying. The
	// failed nested invocation must not leave a cached BackgroundAlpha snapshot
	// that survives into the next outer Filter evaluation.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			backdrop.SetRGBA(x, y, color.RGBA{})
		}
	}
	if bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("test setup did not mutate the caller's Background surface before retry")
	}

	innerFilter.children = innerFilter.children[:2]
	dst = image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, base, identity(), gradients, patterns, ids, useStack, clipStack, budget, "outer-filter"); err != nil {
		t.Fatalf("nested Mask feImage retry = %v", err)
	}
	if budget.background != background {
		t.Fatal("nested Mask feImage retry changed caller Background scope")
	}
	if !bytes.Equal(backdrop.Pix, make([]byte, len(backdrop.Pix))) {
		t.Fatal("nested Mask feImage retry mutated the updated caller Background surface")
	}
	if len(budget.filterStack) != 0 || len(useStack) != 0 || len(clipStack) != 0 || len(budget.maskStack) != 0 {
		t.Fatalf("scope state after retry: filter=%v use=%v clip=%v mask=%v", budget.filterStack, useStack, clipStack, budget.maskStack)
	}
	if !bytes.Equal(dst.Pix, make([]byte, len(dst.Pix))) {
		t.Fatalf("nested Mask feImage retry reused the failed invocation's stale BackgroundAlpha snapshot: output=%v, want transparent after caller backdrop was cleared", dst.Pix)
	}
}

// Source: background_nested_mask_pattern_cache_failure_retry_test.go
func TestNestedMaskDualBackgroundFilterFailurePreservesContextualPatternCacheForRetry(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<pattern id="contextual-backdrop" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect x="0" y="0" width="0.5" height="1" fill="red" opacity="0.5"/>
			</pattern>
			<filter id="nested-dual-input-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha"
					operator="in" result="alpha-input"/>
				<feBlend in="alpha-input" in2="BackgroundImage" mode="multiply"
					result="combined-inputs"/>
				<feUnsupported/>
			</filter>
			<mask id="inner-context-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="4" height="4" fill="white"
					filter="url(#nested-dual-input-filter)"/>
			</mask>
			<mask id="outer-context-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<rect x="0" y="0" width="4" height="4" fill="white"
					mask="url(#inner-context-mask)"/>
			</mask>
		</defs>
		<rect id="pattern-backdrop" x="0" y="0" width="4" height="4"
			fill="url(#contextual-backdrop)"/>
		<rect id="nested-mask-target" x="0" y="0" width="4" height="4"
			fill="lime" mask="url(#outer-context-mask)"/>
	</svg>`

	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse nested Mask contextual Pattern fixture: %v", err)
	}
	ids := make(map[string]*svgNode)
	var collectIDs func(*svgNode)
	collectIDs = func(n *svgNode) {
		if id := n.attrs["id"]; id != "" {
			ids[id] = n
		}
		for _, child := range n.children {
			collectIDs(child)
		}
	}
	collectIDs(root)

	bounds := image.Rect(0, 0, 4, 4)
	gradients := parseGradients(root)
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		filterStack: make(map[string]bool),
	}
	patterns, releasePatterns := buildPatterns(root, gradients, ids, budget)
	defer releasePatterns()
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	backdrop := image.NewRGBA(bounds)
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)
	if err := renderNode(backdrop, ids["pattern-backdrop"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("render contextual Pattern backdrop: %v", err)
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels == 0 {
		t.Fatalf("contextual Pattern cache not populated: cache=%v", cache)
	}
	cacheTile := cache.entries[func() patternContextKey {
		for key := range cache.entries {
			return key
		}
		return patternContextKey{}
	}()].tile
	if cacheTile == nil {
		t.Fatal("contextual Pattern cache entry has no tile")
	}
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	budget.background = background

	dst := image.NewRGBA(bounds)
	err = renderNode(dst, ids["nested-mask-target"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("nested Mask dual-background Filter error = %v, want ErrUnsupportedElement", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination after nested Filter failure at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("nested Filter failure changed caller Background context or Pattern backdrop")
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		cacheTile != cache.entries[func() patternContextKey {
			for key := range cache.entries {
				return key
			}
			return patternContextKey{}
		}()].tile {
		t.Fatal("nested Mask failure discarded or replaced the completed contextual Pattern cache entry")
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Filter failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if budget.usedPixels != cache.pixels {
		t.Fatalf("temporary pixels after nested Filter failure = %d, cache owns %d",
			budget.usedPixels, cache.pixels)
	}

	// Remove only the injected Filter failure. The nested Mask graph must
	// retry against the same render-scoped Pattern tile and original backdrop.
	filter := ids["nested-dual-input-filter"]
	filter.children = filter.children[:2]
	if err := renderNode(dst, ids["nested-mask-target"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("nested Mask dual-background Filter retry = %v", err)
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		budget.usedPixels != cache.pixels {
		t.Fatalf("successful retry changed render-scoped Pattern cache ownership: cache=%p entries=%d pixels=%d budget=%d",
			budget.patternContexts, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("successful nested Filter retry changed caller Background context or Pattern backdrop")
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Filter retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful nested Mask dual-background Filter retry produced no visible output")
	}
	successPixels := append([]byte(nil), dst.Pix...)

	// Repeatedly reintroduce the same late Filter failure after a successful
	// render. Each failed pass must preserve the completed contextual tile,
	// leave the destination atomic, and permit another byte-identical retry.
	for attempt := 2; attempt <= 4; attempt++ {
		filter.children = append(filter.children, &svgNode{name: "feUnsupported", attrs: map[string]string{}})
		dst = image.NewRGBA(bounds)
		err = renderNode(dst, ids["nested-mask-target"], base, identity(),
			gradients, patterns, ids, useStack, clipStack, budget)
		if !errors.Is(err, ErrUnsupportedElement) {
			t.Fatalf("nested Mask failure cycle %d error = %v, want ErrUnsupportedElement", attempt, err)
		}
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
					t.Fatalf("destination after failure cycle %d at (%d,%d) = %#v, want transparent", attempt, x, y, got)
				}
			}
		}
		if budget.patternContexts != cache || len(cache.entries) != 1 ||
			budget.usedPixels != cache.pixels || cache.entries[func() patternContextKey {
				for key := range cache.entries { return key }
				return patternContextKey{}
			}()].tile != cacheTile {
			t.Fatalf("failure cycle %d changed completed Pattern cache ownership", attempt)
		}
		if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) ||
			len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("failure cycle %d leaked background or scope state", attempt)
		}

		filter.children = filter.children[:len(filter.children)-1]
		dst = image.NewRGBA(bounds)
		if err := renderNode(dst, ids["nested-mask-target"], base, identity(),
			gradients, patterns, ids, useStack, clipStack, budget); err != nil {
			t.Fatalf("nested Mask successful retry cycle %d = %v", attempt, err)
		}
		if !bytes.Equal(dst.Pix, successPixels) {
			t.Fatalf("successful retry cycle %d differs from first output: got %v, want %v",
				attempt, dst.Pix, successPixels)
		}
		if budget.patternContexts != cache || len(cache.entries) != 1 ||
			budget.usedPixels != cache.pixels || cache.entries[func() patternContextKey {
				for key := range cache.entries { return key }
				return patternContextKey{}
			}()].tile != cacheTile {
			t.Fatalf("successful retry cycle %d changed completed Pattern cache ownership", attempt)
		}
		if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) ||
			len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("successful retry cycle %d leaked background or scope state", attempt)
		}
	}

	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 ||
		cache.pixels != 0 || len(cache.entries) != 0 {
		t.Fatalf("render cache close retained resources: cache=%v budget=%d cachePixels=%d entries=%d",
			budget.patternContexts, budget.usedPixels, cache.pixels, len(cache.entries))
	}
}

// Source: background_nested_mask_surface_budget_failure_retry_test.go
func TestNestedMaskInnerSurfaceBudgetFailureReleasesOuterAndRetries(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 11, B: 19, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 23, G: 255, B: 37, A: 96})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 41, G: 53, B: 255, A: 192})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 67, G: 79, B: 89, A: 224})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}

	makeMask := func(id, childMask string) *svgNode {
		attrs := map[string]string{
			"id": id, "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		}
		childAttrs := map[string]string{
			"width": "2", "height": "2", "fill": "white",
		}
		if childMask != "" {
			childAttrs["mask"] = "url(#" + childMask + ")"
		}
		return &svgNode{
			name: "mask", attrs: attrs,
			children: []*svgNode{{name: "rect", attrs: childAttrs}},
		}
	}
	innerMask := makeMask("inner-mask", "")
	outerMask := makeMask("outer-mask", "inner-mask")
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"mask": "url(#outer-mask)",
		},
	}
	ids := map[string]*svgNode{
		"inner-mask": innerMask, "outer-mask": outerMask,
	}
	// The outer Mask reserves two destination-sized surfaces. Permit one
	// additional inner-Mask surface, then force its second allocation to fail.
	baseline := maxTemporarySurfacePixels - 3*int64(bounds.Dx()*bounds.Dy())
	budget := &temporarySurfaceBudget{
		background: background,
		filterStack: make(map[string]bool),
		viewportWidth: 2, viewportHeight: 2,
	}
	releaseReservation, err := budget.reservePixels(baseline)
	if err != nil {
		t.Fatal(err)
	}
	dst := image.NewRGBA(bounds)
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err = renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("nested Mask allocation error = %v, want ErrTemporaryPixelLimit", err)
	}
	if got := dst.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("destination after inner Mask allocation failure = %#v, want transparent", got)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after inner Mask allocation failure = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background {
		t.Fatal("inner Mask allocation failure changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("inner Mask allocation failure mutated caller backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after inner Mask allocation failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}

	// Repeat the same forced failure while the synthetic reservation remains
	// active. Each attempt must return to exactly the same budget baseline.
	for attempt := 2; attempt <= 4; attempt++ {
		dst = image.NewRGBA(bounds)
		err = renderNode(dst, target, base, identity(), nil, nil,
			ids, useStack, clipStack, budget)
		if !errors.Is(err, ErrTemporaryPixelLimit) {
			t.Fatalf("nested Mask allocation attempt %d error = %v, want ErrTemporaryPixelLimit", attempt, err)
		}
		if budget.usedPixels != baseline {
			t.Fatalf("temporary pixels after failed attempt %d = %d, want baseline %d", attempt, budget.usedPixels, baseline)
		}
		if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("scope state after failed attempt %d: mask=%v filter=%v use=%v clip=%v",
				attempt, budget.maskStack, budget.filterStack, useStack, clipStack)
		}
		if !bytes.Equal(backdrop.Pix, backdropPixels) || budget.background != background {
			t.Fatalf("failed attempt %d changed caller background state", attempt)
		}
	}

	// Release the synthetic pressure and retry the same nested graph.
	releaseReservation()
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after releasing synthetic reservation = %d, want 0", budget.usedPixels)
	}
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("nested Mask retry after budget recovery = %v", err)
	}
	if budget.background != background {
		t.Fatal("successful nested Mask retry changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("successful nested Mask retry mutated caller backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested Mask retry = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Mask retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful nested Mask retry produced no visible output")
	}
	successPixels := append([]byte(nil), dst.Pix...)

	// Re-render repeatedly with fresh destinations to detect retained
	// temporary surfaces or state that accumulates across successful renders.
	for attempt := 2; attempt <= 4; attempt++ {
		dst = image.NewRGBA(bounds)
		if err := renderNode(dst, target, base, identity(), nil, nil,
			ids, useStack, clipStack, budget); err != nil {
			t.Fatalf("nested Mask successful render %d = %v", attempt, err)
		}
		if !bytes.Equal(dst.Pix, successPixels) {
			t.Fatalf("nested Mask render %d differs from first successful output: got %v, want %v",
				attempt, dst.Pix, successPixels)
		}
		if budget.usedPixels != 0 {
			t.Fatalf("temporary pixels after successful render %d = %d, want 0", attempt, budget.usedPixels)
		}
		if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("scope state after successful render %d: mask=%v filter=%v use=%v clip=%v",
				attempt, budget.maskStack, budget.filterStack, useStack, clipStack)
		}
		if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
			t.Fatalf("successful render %d changed caller background state", attempt)
		}
	}
}

// Source: background_nested_masks_dual_background_failure_retry_test.go
func TestNestedMaskCombinedBackgroundFilterFailureUnwindsEveryMaskScopeForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, G: 11, B: 19, A: 128})
	backdrop.SetRGBA(1, 0, color.RGBA{R: 23, G: 255, B: 37, A: 96})
	backdrop.SetRGBA(0, 1, color.RGBA{R: 41, G: 53, B: 255, A: 192})
	backdrop.SetRGBA(1, 1, color.RGBA{R: 67, G: 79, B: 89, A: 224})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}

	makeFilter := func(injectFailure bool) *svgNode {
		children := []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha",
				"operator": "in", "result": "alpha-input",
			}},
			{name: "feBlend", attrs: map[string]string{
				"in": "alpha-input", "in2": "BackgroundImage",
				"mode": "multiply", "result": "combined-inputs",
			}},
		}
		if injectFailure {
			children = append(children, &svgNode{name: "feUnsupported"})
		}
		return &svgNode{
			name: "filter",
			attrs: map[string]string{
				"filterUnits": "userSpaceOnUse",
				"x": "0", "y": "0", "width": "2", "height": "2",
			},
			children: children,
		}
	}

	innerFilter := makeFilter(true)
	outerFilter := makeFilter(false)
	innerMask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "inner-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "2", "height": "2", "fill": "white",
				"filter": "url(#inner-filter)",
			},
		}},
	}
	outerMask := &svgNode{
		name: "mask",
		attrs: map[string]string{
			"id": "outer-mask", "mask-type": "alpha",
			"maskUnits": "userSpaceOnUse", "x": "0", "y": "0",
			"width": "2", "height": "2",
		},
		children: []*svgNode{{
			name: "rect",
			attrs: map[string]string{
				"width": "2", "height": "2", "fill": "white",
				"mask": "url(#inner-mask)",
				"filter": "url(#outer-filter)",
			},
		}},
	}
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "2", "height": "2", "fill": "lime",
			"mask": "url(#outer-mask)",
		},
	}
	ids := map[string]*svgNode{
		"inner-mask": innerMask, "outer-mask": outerMask,
		"inner-filter": innerFilter, "outer-filter": outerFilter,
	}
	budget := &temporarySurfaceBudget{
		background: background,
		filterStack: make(map[string]bool),
		viewportWidth: 2, viewportHeight: 2,
	}
	dst := image.NewRGBA(bounds)
	base := svgStyle{
		fill: color.Black, visibility: "visible", opacity: 1,
		fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	useStack := make(map[string]bool)
	clipStack := make(map[string]bool)

	err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget)
	if !errors.Is(err, ErrUnsupportedElement) {
		t.Fatalf("inner Mask-content combined-background Filter error = %v, want ErrUnsupportedElement", err)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if got := dst.RGBAAt(x, y); got != (color.RGBA{}) {
				t.Fatalf("destination at (%d,%d) after nested Mask failure = %#v, want transparent", x, y, got)
			}
		}
	}
	if budget.background != background {
		t.Fatal("nested Mask failure changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("nested Mask failure mutated caller backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested Mask failure = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Mask failure: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}

	// Remove only the injected failure and retry the same nested effect graph
	// with the same destination, background, budget, and recursion maps.
	innerFilter.children = innerFilter.children[:2]
	if err := renderNode(dst, target, base, identity(), nil, nil,
		ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("nested Mask combined-background Filter retry = %v", err)
	}
	if budget.background != background {
		t.Fatal("successful nested Mask retry changed caller Background context")
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatalf("successful nested Mask retry mutated caller backdrop: got %v, want %v", backdrop.Pix, backdropPixels)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after nested Mask retry = %d, want 0", budget.usedPixels)
	}
	if len(budget.maskStack) != 0 || len(budget.filterStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("scope state after nested Mask retry: mask=%v filter=%v use=%v clip=%v",
			budget.maskStack, budget.filterStack, useStack, clipStack)
	}
	if got := dst.RGBAAt(0, 0).A; got == 0 {
		t.Fatal("successful nested Mask retry produced no visible output")
	}
}

// Source: background_nested_new_accumulate_new_pattern_cache_test.go
func TestNestedNewAccumulateNewPatternCacheOwnershipAndUnwind(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	surfaceBounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOuter := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate outer Background: %v", err)
	}
	makePattern := func(id string) *svgPattern {
		return &svgPattern{
			width: 2, height: 2, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), opacity: 1, contextual: true,
			definitionID: id,
			content: []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": "white",
			}}},
			budget: budget,
		}
	}
	pattern := makePattern("new-accumulate-new")
	outerTile := pattern.contextualTile(bounds, identity())
	if outerTile == nil {
		t.Fatal("build outer Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 {
		t.Fatal("outer Pattern cache was not initialized")
	}

	restoreOuterAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	outerAccumulate := budget.background
	if outerAccumulate.parent != outer {
		t.Fatal("outer accumulate frame is not linked to outer new frame")
	}
	if got := pattern.contextualTile(bounds, identity()); got != outerTile {
		t.Fatal("outer accumulate frame changed nearest-new Pattern cache identity")
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	if inner.parent != outerAccumulate || inner == outer {
		t.Fatal("inner new frame is not nested below outer accumulate")
	}
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate inner Background: %v", err)
	}
	innerTile := pattern.contextualTile(bounds, identity())
	if innerTile == nil || innerTile == outerTile {
		t.Fatal("inner new frame reused the outer Pattern tile")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("nested cache before publication: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}

	restoreInnerAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate, regionValid: true,
	})
	if budget.background.parent != inner {
		t.Fatal("inner accumulate frame is not linked to inner new frame")
	}
	contribution := image.NewRGBA(surfaceBounds)
	contribution.SetRGBA(0, 0, color.RGBA{R: 30, G: 210, B: 70, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)
	if inner.generation != 1 {
		t.Fatalf("inner generation after accumulate publication = %d, want 1", inner.generation)
	}
	refreshedInnerTile := pattern.contextualTile(bounds, identity())
	if refreshedInnerTile == nil || refreshedInnerTile == innerTile {
		t.Fatal("inner Pattern cache was not refreshed after accumulate publication")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 {
		t.Fatalf("cache after inner publication: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}

	restoreInnerAccumulate()
	if budget.background != inner || inner.generation != 1 {
		t.Fatal("restoring inner accumulate did not preserve the published inner generation")
	}
	if got := pattern.contextualTile(bounds, identity()); got != refreshedInnerTile {
		t.Fatal("inner Pattern tile was not reusable after accumulate unwind")
	}
	restoreInner()
	if budget.background != outerAccumulate {
		t.Fatal("inner new unwind did not restore outer accumulate frame")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("inner scope retained Pattern cache resources: entries=%d pixels=%d", len(cache.entries), cache.pixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil {
		t.Fatal("shared Pattern retained an inner fast-path reference after inner scope exit")
	}
	if got := pattern.contextualTile(bounds, identity()); got != outerTile {
		t.Fatal("outer Pattern tile was not restored after nested new/accumulate/new unwind")
	}

	restoreOuterAccumulate()
	if budget.background != outer {
		t.Fatal("outer accumulate unwind did not restore outer new frame")
	}
	if got := pattern.contextualTile(bounds, identity()); got != outerTile {
		t.Fatal("outer Pattern tile changed after outer accumulate unwind")
	}
	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final unwind leaked resources: frame=%p reserved=%d entries=%d owners=%d cachePixels=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

// Source: background_nested_pattern_filter_failure_retry_cache_test.go
func TestNestedBackgroundPatternFilterFailurePreservesAncestorCacheAndRetries(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	surfaceBounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		filterStack: make(map[string]bool),
	}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate ancestor Background: %v", err)
	}

	outerPattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "nested-filter-failure-ancestor",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "green",
		}}},
		budget: budget,
	}
	outerTile := outerPattern.contextualTile(bounds, identity())
	if outerTile == nil {
		t.Fatal("build ancestor Pattern tile")
	}
	outerPixels := append([]byte(nil), outerTile.Pix...)
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 {
		t.Fatalf("ancestor cache initialization: cache=%p entries=%d owners=%d",
			cache, len(cache.entries), len(cache.fastPatterns))
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate nested Background: %v", err)
	}
	brokenFilter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse", "x": "0", "y": "0", "width": "4", "height": "4",
		},
		children: []*svgNode{{name: "feUnsupported"}},
	}
	innerChild := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"width": "0.5", "height": "1",
			"fill": "blue", "filter": "url(#nested-broken-filter)",
		},
	}
	innerPattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "nested-filter-failure-child",
		content: []*svgNode{innerChild},
		ids: map[string]*svgNode{"nested-broken-filter": brokenFilter},
		budget: budget,
	}
	outerNested := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "nested-filter-failure-parent",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "url(#nested-child)",
		}}},
		patterns: map[string]*svgPattern{"nested-child": innerPattern},
		budget: budget,
	}
	nestedTarget := outerNested.contextualTile(bounds, identity())
	if nestedTarget != nil {
		t.Fatal("parent Pattern published a tile after its nested Pattern Filter failed")
	}
	if budget.background != inner {
		t.Fatal("failed nested Pattern Filter changed the active inner Background frame")
	}
	if len(cache.entries) != 1 || cache.entries[patternContextKey{
		definitionID: "nested-filter-failure-ancestor",
		background: outer, backgroundGeneration: outer.generation,
		backgroundScope: outer,
	}] .tile != outerTile {
		t.Fatalf("failed nested Pattern build damaged ancestor cache: entries=%d", len(cache.entries))
	}
	if cache.pixels != 16 || budget.usedPixels != 48 {
		t.Fatalf("failed nested Pattern resource accounting: cache=%d reserved=%d, want 16/48",
			cache.pixels, budget.usedPixels)
	}
	if !bytes.Equal(outerTile.Pix, outerPixels) {
		t.Fatal("failed nested Pattern Filter mutated ancestor tile pixels")
	}
	if len(cache.buildingDefinitions) != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("failed nested Pattern left active build/filter scopes: builds=%v filters=%v",
			cache.buildingDefinitions, budget.filterStack)
	}

	// Repair only the nested Filter and retry with the same live frames/cache.
	delete(innerChild.attrs, "filter")
	retried := outerNested.contextualTile(bounds, identity())
	if retried == nil {
		t.Fatal("nested Pattern did not recover after repairing its Filter")
	}
	if len(cache.entries) != 3 || cache.pixels != 48 || budget.usedPixels != 80 {
		t.Fatalf("successful nested retry accounting: entries=%d cache=%d reserved=%d, want 3/48/80",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if !bytes.Equal(outerTile.Pix, outerPixels) || outerPattern.contextualTile(bounds, identity()) != outerTile {
		t.Fatal("successful nested retry changed or evicted ancestor Pattern tile")
	}
	if len(cache.buildingDefinitions) != 0 || len(budget.filterStack) != 0 {
		t.Fatalf("successful retry leaked build/filter scopes: builds=%v filters=%v",
			cache.buildingDefinitions, budget.filterStack)
	}

	restoreInner()
	if budget.background != outer || len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 32 {
		t.Fatalf("inner scope exit did not retain only ancestor resources: frame=%p entries=%d cache=%d reserved=%d",
			budget.background, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if innerPattern.lastContextTile != nil || innerPattern.lastContextValid ||
		innerPattern.lastContextCache != nil || innerPattern.lastContextBackground != nil ||
		outerNested.lastContextTile != nil || outerNested.lastContextValid ||
		outerNested.lastContextCache != nil || outerNested.lastContextBackground != nil {
		t.Fatal("nested Pattern definitions retained fast-path references after scope exit")
	}
	if outerPattern.contextualTile(bounds, identity()) != outerTile || !bytes.Equal(outerTile.Pix, outerPixels) {
		t.Fatal("ancestor Pattern cache was not reusable after nested failure, retry, and unwind")
	}

	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("closing empty cache changed released state: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
}

// Source: background_nested_pattern_generation_scope_unwind_test.go
func TestNestedBackgroundGenerationRefreshReleasesChildPatternTilesAndRestoresParentCache(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	surfaceBounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{
		viewportWidth: 2, viewportHeight: 2,
	}
	restoreRoot := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	rootFrame := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate root backdrop: %v", err)
	}
	pattern := func(id string) *svgPattern {
		return &svgPattern{
			width: 2, height: 2, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), opacity: 1, contextual: true,
			definitionID: id,
			content: []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": "red",
			}}},
			budget: budget,
		}
	}
	rootPattern := pattern("nested-generation-root")
	rootTile := rootPattern.contextualTile(bounds, identity())
	if rootTile == nil {
		t.Fatal("build root-scope Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels != 4 {
		t.Fatalf("root cache: cache=%p entries=%d pixels=%d", cache, len(cache.entries), cache.pixels)
	}

	restoreChild := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	childFrame := budget.background
	if childFrame == rootFrame || childFrame.parent == nil {
		t.Fatal("nested new Background frame was not isolated from root")
	}
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate child backdrop: %v", err)
	}
	childPattern := pattern("nested-generation-child")
	firstChildTile := childPattern.contextualTile(bounds, identity())
	if firstChildTile == nil || firstChildTile == rootTile {
		t.Fatal("build independent child-scope Pattern tile")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 || budget.usedPixels != 16 {
		t.Fatalf("initial nested cache accounting: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}

	contribution := image.NewRGBA(surfaceBounds)
	contribution.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	budget.accumulateBackgroundSurface(contribution, 1)
	secondChildTile := childPattern.contextualTile(bounds, identity())
	if secondChildTile == nil || secondChildTile == firstChildTile {
		t.Fatal("child Pattern reused a tile from the previous Background generation")
	}
	if len(cache.entries) != 2 || cache.pixels != 8 || budget.usedPixels != 16 {
		t.Fatalf("refreshed nested cache accounting: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if childPattern.lastContextBackground != childFrame ||
		childPattern.lastContextBackgroundGeneration != childFrame.generation {
		t.Fatal("child Pattern fast path does not identify the refreshed child generation")
	}

	// An out-of-order parent restore must not pop the active child frame or
	// invalidate either frame's Pattern cache. The same closure must remain
	// usable once the child has been restored.
	restoreRoot()
	if budget.background != childFrame || len(cache.entries) != 2 ||
		cache.pixels != 8 || budget.usedPixels != 16 {
		t.Fatal("out-of-order root restore changed the active child scope or its cache ownership")
	}

	restoreChild()
	if budget.background != rootFrame {
		t.Fatal("leaving nested Background scope did not restore exact root frame")
	}
	if len(cache.entries) != 1 || cache.pixels != 4 || budget.usedPixels != 8 {
		t.Fatalf("child scope retained stale Pattern or backdrop resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if childPattern.lastContextTile != nil || childPattern.lastContextValid ||
		childPattern.lastContextCache != nil || childPattern.lastContextBackground != nil {
		t.Fatal("child Pattern retained a fast-path reference after its Background scope exited")
	}
	if got := rootPattern.contextualTile(bounds, identity()); got != rootTile {
		t.Fatal("root Pattern cache was not reusable after child generation refresh and unwind")
	}
	if budget.usedPixels != 8 || len(cache.entries) != 1 {
		t.Fatalf("root cache reuse changed resource accounting: entries=%d reserved=%d", len(cache.entries), budget.usedPixels)
	}

	restoreRoot()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final scope cleanup leaked resources: background=%p reserved=%d entries=%d owners=%d cachePixels=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

// Source: background_nested_pattern_parent_partial_failure_test.go
func TestNestedPatternParentFailureRetainsCompletedChildWithinBackgroundScope(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 3, maxY: 2, valid: true}
	surfaceBounds := image.Rect(0, 0, 3, 2)
	budget := &temporarySurfaceBudget{
		viewportWidth: 3, viewportHeight: 2,
		filterStack: make(map[string]bool),
	}
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate outer Background: %v", err)
	}
	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate inner Background: %v", err)
	}

	child := &svgPattern{
		width: 3, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "scope-retained-completed-child",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "blue",
		}}},
		budget: budget,
	}
	brokenNode := &svgNode{name: "feUnsupported"}
	parent := &svgPattern{
		width: 3, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "scope-failing-parent",
		content: []*svgNode{
			{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": "url(#completed-child)",
			}},
			brokenNode,
		},
		patterns: map[string]*svgPattern{"completed-child": child},
		budget: budget,
	}

	if tile := parent.contextualTile(bounds, identity()); tile != nil {
		t.Fatal("parent Pattern published a tile after a later child element failed")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 {
		t.Fatalf("parent failure should retain only completed child tile: cache=%p entries=%d",
			cache, len(cache.entries))
	}
	var childTile *image.RGBA
	for key, entry := range cache.entries {
		if key.definitionID == child.definitionID && key.background == inner &&
			key.backgroundGeneration == inner.generation {
			childTile = entry.tile
			break
		}
	}
	if childTile == nil {
		t.Fatal("completed nested child tile was not retained in the active Background frame")
	}
	if cache.pixels != 6 || budget.usedPixels != 18 {
		t.Fatalf("after parent failure: cachePixels=%d reserved=%d, want 6/18",
			cache.pixels, budget.usedPixels)
	}
	if len(cache.buildingDefinitions) != 0 || len(cache.fastPatterns) != 1 {
		t.Fatalf("parent failure left active builds or published an incomplete fast path: builds=%v fastOwners=%d",
			cache.buildingDefinitions, len(cache.fastPatterns))
	}
	if got := childTile.RGBAAt(1, 1); got.B < 240 || got.A < 240 {
		t.Fatalf("completed child tile pixel = %#v, want opaque blue", got)
	}

	// Repair only the parent's trailing content node. The already completed
	// child tile must be reused rather than rasterized again.
	parent.content = parent.content[:1]
	retried := parent.contextualTile(bounds, identity())
	if retried == nil {
		t.Fatal("parent Pattern did not recover after removing the failing child element")
	}
	if len(cache.entries) != 2 || cache.pixels != 12 || budget.usedPixels != 24 {
		t.Fatalf("after parent retry: entries=%d cachePixels=%d reserved=%d, want 2/12/24",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if got := parent.contextualTile(bounds, identity()); got != retried {
		t.Fatal("parent retry did not publish a reusable completed tile")
	}
	if got := child.contextualTile(bounds, identity()); got != childTile {
		t.Fatal("parent retry rebuilt or replaced the completed child tile")
	}
	if len(cache.fastPatterns) != 2 || len(cache.buildingDefinitions) != 0 ||
		len(budget.filterStack) != 0 {
		t.Fatalf("successful parent retry left inconsistent fast/build/filter state: fast=%d builds=%v filters=%v",
			len(cache.fastPatterns), cache.buildingDefinitions, budget.filterStack)
	}

	restoreInner()
	if budget.background != outer || len(cache.entries) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 6 {
		t.Fatalf("inner Background unwind retained child/parent Pattern resources: frame=%p entries=%d cache=%d reserved=%d",
			budget.background, len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if child.lastContextTile != nil || child.lastContextValid ||
		child.lastContextCache != nil || child.lastContextBackground != nil ||
		parent.lastContextTile != nil || parent.lastContextValid ||
		parent.lastContextCache != nil || parent.lastContextBackground != nil {
		t.Fatal("nested Pattern definitions retained fast-path references after scope exit")
	}
	restoreOuter()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final Background cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

// Source: background_nested_pattern_scope_error_retry_test.go
func TestNestedBackgroundPatternFilterSourceErrorReleasesInnerOwnersAndPreservesAncestor(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<pattern id="inner-red" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect width="1" height="1" fill="red" opacity="0.5"/>
			</pattern>
			<pattern id="inner-blue" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect width="1" height="0.5" fill="blue" opacity="0.5"/>
			</pattern>
		</defs>
		<g id="nested-source" enable-background="new">
			<rect x="0" y="0" width="2" height="4" fill="url(#inner-red)"/>
			<rect x="2" y="0" width="2" height="4" fill="url(#inner-blue)"/>
			<rect x="0" y="0" width="-1" height="1" fill="white"/>
		</g>
	</svg>`

	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse nested Pattern source error fixture: %v", err)
	}
	ids := make(map[string]*svgNode)
	var collectIDs func(*svgNode)
	collectIDs = func(n *svgNode) {
		if id := n.attrs["id"]; id != "" {
			ids[id] = n
		}
		for _, child := range n.children {
			collectIDs(child)
		}
	}
	collectIDs(root)

	bounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		filterStack: make(map[string]bool),
	}
	gradients := parseGradients(root)
	patterns, releasePatterns := buildPatterns(root, gradients, ids, budget)
	defer releasePatterns()
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	dst := image.NewRGBA(bounds)
	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate ancestor Background surface: %v", err)
	}
	outerPattern := &svgPattern{
		width: 2, height: 2, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "ancestor-pattern",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "green",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 2, maxY: 2, valid: true}
	outerTile := outerPattern.contextualTile(target, identity())
	if outerTile == nil {
		t.Fatal("ancestor contextual Pattern tile failed to build")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 {
		t.Fatalf("ancestor cache was not initialized: cache=%p entries=%d owners=%d",
			cache, len(cache.entries), len(cache.fastPatterns))
	}
	outerPixels := append([]byte(nil), outerTile.Pix...)
	outerSurface := outer.surface

	render := func() error {
		return renderNodeWithBackgroundCapture(dst, ids["nested-source"], base,
			identity(), gradients, patterns, ids, make(map[string]bool),
			make(map[string]bool), budget)
	}
	for attempt := 1; attempt <= 2; attempt++ {
		err = render()
		if err == nil || !strings.Contains(err.Error(), "negative rectangle dimensions") {
			t.Fatalf("nested source attempt %d error = %v, want negative rectangle dimensions", attempt, err)
		}
		if budget.background != outer {
			t.Fatalf("failed nested source attempt %d did not restore ancestor Background frame", attempt)
		}
		if outer.surface != outerSurface || outer.surface == nil {
			t.Fatalf("failed nested source attempt %d released or replaced ancestor surface", attempt)
		}
		if budget.patternContexts != cache || len(cache.entries) != 1 ||
			len(cache.fastPatterns) != 1 || cache.pixels != 4 ||
			budget.usedPixels != 20 {
			t.Fatalf("failed nested source attempt %d leaked child resources or damaged ancestor cache: entries=%d owners=%d cachePixels=%d reserved=%d",
				attempt, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
		}
		ancestorTileFound := false
		for _, entry := range cache.entries {
			if entry.tile == outerTile {
				ancestorTileFound = true
				break
			}
		}
		if !ancestorTileFound {
			t.Fatalf("failed nested source attempt %d removed ancestor Pattern tile", attempt)
		}
		if outerPattern.contextualTile(target, identity()) != outerTile {
			t.Fatalf("failed nested source attempt %d failed to reuse ancestor Pattern tile", attempt)
		}
		if !bytes.Equal(outerTile.Pix, outerPixels) {
			t.Fatalf("failed nested source attempt %d mutated ancestor Pattern pixels", attempt)
		}
		if len(budget.filterStack) != 0 {
			t.Fatalf("failed nested source attempt %d leaked Filter stack: %v", attempt, budget.filterStack)
		}
	}

	// Repair the deliberately malformed child and retry through the same real
	// nested Background capture path. The successful child scope must also
	// invalidate its two Pattern owners on exit, leaving only the ancestor.
	ids["nested-source"].children[2].attrs["width"] = "1"
	if err := render(); err != nil {
		t.Fatalf("nested source retry after repairing child: %v", err)
	}
	if budget.background != outer || outer.surface != outerSurface {
		t.Fatal("successful nested source retry changed ancestor Background ownership")
	}
	ancestorTileFound := false
	for _, entry := range cache.entries {
		if entry.tile == outerTile {
			ancestorTileFound = true
			break
		}
	}
	if len(cache.entries) != 1 || len(cache.fastPatterns) != 1 ||
		!ancestorTileFound || cache.pixels != 4 || budget.usedPixels != 20 {
		t.Fatalf("successful nested source retry retained child cache resources: entries=%d owners=%d cachePixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	if outerPattern.contextualTile(target, identity()) != outerTile ||
		!bytes.Equal(outerTile.Pix, outerPixels) {
		t.Fatal("successful nested source retry did not preserve ancestor Pattern tile")
	}

	restoreOuter()
	if budget.background != nil || len(cache.entries) != 0 ||
		len(cache.fastPatterns) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("ancestor scope exit leaked resources: background=%p entries=%d owners=%d cachePixels=%d reserved=%d",
			budget.background, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("final cache close changed released state: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
}

// Source: background_nested_scope_generation_transitions_test.go
func TestNestedBackgroundGenerationAndPatternIdentityAcrossScopeTransitions(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 2)
	budget := &temporarySurfaceBudget{
		viewportWidth: 3, viewportHeight: 2,
		background: &backgroundContext{
			mode: enableBackgroundAccumulate,
			value: enableBackground{mode: enableBackgroundAccumulate, regionValid: true},
		},
	}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 3, maxY: 2, valid: true}
	key := func() patternContextKey {
		t.Helper()
		got, ok := newPatternContextKey("nested-background-transitions", targetBounds, identity(), budget, 1, 1)
		if !ok {
			t.Fatal("active Background context did not produce a Pattern key")
		}
		return got
	}
	push := func(mode enableBackgroundMode) func() {
		return budget.pushBackgroundScope(enableBackground{
			mode: mode, regionValid: true,
		})
	}

	restoreOuter := push(enableBackgroundNew)
	outer := budget.background
	outerDst := image.NewRGBA(bounds)
	outerDst.SetRGBA(0, 0, color.RGBA{R: 40, A: 255})
	if err := budget.seedCurrentBackgroundScope(outerDst); err != nil {
		t.Fatalf("seed outer new scope: %v", err)
	}
	if outer.generation != 1 || outer.surface == nil {
		t.Fatalf("outer seed state = generation %d, surface %p; want generation 1 and a surface", outer.generation, outer.surface)
	}
	outerSeedKey := key()

	restoreOuterAccumulate := push(enableBackgroundAccumulate)
	outerLayer := image.NewRGBA(bounds)
	outerLayer.SetRGBA(1, 0, color.RGBA{G: 90, A: 255})
	budget.accumulateBackgroundSurface(outerLayer, 1)
	if outer.generation != 2 {
		t.Fatalf("outer generation after outer accumulate = %d, want 2", outer.generation)
	}
	outerUpdatedKey := key()
	if outerUpdatedKey == outerSeedKey {
		t.Fatal("outer accumulate contribution did not invalidate the outer Pattern key")
	}

	restoreInner := push(enableBackgroundNew)
	inner := budget.background
	innerDst := image.NewRGBA(bounds)
	innerDst.SetRGBA(2, 0, color.RGBA{B: 120, A: 255})
	if err := budget.seedCurrentBackgroundScope(innerDst); err != nil {
		t.Fatalf("seed inner new scope: %v", err)
	}
	if inner.generation != 1 || inner.surface == nil {
		t.Fatalf("inner seed state = generation %d, surface %p; want generation 1 and a surface", inner.generation, inner.surface)
	}
	if got := inner.surface.RGBAAt(0, 0); got != (color.RGBA{R: 40, A: 255}) {
		t.Fatalf("inner inherited outer backdrop pixel = %#v, want outer red pixel", got)
	}
	if got := inner.surface.RGBAAt(1, 0); got != (color.RGBA{G: 90, A: 255}) {
		t.Fatalf("inner inherited accumulated outer pixel = %#v, want outer green pixel", got)
	}
	if got := inner.surface.RGBAAt(2, 0); got != (color.RGBA{B: 120, A: 255}) {
		t.Fatalf("inner destination pixel = %#v, want inner blue pixel", got)
	}
	innerSeedKey := key()
	if innerSeedKey == outerUpdatedKey {
		t.Fatal("inner new scope reused its ancestor Pattern cache identity")
	}

	restoreInnerAccumulate := push(enableBackgroundAccumulate)
	innerLayer := image.NewRGBA(bounds)
	innerLayer.SetRGBA(0, 1, color.RGBA{R: 200, A: 255})
	budget.accumulateBackgroundSurface(innerLayer, 1)
	if inner.generation != 2 || outer.generation != 2 {
		t.Fatalf("inner accumulate generations = inner %d, outer %d; want 2 and 2", inner.generation, outer.generation)
	}
	innerUpdatedKey := key()
	if innerUpdatedKey == innerSeedKey {
		t.Fatal("inner accumulate contribution did not invalidate the inner Pattern key")
	}
	restoreInnerAccumulate()

	restoreInner()
	if budget.background == nil || budget.background.mode != enableBackgroundAccumulate || budget.background.parent != outer {
		t.Fatal("popping inner new scope did not restore the outer accumulate frame")
	}
	if got := key(); got != outerUpdatedKey {
		t.Fatal("popping inner new scope did not restore the updated outer Pattern identity")
	}
	if got := outer.surface.RGBAAt(0, 1); got.A != 0 {
		t.Fatalf("inner contribution leaked into outer Background surface: %#v", got)
	}

	restoreOuterAccumulate()
	if budget.background != outer {
		t.Fatal("popping outer accumulate scope did not restore the outer new frame")
	}
	outerFinalLayer := image.NewRGBA(bounds)
	outerFinalLayer.SetRGBA(2, 1, color.RGBA{G: 210, A: 255})
	budget.accumulateBackgroundSurface(outerFinalLayer, 1)
	if outer.generation != 3 {
		t.Fatalf("outer generation after resumed accumulation = %d, want 3", outer.generation)
	}
	if got := key(); got == outerUpdatedKey {
		t.Fatal("resumed outer accumulation did not invalidate the restored Pattern key")
	}

	restoreOuter()
	if budget.background == nil || budget.background.mode != enableBackgroundAccumulate {
		t.Fatal("popping outer new scope did not restore the root Background frame")
	}
	if budget.usedPixels != 0 {
		t.Fatalf("nested Background scope cleanup leaked %d temporary pixels", budget.usedPixels)
	}
}

// Source: background_nested_scope_pattern_cache_identity_test.go
func TestPatternContextKeyFollowsPushedNestedBackgroundScopes(t *testing.T) {
	bounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	outer := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		generation: 11,
		surface: image.NewRGBA(image.Rect(0, 0, 4, 4)),
	}
	budget := &temporarySurfaceBudget{
		viewportWidth: 4,
		viewportHeight: 4,
		background: outer,
	}
	key := func() patternContextKey {
		t.Helper()
		got, ok := newPatternContextKey("scope-lifecycle", bounds, identity(), budget, 1, 1)
		if !ok {
			t.Fatal("valid Background scope did not produce a Pattern context key")
		}
		return got
	}

	outerKey := key()

	// An accumulate frame is transparent to BackgroundImage/BackgroundAlpha
	// lookup and therefore must preserve the nearest ancestor new-frame key.
	restoreAccumulate := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundAccumulate,
		regionValid: true,
	})
	accumulateFrame := budget.background
	if got := key(); got != outerKey {
		t.Fatal("accumulate frame unexpectedly shadowed its ancestor Background cache identity")
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		regionValid: true,
	})
	innerFrame := budget.background
	if innerFrame == accumulateFrame || innerFrame.parent != accumulateFrame {
		t.Fatal("nested new frame was not linked to the active accumulate frame")
	}
	if !innerFrame.available {
		t.Fatal("valid nested new frame unexpectedly disabled Background access")
	}
	innerKey := key()
	if innerKey == outerKey {
		t.Fatal("nested new frame reused its ancestor Pattern cache identity")
	}

	// Restore in stack order, as renderNodeContent does with deferred closures.
	restoreInner()
	if budget.background != accumulateFrame {
		t.Fatal("leaving nested new scope did not restore the exact accumulate frame")
	}
	if got := key(); got != outerKey {
		t.Fatal("leaving nested new scope did not restore the ancestor cache identity")
	}
	restoreAccumulate()
	if budget.background != outer {
		t.Fatal("leaving accumulate scope did not restore the exact outer frame")
	}
	if got := key(); got != outerKey {
		t.Fatal("outer cache identity changed after all nested scopes were popped")
	}
}

// Source: background_nested_scope_render_error_cleanup_test.go
func TestNestedNewBackgroundScopeRenderErrorRestoresParentAndReleasesChildSurfaces(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg">
		<g id="nested" enable-background="new">
			<rect x="0" y="0" width="-1" height="2" fill="red"/>
		</g>
	</svg>`
	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse nested Background error fixture: %v", err)
	}
	nested := root.children[0]
	ids := map[string]*svgNode{"nested": nested}
	dst := image.NewRGBA(image.Rect(0, 0, 4, 3))
	parentSurface := image.NewRGBA(dst.Bounds())
	parentSurface.SetRGBA(0, 0, color.RGBA{B: 90, A: 255})
	parent := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: parentSurface,
		value: enableBackground{mode: enableBackgroundNew, regionValid: true},
	}
	budget := &temporarySurfaceBudget{
		background: parent,
		filterStack: make(map[string]bool),
	}
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	err = renderNodeWithBackgroundCapture(
		dst, nested, base, identity(), parseGradients(root),
		map[string]*svgPattern{}, ids, make(map[string]bool),
		make(map[string]bool), budget,
	)
	if err == nil || !strings.Contains(err.Error(), "negative rectangle dimensions") {
		t.Fatalf("nested render error = %v, want negative rectangle dimensions", err)
	}
	if budget.background != parent {
		t.Fatal("nested render error did not restore the exact parent Background frame")
	}
	if parent.surface != parentSurface {
		t.Fatal("nested render error replaced or released the parent-owned Background surface")
	}
	// The parent surface is caller-owned and is not budget-reserved here.
	// All allocations made by the failing nested traversal (capture layer,
	// nested Background surface) must have been released.
	if budget.usedPixels != 0 {
		t.Fatalf("nested render error leaked %d temporary pixels", budget.usedPixels)
	}
	if got, want := parentSurface.RGBAAt(0, 0), (color.RGBA{B: 90, A: 255}); got != want {
		t.Fatalf("nested render error mutated parent Background surface: got %#v want %#v", got, want)
	}
}


func TestBackgroundScopeExitInvalidatesPatternTilesBeforeReleasingSurface(t *testing.T) {
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
	}
	restore := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	frame := budget.background
	bounds := image.Rect(0, 0, 4, 4)
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate scope-owned Background surface: %v", err)
	}
	if frame.surface == nil || budget.usedPixels != 16 {
		t.Fatalf("Background surface allocation: surface=%p reserved=%d, want surface and 16 pixels", frame.surface, budget.usedPixels)
	}

	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "scope-owned-pattern",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	tile := pattern.contextualTile(targetBounds, identity())
	if tile == nil {
		t.Fatal("contextual Pattern tile build failed inside Background scope")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 ||
		pattern.lastContextBackground != frame || budget.usedPixels != 32 {
		t.Fatalf("in-scope cache state: cache=%p entries=%d owners=%d background=%p reserved=%d",
			cache, len(cache.entries), len(cache.fastPatterns), pattern.lastContextBackground, budget.usedPixels)
	}

	restore()
	if budget.background != nil {
		t.Fatal("Background scope exit did not restore the root frame")
	}
	if frame.surface != nil || frame.release != nil {
		t.Fatal("Background scope exit retained its owned surface or release closure")
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
		pattern.lastContextBackgroundGeneration != 0 {
		t.Fatal("Background scope exit retained Pattern fast-path references to the ended scope")
	}
	if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 ||
		budget.usedPixels != 0 {
		t.Fatalf("scope exit retained cache resources: entries=%d owners=%d cachePixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}

	// The render cache remains open; its later close must tolerate entries
	// already invalidated and released by the Background scope boundary.
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("final cache close changed released state: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
}


func TestRepeatedBackgroundScopesDoNotAccumulateReleasedPatternEntries(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "repeated-scope-pattern",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	surfaceBounds := image.Rect(0, 0, 4, 4)

	for i := 0; i < 32; i++ {
		restore := budget.pushBackgroundScope(enableBackground{
			mode: enableBackgroundNew, regionValid: true,
		})
		if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
			t.Fatalf("scope %d Background allocation: %v", i, err)
		}
		if pattern.contextualTile(targetBounds, identity()) == nil {
			t.Fatalf("scope %d contextual Pattern tile build failed", i)
		}
		cache := budget.patternContexts
		if cache == nil || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 ||
			cache.pixels != 16 || budget.usedPixels != 32 {
			t.Fatalf("scope %d live state: cache=%p entries=%d owners=%d cachePixels=%d reserved=%d",
				i, cache, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
		}

		restore()
		if len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
			cache.pixels != 0 || budget.usedPixels != 0 {
			t.Fatalf("scope %d retained released cache state: entries=%d owners=%d cachePixels=%d reserved=%d",
				i, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
		}
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackground != nil {
			t.Fatalf("scope %d retained Pattern fast-path references", i)
		}
	}

	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("final close retained resources: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
}


func TestInnerBackgroundScopeExitPreservesOuterPatternCacheEntry(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "nested-scope-cache-preservation",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	surfaceBounds := image.Rect(0, 0, 4, 4)

	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate outer Background surface: %v", err)
	}
	outerTile := pattern.contextualTile(targetBounds, identity())
	if outerTile == nil {
		t.Fatal("outer contextual Pattern tile build failed")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || budget.usedPixels != 32 {
		t.Fatalf("outer cache state: cache=%p entries=%d reserved=%d",
			cache, len(cache.entries), budget.usedPixels)
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate inner Background surface: %v", err)
	}
	innerTile := pattern.contextualTile(targetBounds, identity())
	if innerTile == nil || innerTile == outerTile {
		t.Fatal("inner scope did not build an independent contextual Pattern tile")
	}
	if len(cache.entries) != 2 || cache.pixels != 32 || budget.usedPixels != 64 ||
		pattern.lastContextBackground != inner {
		t.Fatalf("nested cache state: entries=%d cachePixels=%d reserved=%d owner=%p",
			len(cache.entries), cache.pixels, budget.usedPixels, pattern.lastContextBackground)
	}

	restoreInner()
	if budget.background != outer {
		t.Fatal("inner scope exit did not restore the outer Background frame")
	}
	if inner.surface != nil || inner.release != nil {
		t.Fatal("inner scope exit retained its owned Background surface")
	}
	if len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 32 {
		t.Fatalf("inner scope exit damaged outer cache accounting: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	outerEntryFound := false
	for key, entry := range cache.entries {
		if key.background == outer && entry.tile == outerTile {
			outerEntryFound = true
		}
	}
	if !outerEntryFound {
		t.Fatal("inner scope exit removed the outer Background cache entry")
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil {
		t.Fatal("inner scope exit retained the inner Pattern fast-path references")
	}

	// The outer entry must remain reusable even though the Pattern's single
	// fast-path slot was invalidated when the inner scope ended.
	reusedOuterTile := pattern.contextualTile(targetBounds, identity())
	if reusedOuterTile != outerTile {
		t.Fatal("returning to the outer scope did not reuse its still-live cached tile")
	}
	if pattern.lastContextBackground != outer || pattern.lastContextCache != cache ||
		budget.usedPixels != 32 {
		t.Fatalf("outer fast path was not restored without reallocating: background=%p cache=%p reserved=%d",
			pattern.lastContextBackground, pattern.lastContextCache, budget.usedPixels)
	}

	restoreOuter()
	if budget.background != nil || outer.surface != nil || outer.release != nil {
		t.Fatal("outer scope exit did not release and restore its Background state")
	}
	if len(cache.entries) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("final outer cleanup retained resources: entries=%d cachePixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil {
		t.Fatal("final outer scope exit retained Pattern fast-path references")
	}
}


func TestNestedBackgroundScopeExitInvalidatesMultipleRealPatternOwners(t *testing.T) {
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	newPattern := func(id, fill string) *svgPattern {
		return &svgPattern{
			width: 4, height: 4, scaleX: 1, scaleY: 1,
			units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
			transform: identity(), opacity: 1, contextual: true,
			definitionID: id,
			content: []*svgNode{{name: "rect", attrs: map[string]string{
				"width": "1", "height": "1", "fill": fill,
			}}},
			budget: budget,
		}
	}
	outerPattern := newPattern("outer-owner", "red")
	innerPatternA := newPattern("inner-owner-a", "green")
	innerPatternB := newPattern("inner-owner-b", "blue")
	patterns := []*svgPattern{outerPattern, innerPatternA, innerPatternB}
	targetBounds := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	surfaceBounds := image.Rect(0, 0, 4, 4)

	restoreOuter := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	outer := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate outer Background surface: %v", err)
	}
	outerTile := outerPattern.contextualTile(targetBounds, identity())
	if outerTile == nil {
		t.Fatal("build outer Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 ||
		cache.pixels != 16 || budget.usedPixels != 32 {
		t.Fatalf("outer state: cache=%p entries=%d owners=%d cachePixels=%d reserved=%d",
			cache, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}

	restoreInner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	inner := budget.background
	if err := budget.ensureBackgroundSurface(surfaceBounds); err != nil {
		t.Fatalf("allocate inner Background surface: %v", err)
	}
	innerTiles := make([]*image.RGBA, 0, 2)
	for i, pattern := range patterns[1:] {
		tile := pattern.contextualTile(targetBounds, identity())
		if tile == nil || tile == outerTile {
			t.Fatalf("build independent inner Pattern tile %d", i)
		}
		innerTiles = append(innerTiles, tile)
	}
	if len(cache.entries) != 3 || len(cache.fastPatterns) != 3 ||
		cache.pixels != 48 || budget.usedPixels != 80 {
		t.Fatalf("nested state: entries=%d owners=%d cachePixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}

	restoreInner()
	if budget.background != outer || inner.surface != nil || inner.release != nil {
		t.Fatal("inner scope exit did not restore outer frame and release inner surface")
	}
	if len(cache.entries) != 1 || len(cache.fastPatterns) != 1 ||
		cache.pixels != 16 || budget.usedPixels != 32 {
		t.Fatalf("inner exit retained incorrect resources: entries=%d owners=%d cachePixels=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	if outerPattern.lastContextTile != outerTile || !outerPattern.lastContextValid ||
		outerPattern.lastContextCache != cache || outerPattern.lastContextBackground != outer {
		t.Fatal("inner scope exit invalidated the outer Pattern's live fast path")
	}
	for i, pattern := range patterns[1:] {
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackground != nil ||
			pattern.lastContextBackgroundGeneration != 0 {
			t.Fatalf("inner Pattern owner %d retained exited-scope references", i)
		}
		if cache.fastPatterns != nil {
			if _, ok := cache.fastPatterns[pattern]; ok {
				t.Fatalf("inner Pattern owner %d remained registered after scope exit", i)
			}
		}
	}
	for i, tile := range innerTiles {
		if tile == nil {
			t.Fatalf("inner tile %d unexpectedly nil", i)
		}
	}

	if got := outerPattern.contextualTile(targetBounds, identity()); got != outerTile {
		t.Fatal("outer Pattern did not reuse its original tile after inner scope exit")
	}
	if budget.usedPixels != 32 || len(cache.entries) != 1 || len(cache.fastPatterns) != 1 {
		t.Fatalf("outer tile reuse allocated or retained extra resources: entries=%d owners=%d reserved=%d",
			len(cache.entries), len(cache.fastPatterns), budget.usedPixels)
	}

	restoreOuter()
	if budget.background != nil || outer.surface != nil || outer.release != nil ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 ||
		cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("outer scope cleanup leaked resources: background=%p entries=%d owners=%d cachePixels=%d reserved=%d",
			budget.background, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	for i, pattern := range patterns {
		if pattern.lastContextTile != nil || pattern.lastContextValid ||
			pattern.lastContextCache != nil || pattern.lastContextBackground != nil {
			t.Fatalf("Pattern owner %d retained references after final cleanup", i)
		}
	}
	budget.closePatternContextCache()
	if budget.patternContexts != nil || budget.usedPixels != 0 {
		t.Fatalf("idempotent final cache close changed released state: cache=%p reserved=%d",
			budget.patternContexts, budget.usedPixels)
	}
}


func TestAccumulateSnapshotPatternCacheIsIsolatedAndRestored(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	owner.surface.SetRGBA(1, 1, color.RGBA{R: 180, A: 255})

	pattern := &svgPattern{
		width: 4, height: 4, scaleX: 1, scaleY: 1,
		units: "userSpaceOnUse", contentUnits: "objectBoundingBox",
		transform: identity(), opacity: 1, contextual: true,
		definitionID: "accumulate-snapshot-cache-isolation",
		content: []*svgNode{{name: "rect", attrs: map[string]string{
			"width": "1", "height": "1", "fill": "red",
		}}},
		budget: budget,
	}
	target := floatBounds{minX: 0, minY: 0, maxX: 4, maxY: 4, valid: true}
	ownerTile := pattern.contextualTile(target, identity())
	if ownerTile == nil {
		t.Fatal("build owner-scope Pattern tile")
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || budget.usedPixels != 32 {
		t.Fatalf("owner state: cache=%p entries=%d reserved=%d", cache, len(cache.entries), budget.usedPixels)
	}

	restoreSnapshot, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push private accumulate snapshot: %v", err)
	}
	snapshot := budget.background
	if snapshot == owner || snapshot.parent != owner || snapshot.surface == owner.surface {
		t.Fatal("snapshot did not own an independent Background frame and surface")
	}
	if got := snapshot.surface.RGBAAt(1, 1); got != (color.RGBA{R: 180, A: 255}) {
		t.Fatalf("snapshot did not copy owner backdrop: got %#v", got)
	}
	snapshot.surface.SetRGBA(1, 1, color.RGBA{B: 200, A: 255})
	if got := owner.surface.RGBAAt(1, 1); got != (color.RGBA{R: 180, A: 255}) {
		t.Fatalf("mutating private snapshot changed owner backdrop: %#v", got)
	}

	snapshotTile := pattern.contextualTile(target, identity())
	if snapshotTile == nil || snapshotTile == ownerTile {
		t.Fatal("snapshot scope reused the owner's contextual Pattern tile")
	}
	if len(cache.entries) != 2 || cache.pixels != 32 || budget.usedPixels != 64 ||
		pattern.lastContextBackground != snapshot {
		t.Fatalf("snapshot cache state: entries=%d pixels=%d reserved=%d owner=%p",
			len(cache.entries), cache.pixels, budget.usedPixels, pattern.lastContextBackground)
	}

	restoreSnapshot()
	if budget.background != owner || snapshot.surface != nil || snapshot.release != nil {
		t.Fatal("snapshot restore did not return to owner or release snapshot surface")
	}
	if len(cache.entries) != 1 || cache.pixels != 16 || budget.usedPixels != 32 {
		t.Fatalf("snapshot restore damaged owner cache accounting: entries=%d pixels=%d reserved=%d",
			len(cache.entries), cache.pixels, budget.usedPixels)
	}
	for key, entry := range cache.entries {
		if key.background != owner || entry.tile != ownerTile {
			t.Fatal("snapshot restore retained the private tile or removed the owner tile")
		}
	}
	if pattern.lastContextTile != nil || pattern.lastContextValid ||
		pattern.lastContextCache != nil || pattern.lastContextBackground != nil {
		t.Fatal("snapshot restore retained fast-path references to its ended scope")
	}
	if got := pattern.contextualTile(target, identity()); got != ownerTile {
		t.Fatal("owner Pattern tile was not reusable after snapshot restore")
	}
	if budget.usedPixels != 32 || len(cache.entries) != 1 {
		t.Fatalf("owner tile reuse changed accounting: entries=%d reserved=%d", len(cache.entries), budget.usedPixels)
	}

	restoreOwner()
	if budget.background != nil || len(cache.entries) != 0 ||
		len(cache.fastPatterns) != 0 || cache.pixels != 0 || budget.usedPixels != 0 {
		t.Fatalf("owner cleanup leaked resources: background=%p entries=%d owners=%d pixels=%d reserved=%d",
			budget.background, len(cache.entries), len(cache.fastPatterns), cache.pixels, budget.usedPixels)
	}
	budget.closePatternContextCache()
}

// Source: background_nested_snapshot_allocation_failure_pattern_cache_retry_test.go
func TestNestedSnapshotAllocationFailurePreservesOuterPatternCacheForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}
	addPattern := func(id string, frame *backgroundContext) (patternContextKey, *image.RGBA, *svgPattern) {
		t.Helper()
		key := patternContextKey{
			definitionID: id, background: frame,
			backgroundGeneration: frame.generation,
		}
		tile, ok := cache.getOrAllocate(key, bounds, budget)
		if !ok || tile == nil {
			t.Fatalf("allocate Pattern tile %q", id)
		}
		pattern := &svgPattern{
			lastContextTile: tile, lastContextValid: true,
			lastContextCache: cache, lastContextBackground: frame,
			lastContextBackgroundGeneration: frame.generation,
		}
		if cache.fastPatterns == nil {
			cache.fastPatterns = make(map[*svgPattern]struct{})
		}
		cache.fastPatterns[pattern] = struct{}{}
		return key, tile, pattern
	}

	ownerKey, ownerTile, ownerPattern := addPattern("nested-snapshot-owner", owner)
	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer snapshot: %v", err)
	}
	outer := budget.background
	outerKey, outerTile, outerPattern := addPattern("nested-snapshot-outer", outer)
	ownedPixels := budget.usedPixels
	if ownedPixels != 16 || cache.pixels != 8 || len(cache.entries) != 2 {
		t.Fatalf("outer snapshot accounting: reserved=%d cache=%d entries=%d, want 16/8/2",
			ownedPixels, cache.pixels, len(cache.entries))
	}

	// The second snapshot must fail without disturbing the already-live outer
	// snapshot or either frame's Pattern tile and fast-path owner.
	budget.usedPixels = maxTemporarySurfacePixels - 3
	failedReservation := budget.usedPixels
	if _, err := budget.pushBackgroundSnapshot(bounds); err == nil {
		t.Fatal("nested snapshot allocation unexpectedly succeeded beyond the pixel budget")
	}
	if budget.background != outer || outer.surface == nil || outer.release == nil ||
		budget.usedPixels != failedReservation {
		t.Fatal("failed nested snapshot allocation changed the active outer frame or reservation")
	}
	if budget.patternContexts != cache || len(cache.entries) != 2 ||
		cache.entries[ownerKey].tile != ownerTile || cache.entries[outerKey].tile != outerTile ||
		cache.pixels != 8 || len(cache.fastPatterns) != 2 {
		t.Fatal("failed nested snapshot allocation changed existing Pattern cache entries")
	}
	if ownerPattern.lastContextTile != ownerTile || !ownerPattern.lastContextValid ||
		ownerPattern.lastContextCache != cache || ownerPattern.lastContextBackground != owner ||
		outerPattern.lastContextTile != outerTile || !outerPattern.lastContextValid ||
		outerPattern.lastContextCache != cache || outerPattern.lastContextBackground != outer {
		t.Fatal("failed nested snapshot allocation invalidated a live Pattern fast path")
	}

	// Restore the real reservation baseline and retry the nested snapshot.
	budget.usedPixels = ownedPixels
	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("nested snapshot retry: %v", err)
	}
	inner := budget.background
	innerKey, innerTile, _ := addPattern("nested-snapshot-inner", inner)
	if inner == outer || budget.usedPixels != ownedPixels+8 ||
		len(cache.entries) != 3 || cache.entries[innerKey].tile != innerTile {
		t.Fatal("successful nested snapshot retry did not establish an independent cache owner")
	}

	restoreInner()
	if budget.background != outer || len(cache.entries) != 2 ||
		cache.entries[ownerKey].tile != ownerTile || cache.entries[outerKey].tile != outerTile {
		t.Fatal("inner snapshot restore did not preserve owner and outer Pattern cache entries")
	}
	if _, exists := cache.entries[innerKey]; exists || budget.usedPixels != ownedPixels {
		t.Fatal("inner snapshot restore retained its cache tile or surface reservation")
	}
	restoreOuter()
	if budget.background != owner || len(cache.entries) != 1 ||
		cache.entries[ownerKey].tile != ownerTile || budget.usedPixels != 8 {
		t.Fatal("outer snapshot restore did not preserve owner Pattern cache resources")
	}

	budget.closePatternContextCache()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 ||
		ownerPattern.lastContextTile != nil || ownerPattern.lastContextValid ||
		outerPattern.lastContextTile != nil || outerPattern.lastContextValid {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

// Source: background_nested_snapshot_allocation_failure_retry_test.go
func TestNestedBackgroundSnapshotAllocationFailureCanRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	ownerSurface, releaseOwner, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	owner.surface, owner.release = ownerSurface, releaseOwner
	ownerSurface.SetRGBA(0, 0, color.RGBA{R: 180, G: 40, B: 20, A: 192})

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer Background snapshot: %v", err)
	}
	outer := budget.background
	if outer == nil || outer == owner || outer.parent != owner {
		t.Fatal("outer snapshot did not become a child of the owner frame")
	}
	if got := outer.surface.RGBAAt(0, 0); got != (color.RGBA{R: 180, G: 40, B: 20, A: 192}) {
		t.Fatalf("outer snapshot pixel = %#v, want copied owner pixel", got)
	}
	outer.surface.SetRGBA(1, 1, color.RGBA{B: 255, A: 255})

	// Consume every remaining temporary pixel so the nested snapshot fails
	// before it can publish a child frame. The already-published outer
	// snapshot must remain active and unchanged.
	remaining := maxTemporarySurfacePixels - budget.usedPixels
	releasePressure, err := budget.reservePixels(remaining)
	if err != nil {
		t.Fatalf("reserve remaining temporary-pixel budget: %v", err)
	}
	if _, err := budget.pushBackgroundSnapshot(bounds); err == nil {
		t.Fatal("nested snapshot unexpectedly succeeded with an exhausted pixel budget")
	}
	if budget.background != outer {
		t.Fatal("failed nested snapshot changed the active Background frame")
	}
	if got := outer.surface.RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("failed nested snapshot modified outer pixels: %#v", got)
	}
	if budget.usedPixels != maxTemporarySurfacePixels {
		t.Fatalf("reservation after failed nested snapshot = %d, want %d",
			budget.usedPixels, maxTemporarySurfacePixels)
	}

	releasePressure()
	if budget.usedPixels != 8 {
		t.Fatalf("reservation after releasing pressure = %d, want owner+outer 8", budget.usedPixels)
	}

	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("retry nested Background snapshot: %v", err)
	}
	inner := budget.background
	if inner == nil || inner == outer || inner.parent != outer {
		t.Fatal("retried nested snapshot did not become a child of the outer snapshot")
	}
	if got := inner.surface.RGBAAt(0, 0); got != (color.RGBA{R: 180, G: 40, B: 20, A: 192}) {
		t.Fatalf("inner snapshot did not preserve inherited owner pixel: %#v", got)
	}
	if got := inner.surface.RGBAAt(1, 1); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("inner snapshot did not copy current outer snapshot pixel: %#v", got)
	}

	restoreInner()
	if budget.background != outer {
		t.Fatal("inner snapshot restore did not reinstate outer frame")
	}
	restoreOuter()
	if budget.background != owner {
		t.Fatal("outer snapshot restore did not reinstate owner frame")
	}
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("nested snapshot cleanup leaked resources: frame=%p reserved=%d",
			budget.background, budget.usedPixels)
	}
}

// Source: background_nested_snapshot_copy_on_write_test.go
func TestBackgroundSnapshotNestedCopyOnWriteAndRestore(t *testing.T) {
	bounds := image.Rect(2, 3, 4, 5)
	ownerSurface := image.NewRGBA(bounds)
	ownerSurface.SetRGBA(2, 3, color.RGBA{R: 200, A: 128})
	ownerSurface.SetRGBA(3, 4, color.RGBA{G: 160, A: 192})
	ownerPixels := append([]byte(nil), ownerSurface.Pix...)

	owner := &backgroundContext{
		mode: enableBackgroundNew,
		value: enableBackground{mode: enableBackgroundNew, regionValid: true},
		available: true,
		surface: ownerSurface,
	}
	budget := &temporarySurfaceBudget{background: owner}
	base := budget.usedPixels

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer background snapshot: %v", err)
	}
	outer := budget.background
	if outer == owner || outer.surface == owner.surface {
		t.Fatal("outer snapshot must own a distinct surface")
	}
	if got := outer.surface.RGBAAt(2, 3); got != (color.RGBA{R: 200, A: 128}) {
		t.Fatalf("outer snapshot initial pixel = %#v, want copied owner pixel", got)
	}
	outer.surface.SetRGBA(2, 3, color.RGBA{B: 255, A: 255})
	if got := owner.surface.RGBAAt(2, 3); got != (color.RGBA{R: 200, A: 128}) {
		t.Fatalf("outer snapshot mutation leaked into owner: %#v", got)
	}

	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push nested background snapshot: %v", err)
	}
	inner := budget.background
	if inner == outer || inner.surface == outer.surface {
		t.Fatal("nested snapshot must own a distinct surface")
	}
	if got := inner.surface.RGBAAt(2, 3); got != (color.RGBA{B: 255, A: 255}) {
		t.Fatalf("nested snapshot did not copy active outer snapshot: %#v", got)
	}
	inner.surface.SetRGBA(3, 4, color.RGBA{R: 255, A: 255})
	if got := outer.surface.RGBAAt(3, 4); got != (color.RGBA{G: 160, A: 192}) {
		t.Fatalf("nested snapshot mutation leaked into outer snapshot: %#v", got)
	}

	restoreInner()
	if budget.background != outer {
		t.Fatalf("nested snapshot restore selected frame %p, want outer %p", budget.background, outer)
	}
	if got := outer.surface.RGBAAt(3, 4); got != (color.RGBA{G: 160, A: 192}) {
		t.Fatalf("nested snapshot changed outer pixel after restore: %#v", got)
	}
	restoreOuter()
	if budget.background != owner {
		t.Fatalf("outer snapshot restore selected frame %p, want owner %p", budget.background, owner)
	}
	if !equalBytes(owner.surface.Pix, ownerPixels) {
		t.Fatal("nested snapshot lifecycle mutated the original owner surface")
	}
	if budget.usedPixels != base {
		t.Fatalf("temporary pixel budget after nested restores = %d, want %d", budget.usedPixels, base)
	}

	// Restores are one-shot; a duplicate call must not pop a newer scope.
	restoreOuter()
	if budget.background != owner {
		t.Fatalf("duplicate snapshot restore changed active owner to %p", budget.background)
	}
}

func equalBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// Source: background_nested_snapshot_out_of_order_pattern_cache_test.go
func TestNestedSnapshotOutOfOrderRestorePreservesAncestorPatternCacheOwnership(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew, regionValid: true,
	})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner Background surface: %v", err)
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("render did not initialize Pattern context cache")
	}
	addEntry := func(id string, frame *backgroundContext) (patternContextKey, *image.RGBA) {
		t.Helper()
		key := patternContextKey{
			definitionID: id, background: frame,
			backgroundGeneration: frame.generation,
		}
		tile, ok := cache.getOrAllocate(key, bounds, budget)
		if !ok || tile == nil {
			t.Fatalf("allocate Pattern cache tile %q", id)
		}
		return key, tile
	}

	ownerKey, ownerTile := addEntry("nested-snapshot-owner", owner)
	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer Background snapshot: %v", err)
	}
	outer := budget.background
	outerKey, outerTile := addEntry("nested-snapshot-outer", outer)

	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push inner Background snapshot: %v", err)
	}
	inner := budget.background
	innerKey, innerTile := addEntry("nested-snapshot-inner", inner)
	if owner == outer || outer == inner || len(cache.entries) != 3 {
		t.Fatal("nested snapshots did not establish three independent cache owners")
	}
	if budget.usedPixels != 24 || cache.pixels != 12 {
		t.Fatalf("initial resource accounting: reserved=%d cache=%d, want 24/12",
			budget.usedPixels, cache.pixels)
	}

	// The outer restore is deliberately attempted while its inner snapshot
	// remains active. It must leave every frame's Pattern tile reachable.
	restoreOuter()
	if budget.background != inner || len(cache.entries) != 3 ||
		cache.entries[ownerKey].tile != ownerTile ||
		cache.entries[outerKey].tile != outerTile ||
		cache.entries[innerKey].tile != innerTile ||
		budget.usedPixels != 24 || cache.pixels != 12 {
		t.Fatal("out-of-order outer restore changed nested snapshot/cache ownership")
	}

	restoreInner()
	if budget.background != outer || len(cache.entries) != 2 ||
		cache.entries[ownerKey].tile != ownerTile ||
		cache.entries[outerKey].tile != outerTile {
		t.Fatal("inner snapshot exit did not invalidate only the inner Pattern entry")
	}
	if _, exists := cache.entries[innerKey]; exists ||
		budget.usedPixels != 16 || cache.pixels != 8 {
		t.Fatalf("inner snapshot resources remain after restore: entries=%d reserved=%d cache=%d",
			len(cache.entries), budget.usedPixels, cache.pixels)
	}

	// The outer closure must remain retryable after the inner snapshot exits.
	restoreOuter()
	if budget.background != owner || len(cache.entries) != 1 ||
		cache.entries[ownerKey].tile != ownerTile {
		t.Fatal("outer snapshot retry did not restore owner while preserving owner cache")
	}
	if _, exists := cache.entries[outerKey]; exists ||
		budget.usedPixels != 8 || cache.pixels != 4 {
		t.Fatalf("outer snapshot resources remain after restore: entries=%d reserved=%d cache=%d",
			len(cache.entries), budget.usedPixels, cache.pixels)
	}

	cache.close()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 ||
		len(cache.entries) != 0 || len(cache.fastPatterns) != 0 || cache.pixels != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d owners=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), len(cache.fastPatterns), cache.pixels)
	}
}

// Source: background_nested_snapshot_out_of_order_restore_test.go
func TestBackgroundSnapshotOuterRestoreWaitsForNestedSnapshot(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	ownerSurface := image.NewRGBA(bounds)
	ownerSurface.SetRGBA(0, 0, color.RGBA{R: 180, A: 255})
	owner := &backgroundContext{
		mode:      enableBackgroundNew,
		value:     enableBackground{mode: enableBackgroundNew, regionValid: true},
		available: true,
		surface:   ownerSurface,
	}
	budget := &temporarySurfaceBudget{background: owner}

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer snapshot: %v", err)
	}
	outer := budget.background
	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push inner snapshot: %v", err)
	}
	inner := budget.background
	if outer == owner || inner == outer {
		t.Fatal("each nested snapshot must own a distinct context")
	}
	usedWithBoth := budget.usedPixels

	// An outer restore attempted before its child is restored must not
	// detach the active child or release either snapshot's surface.
	restoreOuter()
	if budget.background != inner {
		t.Fatalf("out-of-order outer restore selected %p, want active inner snapshot %p", budget.background, inner)
	}
	if budget.usedPixels != usedWithBoth {
		t.Fatalf("out-of-order outer restore changed pixel accounting: got %d, want %d", budget.usedPixels, usedWithBoth)
	}
	if inner.surface == nil || outer.surface == nil {
		t.Fatal("out-of-order outer restore released a still-active snapshot surface")
	}

	restoreInner()
	if budget.background != outer {
		t.Fatalf("inner restore selected %p, want outer snapshot %p", budget.background, outer)
	}
	if outer.surface == nil {
		t.Fatal("inner restore released the parent snapshot surface")
	}

	// The first restore attempt was deferred; retrying it after the child
	// exits must release the outer snapshot and restore the original owner.
	restoreOuter()
	if budget.background != owner {
		t.Fatalf("outer restore selected %p, want original owner %p", budget.background, owner)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("pixel accounting after nested snapshot cleanup = %d, want 0", budget.usedPixels)
	}
	if outer.surface != nil || inner.surface != nil {
		t.Fatal("completed snapshot restores must release both owned surfaces")
	}
}

// Source: background_nested_snapshot_published_accumulate_failure_retry_test.go
func TestNestedSnapshotAllocationFailurePreservesPublishedAccumulateGenerationForRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	budget := &temporarySurfaceBudget{viewportWidth: 2, viewportHeight: 2}
	restoreOwner := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	owner := budget.background
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate owner surface: %v", err)
	}
	cache := budget.patternContextCacheForRender()
	if cache == nil {
		t.Fatal("Pattern cache was not initialized")
	}
	ownerKey := patternContextKey{definitionID: "owner-generation", background: owner, backgroundGeneration: owner.generation}
	ownerTile, ok := cache.getOrAllocate(ownerKey, bounds, budget)
	if !ok || ownerTile == nil {
		t.Fatal("allocate owner Pattern tile")
	}

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer snapshot: %v", err)
	}
	outer := budget.background
	initialGeneration := outer.generation
	restoreAccumulate := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundAccumulate, regionValid: true})
	layer := image.NewRGBA(bounds)
	layer.SetRGBA(1, 1, color.RGBA{R: 180, G: 70, B: 20, A: 255})
	budget.accumulateBackgroundSurface(layer, 1)
	if outer.generation != initialGeneration+1 {
		t.Fatalf("published generation = %d, want %d", outer.generation, initialGeneration+1)
	}
	publishedGeneration := outer.generation
	if got := outer.surface.RGBAAt(1, 1); got != (color.RGBA{R: 180, G: 70, B: 20, A: 255}) {
		t.Fatalf("published outer pixel = %#v", got)
	}

	publishedKey := patternContextKey{definitionID: "outer-published-generation", background: outer, backgroundGeneration: publishedGeneration}
	publishedTile, ok := cache.getOrAllocate(publishedKey, bounds, budget)
	if !ok || publishedTile == nil {
		t.Fatal("allocate Pattern tile for published generation")
	}
	ownedPixels, cachePixels := budget.usedPixels, cache.pixels
	entryCount := len(cache.entries)
	if ownedPixels != 16 || cachePixels != 8 || entryCount != 2 {
		t.Fatalf("pre-failure accounting = reserved:%d cache:%d entries:%d, want 24/8/2", ownedPixels, cachePixels, entryCount)
	}

	// Exhaust the remaining reservation without changing the actual owned
	// surface/cache state. A nested snapshot must fail atomically.
	budget.usedPixels = maxTemporarySurfacePixels - 3
	failedReservation := budget.usedPixels
	if _, err := budget.pushBackgroundSnapshot(bounds); err == nil {
		t.Fatal("nested snapshot unexpectedly succeeded after budget exhaustion")
	}
	if budget.background != accumulate || outer.generation != publishedGeneration ||
		outer.surface.RGBAAt(1, 1) != (color.RGBA{R: 180, G: 70, B: 20, A: 255}) ||
		budget.usedPixels != failedReservation || len(cache.entries) != entryCount ||
		cache.pixels != cachePixels || cache.entries[ownerKey].tile != ownerTile ||
		cache.entries[publishedKey].tile != publishedTile {
		t.Fatal("failed nested snapshot disturbed published backdrop, generation, or live Pattern cache")
	}

	// Retry from the same active accumulate child after restoring the exact
	// reservation count. The new snapshot must observe the published pixels.
	budget.usedPixels = ownedPixels
	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("retry nested snapshot after budget recovery: %v", err)
	}
	inner := budget.background
	if inner.parent != accumulate || inner.generation != publishedGeneration {
		t.Fatalf("retry snapshot parent/generation = %p/%d, want %p/%d",
			inner.parent, inner.generation, accumulate, publishedGeneration)
	}
	if got := inner.surface.RGBAAt(1, 1); got != (color.RGBA{R: 180, G: 70, B: 20, A: 255}) {
		t.Fatalf("retry snapshot missed published accumulate pixel: %#v", got)
	}
	restoreInner()
	if budget.background != accumulate || budget.usedPixels != ownedPixels {
		t.Fatal("inner restore did not retain published outer frame and reservation")
	}
	restoreAccumulate()
	if budget.background != outer || outer.generation != publishedGeneration {
		t.Fatal("accumulate restore did not reinstate the published outer snapshot")
	}
	restoreOuter()
	if budget.background != owner || owner.surface.RGBAAt(1, 1) != (color.RGBA{}) {
		t.Fatal("private accumulate publication escaped into original owner")
	}
	cache.close()
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 || len(cache.entries) != 0 || cache.pixels != 0 {
		t.Fatalf("final cleanup leaked resources: frame=%p reserved=%d entries=%d cache=%d",
			budget.background, budget.usedPixels, len(cache.entries), cache.pixels)
	}
}

// Source: background_nested_snapshot_transformed_region_isolation_test.go
func TestNestedBackgroundSnapshotsReapplyTransformedExplicitRegion(t *testing.T) {
	bounds := image.Rect(0, 0, 4, 4)
	budget := &temporarySurfaceBudget{viewportWidth: 4, viewportHeight: 4}
	restoreOwner := budget.pushBackgroundScope(enableBackground{
		mode: enableBackgroundNew,
		region: enableBackgroundRegion{x: 0, y: 0, width: 2, height: 1},
		hasRegion: true,
		regionValid: true,
	})
	owner := budget.background
	transform := matrix{a: 0, b: 1, c: -1, d: 0, e: 3, f: 0}
	if err := configureBackgroundRegion(owner, transform, bounds); err != nil {
		t.Fatalf("configure transformed owner region: %v", err)
	}
	ownerSurface, releaseOwner, err := budget.allocate(bounds)
	if err != nil {
		t.Fatalf("allocate owner surface: %v", err)
	}
	owner.surface, owner.release = ownerSurface, releaseOwner
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			ownerSurface.SetRGBA(x, y, color.RGBA{R: 12, G: 34, B: 56, A: 255})
		}
	}

	restoreOuter, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push outer snapshot: %v", err)
	}
	outer := budget.background
	if outer.regionTransform != transform || outer.regionInverse != owner.regionInverse ||
		outer.regionDeviceBounds != owner.regionDeviceBounds {
		t.Fatal("outer snapshot did not retain transformed region metadata")
	}

	// Simulate an internal producer accidentally writing outside the region
	// after the first snapshot. A second snapshot must independently enforce
	// the inherited region instead of trusting its parent's pixel contents.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if !backgroundPixelInRegion(outer, x, y) {
				outer.surface.SetRGBA(x, y, color.RGBA{R: 255, G: 0, B: 0, A: 255})
			}
		}
	}

	restoreInner, err := budget.pushBackgroundSnapshot(bounds)
	if err != nil {
		t.Fatalf("push inner snapshot: %v", err)
	}
	inner := budget.background
	if inner.regionTransform != transform || inner.regionInverse != owner.regionInverse ||
		inner.regionDeviceBounds != owner.regionDeviceBounds {
		t.Fatal("inner snapshot did not retain transformed region metadata")
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			got := inner.surface.RGBAAt(x, y)
			inside := x == 2 && (y == 0 || y == 1)
			if inside {
				if got != (color.RGBA{R: 12, G: 34, B: 56, A: 255}) {
					t.Errorf("inner snapshot pixel inside transformed region (%d,%d) = %#v, want owner pixel", x, y, got)
				}
			} else if got != (color.RGBA{}) {
				t.Errorf("nested snapshot leaked pixel outside transformed region (%d,%d): %#v", x, y, got)
			}
		}
	}

	restoreInner()
	if budget.background != outer {
		t.Fatal("inner restore did not reinstate outer snapshot")
	}
	restoreOuter()
	if budget.background != owner {
		t.Fatal("outer restore did not reinstate owner frame")
	}
	restoreOwner()
	if budget.background != nil || budget.usedPixels != 0 {
		t.Fatalf("nested snapshot cleanup leaked resources: frame=%p reserved=%d", budget.background, budget.usedPixels)
	}
}

// Source: background_nested_svg_ancestor_dual_inputs_snapshot_test.go
func TestNestedSVGFilterRefreshesAncestorBackgroundAlphaAndImage(t *testing.T) {
	render := func(t *testing.T, innerFilter bool) *image.RGBA {
		t.Helper()
		filterDefinition := ""
		filterReference := ""
		if innerFilter {
			filterDefinition = `<filter id="inner-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			filterReference = `filter="url(#inner-alpha)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + filterDefinition + `
			<filter id="ancestor-dual-inputs">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime" opacity="0.5"/>
				<rect x="0" y="0" width="2" height="2" fill="blue" opacity="0.5" ` + filterReference + `/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="yellow"
				filter="url(#ancestor-dual-inputs)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG ancestor dual-input fixture (innerFilter=%t): %v", innerFilter, err)
		}
		return dst
	}

	withInnerFilter := render(t, true)
	withoutInnerFilter := render(t, false)

	// The nested Filter changes the nested SVG's completed contribution.
	// The ancestor's later Filter consumes that published result through
	// both BackgroundAlpha and BackgroundImage. Its output must therefore
	// differ from the control, while pixels beyond the nested viewport must
	// continue to observe only the original half-alpha red backdrop.
	changedPixels := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withInnerFilter.RGBAAt(x, y).A
			plain := withoutInnerFilter.RGBAAt(x, y).A
			if got == plain {
				t.Errorf("pixel (%d,%d) ancestor alpha with and without nested Filter is unchanged at %d", x, y, got)
			} else {
				changedPixels++
			}
		}
		for x := 2; x < 4; x++ {
			got := withInnerFilter.RGBAAt(x, y).A
			plain := withoutInnerFilter.RGBAAt(x, y).A
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested viewport changed with inner Filter: %d vs %d", x, y, got, plain)
			}
			if got < 191 || got > 193 {
				t.Errorf("pixel (%d,%d) outside nested viewport alpha = %d, want approximately 192", x, y, got)
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("nested SVG Filter did not affect any ancestor dual-input pixels")
	}
}

// Source: background_nested_svg_filter_test.go
func TestNestedSVGViewportFilterBackgroundAlphaRemainsScoped(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
	<defs>
		<filter id="mask-by-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<svg x="0" y="0" width="2" height="2" overflow="hidden" enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="lime" opacity="0.5"/>
			<rect x="0" y="0" width="4" height="2" fill="red" filter="url(#mask-by-background-alpha)"/>
		</svg>
		<rect x="0" y="0" width="4" height="2" fill="red" filter="url(#mask-by-background-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested SVG BackgroundAlpha fixture: %v", err)
	}

	// Inside the nested viewport, the inner filter composites a half-alpha
	// red contribution over a half-alpha lime backdrop (alpha ~= 192).
	// The ancestor then consumes that completed nested contribution through
	// BackgroundAlpha once more, producing alpha ~= 239.
	if got := dst.RGBAAt(0, 0).A; got < 238 || got > 240 {
		t.Fatalf("pixel inside nested SVG viewport alpha = %d, want approximately 239", got)
	}
	// The nested SVG viewport clips both its visible contribution and the
	// backdrop published to the ancestor.
	if got := dst.RGBAAt(3, 0).A; got != 0 {
		t.Fatalf("pixel outside nested SVG viewport alpha = %d, want 0", got)
	}
}

// Source: background_nested_svg_mask_background_alpha_filter_test.go
func TestNestedSVGMaskFilterReadsBackgroundWithoutLeakingMaskSurface(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter := ""
		maskFilterRef := ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-background-alpha)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + maskFilter + `
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white" ` + maskFilterRef + `/>
			</mask>
			<filter id="ancestor-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime"
					mask="url(#nested-mask)"/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#ancestor-background-alpha)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG Mask BackgroundAlpha fixture (filterMaskContent=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withMaskFilter := render(t, true)
	withoutMaskFilter := render(t, false)

	// The Mask's own Filter reads the active BackgroundAlpha while rendering
	// its offscreen content. Its intermediate white mask must not be
	// published as a painted sibling or replace the ancestor backdrop.
	// The changed mask coverage should affect only the nested SVG viewport;
	// outside that viewport the ancestor still sees the original backdrop.
	changedPixels := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withMaskFilter.RGBAAt(x, y)
			plain := withoutMaskFilter.RGBAAt(x, y)
			if got == plain {
				t.Errorf("pixel (%d,%d) with/without Mask-content BackgroundAlpha Filter is unchanged: %#v", x, y, got)
			} else {
				changedPixels++
			}
		}
		for x := 2; x < 4; x++ {
			got := withMaskFilter.RGBAAt(x, y)
			plain := withoutMaskFilter.RGBAAt(x, y)
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested viewport changed: with Mask Filter %#v, without %#v", x, y, got, plain)
			}
			if got.A < 191 || got.A > 193 {
				t.Errorf("pixel (%d,%d) outside nested viewport alpha = %d, want approximately 192 from original backdrop", x, y, got.A)
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("Mask-content Filter did not affect the nested SVG contribution")
	}
}

// Source: background_nested_svg_mask_background_image_filter_test.go
func TestNestedSVGMaskFilterReadsBackgroundImageWithoutLeakingMaskSurface(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter := ""
		maskFilterRef := ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-background-image">
				<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-background-image)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + maskFilter + `
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white" ` + maskFilterRef + `/>
			</mask>
			<filter id="ancestor-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime"
					mask="url(#nested-mask)"/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#ancestor-background-alpha)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG Mask BackgroundImage fixture (filterMaskContent=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withMaskFilter := render(t, true)
	withoutMaskFilter := render(t, false)

	// BackgroundImage is consumed only while painting the Mask's offscreen
	// content. Its intermediate surface must not become a sibling in the
	// ancestor's backdrop; only the masked nested SVG contribution is
	// published inside the nested viewport.
	changedPixels := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got, plain := withMaskFilter.RGBAAt(x, y), withoutMaskFilter.RGBAAt(x, y); got != plain {
				changedPixels++
			} else {
				t.Errorf("pixel (%d,%d) with/without Mask-content BackgroundImage Filter is unchanged: %#v", x, y, got)
			}
		}
		for x := 2; x < 4; x++ {
			got, plain := withMaskFilter.RGBAAt(x, y), withoutMaskFilter.RGBAAt(x, y)
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested viewport changed: with Mask Filter %#v, without %#v", x, y, got, plain)
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("Mask-content BackgroundImage Filter did not affect the nested SVG contribution")
	}
}

// Source: background_nested_svg_mask_clip_background_filter_test.go
func TestNestedSVGMaskBackgroundFilterContributionRespectsClipPath(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter := ""
		maskFilterRef := ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"
					result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + maskFilter + `
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white" ` + maskFilterRef + `/>
			</mask>
			<clipPath id="nested-clip" clipPathUnits="userSpaceOnUse">
				<rect x="0" y="0" width="1" height="2"/>
			</clipPath>
			<filter id="ancestor-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime"
					mask="url(#nested-mask)" clip-path="url(#nested-clip)"/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#ancestor-background)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG Mask/ClipPath background fixture (filterMaskContent=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withMaskFilter := render(t, true)
	withoutMaskFilter := render(t, false)
	changedInsideClip := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := withMaskFilter.RGBAAt(x, y)
			plain := withoutMaskFilter.RGBAAt(x, y)
			switch {
			case x == 0:
				if got == plain {
					t.Errorf("pixel inside nested ClipPath (%d,%d) did not reflect Mask-content Background Filter: %#v", x, y, got)
				} else {
					changedInsideClip++
				}
			default:
				if got != plain {
					t.Errorf("Mask-content Filter escaped nested ClipPath at (%d,%d): with=%#v without=%#v", x, y, got, plain)
				}
			}
			if x >= 2 && (got.A < 191 || got.A > 193) {
				t.Errorf("pixel outside nested viewport (%d,%d) alpha=%d, want original ancestor backdrop alpha about 192", x, y, got.A)
			}
		}
	}
	if changedInsideClip == 0 {
		t.Fatal("Mask-content Background Filter did not affect any pixel inside the nested ClipPath")
	}
}

// Source: background_nested_svg_mask_combined_background_inputs_filter_test.go
func TestNestedSVGMaskFilterReadsCombinedBackgroundInputsWithoutLeakingMaskSurface(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter := ""
		maskFilterRef := ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-combined-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"
					result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-combined-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + maskFilter + `
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white" ` + maskFilterRef + `/>
			</mask>
			<filter id="ancestor-background-alpha">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime"
					mask="url(#nested-mask)"/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#ancestor-background-alpha)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG Mask combined BackgroundAlpha/BackgroundImage fixture (filterMaskContent=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withMaskFilter := render(t, true)
	withoutMaskFilter := render(t, false)

	// The Mask content Filter reads both background channels from its active
	// nested scope. Its offscreen result must not be published as an ancestor
	// sibling: only the final masked nested-SVG contribution may reach the
	// ancestor backdrop. The later ancestor Filter must therefore behave
	// identically outside the nested viewport.
	changedPixels := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			got := withMaskFilter.RGBAAt(x, y)
			plain := withoutMaskFilter.RGBAAt(x, y)
			if got == plain {
				t.Errorf("pixel (%d,%d) with/without combined Mask-content Background Filter is unchanged: %#v", x, y, got)
			} else {
				changedPixels++
			}
		}
		for x := 2; x < 4; x++ {
			got := withMaskFilter.RGBAAt(x, y)
			plain := withoutMaskFilter.RGBAAt(x, y)
			if got != plain {
				t.Errorf("pixel (%d,%d) outside nested viewport changed: with combined Mask Filter %#v, without %#v", x, y, got, plain)
			}
			if got.A < 191 || got.A > 193 {
				t.Errorf("pixel (%d,%d) outside nested viewport alpha = %d, want approximately 192 from original ancestor backdrop", x, y, got.A)
			}
		}
	}
	if changedPixels == 0 {
		t.Fatal("combined BackgroundAlpha/BackgroundImage Mask-content Filter did not affect nested SVG contribution")
	}
}

// Source: background_nested_svg_mask_content_clip_background_filter_test.go
func TestNestedSVGMaskContentClipPathConstrainsCombinedBackgroundFilter(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter := ""
		maskFilterRef := ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-content-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"
					result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-content-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + maskFilter + `
			<clipPath id="mask-content-clip" clipPathUnits="userSpaceOnUse">
				<rect x="1" y="0" width="1" height="2"/>
			</clipPath>
			<mask id="nested-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white"
					clip-path="url(#mask-content-clip)" ` + maskFilterRef + `/>
			</mask>
			<filter id="ancestor-background">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime"
					mask="url(#nested-mask)"/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#ancestor-background)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG Mask-content ClipPath/background fixture (filterMaskContent=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withMaskFilter := render(t, true)
	withoutMaskFilter := render(t, false)
	changedInsideClip := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := withMaskFilter.RGBAAt(x, y)
			plain := withoutMaskFilter.RGBAAt(x, y)
			if x == 1 {
				if got == plain {
					t.Errorf("pixel inside Mask-content ClipPath (%d,%d) did not reflect combined Background Filter: %#v", x, y, got)
				} else {
					changedInsideClip++
				}
			} else if got != plain {
				t.Errorf("Mask-content Background Filter escaped its ClipPath at (%d,%d): with=%#v without=%#v", x, y, got, plain)
			}
			if x >= 2 && (got.A < 191 || got.A > 193) {
				t.Errorf("pixel outside nested viewport (%d,%d) alpha=%d, want original ancestor backdrop alpha about 192", x, y, got.A)
			}
		}
	}
	if changedInsideClip == 0 {
		t.Fatal("combined BackgroundAlpha/BackgroundImage Mask-content Filter did not affect the clipped mask-content pixel")
	}
}

// Source: background_nested_svg_mask_dual_background_inputs_isolation_test.go
func TestNestedSVGMaskFilterConsumesBothBackgroundInputsWithoutPublishingMaskSurface(t *testing.T) {
	render := func(t *testing.T, filterMaskContent bool) *image.RGBA {
		t.Helper()
		maskFilter := ""
		maskFilterRef := ""
		if filterMaskContent {
			maskFilter = `<filter id="mask-dual-background-inputs">
				<feComposite in="SourceGraphic" in2="BackgroundImage" operator="in" result="image-masked"/>
				<feComposite in="image-masked" in2="BackgroundAlpha" operator="in"/>
			</filter>`
			maskFilterRef = `filter="url(#mask-dual-background-inputs)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				` + maskFilter + `
				<mask id="nested-dual-input-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
					x="0" y="0" width="2" height="2">
					<rect width="2" height="2" fill="white" ` + maskFilterRef + `/>
				</mask>
				<filter id="ancestor-background-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
			</defs>
			<g enable-background="new">
				<rect width="4" height="2" fill="red" opacity="0.5"/>
				<svg width="2" height="2" overflow="hidden" enable-background="new">
					<rect width="2" height="2" fill="lime" mask="url(#nested-dual-input-mask)"/>
				</svg>
				<rect width="4" height="2" fill="blue" filter="url(#ancestor-background-alpha)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG Mask dual-background Filter (enabled=%t): %v", filterMaskContent, err)
		}
		return dst
	}

	withFilter := render(t, true)
	withoutFilter := render(t, false)
	changedInside := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if got, plain := withFilter.RGBAAt(x, y), withoutFilter.RGBAAt(x, y); got != plain {
				changedInside++
			}
		}
		for x := 2; x < 4; x++ {
			if got, plain := withFilter.RGBAAt(x, y), withoutFilter.RGBAAt(x, y); got != plain {
				t.Errorf("pixel outside nested Mask viewport (%d,%d) changed: with=%#v without=%#v", x, y, got, plain)
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("Mask-content Filter consuming both BackgroundImage and BackgroundAlpha did not affect the nested contribution")
	}
}

// Source: background_nested_svg_mask_snapshot_isolation_test.go
func TestNestedSVGMaskDoesNotLeakIntoAncestorBackgroundSnapshot(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
	<defs>
		<mask id="left-half" mask-type="alpha" maskUnits="userSpaceOnUse"
			x="0" y="0" width="2" height="2">
			<rect x="0" y="0" width="1" height="2" fill="white"/>
		</mask>
		<filter id="ancestor-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<g enable-background="new">
		<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.5"/>
		<svg x="0" y="0" width="2" height="2" overflow="hidden"
			enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="lime"
				mask="url(#left-half)"/>
		</svg>
		<rect x="0" y="0" width="2" height="2" fill="blue"
			filter="url(#ancestor-background-alpha)"/>
	</g>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 2, 2))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested SVG Mask/background snapshot isolation fixture: %v", err)
	}

	// The nested SVG contributes opaque lime only in the left column. Its
	// Mask's white geometry and its private enable-background surface must
	// not leak into the ancestor's published backdrop. The ancestor Filter
	// therefore sees alpha 255 on the left and only the original alpha 128
	// red sibling on the right.
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{B: 255, A: 255}); got != want {
		t.Errorf("ancestor-filtered pixel under visible nested Mask = %#v, want %#v", got, want)
	}
	if got, want := dst.RGBAAt(1, 0), (color.RGBA{R: 85, B: 170, A: 192}); got != want {
		t.Errorf("ancestor-filtered pixel outside nested Mask = %#v, want %#v", got, want)
	}
}

// Source: background_nested_svg_nested_masks_dual_background_isolation_test.go
func TestNestedSVGNestedMasksKeepCombinedBackgroundFiltersInsideViewport(t *testing.T) {
	render := func(t *testing.T, filterNestedMaskContents bool) *image.RGBA {
		t.Helper()
		innerFilter, outerFilter := "", ""
		innerFilterRef, outerFilterRef := "", ""
		if filterNestedMaskContents {
			innerFilter = `<filter id="inner-mask-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"
					result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
			</filter>`
			outerFilter = `<filter id="outer-mask-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"
					result="alpha-gated"/>
				<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
			</filter>`
			innerFilterRef = `filter="url(#inner-mask-background)"`
			outerFilterRef = `filter="url(#outer-mask-background)"`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
		<defs>
			` + innerFilter + outerFilter + `
			<mask id="inner-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white" ` + innerFilterRef + `/>
			</mask>
			<mask id="outer-mask" mask-type="alpha" maskUnits="userSpaceOnUse"
				x="0" y="0" width="2" height="2">
				<rect x="0" y="0" width="2" height="2" fill="white"
					mask="url(#inner-mask)" ` + outerFilterRef + `/>
			</mask>
			<filter id="ancestor-background">
				<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<g enable-background="new">
			<rect x="0" y="0" width="4" height="2" fill="red" opacity="0.5"/>
			<svg x="0" y="0" width="2" height="2" overflow="hidden"
				enable-background="new">
				<rect x="0" y="0" width="2" height="2" fill="lime"
					mask="url(#outer-mask)"/>
			</svg>
			<rect x="0" y="0" width="4" height="2" fill="blue"
				filter="url(#ancestor-background)"/>
		</g>
		</svg>`

		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested SVG with nested Mask-content Background Filters (enabled=%t): %v", filterNestedMaskContents, err)
		}
		return dst
	}

	withNestedFilters := render(t, true)
	withoutNestedFilters := render(t, false)
	changedInside := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got := withNestedFilters.RGBAAt(x, y)
			plain := withoutNestedFilters.RGBAAt(x, y)
			if x < 2 {
				if got != plain {
					changedInside++
				}
			} else {
				if got != plain {
					t.Errorf("nested Mask-content Background Filters leaked outside nested SVG at (%d,%d): with=%#v without=%#v", x, y, got, plain)
				}
				if got.A < 191 || got.A > 193 {
					t.Errorf("ancestor backdrop outside nested SVG at (%d,%d) alpha=%d, want approximately 192", x, y, got.A)
				}
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("nested Mask-content BackgroundAlpha/BackgroundImage Filters did not affect the nested SVG contribution")
	}
}

// Source: background_nested_svg_pattern_outer_scope_snapshot_test.go
// A contextual Pattern sampled after a nested new viewport exits must see
// the completed contribution published to the ancestor Background frame.
// The same Pattern definition and target geometry are used in both renders;
// only the nested viewport's contribution changes.
func TestPatternAfterNestedViewportExitUsesRestoredOuterBackgroundSnapshot(t *testing.T) {
	render := func(t *testing.T, nestedColor string) *image.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="read-outer-background">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
					<feBlend in="alpha-gated" in2="BackgroundImage" mode="multiply"/>
				</filter>
				<pattern id="outer-context-pattern" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" width="1" height="1">
					<rect x="0" y="0" width="1" height="1" fill="white"
						filter="url(#read-outer-background)"/>
				</pattern>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="gray" opacity="0.5"/>
				<svg x="0" y="0" width="2" height="2" overflow="hidden"
					enable-background="new">
					<rect x="0" y="0" width="2" height="2" fill="` + nestedColor + `" opacity="0.75"/>
				</svg>
				<rect x="0" y="0" width="4" height="2" fill="url(#outer-context-pattern)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render outer-scope Pattern after nested viewport (%s): %v", nestedColor, err)
		}
		return dst
	}

	redNested := render(t, "red")
	blueNested := render(t, "blue")

	changedInside := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			if redNested.RGBAAt(x, y) != blueNested.RGBAAt(x, y) {
				changedInside++
			}
		}
		for x := 2; x < 4; x++ {
			if got, want := redNested.RGBAAt(x, y), blueNested.RGBAAt(x, y); got != want {
				t.Errorf("pixel (%d,%d) outside nested viewport changed with its backdrop color: red=%#v blue=%#v", x, y, got, want)
			}
		}
	}
	if changedInside == 0 {
		t.Fatal("outer-scope Pattern Filter did not observe the nested viewport's completed BackgroundImage contribution")
	}
}

 
// Reversing non-overlapping nested viewport traversal must not change the
// outer Pattern's contextual result. Each viewport publishes a different
// contribution, but the final outer snapshot is determined by the completed
// backdrop rather than by a stale per-sibling Pattern cache entry.
func TestOuterPatternSnapshotIsStableAcrossNestedViewportSiblingOrder(t *testing.T) {
	render := func(t *testing.T, reverse bool) *image.RGBA {
		t.Helper()
		left := `<svg x="0" y="0" width="2" height="2" overflow="hidden" enable-background="new">
			<rect x="0" y="0" width="2" height="2" fill="red" opacity="0.65"/>
		</svg>`
		right := `<svg x="2" y="0" width="2" height="2" overflow="hidden" enable-background="new">
			<rect x="2" y="0" width="2" height="2" fill="blue" opacity="0.8"/>
		</svg>`
		if reverse {
			left, right = right, left
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="read-sibling-backdrop">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
					<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
				</filter>
				<pattern id="sibling-order-pattern" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" width="1" height="1">
					<rect x="0" y="0" width="1" height="1" fill="white"
						filter="url(#read-sibling-backdrop)"/>
				</pattern>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="gray" opacity="0.4"/>
				` + left + right + `
				<rect x="0" y="0" width="4" height="2" fill="url(#sibling-order-pattern)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested viewport sibling order (reverse=%t): %v", reverse, err)
		}
		return dst
	}

	forward := render(t, false)
	reversed := render(t, true)
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			got, want := forward.RGBAAt(x, y), reversed.RGBAAt(x, y)
			if got != want {
				t.Errorf("pixel (%d,%d) depends on nested viewport sibling order: forward=%#v reversed=%#v", x, y, got, want)
			}
			if got.A == 0 {
				t.Errorf("outer Pattern output at (%d,%d) is unexpectedly transparent", x, y)
			}
		}
	}
}


// Paint the same Pattern target before and after a nested viewport publishes
// its contribution. The target bounds and transform are identical, so the
// only cache-key input expected to change is the ancestor Background generation.
func TestOuterPatternRebuildsContextTileAfterNestedViewportContribution(t *testing.T) {
	render := func(t *testing.T, nestedColor string) *image.RGBA {
		t.Helper()
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="2">
			<defs>
				<filter id="read-changing-outer-background">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in" result="alpha-gated"/>
					<feBlend in="alpha-gated" in2="BackgroundImage" mode="screen"/>
				</filter>
				<pattern id="changing-outer-pattern" patternUnits="userSpaceOnUse"
					patternContentUnits="objectBoundingBox" width="1" height="1">
					<rect x="0" y="0" width="1" height="1" fill="white"
						filter="url(#read-changing-outer-background)"/>
				</pattern>
			</defs>
			<g enable-background="new">
				<rect x="0" y="0" width="4" height="2" fill="gray" opacity="0.25"/>
				<rect x="0" y="0" width="4" height="2" fill="url(#changing-outer-pattern)"/>
				<svg x="0" y="0" width="4" height="2" overflow="hidden"
					enable-background="new">
					<rect x="0" y="0" width="4" height="2" fill="` + nestedColor + `" opacity="0.6"/>
				</svg>
				<rect x="0" y="0" width="4" height="2" fill="url(#changing-outer-pattern)"/>
			</g>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render repeated outer Pattern samples around nested contribution (%s): %v", nestedColor, err)
		}
		return dst
	}

	redNested := render(t, "red")
	blueNested := render(t, "blue")
	changed := 0
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			if redNested.RGBAAt(x, y) != blueNested.RGBAAt(x, y) {
				changed++
			}
		}
	}
	if changed == 0 {
		t.Fatal("second same-geometry Pattern sample did not observe the nested viewport's updated ancestor Background snapshot")
	}
}

// Source: background_nested_viewport_dual_background_pattern_cache_budget_failure_retry_test.go
func TestNestedViewportDualBackgroundFilterBudgetFailurePreservesContextualPatternCache(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<pattern id="context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect x="0" y="0" width="0.5" height="1" fill="red" opacity="0.5"/>
			</pattern>
			<pattern id="second-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="2" height="2">
				<rect x="0" y="0" width="1" height="0.5" fill="blue" opacity="0.5"/>
			</pattern>
			<filter id="nested-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="4" height="4">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="with-backdrop"/>
				<feComposite in="with-backdrop" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<rect id="pattern-backdrop" x="0" y="0" width="4" height="4"
			fill="url(#context-pattern)"/>
		<svg id="nested-target" x="0" y="0" width="4" height="4"
			transform="translate(1 0) rotate(90 2 2)" overflow="hidden" enable-background="new"
			filter="url(#nested-filter)">
			<rect x="0" y="0" width="2" height="4" fill="url(#context-pattern)"/>
			<rect x="2" y="0" width="2" height="4" fill="url(#second-context-pattern)"/>
		</svg>
	</svg>`

	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse transformed nested Pattern/Filter fixture: %v", err)
	}
	ids := make(map[string]*svgNode)
	var collectIDs func(*svgNode)
	collectIDs = func(n *svgNode) {
		if id := n.attrs["id"]; id != "" {
			ids[id] = n
		}
		for _, child := range n.children {
			collectIDs(child)
		}
	}
	collectIDs(root)

	bounds := image.Rect(0, 0, 4, 4)
	gradients := parseGradients(root)
	budget := &temporarySurfaceBudget{
		viewportWidth: 4, viewportHeight: 4,
		filterStack: make(map[string]bool),
	}
	patterns, releasePatterns := buildPatterns(root, gradients, ids, budget)
	defer releasePatterns()
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	backdrop := image.NewRGBA(bounds)
	useStack, clipStack := make(map[string]bool), make(map[string]bool)
	if err := renderNode(backdrop, ids["pattern-backdrop"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("render contextual Pattern backdrop: %v", err)
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels == 0 {
		t.Fatalf("contextual Pattern cache not populated: cache=%v", cache)
	}
	var cacheKey patternContextKey
	var cacheTile *image.RGBA
	for key, entry := range cache.entries {
		cacheKey, cacheTile = key, entry.tile
	}
	if cacheTile == nil {
		t.Fatal("contextual Pattern cache entry has no tile")
	}
	cacheTilePixels := append([]byte(nil), cacheTile.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	budget.background = background
	backdropPixels := append([]byte(nil), backdrop.Pix...)

	// Keep the completed Pattern tile reserved, allow SourceGraphic, the
	// nested enable-background:new backdrop surface, and the materialized
	// BackgroundAlpha view, then reject the Filter primitive output.
	// BackgroundImage borrows the immutable scope surface without allocation.
	// The nested SourceGraphic now samples two distinct contextual Pattern
	// definitions. Both completed tiles remain cached when the later Filter
	// primitive allocation is rejected.
	patternTilePixels := int64(2 * 8 * 8)
	baseline := maxTemporarySurfacePixels - 3*int64(bounds.Dx()*bounds.Dy()) - patternTilePixels
	releasePressure, err := budget.reservePixels(baseline - budget.usedPixels)
	if err != nil {
		t.Fatalf("reserve deterministic Filter allocation pressure: %v", err)
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	render := func() error {
		return renderNode(dst, ids["nested-target"], base, identity(),
			gradients, patterns, ids, useStack, clipStack, budget)
	}

	nestedCacheTiles := make(map[patternContextKey]*image.RGBA)
	nestedCachePixels := make(map[patternContextKey][]byte)
	for attempt := 1; attempt <= 3; attempt++ {
		err = render()
		if !errors.Is(err, ErrTemporaryPixelLimit) {
			t.Fatalf("nested dual-background Filter failure %d = %v, want ErrTemporaryPixelLimit", attempt, err)
		}
		if !bytes.Equal(dst.Pix, before) {
			t.Fatalf("failed attempt %d partially changed destination", attempt)
		}
		if budget.usedPixels != baseline+patternTilePixels {
			t.Fatalf("failed attempt %d budget = %d, want baseline plus retained nested Pattern tile %d", attempt, budget.usedPixels, baseline+patternTilePixels)
		}
		if budget.patternContexts != cache || len(cache.entries) != 3 ||
			cache.entries[cacheKey].tile != cacheTile {
			t.Fatalf("failed attempt %d discarded or replaced contextual Pattern cache tiles: entries=%d", attempt, len(cache.entries))
		}
		for key, entry := range cache.entries {
			if key == cacheKey {
				continue
			}
			if entry.tile == nil {
				t.Fatalf("failed attempt %d retained a nil nested Pattern tile", attempt)
			}
			if previous := nestedCacheTiles[key]; previous != nil && previous != entry.tile {
				t.Fatalf("failed attempt %d rebuilt nested Pattern cache entry %q", attempt, key.definitionID)
			}
			nestedCacheTiles[key] = entry.tile
			if nestedCachePixels[key] == nil {
				nestedCachePixels[key] = append([]byte(nil), entry.tile.Pix...)
			}
		}
		if len(nestedCacheTiles) != 2 {
			t.Fatalf("failed attempt %d cached %d nested Pattern tiles, want two", attempt, len(nestedCacheTiles))
		}
		if !bytes.Equal(cacheTile.Pix, cacheTilePixels) {
			t.Fatalf("failed attempt %d mutated the outer contextual Pattern tile", attempt)
		}
		for key, tile := range nestedCacheTiles {
			if !bytes.Equal(tile.Pix, nestedCachePixels[key]) {
				t.Fatalf("failed attempt %d mutated nested contextual Pattern tile %q", attempt, key.definitionID)
			}
		}
		if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
			t.Fatalf("failed attempt %d changed caller Background context or backdrop", attempt)
		}
		if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("failed attempt %d leaked scopes: filter=%v mask=%v use=%v clip=%v",
				attempt, budget.filterStack, budget.maskStack, useStack, clipStack)
		}
	}

	releasePressure()
	if budget.usedPixels != cache.pixels {
		t.Fatalf("budget after pressure release = %d, want cache reservation %d", budget.usedPixels, cache.pixels)
	}
	if err := render(); err != nil {
		t.Fatalf("nested dual-background Filter retry after budget recovery: %v", err)
	}
	if budget.patternContexts != cache || len(cache.entries) != 3 ||
		cache.entries[cacheKey].tile != cacheTile || len(nestedCacheTiles) != 2 {
		t.Fatal("successful retry replaced or discarded the completed contextual Pattern tiles")
	}
	if !bytes.Equal(cacheTile.Pix, cacheTilePixels) {
		t.Fatal("successful retry mutated the outer contextual Pattern tile")
	}
	for key, tile := range nestedCacheTiles {
		if cache.entries[key].tile != tile || !bytes.Equal(tile.Pix, nestedCachePixels[key]) {
			t.Fatalf("successful retry replaced or mutated nested contextual Pattern tile %q", key.definitionID)
		}
	}
	if budget.usedPixels != cache.pixels {
		t.Fatalf("budget after successful retry = %d, want retained cache pixels %d", budget.usedPixels, cache.pixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("successful retry changed caller Background context or backdrop")
	}
	if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("successful retry leaked scopes: filter=%v mask=%v use=%v clip=%v",
			budget.filterStack, budget.maskStack, useStack, clipStack)
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful retry did not publish nested viewport dual-background output")
	}
	budget.closePatternContextCache()
	if budget.usedPixels != 0 || budget.patternContexts != nil ||
		len(cache.entries) != 0 {
		t.Fatalf("closing render cache leaked resources: budget=%d cache=%v entries=%d",
			budget.usedPixels, budget.patternContexts, len(cache.entries))
	}
}

// Source: background_nested_viewport_filter_scope_cleanup_budget_failure_retry_test.go
func TestNestedViewportFilterAllocationFailureInvalidatesInnerPatternsAndPreservesAncestor(t *testing.T) {
	const svg = `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8">
		<defs>
			<pattern id="ancestor-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="0.125" height="0.125">
				<rect x="0" y="0" width="1" height="1" fill="green" opacity="0.5"/>
			</pattern>
			<pattern id="context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="0.125" height="0.125">
				<rect x="0" y="0" width="0.5" height="1" fill="red" opacity="0.5"/>
			</pattern>
			<pattern id="second-context-pattern" patternUnits="userSpaceOnUse"
				patternContentUnits="objectBoundingBox" width="0.125" height="0.125">
				<rect x="0" y="0" width="1" height="0.5" fill="blue" opacity="0.5"/>
			</pattern>
			<filter id="nested-filter" filterUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="8">
				<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply" result="with-backdrop"/>
				<feComposite in="with-backdrop" in2="BackgroundAlpha" operator="in"/>
			</filter>
		</defs>
		<rect id="pattern-backdrop" x="0" y="0" width="8" height="8"
			fill="url(#ancestor-pattern)"/>
		<svg id="nested-target" x="0" y="0" width="8" height="8"
			transform="translate(1 0) rotate(90 2 2)" overflow="visible" enable-background="new"
			filter="url(#nested-filter)">
			<rect x="0" y="0" width="4" height="8" fill="url(#context-pattern)"/>
			<rect x="4" y="0" width="4" height="8" fill="url(#second-context-pattern)"/>
		</svg>
	</svg>`

	root, err := parseSVG(strings.NewReader(svg))
	if err != nil {
		t.Fatalf("parse transformed nested Pattern/Filter fixture: %v", err)
	}
	ids := make(map[string]*svgNode)
	var collectIDs func(*svgNode)
	collectIDs = func(n *svgNode) {
		if id := n.attrs["id"]; id != "" {
			ids[id] = n
		}
		for _, child := range n.children {
			collectIDs(child)
		}
	}
	collectIDs(root)

	bounds := image.Rect(0, 0, 8, 8)
	gradients := parseGradients(root)
	budget := &temporarySurfaceBudget{
		viewportWidth: 8, viewportHeight: 8,
		filterStack: make(map[string]bool),
	}
	patterns, releasePatterns := buildPatterns(root, gradients, ids, budget)
	defer releasePatterns()
	patternBasePixels := budget.usedPixels
	base := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		opacity: 1, fillOpacity: 1, strokeOpacity: 1, strokeWidth: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	restoreOuter := budget.pushBackgroundScope(enableBackground{mode: enableBackgroundNew, regionValid: true})
	if err := budget.ensureBackgroundSurface(bounds); err != nil {
		t.Fatalf("allocate ancestor Background surface: %v", err)
	}
	backdrop := budget.background.surface
	useStack, clipStack := make(map[string]bool), make(map[string]bool)
	if err := renderNode(backdrop, ids["pattern-backdrop"], base, identity(),
		gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		t.Fatalf("render contextual Pattern backdrop: %v", err)
	}
	cache := budget.patternContexts
	if cache == nil || len(cache.entries) != 1 || cache.pixels == 0 {
		t.Fatalf("contextual Pattern cache not populated: cache=%v", cache)
	}
	var cacheKey patternContextKey
	var cacheTile *image.RGBA
	for key, entry := range cache.entries {
		cacheKey, cacheTile = key, entry.tile
	}
	if cacheTile == nil {
		t.Fatal("contextual Pattern cache entry has no tile")
	}
	cacheTilePixels := append([]byte(nil), cacheTile.Pix...)
	background := budget.background
	if cacheKey.background != background {
		t.Fatal("ancestor Pattern cache entry is not owned by the ancestor Background frame")
	}
	backdropPixels := append([]byte(nil), backdrop.Pix...)

	// The two nested Pattern tiles are deliberately one pixel each. Their
	// transient peak (SourceGraphic, child Background surface, capture layer,
	// and both tiles) fits within this headroom. After the child scope exits,
	// SourceGraphic, the first Filter output, and BackgroundAlpha fit; the
	// second Filter output exceeds the remaining budget. The child scope must
	// release both Pattern tiles before Filter evaluation reaches that point.
	baseline := maxTemporarySurfacePixels - 7*int64(bounds.Dx()*bounds.Dy())/2
	releasePressure, err := budget.reservePixels(baseline - budget.usedPixels)
	if err != nil {
		t.Fatalf("reserve deterministic Filter allocation pressure: %v", err)
	}
	defer releasePressure()
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 3, G: 5, B: 7, A: 11})
	before := append([]byte(nil), dst.Pix...)
	renderTo := func(target *image.RGBA) error {
		return renderNode(target, ids["nested-target"], base, identity(),
			gradients, patterns, ids, useStack, clipStack, budget)
	}
	render := func() error { return renderTo(dst) }

	// First exercise the exact nested viewport without its Filter. The two
	// child Pattern definitions must paint visible pixels, then their child
	// Background scope must evict both cache entries while retaining the
	// independently owned ancestor Pattern entry.
	filterValue := ids["nested-target"].attrs["filter"]
	ids["nested-target"].attrs["filter"] = ""
	warm := image.NewRGBA(bounds)
	if err := renderTo(warm); err != nil {
		t.Fatalf("warm nested viewport Pattern scope: %v", err)
	}
	ids["nested-target"].attrs["filter"] = filterValue
	warmPainted, warmRed, warmBlue := false, false, false
	for i := 0; i < len(warm.Pix); i += 4 {
		if warm.Pix[i+3] == 0 {
			continue
		}
		warmPainted = true
		warmRed = warmRed || warm.Pix[i] > warm.Pix[i+2]
		warmBlue = warmBlue || warm.Pix[i+2] > warm.Pix[i]
	}
	if !warmPainted || !warmRed || !warmBlue {
		t.Fatalf("nested viewport Pattern warm-up did not paint both child definitions: painted=%t red=%t blue=%t",
			warmPainted, warmRed, warmBlue)
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		len(cache.fastPatterns) != 1 || cache.entries[cacheKey].tile != cacheTile {
		t.Fatalf("nested viewport warm-up retained child Pattern owners: entries=%d owners=%d",
			len(cache.entries), len(cache.fastPatterns))
	}
	if budget.usedPixels != baseline {
		t.Fatalf("budget after nested viewport warm-up = %d, want pressure baseline %d",
			budget.usedPixels, baseline)
	}

	for attempt := 1; attempt <= 3; attempt++ {
		err = render()
		if !errors.Is(err, ErrTemporaryPixelLimit) {
			t.Fatalf("nested dual-background Filter failure %d = %v, want ErrTemporaryPixelLimit", attempt, err)
		}
		if !bytes.Equal(dst.Pix, before) {
			t.Fatalf("failed attempt %d partially changed destination", attempt)
		}
		if budget.usedPixels != baseline {
			t.Fatalf("failed attempt %d budget = %d, want pressure baseline after nested-scope cleanup %d", attempt, budget.usedPixels, baseline)
		}
		if budget.patternContexts != cache || len(cache.entries) != 1 ||
			len(cache.fastPatterns) != 1 || cache.entries[cacheKey].tile != cacheTile {
			t.Fatalf("failed attempt %d discarded or replaced contextual Pattern cache tiles: entries=%d", attempt, len(cache.entries))
		}

		if !bytes.Equal(cacheTile.Pix, cacheTilePixels) {
			t.Fatalf("failed attempt %d mutated the outer contextual Pattern tile", attempt)
		}
		if budget.background != background || background.surface != backdrop ||
			!bytes.Equal(backdrop.Pix, backdropPixels) {
			t.Fatalf("failed attempt %d changed ancestor Background ownership or pixels", attempt)
		}
		if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
			len(useStack) != 0 || len(clipStack) != 0 {
			t.Fatalf("failed attempt %d leaked Filter/use/clip scopes", attempt)
		}
	}
	releasePressure()
	ancestorPixels := int64(bounds.Dx() * bounds.Dy())
	wantRetainedPixels := patternBasePixels + cache.pixels + ancestorPixels
	if budget.usedPixels != wantRetainedPixels {
		t.Fatalf("budget after pressure release = %d, want static Pattern, ancestor surface, and cache reservations %d", budget.usedPixels, wantRetainedPixels)
	}
	if err := render(); err != nil {
		t.Fatalf("nested dual-background Filter retry after budget recovery: %v", err)
	}
	if budget.patternContexts != cache || len(cache.entries) != 1 ||
		len(cache.fastPatterns) != 1 || cache.entries[cacheKey].tile != cacheTile {
		t.Fatal("successful retry replaced or discarded the completed contextual Pattern tiles")
	}
	if !bytes.Equal(cacheTile.Pix, cacheTilePixels) {
		t.Fatal("successful retry mutated the outer contextual Pattern tile")
	}
	if budget.usedPixels != wantRetainedPixels {
		t.Fatalf("budget after successful retry = %d, want retained static Pattern, ancestor surface, and cache pixels %d", budget.usedPixels, wantRetainedPixels)
	}
	if budget.background != background || !bytes.Equal(backdrop.Pix, backdropPixels) {
		t.Fatal("successful retry changed caller Background context or backdrop")
	}
	if len(budget.filterStack) != 0 || len(budget.maskStack) != 0 ||
		len(useStack) != 0 || len(clipStack) != 0 {
		t.Fatalf("successful retry leaked scopes: filter=%v mask=%v use=%v clip=%v",
			budget.filterStack, budget.maskStack, useStack, clipStack)
	}
	if bytes.Equal(dst.Pix, before) {
		t.Fatal("successful retry did not publish nested viewport dual-background output")
	}
	restoreOuter()
	if budget.background != nil || len(cache.entries) != 0 || len(cache.fastPatterns) != 0 {
		t.Fatalf("ancestor scope exit retained cache owners: entries=%d owners=%d", len(cache.entries), len(cache.fastPatterns))
	}
	budget.closePatternContextCache()
	releasePatterns()
	if budget.usedPixels != 0 || budget.patternContexts != nil ||
		len(cache.entries) != 0 {
		t.Fatalf("closing render cache leaked resources: budget=%d cache=%v entries=%d",
			budget.usedPixels, budget.patternContexts, len(cache.entries))
	}
}

// Source: background_nested_viewport_pattern_alpha_refresh_test.go
// BackgroundAlpha consumed by a Pattern child Filter must track mutations
// inside the active nested SVG enable-background:new scope.
func TestNestedViewportPatternContentFilterRefreshesBackgroundAlpha(t *testing.T) {
	render := func(t *testing.T, makeBackdropOpaque bool) *image.RGBA {
		t.Helper()
		mutation := ""
		if makeBackdropOpaque {
			mutation = `<rect x="10" y="20" width="4" height="2" fill="white"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
			<defs>
				<filter id="read-nested-background-alpha">
					<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
				</filter>
				<pattern id="nested-alpha-pattern"
					patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
					x="10" y="20" width="4" height="2">
					<rect x="0" y="0" width="1" height="1" fill="blue"
						filter="url(#read-nested-background-alpha)"/>
				</pattern>
			</defs>
			<svg x="0" y="0" width="8" height="4" viewBox="10 20 4 2"
				preserveAspectRatio="none" overflow="hidden" enable-background="new">
				<rect x="10" y="20" width="4" height="2" fill="red" opacity="0.5"/>
				<rect x="10" y="20" width="4" height="2" fill="url(#nested-alpha-pattern)"/>
				` + mutation + `
				<rect x="10" y="20" width="4" height="2" fill="url(#nested-alpha-pattern)"/>
			</svg>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested viewport Pattern-content BackgroundAlpha fixture (opaque=%t): %v", makeBackdropOpaque, err)
		}
		return dst
	}

	translucent := render(t, false)
	opaque := render(t, true)
	before, after := translucent.RGBAAt(1, 1), opaque.RGBAAt(1, 1)
	if before.A >= after.A {
		t.Fatalf("nested viewport Pattern-content Filter did not observe refreshed BackgroundAlpha: translucent=%#v opaque=%#v", before, after)
	}
	if after.A == 0 {
		t.Fatalf("opaque nested BackgroundAlpha produced transparent Pattern content: %#v", after)
	}
}

// Source: background_nested_viewport_pattern_content_filter_test.go
// A Pattern child Filter must resolve BackgroundImage against the active
// nested SVG enable-background:new frame. Repainting the same target after a
// backdrop mutation must therefore build a fresh contextual tile rather than
// reuse the tile captured from the earlier nested viewport snapshot.
func TestNestedViewportPatternContentFilterRefreshesBackgroundSnapshot(t *testing.T) {
	render := func(t *testing.T, mutateBackdrop bool) *image.RGBA {
		t.Helper()
		mutation := ""
		if mutateBackdrop {
			mutation = `<rect x="10" y="20" width="4" height="2" fill="white"/>`
		}
		svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
			<defs>
				<filter id="read-nested-background">
					<feBlend in="SourceGraphic" in2="BackgroundImage" mode="multiply"/>
				</filter>
				<pattern id="nested-contextual-pattern"
					patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
					x="10" y="20" width="4" height="2">
					<rect x="0" y="0" width="1" height="1" fill="blue"
						filter="url(#read-nested-background)"/>
				</pattern>
			</defs>
			<svg x="0" y="0" width="8" height="4" viewBox="10 20 4 2"
				preserveAspectRatio="none" overflow="hidden" enable-background="new">
				<rect x="10" y="20" width="4" height="2" fill="red" opacity="0.5"/>
				<rect x="10" y="20" width="4" height="2" fill="url(#nested-contextual-pattern)"/>
				` + mutation + `
				<rect x="10" y="20" width="4" height="2" fill="url(#nested-contextual-pattern)"/>
			</svg>
		</svg>`
		dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
		if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
			t.Fatalf("render nested viewport Pattern-content BackgroundImage fixture (mutation=%t): %v", mutateBackdrop, err)
		}
		return dst
	}

	withoutMutation := render(t, false)
	withMutation := render(t, true)
	before, after := withoutMutation.RGBAAt(1, 1), withMutation.RGBAAt(1, 1)
	if before == after {
		t.Fatalf("nested viewport Pattern-content Filter reused a stale BackgroundImage snapshot: before=%#v after=%#v", before, after)
	}
	if after.A == 0 {
		t.Fatalf("refreshed nested viewport Pattern-content Filter unexpectedly became transparent: %#v", after)
	}
}

// Source: background_nested_viewport_pattern_percentage_snapshot_test.go
func TestBackgroundCapturePublishesPatternPercentagesInNestedViewBox(t *testing.T) {
	svg := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
	<defs>
		<pattern id="nested-pattern" patternUnits="userSpaceOnUse"
			patternContentUnits="userSpaceOnUse"
			x="10" y="20" width="50%" height="100%">
			<rect x="10" y="20" width="1" height="2" fill="blue" opacity="0.5"/>
		</pattern>
		<filter id="observe-background-alpha">
			<feComposite in="SourceGraphic" in2="BackgroundAlpha" operator="in"/>
		</filter>
	</defs>
	<svg x="0" y="0" width="8" height="4" viewBox="10 20 4 2"
		preserveAspectRatio="none" overflow="hidden" enable-background="new">
		<rect x="10" y="20" width="4" height="2" fill="url(#nested-pattern)"/>
		<rect x="10" y="20" width="4" height="2" fill="red"
			filter="url(#observe-background-alpha)"/>
	</svg>
	</svg>`

	dst := image.NewRGBA(image.Rect(0, 0, 8, 4))
	if _, _, err := renderDocument(strings.NewReader(svg), dst); err != nil {
		t.Fatalf("render nested-viewBox Pattern backdrop fixture: %v", err)
	}

	// The active nested viewBox is 4x2 user units mapped to an 8x4
	// viewport. Pattern width=50% therefore produces a 2-unit tile
	// (four device pixels); each tile paints its first one-unit column.
	for _, point := range [][2]int{{0, 0}, {1, 3}, {4, 0}, {5, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{R: 128, G: 0, B: 64, A: 192}); got != want {
			t.Errorf("pixel in nested viewport Pattern mark (%d,%d) = %#v, want %#v", point[0], point[1], got, want)
		}
	}
	for _, point := range [][2]int{{2, 0}, {3, 3}, {6, 0}, {7, 3}} {
		if got, want := dst.RGBAAt(point[0], point[1]), (color.RGBA{}); got != want {
			t.Errorf("pixel in nested viewport Pattern gap (%d,%d) = %#v, want transparent %#v", point[0], point[1], got, want)
		}
	}
}
