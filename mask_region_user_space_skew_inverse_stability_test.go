package svg2image

import (
	"math"
	"testing"
)

func TestSVGUserSpaceMaskRegionSkewKeepsQuadrilateralCoverage(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="12">
		<defs>
			<mask id="skewed-region" maskUnits="userSpaceOnUse"
				x="0" y="0" width="8" height="4"
				maskContentUnits="userSpaceOnUse">
				<rect x="-40" y="-40" width="100" height="100" fill="white"/>
			</mask>
		</defs>
		<rect x="-20" y="-20" width="60" height="60" fill="teal"
			transform="skewX(30)" mask="url(#skewed-region)"/>
	</svg>`)
	opts := DefaultOptions()
	opts.Width, opts.Height = 16, 12
	img, err := Render(source, opts)
	if err != nil {
		t.Fatalf("Render(skewed userSpaceOnUse mask): %v", err)
	}
	alphaAt := func(x, y int) uint8 { return img.RGBAAt(x, y).A }
	if got := alphaAt(4, 1); got != 255 {
		t.Errorf("pixel inside skewed region alpha=%d, want 255", got)
	}
	if got := alphaAt(1, 3); got != 0 {
		t.Errorf("pixel in skewed region AABB but outside quadrilateral alpha=%d, want 0", got)
	}
}

func TestAffineInverseHandlesAnisotropicAndNearlySingularMatrices(t *testing.T) {
	cases := []struct {
		name string
		m matrix
		x, y float64
	}{
		{name: "highly anisotropic", m: matrix{a: 1e150, d: 1e-150, e: 3, f: -2}, x: 0.25, y: 0.75},
		{name: "nearly singular", m: matrix{a: 1, b: 1, c: 1, d: 1 + 1e-12, e: -4, f: 7}, x: 0.3, y: 0.6},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			inv, ok := newAffineInverse(tc.m)
			if !ok {
				t.Fatal("newAffineInverse rejected finite invertible matrix")
			}
			px, py := tc.m.point(tc.x, tc.y)
			gotX, gotY, ok := inv.point(tc.m, px, py)
			if !ok || math.Abs(gotX-tc.x) > 1e-6 || math.Abs(gotY-tc.y) > 1e-6 {
				t.Fatalf("inverse round trip=(%g,%g), valid=%v; want (%g,%g)", gotX, gotY, ok, tc.x, tc.y)
			}
		})
	}
}
