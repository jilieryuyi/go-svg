// Package ximage provides an opt-in TTF/OTF glyph rasterizer for applications
// that explicitly trust their font sources. It is a separate Go module so the
// core svg2image package retains its standard-library-only dependency policy.
//
// SECURITY: golang.org/x/image/font/opentype is not hardened against malicious
// or corrupt font data. Never pass font bytes obtained from an untrusted SVG,
// network, or arbitrary user upload to OpenTrusted.
package ximage

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"sync"

	"golang.org/x/image/font"
	"golang.org/x/image/font/opentype"
	"golang.org/x/image/math/fixed"
)

const (
	MaxFontBytes = 8 << 20
	MaxGlyphDimension = 4096
	MaxGlyphPixels = 1 << 20
	MaxPointSize = 256
	MaxDPI = 144
)

var (
	ErrInvalidFontSize = errors.New("ximage adapter: invalid font size or DPI")
	ErrFontTooLarge = errors.New("ximage adapter: font source exceeds byte limit")
	ErrGlyphTooLarge = errors.New("ximage adapter: glyph raster exceeds limits")
	ErrClosed = errors.New("ximage adapter: face is closed")
)

// Glyph is an owned alpha mask in glyph-local pixel coordinates. Bounds and
// Mask have identical rectangles. A nil Mask with empty Bounds is a spacing
// glyph; Advance remains meaningful.
type Glyph struct {
	Mask *image.Alpha
	Bounds image.Rectangle
	Advance float64
}

// Face owns an immutable copy of trusted font bytes and serializes access to
// opentype.Face, which is not safe for concurrent use.
type Face struct {
	mu sync.Mutex
	source []byte
	face font.Face
	closed bool
}

// OpenTrusted parses a caller-supplied, explicitly trusted TTF/OTF source.
// The adapter copies source bytes because sfnt.Font retains access to them.
// Size is in points; DPI controls conversion to device-independent pixels.
// This function is opt-in and MUST NOT be used for untrusted font input.
func OpenTrusted(source []byte, size, dpi float64) (_ *Face, err error) {
	if len(source) == 0 { return nil, errors.New("ximage adapter: empty font source") }
	if len(source) > MaxFontBytes { return nil, ErrFontTooLarge }
	if size <= 0 || size > MaxPointSize || dpi <= 0 || dpi > MaxDPI ||
		size*dpi/72 > 512 {
		return nil, ErrInvalidFontSize
	}
	owned := append([]byte(nil), source...)
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("ximage adapter: font parser panic: %v", recovered)
		}
	}()
	parsed, parseErr := opentype.Parse(owned)
	if parseErr != nil { return nil, fmt.Errorf("ximage adapter: parse trusted font: %w", parseErr) }
	face, faceErr := opentype.NewFace(parsed, &opentype.FaceOptions{
		Size: size, DPI: dpi, Hinting: font.HintingNone,
	})
	if faceErr != nil { return nil, fmt.Errorf("ximage adapter: create face: %w", faceErr) }
	return &Face{source: owned, face: face}, nil
}

// Glyph rasterizes one Unicode scalar and returns a detached alpha mask.
func (f *Face) Glyph(value rune) (_ Glyph, found bool, err error) {
	if f == nil { return Glyph{}, false, errors.New("ximage adapter: nil face") }
	if value < 0 || value > 0x10ffff || value >= 0xd800 && value <= 0xdfff {
		return Glyph{}, false, errors.New("ximage adapter: invalid Unicode scalar")
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed { return Glyph{}, false, ErrClosed }
	defer func() {
		if recovered := recover(); recovered != nil {
			err = fmt.Errorf("ximage adapter: glyph rasterizer panic: %v", recovered)
			found = false
		}
	}()
	dr, mask, maskp, advance, ok := f.face.Glyph(fixed.Point26_6{}, value)
	if !ok { return Glyph{}, false, nil }
	if advance < 0 { return Glyph{}, false, errors.New("ximage adapter: negative glyph advance") }
	if dr.Dx() < 0 || dr.Dy() < 0 || dr.Dx() > MaxGlyphDimension || dr.Dy() > MaxGlyphDimension ||
		dr.Dx() > 0 && dr.Dy() > MaxGlyphPixels/dr.Dx() {
		return Glyph{}, false, ErrGlyphTooLarge
	}
	result := Glyph{Bounds: dr, Advance: float64(advance)/64}
	if dr.Empty() { return result, true, nil }
	if mask == nil { return Glyph{}, false, errors.New("ximage adapter: missing glyph mask") }
	owned := image.NewAlpha(dr)
	for y := dr.Min.Y; y < dr.Max.Y; y++ {
		for x := dr.Min.X; x < dr.Max.X; x++ {
			sx, sy := maskp.X+x-dr.Min.X, maskp.Y+y-dr.Min.Y
			if !image.Pt(sx, sy).In(mask.Bounds()) {
				return Glyph{}, false, errors.New("ximage adapter: glyph mask bounds mismatch")
			}
			alpha := color.AlphaModel.Convert(mask.At(sx, sy)).(color.Alpha)
			owned.SetAlpha(x, y, alpha)
		}
	}
	result.Mask = owned
	return result, true, nil
}

// Kern returns the pair adjustment in device-independent pixels.
func (f *Face) Kern(left, right rune) (advance float64, err error) {
	if f == nil { return 0, errors.New("ximage adapter: nil face") }
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed { return 0, ErrClosed }
	if left < 0 || left > 0x10ffff || left >= 0xd800 && left <= 0xdfff ||
		right < 0 || right > 0x10ffff || right >= 0xd800 && right <= 0xdfff {
		return 0, errors.New("ximage adapter: invalid Unicode scalar")
	}
	return float64(f.face.Kern(left, right))/64, nil
}

// Close releases the rasterizer and its retained font bytes. It is idempotent.
func (f *Face) Close() error {
	if f == nil { return nil }
	f.mu.Lock()
	defer f.mu.Unlock()
	if f.closed { return nil }
	f.closed = true
	if closer, ok := f.face.(interface{ Close() error }); ok {
		if err := closer.Close(); err != nil { return err }
	}
	f.face = nil
	f.source = nil
	return nil
}
