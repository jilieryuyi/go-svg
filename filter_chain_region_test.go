package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"strconv"
	"testing"
)

// L2058: a downstream primitive must consume the already clipped named
// intermediate surface, not pixels outside the upstream primitive subregion.
func TestSVGFilterDownstreamPrimitiveReceivesClippedNamedResult(t *testing.T) {
	render := func(input string) *image.RGBA {
		t.Helper()
		inputAttr := ""
		if input != "" {
			inputAttr = ` in="` + input + `"`
		}
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="6">
			<defs><filter id="chain" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="6" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="blue" x="1" y="1" width="2" height="2" result="small"/>
				<feOffset` + inputAttr + ` dx="4" dy="0" x="0" y="0" width="10" height="6"/>
			</filter></defs>
			<rect width="10" height="6" fill="white" filter="url(#chain)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 10, Height: 6})
		if err != nil {
			t.Fatalf("Render(input=%q): %v", input, err)
		}
		return img
	}

	implicit := render("")
	explicit := render("small")
	if implicit.Bounds() != explicit.Bounds() || !bytes.Equal(implicit.Pix, explicit.Pix) {
		t.Fatal("implicit current input and explicit named input produced different rasters")
	}

	for y := 0; y < 6; y++ {
		for x := 0; x < 10; x++ {
			got := explicit.RGBAAt(x, y)
			inside := x >= 5 && x < 7 && y >= 1 && y < 3
			if inside {
				if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
					t.Errorf("translated named-result pixel (%d,%d) = %#v, want opaque blue", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside translated upstream subregion at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

 
// L2059: a second primitive must not expand pixels beyond the clipped
// upstream result merely because the first downstream primitive had a
// larger explicit primitive subregion.
func TestSVGFilterClippedNamedResultSurvivesMultipleDownstreamOperations(t *testing.T) {
	render := func() *image.RGBA {
		t.Helper()
		source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="6">
			<defs><filter id="multi-step" filterUnits="userSpaceOnUse" x="0" y="0" width="14" height="6" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="seed"/>
				<feOffset in="seed" dx="3" dy="0" x="0" y="0" width="14" height="6" result="first-shift"/>
				<feOffset in="first-shift" dx="3" dy="0" x="0" y="0" width="14" height="6"/>
			</filter></defs>
			<rect width="14" height="6" fill="white" filter="url(#multi-step)"/>
		</svg>`)
		img, err := Render(source, Options{Width: 14, Height: 6})
		if err != nil {
			t.Fatalf("Render(two-step filter chain): %v", err)
		}
		return img
	}

	img := render()
	for y := 0; y < 6; y++ {
		for x := 0; x < 14; x++ {
			got := img.RGBAAt(x, y)
			inside := x >= 7 && x < 9 && y >= 1 && y < 3
			if inside {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("two-step translated pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside twice-translated clipped region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

 
// L2060: a two-input primitive combines only the actual clipped input
// surfaces. The disjoint input bounds must remain disjoint in the output;
// the full primitive subregion must not become opaque output by itself.
func TestSVGFilterMultiInputBlendPreservesDisjointInputBounds(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="6">
		<defs><filter id="two-input" filterUnits="userSpaceOnUse" x="0" y="0" width="14" height="6" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
			<feFlood flood-color="lime" x="10" y="1" width="2" height="2" result="right"/>
			<feBlend in="left" in2="right" mode="normal" x="0" y="0" width="14" height="6"/>
		</filter></defs>
		<rect width="14" height="6" fill="white" filter="url(#two-input)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 14, Height: 6})
	if err != nil {
		t.Fatalf("Render(two-input blend): %v", err)
	}

	for y := 0; y < 6; y++ {
		for x := 0; x < 14; x++ {
			got := img.RGBAAt(x, y)
			left := x >= 1 && x < 3 && y >= 1 && y < 3
			right := x >= 10 && x < 12 && y >= 1 && y < 3
			switch {
			case left:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("left blend input at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case right:
				if got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("right blend input at (%d,%d) = %#v, want opaque green", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside both input bounds at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}


// L2067: positive filterRes must preserve disjoint named input subregions
// through feComposite and a downstream two-input feBlend on the public path.
func TestSVGFilterPositiveFilterResPreservesCompositeBlendNamedRegions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="6">
		<defs><filter id="raster-composite-blend" filterUnits="userSpaceOnUse"
			x="0" y="0" width="14" height="6" primitiveUnits="userSpaceOnUse"
			filterRes="28 12" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
			<feFlood flood-color="lime" x="10" y="1" width="2" height="2" result="right"/>
			<feComposite in="left" in2="right" operator="over" result="combined"/>
			<feBlend in="combined" in2="right" mode="screen"/>
		</filter></defs>
		<rect width="14" height="6" fill="white" filter="url(#raster-composite-blend)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 14, Height: 6})
	if err != nil {
		t.Fatalf("Render(filterRes composite/blend chain): %v", err)
	}

	for y := 0; y < 6; y++ {
		for x := 0; x < 14; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case x >= 1 && x < 3 && y >= 1 && y < 3:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("left raster-chain pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case x >= 10 && x < 12 && y >= 1 && y < 3:
				if got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("right raster-chain pixel (%d,%d) = %#v, want opaque green", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside raster-chain input union at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}

// L2061: feComposite's two-input output must follow the selected
// Porter-Duff operator while remaining bounded by the actual input surfaces.
func TestSVGFilterCompositeTwoInputRegionCases(t *testing.T) {
	tests := []struct {
		name        string
		width       int
		firstX      int
		firstW      int
		firstColor  string
		secondX     int
		secondW     int
		secondColor string
		operator    string
		inside      func(x, y int) bool
		want        color.RGBA
	}{
		{
			name: "over unions disjoint inputs",
			width: 14, firstX: 1, firstW: 2, firstColor: "red",
			secondX: 10, secondW: 2, secondColor: "lime", operator: "over",
			inside: func(x, y int) bool { return y >= 1 && y < 3 && ((x >= 1 && x < 3) || (x >= 10 && x < 12)) },
		},
		{
			name: "in keeps only overlapping input area",
			width: 10, firstX: 1, firstW: 4, firstColor: "red",
			secondX: 3, secondW: 4, secondColor: "lime", operator: "in",
			inside: func(x, y int) bool { return x >= 3 && x < 5 && y >= 1 && y < 3 },
			want: color.RGBA{R: 255, A: 255},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="` + strconv.Itoa(tt.width) + `" height="6">
				<defs><filter id="composite-region" filterUnits="userSpaceOnUse" x="0" y="0" width="` + strconv.Itoa(tt.width) + `" height="6" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
					<feFlood flood-color="` + tt.firstColor + `" x="` + strconv.Itoa(tt.firstX) + `" y="1" width="` + strconv.Itoa(tt.firstW) + `" height="2" result="first"/>
					<feFlood flood-color="` + tt.secondColor + `" x="` + strconv.Itoa(tt.secondX) + `" y="1" width="` + strconv.Itoa(tt.secondW) + `" height="2" result="second"/>
					<feComposite in="first" in2="second" operator="` + tt.operator + `" x="0" y="0" width="` + strconv.Itoa(tt.width) + `" height="6"/>
				</filter></defs>
				<rect width="` + strconv.Itoa(tt.width) + `" height="6" fill="white" filter="url(#composite-region)"/>
			</svg>`)
			img, err := Render(source, Options{Width: tt.width, Height: 6})
			if err != nil {
				t.Fatalf("Render(feComposite operator=%s): %v", tt.operator, err)
			}
			for y := 0; y < 6; y++ {
				for x := 0; x < tt.width; x++ {
					got := img.RGBAAt(x, y)
					inside := tt.inside(x, y)
					if !inside {
						if got.A != 0 {
							t.Errorf("pixel outside %s output region at (%d,%d) = %#v, want transparent", tt.operator, x, y, got)
						}
						continue
					}
					if tt.operator == "over" {
						wantRed := x >= tt.firstX && x < tt.firstX+tt.firstW
						if wantRed && (got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240) {
							t.Errorf("source pixel (%d,%d) = %#v, want opaque red", x, y, got)
						}
						if !wantRed && (got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240) {
							t.Errorf("destination pixel (%d,%d) = %#v, want opaque green", x, y, got)
						}
					} else if got != tt.want {
						t.Errorf("intersection pixel (%d,%d) = %#v, want %#v", x, y, got, tt.want)
					}
				}
			}
		})
	}
}


// L2069: positive non-square filterRes must preserve fractional primitive
// subregion clipping at the filter edge on the public Render path. The
// completely disjoint case also verifies that an empty mapped subregion
// contributes no pixels to the final filtered result.
func TestSVGFilterPositiveFilterResFractionalPrimitiveSubregionClipping(t *testing.T) {
	tests := []struct {
		name string
		x, y, width, height string
		wantVisible bool
	}{
		{name: "fractional region clipped at filter edge", x: "-0.5", y: "1.25", width: "3", height: "2.5", wantVisible: true},
		{name: "empty after filter-region intersection", x: "15.25", y: "1.25", width: "2.5", height: "2.5", wantVisible: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="14" height="6">
				<defs><filter id="fractional-filter-res" filterUnits="userSpaceOnUse"
					x="0" y="0" width="14" height="6" primitiveUnits="userSpaceOnUse"
					filterRes="28 12" color-interpolation-filters="sRGB">
					<feFlood flood-color="blue" x="` + tc.x + `" y="` + tc.y + `"
						width="` + tc.width + `" height="` + tc.height + `"/>
				</filter></defs>
				<rect width="14" height="6" fill="white" filter="url(#fractional-filter-res)"/>
			</svg>`)
			img, err := Render(source, Options{Width: 14, Height: 6})
			if err != nil {
				t.Fatalf("Render(fractional filterRes subregion): %v", err)
			}

			visible := false
			for y := 0; y < 6; y++ {
				for x := 0; x < 14; x++ {
					got := img.RGBAAt(x, y)
					if got.A != 0 {
						visible = true
					}
					if tc.wantVisible {
						inside := x >= 0 && x < 3 && y >= 1 && y < 4
						if inside && (got.A == 0 || got.B == 0 || got.R > 15 || got.G > 15) {
							t.Errorf("pixel inside clipped fractional subregion at (%d,%d) = %#v, want non-transparent blue (fractional edge coverage is allowed)", x, y, got)
						}
						if !inside && got.A != 0 {
							t.Errorf("pixel outside clipped fractional subregion at (%d,%d) = %#v, want transparent", x, y, got)
						}
					}
					if !tc.wantVisible && got.A != 0 {
						t.Errorf("pixel in empty mapped subregion case at (%d,%d) = %#v, want transparent", x, y, got)
					}
				}
			}
			if visible != tc.wantVisible {
				t.Fatalf("visible output = %v, want %v", visible, tc.wantVisible)
			}
			if tc.wantVisible {
				center := img.RGBAAt(1, 2)
				if center.B < 240 || center.R > 15 || center.G > 15 || center.A < 240 {
					t.Errorf("interior pixel (1,2) = %#v, want opaque blue", center)
				}
			}
		})
	}
}

func TestSVGFilterResampleFilterResFractionalPrimitiveEdges(t *testing.T) {
	space, err := newSVGFilterRasterSpace(image.Rect(0, 0, 14, 6), 28, 12)
	if err != nil {
		t.Fatalf("newSVGFilterRasterSpace: %v", err)
	}
	raster := image.NewRGBA(space.rasterBounds)
	// The clipped primitive subregion [-0.5,2.5) x [1.25,3.75)
	// maps to raster pixels [0,5) x [2,8) after outward rounding.
	for y := 2; y < 8; y++ {
		for x := 0; x < 5; x++ {
			raster.SetRGBA(x, y, color.RGBA{B: 255, A: 255})
		}
	}
	device := image.NewRGBA(image.Rect(0, 0, 14, 6))
	if err := resampleFilterSurfaceToDevice(device, raster, space); err != nil {
		t.Fatalf("resampleFilterSurfaceToDevice: %v", err)
	}

	// Device pixel centers on the fractional right/bottom edges sample
	// half-covered and quarter-covered raster neighborhoods respectively.
	for _, tc := range []struct {
		name string
		x, y int
		wantAlpha uint8
	}{
		{name: "fully covered interior", x: 1, y: 2, wantAlpha: 255},
		{name: "half covered right edge", x: 2, y: 1, wantAlpha: 128},
		{name: "quarter covered bottom-right corner", x: 2, y: 3, wantAlpha: 64},
		{name: "outside right edge", x: 3, y: 2, wantAlpha: 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := device.RGBAAt(tc.x, tc.y)
			if delta := int(got.A) - int(tc.wantAlpha); delta < -1 || delta > 1 {
				t.Errorf("alpha at (%d,%d) = %d, want %d ±1", tc.x, tc.y, got.A, tc.wantAlpha)
			}
			if got.A != 0 && (got.R != 0 || got.G != 0 || got.B != got.A) {
				t.Errorf("premultiplied blue sample at (%d,%d) = %#v", tc.x, tc.y, got)
			}
		})
	}
}


// L2075: overlapping opaque inputs must exercise the actual screen blend,
// not only preserve disjoint named regions through the filter raster chain.
func TestSVGFilterResampleCompositeBlendScreenOverlap(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs><filter id="raster-screen-overlap" filterUnits="userSpaceOnUse"
			x="0" y="0" width="6" height="4" primitiveUnits="userSpaceOnUse"
			filterRes="12 8" color-interpolation-filters="sRGB">
			<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
			<feFlood flood-color="lime" x="2" y="1" width="2" height="2" result="right"/>
			<feComposite in="left" in2="right" operator="over" result="combined"/>
			<feBlend in="combined" in2="right" mode="screen"/>
		</filter></defs>
		<rect width="6" height="4" fill="white" filter="url(#raster-screen-overlap)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 6, Height: 4})
	if err != nil {
		t.Fatalf("Render(filterRes overlapping screen blend): %v", err)
	}

	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			switch {
			case y >= 1 && y < 3 && x == 1:
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("left-only pixel (%d,%d) = %#v, want opaque red", x, y, got)
				}
			case y >= 1 && y < 3 && x == 2:
				if got.R < 240 || got.G < 240 || got.B > 15 || got.A < 240 {
					t.Errorf("overlap screen pixel (%d,%d) = %#v, want opaque yellow", x, y, got)
				}
			case y >= 1 && y < 3 && x == 3:
				if got.G < 240 || got.R > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("right-only pixel (%d,%d) = %#v, want opaque green", x, y, got)
				}
			default:
				if got.A != 0 {
					t.Errorf("pixel outside blend input union at (%d,%d) = %#v, want transparent", x, y, got)
				}
			}
		}
	}
}


// L2077: feBlend defaults to linearRGB; a mid-gray screen blend distinguishes
// that default from an explicit sRGB blend (which would produce about 191).
func TestSVGFilterResampleCompositeBlendDefaultLinearRGB(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs><filter id="raster-screen-linear-default" filterUnits="userSpaceOnUse"
			x="0" y="0" width="6" height="4" primitiveUnits="userSpaceOnUse"
			filterRes="12 8">
			<feFlood flood-color="#808080" x="1" y="1" width="2" height="2" result="first"/>
			<feFlood flood-color="#808080" x="1" y="1" width="2" height="2" result="second"/>
			<feBlend in="first" in2="second" mode="screen"/>
		</filter></defs>
		<rect width="6" height="4" fill="white" filter="url(#raster-screen-linear-default)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 6, Height: 4})
	if err != nil {
		t.Fatalf("Render(default linearRGB filterRes screen blend): %v", err)
	}

	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			if x >= 1 && x < 3 && y >= 1 && y < 3 {
				// sRGB 128 -> linear 0.21586; screen -> 0.38513;
				// convert back to sRGB -> approximately 167.
				for channel, value := range []uint8{got.R, got.G, got.B} {
					if value < 165 || value > 169 {
						t.Errorf("default linearRGB screen channel %d at (%d,%d) = %d, want approximately 167", channel, x, y, value)
					}
				}
				if got.A < 250 {
					t.Errorf("default linearRGB screen alpha at (%d,%d) = %d, want opaque", x, y, got.A)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside linearRGB blend region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}


// L2080: exercise the default linearRGB blend with translucent inputs so the
// premultiplied blend equation and the resulting union alpha are both covered.
func TestSVGFilterResampleCompositeBlendDefaultLinearRGBAlpha(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs><filter id="raster-screen-linear-alpha" filterUnits="userSpaceOnUse"
			x="0" y="0" width="6" height="4" primitiveUnits="userSpaceOnUse"
			filterRes="12 8">
			<feFlood flood-color="#808080" flood-opacity="0.5" x="1" y="1" width="2" height="2" result="first"/>
			<feFlood flood-color="#808080" flood-opacity="0.5" x="1" y="1" width="2" height="2" result="second"/>
			<feBlend in="first" in2="second" mode="screen"/>
		</filter></defs>
		<rect width="6" height="4" fill="white" filter="url(#raster-screen-linear-alpha)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 6, Height: 4})
	if err != nil {
		t.Fatalf("Render(translucent default linearRGB filterRes screen blend): %v", err)
	}

	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			if x >= 1 && x < 3 && y >= 1 && y < 3 {
				// For two 50%-alpha 128/255 gray inputs, the premultiplied
				// linearRGB screen result has alpha 0.75 and straight sRGB
				// channels approximately 142 (stored premultiplied in image.RGBA as approximately 107).
				if got.A < 190 || got.A > 192 {
					t.Errorf("default linearRGB screen alpha at (%d,%d) = %d, want approximately 191", x, y, got.A)
				}
				for channel, value := range []uint8{got.R, got.G, got.B} {
					if value < 105 || value > 109 {
						t.Errorf("default linearRGB translucent screen premultiplied channel %d at (%d,%d) = %d, want approximately 107", channel, x, y, value)
					}
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside translucent linearRGB blend region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}


// L2083: a primitive-level color-interpolation-filters value overrides the
// inherited filter-level sRGB value for that primitive's blend operation.
func TestSVGFilterBlendPrimitiveColorInterpolationOverridesFilter(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs><filter id="primitive-linear-overrides-filter-srgb" filterUnits="userSpaceOnUse"
			x="0" y="0" width="6" height="4" primitiveUnits="userSpaceOnUse"
			filterRes="12 8" color-interpolation-filters="sRGB">
			<feFlood flood-color="#808080" x="1" y="1" width="2" height="2" result="first"/>
			<feFlood flood-color="#808080" x="1" y="1" width="2" height="2" result="second"/>
			<feBlend in="first" in2="second" mode="screen" color-interpolation-filters="linearRGB"/>
		</filter></defs>
		<rect width="6" height="4" fill="white" filter="url(#primitive-linear-overrides-filter-srgb)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 6, Height: 4})
	if err != nil {
		t.Fatalf("Render(primitive linearRGB override of filter sRGB): %v", err)
	}

	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			if x >= 1 && x < 3 && y >= 1 && y < 3 {
				// Primitive linearRGB must win over filter sRGB: screen(128,128)
				// is approximately 167 in encoded sRGB, not approximately 191.
				for channel, value := range []uint8{got.R, got.G, got.B} {
					if value < 165 || value > 169 {
						t.Errorf("primitive linearRGB override channel %d at (%d,%d) = %d, want approximately 167", channel, x, y, value)
					}
				}
				if got.A < 250 {
					t.Errorf("primitive linearRGB override alpha at (%d,%d) = %d, want opaque", x, y, got.A)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside primitive override blend region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

// L2084: a primitive-level sRGB value must also override an inherited
// filter-level linearRGB value. This is the converse of L2083 and guards
// both directions of the cascade rather than only one precedence example.
func TestSVGFilterBlendPrimitiveSRGBOverridesFilterLinearRGB(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs><filter id="primitive-srgb-overrides-filter-linear" filterUnits="userSpaceOnUse"
			x="0" y="0" width="6" height="4" primitiveUnits="userSpaceOnUse"
			filterRes="12 8" color-interpolation-filters="linearRGB">
			<feFlood flood-color="#808080" x="1" y="1" width="2" height="2" result="first"/>
			<feFlood flood-color="#808080" x="1" y="1" width="2" height="2" result="second"/>
			<feBlend in="first" in2="second" mode="screen" color-interpolation-filters="sRGB"/>
		</filter></defs>
		<rect width="6" height="4" fill="white" filter="url(#primitive-srgb-overrides-filter-linear)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 6, Height: 4})
	if err != nil {
		t.Fatalf("Render(primitive sRGB override of filter linearRGB): %v", err)
	}

	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			if x >= 1 && x < 3 && y >= 1 && y < 3 {
				// sRGB-space screen(128,128) is approximately 192;
				// inherited linearRGB would instead produce approximately 167.
				for channel, value := range []uint8{got.R, got.G, got.B} {
					if value < 190 || value > 193 {
						t.Errorf("primitive sRGB override channel %d at (%d,%d) = %d, want approximately 192", channel, x, y, value)
					}
				}
				if got.A < 250 {
					t.Errorf("primitive sRGB override alpha at (%d,%d) = %d, want opaque", x, y, got.A)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside primitive override region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}


// L2584: the integer allocation bounds may be outward-rounded, but final
// filter compositing must test pixel centers against the exact fractional
// transformed filter region.
func TestSVGFilterRegionClipUsesFractionalPixelCenters(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{
			"x": "1", "y": "1", "width": "2", "height": "2",
		},
	}
	for _, tc := range []struct {
		name  string
		attrs map[string]string
	}{
		{
			name: "objectBoundingBox defaults",
			attrs: map[string]string{},
		},
		{
			name: "userSpaceOnUse fractional bounds",
			attrs: map[string]string{
				"filterUnits": "userSpaceOnUse",
				"x": "0.8", "y": "0.8", "width": "2.4", "height": "2.4",
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			filter := &svgNode{name: "filter", attrs: tc.attrs}
			region, clip, err := svgFilterRegionWithClip(
				image.Rect(0, 0, 4, 4), target, filter, identity(), nil, 4, 4,
			)
			if err != nil {
				t.Fatalf("resolve fractional filter region: %v", err)
			}
			if want := image.Rect(0, 0, 4, 4); region != want {
				t.Fatalf("allocation region = %v, want outward-rounded bounds %v", region, want)
			}
			if clip == nil {
				t.Fatal("fractional filter region did not provide a pixel-center clip")
			}
			for _, sample := range []struct {
				x, y int
				want bool
			}{
				{x: 0, y: 1, want: false}, // center x=0.5 is left of 0.8
				{x: 1, y: 1, want: true},
				{x: 2, y: 2, want: true},
				{x: 3, y: 1, want: false}, // center x=3.5 is beyond 3.2
				{x: 1, y: 3, want: false}, // center y=3.5 is beyond 3.2
			} {
				if got := clip(float64(sample.x)+0.5, float64(sample.y)+0.5); got != sample.want {
					t.Errorf("filter-region clip at pixel (%d,%d) = %v, want %v", sample.x, sample.y, got, sample.want)
				}
			}
		})
	}
}


// L2585: exact filter-region clipping must remain correct under composed
// rotation and shear, not just axis-aligned transforms.
func TestSVGFilterRegionClipUsesInverseComposedTransform(t *testing.T) {
	target := &svgNode{
		name: "rect",
		attrs: map[string]string{"x": "0", "y": "0", "width": "4", "height": "4"},
	}
	filter := &svgNode{name: "filter", attrs: map[string]string{
		"filterUnits": "userSpaceOnUse",
		"x": "1", "y": "1", "width": "2", "height": "2",
	}}
	for _, tc := range []struct {
		name string
		transform matrix
		insideX, insideY float64
		outsideX, outsideY float64
	}{
		{
			name: "rotation",
			transform: matrix{a: 0, b: 1, c: -1, d: 0, e: 4, f: 0},
			insideX: 1.5, insideY: 1.5,
			outsideX: 0.5, outsideY: 1.5,
		},
		{
			name: "shear",
			transform: matrix{a: 1, b: 0.5, c: 0.5, d: 1, e: 0, f: 0},
			insideX: 2.25, insideY: 2.25,
			outsideX: 0.25, outsideY: 2.25,
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			_, clip, err := svgFilterRegionWithClip(
				image.Rect(0, 0, 8, 8), target, filter, tc.transform, nil, 8, 8,
			)
			if err != nil {
				t.Fatalf("resolve transformed filter region: %v", err)
			}
			if clip == nil {
				t.Fatal("transformed filter region did not provide a clip")
			}
			if !clip(tc.insideX, tc.insideY) {
				t.Errorf("transformed inside sample (%g,%g) was rejected", tc.insideX, tc.insideY)
			}
			if clip(tc.outsideX, tc.outsideY) {
				t.Errorf("transformed outside sample (%g,%g) was accepted", tc.outsideX, tc.outsideY)
			}
		})
	}
}


// L2586: verify the exact fractional filter region at the final renderer
// output, not only through the region predicate in isolation.
func TestSVGFilterFractionalRegionClipsFloodOutputAtPixelCenters(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<filter id="fractional-region" filterUnits="userSpaceOnUse"
				x="0.8" y="0.8" width="2.4" height="2.4">
				<feFlood flood-color="#ff0000"/>
			</filter>
		</defs>
		<rect x="1" y="1" width="2" height="2"
			fill="#0000ff" filter="url(#fractional-region)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render(fractional filter region): %v", err)
	}
	for _, sample := range []struct {
		x, y int
		want color.RGBA
	}{
		{x: 0, y: 1, want: color.RGBA{}},
		{x: 1, y: 1, want: color.RGBA{R: 255, A: 255}},
		{x: 2, y: 2, want: color.RGBA{R: 255, A: 255}},
		{x: 3, y: 1, want: color.RGBA{}},
		{x: 1, y: 3, want: color.RGBA{}},
	} {
		if got := img.RGBAAt(sample.x, sample.y); got != sample.want {
			t.Errorf("fractional filter output at (%d,%d) = %#v, want %#v",
				sample.x, sample.y, got, sample.want)
		}
	}
}


// L2587: verify final output clipping after the filter region is transformed
// together with its target; this guards against clipping in the wrong space.
func TestSVGFilterFractionalRegionClipsRenderedOutputAfterRotation(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="4" height="4">
		<defs>
			<filter id="fractional-region" filterUnits="userSpaceOnUse"
				x="0.8" y="0.8" width="2.4" height="2.4">
				<feFlood flood-color="#ff0000"/>
			</filter>
		</defs>
		<rect x="1" y="1" width="2" height="2"
			transform="matrix(0 1 -1 0 4 0)"
			fill="#0000ff" filter="url(#fractional-region)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 4, Height: 4})
	if err != nil {
		t.Fatalf("Render(rotated fractional filter region): %v", err)
	}
	for _, sample := range []struct {
		x, y int
		want color.RGBA
	}{
		{x: 0, y: 1, want: color.RGBA{}},
		{x: 1, y: 1, want: color.RGBA{R: 255, A: 255}},
		{x: 2, y: 2, want: color.RGBA{R: 255, A: 255}},
		{x: 3, y: 1, want: color.RGBA{}},
		{x: 1, y: 3, want: color.RGBA{}},
	} {
		if got := img.RGBAAt(sample.x, sample.y); got != sample.want {
			t.Errorf("rotated fractional filter output at (%d,%d) = %#v, want %#v",
				sample.x, sample.y, got, sample.want)
		}
	}
}
