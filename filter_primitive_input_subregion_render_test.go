package svg2image

import (
	"image"
	"math"
	"image/color"
	"testing"
)

func TestSVGFilterMergePreservesMultipleNamedInputSubregions(t *testing.T) {
 source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
  <defs>
   <filter id="merge" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse">
    <feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
    <feFlood flood-color="blue" x="5" y="1" width="2" height="2" result="right"/>
    <feMerge>
     <feMergeNode in="left"/>
     <feMergeNode in="right"/>
    </feMerge>
   </filter>
  </defs>
  <rect width="8" height="5" fill="green" filter="url(#merge)"/>
 </svg>`
 img, err := Render([]byte(source), Options{Width: 8, Height: 5})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 for y := 0; y < 5; y++ {
  for x := 0; x < 8; x++ {
   got := img.RGBAAt(x, y)
   left := x >= 1 && x < 3 && y >= 1 && y < 3
   right := x >= 5 && x < 7 && y >= 1 && y < 3
   if left {
    if got.R < 240 || got.B > 15 || got.A < 240 { t.Errorf("left pixel (%d,%d) = %#v, want opaque red", x,y,got) }
   } else if right {
    if got.B < 240 || got.R > 15 || got.A < 240 { t.Errorf("right pixel (%d,%d) = %#v, want opaque blue", x,y,got) }
   } else if got.A != 0 { t.Errorf("outside merge union (%d,%d) = %#v, want transparent",x,y,got) }
  }
 }
}

func TestSVGFilterMergePreservesImplicitCurrentAndNamedInputSubregions(t *testing.T) {
 source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
  <defs>
   <filter id="merge" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse">
    <feFlood flood-color="red" x="1" y="1" width="2" height="2" result="left"/>
    <feFlood flood-color="blue" x="5" y="1" width="2" height="2"/>
    <feMerge>
     <feMergeNode/>
     <feMergeNode in="left"/>
    </feMerge>
   </filter>
  </defs>
  <rect width="8" height="5" fill="green" filter="url(#merge)"/>
 </svg>`
 img, err := Render([]byte(source), Options{Width: 8, Height: 5})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 for y := 0; y < 5; y++ {
  for x := 0; x < 8; x++ {
   got := img.RGBAAt(x, y)
   left := x >= 1 && x < 3 && y >= 1 && y < 3
   current := x >= 5 && x < 7 && y >= 1 && y < 3
   if left {
    if got.R < 240 || got.B > 15 || got.A < 240 { t.Errorf("named input pixel (%d,%d) = %#v, want opaque red", x,y,got) }
   } else if current {
    if got.B < 240 || got.R > 15 || got.A < 240 { t.Errorf("implicit current pixel (%d,%d) = %#v, want opaque blue", x,y,got) }
   } else if got.A != 0 { t.Errorf("outside merge union (%d,%d) = %#v, want transparent",x,y,got) }
  }
 }
}

func TestSVGFilterDisplacementMapKeepsBothInputSubregions(t *testing.T) {
 source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
  <defs>
   <filter id="displace" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
    <feFlood flood-color="red" x="1" y="1" width="2" height="2"/>
    <feFlood flood-color="white" x="5" y="1" width="2" height="2" result="map"/>
    <feDisplacementMap in2="map" scale="0"/>
   </filter>
  </defs>
  <rect width="8" height="5" fill="green" filter="url(#displace)"/>
 </svg>`
 img, err := Render([]byte(source), Options{Width: 8, Height: 5})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 for y := 0; y < 5; y++ {
  for x := 0; x < 8; x++ {
   got := img.RGBAAt(x, y)
   inside := x >= 1 && x < 3 && y >= 1 && y < 3
   if inside {
    if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 { t.Errorf("source pixel (%d,%d) = %#v, want opaque red",x,y,got) }
   } else if got.A != 0 { t.Errorf("pixel outside source output at (%d,%d) = %#v, want transparent",x,y,got) }
  }
 }
}

func TestSVGFilterTileRepeatsExplicitInputPrimitiveSubregion(t *testing.T) {
 source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="6">
  <defs>
   <filter id="tile" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="6" primitiveUnits="userSpaceOnUse">
    <feFlood flood-color="red" x="1" y="1" width="2" height="2"/>
    <feTile/>
   </filter>
  </defs>
  <rect width="8" height="6" fill="green" filter="url(#tile)"/>
 </svg>`
 img, err := Render([]byte(source), Options{Width: 8, Height: 6})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 for y := 0; y < 6; y++ {
  for x := 0; x < 8; x++ {
   got := img.RGBAAt(x, y)
   if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
    t.Errorf("tiled pixel (%d,%d) = %#v, want opaque red", x, y, got)
   }
  }
 }
}

func TestSVGFilterSourceGraphicIsClippedToFilterRegionBeforeFiltering(t *testing.T) {
 source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
  <defs>
   <filter id="clip" filterUnits="userSpaceOnUse" x="2" y="0" width="4" height="4" primitiveUnits="userSpaceOnUse">
    <feGaussianBlur stdDeviation="1"/>
   </filter>
  </defs>
  <rect x="0" y="1" width="2" height="2" fill="red" filter="url(#clip)"/>
 </svg>`
 img, err := Render([]byte(source), Options{Width: 8, Height: 4})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 for y := 0; y < 4; y++ {
  for x := 2; x < 6; x++ {
   if got := img.RGBAAt(x, y); got.A != 0 {
    t.Errorf("pixel inside filter region (%d,%d) = %#v, want transparent because source is outside filter region", x, y, got)
   }
  }
 }
}

func TestSVGFilterSourceAlphaIsDerivedFromClippedSourceGraphic(t *testing.T) {
 source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
  <defs>
   <filter id="alpha-clip" filterUnits="userSpaceOnUse" x="2" y="0" width="4" height="4" primitiveUnits="userSpaceOnUse">
    <feColorMatrix in="SourceAlpha" type="saturate" values="0"/>
   </filter>
  </defs>
  <rect x="0" y="1" width="2" height="2" fill="red" filter="url(#alpha-clip)"/>
 </svg>`
 img, err := Render([]byte(source), Options{Width: 8, Height: 4})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 for y := 0; y < 4; y++ {
  for x := 2; x < 6; x++ {
   if got := img.RGBAAt(x, y); got.A != 0 {
    t.Errorf("pixel inside filter region (%d,%d) = %#v, want transparent SourceAlpha", x, y, got)
   }
  }
 }
}

func TestSVGFilterTileUsesExplicitNamedInputSubregion(t *testing.T) {
 source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
  <defs>
   <filter id="named-tile" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4" primitiveUnits="userSpaceOnUse">
    <feFlood flood-color="red" x="0" y="0" width="2" height="2" result="first"/>
    <feFlood flood-color="blue" x="4" y="0" width="2" height="2" result="second"/>
    <feTile in="first"/>
   </filter>
  </defs>
  <rect width="8" height="4" fill="green" filter="url(#named-tile)"/>
 </svg>`
 img, err := Render([]byte(source), Options{Width: 8, Height: 4})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 for y := 0; y < 4; y++ {
  for x := 0; x < 8; x++ {
   got := img.RGBAAt(x, y)
   if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
    t.Errorf("tiled pixel (%d,%d) = %#v, want opaque red from named first result", x, y, got)
   }
  }
 }
}

func TestSVGFilterTileUsesLatestDuplicateResultAndSubregion(t *testing.T) {
 source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="4">
  <defs>
   <filter id="duplicate-result" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="4" primitiveUnits="userSpaceOnUse">
    <feFlood flood-color="red" x="0" y="0" width="2" height="2" result="shared"/>
    <feFlood flood-color="blue" x="4" y="0" width="2" height="2" result="shared"/>
    <feTile in="shared"/>
   </filter>
  </defs>
  <rect width="8" height="4" fill="green" filter="url(#duplicate-result)"/>
 </svg>`
 img, err := Render([]byte(source), Options{Width: 8, Height: 4})
 if err != nil { t.Fatalf("Render() error = %v", err) }
 for y := 0; y < 4; y++ {
  for x := 0; x < 8; x++ {
   got := img.RGBAAt(x, y)
   if got.B < 240 || got.R > 15 || got.G > 15 || got.A < 240 {
    t.Errorf("tiled pixel (%d,%d) = %#v, want opaque blue from latest shared result", x, y, got)
   }
  }
 }
}

func TestSVGFilterDisplacementMapPartialRegionInheritsBothNamedInputs(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="8" height="5">
		<defs>
			<filter id="partial-displace" filterUnits="userSpaceOnUse" x="0" y="0" width="8" height="5" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="1" y="1" width="2" height="2" result="source"/>
				<feFlood flood-color="white" x="5" y="3" width="2" height="2" result="map"/>
				<feDisplacementMap in="source" in2="map" scale="0" x="0"/>
			</filter>
		</defs>
		<rect width="8" height="5" fill="green" filter="url(#partial-displace)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 8, Height: 5})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 5; y++ {
		for x := 0; x < 8; x++ {
			got := img.RGBAAt(x, y)
			insideSource := x >= 1 && x < 3 && y >= 1 && y < 3
			if insideSource {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("displacement source pixel at (%d,%d) = %#v, want opaque red", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside named source output at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestSVGFilterDisplacementMapNonZeroScaleRespectsPartialPrimitiveRegion(t *testing.T) {
	source := `<svg xmlns="http://www.w3.org/2000/svg" width="6" height="4">
		<defs>
			<filter id="displace-clip" filterUnits="userSpaceOnUse" x="0" y="0" width="6" height="4" primitiveUnits="userSpaceOnUse" color-interpolation-filters="sRGB">
				<feFlood flood-color="red" x="2" y="1" width="2" height="2" result="source"/>
				<feFlood flood-color="white" x="2" y="1" width="2" height="2" result="map"/>
				<feDisplacementMap in="source" in2="map" scale="2" x="2" width="1"/>
			</filter>
		</defs>
		<rect width="6" height="4" fill="green" filter="url(#displace-clip)"/>
	</svg>`

	img, err := Render([]byte(source), Options{Width: 6, Height: 4})
	if err != nil {
		t.Fatalf("Render() error = %v", err)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 6; x++ {
			got := img.RGBAAt(x, y)
			if x == 2 && y >= 1 && y < 3 {
				if got.R < 240 || got.G > 15 || got.B > 15 || got.A < 240 {
					t.Errorf("displaced pixel at (%d,%d) = %#v, want opaque red sampled one pixel to the right", x, y, got)
				}
			} else if got.A != 0 {
				t.Errorf("pixel outside narrow displacement primitive region at (%d,%d) = %#v, want transparent", x, y, got)
			}
		}
	}
}

func TestDisplacementMapTreatsTransparentMapPixelsAsZeroChannels(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 4, 1))
	source.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})

	tests := []struct {
		name     string
		mapImage *image.RGBA
	}{
		{name: "transparent pixel inside map bounds", mapImage: image.NewRGBA(image.Rect(0, 0, 4, 1))},
		{name: "pixel outside map bounds", mapImage: image.NewRGBA(image.Rect(0, 0, 2, 1))},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 4, 1))
			displacementMapRGBA(dst, source, tt.mapImage, 2, 0, 1)
			got := dst.RGBAAt(2, 0)
			if got.R != 255 || got.G != 0 || got.B != 0 || got.A != 255 {
				t.Fatalf("displaced pixel = %#v, want opaque red sampled one pixel to the left", got)
			}
			for x := 0; x < 4; x++ {
				if x == 2 {
					continue
				}
				if got := dst.RGBAAt(x, 0); got.A != 0 {
					t.Errorf("unexpected output at x=%d: %#v, want transparent", x, got)
				}
			}
		})
	}
}

func TestDisplacementMapSupportsEachChannelSelector(t *testing.T) {
	tests := []struct {
		name    string
		channel int
		mapped  color.RGBA
	}{
		{name: "red", channel: 0, mapped: color.RGBA{R: 0, G: 255, B: 255, A: 255}},
		{name: "green", channel: 1, mapped: color.RGBA{R: 255, G: 0, B: 255, A: 255}},
		{name: "blue", channel: 2, mapped: color.RGBA{R: 255, G: 255, B: 0, A: 255}},
		{name: "alpha", channel: 3, mapped: color.RGBA{R: 0, G: 0, B: 0, A: 0}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			source := image.NewRGBA(image.Rect(0, 0, 4, 3))
			source.SetRGBA(1, 0, color.RGBA{R: 255, A: 255})
			mapImage := image.NewRGBA(image.Rect(0, 0, 4, 3))
			mapImage.SetRGBA(2, 1, tt.mapped)
			dst := image.NewRGBA(image.Rect(0, 0, 4, 3))

			displacementMapRGBA(dst, source, mapImage, 2, tt.channel, tt.channel)

			got := dst.RGBAAt(2, 1)
			if got.R != 255 || got.G != 0 || got.B != 0 || got.A != 255 {
				t.Fatalf("selected %s channel output = %#v, want opaque red sampled at (1,0)", tt.name, got)
			}
		})
	}
}

func TestDisplacementMapUnpremultipliesSemiTransparentRGBChannels(t *testing.T) {
	source := image.NewRGBA(image.Rect(0, 0, 4, 3))
	source.SetRGBA(3, 2, color.RGBA{R: 255, A: 255})

	// image.RGBA stores premultiplied values: this pixel represents opaque
	// white at 50% alpha. SVG RGB channel selectors must recover 255, not 128.
	mapImage := image.NewRGBA(image.Rect(0, 0, 4, 3))
	mapImage.SetRGBA(2, 1, color.RGBA{R: 128, G: 128, B: 128, A: 128})
	dst := image.NewRGBA(image.Rect(0, 0, 4, 3))

	displacementMapRGBA(dst, source, mapImage, 2, 0, 1)

	got := dst.RGBAAt(2, 1)
	if got.R != 255 || got.G != 0 || got.B != 0 || got.A != 255 {
		t.Fatalf("semi-transparent RGB displacement output = %#v, want opaque red sampled at (3,2)", got)
	}
}

func TestSampleFilterBilinearUsesTransparentPixelsOutsideNonZeroSourceBounds(t *testing.T) {
	source := image.NewRGBA(image.Rect(5, 7, 7, 9))
	source.SetRGBA(5, 7, color.RGBA{R: 255, A: 255})

	tests := []struct {
		name string
		x, y float64
		want uint8
	}{
		{name: "half pixel beyond left edge", x: 4.5, y: 7, want: 128},
		{name: "quarter pixel at top left corner", x: 4.5, y: 6.5, want: 64},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			sampleFilterBilinear(dst, 0, 0, source, tt.x, tt.y)
			got := dst.RGBAAt(0, 0)
			if got.R != tt.want || got.G != 0 || got.B != 0 || got.A != tt.want {
				t.Fatalf("sample at (%v,%v) = %#v, want premultiplied red with alpha %d", tt.x, tt.y, got, tt.want)
			}
		})
	}
}

func TestSampleFilterBilinearHandlesFarAndNonFiniteCoordinates(t *testing.T) {
	source := image.NewRGBA(image.Rect(5, 7, 7, 9))
	source.SetRGBA(6, 8, color.RGBA{R: 255, A: 255})

	tests := []struct {
		name string
		x, y float64
		want uint8
	}{
		{name: "half pixel beyond right edge", x: 6.5, y: 8, want: 128},
		{name: "half pixel beyond bottom edge", x: 6, y: 8.5, want: 128},
		{name: "quarter contribution beyond bottom right corner", x: 6.5, y: 8.5, want: 64},
		{name: "fully beyond right edge", x: 7, y: 8, want: 0},
		{name: "fully beyond bottom edge", x: 6, y: 9, want: 0},
		{name: "not a number", x: math.NaN(), y: 8, want: 0},
		{name: "positive infinity", x: math.Inf(1), y: 8, want: 0},
		{name: "negative infinity", x: 6, y: math.Inf(-1), want: 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			dst := image.NewRGBA(image.Rect(0, 0, 1, 1))
			sampleFilterBilinear(dst, 0, 0, source, tt.x, tt.y)
			got := dst.RGBAAt(0, 0)
			if got.R != tt.want || got.G != 0 || got.B != 0 || got.A != tt.want {
				t.Fatalf("sample at (%v,%v) = %#v, want premultiplied red with alpha %d", tt.x, tt.y, got, tt.want)
			}
		})
	}
}
