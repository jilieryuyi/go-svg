package svg2image

import (
	"image"
	"image/color"\n\t"math"\n\t"strings"
	"testing"
)

func TestParseConvolveMatrixKernelResourceAndNumericBoundaries(t *testing.T) {
	tests := []struct {
		name string
		order string
		kernel string
		divisor string
		bias string
		wantErr bool
	}{
		{name: "maximum square kernel", order: "9", kernel: strings.Repeat("1 ", 80) + "1"},
		{name: "maximum non-square kernel", order: "9 8", kernel: strings.Repeat("0 ", 71) + "1"},
		{name: "order exceeds per-axis cap", order: "10 1", kernel: strings.Repeat("1 ", 9) + "1", wantErr: true},
		{name: "kernel coefficient above cap", order: "1", kernel: "16.0001", wantErr: true},
		{name: "negative kernel coefficient above cap", order: "1", kernel: "-16.0001", wantErr: true},
		{name: "kernel coefficient exactly at cap", order: "1", kernel: "-16"},
		{name: "too few coefficients", order: "2 2", kernel: "1 2 3", wantErr: true},
		{name: "too many coefficients", order: "1", kernel: "1 2", wantErr: true},
		{name: "tiny positive divisor remains finite", order: "1", kernel: "1", divisor: "1e-300"},
		{name: "large finite bias remains finite", order: "1", kernel: "1", bias: "1e300"},
		{name: "divisor underflow to zero is rejected by numeric parser", order: "1", kernel: "1", divisor: "1e-9999", wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			attrs := map[string]string{"order": tc.order, "kernelMatrix": tc.kernel}
			if tc.divisor != "" { attrs["divisor"] = tc.divisor }
			if tc.bias != "" { attrs["bias"] = tc.bias }
			_, columns, rows, divisor, bias, _, _, _, _, err := parseConvolveMatrix(&svgNode{name: "feConvolveMatrix", attrs: attrs})
			if tc.wantErr {
				if err == nil { t.Fatal("expected parse error") }
				return
			}
			if err != nil { t.Fatalf("parseConvolveMatrix(): %v", err) }
			if columns*rows > 81 { t.Fatalf("unbounded kernel accepted: %dx%d", columns, rows) }
			if divisor == 0 || math.IsNaN(divisor) || math.IsInf(divisor, 0) { t.Fatalf("invalid parsed divisor: %v", divisor) }
			if math.IsNaN(bias) || math.IsInf(bias, 0) { t.Fatalf("invalid parsed bias: %v", bias) }
		})
	}
}

func TestConvolveMatrixPreserveAlphaWithNonSquareKernelTargetAndDivisor(t *testing.T) {
	bounds := image.Rect(-2, 3, 1, 5)
	src := image.NewRGBA(bounds)
	src.SetRGBA(-2, 3, color.RGBA{R: 20, G: 10, B: 5, A: 64})
	src.SetRGBA(-2, 4, color.RGBA{R: 80, G: 40, B: 20, A: 128})
	dst := image.NewRGBA(bounds)
	convolveMatrixRGBA(dst, src, []float64{0, 0, 0, 0, 1, 0}, 3, 2, 2, 0, 1, 0, "duplicate", true)
	if got, want := dst.RGBAAt(-2, 3), (color.RGBA{R: 40, G: 20, B: 10, A: 64}); got != want {
		t.Fatalf("preserveAlpha non-square convolution = %#v, want %#v", got, want)
	}
}
