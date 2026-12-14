package svg2image

import (
	"image"
	"image/color"
	"testing"
)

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
	if got := budget.background.surface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("failed child changed backdrop snapshot: %#v", got)
	}
	if budget.backgroundCaptureOwner != nil {
		t.Fatal("failed child leaked active capture owner")
	}
	if budget.usedPixels != int64(dst.Bounds().Dx()*dst.Bounds().Dy()) {
		t.Fatalf("failed child leaked temporary foreground pixels: used=%d", budget.usedPixels)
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
	if got := budget.background.surface.RGBAAt(0, 0); got != (color.RGBA{}) {
		t.Fatalf("failed nested scope published to ancestor backdrop: %#v", got)
	}
	if budget.backgroundCaptureOwner != nil {
		t.Fatal("nested error leaked active capture owner")
	}
	if budget.usedPixels != int64(dst.Bounds().Dx()*dst.Bounds().Dy()) {
		t.Fatalf("nested error leaked inner/foreground surfaces: used=%d", budget.usedPixels)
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
