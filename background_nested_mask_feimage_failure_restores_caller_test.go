package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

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
