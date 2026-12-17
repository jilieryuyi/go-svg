package ximage

import (
	"errors"
	"image/color"
	"testing"

	"golang.org/x/image/font/gofont/goregular"
)

func TestOpenTrustedAndGlyphSnapshot(t *testing.T) {
	face, err := OpenTrusted(goregular.TTF, 16, 72)
	if err != nil { t.Fatal(err) }
	defer face.Close()
	glyph, found, err := face.Glyph('A')
	if err != nil { t.Fatal(err) }
	if !found { t.Fatal("regular font has no A glyph") }
	if glyph.Advance <= 0 { t.Fatalf("invalid advance: %v", glyph.Advance) }
	if glyph.Mask == nil || glyph.Mask.Bounds() != glyph.Bounds {
		t.Fatalf("glyph mask/bounds mismatch: %#v", glyph)
	}
	original := glyph.Mask.AlphaAt(glyph.Bounds.Min.X, glyph.Bounds.Min.Y)
	replacement := uint8(255)
	if original.A == 255 { replacement = 0 }
	glyph.Mask.SetAlpha(glyph.Bounds.Min.X, glyph.Bounds.Min.Y, color.Alpha{A: replacement})
	again, found, err := face.Glyph('A')
	if err != nil || !found { t.Fatalf("second glyph: found=%v err=%v", found, err) }
	if again.Mask.AlphaAt(again.Bounds.Min.X, again.Bounds.Min.Y) != original {
		t.Fatal("returned glyph mask aliases rasterizer-owned storage")
	}
	if _, err := face.Kern('A','V'); err != nil { t.Fatal(err) }
}


func TestOpenTrustedRejectsInvalidInputsAndClose(t *testing.T) {
	if _, err := OpenTrusted(nil, 12, 72); err == nil { t.Fatal("empty font accepted") }
	if _, err := OpenTrusted([]byte{1,2,3}, 12, 72); err == nil { t.Fatal("invalid font accepted") }
	if _, err := OpenTrusted(goregular.TTF, 0, 72); !errors.Is(err, ErrInvalidFontSize) { t.Fatalf("size error = %v", err) }
	if _, err := OpenTrusted(goregular.TTF, 12, 1000); !errors.Is(err, ErrInvalidFontSize) { t.Fatalf("DPI error = %v", err) }
	face, err := OpenTrusted(goregular.TTF, 12, 72)
	if err != nil { t.Fatal(err) }
	if err := face.Close(); err != nil { t.Fatal(err) }
	if _, _, err := face.Glyph('A'); !errors.Is(err, ErrClosed) { t.Fatalf("closed face error = %v", err) }
	if err := face.Close(); err != nil { t.Fatal(err) }
}
