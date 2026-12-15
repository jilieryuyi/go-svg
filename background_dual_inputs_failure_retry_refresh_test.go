package svg2image

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestCombinedBackgroundInputsRefreshAfterFilterFailure(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	backdropPixels := append([]byte(nil), backdrop.Pix...)
	background := &backgroundContext{
		mode: enableBackgroundNew, available: true, surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "BackgroundImage", "in2": "BackgroundAlpha", "operator": "in",
			}},
			{name: "feFlood", attrs: map[string]string{"flood-color": "blue"}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{
		"width": "2", "height": "2", "fill": "lime",
	}}
	ids := map[string]*svgNode{"combined-retry": filter}

	// BackgroundAlpha materialization and the first primitive output each
	// reserve four pixels. The following flood output must fail at this limit.
	baseline := maxTemporarySurfacePixels - 8
	budget := &temporarySurfaceBudget{
		background: background,
		usedPixels: baseline,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 7, G: 13, B: 19, A: 23})
	destinationBefore := append([]byte(nil), dst.Pix...)
	useStack := make(map[string]bool)

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "combined-retry")
	if !errors.Is(err, ErrTemporaryPixelLimit) {
		t.Fatalf("combined BackgroundImage/BackgroundAlpha filter error = %v, want ErrTemporaryPixelLimit", err)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after failed combined-input evaluation = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if !bytes.Equal(dst.Pix, destinationBefore) {
		t.Fatalf("destination changed after failed combined-input filter: got %v, want %v", dst.Pix, destinationBefore)
	}
	if !bytes.Equal(backdrop.Pix, backdropPixels) || budget.background != background {
		t.Fatal("failed combined-input filter mutated the caller backdrop or replaced its background context")
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter stack after failed combined-input evaluation = %v, want empty", budget.filterStack)
	}

	// Change both backdrop color and alpha. The retry must refresh both
	// BackgroundImage and its derived BackgroundAlpha materialization.
	backdrop.SetRGBA(0, 0, color.RGBA{G: 255, A: 255})
	filter.children = filter.children[:1]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, useStack, make(map[string]bool), budget, "combined-retry"); err != nil {
		t.Fatalf("combined BackgroundImage/BackgroundAlpha retry after backdrop change: %v", err)
	}
	if got, want := dst.RGBAAt(0, 0), (color.RGBA{G: 255, A: 255}); got != want {
		t.Fatalf("combined-input retry output = %#v, want refreshed green opaque backdrop %#v", got, want)
	}
	if budget.usedPixels != baseline {
		t.Fatalf("temporary pixels after successful combined-input retry = %d, want baseline %d", budget.usedPixels, baseline)
	}
	if budget.background != background || len(budget.filterStack) != 0 || len(useStack) != 0 {
		t.Fatalf("scope state after combined-input retry: background=%p filter=%v feImage=%v",
			budget.background, budget.filterStack, useStack)
	}
}
