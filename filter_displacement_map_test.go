package svg2image

import (
	"image"
	"image/color"
	"testing"
)

func TestDisplacementMapUnpremultipliesSelectedColorChannels(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 3)
	source := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			value := uint8(x*40 + y*30)
			source.SetRGBA(x, y, color.RGBA{R: value, A: 255})
		}
	}

	mapImage := image.NewRGBA(bounds)
	// These premultiplied channels represent unpremultiplied R=G=128.
	// Both selected channels should therefore produce zero displacement.
	mapImage.SetRGBA(1, 1, color.RGBA{R: 64, G: 64, A: 128})

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 2, 0, 1)

	if got := dst.RGBAAt(1, 1); got != (color.RGBA{R: 70, A: 255}) {
		t.Fatalf("center pixel = %#v, want unchanged source pixel after neutral unpremultiplied channel selection", got)
	}
}

func TestDisplacementMapAlphaSelectorUsesAlphaWithoutUnpremultiplying(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 3)
	source := image.NewRGBA(bounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			value := uint8(x*40 + y*30)
			source.SetRGBA(x, y, color.RGBA{R: value, A: 255})
		}
	}

	mapImage := image.NewRGBA(bounds)
	mapImage.SetRGBA(1, 1, color.RGBA{R: 64, G: 64, A: 255})

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 2, 3, 3)

	if got := dst.RGBAAt(1, 1); got != (color.RGBA{R: 140, A: 255}) {
		t.Fatalf("center pixel = %#v, want source sample displaced by the selected alpha channel", got)
	}
}

func TestDisplacementMapLinearRGBConversionChangesColorSelectorsButPreservesAlpha(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 1)
	source := image.NewRGBA(bounds)
	source.SetRGBA(0, 0, color.RGBA{R: 0, A: 255})
	source.SetRGBA(1, 0, color.RGBA{R: 100, A: 255})
	source.SetRGBA(2, 0, color.RGBA{R: 200, A: 255})

	mapImage := image.NewRGBA(bounds)
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		mapImage.SetRGBA(x, 0, color.RGBA{R: 128, A: 128})
	}
	linearMap := image.NewRGBA(bounds)
	convertFilterSurfaceColorSpace(linearMap, mapImage, true)

	// The selected red value is interpreted in the primitive's interpolation
	// space: encoded sRGB 128 becomes a substantially lower linear-light value.
	srgbOutput, linearOutput := image.NewRGBA(bounds), image.NewRGBA(bounds)
	displacementMapRGBA(srgbOutput, source, mapImage, 2, 0, 3)
	displacementMapRGBA(linearOutput, source, linearMap, 2, 0, 3)
	if got, want := srgbOutput.RGBAAt(1, 0).R, uint8(100); got != want {
		t.Fatalf("sRGB-selected center red = %d, want neutral sample %d", got, want)
	}
	if got := linearOutput.RGBAAt(1, 0).R; got == srgbOutput.RGBAAt(1, 0).R {
		t.Fatalf("linearRGB red-channel selection produced %d, want a different displaced sample", got)
	}

	// Alpha is not gamma-corrected, so selecting A must yield identical
	// displacement regardless of whether the map surface is converted.
	srgbAlpha, linearAlpha := image.NewRGBA(bounds), image.NewRGBA(bounds)
	displacementMapRGBA(srgbAlpha, source, mapImage, 2, 3, 3)
	displacementMapRGBA(linearAlpha, source, linearMap, 2, 3, 3)
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		if got, want := linearAlpha.RGBAAt(x, 0), srgbAlpha.RGBAAt(x, 0); got != want {
			t.Fatalf("alpha-selected pixel at x=%d = %#v, want unchanged %#v", x, got, want)
		}
	}
}

func TestParseDisplacementMapDefaultsChannelSelectorsToAlpha(t *testing.T) {
	node := &svgNode{name: "feDisplacementMap", attrs: map[string]string{"scale": "4"}}
	scale, xChannel, yChannel, err := parseDisplacementMap(node, image.Rect(0, 0, 10, 10))
	if err != nil {
		t.Fatalf("parseDisplacementMap() error = %v", err)
	}
	if scale != 4 || xChannel != 3 || yChannel != 3 {
		t.Fatalf("parsed displacement map = scale %v, channels (%d,%d); want scale 4 and alpha selectors", scale, xChannel, yChannel)
	}
}

func TestDisplacementMapTreatsMissingMapPixelsAsTransparentBlack(t *testing.T) {
	bounds := image.Rect(0, 0, 3, 3)
	source := image.NewRGBA(bounds)
	source.SetRGBA(0, 0, color.RGBA{G: 180, A: 255})
	source.SetRGBA(1, 1, color.RGBA{R: 220, A: 255})

	// The map only covers the top-left pixel. Outside these bounds its input
	// is transparent black, so the default alpha selectors are both zero.
	mapImage := image.NewRGBA(image.Rect(0, 0, 1, 1))
	mapImage.SetRGBA(0, 0, color.RGBA{A: 255})

	dst := image.NewRGBA(bounds)
	displacementMapRGBA(dst, source, mapImage, 2, 3, 3)

	// At (1,1), transparent-black map input displaces by (-1,-1), sampling
	// the green source pixel at (0,0), rather than skipping the operation.
	if got := dst.RGBAAt(1, 1); got != (color.RGBA{G: 180, A: 255}) {
		t.Fatalf("pixel outside map bounds = %#v, want displaced source pixel from (0,0)", got)
	}
}
