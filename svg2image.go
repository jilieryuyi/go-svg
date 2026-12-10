// Package svg2image converts SVG documents into raster images using a pure-Go renderer.
package svg2image

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"strings"

	"github.com/ironpark/svgx"
	"golang.org/x/image/bmp"
)

var (
	ErrEmptySVG = errors.New("svg2image: empty SVG input")
	ErrInputTooLarge = errors.New("svg2image: SVG input exceeds configured limit")
	ErrInvalidSize = errors.New("svg2image: output dimensions must be positive")
	ErrPixelLimit = errors.New("svg2image: output exceeds configured pixel limit")
	ErrUnsupportedFormat = errors.New("svg2image: unsupported output format")
	ErrRenderPanic = errors.New("svg2image: renderer panicked")
)

// Options controls SVG parsing and raster output.
type Options struct {
	Width int
	Height int
	// Background is composited behind the SVG. A nil value keeps transparency.
	Background color.Color
	// MaxInputBytes limits SVG source size. Zero uses 16 MiB.
	MaxInputBytes int64
	// MaxPixels limits output area. Zero uses 64 megapixels.
	MaxPixels int64
}

// DefaultOptions returns conservative defaults suitable for untrusted input.
func DefaultOptions() Options {
	return Options{Width: 256, Height: 256, MaxInputBytes: 16 << 20, MaxPixels: 64 << 20}
}

// Render parses and rasterizes SVG data into an RGBA image.
// If one dimension is zero, it is derived from the SVG viewBox aspect ratio.
func Render(src []byte, opts Options) (img *image.RGBA, err error) {
	// A malformed or adversarial SVG must not crash the embedding application.
	defer func() {
		if recovered := recover(); recovered != nil {
			img = nil
			err = fmt.Errorf("%w: %v", ErrRenderPanic, recovered)
		}
	}()
	if len(bytes.TrimSpace(src)) == 0 {
		return nil, ErrEmptySVG
	}
	if opts.MaxInputBytes <= 0 { opts.MaxInputBytes = 16 << 20 }
	if int64(len(src)) > opts.MaxInputBytes { return nil, ErrInputTooLarge }
	if opts.Width < 0 || opts.Height < 0 { return nil, ErrInvalidSize }

	doc, err := svgx.Parse(bytes.NewReader(src))
	if err != nil { return nil, fmt.Errorf("svg2image: parse SVG: %w", err) }
	vb := doc.ViewBox()
	w, h := opts.Width, opts.Height
	if w == 0 && h == 0 { w, h = 256, 256 }
	if w == 0 {
		if vb.H <= 0 || vb.W <= 0 { return nil, ErrInvalidSize }
		w = max(1, int(float64(h)*vb.W/vb.H+0.5))
	}
	if h == 0 {
		if vb.W <= 0 || vb.H <= 0 { return nil, ErrInvalidSize }
		h = max(1, int(float64(w)*vb.H/vb.W+0.5))
	}
	if w <= 0 || h <= 0 { return nil, ErrInvalidSize }
	maxPixels := opts.MaxPixels
	if maxPixels <= 0 { maxPixels = 64 << 20 }
	if int64(w) > maxPixels/int64(h) { return nil, ErrPixelLimit }

	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	if opts.Background != nil { draw.Draw(dst, dst.Bounds(), &image.Uniform{C: opts.Background}, image.Point{}, draw.Src) }
	if err := doc.Draw(dst, doc.FitMatrix(float64(w), float64(h)), nil); err != nil {
		return nil, fmt.Errorf("svg2image: render SVG: %w", err)
	}
	return dst, nil
}

// RenderReader reads and renders one SVG document with the configured input limit.
func RenderReader(r io.Reader, opts Options) (*image.RGBA, error) {
	limit := opts.MaxInputBytes
	if limit <= 0 { limit = 16 << 20 }
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil { return nil, fmt.Errorf("svg2image: read SVG: %w", err) }
	return Render(data, opts)
}

// Convert renders SVG data and encodes it as png, jpeg, gif, or bmp.
func Convert(src []byte, format string, opts Options) ([]byte, error) {
	format = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(format), "."))
	switch format {
	case "png", "jpg", "jpeg", "gif", "bmp":
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedFormat, format)
	}
	img, err := Render(src, opts)
	if err != nil { return nil, err }
	var out bytes.Buffer
	switch format {
	case "png":
		err = png.Encode(&out, img)
	case "jpg", "jpeg":
		err = jpeg.Encode(&out, img, &jpeg.Options{Quality: 90})
	case "gif":
		err = gif.Encode(&out, img, nil)
	case "bmp":
		err = bmp.Encode(&out, img)
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedFormat, format)
	}
	if err != nil { return nil, fmt.Errorf("svg2image: encode image: %w", err) }
	return out.Bytes(), nil
}

// ConvertReader is the reader-based counterpart of Convert.
func ConvertReader(r io.Reader, format string, opts Options) ([]byte, error) {
	limit := opts.MaxInputBytes
	if limit <= 0 { limit = 16 << 20 }
	data, err := io.ReadAll(io.LimitReader(r, limit+1))
	if err != nil { return nil, fmt.Errorf("svg2image: read SVG: %w", err) }
	return Convert(data, format, opts)
}

// ToPNG is a convenience function that renders SVG to PNG at width x height.
func ToPNG(src []byte, width, height int) ([]byte, error) {
	opts := DefaultOptions()
	opts.Width, opts.Height = width, height
	return Convert(src, "png", opts)
}
