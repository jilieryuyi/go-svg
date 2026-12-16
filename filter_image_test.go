package svg2image

import (
	"bytes"
	"image"
	"image/color"
	"strings"
	"testing"
)

func TestDrawFilterRasterPreserveAspectRatioModes(t *testing.T) {
	src := image.NewRGBA(image.Rect(5, 7, 7, 8))
	src.Set(5, 7, color.RGBA{R: 255, A: 255})
	src.Set(6, 7, color.RGBA{B: 255, A: 255})

	tests := []struct {
		name       string
		preserve   string
		redPoint   image.Point
		bluePoint  image.Point
		emptyPoint image.Point
	}{
		{
			name:       "none stretches independently",
			preserve:   "none",
			redPoint:   image.Pt(10, 20),
			bluePoint:  image.Pt(13, 23),
			emptyPoint: image.Pt(-1, -1),
		},
		{
			name:       "default meet centers content",
			preserve:   "",
			redPoint:   image.Pt(10, 21),
			bluePoint:  image.Pt(13, 22),
			emptyPoint: image.Pt(10, 20),
		},
		{
			name:       "slice crops centered content",
			preserve:   "xMidYMid slice",
			redPoint:   image.Pt(10, 21),
			bluePoint:  image.Pt(13, 22),
			emptyPoint: image.Pt(-1, -1),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(10, 20, 14, 24))
			// A reused destination must not leak old pixels into letterboxed
			// areas that the raster image does not cover.
			for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
				for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
					dst.Set(x, y, color.RGBA{R: 17, G: 23, B: 31, A: 255})
				}
			}
			if err := drawFilterRaster(dst, src, dst.Bounds(), tt.preserve); err != nil {
				t.Fatal(err)
			}

			if tt.redPoint.In(dst.Bounds()) {
				if got := dst.RGBAAt(tt.redPoint.X, tt.redPoint.Y); got.R != 255 || got.G != 0 || got.B != 0 || got.A != 255 {
					t.Fatalf("red sample at %v = %#v", tt.redPoint, got)
				}
			}
			if tt.bluePoint.In(dst.Bounds()) {
				if got := dst.RGBAAt(tt.bluePoint.X, tt.bluePoint.Y); got.R != 0 || got.G != 0 || got.B != 255 || got.A != 255 {
					t.Fatalf("blue sample at %v = %#v", tt.bluePoint, got)
				}
			}
			if tt.emptyPoint.In(dst.Bounds()) {
				if got := dst.RGBAAt(tt.emptyPoint.X, tt.emptyPoint.Y); got.A != 0 {
					t.Fatalf("letterbox sample at %v = %#v, want transparent", tt.emptyPoint, got)
				}
			}
		})
	}
}

func TestDrawFilterRasterRejectsInvalidPreserveAspectRatioWithoutMutatingDestination(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))

	for _, value := range []string{"xBogusYMid meet", "xMidYMid stretch", "defer"} {
		t.Run(value, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
			for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
				for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
					dst.Set(x, y, color.RGBA{R: 17, G: 23, B: 31, A: 255})
				}
			}
			before := append([]byte(nil), dst.Pix...)
			if err := drawFilterRaster(dst, src, dst.Bounds(), value); err == nil {
				t.Fatalf("drawFilterRaster(%q) succeeded, want validation error", value)
			}
			if !bytes.Equal(dst.Pix, before) {
				t.Fatalf("drawFilterRaster(%q) mutated destination on validation error", value)
			}
		})
	}
}

func TestDrawFilterRasterOnlyReplacesPrimitiveRegion(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 1, 1))
	src.Set(0, 0, color.RGBA{R: 255, G: 255, B: 255, A: 255})
	dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			dst.Set(x, y, color.RGBA{R: 17, G: 23, B: 31, A: 255})
		}
	}

	region := image.Rect(1, 1, 3, 3)
	if err := drawFilterRaster(dst, src, region, "none"); err != nil {
		t.Fatal(err)
	}
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			got := dst.RGBAAt(x, y)
			if image.Pt(x, y).In(region) {
				if got != (color.RGBA{R: 255, G: 255, B: 255, A: 255}) {
					t.Fatalf("pixel inside primitive region at (%d,%d) = %#v, want opaque white", x, y, got)
				}
			} else if got != (color.RGBA{R: 17, G: 23, B: 31, A: 255}) {
				t.Fatalf("pixel outside primitive region at (%d,%d) = %#v, want unchanged sentinel", x, y, got)
			}
		}
	}
}

func TestDrawFilterRasterPreservesAliasedSource(t *testing.T) {
	surface := image.NewRGBA(image.Rect(0, 0, 2, 2))
	want := []color.RGBA{
		{R: 255, A: 255}, {G: 255, A: 255},
		{B: 255, A: 255}, {R: 255, G: 255, A: 255},
	}
	for i, c := range want {
		x, y := i%2, i/2
		surface.SetRGBA(x, y, c)
	}

	if err := drawFilterRaster(surface, surface, surface.Bounds(), "none"); err != nil {
		t.Fatal(err)
	}
	for i, expected := range want {
		x, y := i%2, i/2
		if got := surface.RGBAAt(x, y); got != expected {
			t.Errorf("pixel (%d,%d) = %#v, want %#v", x, y, got, expected)
		}
	}
}

func TestDrawFilterRasterPreservesOverlappingSubImageSource(t *testing.T) {
	surface := image.NewRGBA(image.Rect(0, 0, 4, 2))
	source := surface.SubImage(image.Rect(0, 0, 2, 2)).(*image.RGBA)
	want := []color.RGBA{
		{R: 255, A: 255}, {G: 255, A: 255},
		{B: 255, A: 255}, {R: 255, G: 255, B: 255, A: 255},
	}
	for i, c := range want {
		source.SetRGBA(i%2, i/2, c)
	}

	if source == surface {
		t.Fatal("fixture must use distinct RGBA views")
	}
	if err := drawFilterRaster(surface, source, surface.Bounds(), "none"); err != nil {
		t.Fatal(err)
	}
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			expected := want[y*2+x/2]
			if got := surface.RGBAAt(x, y); got != expected {
				t.Errorf("pixel (%d,%d) = %#v, want %#v", x, y, got, expected)
			}
		}
	}
}


func TestDrawFilterRasterValidatesPreserveAspectRatioForEmptyInputs(t *testing.T) {
	invalid := "xBogusYMid meet"
	tests := []struct {
		name   string
		dst    *image.RGBA
		src    image.Image
		region image.Rectangle
	}{
		{
			name:   "empty destination region",
			dst:    image.NewRGBA(image.Rect(0, 0, 2, 2)),
			src:    image.NewRGBA(image.Rect(0, 0, 1, 1)),
			region: image.Rect(3, 3, 4, 4),
		},
		{
			name:   "empty source bounds",
			dst:    image.NewRGBA(image.Rect(0, 0, 2, 2)),
			src:    image.NewRGBA(image.Rectangle{}),
			region: image.Rect(0, 0, 2, 2),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if err := drawFilterRaster(tc.dst, tc.src, tc.region, invalid); err == nil {
				t.Fatalf("drawFilterRaster with %s accepted invalid preserveAspectRatio %q", tc.name, invalid)
			}
		})
	}
}


func TestDrawFilterRasterNoneIgnoresMeetOrSlice(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 2; x++ {
			src.Set(x, y, color.RGBA{R: 240, G: 20, B: 30, A: 255})
		}
	}
	render := func(value string) *image.RGBA {
		t.Helper()
		dst := image.NewRGBA(image.Rect(0, 0, 4, 2))
		if err := drawFilterRaster(dst, src, dst.Bounds(), value); err != nil {
			t.Fatalf("drawFilterRaster(%q) error = %v", value, err)
		}
		return dst
	}
	want := render("none")
	for _, value := range []string{"none meet", "none slice"} {
		if got := render(value); !bytes.Equal(got.Pix, want.Pix) {
			t.Fatalf("feImage preserveAspectRatio=%q differs from none", value)
		}
	}
}


func TestDrawFilterRasterIgnoresLegacyDeferPrefix(t *testing.T) {
	src := image.NewRGBA(image.Rect(0, 0, 2, 1))
	src.Set(0, 0, color.RGBA{R: 255, A: 255})
	src.Set(1, 0, color.RGBA{B: 255, A: 255})
	render := func(value string) *image.RGBA {
		t.Helper()
		dst := image.NewRGBA(image.Rect(0, 0, 4, 4))
		if err := drawFilterRaster(dst, src, dst.Bounds(), value); err != nil {
			t.Fatalf("drawFilterRaster(%q) error = %v", value, err)
		}
		return dst
	}
	want := render("xMidYMid meet")
	got := render("defer xMidYMid meet")
	if !bytes.Equal(got.Pix, want.Pix) {
		t.Fatal("feImage defer prefix must not alter raster fitting")
	}
}

// SVG data URI schemes are case-insensitive. Keep feImage execution aligned
// with validation so an uppercase DATA: scheme is decoded as an image rather
// than misclassified as a same-document fragment.
func TestSVGFilterFeImageAcceptsCaseInsensitiveDataScheme(t *testing.T) {
	uri := embeddedPNG(t)
	for _, scheme := range []string{"data:", "DATA:", "DaTa:"} {
		t.Run(scheme, func(t *testing.T) {
			imageURI := scheme + strings.TrimPrefix(uri, "data:")
			src := []byte(`<svg xmlns="http://www.w3.org/2000/svg" width="2" height="2">
				<defs><filter id="f"><feImage href="` + imageURI + `" x="0" y="0" width="2" height="2" preserveAspectRatio="none"/></filter></defs>
				<rect width="2" height="2" filter="url(#f)"/>
			</svg>`)
			opts := DefaultOptions()
			opts.Width, opts.Height = 2, 2
			img, err := Render(src, opts)
			if err != nil {
				t.Fatalf("Render() error = %v", err)
			}
			got := color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA)
			if got.R < 200 || got.G > 60 || got.B > 70 || got.A < 240 {
				t.Fatalf("feImage pixel = %#v, want opaque embedded red", got)
			}
		})
	}
}
