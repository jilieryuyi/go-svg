// Package svg2image converts SVG documents into raster images using a self-contained pure-Go renderer.
package svg2image

import (
	"bytes"
	"compress/gzip"
	"compress/zlib"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/gif"
	"image/jpeg"
	"image/png"
	"io"
	"math"
	"strconv"
	"strings"
)

var (
	ErrEmptySVG = errors.New("svg2image: empty SVG input")
	ErrInputTooLarge = errors.New("svg2image: SVG input exceeds configured limit")
	ErrInvalidSize = errors.New("svg2image: output dimensions must be positive")
	ErrPixelLimit = errors.New("svg2image: output exceeds configured pixel limit")
	ErrTemporaryPixelLimit = errors.New("svg2image: temporary rendering surfaces exceed pixel budget")
	ErrUnsupportedFormat = errors.New("svg2image: unsupported output format")
	ErrRenderPanic = errors.New("svg2image: renderer panicked")
	ErrNilReader = errors.New("svg2image: nil input reader")
	ErrInvalidBaseURI = errors.New("svg2image: BaseURI must be a valid absolute URI")
	ErrInvalidSVGVersion = errors.New("svg2image: unsupported SVG compatibility version")
)

// SVGVersion selects the static-rendering compatibility edition.
type SVGVersion uint8

const (
	// SVGVersion2 preserves the renderer's SVG 2-capable behavior, including
	// Filter Effects Level 1 pass-through handling for mismatched feConvolveMatrix
	// kernelMatrix coefficient counts.
	SVGVersion2 SVGVersion = iota
	// SVGVersion11 applies SVG 1.1 compatibility behavior, including strict
	// feConvolveMatrix kernelMatrix coefficient-count validation, radial-gradient
	// focal-point relocation, and ignoring the SVG 2-only radialGradient fr attribute.
	SVGVersion11
)

// Options controls the raster surface produced by Render. Width and Height
// are output pixel dimensions; they are not an external CSS containing block
// for resolving percentage dimensions on the root SVG element.
type Options struct {
	Width int
	Height int
	Background color.Color
	MaxInputBytes int64
	MaxPixels int64
	// Languages lists preferred BCP 47 language tags in priority order for SVG systemLanguage tests.
	Languages []string
	// FontProvider supplies explicitly registered fonts for foreignObject text.
	// The renderer owns and closes every face returned during this Render call,
	// but does not close the provider itself.
	FontProvider FontProvider
	// BaseURI is the absolute URI identifying the input SVG document. It is used only for URI resolution; Render never fetches external resources.
	BaseURI string
	// SVGVersion selects SVG 1.1 or SVG 2 compatibility for edition-specific behavior.
	// The zero value preserves the existing SVG 2-capable renderer behavior.
	SVGVersion SVGVersion
}

func DefaultOptions() Options { return Options{Width:256,Height:256,MaxInputBytes:16<<20,MaxPixels:64<<20} }

// rootSVGIntrinsicSize resolves the root SVG's intrinsic aspect-ratio source
// for output dimensions that the caller leaves unspecified. Explicit absolute
// width/height lengths take precedence; otherwise a usable viewBox supplies
// the intrinsic ratio. Root min/max constraints are then applied to the used
// dimensions using the caller's fallback viewport as the percentage basis.
func rootSVGDimensionNumber(raw string) (float64, bool) {
	raw = strings.TrimSpace(raw)
	if strings.HasSuffix(raw, "%") {
		value, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(raw, "%")), 64)
		return value, err == nil && !math.IsNaN(value) && !math.IsInf(value, 0)
	}
	value := number(raw, math.NaN())
	return value, !math.IsNaN(value) && !math.IsInf(value, 0)
}

func rootSVGDimensionValue(root *svgNode, key string) string {
	value, ok := styleProperty(root, key)
	if !ok {
		// styleProperty reports revert as an absent author-origin value. SVG
		// presentation attributes participate in the author origin too, so a
		// winning revert must not accidentally resurrect the XML attribute.
		// For the outermost SVG, the resulting initial width/height is auto.
		inlineValue, inlineOK, _ := cssDeclarationValue(root.attrs["style"], key)
		sheetValue, sheetOK, _, _, _, _, _, _ := stylesheetProperty(root, key)
		if inlineOK && strings.EqualFold(strings.TrimSpace(inlineValue), "revert") ||
			sheetOK && strings.EqualFold(strings.TrimSpace(sheetValue), "revert") {
			return "auto"
		}
		// The outermost SVG has no CSS parent. An explicit inherit therefore
		// resolves to the property's initial value (auto), not to the XML
		// presentation attribute that lost the cascade.
		if inlineOK && strings.EqualFold(strings.TrimSpace(inlineValue), "inherit") ||
			sheetOK && strings.EqualFold(strings.TrimSpace(sheetValue), "inherit") {
			return "auto"
		}
		// A negative XML width/height is not a usable presentation hint.
		// Treat it as auto instead of returning the same invalid token to
		// intrinsic-size resolution, where it can poison the root viewport.
		if raw := strings.TrimSpace(root.attrs[key]); raw != "" {
			if parsed, valid := rootSVGDimensionNumber(raw); valid && parsed < 0 {
				return "auto"
			}
		}
		return root.attrs[key]
	}
	// Root sizing properties are CSS presentation properties too: resolve
	// custom properties before deciding whether a value is an absolute length.
	// A declared but unresolved var() is invalid at computed-value time and
	// behaves as the non-inherited property's initial (auto) value; it must not
	// revive the lower-priority presentation attribute.
	resolved, resolveErr := resolveCSSVariables(root, value)
	if resolveErr != nil {
		return ""
	}
	value = resolved
	if parsed, valid := rootSVGDimensionNumber(value); valid && parsed < 0 {
		// Negative CSS width/height declarations are invalid. Ignore the
		// declaration and retain a valid presentation-attribute fallback.
		// If the winning value itself came from a negative XML presentation
		// attribute, that attribute is invalid too and the root dimension is
		// auto rather than the same negative value being reintroduced.
		if attr := strings.TrimSpace(root.attrs[key]); attr != "" {
			if attrValue, attrValid := rootSVGDimensionNumber(attr); attrValid && attrValue < 0 {
				return "auto"
			}
		}
		return root.attrs[key]
	}
	return value
}

func rootSVGConstraintValue(root *svgNode, property string, reference float64) (float64, bool) {
	raw, ok := styleProperty(root, property)
	if !ok {
		return 0, false
	}
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.EqualFold(raw, "none") || strings.EqualFold(raw, "auto") ||
		strings.EqualFold(raw, "initial") || strings.EqualFold(raw, "unset") ||
		strings.EqualFold(raw, "revert") || strings.EqualFold(raw, "revert-layer") ||
		strings.EqualFold(raw, "inherit") {
		return 0, false
	}
	resolved, err := resolveCSSVariables(root, raw)
	if err != nil {
		return 0, false
	}
	value := nestedSVGLengthWithFont(strings.TrimSpace(resolved), math.NaN(), reference, 16, 16)
	if !finiteMatrixValue(value) || value < 0 {
		return 0, false
	}
	return value, true
}

// rootSVGConstrainDimension applies the root SVG's min/max sizing properties
// to a concrete dimension. The caller supplies the containing-block reference
// for percentages; NaN deliberately leaves percentages unresolved when no
// containing block is available (for example, the zero-viewport check).
func rootSVGConstrainDimension(root *svgNode, axis string, used, reference float64) float64 {
	minProperty, maxProperty := "min-width", "max-width"
	if axis == "height" {
		minProperty, maxProperty = "min-height", "max-height"
	}
	if maximum, ok := rootSVGConstraintValue(root, maxProperty, reference); ok && used > maximum {
		used = maximum
	}
	if minimum, ok := rootSVGConstraintValue(root, minProperty, reference); ok && used < minimum {
		used = minimum
	}
	return used
}

func rootSVGDimensionIsZero(root *svgNode, axis string) bool {
	value := rootSVGDimensionValue(root, axis)
	used, ok := rootSVGDimensionNumber(value)
	if !ok || used != 0 {
		return false
	}
	return rootSVGConstrainDimension(root, axis, used, math.NaN()) == 0
}

func rootSVGHasZeroViewportDimension(root *svgNode) bool {
	return rootSVGDimensionIsZero(root, "width") || rootSVGDimensionIsZero(root, "height")
}

// rootSVGScaledDimension computes value*numerator/denominator without
// overflowing an intermediate product when the final positive result is
// representable. It reports false when the result is zero, non-finite, or
// cannot be represented as a float64.
// rootSVGScaledProductRatio evaluates value*a*b/(c*d) using
// mantissa/exponent arithmetic so intermediate products do not overflow or
// underflow before the final result is known.
func rootSVGScaledProductRatio(value, a, b, c, d float64) (float64, bool) {
	values := [...]float64{value, a, b, c, d}
	var mantissas [5]float64
	exponent := 0
	for i, v := range values {
		if v <= 0 || !finiteMatrixValue(v) {
			return 0, false
		}
		m, e := math.Frexp(v)
		mantissas[i] = m
		if i < 3 {
			exponent += e
		} else {
			exponent -= e
		}
	}
	mantissa := (mantissas[0] * mantissas[1] * mantissas[2]) /
		(mantissas[3] * mantissas[4])
	result := math.Ldexp(mantissa, exponent)
	return result, result > 0 && finiteMatrixValue(result)
}

func rootSVGScaledDimension(value, numerator, denominator float64) (float64, bool) {
	if value <= 0 || numerator <= 0 || denominator <= 0 ||
		!finiteMatrixValue(value) || !finiteMatrixValue(numerator) || !finiteMatrixValue(denominator) {
		return 0, false
	}
	vm, ve := math.Frexp(value)
	nm, ne := math.Frexp(numerator)
	dm, de := math.Frexp(denominator)
	result := math.Ldexp((vm*nm)/dm, ve+ne-de)
	return result, result > 0 && finiteMatrixValue(result)
}

func rootSVGIntrinsicSize(root *svgNode, fallbackWidth, fallbackHeight float64) (float64, float64) {
	widthValue := rootSVGDimensionValue(root, "width")
	heightValue := rootSVGDimensionValue(root, "height")
	width := number(widthValue, -1)
	height := number(heightValue, -1)
	var resolvedWidth, resolvedHeight float64
	if width > 0 && height > 0 && finiteMatrixValue(width) && finiteMatrixValue(height) {
		resolvedWidth, resolvedHeight = width, height
	} else {
		_, _, viewBoxWidth, viewBoxHeight, hasViewBox, _ := parseViewBox(root.attrs["viewBox"])
		if hasViewBox && viewBoxWidth > 0 && viewBoxHeight > 0 {
			// A single absolute intrinsic dimension combines with the viewBox
			// ratio to determine the other intrinsic dimension. Percentages and
			// auto remain non-intrinsic and therefore do not enter this branch.
			switch {
			case width > 0 && finiteMatrixValue(width):
				resolvedWidth = width
				if derived, ok := rootSVGScaledDimension(width, viewBoxHeight, viewBoxWidth); ok {
					resolvedHeight = derived
				} else {
					resolvedHeight = fallbackHeight
				}
			case height > 0 && finiteMatrixValue(height):
				resolvedHeight = height
				if derived, ok := rootSVGScaledDimension(height, viewBoxWidth, viewBoxHeight); ok {
					resolvedWidth = derived
				} else {
					resolvedWidth = fallbackWidth
				}
			default:
				resolvedWidth, resolvedHeight = viewBoxWidth, viewBoxHeight
			}
		} else {
			// Negative dimensions are invalid CSS sizes and are ignored. Zero
			// dimensions disable painting, but must not become a negative/zero
			// denominator while the output raster size is being inferred.
			resolvedWidth = number(widthValue, math.NaN())
			resolvedHeight = number(heightValue, math.NaN())
			if !finiteMatrixValue(resolvedWidth) || resolvedWidth < 0 {
				resolvedWidth = fallbackWidth
			}
			if !finiteMatrixValue(resolvedHeight) || resolvedHeight < 0 {
				resolvedHeight = fallbackHeight
			}
		}
	}
	resolvedWidth = rootSVGConstrainDimension(root, "width", resolvedWidth, fallbackWidth)
	resolvedHeight = rootSVGConstrainDimension(root, "height", resolvedHeight, fallbackHeight)
	return resolvedWidth, resolvedHeight
}

// assignSVGVersion carries the selected compatibility edition into node-level
// geometry-property resolution, including bounds and nested rendering paths.
func assignSVGVersion(n *svgNode, version SVGVersion) {
	if n == nil { return }
	n.svgVersion = version
	for _, child := range n.children { assignSVGVersion(child, version) }
}

func Render(src []byte, opts Options) (img *image.RGBA, err error) {
	defer func(){if v:=recover();v!=nil{img=nil;err=fmt.Errorf("%w: %v",ErrRenderPanic,v)}}()
	if len(bytes.TrimSpace(src))==0{return nil,ErrEmptySVG}
	if opts.MaxInputBytes<=0{opts.MaxInputBytes=16<<20}
	if int64(len(src))>opts.MaxInputBytes{return nil,ErrInputTooLarge}
	src, e := decodeSVGInput(src, opts.MaxInputBytes)
	if e != nil { return nil, e }
	if opts.Width<0||opts.Height<0{return nil,ErrInvalidSize}
	if opts.SVGVersion != SVGVersion2 && opts.SVGVersion != SVGVersion11 { return nil, ErrInvalidSVGVersion }
	baseURI, baseErr := parseDocumentBaseURI(opts.BaseURI)
	if baseErr != nil { return nil, baseErr }
	w,h:=opts.Width,opts.Height
	if w==0&&h==0{w,h=256,256}
	root, e := parseSVG(bytes.NewReader(src))
	if e != nil { return nil, fmt.Errorf("svg2image: parse SVG: %w", e) }
	assignSVGVersion(root, opts.SVGVersion)
	if err := assignEffectiveBaseURIs(root, baseURI); err != nil { return nil, fmt.Errorf("svg2image: resolve XML Base: %w", err) }
	_, _, _, _, hasViewBox, viewBoxErr := parseViewBox(root.attrs["viewBox"])
	if viewBoxErr != nil { return nil, fmt.Errorf("svg2image: parse SVG viewport: %w", viewBoxErr) }
	vw, vh := rootSVGIntrinsicSize(root, float64(max(w, 1)), float64(max(h, 1)))
	if !hasViewBox {
		// Without a viewBox, the root viewport itself defines user space.
		// rootSVGIntrinsicSize has already applied the absolute-length pair
		// when available and output-size fallbacks otherwise.
	}
	if w == 0 { if vw <= 0 || vh <= 0 { return nil, ErrInvalidSize }; w = max(1, int(float64(h)*vw/vh+0.5)) }
	if h == 0 { if vw <= 0 || vh <= 0 { return nil, ErrInvalidSize }; h = max(1, int(float64(w)*vh/vw+0.5)) }
	if w <= 0 || h <= 0 { return nil, ErrInvalidSize }
	limit := opts.MaxPixels
	if limit <= 0 { limit = 64 << 20 }
	if int64(w) > limit/int64(h) { return nil, ErrPixelLimit }
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	if opts.Background != nil { draw.Draw(dst, dst.Bounds(), &image.Uniform{C: opts.Background}, image.Point{}, draw.Src) }
	languageBudget := &temporarySurfaceBudget{preferredLanguages: append([]string(nil), opts.Languages...), svgVersion: opts.SVGVersion}
	if opts.FontProvider != nil { languageBudget.fontProvider = foreignFontProviderAdapter{provider:opts.FontProvider,budget:languageBudget} }
	defer func() {
		if closeErr := languageBudget.closeForeignFontFaces(); closeErr != nil {
			if err == nil { img = nil; err = fmt.Errorf("svg2image: close render font faces: %w", closeErr) } else { err = errors.Join(err, closeErr) }
		}
	}()
	if _, _, e = renderTreeWithBudget(root, dst, languageBudget); e != nil { return nil, fmt.Errorf("svg2image: render SVG: %w", e) }
	return dst, nil
}

// decodeSVGInput accepts plain SVG, gzip-compressed SVG, and zlib-wrapped
// DEFLATE SVG streams. Both the compressed input (checked by callers) and
// expanded document are bounded by MaxInputBytes to prevent decompression
// bombs from bypassing the normal input limit.
func decodeSVGInput(src []byte, maxBytes int64) ([]byte, error) {
	if maxBytes <= 0 { maxBytes = 16 << 20 }
	var reader io.ReadCloser
	if len(src) >= 2 && src[0] == 0x1f && src[1] == 0x8b {
		gzipReader, err := gzip.NewReader(bytes.NewReader(src))
		if err != nil { return nil, fmt.Errorf("svg2image: open gzip SVG stream: %w", err) }
		reader = gzipReader
	} else if len(src) >= 2 && src[0]&0x0f == 8 && src[0]>>4 <= 7 &&
		(uint16(src[0])<<8|uint16(src[1]))%31 == 0 {
		zlibReader, err := zlib.NewReader(bytes.NewReader(src))
		if err != nil { return nil, fmt.Errorf("svg2image: open zlib SVG stream: %w", err) }
		reader = zlibReader
	} else {
		return src, nil
	}
	defer reader.Close()
	readLimit := maxBytes
	if readLimit < int64(^uint64(0)>>1) { readLimit++ }
	decoded, err := io.ReadAll(io.LimitReader(reader, readLimit))
	if err != nil { return nil, fmt.Errorf("svg2image: decompress SVG stream: %w", err) }
	if int64(len(decoded)) > maxBytes { return nil, ErrInputTooLarge }
	if len(bytes.TrimSpace(decoded)) == 0 { return nil, ErrEmptySVG }
	return decoded, nil
}

func readInput(r io.Reader, maxBytes int64) ([]byte, error) {
	if r == nil {
		return nil, ErrNilReader
	}
	if maxBytes <= 0 {
		maxBytes = 16 << 20
	}

	// Read one byte beyond the configured limit so oversized streams are
	// rejected without buffering the entire input. Avoid overflowing when
	// callers explicitly configure the largest int64 limit.
	readLimit := maxBytes
	if readLimit < int64(^uint64(0)>>1) {
		readLimit++
	}
	data, err := io.ReadAll(io.LimitReader(r, readLimit))
	if err != nil {
		return nil, fmt.Errorf("svg2image: read SVG: %w", err)
	}
	if int64(len(data)) > maxBytes {
		return nil, ErrInputTooLarge
	}
	return data, nil
}

func RenderReader(r io.Reader, opts Options) (*image.RGBA, error) {
	data, err := readInput(r, opts.MaxInputBytes)
	if err != nil {
		return nil, err
	}
	return Render(data, opts)
}

func Convert(src []byte,format string,opts Options)([]byte,error){
	format=strings.ToLower(strings.TrimPrefix(strings.TrimSpace(format),"."))
	switch format{case "png","jpg","jpeg","gif","bmp":default:return nil,fmt.Errorf("%w: %q",ErrUnsupportedFormat,format)}
	img,err:=Render(src,opts);if err!=nil{return nil,err}
	var out bytes.Buffer
	switch format{case "png":err=png.Encode(&out,img);case "jpg","jpeg":err=jpeg.Encode(&out,img,&jpeg.Options{Quality:90});case "gif":err=gif.Encode(&out,img,nil);case "bmp":err=encodeBMP(&out,img)}
	if err!=nil{return nil,fmt.Errorf("svg2image: encode image: %w",err)}
	return out.Bytes(),nil
}
func ConvertReader(r io.Reader, format string, opts Options) ([]byte, error) {
	format = strings.ToLower(strings.TrimPrefix(strings.TrimSpace(format), "."))
	switch format {
	case "png", "jpg", "jpeg", "gif", "bmp":
	default:
		return nil, fmt.Errorf("%w: %q", ErrUnsupportedFormat, format)
	}

	data, err := readInput(r, opts.MaxInputBytes)
	if err != nil {
		return nil, err
	}
	return Convert(data, format, opts)
}
func ToPNG(src []byte,width,height int)([]byte,error){opts:=DefaultOptions();opts.Width,opts.Height=width,height;return Convert(src,"png",opts)}
