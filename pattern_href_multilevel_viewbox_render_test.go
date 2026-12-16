package svg2image

import "testing"

func TestPatternHrefMultiLevelViewBoxAndPreserveAspectRatioRender(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"
				viewBox="0 0 4 2" preserveAspectRatio="none">
				<rect width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" preserveAspectRatio="xMidYMid meet"/>
			<pattern id="leaf" href="#middle"/>
		</defs>
		<rect width="8" height="4" fill="url(#leaf)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// The base supplies viewBox through two href edges. The middle overrides
	// preserveAspectRatio, so the 4x2 viewBox is centered vertically in the
	// 4x4 tile (meet), rather than stretched vertically (none).
	for _, x := range []int{0, 4} {
		for _, y := range []int{1, 2} {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("inherited viewBox with nearest preserveAspectRatio should paint at (%d,%d), got %#v", x, y, got)
			}
		}
		for _, y := range []int{0, 3} {
			if got := img.RGBAAt(x, y); got.A != 0 {
				t.Errorf("meet alignment should leave vertical tile margin at (%d,%d), got %#v", x, y, got)
			}
		}
	}
}


func TestPatternHrefLeafPreserveAspectRatioOverridesMiddleViewBox(t *testing.T) {
	inherited := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8"><defs>
		<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"
			viewBox="10 20 4 2" preserveAspectRatio="none">
			<rect x="20" y="30" width="1" height="1" fill="red"/>
			<rect x="21" y="31" width="1" height="1" fill="blue"/>
		</pattern>
		<pattern id="middle" href="#base" viewBox="20 30 2 4"/>
		<pattern id="leaf" href="#middle" preserveAspectRatio="xMaxYMin slice"/>
	</defs><rect width="16" height="8" fill="url(#leaf)"/></svg>`)
	explicit := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="16" height="8" viewBox="0 0 16 8"><defs>
		<pattern id="expected" patternUnits="userSpaceOnUse" width="4" height="4"
			viewBox="20 30 2 4" preserveAspectRatio="xMaxYMin slice">
			<rect x="20" y="30" width="1" height="1" fill="red"/>
			<rect x="21" y="31" width="1" height="1" fill="blue"/>
		</pattern>
	</defs><rect width="16" height="8" fill="url(#expected)"/></svg>`)
	want, err := Render(explicit, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(explicit effective definition): %v", err) }
	got, err := Render(inherited, Options{Width: 16, Height: 8})
	if err != nil { t.Fatalf("Render(multi-level href definition): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternNegativeViewBoxExtentActsAsUnspecified(t *testing.T) {
	cases := []struct {
		name, viewBox string
	}{
		{name: "negative width", viewBox: "0 0 -4 4"},
		{name: "negative height", viewBox: "0 0 4 -4"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withInvalidViewBox := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4" viewBox="` + tc.viewBox + `">
					<rect width="2" height="2" fill="red"/>
				</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
			</svg>`)
			withoutViewBox := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4">
					<rect width="2" height="2" fill="red"/>
				</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
			</svg>`)
			want, err := Render(withoutViewBox, Options{Width: 8, Height: 4})
			if err != nil { t.Fatalf("Render(without viewBox): %v", err) }
			got, err := Render(withInvalidViewBox, Options{Width: 8, Height: 4})
			if err != nil { t.Fatalf("Render(negative viewBox extent): %v", err) }
			assertUseContextPatternImagesEqual(t, want, got)
		})
	}
}

func TestPatternNegativeViewBoxExtentFallsBackToContextualContentUnits(t *testing.T) {
	withInvalidViewBox := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
			width="4" height="4" viewBox="0 0 -4 4">
			<rect width="0.5" height="0.5" fill="blue"/>
		</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	withoutViewBox := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" patternContentUnits="objectBoundingBox"
			width="4" height="4">
			<rect width="0.5" height="0.5" fill="blue"/>
		</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	want, err := Render(withoutViewBox, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(without viewBox): %v", err) }
	got, err := Render(withInvalidViewBox, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(negative viewBox extent): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}


func TestPatternInvalidPreserveAspectRatioUsesInitialValue(t *testing.T) {
	cases := []struct { name, preserve string }{
		{name: "removed defer keyword", preserve: "defer xMaxYMax slice"},
		{name: "invalid meet-or-slice keyword", preserve: "xMaxYMax stretch"},
		{name: "too many tokens", preserve: "xMaxYMax slice extra"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withInvalidPAR := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
					viewBox="0 0 2 4" preserveAspectRatio="` + tc.preserve + `">
					<rect width="2" height="4" fill="red"/>
				</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
			</svg>`)
			defaultPAR := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
				<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
					viewBox="0 0 2 4">
					<rect width="2" height="4" fill="red"/>
				</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
			</svg>`)
			want, err := Render(defaultPAR, Options{Width: 8, Height: 4})
			if err != nil { t.Fatalf("Render(default preserveAspectRatio): %v", err) }
			got, err := Render(withInvalidPAR, Options{Width: 8, Height: 4})
			if err != nil { t.Fatalf("Render(invalid preserveAspectRatio): %v", err) }
			assertUseContextPatternImagesEqual(t, want, got)
		})
	}
}

func TestPatternPreserveAspectRatioNoneIgnoresMeetOrSlice(t *testing.T) {
	withSlice := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
			viewBox="0 0 2 4" preserveAspectRatio="none slice">
			<rect width="2" height="4" fill="blue"/>
		</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	withoutMode := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
		<defs><pattern id="p" patternUnits="userSpaceOnUse" width="4" height="4"
			viewBox="0 0 2 4" preserveAspectRatio="none">
			<rect width="2" height="4" fill="blue"/>
		</pattern></defs><rect width="8" height="4" fill="url(#p)"/>
	</svg>`)
	want, err := Render(withoutMode, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(none): %v", err) }
	got, err := Render(withSlice, Options{Width: 8, Height: 4})
	if err != nil { t.Fatalf("Render(none slice): %v", err) }
	assertUseContextPatternImagesEqual(t, want, got)
}

// ---- Merged from pattern_href_multilevel_viewbox_content_units_test.go ----

func TestPatternHrefMultiLevelViewBoxOverridesInheritedContentUnits(t *testing.T) {
	src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4" viewBox="0 0 8 4">
		<defs>
			<pattern id="base" patternUnits="userSpaceOnUse" width="4" height="4"
				patternContentUnits="objectBoundingBox">
				<rect width="1" height="2" fill="red"/>
			</pattern>
			<pattern id="middle" href="#base" viewBox="0 0 4 2" preserveAspectRatio="none"/>
			<pattern id="leaf" href="#middle"/>
		</defs>
		<rect width="8" height="4" fill="url(#leaf)"/>
	</svg>`)

	img, err := Render(src, Options{Width: 8, Height: 4})
	if err != nil {
		t.Fatalf("Render failed: %v", err)
	}

	// patternContentUnits comes from the base, while viewBox comes from the
	// middle. The inherited viewBox establishes the child coordinate system,
	// so the 1-unit-wide rectangle stays 1px wide instead of being scaled to
	// the full 4px object-bounding-box tile.
	for _, x := range []int{0, 4} {
		for y := 0; y < 4; y++ {
			got := img.RGBAAt(x, y)
			if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
				t.Errorf("viewBox content should paint the narrow inherited child at (%d,%d), got %#v", x, y, got)
			}
		}
		for _, dx := range []int{1, 2, 3} {
			if got := img.RGBAAt(x+dx, 2); got.A != 0 {
				t.Errorf("inherited patternContentUnits must not scale content under viewBox at (%d,2): %#v", x+dx, got)
			}
		}
	}
}
