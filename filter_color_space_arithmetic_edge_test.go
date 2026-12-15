package svg2image

import (
	"image"
	"testing"
)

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
