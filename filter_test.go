func TestParseSVGFilterLightingKernelUnitLengthAcceptsLargeFiniteValues(t *testing.T) {
	for _, raw := range []string{
		"1000001",
		"1e7 2e7",
		"1e100",
		"1.7976931348623157e308",
	} {
		t.Run(raw, func(t *testing.T) {
			x, y, xSpecified, ySpecified, err := parseSVGFilterLightingKernelUnitLength(raw)
			if err != nil {
				t.Fatalf("parseSVGFilterLightingKernelUnitLength(%q): %v", raw, err)
			}
			if !xSpecified || !ySpecified || !finiteMatrixValue(x) || !finiteMatrixValue(y) || x <= 0 || y <= 0 {
				t.Fatalf("parsed kernel units = (%g,%g), specified=(%v,%v); want positive finite values", x, y, xSpecified, ySpecified)
			}
		})
	}
}

func TestSVGFilterLightingLargeKernelUnitLengthRespectsLatticeBudget(t *testing.T) {
	tests := []struct {
		name string
		kernelX, kernelY float64
	}{
		{name: "large anisotropic", kernelX: 1e7, kernelY: 2e7},
		{name: "maximum finite isotropic", kernelX: math.MaxFloat64, kernelY: math.MaxFloat64},
		{name: "maximum finite anisotropic", kernelX: math.MaxFloat64, kernelY: 1e7},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			lattice, err := newSVGFilterLightingSamplingLattice(
				image.Rect(0, 0, 32, 24), identity(), tc.kernelX, tc.kernelY,
			)
			if err != nil {
				t.Fatalf("large positive kernelUnitLength should produce a bounded coarse lattice: %v", err)
			}
			if lattice.bounds.Empty() || lattice.bounds.Dx() > 2 || lattice.bounds.Dy() > 2 ||
				lattice.bounds.Dx()*lattice.bounds.Dy() > maxTemporarySurfacePixels {
				t.Fatalf("large kernelUnitLength produced unexpected lattice bounds %v", lattice.bounds)
			}
			if !lattice.latticeToRaster.finite() || !lattice.rasterToLattice.finite() {
				t.Fatalf("large kernelUnitLength produced non-finite lattice transforms: %+v", lattice)
			}
		})
	}
}
