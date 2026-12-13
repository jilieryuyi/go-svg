package svg2image

import "testing"

func TestExactPathBoundsRejectsUnstableSmoothCubicExtrema(t *testing.T) {
	const data = "M0 0 C0 0 1e307 0 8e307 0 S-1.5e308 0 0 0"
	if _, err := exactPathBounds(data); err == nil {
		t.Fatal("expected smooth cubic extrema overflow to be rejected")
	}
}

func TestExactArcBoundsRejectsOverflowingIntermediateProducts(t *testing.T) {
	var bounds floatBounds
	if err := exactArcBounds(&bounds, pathPoint{0, 0}, pathPoint{10, 10}, 1e308, 1e308, 0, false, true); err == nil {
		t.Fatal("expected overflowing arc intermediate products to be rejected")
	}
}
