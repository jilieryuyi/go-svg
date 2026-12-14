package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestParseConvolveKernelUnitLength(t *testing.T) {
	tests := []struct {
		name string
		raw string
		wantX, wantY float64
		wantPresent, wantErr bool
	}{
		{name: "omitted", wantX: 1, wantY: 1},
		{name: "single value", raw: "2", wantX: 2, wantY: 2, wantPresent: true},
		{name: "two values", raw: "2 3", wantX: 2, wantY: 3, wantPresent: true},
		{name: "comma separated", raw: "2,3", wantX: 2, wantY: 3, wantPresent: true},
		{name: "zero", raw: "0", wantErr: true},
		{name: "negative", raw: "-1", wantErr: true},
		{name: "nan", raw: "NaN", wantErr: true},
		{name: "infinity", raw: "Infinity", wantErr: true},
		{name: "overflow", raw: "1e9999", wantErr: true},
		{name: "unit suffix", raw: "2px", wantErr: true},
		{name: "too many values", raw: "1 2 3", wantErr: true},
		{name: "upper bound", raw: "4097", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			node := &svgNode{name: "feConvolveMatrix", attrs: map[string]string{}}
			if tc.raw != "" { node.attrs["kernelUnitLength"] = tc.raw }
			x, y, present, err := parseConvolveKernelUnitLength(node)
			if tc.wantErr {
				if err == nil { t.Fatal("expected invalid kernelUnitLength to be rejected") }
				return
			}
			if err != nil { t.Fatalf("parseConvolveKernelUnitLength: %v", err) }
			if x != tc.wantX || y != tc.wantY || present != tc.wantPresent {
				t.Fatalf("got (%v,%v,present=%t), want (%v,%v,present=%t)", x, y, present, tc.wantX, tc.wantY, tc.wantPresent)
			}
		})
	}
}

func TestConvolveMatrixKernelUnitLengthChangesSampleSpacing(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 5, 1))
	for x, value := range []uint8{10, 20, 30, 40, 50} {
		src.SetRGBA(x, 0, color.RGBA{R: value, G: value, B: value, A: 255})
	}
	dst := image.NewRGBA(src.Bounds())
	convolveMatrixRGBAWithUnitLength(
		dst, src, []float64{1, 0}, 2, 1, 1, 0, 0, 0, "none", false,
		matrix{a: 2, d: 1}, matrix{c: 0, b: 0},
	)
	for x, want := range []uint8{10, 40, 50, 0, 0} {
		got := dst.RGBAAt(x, 0)
		if got.R != want || got.A != want && want == 0 {
			t.Errorf("pixel x=%d = %#v, want red=%d", x, got, want)
		}
	}
}

func TestConvolvePrimitiveUnitMatrixUsesTargetAndPrimitiveUnits(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "10", "y": "20", "width": "4", "height": "6"}}
	ids := map[string]*svgNode{}
	userSpace, err := convolvePrimitiveUnitMatrix(target, &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}, identity(), ids)
	if err != nil { t.Fatal(err) }
	if userSpace.a != 1 || userSpace.d != 1 { t.Fatalf("userSpaceOnUse matrix = %#v", userSpace) }

	objectBox, err := convolvePrimitiveUnitMatrix(target, &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "objectBoundingBox"}}, identity(), ids)
	if err != nil { t.Fatal(err) }
	if objectBox.a != 4 || objectBox.d != 6 { t.Fatalf("objectBoundingBox matrix = %#v, want scale 4x6", objectBox) }
}
