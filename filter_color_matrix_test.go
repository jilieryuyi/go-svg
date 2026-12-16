package svg2image

import (
	"fmt"
	"image"
	"reflect"
	"strings"
	"testing"
)

// --- Consolidated from filter_color_matrix_alpha_test.go ---
func TestApplyColorMatrixRePremultipliesAfterAlphaMatrix(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	// 50%-opaque straight RGB (200, 100, 50), stored premultiplied.
	src.Pix[0], src.Pix[1], src.Pix[2], src.Pix[3] = 100, 50, 25, 128
	values := []float64{
		1, 0, 0, 0, 0,
		0, 1, 0, 0, 0,
		0, 0, 1, 0, 0,
		0, 0, 0, 0.5, 0,
	}
	dst := image.NewRGBA(src.Bounds())
	applyColorMatrix(dst, src, "matrix", values)

	want := [4]uint8{50, 25, 13, 64}
	for i, value := range want {
		if got := dst.Pix[i]; got != value {
			t.Fatalf("output channel %d = %d, want %d (pixel %v)", i, got, value, dst.Pix[:4])
		}
	}
}

func TestApplyColorMatrixDoesNotExposeTransparentRGBOffsets(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	values := []float64{
		1, 0, 0, 0, 0.5,
		0, 1, 0, 0, 0.25,
		0, 0, 1, 0, 0.75,
		0, 0, 0, 1, 0,
	}
	dst := image.NewRGBA(src.Bounds())
	applyColorMatrix(dst, src, "matrix", values)

	if got := dst.Pix[:4]; got[0] != 0 || got[1] != 0 || got[2] != 0 || got[3] != 0 {
		t.Fatalf("transparent input produced non-transparent output: %v", got)
	}
}

// --- Consolidated from filter_color_matrix_component_transfer_subregion_render_test.go ---
// This fixture deliberately overlaps the two primitive subregions by one
// pixel. It exercises primitive output clipping, named-result lookup, and
// color-space conversion between feColorMatrix and feComponentTransfer.
func TestSVGFilterColorMatrixComponentTransferNamedChainIntersectsPrimitiveSubregions(t *testing.T) {
	source := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="10" height="8">
		<defs><filter id="f" filterUnits="userSpaceOnUse" x="0" y="0" width="10" height="8"
			primitiveUnits="userSpaceOnUse" color-interpolation-filters="linearRGB">
			<feColorMatrix type="saturate" values="0" x="4" y="0" width="2" height="8"
				result="linearGray"/>
			<feComponentTransfer in="linearGray" x="5" y="0" width="2" height="8">
				<feFuncG type="linear" slope="0.5" intercept="0"/>
			</feComponentTransfer>
		</filter></defs>
		<rect width="10" height="8" fill="red" filter="url(#f)"/>
	</svg>`)
	img, err := Render(source, Options{Width: 10, Height: 8})
	if err != nil {
		t.Fatalf("Render color-matrix/component-transfer subregion chain: %v", err)
	}

	for y := 0; y < 8; y++ {
		for x := 0; x < 10; x++ {
			got := img.RGBAAt(x, y)
			if x == 5 {
				// Saturation zero maps linear red to Rec.709 gray. The second
				// primitive halves only linear-light green before sRGB encoding.
				if got.R < 121 || got.R > 133 || got.G < 85 || got.G > 98 ||
					got.B < 121 || got.B > 133 || got.A < 240 {
					t.Fatalf("overlap pixel (%d,%d) = %#v, want approximately (127,91,127,255)", x, y, got)
				}
			} else if got.A != 0 {
				t.Fatalf("pixel (%d,%d) = %#v, want transparent outside the intersection of primitive subregions", x, y, got)
			}
		}
	}
}

// --- Consolidated from filter_color_matrix_number_list_test.go ---
func TestParseColorMatrixValuesUsesSVGNumberListGrammar(t *testing.T) {
	tests := []struct {
		name string
		raw  string
		want []float64
	}{
		{
			name: "comma whitespace and adjacent signed values",
			raw:  "1, 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1-0",
			want: []float64{1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0},
		},
		{
			name: "exponent and leading decimal values",
			raw:  "1e0 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 .0",
			want: []float64{1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseColorMatrixValues("matrix", tt.raw)
			if err != nil {
				t.Fatalf("parseColorMatrixValues: %v", err)
			}
			if !reflect.DeepEqual(got, tt.want) {
				t.Fatalf("values = %#v, want %#v", got, tt.want)
			}
		})
	}
}

func TestParseColorMatrixValuesRejectsMalformedSVGNumberLists(t *testing.T) {
	for _, raw := range []string{
		",1 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 0",
		"1 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 0,",
		"1,,0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 0",
		"1 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1x0",
		"1 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 0 0",
		"1 0 0 0 0 0 1 0 0 0 0 0 1 0 0 0 0 0 1 0\u00a0",
	} {
		t.Run(raw, func(t *testing.T) {
			if _, err := parseColorMatrixValues("matrix", raw); err == nil {
				t.Fatalf("expected malformed number list to be rejected: %q", raw)
			}
		})
	}
}

func TestParseColorMatrixValuesRetainsEmptyValueDefaults(t *testing.T) {
	matrix, err := parseColorMatrixValues("matrix", "")
	if err != nil {
		t.Fatalf("empty matrix should use identity default: %v", err)
	}
	if len(matrix) != 20 || matrix[0] != 1 || matrix[6] != 1 || matrix[12] != 1 || matrix[18] != 1 {
		t.Fatalf("unexpected default matrix: %#v", matrix)
	}
	saturate, err := parseColorMatrixValues("saturate", "  ")
	if err != nil || !reflect.DeepEqual(saturate, []float64{1}) {
		t.Fatalf("empty saturate default = %#v, err %v", saturate, err)
	}
	if _, err := parseColorMatrixValues("matrix", strings.Repeat("0 ", 21)); err == nil {
		t.Fatal("expected matrix with more than 20 values to be rejected")
	}
}

// --- Consolidated from filter_color_matrix_public_render_pixel_matrix_test.go ---
// Fixed sRGB pixels exercise the four normative feColorMatrix types through
// the public API. The matrix case also uses comma/whitespace-separated values
// to cover the SVG number-list grammar at the rendering boundary.
func TestSVGFeColorMatrixTypesPublicRenderPixelMatrix(t *testing.T) {
	tests := []struct {
		name   string
		attrs  string
		want   [4]uint8
	}{
		{
			name:  "matrix channel permutation",
			attrs: `type="matrix" values="0,1,0,0,0 0,0,1,0,0 1,0,0,0,0 0,0,0,1,0"`,
			want:  [4]uint8{77, 26, 204, 255},
		},
		{
			name:  "saturate zero",
			attrs: `type="saturate" values="0"`,
			want:  [4]uint8{100, 100, 100, 255},
		},
		{
			name:  "hue rotate ninety degrees",
			attrs: `type="hueRotate" values="90"`,
			want:  [4]uint8{26, 133, 0, 255},
		},
		{
			name:  "luminance to alpha",
			attrs: `type="luminanceToAlpha"`,
			want:  [4]uint8{0, 0, 0, 100},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			svg := fmt.Sprintf(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
				<defs><filter id="f" color-interpolation-filters="sRGB">
					<feColorMatrix %s/>
				</filter></defs>
				<rect width="1" height="1" fill="#cc4d1a" filter="url(#f)"/>
			</svg>`, tc.attrs)
			img, err := Render([]byte(svg), Options{Width: 1, Height: 1})
			if err != nil {
				t.Fatalf("Render rejected valid feColorMatrix %s: %v", tc.name, err)
			}
			got := img.RGBAAt(0, 0)
			pixel := [4]uint8{got.R, got.G, got.B, got.A}
			for channel, want := range tc.want {
				if pixel[channel] != want {
					t.Errorf("%s channel %d = %d, want %d; pixel=%v", tc.name, channel, pixel[channel], want, pixel)
				}
			}
		})
	}
}

func TestSVGFeColorMatrixPublicRenderAlphaPremultiplication(t *testing.T) {
	svg := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="1" height="1">
		<defs><filter id="f" color-interpolation-filters="sRGB">
			<feColorMatrix type="matrix" values="
				1 0 0 0 0
				0 1 0 0 0
				0 0 1 0 0
				0 0 0 0.5 0"/>
		</filter></defs>
		<rect width="1" height="1" fill="#cc4d1a" filter="url(#f)"/>
	</svg>`)
	img, err := Render(svg, Options{Width: 1, Height: 1})
	if err != nil {
		t.Fatalf("Render rejected alpha matrix: %v", err)
	}
	got := img.RGBAAt(0, 0)
	want := [4]uint8{102, 39, 13, 128}
	pixel := [4]uint8{got.R, got.G, got.B, got.A}
	for channel, value := range want {
		if pixel[channel] != value {
			t.Errorf("alpha matrix channel %d = %d, want %d; pixel=%v", channel, pixel[channel], value, pixel)
		}
	}
}

// --- Consolidated from filter_color_space_arithmetic_edge_test.go ---
func TestConvertFilterSurfaceColorSpacePreservesTransparentRGB(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	destination := image.NewRGBA(source.Bounds())
	copy(source.Pix, []byte{128, 64, 32, 0})

	convertFilterSurfaceColorSpace(destination, source, true)
	want := []uint8{55, 13, 4, 0}
	for channel := range want {
		if got := destination.Pix[channel]; got != want[channel] {
			t.Errorf("linear channel %d = %d, want %d", channel, got, want[channel])
		}
	}
	if destination.Pix[3] != 0 {
		t.Fatalf("alpha = %d, want zero", destination.Pix[3])
	}

	convertFilterSurfaceColorSpace(destination, destination, false)
	for channel, expected := range []uint8{128, 64, 32} {
		got := destination.Pix[channel]
		delta := int(got) - int(expected)
		if delta < -2 || delta > 2 {
			t.Errorf("round-trip sRGB channel %d = %d, want %d (+/-2)", channel, got, expected)
		}
	}
	if destination.Pix[3] != 0 {
		t.Errorf("round-trip alpha = %d, want zero", destination.Pix[3])
	}
}

func TestConvertFilterSurfaceColorSpacePreservesArithmeticRGBAboveAlpha(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 1, 1))
	destination := image.NewRGBA(source.Bounds())
	// Arithmetic feComposite is component-wise: RGB is intentionally greater
	// than alpha and must not be premultiplied/clamped before color conversion.
	copy(source.Pix, []byte{160, 144, 136, 128})

	convertFilterSurfaceColorSpace(destination, source, true)
	if destination.Pix[0] <= destination.Pix[3] {
		t.Errorf("linear red %d was clamped to alpha %d", destination.Pix[0], destination.Pix[3])
	}
	if destination.Pix[3] != 128 {
		t.Errorf("linear alpha = %d, want unchanged 128", destination.Pix[3])
	}

	convertFilterSurfaceColorSpace(destination, destination, false)
	for channel, expected := range []uint8{160, 144, 136} {
		if got := destination.Pix[channel]; got != expected {
			delta := int(got) - int(expected)
			if delta < -1 || delta > 1 {
				t.Errorf("round-trip sRGB channel %d = %d, want %d (+/-1)", channel, got, expected)
			}
		}
	}
	if destination.Pix[0] <= destination.Pix[3] {
		t.Errorf("round-trip red %d was clamped to alpha %d", destination.Pix[0], destination.Pix[3])
	}
}
