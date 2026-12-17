package svg2image

import (
	"image"
)

// Glyph is a single rasterized glyph in device-independent pixel coordinates.
// Mask and Bounds must describe the same rectangle. A nil Mask with empty
// Bounds is valid for spacing glyphs; Advance remains meaningful. Implementors
// must return a mask that the caller may retain and modify without affecting
// subsequent calls.
type Glyph struct {
	Mask *image.Alpha
	Bounds image.Rectangle
	Advance float64
}

// FontFaceAtSize is an optional, size-aware extension for renderers that need
// an explicit CSS font size. GlyphAtSize must rasterize at fontSize CSS pixels
// per em and return Bounds, Mask pixels, and Advance in CSS-pixel units. The
// requested size is not an SVG/device transform; the renderer applies the
// complete affine transform exactly once. KernAtSize must use the same units.
// Implementations must reject non-finite, non-positive, or unsupported sizes.
// FontFace remains unchanged so existing providers remain source-compatible.
type FontFaceAtSize interface {
	GlyphAtSize(value rune, fontSize float64) (Glyph, bool, error)
	KernAtSize(left, right rune, fontSize float64) float64
}

// FontResource is an application-supplied font source. Data must be trusted by
// the application; renderers must never infer trust from an SVG reference.
type FontResource struct {
	Family string
	Weight string
	Style string
	Data []byte
}

// FontFace provides glyph coverage and pair kerning for one immutable font
// instance. Its legacy Glyph/Kern methods do not declare a CSS font-size
// contract; foreignObject text rendering requires FontFaceAtSize. Implementations must be safe for concurrent calls or serialize
// access internally. Close releases resources owned by the face; it must be
// safe to call more than once.
type FontFace interface {
	Glyph(rune) (Glyph, bool, error)
	Kern(left, right rune) float64
	Close() error
}

// FontProvider resolves only explicitly registered font families. It must not
// discover fonts from the host filesystem or network. A successful Resolve
// transfers ownership of the returned face to the caller, which must Close it.
// Providers must return a fresh face for each successful resolution.
type FontProvider interface {
	Resolve(family, weight, style string) (FontFace, bool, error)
}
