package svg2image

import "testing"

func TestParseConvolveKernelUnitLength(t *testing.T) {
	tests := []struct {
		name string
		raw string
		set bool
		wantX, wantY float64
		wantSpecified bool
		wantErr bool
	}{
		{name: "omitted defaults to unit lattice", wantX: 1, wantY: 1},
		{name: "single value applies to both axes", raw: "2.5", set: true, wantX: 2.5, wantY: 2.5, wantSpecified: true},
		{name: "two values separated by whitespace", raw: "2 3.5", set: true, wantX: 2, wantY: 3.5, wantSpecified: true},
		{name: "two values separated by comma", raw: "2, 3.5", set: true, wantX: 2, wantY: 3.5, wantSpecified: true},
		{name: "leading and trailing SVG whitespace", raw: " \t2 3\n", set: true, wantX: 2, wantY: 3, wantSpecified: true},
		{name: "zero X rejected", raw: "0 2", set: true, wantErr: true},
		{name: "zero Y rejected", raw: "2 0", set: true, wantErr: true},
		{name: "negative value rejected", raw: "-1 2", set: true, wantErr: true},
		{name: "empty value rejected", raw: "  ", set: true, wantErr: true},
		{name: "trailing token rejected", raw: "2 3 4", set: true, wantErr: true},
		{name: "missing second value rejected", raw: "2,", set: true, wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			node := &svgNode{attrs: map[string]string{}}
			if tt.set {
				node.attrs["kernelUnitLength"] = tt.raw
			}
			x, y, specified, err := parseConvolveKernelUnitLength(node)
			if (err != nil) != tt.wantErr {
				t.Fatalf("parseConvolveKernelUnitLength(%q) error = %v, wantErr %v", tt.raw, err, tt.wantErr)
			}
			if tt.wantErr {
				return
			}
			if x != tt.wantX || y != tt.wantY || specified != tt.wantSpecified {
				t.Fatalf("parseConvolveKernelUnitLength(%q) = (%v, %v, %v), want (%v, %v, %v)",
					tt.raw, x, y, specified, tt.wantX, tt.wantY, tt.wantSpecified)
			}
		})
	}
}
