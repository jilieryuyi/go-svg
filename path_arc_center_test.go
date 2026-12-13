package svg2image

import (
	"math"
	"testing"
)

func TestArcCenterOffsetStableForEccentricEllipses(t *testing.T) {
	tests := []struct {
		name string
		xpn, ypn, rxn, ryn float64
		wantX, wantY float64
	}{
		{
			name: "very small normalized minor axis",
			xpn: 0, ypn: 5e-301, rxn: 1, ryn: 1e-300,
			wantX: math.Sqrt(0.75), wantY: 0,
		},
		{
			name: "very small normalized major axis",
			xpn: 5e-301, ypn: 0, rxn: 1e-300, ryn: 1,
			wantX: 0, wantY: -math.Sqrt(0.75),
		},
		{
			name: "near radius correction boundary",
			xpn: math.Nextafter(1, 0), ypn: 0, rxn: 1, ryn: 1,
			wantX: 0, wantY: -math.Sqrt((1-math.Nextafter(1, 0))*(1+math.Nextafter(1, 0))),
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			x, y, ok := arcCenterOffset(tc.xpn, tc.ypn, tc.rxn, tc.ryn, false, true)
			if !ok {
				t.Fatal("arcCenterOffset rejected finite normalized geometry")
			}
			if math.IsNaN(x) || math.IsInf(x, 0) || math.IsNaN(y) || math.IsInf(y, 0) {
				t.Fatalf("non-finite center offset (%g,%g)", x, y)
			}
			if math.Abs(x-tc.wantX) > 1e-12*math.Max(1, math.Abs(tc.wantX)) ||
				math.Abs(y-tc.wantY) > 1e-12*math.Max(1, math.Abs(tc.wantY)) {
				t.Fatalf("center offset=(%.17g,%.17g), want (%.17g,%.17g)", x, y, tc.wantX, tc.wantY)
			}
		})
	}
}

func TestArcCenterOffsetSelectsOppositeCentersForArcFlags(t *testing.T) {
	x1, y1, ok := arcCenterOffset(0.5, 0, 1, 1, false, true)
	if !ok {
		t.Fatal("arcCenterOffset rejected valid geometry")
	}
	x2, y2, ok := arcCenterOffset(0.5, 0, 1, 1, true, true)
	if !ok {
		t.Fatal("arcCenterOffset rejected valid geometry")
	}
	if x1 != -x2 || y1 != -y2 {
		t.Fatalf("large-arc flag did not select opposite center: (%g,%g) and (%g,%g)", x1, y1, x2, y2)
	}
}
