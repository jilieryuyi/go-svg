package svg2image

import "testing"

func TestSVGConvolvePrimitiveRegionIntersectsFilterRegion(t *testing.T) {
	tests := []struct {
		name string
		primitiveX, primitiveY, primitiveWidth, primitiveHeight string
		insideX, insideY int
		wantInside bool
	}{
		{name: "partial overlap", primitiveX: "-1", primitiveY: "2", primitiveWidth: "3", primitiveHeight: "3", insideX: 1, insideY: 3, wantInside: true},
		{name: "disjoint", primitiveX: "8", primitiveY: "2", primitiveWidth: "2", primitiveHeight: "3", insideX: 1, insideY: 3, wantInside: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="7" height="7">
				<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="7" height="7" primitiveUnits="userSpaceOnUse">
					<feConvolveMatrix order="1" kernelMatrix="1" edgeMode="none"
						x="` + tc.primitiveX + `" y="` + tc.primitiveY + `" width="` + tc.primitiveWidth + `" height="` + tc.primitiveHeight + `"/>
				</filter></defs>
				<rect width="7" height="7" fill="red" filter="url(#f)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 7, 7
			img, err := Render(source, opts)
			if err != nil { t.Fatalf("Render(): %v", err) }
			for y := 0; y < 7; y++ {
				for x := 0; x < 7; x++ {
					got := img.RGBAAt(x, y)
					inside := x >= 0 && x < 7 && y >= 0 && y < 7
					// The primitive's expected intersection is checked at a known
					// interior sample; all other pixels outside that intersection
					// must remain transparent.
					inIntersection := false
					if tc.wantInside { inIntersection = x >= 0 && x < 2 && y >= 2 && y < 5 }
					if inIntersection {
						if got.A == 0 { t.Errorf("intersection pixel (%d,%d) is transparent", x, y) }
					} else if got.A != 0 {
						t.Errorf("pixel outside primitive/filter intersection (%d,%d) = %#v, want transparent", x, y, got)
					}
					_ = inside
				}
			}
			got := img.RGBAAt(tc.insideX, tc.insideY)
			if tc.wantInside && got.A == 0 { t.Errorf("expected non-transparent sample at (%d,%d)", tc.insideX, tc.insideY) }
			if !tc.wantInside && got.A != 0 { t.Errorf("disjoint primitive produced pixel at (%d,%d): %#v", tc.insideX, tc.insideY, got) }
		})
	}
}
