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
		dst, src, []float64{0, 1}, 2, 1, 1, 0, 0, 0, "none", false,
		matrix{a: 2, d: 1}, matrix{c: 0, b: 0},
	)
	for x, want := range []uint8{30, 40, 50, 0, 0} {
		got := dst.RGBAAt(x, 0)
		wantAlpha := uint8(255)
		if want == 0 { wantAlpha = 0 }
		if got.R != want || got.A != wantAlpha {
			t.Errorf("pixel x=%d = %#v, want red=%d alpha=%d", x, got, want, wantAlpha)
		}
	}
}

func TestConvolvePrimitiveUnitMatrixUsesTargetAndPrimitiveUnits(t *testing.T) {
	target := &svgNode{name: "rect", attrs: map[string]string{"x": "10", "y": "20", "width": "4", "height": "6"}}
	ids := map[string]*svgNode{}
	userSpace, err := convolvePrimitiveUnitMatrix(target, &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}, identity(), ids)
	if err != nil { t.Fatal(err) }
	if userSpace != identity() { t.Fatalf("userSpaceOnUse matrix = %#v, want identity", userSpace) }

	objectBox, err := convolvePrimitiveUnitMatrix(target, &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "objectBoundingBox"}}, identity(), ids)
	if err != nil { t.Fatal(err) }
	if objectBox != (matrix{a: 4, d: 6, e: 10, f: 20}) {
		t.Fatalf("objectBoundingBox matrix = %#v, want scale 4x6 translated by (10,20)", objectBox)
	}

	// m already contains the target's transform. It must be composed once,
	// not multiplied by nodeTransform(target) a second time.
	parent := matrix{a: 2, d: 3, e: 5, f: 7}
	transformedUserSpace, err := convolvePrimitiveUnitMatrix(target, &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "userSpaceOnUse"}}, parent, ids)
	if err != nil { t.Fatal(err) }
	if transformedUserSpace != parent {
		t.Fatalf("transformed userSpaceOnUse matrix = %#v, want %#v", transformedUserSpace, parent)
	}
	transformedObjectBox, err := convolvePrimitiveUnitMatrix(target, &svgNode{name: "filter", attrs: map[string]string{"primitiveUnits": "objectBoundingBox"}}, parent, ids)
	if err != nil { t.Fatal(err) }
	want := matrix{a: 8, d: 18, e: 25, f: 67}
	if transformedObjectBox != want {
		t.Fatalf("transformed objectBoundingBox matrix = %#v, want %#v", transformedObjectBox, want)
	}
}

func TestConvolveSampleRGBAInterpolatesWithEdgeModes(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.SetRGBA(0, 0, color.RGBA{R: 20, G: 20, B: 20, A: 255})
	src.SetRGBA(1, 0, color.RGBA{R: 100, G: 100, B: 100, A: 255})

	tests := []struct {
		mode string
		want uint8
	}{
		{name: "duplicate", mode: "duplicate", want: 20},
		{name: "wrap", mode: "wrap", want: 60},
		{name: "none", mode: "none", want: 10},
	}
	for _, tc := range tests {
		t.Run(tc.mode, func(t *testing.T) {
			got := convolveSampleRGBA(src, -0.5, 0, tc.mode)
			if got[0] != float64(tc.want) {
				t.Fatalf("sample red = %v, want %d", got[0], tc.want)
			}
		})
	}
}
