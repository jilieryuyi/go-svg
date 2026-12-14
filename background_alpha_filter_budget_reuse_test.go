package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestFilterGraphReusesBackgroundAlphaWithinTemporaryPixelBudget(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	backdrop := image.NewRGBA(bounds)
	backdrop.SetRGBA(0, 0, color.RGBA{R: 255, A: 128})
	frame := &backgroundContext{
		mode: enableBackgroundNew,
		available: true,
		surface: backdrop,
	}
	filter := &svgNode{
		name: "filter",
		attrs: map[string]string{
			"filterUnits": "userSpaceOnUse",
			"x": "0", "y": "0", "width": "2", "height": "2",
		},
		children: []*svgNode{
			{name: "feComposite", attrs: map[string]string{
				"in": "SourceGraphic", "in2": "BackgroundAlpha", "operator": "in", "result": "masked",
			}},
			{name: "feComposite", attrs: map[string]string{
				"in": "masked", "in2": "BackgroundAlpha", "operator": "in",
			}},
		},
	}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2"}}
	budget := &temporarySurfaceBudget{
		background: frame,
		usedPixels: maxTemporarySurfacePixels - 12,
		filterStack: make(map[string]bool),
	}
	dst := image.NewRGBA(bounds)
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		map[string]*svgNode{"f": filter}, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("filter graph should fit with one shared BackgroundAlpha allocation: %v", err)
	}
	if got, want := budget.usedPixels, maxTemporarySurfacePixels-12; got != want {
		t.Fatalf("temporary pixel budget after filter = %d, want restored baseline %d", got, want)
	}
	if got := dst.RGBAAt(0, 0).A; got != 64 {
		t.Fatalf("twice-masked output alpha = %d, want 64", got)
	}
}
