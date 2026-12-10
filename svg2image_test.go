package svg2image

import (
	"bytes"
	"errors"
	"image/color"
	"image/png"
	"testing"
)

const testSVG = `<svg xmlns="http://www.w3.org/2000/svg" width="20" height="10" viewBox="0 0 20 10"><rect width="20" height="10" fill="#ff0000"/></svg>`

func TestRenderAndAspectRatio(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 40, 0
	img, err := Render([]byte(testSVG), opts)
	if err != nil { t.Fatal(err) }
	if got := img.Bounds().Dx(); got != 40 { t.Fatalf("width = %d", got) }
	if got := img.Bounds().Dy(); got != 20 { t.Fatalf("height = %d, want 20", got) }
	r, g, b, a := img.At(10, 10).RGBA()
	if r < 0xff00 || g != 0 || b != 0 || a < 0xff00 { t.Fatalf("unexpected pixel: %04x %04x %04x %04x", r,g,b,a) }
}

func TestConvertPNG(t *testing.T) {
	data, err := ToPNG([]byte(testSVG), 20, 10)
	if err != nil { t.Fatal(err) }
	img, err := png.Decode(bytes.NewReader(data))
	if err != nil { t.Fatal(err) }
	if img.Bounds().Dx() != 20 || img.Bounds().Dy() != 10 { t.Fatalf("unexpected bounds: %v", img.Bounds()) }
}

func TestInputLimitsAndEmptyInput(t *testing.T) {
	opts := DefaultOptions()
	opts.MaxInputBytes = 4
	if _, err := Render([]byte(testSVG), opts); !errors.Is(err, ErrInputTooLarge) { t.Fatalf("got %v", err) }
	if _, err := Render([]byte("  "), opts); !errors.Is(err, ErrEmptySVG) { t.Fatalf("got %v", err) }
}

func TestBackground(t *testing.T) {
	opts := DefaultOptions()
	opts.Width, opts.Height = 20, 10
	opts.Background = color.White
	img, err := Render([]byte(testSVG), opts)
	if err != nil { t.Fatal(err) }
	if _, _, _, a := img.At(0,0).RGBA(); a == 0 { t.Fatal("expected opaque output") }
}


func TestConvertRejectsUnsupportedFormatBeforeParsing(t *testing.T) {
	_, err := Convert([]byte("<not-svg"), " tiff ", DefaultOptions())
	if !errors.Is(err, ErrUnsupportedFormat) {
		t.Fatalf("got %v, want ErrUnsupportedFormat", err)
	}
}

func TestRenderReaderEnforcesInputLimit(t *testing.T) {
	opts := DefaultOptions()
	opts.MaxInputBytes = 8
	_, err := RenderReader(bytes.NewBufferString(testSVG), opts)
	if !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("got %v, want ErrInputTooLarge", err)
	}
}

func TestConvertReaderEnforcesInputLimit(t *testing.T) {
	opts := DefaultOptions()
	opts.MaxInputBytes = 8
	_, err := ConvertReader(bytes.NewBufferString(testSVG), "png", opts)
	if !errors.Is(err, ErrInputTooLarge) {
		t.Fatalf("got %v, want ErrInputTooLarge", err)
	}
}
