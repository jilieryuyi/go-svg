package svg2image

import (
	"errors"
	"image"
	"image/color"
	"testing"
)

func TestFeMergeLinearRGBNodeLimitReleasesScratchAndAllowsRetry(t *testing.T) {
	bounds := image.Rect(0, 0, 2, 2)
	dst := image.NewRGBA(bounds)
	dst.SetRGBA(0, 0, color.RGBA{R: 7, G: 11, B: 13, A: 17})
	before := append([]byte(nil), dst.Pix...)
	nodes := make([]*svgNode, 33)
	for i := range nodes {
		nodes[i] = &svgNode{name: "feMergeNode"}
	}
	merge := &svgNode{
		name: "feMerge",
		attrs: map[string]string{"color-interpolation-filters": "linearRGB"},
		children: nodes,
	}
	filter := &svgNode{name: "filter", attrs: map[string]string{"id": "f"}, children: []*svgNode{merge}}
	target := &svgNode{name: "rect", attrs: map[string]string{"width": "2", "height": "2", "fill": "red"}}
	budget := &temporarySurfaceBudget{filterStack: make(map[string]bool)}
	ids := map[string]*svgNode{"f": filter}

	err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f")
	if !errors.Is(err, ErrDocumentTooComplex) {
		t.Fatalf("linearRGB feMerge with 33 nodes error = %v, want ErrDocumentTooComplex", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after linearRGB node-limit failure = %d, want 0 (including conversion scratch)", budget.usedPixels)
	}
	if len(budget.filterStack) != 0 {
		t.Fatalf("filter recursion stack after node-limit failure = %v, want empty", budget.filterStack)
	}
	if string(dst.Pix) != string(before) {
		t.Fatal("linearRGB feMerge node-limit failure partially changed destination")
	}

	merge.children = merge.children[:32]
	if err := applySVGFilter(dst, target, svgStyle{}, identity(), nil, nil,
		ids, make(map[string]bool), make(map[string]bool), budget, "f"); err != nil {
		t.Fatalf("linearRGB feMerge retry with supported node count: %v", err)
	}
	if budget.usedPixels != 0 {
		t.Fatalf("temporary pixels after successful linearRGB retry = %d, want 0", budget.usedPixels)
	}
	if dst.RGBAAt(0, 0).A == 0 {
		t.Fatal("successful linearRGB feMerge retry produced no output")
	}
}
