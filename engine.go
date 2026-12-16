package svg2image

import (
	"bufio"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

var (
	ErrUnsupportedElement = errors.New("svg2image: unsupported SVG element")
	ErrUnsupportedTransform = errors.New("svg2image: invalid or unsupported SVG transform")
	ErrDocumentTooComplex = errors.New("svg2image: SVG document exceeds structural limits")
)

// Structural limits keep the in-memory node tree bounded even when callers
// deliberately provide deeply nested or attribute-heavy XML.
const (
	maxSVGElementDepth = 256
	maxSVGElementCount = 100000
	maxSVGAttributesPerElement = 256
	maxSVGReferenceDepth = 256
	maxCSSNestingDepth = 256
)

// enableBackgroundMode models the SVG 1.1 enable-background property.
// The property is deprecated by Filter Effects Level 1, but is parsed here
// for the renderer's explicit SVG 1.1 BackgroundImage compatibility path.
type enableBackgroundMode uint8

const (
	enableBackgroundAccumulate enableBackgroundMode = iota
	enableBackgroundNew
	enableBackgroundInherit
)

type enableBackgroundRegion struct {
	x, y, width, height float64
}

type enableBackground struct {
	mode enableBackgroundMode
	region enableBackgroundRegion
	hasRegion bool
	regionValid bool
}

// parseEnableBackground parses the SVG 1.1 value grammar. The property is
// non-inherited; the explicit "inherit" keyword is retained for the caller
// to resolve against the parent computed value.
// computedEnableBackground resolves the non-inherited SVG 1.1 property.
// An absent declaration uses the initial value (accumulate); only an explicit
// inherit keyword copies the parent's computed value.
func computedEnableBackground(n *svgNode, parent enableBackground) (enableBackground, error) {
	raw, declared := styleProperty(n, "enable-background")
	if !declared {
		return enableBackground{mode: enableBackgroundAccumulate, regionValid: true}, nil
	}
	value, err := parseEnableBackground(raw)
	if err != nil {
		return enableBackground{}, err
	}
	if value.mode == enableBackgroundInherit {
		return parent, nil
	}
	return value, nil
}

func parseEnableBackground(raw string) (enableBackground, error) {
	value := strings.TrimSpace(strings.ToLower(raw))
	if value == "" || value == "accumulate" {
		return enableBackground{mode: enableBackgroundAccumulate, regionValid: true}, nil
	}
	if value == "inherit" {
		return enableBackground{mode: enableBackgroundInherit, regionValid: true}, nil
	}
	fields := strings.Fields(strings.ReplaceAll(value, ",", " "))
	if len(fields) == 0 || fields[0] != "new" {
		return enableBackground{}, fmt.Errorf("invalid SVG enable-background value %q", raw)
	}
	result := enableBackground{mode: enableBackgroundNew, regionValid: true}
	if len(fields) == 1 {
		return result, nil
	}
	if len(fields) > 5 {
		return enableBackground{}, fmt.Errorf("SVG enable-background new region accepts at most four numbers")
	}
	values := [4]float64{}
	for i, field := range fields[1:] {
		parsed, err := strconv.ParseFloat(field, 64)
		if err != nil || !finiteMatrixValue(parsed) {
			return enableBackground{}, fmt.Errorf("invalid SVG enable-background region coordinate %q", field)
		}
		values[i] = parsed
	}
	if len(fields) >= 4 && values[2] < 0 || len(fields) == 5 && values[3] < 0 {
		return enableBackground{}, fmt.Errorf("SVG enable-background region width and height must not be negative")
	}
	if len(fields) != 5 {
		// SVG 1.1 says an incomplete region disables background-image access.
		result.regionValid = false
		return result, nil
	}
	result.region = enableBackgroundRegion{x: values[0], y: values[1], width: values[2], height: values[3]}
	result.hasRegion = true
	return result, nil
}

// backgroundContext is a renderer-owned scope frame. Its optional surface
// stores completed child contributions independently from the immediate
// destination, preventing accidental SourceGraphic/destination aliasing.
// enabled reports whether this SVG 1.1 value exposes a background image.
// A zero-sized explicit region disables background access.
func (value enableBackground) enabled() bool {
	return value.mode == enableBackgroundNew && value.regionValid &&
		(!value.hasRegion || value.region.width > 0 && value.region.height > 0)
}

type backgroundContext struct {
	parent *backgroundContext
	generation uint64
	mode enableBackgroundMode
	region enableBackgroundRegion
	hasRegion bool
	value enableBackground
	surface *image.RGBA
	release func()
	available bool
	regionTransform matrix
	regionInverse affineInverse
	regionDeviceBounds image.Rectangle
	regionMapped bool
	regionEmpty bool
}

// configureBackgroundRegion maps an explicit user-space region through
// the scope's composed transform and clips its device-space bounds.
func configureBackgroundRegion(frame *backgroundContext, transform matrix, bounds image.Rectangle) error {
	if frame == nil || !frame.hasRegion {
		return nil
	}
	if !transform.finite() {
		return fmt.Errorf("%w: non-finite enable-background region transform", ErrUnsupportedTransform)
	}
	region := frame.region
	maxX, maxY := region.x+region.width, region.y+region.height
	if !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) {
		return fmt.Errorf("%w: enable-background region bounds overflow", ErrUnsupportedTransform)
	}
	inverse, invertible := newAffineInverse(transform)
	frame.regionTransform = transform
	frame.regionMapped = true
	frame.regionDeviceBounds = image.Rectangle{}
	frame.regionEmpty = true
	if !invertible {
		return nil
	}
	corners := [][2]float64{{region.x, region.y}, {maxX, region.y}, {maxX, maxY}, {region.x, maxY}}
	minX, minY := math.Inf(1), math.Inf(1)
	maxDeviceX, maxDeviceY := math.Inf(-1), math.Inf(-1)
	for _, corner := range corners {
		x, y := transform.point(corner[0], corner[1])
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) {
			return fmt.Errorf("%w: enable-background region transform overflow", ErrUnsupportedTransform)
		}
		minX, minY = math.Min(minX, x), math.Min(minY, y)
		maxDeviceX, maxDeviceY = math.Max(maxDeviceX, x), math.Max(maxDeviceY, y)
	}
	minX = math.Max(minX, float64(bounds.Min.X))
	minY = math.Max(minY, float64(bounds.Min.Y))
	maxDeviceX = math.Min(maxDeviceX, float64(bounds.Max.X))
	maxDeviceY = math.Min(maxDeviceY, float64(bounds.Max.Y))
	if maxDeviceX <= minX || maxDeviceY <= minY {
		return nil
	}
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	if minX < float64(minInt) || minY < float64(minInt) ||
		maxDeviceX < float64(minInt) || maxDeviceY < float64(minInt) ||
		minX >= float64(maxInt) || minY >= float64(maxInt) ||
		maxDeviceX >= float64(maxInt) || maxDeviceY >= float64(maxInt) {
		return fmt.Errorf("%w: enable-background device bounds exceed integer coordinates", ErrUnsupportedTransform)
	}
	deviceBounds := image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxDeviceX)), int(math.Ceil(maxDeviceY))).Intersect(bounds)
	if deviceBounds.Empty() {
		return nil
	}
	frame.regionInverse = inverse
	frame.regionDeviceBounds = deviceBounds
	frame.regionEmpty = false
	return nil
}

func backgroundPixelInRegion(frame *backgroundContext, x, y int) bool {
	if frame == nil || !frame.hasRegion {
		return true
	}
	if !frame.regionMapped || frame.regionEmpty || !image.Pt(x, y).In(frame.regionDeviceBounds) {
		return false
	}
	ux, uy, ok := frame.regionInverse.point(frame.regionTransform, float64(x)+0.5, float64(y)+0.5)
	if !ok {
		return false
	}
	maxX, maxY := frame.region.x+frame.region.width, frame.region.y+frame.region.height
	return ux >= frame.region.x && ux < maxX && uy >= frame.region.y && uy < maxY
}

func compositeSurfaceOverBackground(dst, layer *image.RGBA, opacity float64, frame *backgroundContext) {
	if dst == nil || layer == nil {
		return
	}
	if frame == nil || !frame.hasRegion {
		compositeSurfaceOver(dst, layer, opacity)
		return
	}
	bounds := dst.Bounds().Intersect(layer.Bounds()).Intersect(frame.regionDeviceBounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if !backgroundPixelInRegion(frame, x, y) {
				continue
			}
			i := layer.PixOffset(x, y)
			a := layer.Pix[i+3]
			if a == 0 {
				continue
			}
			c := color.NRGBA{
				R: uint8(min(255, uint32(layer.Pix[i])*255/uint32(a))),
				G: uint8(min(255, uint32(layer.Pix[i+1])*255/uint32(a))),
				B: uint8(min(255, uint32(layer.Pix[i+2])*255/uint32(a))),
				A: uint8(float64(a)*opacity + 0.5),
			}
			blend(dst, x, y, c)
		}
	}
}

func (b *temporarySurfaceBudget) currentEnableBackground() enableBackground {
	if b == nil || b.background == nil {
		return enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	}
	return b.background.value
}

// pushBackgroundScope records a container's computed SVG 1.1 background
// policy. It deliberately allocates no pixels; the later accumulation
// boundary owns surface creation. The returned closure restores the exact
// previous scope and is safe to defer on every traversal exit path.
func (b *temporarySurfaceBudget) pushBackgroundScope(value enableBackground) func() {
	if b == nil {
		return func() {}
	}
	previous := b.background
	frame := &backgroundContext{
		parent: previous,
		mode: value.mode,
		region: value.region,
		hasRegion: value.hasRegion,
		value: value,
	}
	if value.mode == enableBackgroundNew {
		frame.available = value.enabled()
	} else if previous != nil {
		frame.available = previous.available
		frame.surface = previous.surface
	}
	b.background = frame
	restored := false
	return func() {
		// Scope restoration is stack-ordered. An outer restore attempted
		// while a child is active must wait rather than releasing resources
		// still visible to that child or replacing the current frame.
		if b.background != frame {
			return
		}
		// A caller may explicitly restore and also defer the same closure.
		// Make restoration one-shot so a later invocation cannot pop a newer
		// nested scope back to this frame's parent.
		if restored {
			return
		}
		restored = true
		// Pattern cache keys and fast paths can retain this frame after the
		// traversal leaves the scope. Invalidate those entries before releasing
		// the frame's surface so neither the tile nor its Background ancestry
		// outlives the scope that defined its pixels.
		if cache := b.patternContexts; cache != nil {
			cache.invalidateBackgroundFrame(frame)
		}
		if frame.release != nil {
			frame.release()
			frame.release = nil
			frame.surface = nil
		}
		b.background = previous
	}
}

// pushBackgroundSnapshot creates an isolated, budgeted working copy of the
// nearest enabled backdrop. It is used while rendering the children of an
// isolated accumulate container: child filters observe prior siblings, but
// the container's own post-render effects are not written into that snapshot.
func (b *temporarySurfaceBudget) pushBackgroundSnapshot(bounds image.Rectangle) (func(), error) {
	if b == nil {
		return func() {}, nil
	}
	owner := nearestBackgroundNewFrame(b)
	if owner == nil || !owner.available {
		return func() {}, nil
	}
	if err := b.ensureBackgroundSurface(bounds); err != nil {
		return nil, err
	}
	owner = nearestBackgroundNewFrame(b)
	if owner == nil || owner.surface == nil {
		return nil, errors.New("SVG background snapshot source is unavailable")
	}
	surface, release, err := b.allocate(bounds)
	if err != nil {
		return nil, err
	}
	copyBounds := bounds.Intersect(owner.surface.Bounds()).Intersect(surface.Bounds())
	for y := copyBounds.Min.Y; y < copyBounds.Max.Y; y++ {
		for x := copyBounds.Min.X; x < copyBounds.Max.X; x++ {
			// A snapshot is an independent Background input, so pixels outside
			// the owner's explicit region must not become observable through
			// consumers that inspect the snapshot surface directly.
			if !backgroundPixelInRegion(owner, x, y) {
				continue
			}
			si, di := owner.surface.PixOffset(x, y), surface.PixOffset(x, y)
			copy(surface.Pix[di:di+4], owner.surface.Pix[si:si+4])
		}
	}
	previous := b.background
	snapshot := &backgroundContext{
		parent: previous,
		generation: owner.generation,
		mode: enableBackgroundNew,
		region: owner.region,
		hasRegion: owner.hasRegion,
		value: b.currentEnableBackground(),
		surface: surface,
		release: release,
		available: owner.available,
		regionTransform: owner.regionTransform,
		regionInverse: owner.regionInverse,
		regionDeviceBounds: owner.regionDeviceBounds,
		regionMapped: owner.regionMapped,
		regionEmpty: owner.regionEmpty,
	}
	b.background = snapshot
	restored := false
	return func() {
		if b.background != snapshot || restored {
			return
		}
		restored = true
		if cache := b.patternContexts; cache != nil {
			cache.invalidateBackgroundFrame(snapshot)
		}
		if snapshot.release != nil {
			snapshot.release()
			snapshot.release = nil
			snapshot.surface = nil
		}
		b.background = previous
	}, nil
}

// ensureBackgroundSurface lazily creates the destination-sized canvas
// owned by the nearest new scope. Filter-input availability is independent of
// canvas ownership: an unavailable new scope still owns its child-paint buffer.
// Explicit regions are applied when seeding and publishing pixels.
func (b *temporarySurfaceBudget) ensureBackgroundSurface(bounds image.Rectangle) error {
	if b == nil {
		return nil
	}
	frame := nearestBackgroundNewFrame(b)
	if frame == nil || frame.surface != nil {
		return nil
	}
	surface, release, err := b.allocate(bounds)
	if err != nil {
		return err
	}
	frame.surface = surface
	frame.release = release
	frame.generation++
	return nil
}

// accumulateBackgroundSurface adds a completed foreground contribution to
// the nearest active new-scope surface. Accumulate frames share their
// ancestor's surface and never own or release it.
func (b *temporarySurfaceBudget) accumulateBackgroundSurface(layer *image.RGBA, opacity float64) {
	if b == nil || layer == nil {
		return
	}
	frame := nearestBackgroundNewFrame(b)
	if frame == nil || frame.surface == nil {
		return
	}
	compositeSurfaceOverBackground(frame.surface, layer, opacity, frame)
	frame.generation++
}

type svgNode struct {
	name string
	namespaceURI string
	attrs map[string]string
	text string
	parent *svgNode
	children []*svgNode
}

type svgStyle struct {
	fill color.Color
	fillRef string
	strokeRef string
	contextFill color.Color
	contextFillRef string
	contextFillBounds floatBounds
	contextFillTransform matrix
	contextFillUserTransform matrix
	contextStroke color.Color
	contextStrokeRef string
	contextStrokeBounds floatBounds
	contextStrokeTransform matrix
	contextStrokeUserTransform matrix
	fillPaintContext bool
	fillPaintBounds floatBounds
	fillPaintTransform matrix
	fillPaintUserTransform matrix
	strokePaintContext bool
	strokePaintBounds floatBounds
	strokePaintTransform matrix
	strokePaintUserTransform matrix
	currentColor color.Color
	visibility string
	colorInterpolationFilters string
	stroke color.Color
	strokeWidth float64
	opacity float64
	fillOpacity float64
	strokeOpacity float64
	fillRule string
	clipRule string
	clipGeometry bool
	lineCap string
	lineJoin string
	miterLimit float64
	dashArray []float64
	dashOffset float64
	nonScalingStroke bool
	markerStart string
	markerMid string
	markerEnd string
	fontSize float64
	// customPropertyFallback carries inherited use-host scopes into referenced
	// instance trees; entries are ordered nearest host first.
	customPropertyFallback []cssCustomPropertyScope
}type matrix struct { a,b,c,d,e,f float64 }

func (m matrix) finite() bool {
	return finiteMatrixValue(m.a) && finiteMatrixValue(m.b) &&
		finiteMatrixValue(m.c) && finiteMatrixValue(m.d) &&
		finiteMatrixValue(m.e) && finiteMatrixValue(m.f)
}

func finiteMatrixValue(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func identity() matrix { return matrix{a:1,d:1} }
func (m matrix) point(x, y float64) (float64, float64) {
	return math.FMA(m.a, x, math.FMA(m.c, y, m.e)),
		math.FMA(m.b, x, math.FMA(m.d, y, m.f))
}
func matrixMaxScale(m matrix) float64 {
	// For a 2x2 matrix, the largest singular value can be written as the
	// average of two hypot terms. This avoids squaring the determinant and
	// subtracting nearly equal values in the discriminant.
	scale := math.Max(math.Max(math.Abs(m.a), math.Abs(m.b)),
		math.Max(math.Abs(m.c), math.Abs(m.d)))
	if !finiteMatrixValue(scale) {
		return math.Inf(1)
	}
	if scale == 0 {
		return 0
	}
	a, b, c, d := m.a/scale, m.b/scale, m.c/scale, m.d/scale
	singular := (math.Hypot(a+d, b-c) + math.Hypot(a-d, b+c)) / 2
	return scale * singular
}
func multiplyFiniteMatrices(m, n matrix) (matrix, error) {
	result := m.mul(n)
	if !result.finite() {
		return matrix{}, fmt.Errorf("transform composition produced non-finite matrix")
	}
	return result, nil
}

func (m matrix) mul(n matrix) matrix {
	return matrix{
		a: math.FMA(m.a, n.a, m.c*n.b),
		b: math.FMA(m.b, n.a, m.d*n.b),
		c: math.FMA(m.a, n.c, m.c*n.d),
		d: math.FMA(m.b, n.c, m.d*n.d),
		e: math.FMA(m.a, n.e, math.FMA(m.c, n.f, m.e)),
		f: math.FMA(m.b, n.e, math.FMA(m.d, n.f, m.f)),
	}
}

// affineInverse maps device-space points back into the untransformed user
// coordinate system. Normalizing the linear coefficients before taking the
// determinant avoids overflow and underflow for uniformly extreme scales.
type affineInverse struct {
	a, b, c, d float64
	invScaleX, invScaleY float64
	det float64
}

func newAffineInverse(m matrix) (affineInverse, bool) {
	// Scale the two columns independently. A single global scale would
	// underflow the smaller column for highly anisotropic transforms.
	scaleX := math.Max(math.Abs(m.a), math.Abs(m.b))
	scaleY := math.Max(math.Abs(m.c), math.Abs(m.d))
	if !finiteMatrixValue(scaleX) || !finiteMatrixValue(scaleY) || scaleX == 0 || scaleY == 0 {
		return affineInverse{}, false
	}
	invScaleX, invScaleY := 1/scaleX, 1/scaleY
	if !finiteMatrixValue(invScaleX) || !finiteMatrixValue(invScaleY) {
		return affineInverse{}, false
	}
	a, b, c, d := m.a/scaleX, m.b/scaleX, m.c/scaleY, m.d/scaleY
	det := math.FMA(a, d, -b*c)
	if !finiteMatrixValue(det) || det == 0 {
		return affineInverse{}, false
	}
	return affineInverse{a: a, b: b, c: c, d: d, invScaleX: invScaleX, invScaleY: invScaleY, det: det}, true
}

func (inv affineInverse) point(m matrix, px, py float64) (float64, float64, bool) {
	sx, sy := px-m.e, py-m.f
	if !finiteMatrixValue(sx) || !finiteMatrixValue(sy) {
		return 0, 0, false
	}
	x := (math.FMA(inv.d, sx, -inv.c*sy) / inv.det) * inv.invScaleX
	y := (math.FMA(-inv.b, sx, inv.a*sy) / inv.det) * inv.invScaleY
	return x, y, finiteMatrixValue(x) && finiteMatrixValue(y)
}


// isXMLNCName validates an XML 1.0 Fifth Edition NCName. Namespace
// prefixes and local names use NCName rather than the broader XML Name
// production, so colons are deliberately excluded.
func isXMLNCName(value string) bool {
	if value == "" {
		return false
	}
	first := true
	for _, r := range value {
		valid := false
		if first {
			valid = r == '_' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' ||
				(r >= 0xC0 && r <= 0xD6) || (r >= 0xD8 && r <= 0xF6) ||
				(r >= 0xF8 && r <= 0x2FF) || (r >= 0x370 && r <= 0x37D) ||
				(r >= 0x37F && r <= 0x1FFF) || (r >= 0x200C && r <= 0x200D) ||
				(r >= 0x2070 && r <= 0x218F) || (r >= 0x2C00 && r <= 0x2FEF) ||
				(r >= 0x3001 && r <= 0xD7FF) || (r >= 0xF900 && r <= 0xFDCF) ||
				(r >= 0xFDF0 && r <= 0xFFFD) || (r >= 0x10000 && r <= 0xEFFFF)
		} else {
			valid = r == '_' || r == '-' || r == '.' || r >= '0' && r <= '9' ||
				r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r == 0xB7 ||
				(r >= 0xC0 && r <= 0xD6) || (r >= 0xD8 && r <= 0xF6) ||
				(r >= 0xF8 && r <= 0x2FF) || (r >= 0x300 && r <= 0x36F) ||
				(r >= 0x370 && r <= 0x37D) || (r >= 0x37F && r <= 0x1FFF) ||
				(r >= 0x200C && r <= 0x200D) || (r >= 0x203F && r <= 0x2040) ||
				(r >= 0x2070 && r <= 0x218F) || (r >= 0x2C00 && r <= 0x2FEF) ||
				(r >= 0x3001 && r <= 0xD7FF) || (r >= 0xF900 && r <= 0xFDCF) ||
				(r >= 0xFDF0 && r <= 0xFFFD) || (r >= 0x10000 && r <= 0xEFFFF)
		}
		if !valid {
			return false
		}
		first = false
	}
	return true
}

func resolveRawXMLName(raw xml.Name, scope map[string]string, useDefault bool) (xml.Name, error) {
	if raw.Space == "" {
		if useDefault {
			return xml.Name{Space: scope[""], Local: raw.Local}, nil
		}
		return raw, nil
	}
	uri, declared := scope[raw.Space]
	if !declared || uri == "" {
		return xml.Name{}, fmt.Errorf("undeclared namespace prefix %q", raw.Space)
	}
	return xml.Name{Space: uri, Local: raw.Local}, nil
}

func validateXMLAttributes(attrs []xml.Attr) error {
	seen := make(map[xml.Name]struct{}, len(attrs))
	for _, attr := range attrs {
		if _, exists := seen[attr.Name]; exists {
			return errors.New("duplicate XML attribute")
		}
		seen[attr.Name] = struct{}{}
		isDefaultDeclaration := attr.Name.Space == "" && attr.Name.Local == "xmlns"
		isPrefixedDeclaration := attr.Name.Space == "xmlns"
		if !isDefaultDeclaration && !isPrefixedDeclaration {
			continue
		}
		prefix := attr.Name.Local
		uri := attr.Value
		if isDefaultDeclaration { prefix = "" }
		if prefix == "xmlns" {
			return errors.New("the xmlns prefix cannot be declared")
		}
		if prefix == "xml" {
			if uri != "http://www.w3.org/XML/1998/namespace" {
				return errors.New("the xml prefix must be bound to its reserved namespace")
			}
			continue
		}
		if uri == "http://www.w3.org/XML/1998/namespace" || uri == "http://www.w3.org/2000/xmlns/" {
			return errors.New("reserved XML namespace cannot be bound to this prefix")
		}
		if prefix != "" && uri == "" {
			return errors.New("a prefixed namespace declaration cannot be empty")
		}
	}
	return nil
}
var xmlDeclarationPattern = regexp.MustCompile(`^version[ \t\r\n]*=[ \t\r\n]*(?:"1\.0"|'1\.0')(?:[ \t\r\n]+encoding[ \t\r\n]*=[ \t\r\n]*(?:"[A-Za-z][A-Za-z0-9._-]*"|'[A-Za-z][A-Za-z0-9._-]*'))?(?:[ \t\r\n]+standalone[ \t\r\n]*=[ \t\r\n]*(?:"(?:yes|no)"|'(?:yes|no)'))?[ \t\r\n]*$`)

func validateXMLDeclaration(instruction []byte) error {
	if !xmlDeclarationPattern.Match(instruction) {
		return errors.New("malformed XML declaration")
	}
	return nil
}
// isXMLWhitespace reports whether data contains only the four whitespace
// characters permitted by the XML grammar (space, tab, carriage return, LF).
// Unicode whitespace such as NBSP is character data, not document markup.
// isValidXML10String reports whether every rune belongs to the XML 1.0
// Fifth Edition Char production. UTF-8 decoding is handled by encoding/xml;
// this additionally rejects forbidden control characters in token content.
func isValidXML10String(value string) bool {
	for _, r := range value {
		if r == 0x9 || r == 0xA || r == 0xD ||
			(r >= 0x20 && r <= 0xD7FF) ||
			(r >= 0xE000 && r <= 0xFFFD) ||
			(r >= 0x10000 && r <= 0x10FFFF) {
			continue
		}
		return false
	}
	return true
}

func isXMLWhitespace(data []byte) bool {
	for _, b := range data {
		if b != ' ' && b != '\t' && b != '\r' && b != '\n' {
			return false
		}
	}
	return true
}

func parseSVG(r io.Reader) (*svgNode,error) {
	input := bufio.NewReader(r)
	if prefix, _ := input.Peek(3); len(prefix) == 3 && prefix[0] == 0xEF && prefix[1] == 0xBB && prefix[2] == 0xBF {
		_, _ = input.Discard(3)
	}
	dec:=xml.NewDecoder(input)
	var root *svgNode
	stack:=make([]*svgNode,0,16)
	elementNames := make([]xml.Name, 0, 16)
	namespaceScopes := make([]map[string]string, 0, 16)
	rootUsesSVGNamespace := false
	elementCount:=0
	seenXMLToken := false
	for {
		tok,err:=dec.RawToken()
		if err==io.EOF { break }
		if err!=nil { return nil,fmt.Errorf("invalid XML: %w",err) }
		if instruction, ok := tok.(xml.ProcInst); ok && strings.EqualFold(instruction.Target, "xml") {
			if instruction.Target != "xml" || seenXMLToken {
				return nil, errors.New("XML declaration must appear exactly once at the start of the document")
			}
			if err := validateXMLDeclaration(instruction.Inst); err != nil {
				return nil, err
			}
		}
		seenXMLToken = true
		switch t:=tok.(type) {
		case xml.StartElement:
			// Enforce structural limits before copying namespace scopes or
			// allocating per-element attribute maps.
			if len(stack) >= maxSVGElementDepth || len(t.Attr) > maxSVGAttributesPerElement {
				return nil, ErrDocumentTooComplex
			}
			elementCount++
			if elementCount > maxSVGElementCount {
				return nil, ErrDocumentTooComplex
			}
			if !isXMLNCName(t.Name.Local) || t.Name.Space != "" && !isXMLNCName(t.Name.Space) {
				return nil, errors.New("invalid XML qualified element name")
			}
			if !isValidXML10String(t.Name.Space) || !isValidXML10String(t.Name.Local) {
				return nil, errors.New("invalid XML character in element name")
			}
			for _, attr := range t.Attr {
				if !isXMLNCName(attr.Name.Local) || attr.Name.Space != "" && !isXMLNCName(attr.Name.Space) {
					return nil, errors.New("invalid XML qualified attribute name")
				}
				if !isValidXML10String(attr.Name.Space) || !isValidXML10String(attr.Name.Local) || !isValidXML10String(attr.Value) {
					return nil, errors.New("invalid XML character in attribute")
				}
			}
			namespaceScope := map[string]string{"xml": "http://www.w3.org/XML/1998/namespace"}
			if len(namespaceScopes) > 0 {
				for prefix, uri := range namespaceScopes[len(namespaceScopes)-1] {
					namespaceScope[prefix] = uri
				}
			}
			for _, attr := range t.Attr {
				if attr.Name.Space == "xmlns" {
					namespaceScope[attr.Name.Local] = attr.Value
				} else if attr.Name.Space == "" && attr.Name.Local == "xmlns" {
					namespaceScope[""] = attr.Value
				}
			}
			rawElementName := t.Name
			resolvedElementName, err := resolveRawXMLName(rawElementName, namespaceScope, true)
			if err != nil {
				return nil, fmt.Errorf("invalid XML element name: %w", err)
			}
			resolvedAttrs := make([]xml.Attr, len(t.Attr))
			for i, attr := range t.Attr {
				resolvedAttrs[i] = attr
				if attr.Name.Space == "xmlns" || attr.Name.Space == "" && attr.Name.Local == "xmlns" {
					continue
				}
				resolvedAttrs[i].Name, err = resolveRawXMLName(attr.Name, namespaceScope, false)
				if err != nil {
					return nil, fmt.Errorf("invalid XML attribute name: %w", err)
				}
			}
			if err := validateXMLAttributes(resolvedAttrs); err != nil {
				return nil, fmt.Errorf("invalid XML attributes: %w", err)
			}
			t.Name = resolvedElementName
			t.Attr = resolvedAttrs
			namespaceScopes = append(namespaceScopes, namespaceScope)
			name := t.Name.Local
			if root == nil {
				rootUsesSVGNamespace = t.Name.Space == "http://www.w3.org/2000/svg"
			}
			if t.Name.Space != "" && t.Name.Space != "http://www.w3.org/2000/svg" || t.Name.Space == "" && root != nil && rootUsesSVGNamespace {
				// Foreign-namespace elements must not masquerade as supported
				// SVG elements merely because their local names happen to match.
				name = "{" + t.Name.Space + "}" + t.Name.Local
			}
			n:=&svgNode{name:name,namespaceURI:t.Name.Space,attrs:make(map[string]string,len(t.Attr))}
			for _, a := range t.Attr {
				// Namespace declarations affect name resolution but are not
				// ordinary SVG attributes and must not enter the render tree.
				if a.Name.Space == "xmlns" || a.Name.Space == "" && a.Name.Local == "xmlns" {
					continue
				}
				key := a.Name.Local
				if a.Name.Space == "http://www.w3.org/1999/xlink" && a.Name.Local == "href" {
					// XLink href is the one legacy namespaced attribute that
					// participates in SVG reference fallback.
					key = "xlink:href"
				} else if a.Name.Space != "" {
					// Do not let attributes from unrelated namespaces alias
					// unqualified SVG attributes with the same local name.
					key = "{" + a.Name.Space + "}" + a.Name.Local
				}
				n.attrs[key] = a.Value
			}
			if len(stack)>0 { p:=stack[len(stack)-1]; n.parent=p; p.children=append(p.children,n) } else if root==nil { root=n } else { return nil,errors.New("multiple root elements") }
			stack=append(stack,n)
			elementNames = append(elementNames, rawElementName)
		case xml.EndElement:
			if !isXMLNCName(t.Name.Local) || t.Name.Space != "" && !isXMLNCName(t.Name.Space) {
				return nil, errors.New("invalid XML qualified closing element name")
			}
			if !isValidXML10String(t.Name.Space) || !isValidXML10String(t.Name.Local) {
				return nil, errors.New("invalid XML character in closing element name")
			}
			if len(stack)==0 || len(namespaceScopes)==0 { return nil,errors.New("unexpected closing element") }
			if _, err := resolveRawXMLName(t.Name, namespaceScopes[len(namespaceScopes)-1], true); err != nil {
				return nil, fmt.Errorf("invalid XML closing element: %w", err)
			}
			if t.Name != elementNames[len(elementNames)-1] {
				return nil, errors.New("mismatched closing element")
			}
			stack=stack[:len(stack)-1]
			elementNames=elementNames[:len(elementNames)-1]
			namespaceScopes = namespaceScopes[:len(namespaceScopes)-1]
		case xml.CharData:
			if !isValidXML10String(string(t)) {
				return nil, errors.New("invalid XML character in character data")
			}
			if len(stack) > 0 && stack[len(stack)-1].name == "style" {
				stack[len(stack)-1].text += string(t)
				if len(stack[len(stack)-1].text) > 1<<20 { return nil, ErrDocumentTooComplex }
			}
			// XML permits whitespace around the document element, but any
			// non-whitespace character data outside it makes the document
			// malformed and must not be silently discarded.
			if len(stack)==0 && !isXMLWhitespace(t) {
				return nil,errors.New("character data outside root element")
			}
		case xml.Comment:
			if !isValidXML10String(string(t)) {
				return nil, errors.New("invalid XML character in comment")
			}
		case xml.ProcInst:
			if !isValidXML10String(t.Target) || !isValidXML10String(string(t.Inst)) {
				return nil, errors.New("invalid XML character in processing instruction")
			}
		case xml.Directive:
			if !isValidXML10String(string(t)) {
				return nil, errors.New("invalid XML character in directive")
			}
			// DTD processing is intentionally unsupported. encoding/xml RawToken
			// exposes declarations as Directive tokens, including unknown
			// declarations that are not valid XML document syntax. Reject every
			// directive rather than special-casing only DOCTYPE.
			return nil, errors.New("XML directives are not supported")
		}
	}
	if root==nil || len(stack)!=0 { return nil,errors.New("incomplete SVG document") }
	if root.name!="svg" { return nil,errors.New("root element must be svg") }
	return root,nil
}

// number parses an SVG numeric value. Absolute CSS length units are converted
// to CSS pixels (96 dpi), which is the SVG user-unit basis for physical units.
// Unitless values and px values retain their numeric value.
func number(s string, fallback float64) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return fallback
	}
	i := 0
	for i < len(s) && (s[i] == '+' || s[i] == '-' || s[i] == '.' ||
		s[i] >= '0' && s[i] <= '9' || s[i] == 'e' || s[i] == 'E') {
		i++
	}
	if i == 0 {
		return fallback
	}
	v, err := strconv.ParseFloat(s[:i], 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return fallback
	}
	unit := strings.ToLower(strings.TrimSpace(s[i:]))
	switch unit {
	case "", "px":
		// CSS pixel / SVG user unit.
	case "in":
		v *= 96
	case "cm":
		v *= 96 / 2.54
	case "mm":
		v *= 96 / 25.4
	case "q":
		v *= 96 / 101.6
	case "pt":
		v *= 96 / 72
	case "pc":
		v *= 16
	default:
		return fallback
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fallback
	}
	return v
}


func parseCSSLabComponent(raw string, percentageScale float64) (float64, bool) {
	if strings.EqualFold(raw, "none") {
		return 0, true
	}
	if strings.HasSuffix(raw, "%") {
		v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(raw, "%")), 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) { return 0, false }
		return v * percentageScale / 100, true
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) { return 0, false }
	return v, true
}

func cssLabToSRGB(L, a, b float64) [3]float64 {
	fy := (L + 16) / 116
	fx := fy + a/500
	fz := fy - b/200
	const epsilon = 216.0 / 24389.0
	const kappa = 24389.0 / 27.0
	inverse := func(v float64) float64 {
		if v*v*v > epsilon { return v*v*v }
		return (116*v - 16) / kappa
	}
	x := 0.96422 * inverse(fx)
	y := 1.0
	if L > kappa*epsilon { y = math.Pow((L+16)/116, 3) } else { y = L/kappa }
	z := 0.82521 * inverse(fz)

	// Linear Bradford chromatic adaptation from the Lab D50 white to D65.
	x65 := 0.9555766*x - 0.0230393*y + 0.0631636*z
	y65 := -0.0282895*x + 1.0099416*y + 0.0210077*z
	z65 := 0.0122982*x - 0.0204830*y + 1.3299098*z
	return [3]float64{
		encodeSRGB(3.2409699419045226*x65 - 1.537383177570094*y65 - 0.498610760293*z65),
		encodeSRGB(-0.9692436362808796*x65 + 1.8759675015077202*y65 + 0.04155505740717559*z65),
		encodeSRGB(0.05563007969699366*x65 - 0.20397695888897652*y65 + 1.0569715142428786*z65),
	}
}

func cssOKLabToSRGB(L, a, b float64) [3]float64 {
	l := math.Pow(L+0.3963377774*a+0.2158037573*b, 3)
	m := math.Pow(L-0.1055613458*a-0.0638541728*b, 3)
	s := math.Pow(L-0.0894841775*a-1.2914855480*b, 3)
	return [3]float64{
		encodeSRGB(4.0767416621*l - 3.3077115913*m + 0.2309699292*s),
		encodeSRGB(-1.2684380046*l + 2.6097574011*m - 0.3413193965*s),
		encodeSRGB(-0.0041960863*l - 0.7034186147*m + 1.7076147010*s),
	}
}

// linearSRGBToOKLab converts linear-light sRGB to OKLab.
func linearSRGBToOKLab(rgb [3]float64) [3]float64 {
 l:=0.4122214708*rgb[0]+0.5363325363*rgb[1]+0.0514459929*rgb[2]
 m:=0.2119034982*rgb[0]+0.6806995451*rgb[1]+0.1073969566*rgb[2]
 s:=0.0883024619*rgb[0]+0.2817188376*rgb[1]+0.6299787005*rgb[2]
 l,m,s=math.Cbrt(l),math.Cbrt(m),math.Cbrt(s)
 return [3]float64{0.2104542553*l+0.7936177850*m-0.0040720468*s,1.9779984951*l-2.4285922050*m+0.4505937099*s,0.0259040371*l+0.7827717662*m-0.8086757660*s}
}

func okLabToLinearSRGB(v [3]float64) [3]float64 {
 l:=v[0]+0.3963377774*v[1]+0.2158037573*v[2]
 m:=v[0]-0.1055613458*v[1]-0.0638541728*v[2]
 s:=v[0]-0.0894841775*v[1]-1.2914855480*v[2]
 l,m,s=l*l*l,m*m*m,s*s*s
 return [3]float64{4.0767416621*l-3.3077115913*m+0.2309699292*s,-1.2684380046*l+2.6097574011*m-0.3413193965*s,-0.0041960863*l-0.7034186147*m+1.7076147010*s}
}

func inSRGBGamut(rgb [3]float64) bool {
 for _,v:=range rgb { if v < -1e-7 || v > 1+1e-7 || math.IsNaN(v) || math.IsInf(v,0) { return false } }
 return true
}

// mapSRGBGamutOKLCH reduces chroma at constant OKLab lightness and hue.
func deltaEOK(a, b [3]float64) float64 {
 dl, da, db := a[0]-b[0], a[1]-b[1], a[2]-b[2]
 return math.Sqrt(dl*dl+da*da+db*db)
}

func clipLinearSRGB(rgb [3]float64) [3]float64 {
 return [3]float64{clampUnit(rgb[0]),clampUnit(rgb[1]),clampUnit(rgb[2])}
}

func encodeLinearSRGB(rgb [3]float64) [3]float64 {
 return [3]float64{encodeSRGB(clampUnit(rgb[0])),encodeSRGB(clampUnit(rgb[1])),encodeSRGB(clampUnit(rgb[2]))}
}

// mapSRGBGamutOKLCH implements CSS Color 4's binary-search chroma reduction
// with the local-MINDE clipping check for the 8-bit sRGB destination.
func mapSRGBGamutOKLCH(encoded [3]float64) [3]float64 {
 linear:=[3]float64{decodeSRGB(encoded[0]),decodeSRGB(encoded[1]),decodeSRGB(encoded[2])}
 if inSRGBGamut(linear) { return encoded }
 origin:=linearSRGBToOKLab(linear)
 if origin[0]<=0 { return [3]float64{} }
 if origin[0]>=1 { return [3]float64{1,1,1} }

 const jnd=0.02
 const epsilon=0.0001
 clippedLinear:=clipLinearSRGB(linear)
 clippedLab:=linearSRGBToOKLab(clippedLinear)
 if deltaEOK(clippedLab,origin)<jnd { return encodeLinearSRGB(clippedLinear) }

 chroma:=math.Hypot(origin[1],origin[2])
 if chroma<1e-12 { return encodeLinearSRGB(clippedLinear) }
 hueA,hueB:=origin[1]/chroma,origin[2]/chroma
 min,max:=0.0,chroma
 minInGamut:=true
 currentClip:=clippedLinear
 for max-min>epsilon {
  candidateChroma:=(min+max)/2
  candidateLab:=[3]float64{origin[0],hueA*candidateChroma,hueB*candidateChroma}
  candidateLinear:=okLabToLinearSRGB(candidateLab)
  if minInGamut && inSRGBGamut(candidateLinear) {
   min=candidateChroma
   continue
  }
  currentClip=clipLinearSRGB(candidateLinear)
  clippedCandidateLab:=linearSRGBToOKLab(currentClip)
  difference:=deltaEOK(clippedCandidateLab,candidateLab)
  if difference<jnd {
   if jnd-difference<epsilon { return encodeLinearSRGB(currentClip) }
   minInGamut=false
   min=candidateChroma
  } else {
   max=candidateChroma
  }
 }
 return encodeLinearSRGB(currentClip)
}

func parseCSSLabColorFloat(name string, fields []string, alpha float64) ([4]float64, bool) {
	var result [4]float64
	if len(fields) != 3 { return result, false }
	lightnessScale := 100.0
	if name == "oklab" || name == "oklch" { lightnessScale = 1 }
	L, ok := parseCSSLabComponent(fields[0], lightnessScale)
	if !ok { return result, false }
	L = math.Max(0, math.Min(lightnessScale, L))
	// Do not collapse lightness endpoints before parsing chromatic components.
	var a, b float64
	if name == "lab" || name == "oklab" {
		axisScale := 125.0
		if name == "oklab" { axisScale = 0.4 }
		a, ok = parseCSSLabComponent(fields[1], axisScale)
		if !ok { return result, false }
		b, ok = parseCSSLabComponent(fields[2], axisScale)
		if !ok { return result, false }
	} else {
		chromaScale := 150.0
		if name == "oklch" { chromaScale = 0.4 }
		chroma, valid := parseCSSLabComponent(fields[1], chromaScale)
		if !valid { return result, false }
		chroma = math.Max(0, chroma)
		hue := 0.0
		if !strings.EqualFold(fields[2], "none") {
			hue, valid = parseHue(fields[2])
			if !valid { return result, false }
		}
		radians := hue * 2 * math.Pi
		a, b = chroma*math.Cos(radians), chroma*math.Sin(radians)
	}
	var rgb [3]float64
	if name == "lab" || name == "lch" {
		rgb = cssLabToSRGB(L, a, b)
	} else {
		rgb = cssOKLabToSRGB(L, a, b)
	}
	rgb = mapSRGBGamutOKLCH(rgb)
	result = [4]float64{clampUnit(rgb[0]), clampUnit(rgb[1]), clampUnit(rgb[2]), clampUnit(alpha)}
	return result, true
}

func parseCSSLabColor(name string, fields []string, alpha float64) color.Color {
	rgba, ok := parseCSSLabColorFloat(name, fields, alpha)
	if !ok { return nil }
	return color.NRGBA{
		R: uint8(rgba[0]*255+0.5), G: uint8(rgba[1]*255+0.5),
		B: uint8(rgba[2]*255+0.5), A: uint8(rgba[3]*255+0.5),
	}
}


// parseCSSColorFunctionFloat parses CSS Color 4 color() values without
// quantizing the converted sRGB channels to 8-bit. Gradient stops use this
// path so fractional source coordinates survive until interpolation.

// hslToRGBFloat converts normalized HSL components without 8-bit quantization.
func hslToRGBFloat(h, saturation, lightness float64) [3]float64 {
	if saturation == 0 { return [3]float64{lightness, lightness, lightness} }
	q := lightness * (1+saturation)
	if lightness >= 0.5 { q = lightness + saturation - lightness*saturation }
	p := 2*lightness-q
	hue := func(t float64) float64 {
		if t < 0 { t++ }; if t > 1 { t-- }
		if t < 1.0/6 { return p+(q-p)*6*t }
		if t < 0.5 { return q }
		if t < 2.0/3 { return p+(q-p)*(2.0/3-t)*6 }
		return p
	}
	return [3]float64{clampUnit(hue(h+1.0/3)),clampUnit(hue(h)),clampUnit(hue(h-1.0/3))}
}

func parseCSSColorFunctionFloat(raw string) ([4]float64, bool) {
	var result [4]float64
	value := strings.TrimSpace(strings.ToLower(raw))
	if !strings.HasSuffix(value, ")") { return result, false }
	open := strings.IndexByte(value, '(')
	if open <= 0 { return result, false }
	name := strings.TrimSpace(value[:open])
	if name == "rgb" || name == "rgba" || name == "hsl" || name == "hsla" || name == "hwb" {
		body := strings.TrimSpace(value[open+1:len(value)-1])
		commaSyntax := strings.Contains(body, ",")
		body = strings.ReplaceAll(body, ",", " ")
		body = strings.ReplaceAll(body, "/", " / ")
		fields := strings.Fields(body)
		alpha := 1.0
		if commaSyntax && len(fields) == 4 && name != "hwb" {
			parsed, ok := parseCSSAlpha(fields[3]); if !ok { return result, false }; alpha = parsed; fields = fields[:3]
		} else {
			slash := -1
			for i, field := range fields { if field == "/" { if slash >= 0 { return result, false }; slash = i } }
			if slash >= 0 {
				if slash+2 != len(fields) { return result, false }
				parsed, ok := parseCSSAlpha(fields[slash+1]); if !ok { return result, false }; alpha = parsed; fields = fields[:slash]
			}
		}
		if len(fields) != 3 { return result, false }
		var rgb [3]float64
		switch name {
		case "rgb", "rgba":
			percent := strings.HasSuffix(fields[0], "%")
			for i, field := range fields {
				if strings.HasSuffix(field, "%") != percent { return result, false }
				if strings.EqualFold(field, "none") { rgb[i] = 0; continue }
				if percent {
					v, err := strconv.ParseFloat(strings.TrimSuffix(field, "%"), 64)
					if err != nil || math.IsNaN(v) || math.IsInf(v, 0) { return result, false }
					rgb[i] = clampUnit(v/100)
				} else {
					v, err := strconv.ParseFloat(field, 64)
					if err != nil || math.IsNaN(v) || math.IsInf(v, 0) { return result, false }
					rgb[i] = clampUnit(v/255)
				}
			}
		case "hsl", "hsla", "hwb":
			h, ok := parseHue(fields[0]); if !ok { return result, false }
			second, ok := parsePercent(fields[1]); if !ok { return result, false }
			third, ok := parsePercent(fields[2]); if !ok { return result, false }
			if name == "hwb" {
				w, b := second, third
				if w+b >= 1 { gray := w/(w+b); rgb = [3]float64{gray,gray,gray} } else {
					base := hslToRGBFloat(h,1,0.5); factor := 1-w-b
					for i := range rgb { rgb[i] = base[i]*factor+w }
				}
			} else {
				rgb = hslToRGBFloat(h,second,third)
			}
		}
		result = [4]float64{clampUnit(rgb[0]),clampUnit(rgb[1]),clampUnit(rgb[2]),clampUnit(alpha)}
		return result, true
	}
	if name == "lab" || name == "lch" || name == "oklab" || name == "oklch" {
		body := strings.Fields(strings.ReplaceAll(value[open+1:len(value)-1], "/", " / "))
		slash := -1
		for i, field := range body {
			if field == "/" { if slash >= 0 { return result, false }; slash = i }
		}
		alpha := 1.0
		if slash >= 0 {
			if slash+2 != len(body) { return result, false }
			parsed, ok := parseCSSAlpha(body[slash+1]); if !ok { return result, false }; alpha = parsed
			body = body[:slash]
		}
		return parseCSSLabColorFloat(name, body, alpha)
	}
	if name != "color" { return result, false }
	fields := strings.Fields(strings.ReplaceAll(value[open+1:len(value)-1], "/", " / "))
	slash := -1
	for i, field := range fields {
		if field == "/" {
			if slash >= 0 {
				return result, false
			}
			slash = i
		}
	}
	alpha := 1.0
	if slash >= 0 {
		if slash+2 != len(fields) {
			return result, false
		}
		parsed, ok := parseCSSAlpha(fields[slash+1])
		if !ok {
			return result, false
		}
		alpha = parsed
		fields = fields[:slash]
	}
	if len(fields) != 4 {
		return result, false
	}
	space := fields[0]
	switch space {
	case "srgb", "srgb-linear", "display-p3", "display-p3-linear", "a98-rgb", "rec2020", "prophoto-rgb", "xyz", "xyz-d50", "xyz-d65":
	default:
		return result, false
	}
	channels := [3]float64{}
	for i, component := range fields[1:] {
		channel, ok := parseColorComponent(component)
		if !ok {
			return result, false
		}
		switch space {
		case "display-p3":
			channel = decodeSRGB(channel)
		case "a98-rgb":
			channel = decodeA98RGB(channel)
		case "rec2020":
			channel = decodeRec2020(channel)
		case "prophoto-rgb":
			channel = decodeProPhotoRGB(channel)
		}
		channels[i] = channel
	}
	switch space {
	case "display-p3", "display-p3-linear":
		channels = displayP3ToSRGB(channels)
	case "a98-rgb":
		channels = a98RGBToSRGB(channels)
	case "rec2020":
		channels = rec2020ToSRGB(channels)
	case "prophoto-rgb":
		channels = proPhotoRGBToSRGB(channels)
	case "xyz-d50":
		channels = xyzD50ToSRGB(channels)
	case "xyz", "xyz-d65":
		channels = xyzD65ToSRGB(channels)
	case "srgb-linear":
		for i, channel := range channels {
			channels[i] = encodeSRGB(channel)
		}
	}
	channels = mapSRGBGamutOKLCH(channels)
	result = [4]float64{
		clampUnit(channels[0]), clampUnit(channels[1]),
		clampUnit(channels[2]), clampUnit(alpha),
	}
	return result, true
}

func parseColor(s string) color.Color {
 s=strings.TrimSpace(strings.ToLower(s))
 switch s {
 case "", "none": return nil
 case "black": return color.RGBA{0,0,0,255}
 case "white": return color.RGBA{255,255,255,255}
 case "red": return color.RGBA{255,0,0,255}
 case "green": return color.RGBA{0,128,0,255}
 case "blue": return color.RGBA{0,0,255,255}
 case "yellow": return color.RGBA{255,255,0,255}
 case "gray","grey": return color.RGBA{128,128,128,255}
 case "silver": return color.RGBA{192,192,192,255}
 case "maroon": return color.RGBA{128,0,0,255}
 case "olive": return color.RGBA{128,128,0,255}
 case "lime": return color.RGBA{0,255,0,255}
 case "aqua","cyan": return color.RGBA{0,255,255,255}
 case "teal": return color.RGBA{0,128,128,255}
 case "navy": return color.RGBA{0,0,128,255}
 case "fuchsia","magenta": return color.RGBA{255,0,255,255}
 case "purple": return color.RGBA{128,0,128,255}
 case "orange": return color.RGBA{255,165,0,255}
 case "pink": return color.RGBA{255,192,203,255}
 case "rebeccapurple": return color.RGBA{102,51,153,255}
 case "transparent": return color.RGBA{}
 }
 if v,ok:=cssNamedColors[s];ok { return color.RGBA{R:uint8(v>>16),G:uint8(v>>8),B:uint8(v),A:255} }
 if strings.HasPrefix(s,"#") {
  h:=s[1:]
  if len(h)==3 || len(h)==4 {
   v:=[4]byte{0,0,0,255}; for i:=0;i<len(h);i++ { n,e:=strconv.ParseUint(string(h[i]),16,8);if e!=nil{return nil};v[i]=byte(n)*17 };return color.NRGBA{R:v[0],G:v[1],B:v[2],A:v[3]}
  }
  if len(h)==6 || len(h)==8 {
   v:=[4]byte{0,0,0,255};for i:=0;i<len(h)/2;i++ {n,e:=strconv.ParseUint(h[i*2:i*2+2],16,8);if e!=nil{return nil};v[i]=byte(n)};return color.NRGBA{R:v[0],G:v[1],B:v[2],A:v[3]}
  }
  return nil
 }
 if i:=strings.IndexByte(s,'(');i>0 && strings.HasSuffix(s,")") {
  name:=strings.TrimSpace(s[:i])
  body:=strings.TrimSpace(s[i+1:len(s)-1])
  legacyCommaSyntax:=strings.Contains(body,",")
  isRGB:=name=="rgb"||name=="rgba"
  isHSL:=name=="hsl"||name=="hsla"
  isLegacyFamily:=isRGB||isHSL
  fields:=[]string{}
  alpha:=1.0

  if legacyCommaSyntax {
   // Only rgb[a]() and hsl[a]() have legacy comma syntax. Keep its grammar
   // separate instead of normalizing commas into spaces, which can accept
   // invalid mixed modern/legacy forms.
   if !isLegacyFamily || strings.Contains(body,"/") { return nil }
   parts:=strings.Split(body,",")
   expected:=3
   if name=="rgba"||name=="hsla" { expected=4 }
   if len(parts)!=expected { return nil }
   for _,part:=range parts {
    tokens:=strings.Fields(part)
    if len(tokens)!=1 || strings.EqualFold(tokens[0],"none") { return nil }
    fields=append(fields,tokens[0])
   }
   if isRGB {
    percentage:=strings.HasSuffix(fields[0],"%")
    for _,channel:=range fields[1:3] {
     if strings.HasSuffix(channel,"%")!=percentage { return nil }
    }
   }
   if expected==4 {
    parsed,ok:=parseCSSAlpha(fields[3])
    if !ok { return nil }
    alpha=parsed
    fields=fields[:3]
   }
  } else {
   // Modern syntax uses whitespace between channels and a slash before
   // optional alpha. A fourth bare channel is never an alpha separator.
   body=strings.ReplaceAll(body,"/"," / ")
   fields=strings.Fields(body)
   slash:=-1
   for j,v:=range fields {
    if v=="/" {
     if slash>=0 { return nil }
     slash=j
    }
   }
   if slash>=0 {
    if slash+2!=len(fields) { return nil }
    parsed,ok:=parseCSSAlpha(fields[slash+1])
    if !ok { return nil }
    alpha=parsed
    fields=fields[:slash]
   }
   expected:=3
   if name=="color" { expected=4 }
   if len(fields)!=expected { return nil }
  }

  if name=="rgb"||name=="rgba" {
   vals:=[3]uint8{}
   for j,v:=range fields {
    n,ok:=parseRGBChannel(v)
    if !ok { return nil }
    vals[j]=n
   }
   return color.NRGBA{R:vals[0],G:vals[1],B:vals[2],A:uint8(clampUnit(alpha)*255+0.5)}
  }
  if name=="hsl"||name=="hsla" {
   h,ok:=parseHue(fields[0]);if !ok{return nil}
   sat,ok:=parsePercent(fields[1]);if !ok{return nil}
   light,ok:=parsePercent(fields[2]);if !ok{return nil}
   r,g,b:=hslToRGB(h,sat,light)
   return color.NRGBA{R:r,G:g,B:b,A:uint8(clampUnit(alpha)*255+0.5)}
  }
  if name=="lab"||name=="lch"||name=="oklab"||name=="oklch" {
   return parseCSSLabColor(name,fields,alpha)
  }
  if name=="hwb" {
   h,ok:=parseHue(fields[0]);if !ok{return nil}
   whiteness,ok:=parsePercent(fields[1]);if !ok{return nil}
   blackness,ok:=parsePercent(fields[2]);if !ok{return nil}
   r,g,b:=hwbToRGB(h,whiteness,blackness)
   return color.NRGBA{R:r,G:g,B:b,A:uint8(clampUnit(alpha)*255+0.5)}
  }
  if name=="color" {
   space:=fields[0]
   if space!="srgb"&&space!="srgb-linear"&&space!="display-p3"&&space!="display-p3-linear"&&space!="a98-rgb"&&space!="rec2020"&&space!="prophoto-rgb"&&space!="xyz"&&space!="xyz-d50"&&space!="xyz-d65" { return nil }
   channels:=[3]float64{}
   for j,raw:=range fields[1:] {
    value,ok:=parseColorComponent(raw);if !ok{return nil}
    switch space {
    case "display-p3": value=decodeSRGB(value)
    case "a98-rgb": value=decodeA98RGB(value)
    case "rec2020": value=decodeRec2020(value)
    case "prophoto-rgb": value=decodeProPhotoRGB(value)
    }
    channels[j]=value
   }
   switch space {
   case "display-p3","display-p3-linear": channels=displayP3ToSRGB(channels)
   case "a98-rgb": channels=a98RGBToSRGB(channels)
   case "rec2020": channels=rec2020ToSRGB(channels)
   case "prophoto-rgb": channels=proPhotoRGBToSRGB(channels)
   case "xyz-d50": channels=xyzD50ToSRGB(channels)
   case "xyz","xyz-d65": channels=xyzD65ToSRGB(channels)
   case "srgb-linear":
    for j,value:=range channels { channels[j]=encodeSRGB(value) }
   }
   channels=mapSRGBGamutOKLCH(channels)
   return color.NRGBA{R:uint8(channels[0]*255+0.5),G:uint8(channels[1]*255+0.5),B:uint8(channels[2]*255+0.5),A:uint8(clampUnit(alpha)*255+0.5)}
  }
 }
 return nil
}


var cssNamedColors=map[string]uint32{
 "aliceblue":0xF0F8FF,"antiquewhite":0xFAEBD7,"aquamarine":0x7FFFD4,"azure":0xF0FFFF,
 "beige":0xF5F5DC,"bisque":0xFFE4C4,"blanchedalmond":0xFFEBCD,"blueviolet":0x8A2BE2,
 "burlywood":0xDEB887,"brown":0xA52A2A,"cadetblue":0x5F9EA0,"chartreuse":0x7FFF00,"chocolate":0xD2691E,
 "coral":0xFF7F50,"cornflowerblue":0x6495ED,"cornsilk":0xFFF8DC,"crimson":0xDC143C,
 "darkblue":0x00008B,"darkcyan":0x008B8B,"darkgoldenrod":0xB8860B,"darkgray":0xA9A9A9,
 "darkgreen":0x006400,"darkgrey":0xA9A9A9,"darkkhaki":0xBDB76B,"darkmagenta":0x8B008B,
 "darkolivegreen":0x556B2F,"darkorange":0xFF8C00,"darkorchid":0x9932CC,"darkred":0x8B0000,
 "darksalmon":0xE9967A,"darkseagreen":0x8FBC8F,"darkslateblue":0x483D8B,"darkslategray":0x2F4F4F,
 "darkslategrey":0x2F4F4F,"darkturquoise":0x00CED1,"darkviolet":0x9400D3,"deeppink":0xFF1493,
 "deepskyblue":0x00BFFF,"dimgray":0x696969,"dimgrey":0x696969,"dodgerblue":0x1E90FF,
 "firebrick":0xB22222,"floralwhite":0xFFFAF0,"forestgreen":0x228B22,"gainsboro":0xDCDCDC,
 "ghostwhite":0xF8F8FF,"gold":0xFFD700,"goldenrod":0xDAA520,"greenyellow":0xADFF2F,
 "honeydew":0xF0FFF0,"hotpink":0xFF69B4,"indianred":0xCD5C5C,"indigo":0x4B0082,
 "ivory":0xFFFFF0,"khaki":0xF0E68C,"lavender":0xE6E6FA,"lavenderblush":0xFFF0F5,
 "lawngreen":0x7CFC00,"lemonchiffon":0xFFFACD,"lightblue":0xADD8E6,"lightcoral":0xF08080,
 "lightcyan":0xE0FFFF,"lightgoldenrodyellow":0xFAFAD2,"lightgray":0xD3D3D3,"lightgreen":0x90EE90,
 "lightgrey":0xD3D3D3,"lightpink":0xFFB6C1,"lightsalmon":0xFFA07A,"lightseagreen":0x20B2AA,
 "lightskyblue":0x87CEFA,"lightslategray":0x778899,"lightslategrey":0x778899,"lightsteelblue":0xB0C4DE,
 "lightyellow":0xFFFFE0,"limegreen":0x32CD32,"linen":0xFAF0E6,"mediumaquamarine":0x66CDAA,
 "mediumblue":0x0000CD,"mediumorchid":0xBA55D3,"mediumpurple":0x9370DB,"mediumseagreen":0x3CB371,
 "mediumslateblue":0x7B68EE,"mediumspringgreen":0x00FA9A,"mediumturquoise":0x48D1CC,"mediumvioletred":0xC71585,
 "midnightblue":0x191970,"mintcream":0xF5FFFA,"mistyrose":0xFFE4E1,"moccasin":0xFFE4B5,
 "navajowhite":0xFFDEAD,"oldlace":0xFDF5E6,"olivedrab":0x6B8E23,"orangered":0xFF4500,
 "orchid":0xDA70D6,"palegoldenrod":0xEEE8AA,"palegreen":0x98FB98,"paleturquoise":0xAFEEEE,
 "palevioletred":0xDB7093,"papayawhip":0xFFEFD5,"peachpuff":0xFFDAB9,"peru":0xCD853F,
 "plum":0xDDA0DD,"powderblue":0xB0E0E6,"rosybrown":0xBC8F8F,"royalblue":0x4169E1,
 "saddlebrown":0x8B4513,"salmon":0xFA8072,"sandybrown":0xF4A460,"seagreen":0x2E8B57,
 "seashell":0xFFF5EE,"sienna":0xA0522D,"skyblue":0x87CEEB,"slateblue":0x6A5ACD,
 "slategray":0x708090,"slategrey":0x708090,"snow":0xFFFAFA,"springgreen":0x00FF7F,
 "steelblue":0x4682B4,"tan":0xD2B48C,"thistle":0xD8BFD8,"tomato":0xFF6347,
 "turquoise":0x40E0D0,"violet":0xEE82EE,"wheat":0xF5DEB3,"whitesmoke":0xF5F5F5,
 "yellowgreen":0x9ACD32,
}

func clampUnit(v float64) float64 { if v<0{return 0};if v>1{return 1};return v }
func decodeSRGB(value float64) float64 {
 if value<=0.04045 { return value/12.92 }
 return math.Pow((value+0.055)/1.055,2.4)
}

func encodeSRGB(value float64) float64 {
 if value<=0.0031308 { return value*12.92 }
 return 1.055*math.Pow(value,1.0/2.4)-0.055
}

// displayP3ToSRGB converts linear Display-P3 channels through XYZ D65.
// decodeA98RGB converts an encoded Adobe RGB (1998) channel to linear light.
// decodeRec2020 converts an encoded Rec.2020 channel to linear light.
func decodeRec2020(value float64) float64 {
 const alpha=1.09929682680944
 const beta=0.018053968510807
 if value < 4.5*beta { return value/4.5 }
 return math.Copysign(math.Pow((math.Abs(value)+alpha-1)/alpha,1.0/0.45),value)
}

// rec2020ToSRGB converts linear Rec.2020 through XYZ D65 to sRGB.
func rec2020ToSRGB(rec [3]float64) [3]float64 {
 r,g,b:=rec[0],rec[1],rec[2]
 x:=0.6369580483012914*r+0.14461690358620832*g+0.1688809751641721*b
 y:=0.2627002120112671*r+0.6779980715188708*g+0.05930171646986196*b
 z:=0.028072693049087428*g+1.060985057710791*b
 return [3]float64{
  encodeSRGB(3.2409699419045226*x-1.537383177570094*y-0.498610760293*z),
  encodeSRGB(-0.9692436362808796*x+1.8759675015077202*y+0.04155505740717559*z),
  encodeSRGB(0.05563007969699366*x-0.20397695888897652*y+1.0569715142428786*z),
 }
}

// decodeProPhotoRGB applies the CSS Color 4 ProPhoto RGB (ROMM RGB)
// transfer function. Its linear toe is 1/16 and its encoding exponent is 1.8.
func decodeProPhotoRGB(value float64) float64 {
 if math.Abs(value) <= 1.0/32.0 { return value/16.0 }
 return math.Copysign(math.Pow(math.Abs(value),1.8),value)
}

// xyzD65ToSRGB converts CIE XYZ with a D65 white point into encoded sRGB.
func xyzD65ToSRGB(xyz [3]float64) [3]float64 {
 x,y,z:=xyz[0],xyz[1],xyz[2]
 return [3]float64{
  encodeSRGB(3.2409699419045226*x-1.537383177570094*y-0.498610760293*z),
  encodeSRGB(-0.9692436362808796*x+1.8759675015077202*y+0.04155505740717559*z),
  encodeSRGB(0.05563007969699366*x-0.20397695888897652*y+1.0569715142428786*z),
 }
}

// xyzD50ToSRGB adapts CIE XYZ from D50 to D65 using the Bradford-adapted
// matrix, then converts the result to encoded sRGB.
func xyzD50ToSRGB(xyz [3]float64) [3]float64 {
 x,y,z:=xyz[0],xyz[1],xyz[2]
 d65:=[3]float64{
  0.9555766*x-0.0230393*y+0.0631636*z,
  -0.0282895*x+1.0099416*y+0.0210077*z,
  0.0122982*x-0.0204830*y+1.3299098*z,
 }
 return xyzD65ToSRGB(d65)
}

// proPhotoRGBToSRGB converts linear ProPhoto RGB through its D50 XYZ
// connection space, adapts to D65, and encodes the resulting sRGB channels.
func proPhotoRGBToSRGB(rgb [3]float64) [3]float64 {
 r,g,b:=rgb[0],rgb[1],rgb[2]
 xyz:=[3]float64{
  0.7977666449*r+0.1351812974*g+0.0313477341*b,
  0.2880748288*r+0.7118352342*g+0.0000899368*b,
  0.8251046025*b,
 }
 return xyzD50ToSRGB(xyz)
}

func decodeA98RGB(value float64) float64 {
 return math.Copysign(math.Pow(math.Abs(value),563.0/256.0),value)
}

// a98RGBToSRGB converts linear Adobe RGB (1998) through XYZ D65 to sRGB.
func a98RGBToSRGB(a98 [3]float64) [3]float64 {
 r,g,b:=a98[0],a98[1],a98[2]
 x:=0.5766690429101305*r+0.1855582379065463*g+0.1882286462349947*b
 y:=0.29734497525053605*r+0.6273635662554661*g+0.0752914584939979*b
 z:=0.02703136138641234*r+0.07068885253582723*g+0.9913375368376388*b
 return [3]float64{
  encodeSRGB(3.2409699419045226*x-1.537383177570094*y-0.498610760293*z),
  encodeSRGB(-0.9692436362808796*x+1.8759675015077202*y+0.04155505740717559*z),
  encodeSRGB(0.05563007969699366*x-0.20397695888897652*y+1.0569715142428786*z),
 }
}

func displayP3ToSRGB(p3 [3]float64) [3]float64 {
 r,g,b:=p3[0],p3[1],p3[2]
 x:=0.4865709486482162*r+0.26566769316909306*g+0.1982172852343625*b
 y:=0.2289745640697488*r+0.6917385218365064*g+0.079286914093745*b
 z:=0.04511338185890264*g+1.043944368900976*b
 return [3]float64{
  encodeSRGB(3.2409699419045226*x-1.537383177570094*y-0.498610760293*z),
  encodeSRGB(-0.9692436362808796*x+1.8759675015077202*y+0.04155505740717559*z),
  encodeSRGB(0.05563007969699366*x-0.20397695888897652*y+1.0569715142428786*z),
 }
}

func parseColorComponent(raw string) (float64,bool) {
 // Missing CSS color components are represented as zero by this renderer's
 // current concrete-color model; missing-component metadata is not retained.
 if strings.EqualFold(raw,"none") { return 0,true }
 if strings.HasSuffix(raw,"%") {
  value,err:=strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(raw,"%")),64)
  if err!=nil||math.IsNaN(value)||math.IsInf(value,0){return 0,false}
  return value/100,true
 }
 value,err:=strconv.ParseFloat(raw,64)
 if err!=nil||math.IsNaN(value)||math.IsInf(value,0){return 0,false}
 return value,true
}

func parseCSSAlpha(s string)(float64,bool) { if strings.EqualFold(s,"none") { return 0,true }; if strings.HasSuffix(s,"%") {v,e:=strconv.ParseFloat(strings.TrimSuffix(s,"%"),64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,false};return clampUnit(v/100),true};v,e:=strconv.ParseFloat(s,64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,false};return clampUnit(v),true }
func parseRGBChannel(s string)(uint8,bool) { if strings.EqualFold(s,"none") { return 0,true }; if strings.HasSuffix(s,"%") {v,e:=strconv.ParseFloat(strings.TrimSuffix(s,"%"),64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,false};v=clampUnit(v/100)*255;return uint8(v+0.5),true};v,e:=strconv.ParseFloat(s,64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,false};if v<0{v=0};if v>255{v=255};return uint8(v+0.5),true }
func parsePercent(s string)(float64,bool) { if strings.EqualFold(s,"none") { return 0,true }; if !strings.HasSuffix(s,"%") {return 0,false};v,e:=strconv.ParseFloat(strings.TrimSuffix(s,"%"),64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,false};return clampUnit(v/100),true }
func parseHue(s string)(float64,bool) { if strings.EqualFold(s,"none") { return 0,true }; unit:="deg";if strings.HasSuffix(s,"turn"){unit="turn";s=strings.TrimSuffix(s,"turn")}else if strings.HasSuffix(s,"rad"){unit="rad";s=strings.TrimSuffix(s,"rad")}else if strings.HasSuffix(s,"grad"){unit="grad";s=strings.TrimSuffix(s,"grad")}else{s=strings.TrimSuffix(s,"deg")};v,e:=strconv.ParseFloat(s,64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,false};switch unit{case "turn":v*=360;case "rad":v*=180/math.Pi;case "grad":v*=0.9};v=math.Mod(v,360);if v<0{v+=360};return v/360,true }
func hwbToRGB(h, whiteness, blackness float64) (uint8,uint8,uint8) {
	if whiteness+blackness >= 1 {
		gray := whiteness / (whiteness + blackness)
		v := uint8(clampUnit(gray)*255 + 0.5)
		return v,v,v
	}
	r,g,b := hslToRGB(h,1,0.5)
	factor := 1-whiteness-blackness
	mix := func(channel uint8) uint8 {
		v := float64(channel)/255*factor + whiteness
		return uint8(clampUnit(v)*255 + 0.5)
	}
	return mix(r),mix(g),mix(b)
}

func hslToRGB(h,s,l float64)(uint8,uint8,uint8) {
 var r,g,b float64
 if s==0 {r=l;g=l;b=l} else {
  q:=l*(1+s);if l>=0.5{q=l+s-l*s};p:=2*l-q
  hue:=func(t float64)float64{if t<0{t++};if t>1{t--};if t<1.0/6{return p+(q-p)*6*t};if t<0.5{return q};if t<2.0/3{return p+(q-p)*(2.0/3-t)*6};return p}
  r=hue(h+1.0/3);g=hue(h);b=hue(h-1.0/3)
 }
 return uint8(clampUnit(r)*255+0.5),uint8(clampUnit(g)*255+0.5),uint8(clampUnit(b)*255+0.5)
}
func hex(b byte) byte { n,e:=strconv.ParseUint(string(b),16,8); if e!=nil{return 0}; return byte(n) }

// stripCSSComments removes CSS comments without changing quoted strings.
// A separating space prevents tokens on either side of a comment from joining.
func stripCSSComments(raw string) string {
	var out strings.Builder
	out.Grow(len(raw))
	var quote byte
	escaped := false
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if quote != 0 {
			out.WriteByte(ch)
			if escaped {
				escaped = false
				if ch == '\r' && i+1 < len(raw) && raw[i+1] == '\n' {
					i++
					out.WriteByte(raw[i])
				}
			} else if ch == '\\' {
				escaped = true
			} else if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				// An unescaped newline ends a CSS string token.
				quote = 0
			}
			continue
		}
		if ch == '\\' {
			out.WriteByte(ch)
			if i+1 < len(raw) {
				i++
				out.WriteByte(raw[i])
			}
			continue
		}
		if ch == '\'' || ch == '"' {
			quote = ch
			out.WriteByte(ch)
			continue
		}
		if ch == '/' && i+1 < len(raw) && raw[i+1] == '*' {
			i += 2
			for i < len(raw) && !(raw[i-1] == '*' && raw[i] == '/') {
				i++
			}
			out.WriteByte(' ')
			continue
		}
		out.WriteByte(ch)
	}
	return out.String()
}
// splitCSSDeclarations separates declarations only at top-level semicolons.
func splitCSSDeclarations(raw string) []string {
	var declarations []string
	start := 0
	var stack []byte
	var overflowDepth int
	invalid := false
	var quote byte
	escaped := false
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if quote == 0 && ch == '\\' {
			i++
			continue
		}
		if quote != 0 {
			if escaped {
				escaped = false
				if ch == '\r' && i+1 < len(raw) && raw[i+1] == '\n' {
					i++
				}
			} else if ch == '\\' {
				escaped = true
			} else if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				// A raw newline makes the current string invalid. Recover at
				// the next top-level declaration separator.
				quote = 0
				invalid = true
			}
			continue
		}
		switch ch {
		case '\'', '"':
			quote = ch
		case '(', '[':
			if overflowDepth > 0 {
				overflowDepth++
			} else if len(stack) >= maxCSSNestingDepth {
				overflowDepth = 1
				invalid = true
			} else {
				stack = append(stack, ch)
			}
		case ')', ']':
			if overflowDepth > 0 {
				overflowDepth--
			} else if len(stack) > 0 {
				open := stack[len(stack)-1]
				if (open == '(' && ch == ')') || (open == '[' && ch == ']') {
					stack = stack[:len(stack)-1]
				} else {
					stack = nil
					invalid = true
				}
			} else {
				invalid = true
			}
		case ';':
			if len(stack) == 0 && overflowDepth == 0 {
				if invalid {
					declarations = append(declarations, "")
				} else {
					declarations = append(declarations, raw[start:i])
				}
				start = i + 1
				invalid = false
			}
		}
	}
	if invalid {
		return append(declarations, "")
	}
	return append(declarations, raw[start:])
}
// splitCSSPropertyValue finds the first top-level colon and rejects unbalanced
// strings or delimiters instead of accepting a partial declaration.
func splitCSSPropertyValue(declaration string) (string, string, bool) {
	var stack []byte
	var quote byte
	escaped := false
	colon := -1
	for i := 0; i < len(declaration); i++ {
		ch := declaration[i]
		if quote == 0 && ch == '\\' {
			i++
			continue
		}
		if quote != 0 {
			if escaped {
				escaped = false
				if ch == '\r' && i+1 < len(declaration) && declaration[i+1] == '\n' {
					i++
				}
			} else if ch == '\\' {
				escaped = true
			} else if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				return "", "", false
			}
			continue
		}
		switch ch {
		case '\'', '"':
			quote = ch
		case '(', '[':
			if len(stack) >= maxCSSNestingDepth {
				return "", "", false
			}
			stack = append(stack, ch)
		case ')', ']':
			if len(stack) == 0 {
				return "", "", false
			}
			open := stack[len(stack)-1]
			if !((open == '(' && ch == ')') || (open == '[' && ch == ']')) {
				return "", "", false
			}
			stack = stack[:len(stack)-1]
		case ':':
			if len(stack) == 0 && colon < 0 {
				colon = i
			}
		}
	}
	if quote != 0 || escaped || len(stack) != 0 || colon < 0 {
		return "", "", false
	}
	return declaration[:colon], declaration[colon+1:], true
}
// stripCSSImportantDeclaration removes a trailing top-level !important flag.
// Text inside strings and nested functions is never treated as priority syntax.
func stripCSSImportantDeclaration(raw string) (string, bool) {
	value := strings.TrimSpace(raw)
	end := len(value)
	for end > 0 && isCSSSpace(value[end-1]) { end-- }

	// The priority flag is a CSS identifier token, so escapes such as
	// !impor\74 ant must be decoded before comparing it with "important".
	bang := strings.LastIndex(value[:end], "!")
	if bang < 0 { return value, false }
	backslashes := 0
	for i := bang - 1; i >= 0 && value[i] == '\\'; i-- { backslashes++ }
	if backslashes%2 == 1 { return value, false }

	wordStart := bang + 1
	for wordStart < end && isCSSSpace(value[wordStart]) { wordStart++ }
	decoded, valid := decodeCSSPropertyName(value[wordStart:end])
	if !valid || lowerASCII(decoded) != "important" { return value, false }

	var stack []byte
	var quote byte
	escaped := false
	for i := 0; i < bang; i++ {
		ch := value[i]
		if quote == 0 && ch == '\\' { i++; continue }
		if quote != 0 {
			if escaped {
				escaped = false
				if ch == '\r' && i+1 < bang && value[i+1] == '\n' { i++ }
			} else if ch == '\\' { escaped = true
			} else if ch == quote { quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' { return value, false }
			continue
		}
		switch ch {
		case '\'', '"': quote = ch
		case '(', '[':
			if len(stack) >= maxCSSNestingDepth { return value, false }
			stack = append(stack, ch)
		case ')', ']':
			if len(stack) == 0 { return value, false }
			open := stack[len(stack)-1]
			if !((open == '(' && ch == ')') || (open == '[' && ch == ']')) { return value, false }
			stack = stack[:len(stack)-1]
		}
	}
	if quote != 0 || escaped || len(stack) != 0 { return value, false }
	return strings.TrimSpace(value[:bang]), true
}
func isCSSSpace(ch byte) bool {
	return ch == ' ' || ch == 9 || ch == 10 || ch == 12 || ch == 13
}

func isCSSIdentByte(ch byte) bool {
	return ch == '-' || ch == '_' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch >= 0x80
}

// decodeCSSPropertyName decodes CSS escapes in a property identifier.
// It intentionally handles identifier tokens only, not the full CSS tokenizer.
func decodeCSSPropertyName(raw string) (string, bool) {
	if !utf8.ValidString(raw) {
		return "", false
	}
	raw = strings.TrimSpace(raw)
	if raw == "" || !cssIdentifierStartsValid(raw) { return "", false }
	var out strings.Builder
	first := true
	for i := 0; i < len(raw); {
		ch := raw[i]
		if ch == '\\' {
			i++
			if i >= len(raw) || raw[i] == '\\n' || raw[i] == '\\r' || raw[i] == '\\f' {
				return "", false
			}
			start := i
			value := uint64(0)
			digits := 0
			for i < len(raw) && digits < 6 {
				d := raw[i]
				var n byte
				switch {
				case d >= '0' && d <= '9': n = d - '0'
				case d >= 'a' && d <= 'f': n = d - 'a' + 10
				case d >= 'A' && d <= 'F': n = d - 'A' + 10
				default: break
				}
				if !((d >= '0' && d <= '9') || (d >= 'a' && d <= 'f') || (d >= 'A' && d <= 'F')) { break }
				value = value*16 + uint64(n)
				digits++
				i++
			}
			if digits > 0 {
				if i < len(raw) && isCSSSpace(raw[i]) {
					if raw[i] == '\r' && i+1 < len(raw) && raw[i+1] == '\n' {
						i += 2 // CSS treats CRLF as one whitespace terminator.
					} else {
						i++
					}
				}
				if value == 0 || value > utf8.MaxRune || value >= 0xD800 && value <= 0xDFFF {
					out.WriteRune(utf8.RuneError)
				} else {
					out.WriteRune(rune(value))
				}
			} else {
				out.WriteByte(raw[start])
				i++
			}
		} else {
			if ch <= 0x20 || ch == 0x7f || ch == ':' || ch == ';' || ch == '(' || ch == ')' || ch == '[' || ch == ']' || ch == '"' || ch == '\\'' {
				return "", false
			}
			if first && !(ch == '-' || ch == '_' || ch >= 0x80 || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z') {
				return "", false
			}
			if !first && !(ch == '-' || ch == '_' || ch >= 0x80 || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9') {
				return "", false
			}
			out.WriteByte(ch)
			i++
		}
		first = false
	}
	decoded := out.String()
	if decoded == "" { return "", false }
	if strings.HasPrefix(decoded, "--") { return decoded, true }
	return lowerASCII(decoded), true
}

// cssIdentifierStartsValid implements the CSS identifier-start lookahead for
// the first source character, before escape decoding.
func cssIdentifierStartsValid(raw string) bool {
	nameStart := func(ch byte) bool {
		return ch == '_' || ch >= 0x80 ||
			ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z'
	}	validEscape := func(index int) bool {
		return index+1 < len(raw) && raw[index] == '\\' &&
			raw[index+1] != '\n' && raw[index+1] != '\r' && raw[index+1] != '\f'
	}	if raw[0] == '-' {
		if len(raw) < 2 { return false }
		return raw[1] == '-' || nameStart(raw[1]) || validEscape(1)
	}
	return nameStart(raw[0]) || validEscape(0)
}

// lowerASCII applies CSS property-name case folding without changing non-ASCII
// code points; CSS property names are ASCII-case-insensitive, not Unicode-folded.
func lowerASCII(value string) string {
	bytes := []byte(value)
	for i, ch := range bytes {
		if ch >= 'A' && ch <= 'Z' {
			bytes[i] = ch + ('a' - 'A')
		}
	}
	return string(bytes)
}

// validCSSDDeclaration checks the authored CSS Geometry Properties grammar.
// var() is deferred until computed-value time, after custom-property substitution.
func validCSSDDeclaration(raw string) bool {
 value := strings.TrimSpace(raw)
 switch strings.ToLower(value) {
 case "none", "inherit", "initial", "unset", "revert", "revert-layer":
  return true
 }
 lower := strings.ToLower(value)
 if !strings.HasPrefix(lower, "path(") || len(value) < 6 || value[len(value)-1] != ')' { return false }
 body := strings.TrimSpace(value[5:len(value)-1])
 if strings.Contains(strings.ToLower(body), "var(") { return true }
 if len(body) < 2 { return false }
 quote := body[0]
 if (quote != '"' && quote != '\'') || body[len(body)-1] != quote { return false }
 _, ok := decodeCSSString(body[1:len(body)-1])
 return ok
}

func hasCSSDProperty(n *svgNode) bool {
 if n == nil { return false }
 if _, ok := cssDeclarations(n.attrs["style"])["d"]; ok { return true }
 _, ok, _, _, _, _, _, _ := stylesheetProperty(n, "d")
 return ok
}

// cssDeclarations resolves duplicate inline declarations using CSS's
// important priority first and source order second.
func cssDeclarations(raw string) map[string]string {
	raw = stripCSSComments(raw)
	values := make(map[string]string)
	important := make(map[string]bool)
	for _, decl := range splitCSSDeclarations(raw) {
		property, rawValue, ok := splitCSSPropertyValue(decl)
		if !ok { continue }
		key, validProperty := decodeCSSPropertyName(property)
		if !validProperty { continue }
		value, isImportant := stripCSSImportantDeclaration(rawValue)
		if key == "d" && !validCSSDDeclaration(value) { continue }
		if important[key] && !isImportant { continue }
		values[key] = value
		important[key] = isImportant
	}
	return values
}

func hasStyleProperty(style,key string) bool {
	_, ok := cssDeclarations(style)[strings.ToLower(key)]
	return ok
}

type cssStyleRule struct { selector string; declarations map[string]string; important map[string]bool; declarationOrder map[string]int; namespaces map[string]string; ids, classes, types, order int; layer string; layerOrder int }
func consumeCSSIdentifierEscape(s string, i int) (int, bool) {
	if i>=len(s)||s[i]!='\\'||i+1>=len(s){return i,false}
	j:=i+1
	if s[j]=='\n'||s[j]=='\r'||s[j]=='\f'{return i,false}
	isHex:=func(c byte)bool{return c>='0'&&c<='9'||c>='a'&&c<='f'||c>='A'&&c<='F'}
	if isHex(s[j]){
		count:=0
		for j<len(s)&&count<6&&isHex(s[j]){j++;count++}
		if j<len(s)&&(s[j]==' '||s[j]=='\t'||s[j]=='\n'||s[j]=='\r'||s[j]=='\f'){
			if s[j]=='\r'&&j+1<len(s)&&s[j+1]=='\n'{j+=2}else{j++}
		}
		return j,true
	}
	_,size:=utf8.DecodeRuneInString(s[j:]);if size==0{return i,false}
	return j+size,true
}
func cssIdentifierEnd(s string, i int) (int, bool) {
	start:=i
	for i<len(s){
		if cssNameByte(s[i]){i++;continue}
		if s[i]=='\\'{next,ok:=consumeCSSIdentifierEscape(s,i);if !ok{return i,false};i=next;continue}
		break
	}
	return i,i>start
}
func decodeCSSIdentifier(raw string) (string,bool) {
	var out strings.Builder
	for i:=0;i<len(raw);{
		if raw[i]!='\\'{r,size:=utf8.DecodeRuneInString(raw[i:]);if r==utf8.RuneError&&size==1{return "",false};out.WriteRune(r);i+=size;continue}
		next,ok:=consumeCSSIdentifierEscape(raw,i);if !ok{return "",false}
		j:=i+1
		isHex:=func(c byte)bool{return c>='0'&&c<='9'||c>='a'&&c<='f'||c>='A'&&c<='F'}
		if j<len(raw)&&isHex(raw[j]){
			end:=j;for end<next&&isHex(raw[end]){end++}
			v,_:=strconv.ParseInt(raw[j:end],16,32);r:=rune(v)
			if r==0||r>utf8.MaxRune||r>=0xD800&&r<=0xDFFF{r=utf8.RuneError}
			out.WriteRune(r)
		}else{r,_:=utf8.DecodeRuneInString(raw[i+1:next]);out.WriteRune(r)}
		i=next
	}
	return out.String(),true
}
func cssNameByte(c byte) bool { return c=='-'||c=='_'||c>='0'&&c<='9'||c>='a'&&c<='z'||c>='A'&&c<='Z'||c>=0x80 }
type cssSelectorPart struct { compound string; combinator byte }
func parseCSSSelector(s string)([]cssSelectorPart,bool){
	var parts []cssSelectorPart
	var b strings.Builder
	quote:=byte(0);bracket,paren:=0,0
	flush:=func(comb byte){v:=strings.TrimSpace(b.String());b.Reset();if v!=""{parts=append(parts,cssSelectorPart{v,comb})}}
	for i:=0;i<len(s);i++{
		c:=s[i]
		if quote!=0{if c=='\\'{next,ok:=consumeCSSStringEscape(s,i);if !ok{return nil,false};b.WriteString(s[i:next]);i=next-1;continue};b.WriteByte(c);if c==quote{quote=0};continue}
		if c=='\\'{next,ok:=consumeCSSIdentifierEscape(s,i);if !ok{return nil,false};b.WriteString(s[i:next]);i=next-1;continue}
		if bracket>0&&(c=='"'||c=='\''){quote=c;b.WriteByte(c);continue}
		if c=='['{bracket++}
		if c==']'{bracket--;if bracket<0{return nil,false}}
		if bracket==0&&c=='('{paren++}
		if bracket==0&&c==')'{paren--;if paren<0{return nil,false}}
		if bracket==0&&paren==0&&(c=='>'||c=='+'||c=='~'||c==' '||c=='\t'||c=='\n'||c=='\r'||c=='\f'){
			if b.Len()>0{flush(' ')}
			if c=='>'||c=='+'||c=='~'{
				if len(parts)==0||parts[len(parts)-1].combinator!=' '{return nil,false}
				parts[len(parts)-1].combinator=c
			}
			continue
		}
		b.WriteByte(c)
	}
	if quote!=0||bracket!=0||paren!=0{return nil,false}
	flush(0)
	if len(parts)==0||parts[len(parts)-1].combinator!=0{return nil,false}
	return parts,true
}
func matchCSSAttribute(n *svgNode, selector string) bool {
	if n == nil { return false }
	name, op, want, flag, ok := parseCSSAttributeFlags(selector)
	if !ok { return false }
	matchesValue := func(got string) bool {
		if flag == "i" { got, want = lowerASCII(got), lowerASCII(want) }
		switch op {
		case "": return true
		case "=": return got == want
		case "~=":
			if want == "" { return false }
			for _, word := range strings.Fields(got) { if word == want { return true } }
			return false
		case "|=": return got == want || want != "" && strings.HasPrefix(got, want+"-")
		case "^=": return want != "" && strings.HasPrefix(got, want)
		case "$=": return want != "" && strings.HasSuffix(got, want)
		case "*=": return want != "" && strings.Contains(got, want)
		default: return false
		}
	}
	if name == "{*}*" {
		for _, value := range n.attrs {
			if matchesValue(value) { return true }
		}
		return false
	}
	if name == "*" {
		for key, value := range n.attrs {
			if !strings.HasPrefix(key, "{") && matchesValue(value) { return true }
		}
		return false
	}
	if strings.HasSuffix(name, "}*") {
		namespace := strings.TrimSuffix(name, "*")
		for key, value := range n.attrs {
			if strings.HasPrefix(key, namespace) && matchesValue(value) { return true }
		}
		return false
	}
	if strings.HasPrefix(name, "{*}") {
		local := strings.TrimPrefix(name, "{*}")
		for key, value := range n.attrs {
			if key == local || strings.HasSuffix(key, "}"+local) {
				if matchesValue(value) { return true }
			}
		}
		return false
	}
	got, present := n.attrs[name]
	return present && matchesValue(got)
}
func consumeCSSStringEscape(s string,i int)(int,bool){
	if i+1>=len(s)||s[i]!='\\'{return i,false}
	switch s[i+1]{
	case '\n':return i+2,true
	case '\r':if i+2<len(s)&&s[i+2]=='\n'{return i+3,true};return i+2,true
	case '\f':return i+2,true
	default:return consumeCSSIdentifierEscape(s,i)
	}
}
func decodeCSSString(raw string) (string,bool) {
	var out strings.Builder
	for i:=0;i<len(raw);{
		if raw[i]!='\\'{r,size:=utf8.DecodeRuneInString(raw[i:]);if r==utf8.RuneError&&size==1{return "",false};out.WriteRune(r);i+=size;continue}
		if i+1>=len(raw){return "",false}
		if raw[i+1]=='\n'{i+=2;continue}
		if raw[i+1]=='\r'{i+=2;if i<len(raw)&&raw[i]=='\n'{i++};continue}
		if raw[i+1]=='\f'{i+=2;continue}
		next,ok:=consumeCSSIdentifierEscape(raw,i);if !ok{return "",false}
		j:=i+1;isHex:=func(c byte)bool{return c>='0'&&c<='9'||c>='a'&&c<='f'||c>='A'&&c<='F'}
		if isHex(raw[j]){
			hexEnd:=j;for hexEnd<next&&isHex(raw[hexEnd]){hexEnd++}
			v,_:=strconv.ParseInt(raw[j:hexEnd],16,32);r:=rune(v)
			if r==0||r>utf8.MaxRune||r>=0xD800&&r<=0xDFFF{r=utf8.RuneError}
			out.WriteRune(r)
		}else{r,_:=utf8.DecodeRuneInString(raw[i+1:next]);out.WriteRune(r)}
		i=next
	}
	return out.String(),true
}
func decodeCSSIdentifierToken(raw string)(string,bool){
	raw=strings.TrimSpace(raw)
	end,ok:=cssIdentifierEnd(raw,0)
	if !ok||end!=len(raw){return "",false}
	return decodeCSSIdentifier(raw)
}
func cssAttributeSelectorEnd(s string,start int)(int,bool){
	if start>=len(s)||s[start]!='['{return start,false}
	quote:=byte(0)
	for i:=start+1;i<len(s);i++{
		c:=s[i]
		if quote!=0{if c=='\\'{next,ok:=consumeCSSStringEscape(s,i);if !ok{return i,false};i=next-1;continue};if c==quote{quote=0};continue}
		if c=='\\'{next,ok:=consumeCSSIdentifierEscape(s,i);if !ok{return i,false};i=next-1;continue}
		if c=='"'||c=='\''{quote=c;continue}
		if c==']'{return i+1,true}
	}
	return len(s),false
}
func decodeCSSNamespaceName(raw string) (string, bool) {
	if !strings.HasPrefix(raw, "{") { return decodeCSSIdentifierToken(raw) }
	end := strings.IndexByte(raw, '}')
	if end < 0 || end == len(raw)-1 { return "", false }
	localRaw := raw[end+1:]
	local := localRaw
	if localRaw != "*" { var valid bool; local, valid = decodeCSSIdentifierToken(localRaw); if !valid { return "", false } }
	if end == 1 { return local, true }
	return raw[:end+1] + local, true
}

func parseCSSAttributeFlags(s string)(name,op,value,flag string,ok bool){
	s=strings.TrimSpace(s)
	if !strings.HasPrefix(s,"[")||!strings.HasSuffix(s,"]"){return "","","","",false}
	inner:=strings.TrimSpace(s[1:len(s)-1])
	quote:=byte(0);operator:=-1;operatorText:=""
	for i:=0;i<len(inner);i++{
		ch:=inner[i]
		if quote!=0{if ch=='\\'{next,valid:=consumeCSSStringEscape(inner,i);if !valid{return "","","","",false};i=next-1;continue};if ch==quote{quote=0};continue}
		if ch=='\\'{next,valid:=consumeCSSIdentifierEscape(inner,i);if !valid{return "","","","",false};i=next-1;continue}
		if ch=='"'||ch=='\''{quote=ch;continue}
		for _,candidate:=range []string{"~=","|=","^=","$=","*=","="}{if strings.HasPrefix(inner[i:],candidate){operator=i;operatorText=candidate;break}}
		if operator>=0{break}
	}
	if quote!=0{return "","","","",false}
	if operator<0{
		raw:=strings.TrimSpace(inner)
		if raw==""{return "","","","",false}
		name,ok=decodeCSSNamespaceName(raw)
		return name,"","","",ok
	}
	rawName:=strings.TrimSpace(inner[:operator])
	name,ok=decodeCSSNamespaceName(rawName);if !ok||name==""{return "","","","",false}
	rest:=strings.TrimSpace(inner[operator+len(operatorText):])
	if rest==""{return "","","","",false}
	if rest[0]=='"'||rest[0]=='\''{
		q:=rest[0];end:=-1
		for i:=1;i<len(rest);i++{
			if rest[i]=='\\'{next,valid:=consumeCSSStringEscape(rest,i);if !valid{return "","","","",false};i=next-1;continue}
			if rest[i]==q{end=i;break}
		}
		if end<0{return "","","","",false}
		value,ok=decodeCSSString(rest[1:end]);if !ok{return "","","","",false}
		tail:=strings.Fields(rest[end+1:])
		if len(tail)>1{return "","","","",false}
		if len(tail)==1{flag=tail[0]}
	}else{
		fields:=strings.Fields(rest)
		if len(fields)==0||len(fields)>2{return "","","","",false}
		value,ok=decodeCSSIdentifierToken(fields[0]);if !ok{return "","","","",false}
		if len(fields)==2{flag=fields[1]}
	}
	flag=lowerASCII(flag)
	if flag!=""&&flag!="i"&&flag!="s"{return "","","","",false}
	if value=="" && operatorText=="" { return "","","","",false }
	return name,operatorText,value,flag,true
}
func parseCSSAttribute(s string)(name,op,value string,ok bool){
	name,op,value,_,ok=parseCSSAttributeFlags(s)
	return
}
func cssNthMatches(position, a, b int) bool {
	if position < 1 { return false }
	if a == 0 { return position == b }
	delta := position-b
	if delta%a != 0 { return false }
	return delta/a >= 0
}
func parseCSSNthExpression(raw string) (int,int,bool) {
	raw = strings.TrimSpace(raw)
	var compact strings.Builder
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' || ch == '\f' {
			previousSign := i > 0 && (raw[i-1] == '+' || raw[i-1] == '-')
			next := i+1
			for next < len(raw) && (raw[next] == ' ' || raw[next] == '\t' || raw[next] == '\r' || raw[next] == '\n' || raw[next] == '\f') { next++ }
			nextSign := next < len(raw) && (raw[next] == '+' || raw[next] == '-')
			if !previousSign && !nextSign { return 0,0,false }
			continue
		}
		compact.WriteByte(ch)
	}
	s := lowerASCII(compact.String())
	switch s {
	case "odd": return 2,1,true
	case "even": return 2,0,true
	}
	if s == "" { return 0,0,false }
	if strings.Contains(s, "n") {
		if strings.Count(s, "n") != 1 { return 0,0,false }
		parts := strings.SplitN(s, "n", 2)
		a := 0
		switch parts[0] {
		case "", "+": a = 1
		case "-": a = -1
		default:
			v, err := strconv.Atoi(parts[0]); if err != nil { return 0,0,false }; a = v
		}
		b := 0
		if parts[1] != "" {
			v, err := strconv.Atoi(parts[1]); if err != nil { return 0,0,false }; b = v
		}
		return a,b,true
	}
	b, err := strconv.Atoi(s)
	if err != nil { return 0,0,false }
	return 0,b,true
}
func cssNthPosition(n *svgNode, fromEnd, ofType bool) int {
	if n==nil||n.parent==nil{return 0};position:=0
	for i,sibling:=range n.parent.children {
		if ofType&&sibling.name!=n.name { continue }
		position++
		if sibling==n { if fromEnd { total:=0;for _,candidate:=range n.parent.children{if !ofType||candidate.name==n.name{total++}};return total-position+1 };return position }
		_ = i
	}
	return 0
}
func splitCSSNthOfClause(raw string) (formula, selector string, hasOf bool, ok bool) {
	depth, bracket := 0, 0
	quote := byte(0)
	isSpace := func(ch byte) bool { return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '\f' }
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if quote != 0 {
			if ch == '\\' {
				next, valid := consumeCSSStringEscape(raw, i); if !valid { return "", "", false, false }; i = next-1; continue
			}
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '\\' {
			next, valid := consumeCSSIdentifierEscape(raw, i); if !valid { return "", "", false, false }; i = next-1; continue
		}
		if ch == '"' || ch == '\'' { quote = ch; continue }
		switch ch {
		case '[': bracket++
		case ']': bracket--; if bracket < 0 { return "", "", false, false }
		case '(':
			if bracket == 0 { depth++ }
		case ')':
			if bracket == 0 { depth--; if depth < 0 { return "", "", false, false } }
		}
		if depth == 0 && bracket == 0 && i+2 <= len(raw) && strings.EqualFold(raw[i:i+2], "of") && i > 0 && i+2 < len(raw) {
			if isSpace(raw[i-1]) && isSpace(raw[i+2]) {
				formula = strings.TrimSpace(raw[:i-1])
				selector = strings.TrimSpace(raw[i+3:])
				return formula, selector, true, formula != "" && selector != ""
			}
		}
	}
	if quote != 0 || depth != 0 || bracket != 0 { return "", "", false, false }
	trimmed := strings.TrimSpace(raw)
	return trimmed, "", false, trimmed != ""
}
func cssNthFilteredPosition(n *svgNode, fromEnd bool, selector string) int {
	if n==nil||n.parent==nil{return 0}
	position,total:=0,0
	for _,sibling:=range n.parent.children {
		matched:=false
		for _,candidate:=range splitCSSSelectorList(selector){if matchCSSSelector(sibling,candidate){matched=true;break}}
		if !matched{continue}
		total++
		if sibling==n{position=total}
	}
	if position==0{return 0}
	if fromEnd{return total-position+1}
	return position
}
func cssPseudo(n *svgNode, name, argument string) bool {
	if n == nil { return false }
	switch name {
	case "root": return n.parent == nil
	case "first-child": return cssNthPosition(n,false,false)==1
	case "last-child": return cssNthPosition(n,true,false)==1
	case "only-child": return cssNthPosition(n,false,false)==1 && cssNthPosition(n,true,false)==1
	case "nth-child","nth-last-child","nth-of-type","nth-last-of-type":
		formula,filter,hasOf,valid:=splitCSSNthOfClause(argument);if !valid{return false}
		if hasOf&&(name=="nth-of-type"||name=="nth-last-of-type"){return false}
		a,b,ok:=parseCSSNthExpression(formula);if !ok{return false}
		fromEnd:=name=="nth-last-child"||name=="nth-last-of-type"
		ofType:=name=="nth-of-type"||name=="nth-last-of-type"
		position:=cssNthPosition(n,fromEnd,ofType)
		if hasOf{position=cssNthFilteredPosition(n,fromEnd,filter)}
		return cssNthMatches(position,a,b)
	case "first-of-type": return cssNthPosition(n,false,true)==1
	case "last-of-type": return cssNthPosition(n,true,true)==1
	case "empty": return len(n.children)==0 && strings.TrimSpace(n.text)==""
	case "lang": return cssLanguageMatches(n, argument)
	case "dir": return cssDirectionMatches(n, argument)
	default: return false
	}
}
func validCSSDirArgument(argument string) bool {
	value, ok := decodeCSSIdentifierToken(strings.TrimSpace(argument))
	if !ok { return false }
	value = lowerASCII(value)
	return value == "ltr" || value == "rtl"
}

func cssDirectionMatches(n *svgNode, argument string) bool {
	wanted, ok := decodeCSSIdentifierToken(strings.TrimSpace(argument))
	if !ok { return false }
	wanted = lowerASCII(wanted)
	if wanted != "ltr" && wanted != "rtl" { return false }
	for current := n; current != nil; current = current.parent {
		if value, exists := current.attrs["dir"]; exists {
			value = lowerASCII(strings.TrimSpace(value))
			// "auto" requires bidi analysis of descendant text. Do not
			// guess or inherit through it when the direction is unknown.
			return value == wanted
		}
	}
	return false
}

func validCSSLangArgument(argument string) bool {
	items := splitCSSSelectorList(argument)
	if len(items) == 0 { return false }
	for _, raw := range items {
		raw = strings.TrimSpace(raw)
		if raw == "" { return false }
		if raw == "*" { continue }
		if len(raw) >= 2 && (raw[0] == '"' && raw[len(raw)-1] == '"' || raw[0] == '\\'' && raw[len(raw)-1] == '\\'') {
			if _, ok := decodeCSSString(raw[1:len(raw)-1]); !ok { return false }
		} else {
			identifier := strings.TrimSuffix(raw, "-*")
			if _, ok := decodeCSSIdentifierToken(identifier); !ok { return false }
		}
	}
	return true
}

// cssLanguageMatches implements the static language-range matching used by
// :lang(). The nearest explicit xml:lang/lang declaration wins; an empty
// declaration stops inheritance. Matching is ASCII case-insensitive and
// accepts a complete language tag or a hyphen-delimited subtag prefix.
func cssLanguageMatches(n *svgNode, argument string) bool {
	if n == nil { return false }
	var language string
	found := false
	for current := n; current != nil; current = current.parent {
		if value, ok := current.attrs["{http://www.w3.org/XML/1998/namespace}lang"]; ok {
			language, found = strings.TrimSpace(value), true
			break
		}
		if value, ok := current.attrs["lang"]; ok {
			language, found = strings.TrimSpace(value), true
			break
		}
	}
	if !found || language == "" { return false }
	language = lowerASCII(language)
	for _, raw := range splitCSSSelectorList(argument) {
		raw = strings.TrimSpace(raw)
		if raw == "" { continue }
		var languageRange string
		if len(raw) >= 2 && (raw[0] == '"' && raw[len(raw)-1] == '"' || raw[0] == '\\'' && raw[len(raw)-1] == '\\'') {
			decoded, ok := decodeCSSString(raw[1:len(raw)-1])
			if !ok { continue }
			languageRange = decoded
		} else {
			if raw == "*" {
				languageRange = "*"
			} else {
				identifier := strings.TrimSuffix(raw, "-*")
				decoded, ok := decodeCSSIdentifierToken(identifier)
				if !ok { continue }
				languageRange = decoded
				if strings.HasSuffix(raw, "-*") { languageRange += "-*" }
			}
		}
		languageRange = lowerASCII(strings.TrimSpace(languageRange))
		if languageRange == "*" { return true }
		if languageRange == "" { continue }
		if strings.HasSuffix(languageRange, "-*") {
			prefix := strings.TrimSuffix(languageRange, "-*")
			if language == prefix || strings.HasPrefix(language, prefix+"-") { return true }
			continue
		}
		if language == languageRange || strings.HasPrefix(language, languageRange+"-") { return true }
	}
	return false
}

func parseCSSPseudoAt(s string, start int) (name, argument string, next int, ok bool) {
	i:=start+1;begin:=i
	for i<len(s)&&cssNameByte(s[i]){i++}
	if i==begin{return "","",start,false}
	name=s[begin:i]
	if i<len(s)&&s[i]=='(' {
		depth:=1;j:=i+1;quote:=byte(0)
		for ;j<len(s);j++ {
			ch:=s[j]
			if quote!=0 {
				if ch=='\\' { next,valid:=consumeCSSStringEscape(s,j);if !valid{return "","",start,false};j=next-1;continue }
				if ch==quote{quote=0};continue
			}
			if ch=='\\' { next,valid:=consumeCSSIdentifierEscape(s,j);if !valid{return "","",start,false};j=next-1;continue }
			if ch=='"'||ch=='\''{quote=ch;continue}
			if ch=='('{depth++;if depth>maxCSSNestingDepth{return "","",start,false}}
			if ch==')'{depth--;if depth==0{break}}
		}
		if j>=len(s)||depth!=0{return "","",start,false}
		argument=strings.TrimSpace(s[i+1:j]);i=j+1
	}
	switch name {
	case "root","first-child","last-child","only-child","first-of-type","last-of-type","empty":
		if argument!=""{return "","",start,false}
	case "nth-child","nth-last-child","nth-of-type","nth-last-of-type","not","is","where":
		if argument==""{return "","",start,false}
	case "lang":
		if !validCSSLangArgument(argument) { return "","",start,false }
	case "dir":
		if !validCSSDirArgument(argument) { return "","",start,false }
	default: return "","",start,false
	}
	return name,argument,i,true
}
func cssSpecificity(selector string)(ids,classes,types int,ok bool) {
	parts,valid:=parseCSSSelector(strings.TrimSpace(selector));if !valid{return 0,0,0,false}
	for _,part:=range parts { a,b,c,valid:=cssCompoundSpecificity(part.compound);if !valid{return 0,0,0,false};ids+=a;classes+=b;types+=c }
	return ids,classes,types,true
}
func cssMaxSpecificity(selector string)(ids,classes,types int,ok bool) {
	return cssMaxSpecificityMode(selector, true)
}
func cssMaxSpecificityStrict(selector string)(ids,classes,types int,ok bool) {
	return cssMaxSpecificityMode(selector, false)
}
func cssMaxSpecificityMode(selector string, forgiving bool)(ids,classes,types int,ok bool) {
	ok=false
	for _,candidate:=range splitCSSSelectorList(selector) {
		a,b,c,valid:=cssSpecificity(candidate)
		if !valid {
			if !forgiving { return 0,0,0,false }
			continue
		}
		if !ok||a>ids||a==ids&&(b>classes||b==classes&&c>types){ids,classes,types=a,b,c;ok=true}
	}
	return
}
func splitCSSSelectorList(raw string) []string {
	var out []string
	start, depth, bracket := 0, 0, 0
	quote := byte(0)
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if quote != 0 {
			if ch == '\\' {
				next, ok := consumeCSSStringEscape(raw, i)
				if ok { i = next - 1; continue }
			}
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '\\' {
			next, ok := consumeCSSIdentifierEscape(raw, i)
			if ok { i = next - 1; continue }
		}
		if ch == '"' || ch == '\'' { quote = ch; continue }
		if ch == '[' { bracket++ }
		if ch == ']' { bracket-- }
		if bracket == 0 {
			if ch == '(' { depth++ }
			if ch == ')' { depth-- }
			if ch == ',' && depth == 0 {
				out = append(out, strings.TrimSpace(raw[start:i]))
				start = i + 1
			}
		}
	}
	out = append(out, strings.TrimSpace(raw[start:]))
	return out
}
func cssCompoundSpecificity(s string)(ids,classes,types int,ok bool){
	for i:=0;i<len(s);{
		switch s[i] {
		case '#','.' :
			marker:=s[i];i++;st:=i;end,valid:=cssIdentifierEnd(s,i);if !valid{return 0,0,0,false};i=end;if _,valid=decodeCSSIdentifier(s[st:i]);!valid{return 0,0,0,false};if marker=='#'{ids++}else{classes++}
		case '[':
			j,valid:=cssAttributeSelectorEnd(s,i);if !valid{return 0,0,0,false};if _,_,_,valid:=parseCSSAttribute(s[i:j]);!valid{return 0,0,0,false};classes++;i=j
		case ':':
			name,arg,next,valid:=parseCSSPseudoAt(s,i);if !valid{return 0,0,0,false};i=next
			switch name {
			case "where":
				if _,_,_,valid:=cssMaxSpecificity(arg);!valid{return 0,0,0,false}
			case "not":
				a,b,c,valid:=cssMaxSpecificityStrict(arg);if !valid{return 0,0,0,false};ids+=a;classes+=b;types+=c
			case "is":
				a,b,c,valid:=cssMaxSpecificity(arg);if !valid{return 0,0,0,false};ids+=a;classes+=b;types+=c
			case "nth-child","nth-last-child":
				formula,filter,hasOf,valid:=splitCSSNthOfClause(arg);if !valid{return 0,0,0,false};if _,_,valid:=parseCSSNthExpression(formula);!valid{return 0,0,0,false};classes++
				if hasOf{a,b,c,valid:=cssMaxSpecificityStrict(filter);if !valid{return 0,0,0,false};ids+=a;classes+=b;types+=c}
			case "nth-of-type","nth-last-of-type":
				if _,_,hasOf,valid:=splitCSSNthOfClause(arg);!valid||hasOf{return 0,0,0,false};if _,_,valid:=parseCSSNthExpression(arg);!valid{return 0,0,0,false};classes++
			default:classes++
			}
		case '*': i++
		case '{':
			_, end, valid := cssQualifiedNameEnd(s, i); if !valid { return 0,0,0,false }; i = end; types++
		default:
			st:=i;end,valid:=cssIdentifierEnd(s,i);if !valid{return 0,0,0,false};i=end;if _,valid=decodeCSSIdentifier(s[st:i]);!valid{return 0,0,0,false};types++
		}
	}
	return ids,classes,types,true
}
func matchCSSCompound(n *svgNode,s string)bool{
	for i:=0;i<len(s);{
		switch s[i] {
		case '#','.' :
			marker:=s[i];i++;st:=i;end,valid:=cssIdentifierEnd(s,i);if !valid{return false};i=end;v,valid:=decodeCSSIdentifier(s[st:i]);if !valid{return false}
			if marker=='#'{if n.attrs["id"]!=v{return false}}else{found:=false;for _,cl:=range strings.Fields(n.attrs["class"]){if cl==v{found=true;break}};if !found{return false}}
		case '[':
			j,valid:=cssAttributeSelectorEnd(s,i);if !valid||!matchCSSAttribute(n,s[i:j]){return false};i=j
		case ':':
			name,arg,next,valid:=parseCSSPseudoAt(s,i);if !valid{return false}
			switch name {
			case "not","is","where":
				matched:=false;for _,candidate:=range splitCSSSelectorList(arg){if matchCSSSelector(n,candidate){matched=true;break}}
				if name=="not"&&matched||name!="not"&&!matched{return false}
			default: if !cssPseudo(n,name,arg){return false}
			};i=next
		case '*':i++
		case '{':
			name, end, valid := cssQualifiedNameEnd(s, i); if !valid { return false }; i = end
			parts := strings.SplitN(name, "\x00", 2)
			if len(parts) == 1 {
				if parts[0] != "*" && n.namespaceURI != parts[0] { return false }
			} else if parts[0] == "*" {
				if parts[1] != "*" && n.name != parts[1] && !strings.HasSuffix(n.name, "}"+parts[1]) { return false }
			} else if n.namespaceURI != parts[0] || parts[1] != "*" && strings.TrimPrefix(n.name, "{"+parts[0]+"}") != parts[1] && n.name != parts[1] {
				return false
			}
		default:st:=i;end,valid:=cssIdentifierEnd(s,i);if !valid{return false};i=end;name,valid:=decodeCSSIdentifier(s[st:i]);if !valid||n.name!=name{return false}
		}
	}
	return true
}
func previousCSSSibling(n *svgNode) *svgNode {
	if n==nil||n.parent==nil{return nil}
	for i,sibling:=range n.parent.children{if sibling==n&&i>0{return n.parent.children[i-1]}}
	return nil
}
func matchCSSSelector(n *svgNode,selector string)bool{
	parts,ok:=parseCSSSelector(selector);if !ok{return false}
	var match func(*svgNode,int)bool
	match=func(node *svgNode,index int)bool{
		if node==nil||!matchCSSCompound(node,parts[index].compound){return false}
		if index==0{return true}
		switch parts[index-1].combinator {
		case '>': return match(node.parent,index-1)
		case '+': return match(previousCSSSibling(node),index-1)
		case '~':
			for p:=previousCSSSibling(node);p!=nil;p=previousCSSSibling(p){if match(p,index-1){return true}}
			return false
		default:
			for p:=node.parent;p!=nil;p=p.parent{if match(p,index-1){return true}}
			return false
		}
	}
	return match(n,len(parts)-1)
}
func skipCSSAtRule(raw string) (string, bool) {
	if len(raw) == 0 || raw[0] != '@' { return raw, false }
	quote, paren, bracket := byte(0), 0, 0
	for i := 1; i < len(raw); i++ {
		ch := raw[i]
		if quote != 0 {
			if ch == '\\' { next, ok := consumeCSSStringEscape(raw, i); if !ok { return raw, false }; i = next-1; continue }
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '\\' { next, ok := consumeCSSIdentifierEscape(raw, i); if !ok { return raw, false }; i = next-1; continue }
		if ch == '"' || ch == '\'' { quote = ch; continue }
		switch ch {
		case '(': paren++
		case ')': paren--; if paren < 0 { return raw, false }
		case '[': bracket++
		case ']': bracket--; if bracket < 0 { return raw, false }
		case ';':
			if paren == 0 && bracket == 0 { return raw[i+1:], true }
		case '{':
			if paren == 0 && bracket == 0 {
				_, close, ok := cssRuleBlockBounds(raw)
				if !ok { return raw, false }
				return raw[close+1:], true
			}
		}
	}
	return raw, false
}

func cssSkipWhitespace(raw string, i int) int {
	for i < len(raw) && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\r' || raw[i] == '\n' || raw[i] == '\f') { i++ }
	return i
}

func cssReadNamespaceToken(raw string, i int) (string, int, bool) {
	if i >= len(raw) { return "", i, false }
	start := i
	if raw[i] == '"' || raw[i] == '\'' {
		quote := raw[i]
		i++
		for i < len(raw) {
			if raw[i] == '\\' {
				next, ok := consumeCSSStringEscape(raw, i)
				if !ok { return "", i, false }
				i = next
				continue
			}
			if raw[i] == quote { return raw[start:i+1], i+1, true }
			if raw[i] == '\n' || raw[i] == '\r' || raw[i] == '\f' { return "", i, false }
			i++
		}
		return "", i, false
	}
	if i+4 <= len(raw) && strings.EqualFold(raw[i:i+4], "url(") {
		depth, quote := 1, byte(0)
		i += 4
		for i < len(raw) {
			ch := raw[i]
			if quote != 0 {
				if ch == '\\' { next, ok := consumeCSSStringEscape(raw, i); if !ok { return "", i, false }; i = next; continue }
				if ch == quote { quote = 0 }
				i++
				continue
			}
			if ch == '"' || ch == '\'' { quote = ch; i++; continue }
			if ch == '\\' { next, ok := consumeCSSIdentifierEscape(raw, i); if !ok { return "", i, false }; i = next; continue }
			if ch == '(' { depth++ }
			if ch == ')' { depth--; if depth == 0 { return raw[start:i+1], i+1, true } }
			i++
		}
		return "", i, false
	}
	for i < len(raw) && raw[i] != ' ' && raw[i] != '\t' && raw[i] != '\r' && raw[i] != '\n' && raw[i] != '\f' && raw[i] != ';' {
		if raw[i] == '\\' {
			next, ok := consumeCSSIdentifierEscape(raw, i)
			if !ok { return "", i, false }
			i = next
			continue
		}
		i++
	}
	if i == start { return "", i, false }
	return raw[start:i], i, true
}

func decodeCSSURLUnquoted(raw string) (string, bool) {
	for i := 0; i < len(raw); i++ {
		if raw[i] == '\\' {
			next, ok := consumeCSSIdentifierEscape(raw, i)
			if !ok { return "", false }
			i = next-1
			continue
		}
		if raw[i] == '"' || raw[i] == '\'' || raw[i] == '(' || raw[i] == ')' || raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\r' || raw[i] == '\n' || raw[i] == '\f' { return "", false }
	}
	return decodeCSSString(raw)
}

func parseCSSNamespaceURI(token string) (string, bool) {
	token = strings.TrimSpace(token)
	if len(token) >= 2 && (token[0] == '"' || token[0] == '\'') && token[len(token)-1] == token[0] {
		return decodeCSSString(token[1:len(token)-1])
	}
	if len(token) >= 5 && strings.EqualFold(token[:4], "url(") && token[len(token)-1] == ')' {
		inside := strings.TrimSpace(token[4:len(token)-1])
		if len(inside) >= 2 && (inside[0] == '"' || inside[0] == '\'') && inside[len(inside)-1] == inside[0] {
			return decodeCSSString(inside[1:len(inside)-1])
		}
		return decodeCSSURLUnquoted(inside)
	}
	return "", false
}

func parseCSSNamespacePrelude(raw string) (map[string]string, string, bool) {
	namespaces := map[string]string{"xml": "http://www.w3.org/XML/1998/namespace"}
	for {
		trimmed := strings.TrimLeft(raw, " \t\r\n\f")
		if !strings.HasPrefix(trimmed, "@namespace") || len(trimmed) > len("@namespace") && cssNameByte(trimmed[len("@namespace")]) {
			if strings.HasPrefix(trimmed, "@import") || strings.HasPrefix(trimmed, "@charset") {
				remaining, ok := skipCSSAtRule(trimmed)
				if !ok { return namespaces, "", false }
				raw = remaining
				continue
			}
			return namespaces, trimmed, true
		}
		end := -1
		quote, depth := byte(0), 0
		for i := len("@namespace"); i < len(trimmed); i++ {
			ch := trimmed[i]
			if quote != 0 {
				if ch == '\\' { next, ok := consumeCSSStringEscape(trimmed, i); if !ok { return namespaces, "", false }; i = next-1; continue }
				if ch == quote { quote = 0 }
				continue
			}
			if ch == '"' || ch == '\'' { quote = ch; continue }
			if ch == '\\' { next, ok := consumeCSSIdentifierEscape(trimmed, i); if !ok { return namespaces, "", false }; i = next-1; continue }
			if ch == '(' { depth++ }
			if ch == ')' { depth--; if depth < 0 { return namespaces, "", false } }
			if ch == ';' && depth == 0 { end = i; break }
		}
		if end < 0 { return namespaces, "", false }
		declaration := strings.TrimSpace(trimmed[len("@namespace"):end])
		i := cssSkipWhitespace(declaration, 0)
		prefix := ""
		if i < len(declaration) && declaration[i] != '"' && declaration[i] != '\'' && !strings.HasPrefix(strings.ToLower(declaration[i:]), "url(") {
			token, next, ok := cssReadNamespaceToken(declaration, i)
			if !ok { raw = trimmed[end+1:]; continue }
			decoded, valid := decodeCSSIdentifierToken(token)
			if !valid { raw = trimmed[end+1:]; continue }
			prefix, i = decoded, cssSkipWhitespace(declaration, next)
		}
		uriToken, next, ok := cssReadNamespaceToken(declaration, i)
		if !ok || cssSkipWhitespace(declaration, next) != len(declaration) {
			raw = trimmed[end+1:]
			continue
		}
		uri, valid := parseCSSNamespaceURI(uriToken)
		if !valid || prefix == "xmlns" || prefix == "xml" && uri != "http://www.w3.org/XML/1998/namespace" {
			raw = trimmed[end+1:]
			continue
		}
		namespaces[prefix] = uri
		raw = trimmed[end+1:]
	}
}
func resolveCSSNamespaceSelectorList(raw string, namespaces map[string]string, forgiving bool) (string, bool) {
	items := splitCSSSelectorList(raw)
	if len(items) == 0 {
		return "", false
	}
	resolved := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			if forgiving {
				continue
			}
			return "", false
		}
		updated, ok := resolveCSSNamespaceSelectors(item, namespaces)
		if !ok {
			if forgiving {
				continue
			}
			return "", false
		}
		resolved = append(resolved, updated)
	}
	if len(resolved) == 0 {
		return "", false
	}
	return strings.Join(resolved, ", "), true
}

func resolveCSSNamespaceSelectors(selector string, namespaces map[string]string) (string, bool) {
	var out strings.Builder
	quote := byte(0)
	for i := 0; i < len(selector); i++ {
		ch := selector[i]
		if quote != 0 {
			out.WriteByte(ch)
			if ch == '\\' {
				next, ok := consumeCSSStringEscape(selector, i)
				if !ok { return "", false }
				out.WriteString(selector[i+1:next])
				i = next-1
				continue
			}
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '"' || ch == '\'' { quote = ch; out.WriteByte(ch); continue }
		if ch == '\\' {
			next, ok := consumeCSSIdentifierEscape(selector, i)
			if !ok { return "", false }
			out.WriteString(selector[i:next])
			i = next-1
			continue
		}
		if ch == ':' {
			name, argument, next, ok := parseCSSPseudoAt(selector, i)
			if !ok { return "", false }
			switch name {
			case "is", "where", "not":
				list, valid := resolveCSSNamespaceSelectorList(argument, namespaces, name != "not")
				if !valid { return "", false }
				out.WriteByte(':')
				if strings.HasPrefix(selector[i+1:next], ":") { out.WriteByte(':') }
				out.WriteString(name)
				out.WriteByte('(')
				out.WriteString(list)
				out.WriteByte(')')
				i = next-1
				continue
			case "nth-child", "nth-last-child":
				formula, filter, hasOf, valid := splitCSSNthOfClause(argument)
				if !valid { return "", false }
				if hasOf {
					list, valid := resolveCSSNamespaceSelectorList(filter, namespaces, false)
					if !valid { return "", false }
					out.WriteByte(':')
					out.WriteString(name)
					out.WriteByte('(')
					out.WriteString(formula)
					out.WriteString(" of ")
					out.WriteString(list)
					out.WriteByte(')')
					i = next-1
					continue
				}
				out.WriteString(selector[i:next])
				i = next-1
				continue
			}
		}
		if ch != '|' || i+1 < len(selector) && selector[i+1] == '=' {
			out.WriteByte(ch)
			continue
		}
		// A namespace separator is a single | between a prefix (or an empty
		// prefix) and a local name. Attribute operators |= are handled above.
		left := i-1
		for left >= 0 && (cssNameByte(selector[left]) || selector[left] == '\\' || selector[left] == '*') { left-- }
		prefixRaw := selector[left+1:i]
		if prefixRaw == "" && (i == 0 || selector[i-1] != '[' && selector[i-1] != ' ' && selector[i-1] != '\t' && selector[i-1] != '\n') {
			out.WriteByte(ch)
			continue
		}
		right := i+1
		if right < len(selector) && selector[right] == '*' {
			right++
		} else {
			var ok bool
			right, ok = cssIdentifierEnd(selector, right)
			if !ok { return "", false }
		}
		localRaw := selector[i+1:right]
		prefix := ""
		if prefixRaw == "*" {
			prefix = "*"
		} else if prefixRaw != "" {
			decoded, ok := decodeCSSIdentifierToken(prefixRaw)
			if !ok { return "", false }
			prefix = decoded
		}
		uri := ""
		switch {
		case prefix == "*":
			uri = "*"
		case prefix == "":
			// An empty namespace prefix explicitly selects no namespace; it
			// does not depend on an @namespace default declaration.
			uri = ""
		default:
			var exists bool
			uri, exists = namespaces[prefix]
			if !exists { return "", false }
		}
		local := localRaw
		if localRaw != "*" {
			decoded, ok := decodeCSSIdentifierToken(localRaw)
			if !ok { return "", false }
			local = decoded
		}
		out.WriteString("{" + uri + "}" + local)
		i = right-1
	}
	if quote != 0 { return "", false }
	return out.String(), true
}

func applyCSSDefaultNamespace(selector, namespaceURI string) (string, bool) {
	parts, ok := parseCSSSelector(selector)
	if !ok { return "", false }
	var out strings.Builder
	for i, part := range parts {
		compound, valid := applyCSSDefaultNamespaceCompound(part.compound, namespaceURI)
		if !valid { return "", false }
		out.WriteString(compound)
		if i < len(parts)-1 {
			switch part.combinator {
			case '>', '+', '~': out.WriteByte(part.combinator)
			default: out.WriteByte(' ')
			}
		}
	}
	return out.String(), true
}

func applyCSSDefaultNamespaceCompound(compound, namespaceURI string) (string, bool) {
	if compound == "" { return "", false }
	var out strings.Builder
	i := 0
	// The optional type or universal selector at the start of a compound
	// receives the default namespace. A leading explicit namespace selector
	// is already resolved and must be retained.
	if compound[0] != '{' && (compound[0] == '*' || cssNameByte(compound[0]) || compound[0] == '\\') {
		end := 1
		if compound[0] != '*' {
			var valid bool
			end, valid = cssIdentifierEnd(compound, 0)
			if !valid { return "", false }
		}
		out.WriteString("{" + namespaceURI + "}" + compound[:end])
		i = end
	}
	for i < len(compound) {
		if compound[i] != ':' {
			out.WriteByte(compound[i])
			i++
			continue
		}
		name, argument, next, valid := parseCSSPseudoAt(compound, i)
		if !valid { return "", false }
		out.WriteString(compound[i:next])
		if argument != "" || next > i && compound[next-1] == ')' {
			switch name {
			case "is", "where", "not":
				items := splitCSSSelectorList(argument)
				if len(items) == 0 { return "", false }
				var transformed []string
				for _, item := range items {
					updated, ok := applyCSSDefaultNamespace(item, namespaceURI)
					if !ok {
						// :not() uses a strict selector list, while :is() and
						// :where() discard invalid members.
						if name == "not" { return "", false }
						continue
					}
					transformed = append(transformed, updated)
				}
				if len(transformed) == 0 { return "", false }
				// Replace the argument just emitted with its namespace-resolved form.
				outText := out.String()
				out.Reset()
				out.WriteString(outText[:len(outText)-(next-i)])
				out.WriteByte(':')
				if strings.HasPrefix(compound[i+1:next], ":") { out.WriteByte(':') }
				out.WriteString(name)
				out.WriteByte('(')
				out.WriteString(strings.Join(transformed, ", "))
				out.WriteByte(')')
			case "nth-child", "nth-last-child":
				formula, filter, hasOf, valid := splitCSSNthOfClause(argument)
				if !valid { return "", false }
				if hasOf {
					updated, ok := applyCSSDefaultNamespace(filter, namespaceURI)
					if !ok { return "", false }
					outText := out.String()
					out.Reset()
					out.WriteString(outText[:len(outText)-(next-i)])
					out.WriteByte(':')
					out.WriteString(name)
					out.WriteByte('(')
					out.WriteString(formula)
					out.WriteString(" of ")
					out.WriteString(updated)
					out.WriteByte(')')
				}
			}
		}
		i = next
	}
	return out.String(), true
}
func cssQualifiedNameEnd(s string, start int) (string, int, bool) {
	if start >= len(s) || s[start] != '{' { return "", start, false }
	end := strings.IndexByte(s[start+1:], '}')
	if end < 0 { return "", start, false }
	end += start+1
	localStart := end+1
	if localStart < len(s) && s[localStart] == '*' { return s[start+1:end], localStart+1, true }
	localEnd, ok := cssIdentifierEnd(s, localStart)
	if !ok { return "", start, false }
	local, ok := decodeCSSIdentifier(s[localStart:localEnd])
	if !ok { return "", start, false }
	return s[start+1:end] + "\x00" + local, localEnd, true
}

func cssRuleBlockBounds(raw string) (int, int, bool) {
	quote := byte(0)
	open, depth := -1, 0
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if quote != 0 {
			if ch == '\\' {
				next, ok := consumeCSSStringEscape(raw, i)
				if !ok { return -1, -1, false }
				i = next-1
				continue
			}
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '\\' {
			next, ok := consumeCSSIdentifierEscape(raw, i)
			if !ok { return -1, -1, false }
			i = next-1
			continue
		}
		if ch == '"' || ch == '\'' { quote = ch; continue }
		if ch == '{' {
			if open < 0 { open = i }
			depth++
			if depth > maxCSSNestingDepth { return -1, -1, false }
		} else if ch == '}' && open >= 0 {
			depth--
			if depth == 0 { return open, i, true }
			if depth < 0 { return -1, -1, false }
		}
	}
	return open, -1, false
}

// parseCSSLayerName validates the supported dotted CSS layer-name grammar.
// Escaped dots are rejected because internal layer paths use literal dots.
func parseCSSLayerName(raw string) ([]string, bool) {
	raw = strings.Trim(raw, " \t\r\n\f")
	if raw == "" { return nil, false }
	var parts []string
	for i := 0; i < len(raw); {
		if !cssIdentifierStartsValid(raw[i:]) { return nil, false }
		end, ok := cssIdentifierEnd(raw, i)
		if !ok { return nil, false }
		part, ok := decodeCSSIdentifier(raw[i:end])
		if !ok || part == "" { return nil, false }
		parts = append(parts, part)
		i = end
		if i == len(raw) { break }
		if raw[i] != '.' { return nil, false }
		i++
		if i == len(raw) { return nil, false }
	}
	return parts, true
}

// Layer paths use length-prefixed segments instead of dotted concatenation.
// This keeps an escaped dot inside an identifier distinct from a nesting dot.
func appendCSSLayerPath(parent, segment string) string {
	return parent + strconv.Itoa(len(segment)) + ":" + segment
}

func splitCSSLayerNameList(raw string) ([]string, bool) {
	var names []string
	start := 0
	for i := 0; i < len(raw); i++ {
		if raw[i] == '\\' {
			next, ok := consumeCSSIdentifierEscape(raw, i)
			if !ok { return nil, false }
			i = next - 1
			continue
		}
		if raw[i] == ',' {
			names = append(names, raw[start:i])
			start = i + 1
		}
	}
	names = append(names, raw[start:])
	return names, true
}


var cssGeometryLengthToken = regexp.MustCompile(`^([+-]?(?:[0-9]+(?:\\.[0-9]*)?|\\.[0-9]+)(?:e[+-]?[0-9]+)?)([a-z%]*)package svg2image

import (
	"bufio"
	"encoding/xml"
	"errors"
	"fmt"
	"image"
	"image/color"
	"io"
	"math"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode/utf8"
)

var (
	ErrUnsupportedElement = errors.New("svg2image: unsupported SVG element")
	ErrUnsupportedTransform = errors.New("svg2image: invalid or unsupported SVG transform")
	ErrDocumentTooComplex = errors.New("svg2image: SVG document exceeds structural limits")
)

// Structural limits keep the in-memory node tree bounded even when callers
// deliberately provide deeply nested or attribute-heavy XML.
const (
	maxSVGElementDepth = 256
	maxSVGElementCount = 100000
	maxSVGAttributesPerElement = 256
	maxSVGReferenceDepth = 256
	maxCSSNestingDepth = 256
)

// enableBackgroundMode models the SVG 1.1 enable-background property.
// The property is deprecated by Filter Effects Level 1, but is parsed here
// for the renderer's explicit SVG 1.1 BackgroundImage compatibility path.
type enableBackgroundMode uint8

const (
	enableBackgroundAccumulate enableBackgroundMode = iota
	enableBackgroundNew
	enableBackgroundInherit
)

type enableBackgroundRegion struct {
	x, y, width, height float64
}

type enableBackground struct {
	mode enableBackgroundMode
	region enableBackgroundRegion
	hasRegion bool
	regionValid bool
}

// parseEnableBackground parses the SVG 1.1 value grammar. The property is
// non-inherited; the explicit "inherit" keyword is retained for the caller
// to resolve against the parent computed value.
// computedEnableBackground resolves the non-inherited SVG 1.1 property.
// An absent declaration uses the initial value (accumulate); only an explicit
// inherit keyword copies the parent's computed value.
func computedEnableBackground(n *svgNode, parent enableBackground) (enableBackground, error) {
	raw, declared := styleProperty(n, "enable-background")
	if !declared {
		return enableBackground{mode: enableBackgroundAccumulate, regionValid: true}, nil
	}
	value, err := parseEnableBackground(raw)
	if err != nil {
		return enableBackground{}, err
	}
	if value.mode == enableBackgroundInherit {
		return parent, nil
	}
	return value, nil
}

func parseEnableBackground(raw string) (enableBackground, error) {
	value := strings.TrimSpace(strings.ToLower(raw))
	if value == "" || value == "accumulate" {
		return enableBackground{mode: enableBackgroundAccumulate, regionValid: true}, nil
	}
	if value == "inherit" {
		return enableBackground{mode: enableBackgroundInherit, regionValid: true}, nil
	}
	fields := strings.Fields(strings.ReplaceAll(value, ",", " "))
	if len(fields) == 0 || fields[0] != "new" {
		return enableBackground{}, fmt.Errorf("invalid SVG enable-background value %q", raw)
	}
	result := enableBackground{mode: enableBackgroundNew, regionValid: true}
	if len(fields) == 1 {
		return result, nil
	}
	if len(fields) > 5 {
		return enableBackground{}, fmt.Errorf("SVG enable-background new region accepts at most four numbers")
	}
	values := [4]float64{}
	for i, field := range fields[1:] {
		parsed, err := strconv.ParseFloat(field, 64)
		if err != nil || !finiteMatrixValue(parsed) {
			return enableBackground{}, fmt.Errorf("invalid SVG enable-background region coordinate %q", field)
		}
		values[i] = parsed
	}
	if len(fields) >= 4 && values[2] < 0 || len(fields) == 5 && values[3] < 0 {
		return enableBackground{}, fmt.Errorf("SVG enable-background region width and height must not be negative")
	}
	if len(fields) != 5 {
		// SVG 1.1 says an incomplete region disables background-image access.
		result.regionValid = false
		return result, nil
	}
	result.region = enableBackgroundRegion{x: values[0], y: values[1], width: values[2], height: values[3]}
	result.hasRegion = true
	return result, nil
}

// backgroundContext is a renderer-owned scope frame. Its optional surface
// stores completed child contributions independently from the immediate
// destination, preventing accidental SourceGraphic/destination aliasing.
// enabled reports whether this SVG 1.1 value exposes a background image.
// A zero-sized explicit region disables background access.
func (value enableBackground) enabled() bool {
	return value.mode == enableBackgroundNew && value.regionValid &&
		(!value.hasRegion || value.region.width > 0 && value.region.height > 0)
}

type backgroundContext struct {
	parent *backgroundContext
	generation uint64
	mode enableBackgroundMode
	region enableBackgroundRegion
	hasRegion bool
	value enableBackground
	surface *image.RGBA
	release func()
	available bool
	regionTransform matrix
	regionInverse affineInverse
	regionDeviceBounds image.Rectangle
	regionMapped bool
	regionEmpty bool
}

// configureBackgroundRegion maps an explicit user-space region through
// the scope's composed transform and clips its device-space bounds.
func configureBackgroundRegion(frame *backgroundContext, transform matrix, bounds image.Rectangle) error {
	if frame == nil || !frame.hasRegion {
		return nil
	}
	if !transform.finite() {
		return fmt.Errorf("%w: non-finite enable-background region transform", ErrUnsupportedTransform)
	}
	region := frame.region
	maxX, maxY := region.x+region.width, region.y+region.height
	if !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) {
		return fmt.Errorf("%w: enable-background region bounds overflow", ErrUnsupportedTransform)
	}
	inverse, invertible := newAffineInverse(transform)
	frame.regionTransform = transform
	frame.regionMapped = true
	frame.regionDeviceBounds = image.Rectangle{}
	frame.regionEmpty = true
	if !invertible {
		return nil
	}
	corners := [][2]float64{{region.x, region.y}, {maxX, region.y}, {maxX, maxY}, {region.x, maxY}}
	minX, minY := math.Inf(1), math.Inf(1)
	maxDeviceX, maxDeviceY := math.Inf(-1), math.Inf(-1)
	for _, corner := range corners {
		x, y := transform.point(corner[0], corner[1])
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) {
			return fmt.Errorf("%w: enable-background region transform overflow", ErrUnsupportedTransform)
		}
		minX, minY = math.Min(minX, x), math.Min(minY, y)
		maxDeviceX, maxDeviceY = math.Max(maxDeviceX, x), math.Max(maxDeviceY, y)
	}
	minX = math.Max(minX, float64(bounds.Min.X))
	minY = math.Max(minY, float64(bounds.Min.Y))
	maxDeviceX = math.Min(maxDeviceX, float64(bounds.Max.X))
	maxDeviceY = math.Min(maxDeviceY, float64(bounds.Max.Y))
	if maxDeviceX <= minX || maxDeviceY <= minY {
		return nil
	}
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	if minX < float64(minInt) || minY < float64(minInt) ||
		maxDeviceX < float64(minInt) || maxDeviceY < float64(minInt) ||
		minX >= float64(maxInt) || minY >= float64(maxInt) ||
		maxDeviceX >= float64(maxInt) || maxDeviceY >= float64(maxInt) {
		return fmt.Errorf("%w: enable-background device bounds exceed integer coordinates", ErrUnsupportedTransform)
	}
	deviceBounds := image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxDeviceX)), int(math.Ceil(maxDeviceY))).Intersect(bounds)
	if deviceBounds.Empty() {
		return nil
	}
	frame.regionInverse = inverse
	frame.regionDeviceBounds = deviceBounds
	frame.regionEmpty = false
	return nil
}

func backgroundPixelInRegion(frame *backgroundContext, x, y int) bool {
	if frame == nil || !frame.hasRegion {
		return true
	}
	if !frame.regionMapped || frame.regionEmpty || !image.Pt(x, y).In(frame.regionDeviceBounds) {
		return false
	}
	ux, uy, ok := frame.regionInverse.point(frame.regionTransform, float64(x)+0.5, float64(y)+0.5)
	if !ok {
		return false
	}
	maxX, maxY := frame.region.x+frame.region.width, frame.region.y+frame.region.height
	return ux >= frame.region.x && ux < maxX && uy >= frame.region.y && uy < maxY
}

func compositeSurfaceOverBackground(dst, layer *image.RGBA, opacity float64, frame *backgroundContext) {
	if dst == nil || layer == nil {
		return
	}
	if frame == nil || !frame.hasRegion {
		compositeSurfaceOver(dst, layer, opacity)
		return
	}
	bounds := dst.Bounds().Intersect(layer.Bounds()).Intersect(frame.regionDeviceBounds)
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if !backgroundPixelInRegion(frame, x, y) {
				continue
			}
			i := layer.PixOffset(x, y)
			a := layer.Pix[i+3]
			if a == 0 {
				continue
			}
			c := color.NRGBA{
				R: uint8(min(255, uint32(layer.Pix[i])*255/uint32(a))),
				G: uint8(min(255, uint32(layer.Pix[i+1])*255/uint32(a))),
				B: uint8(min(255, uint32(layer.Pix[i+2])*255/uint32(a))),
				A: uint8(float64(a)*opacity + 0.5),
			}
			blend(dst, x, y, c)
		}
	}
}

func (b *temporarySurfaceBudget) currentEnableBackground() enableBackground {
	if b == nil || b.background == nil {
		return enableBackground{mode: enableBackgroundAccumulate, regionValid: true}
	}
	return b.background.value
}

// pushBackgroundScope records a container's computed SVG 1.1 background
// policy. It deliberately allocates no pixels; the later accumulation
// boundary owns surface creation. The returned closure restores the exact
// previous scope and is safe to defer on every traversal exit path.
func (b *temporarySurfaceBudget) pushBackgroundScope(value enableBackground) func() {
	if b == nil {
		return func() {}
	}
	previous := b.background
	frame := &backgroundContext{
		parent: previous,
		mode: value.mode,
		region: value.region,
		hasRegion: value.hasRegion,
		value: value,
	}
	if value.mode == enableBackgroundNew {
		frame.available = value.enabled()
	} else if previous != nil {
		frame.available = previous.available
		frame.surface = previous.surface
	}
	b.background = frame
	restored := false
	return func() {
		// Scope restoration is stack-ordered. An outer restore attempted
		// while a child is active must wait rather than releasing resources
		// still visible to that child or replacing the current frame.
		if b.background != frame {
			return
		}
		// A caller may explicitly restore and also defer the same closure.
		// Make restoration one-shot so a later invocation cannot pop a newer
		// nested scope back to this frame's parent.
		if restored {
			return
		}
		restored = true
		// Pattern cache keys and fast paths can retain this frame after the
		// traversal leaves the scope. Invalidate those entries before releasing
		// the frame's surface so neither the tile nor its Background ancestry
		// outlives the scope that defined its pixels.
		if cache := b.patternContexts; cache != nil {
			cache.invalidateBackgroundFrame(frame)
		}
		if frame.release != nil {
			frame.release()
			frame.release = nil
			frame.surface = nil
		}
		b.background = previous
	}
}

// pushBackgroundSnapshot creates an isolated, budgeted working copy of the
// nearest enabled backdrop. It is used while rendering the children of an
// isolated accumulate container: child filters observe prior siblings, but
// the container's own post-render effects are not written into that snapshot.
func (b *temporarySurfaceBudget) pushBackgroundSnapshot(bounds image.Rectangle) (func(), error) {
	if b == nil {
		return func() {}, nil
	}
	owner := nearestBackgroundNewFrame(b)
	if owner == nil || !owner.available {
		return func() {}, nil
	}
	if err := b.ensureBackgroundSurface(bounds); err != nil {
		return nil, err
	}
	owner = nearestBackgroundNewFrame(b)
	if owner == nil || owner.surface == nil {
		return nil, errors.New("SVG background snapshot source is unavailable")
	}
	surface, release, err := b.allocate(bounds)
	if err != nil {
		return nil, err
	}
	copyBounds := bounds.Intersect(owner.surface.Bounds()).Intersect(surface.Bounds())
	for y := copyBounds.Min.Y; y < copyBounds.Max.Y; y++ {
		for x := copyBounds.Min.X; x < copyBounds.Max.X; x++ {
			// A snapshot is an independent Background input, so pixels outside
			// the owner's explicit region must not become observable through
			// consumers that inspect the snapshot surface directly.
			if !backgroundPixelInRegion(owner, x, y) {
				continue
			}
			si, di := owner.surface.PixOffset(x, y), surface.PixOffset(x, y)
			copy(surface.Pix[di:di+4], owner.surface.Pix[si:si+4])
		}
	}
	previous := b.background
	snapshot := &backgroundContext{
		parent: previous,
		generation: owner.generation,
		mode: enableBackgroundNew,
		region: owner.region,
		hasRegion: owner.hasRegion,
		value: b.currentEnableBackground(),
		surface: surface,
		release: release,
		available: owner.available,
		regionTransform: owner.regionTransform,
		regionInverse: owner.regionInverse,
		regionDeviceBounds: owner.regionDeviceBounds,
		regionMapped: owner.regionMapped,
		regionEmpty: owner.regionEmpty,
	}
	b.background = snapshot
	restored := false
	return func() {
		if b.background != snapshot || restored {
			return
		}
		restored = true
		if cache := b.patternContexts; cache != nil {
			cache.invalidateBackgroundFrame(snapshot)
		}
		if snapshot.release != nil {
			snapshot.release()
			snapshot.release = nil
			snapshot.surface = nil
		}
		b.background = previous
	}, nil
}

// ensureBackgroundSurface lazily creates the destination-sized canvas
// owned by the nearest new scope. Filter-input availability is independent of
// canvas ownership: an unavailable new scope still owns its child-paint buffer.
// Explicit regions are applied when seeding and publishing pixels.
func (b *temporarySurfaceBudget) ensureBackgroundSurface(bounds image.Rectangle) error {
	if b == nil {
		return nil
	}
	frame := nearestBackgroundNewFrame(b)
	if frame == nil || frame.surface != nil {
		return nil
	}
	surface, release, err := b.allocate(bounds)
	if err != nil {
		return err
	}
	frame.surface = surface
	frame.release = release
	frame.generation++
	return nil
}

// accumulateBackgroundSurface adds a completed foreground contribution to
// the nearest active new-scope surface. Accumulate frames share their
// ancestor's surface and never own or release it.
func (b *temporarySurfaceBudget) accumulateBackgroundSurface(layer *image.RGBA, opacity float64) {
	if b == nil || layer == nil {
		return
	}
	frame := nearestBackgroundNewFrame(b)
	if frame == nil || frame.surface == nil {
		return
	}
	compositeSurfaceOverBackground(frame.surface, layer, opacity, frame)
	frame.generation++
}

type svgNode struct {
	name string
	namespaceURI string
	attrs map[string]string
	text string
	parent *svgNode
	children []*svgNode
}

type svgStyle struct {
	fill color.Color
	fillRef string
	strokeRef string
	contextFill color.Color
	contextFillRef string
	contextFillBounds floatBounds
	contextFillTransform matrix
	contextFillUserTransform matrix
	contextStroke color.Color
	contextStrokeRef string
	contextStrokeBounds floatBounds
	contextStrokeTransform matrix
	contextStrokeUserTransform matrix
	fillPaintContext bool
	fillPaintBounds floatBounds
	fillPaintTransform matrix
	fillPaintUserTransform matrix
	strokePaintContext bool
	strokePaintBounds floatBounds
	strokePaintTransform matrix
	strokePaintUserTransform matrix
	currentColor color.Color
	visibility string
	colorInterpolationFilters string
	stroke color.Color
	strokeWidth float64
	opacity float64
	fillOpacity float64
	strokeOpacity float64
	fillRule string
	clipRule string
	clipGeometry bool
	lineCap string
	lineJoin string
	miterLimit float64
	dashArray []float64
	dashOffset float64
	nonScalingStroke bool
	markerStart string
	markerMid string
	markerEnd string
	fontSize float64
	// customPropertyFallback carries inherited use-host scopes into referenced
	// instance trees; entries are ordered nearest host first.
	customPropertyFallback []cssCustomPropertyScope
}type matrix struct { a,b,c,d,e,f float64 }

func (m matrix) finite() bool {
	return finiteMatrixValue(m.a) && finiteMatrixValue(m.b) &&
		finiteMatrixValue(m.c) && finiteMatrixValue(m.d) &&
		finiteMatrixValue(m.e) && finiteMatrixValue(m.f)
}

func finiteMatrixValue(v float64) bool {
	return !math.IsNaN(v) && !math.IsInf(v, 0)
}

func identity() matrix { return matrix{a:1,d:1} }
func (m matrix) point(x, y float64) (float64, float64) {
	return math.FMA(m.a, x, math.FMA(m.c, y, m.e)),
		math.FMA(m.b, x, math.FMA(m.d, y, m.f))
}
func matrixMaxScale(m matrix) float64 {
	// For a 2x2 matrix, the largest singular value can be written as the
	// average of two hypot terms. This avoids squaring the determinant and
	// subtracting nearly equal values in the discriminant.
	scale := math.Max(math.Max(math.Abs(m.a), math.Abs(m.b)),
		math.Max(math.Abs(m.c), math.Abs(m.d)))
	if !finiteMatrixValue(scale) {
		return math.Inf(1)
	}
	if scale == 0 {
		return 0
	}
	a, b, c, d := m.a/scale, m.b/scale, m.c/scale, m.d/scale
	singular := (math.Hypot(a+d, b-c) + math.Hypot(a-d, b+c)) / 2
	return scale * singular
}
func multiplyFiniteMatrices(m, n matrix) (matrix, error) {
	result := m.mul(n)
	if !result.finite() {
		return matrix{}, fmt.Errorf("transform composition produced non-finite matrix")
	}
	return result, nil
}

func (m matrix) mul(n matrix) matrix {
	return matrix{
		a: math.FMA(m.a, n.a, m.c*n.b),
		b: math.FMA(m.b, n.a, m.d*n.b),
		c: math.FMA(m.a, n.c, m.c*n.d),
		d: math.FMA(m.b, n.c, m.d*n.d),
		e: math.FMA(m.a, n.e, math.FMA(m.c, n.f, m.e)),
		f: math.FMA(m.b, n.e, math.FMA(m.d, n.f, m.f)),
	}
}

// affineInverse maps device-space points back into the untransformed user
// coordinate system. Normalizing the linear coefficients before taking the
// determinant avoids overflow and underflow for uniformly extreme scales.
type affineInverse struct {
	a, b, c, d float64
	invScaleX, invScaleY float64
	det float64
}

func newAffineInverse(m matrix) (affineInverse, bool) {
	// Scale the two columns independently. A single global scale would
	// underflow the smaller column for highly anisotropic transforms.
	scaleX := math.Max(math.Abs(m.a), math.Abs(m.b))
	scaleY := math.Max(math.Abs(m.c), math.Abs(m.d))
	if !finiteMatrixValue(scaleX) || !finiteMatrixValue(scaleY) || scaleX == 0 || scaleY == 0 {
		return affineInverse{}, false
	}
	invScaleX, invScaleY := 1/scaleX, 1/scaleY
	if !finiteMatrixValue(invScaleX) || !finiteMatrixValue(invScaleY) {
		return affineInverse{}, false
	}
	a, b, c, d := m.a/scaleX, m.b/scaleX, m.c/scaleY, m.d/scaleY
	det := math.FMA(a, d, -b*c)
	if !finiteMatrixValue(det) || det == 0 {
		return affineInverse{}, false
	}
	return affineInverse{a: a, b: b, c: c, d: d, invScaleX: invScaleX, invScaleY: invScaleY, det: det}, true
}

func (inv affineInverse) point(m matrix, px, py float64) (float64, float64, bool) {
	sx, sy := px-m.e, py-m.f
	if !finiteMatrixValue(sx) || !finiteMatrixValue(sy) {
		return 0, 0, false
	}
	x := (math.FMA(inv.d, sx, -inv.c*sy) / inv.det) * inv.invScaleX
	y := (math.FMA(-inv.b, sx, inv.a*sy) / inv.det) * inv.invScaleY
	return x, y, finiteMatrixValue(x) && finiteMatrixValue(y)
}


// isXMLNCName validates an XML 1.0 Fifth Edition NCName. Namespace
// prefixes and local names use NCName rather than the broader XML Name
// production, so colons are deliberately excluded.
func isXMLNCName(value string) bool {
	if value == "" {
		return false
	}
	first := true
	for _, r := range value {
		valid := false
		if first {
			valid = r == '_' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' ||
				(r >= 0xC0 && r <= 0xD6) || (r >= 0xD8 && r <= 0xF6) ||
				(r >= 0xF8 && r <= 0x2FF) || (r >= 0x370 && r <= 0x37D) ||
				(r >= 0x37F && r <= 0x1FFF) || (r >= 0x200C && r <= 0x200D) ||
				(r >= 0x2070 && r <= 0x218F) || (r >= 0x2C00 && r <= 0x2FEF) ||
				(r >= 0x3001 && r <= 0xD7FF) || (r >= 0xF900 && r <= 0xFDCF) ||
				(r >= 0xFDF0 && r <= 0xFFFD) || (r >= 0x10000 && r <= 0xEFFFF)
		} else {
			valid = r == '_' || r == '-' || r == '.' || r >= '0' && r <= '9' ||
				r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r == 0xB7 ||
				(r >= 0xC0 && r <= 0xD6) || (r >= 0xD8 && r <= 0xF6) ||
				(r >= 0xF8 && r <= 0x2FF) || (r >= 0x300 && r <= 0x36F) ||
				(r >= 0x370 && r <= 0x37D) || (r >= 0x37F && r <= 0x1FFF) ||
				(r >= 0x200C && r <= 0x200D) || (r >= 0x203F && r <= 0x2040) ||
				(r >= 0x2070 && r <= 0x218F) || (r >= 0x2C00 && r <= 0x2FEF) ||
				(r >= 0x3001 && r <= 0xD7FF) || (r >= 0xF900 && r <= 0xFDCF) ||
				(r >= 0xFDF0 && r <= 0xFFFD) || (r >= 0x10000 && r <= 0xEFFFF)
		}
		if !valid {
			return false
		}
		first = false
	}
	return true
}

func resolveRawXMLName(raw xml.Name, scope map[string]string, useDefault bool) (xml.Name, error) {
	if raw.Space == "" {
		if useDefault {
			return xml.Name{Space: scope[""], Local: raw.Local}, nil
		}
		return raw, nil
	}
	uri, declared := scope[raw.Space]
	if !declared || uri == "" {
		return xml.Name{}, fmt.Errorf("undeclared namespace prefix %q", raw.Space)
	}
	return xml.Name{Space: uri, Local: raw.Local}, nil
}

func validateXMLAttributes(attrs []xml.Attr) error {
	seen := make(map[xml.Name]struct{}, len(attrs))
	for _, attr := range attrs {
		if _, exists := seen[attr.Name]; exists {
			return errors.New("duplicate XML attribute")
		}
		seen[attr.Name] = struct{}{}
		isDefaultDeclaration := attr.Name.Space == "" && attr.Name.Local == "xmlns"
		isPrefixedDeclaration := attr.Name.Space == "xmlns"
		if !isDefaultDeclaration && !isPrefixedDeclaration {
			continue
		}
		prefix := attr.Name.Local
		uri := attr.Value
		if isDefaultDeclaration { prefix = "" }
		if prefix == "xmlns" {
			return errors.New("the xmlns prefix cannot be declared")
		}
		if prefix == "xml" {
			if uri != "http://www.w3.org/XML/1998/namespace" {
				return errors.New("the xml prefix must be bound to its reserved namespace")
			}
			continue
		}
		if uri == "http://www.w3.org/XML/1998/namespace" || uri == "http://www.w3.org/2000/xmlns/" {
			return errors.New("reserved XML namespace cannot be bound to this prefix")
		}
		if prefix != "" && uri == "" {
			return errors.New("a prefixed namespace declaration cannot be empty")
		}
	}
	return nil
}
var xmlDeclarationPattern = regexp.MustCompile(`^version[ \t\r\n]*=[ \t\r\n]*(?:"1\.0"|'1\.0')(?:[ \t\r\n]+encoding[ \t\r\n]*=[ \t\r\n]*(?:"[A-Za-z][A-Za-z0-9._-]*"|'[A-Za-z][A-Za-z0-9._-]*'))?(?:[ \t\r\n]+standalone[ \t\r\n]*=[ \t\r\n]*(?:"(?:yes|no)"|'(?:yes|no)'))?[ \t\r\n]*$`)

func validateXMLDeclaration(instruction []byte) error {
	if !xmlDeclarationPattern.Match(instruction) {
		return errors.New("malformed XML declaration")
	}
	return nil
}
// isXMLWhitespace reports whether data contains only the four whitespace
// characters permitted by the XML grammar (space, tab, carriage return, LF).
// Unicode whitespace such as NBSP is character data, not document markup.
// isValidXML10String reports whether every rune belongs to the XML 1.0
// Fifth Edition Char production. UTF-8 decoding is handled by encoding/xml;
// this additionally rejects forbidden control characters in token content.
func isValidXML10String(value string) bool {
	for _, r := range value {
		if r == 0x9 || r == 0xA || r == 0xD ||
			(r >= 0x20 && r <= 0xD7FF) ||
			(r >= 0xE000 && r <= 0xFFFD) ||
			(r >= 0x10000 && r <= 0x10FFFF) {
			continue
		}
		return false
	}
	return true
}

func isXMLWhitespace(data []byte) bool {
	for _, b := range data {
		if b != ' ' && b != '\t' && b != '\r' && b != '\n' {
			return false
		}
	}
	return true
}

func parseSVG(r io.Reader) (*svgNode,error) {
	input := bufio.NewReader(r)
	if prefix, _ := input.Peek(3); len(prefix) == 3 && prefix[0] == 0xEF && prefix[1] == 0xBB && prefix[2] == 0xBF {
		_, _ = input.Discard(3)
	}
	dec:=xml.NewDecoder(input)
	var root *svgNode
	stack:=make([]*svgNode,0,16)
	elementNames := make([]xml.Name, 0, 16)
	namespaceScopes := make([]map[string]string, 0, 16)
	rootUsesSVGNamespace := false
	elementCount:=0
	seenXMLToken := false
	for {
		tok,err:=dec.RawToken()
		if err==io.EOF { break }
		if err!=nil { return nil,fmt.Errorf("invalid XML: %w",err) }
		if instruction, ok := tok.(xml.ProcInst); ok && strings.EqualFold(instruction.Target, "xml") {
			if instruction.Target != "xml" || seenXMLToken {
				return nil, errors.New("XML declaration must appear exactly once at the start of the document")
			}
			if err := validateXMLDeclaration(instruction.Inst); err != nil {
				return nil, err
			}
		}
		seenXMLToken = true
		switch t:=tok.(type) {
		case xml.StartElement:
			// Enforce structural limits before copying namespace scopes or
			// allocating per-element attribute maps.
			if len(stack) >= maxSVGElementDepth || len(t.Attr) > maxSVGAttributesPerElement {
				return nil, ErrDocumentTooComplex
			}
			elementCount++
			if elementCount > maxSVGElementCount {
				return nil, ErrDocumentTooComplex
			}
			if !isXMLNCName(t.Name.Local) || t.Name.Space != "" && !isXMLNCName(t.Name.Space) {
				return nil, errors.New("invalid XML qualified element name")
			}
			if !isValidXML10String(t.Name.Space) || !isValidXML10String(t.Name.Local) {
				return nil, errors.New("invalid XML character in element name")
			}
			for _, attr := range t.Attr {
				if !isXMLNCName(attr.Name.Local) || attr.Name.Space != "" && !isXMLNCName(attr.Name.Space) {
					return nil, errors.New("invalid XML qualified attribute name")
				}
				if !isValidXML10String(attr.Name.Space) || !isValidXML10String(attr.Name.Local) || !isValidXML10String(attr.Value) {
					return nil, errors.New("invalid XML character in attribute")
				}
			}
			namespaceScope := map[string]string{"xml": "http://www.w3.org/XML/1998/namespace"}
			if len(namespaceScopes) > 0 {
				for prefix, uri := range namespaceScopes[len(namespaceScopes)-1] {
					namespaceScope[prefix] = uri
				}
			}
			for _, attr := range t.Attr {
				if attr.Name.Space == "xmlns" {
					namespaceScope[attr.Name.Local] = attr.Value
				} else if attr.Name.Space == "" && attr.Name.Local == "xmlns" {
					namespaceScope[""] = attr.Value
				}
			}
			rawElementName := t.Name
			resolvedElementName, err := resolveRawXMLName(rawElementName, namespaceScope, true)
			if err != nil {
				return nil, fmt.Errorf("invalid XML element name: %w", err)
			}
			resolvedAttrs := make([]xml.Attr, len(t.Attr))
			for i, attr := range t.Attr {
				resolvedAttrs[i] = attr
				if attr.Name.Space == "xmlns" || attr.Name.Space == "" && attr.Name.Local == "xmlns" {
					continue
				}
				resolvedAttrs[i].Name, err = resolveRawXMLName(attr.Name, namespaceScope, false)
				if err != nil {
					return nil, fmt.Errorf("invalid XML attribute name: %w", err)
				}
			}
			if err := validateXMLAttributes(resolvedAttrs); err != nil {
				return nil, fmt.Errorf("invalid XML attributes: %w", err)
			}
			t.Name = resolvedElementName
			t.Attr = resolvedAttrs
			namespaceScopes = append(namespaceScopes, namespaceScope)
			name := t.Name.Local
			if root == nil {
				rootUsesSVGNamespace = t.Name.Space == "http://www.w3.org/2000/svg"
			}
			if t.Name.Space != "" && t.Name.Space != "http://www.w3.org/2000/svg" || t.Name.Space == "" && root != nil && rootUsesSVGNamespace {
				// Foreign-namespace elements must not masquerade as supported
				// SVG elements merely because their local names happen to match.
				name = "{" + t.Name.Space + "}" + t.Name.Local
			}
			n:=&svgNode{name:name,namespaceURI:t.Name.Space,attrs:make(map[string]string,len(t.Attr))}
			for _, a := range t.Attr {
				// Namespace declarations affect name resolution but are not
				// ordinary SVG attributes and must not enter the render tree.
				if a.Name.Space == "xmlns" || a.Name.Space == "" && a.Name.Local == "xmlns" {
					continue
				}
				key := a.Name.Local
				if a.Name.Space == "http://www.w3.org/1999/xlink" && a.Name.Local == "href" {
					// XLink href is the one legacy namespaced attribute that
					// participates in SVG reference fallback.
					key = "xlink:href"
				} else if a.Name.Space != "" {
					// Do not let attributes from unrelated namespaces alias
					// unqualified SVG attributes with the same local name.
					key = "{" + a.Name.Space + "}" + a.Name.Local
				}
				n.attrs[key] = a.Value
			}
			if len(stack)>0 { p:=stack[len(stack)-1]; n.parent=p; p.children=append(p.children,n) } else if root==nil { root=n } else { return nil,errors.New("multiple root elements") }
			stack=append(stack,n)
			elementNames = append(elementNames, rawElementName)
		case xml.EndElement:
			if !isXMLNCName(t.Name.Local) || t.Name.Space != "" && !isXMLNCName(t.Name.Space) {
				return nil, errors.New("invalid XML qualified closing element name")
			}
			if !isValidXML10String(t.Name.Space) || !isValidXML10String(t.Name.Local) {
				return nil, errors.New("invalid XML character in closing element name")
			}
			if len(stack)==0 || len(namespaceScopes)==0 { return nil,errors.New("unexpected closing element") }
			if _, err := resolveRawXMLName(t.Name, namespaceScopes[len(namespaceScopes)-1], true); err != nil {
				return nil, fmt.Errorf("invalid XML closing element: %w", err)
			}
			if t.Name != elementNames[len(elementNames)-1] {
				return nil, errors.New("mismatched closing element")
			}
			stack=stack[:len(stack)-1]
			elementNames=elementNames[:len(elementNames)-1]
			namespaceScopes = namespaceScopes[:len(namespaceScopes)-1]
		case xml.CharData:
			if !isValidXML10String(string(t)) {
				return nil, errors.New("invalid XML character in character data")
			}
			if len(stack) > 0 && stack[len(stack)-1].name == "style" {
				stack[len(stack)-1].text += string(t)
				if len(stack[len(stack)-1].text) > 1<<20 { return nil, ErrDocumentTooComplex }
			}
			// XML permits whitespace around the document element, but any
			// non-whitespace character data outside it makes the document
			// malformed and must not be silently discarded.
			if len(stack)==0 && !isXMLWhitespace(t) {
				return nil,errors.New("character data outside root element")
			}
		case xml.Comment:
			if !isValidXML10String(string(t)) {
				return nil, errors.New("invalid XML character in comment")
			}
		case xml.ProcInst:
			if !isValidXML10String(t.Target) || !isValidXML10String(string(t.Inst)) {
				return nil, errors.New("invalid XML character in processing instruction")
			}
		case xml.Directive:
			if !isValidXML10String(string(t)) {
				return nil, errors.New("invalid XML character in directive")
			}
			// DTD processing is intentionally unsupported. encoding/xml RawToken
			// exposes declarations as Directive tokens, including unknown
			// declarations that are not valid XML document syntax. Reject every
			// directive rather than special-casing only DOCTYPE.
			return nil, errors.New("XML directives are not supported")
		}
	}
	if root==nil || len(stack)!=0 { return nil,errors.New("incomplete SVG document") }
	if root.name!="svg" { return nil,errors.New("root element must be svg") }
	return root,nil
}

// number parses an SVG numeric value. Absolute CSS length units are converted
// to CSS pixels (96 dpi), which is the SVG user-unit basis for physical units.
// Unitless values and px values retain their numeric value.
func number(s string, fallback float64) float64 {
	s = strings.TrimSpace(s)
	if s == "" {
		return fallback
	}
	i := 0
	for i < len(s) && (s[i] == '+' || s[i] == '-' || s[i] == '.' ||
		s[i] >= '0' && s[i] <= '9' || s[i] == 'e' || s[i] == 'E') {
		i++
	}
	if i == 0 {
		return fallback
	}
	v, err := strconv.ParseFloat(s[:i], 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
		return fallback
	}
	unit := strings.ToLower(strings.TrimSpace(s[i:]))
	switch unit {
	case "", "px":
		// CSS pixel / SVG user unit.
	case "in":
		v *= 96
	case "cm":
		v *= 96 / 2.54
	case "mm":
		v *= 96 / 25.4
	case "q":
		v *= 96 / 101.6
	case "pt":
		v *= 96 / 72
	case "pc":
		v *= 16
	default:
		return fallback
	}
	if math.IsNaN(v) || math.IsInf(v, 0) {
		return fallback
	}
	return v
}


func parseCSSLabComponent(raw string, percentageScale float64) (float64, bool) {
	if strings.EqualFold(raw, "none") {
		return 0, true
	}
	if strings.HasSuffix(raw, "%") {
		v, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(raw, "%")), 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) { return 0, false }
		return v * percentageScale / 100, true
	}
	v, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(v) || math.IsInf(v, 0) { return 0, false }
	return v, true
}

func cssLabToSRGB(L, a, b float64) [3]float64 {
	fy := (L + 16) / 116
	fx := fy + a/500
	fz := fy - b/200
	const epsilon = 216.0 / 24389.0
	const kappa = 24389.0 / 27.0
	inverse := func(v float64) float64 {
		if v*v*v > epsilon { return v*v*v }
		return (116*v - 16) / kappa
	}
	x := 0.96422 * inverse(fx)
	y := 1.0
	if L > kappa*epsilon { y = math.Pow((L+16)/116, 3) } else { y = L/kappa }
	z := 0.82521 * inverse(fz)

	// Linear Bradford chromatic adaptation from the Lab D50 white to D65.
	x65 := 0.9555766*x - 0.0230393*y + 0.0631636*z
	y65 := -0.0282895*x + 1.0099416*y + 0.0210077*z
	z65 := 0.0122982*x - 0.0204830*y + 1.3299098*z
	return [3]float64{
		encodeSRGB(3.2409699419045226*x65 - 1.537383177570094*y65 - 0.498610760293*z65),
		encodeSRGB(-0.9692436362808796*x65 + 1.8759675015077202*y65 + 0.04155505740717559*z65),
		encodeSRGB(0.05563007969699366*x65 - 0.20397695888897652*y65 + 1.0569715142428786*z65),
	}
}

func cssOKLabToSRGB(L, a, b float64) [3]float64 {
	l := math.Pow(L+0.3963377774*a+0.2158037573*b, 3)
	m := math.Pow(L-0.1055613458*a-0.0638541728*b, 3)
	s := math.Pow(L-0.0894841775*a-1.2914855480*b, 3)
	return [3]float64{
		encodeSRGB(4.0767416621*l - 3.3077115913*m + 0.2309699292*s),
		encodeSRGB(-1.2684380046*l + 2.6097574011*m - 0.3413193965*s),
		encodeSRGB(-0.0041960863*l - 0.7034186147*m + 1.7076147010*s),
	}
}

// linearSRGBToOKLab converts linear-light sRGB to OKLab.
func linearSRGBToOKLab(rgb [3]float64) [3]float64 {
 l:=0.4122214708*rgb[0]+0.5363325363*rgb[1]+0.0514459929*rgb[2]
 m:=0.2119034982*rgb[0]+0.6806995451*rgb[1]+0.1073969566*rgb[2]
 s:=0.0883024619*rgb[0]+0.2817188376*rgb[1]+0.6299787005*rgb[2]
 l,m,s=math.Cbrt(l),math.Cbrt(m),math.Cbrt(s)
 return [3]float64{0.2104542553*l+0.7936177850*m-0.0040720468*s,1.9779984951*l-2.4285922050*m+0.4505937099*s,0.0259040371*l+0.7827717662*m-0.8086757660*s}
}

func okLabToLinearSRGB(v [3]float64) [3]float64 {
 l:=v[0]+0.3963377774*v[1]+0.2158037573*v[2]
 m:=v[0]-0.1055613458*v[1]-0.0638541728*v[2]
 s:=v[0]-0.0894841775*v[1]-1.2914855480*v[2]
 l,m,s=l*l*l,m*m*m,s*s*s
 return [3]float64{4.0767416621*l-3.3077115913*m+0.2309699292*s,-1.2684380046*l+2.6097574011*m-0.3413193965*s,-0.0041960863*l-0.7034186147*m+1.7076147010*s}
}

func inSRGBGamut(rgb [3]float64) bool {
 for _,v:=range rgb { if v < -1e-7 || v > 1+1e-7 || math.IsNaN(v) || math.IsInf(v,0) { return false } }
 return true
}

// mapSRGBGamutOKLCH reduces chroma at constant OKLab lightness and hue.
func deltaEOK(a, b [3]float64) float64 {
 dl, da, db := a[0]-b[0], a[1]-b[1], a[2]-b[2]
 return math.Sqrt(dl*dl+da*da+db*db)
}

func clipLinearSRGB(rgb [3]float64) [3]float64 {
 return [3]float64{clampUnit(rgb[0]),clampUnit(rgb[1]),clampUnit(rgb[2])}
}

func encodeLinearSRGB(rgb [3]float64) [3]float64 {
 return [3]float64{encodeSRGB(clampUnit(rgb[0])),encodeSRGB(clampUnit(rgb[1])),encodeSRGB(clampUnit(rgb[2]))}
}

// mapSRGBGamutOKLCH implements CSS Color 4's binary-search chroma reduction
// with the local-MINDE clipping check for the 8-bit sRGB destination.
func mapSRGBGamutOKLCH(encoded [3]float64) [3]float64 {
 linear:=[3]float64{decodeSRGB(encoded[0]),decodeSRGB(encoded[1]),decodeSRGB(encoded[2])}
 if inSRGBGamut(linear) { return encoded }
 origin:=linearSRGBToOKLab(linear)
 if origin[0]<=0 { return [3]float64{} }
 if origin[0]>=1 { return [3]float64{1,1,1} }

 const jnd=0.02
 const epsilon=0.0001
 clippedLinear:=clipLinearSRGB(linear)
 clippedLab:=linearSRGBToOKLab(clippedLinear)
 if deltaEOK(clippedLab,origin)<jnd { return encodeLinearSRGB(clippedLinear) }

 chroma:=math.Hypot(origin[1],origin[2])
 if chroma<1e-12 { return encodeLinearSRGB(clippedLinear) }
 hueA,hueB:=origin[1]/chroma,origin[2]/chroma
 min,max:=0.0,chroma
 minInGamut:=true
 currentClip:=clippedLinear
 for max-min>epsilon {
  candidateChroma:=(min+max)/2
  candidateLab:=[3]float64{origin[0],hueA*candidateChroma,hueB*candidateChroma}
  candidateLinear:=okLabToLinearSRGB(candidateLab)
  if minInGamut && inSRGBGamut(candidateLinear) {
   min=candidateChroma
   continue
  }
  currentClip=clipLinearSRGB(candidateLinear)
  clippedCandidateLab:=linearSRGBToOKLab(currentClip)
  difference:=deltaEOK(clippedCandidateLab,candidateLab)
  if difference<jnd {
   if jnd-difference<epsilon { return encodeLinearSRGB(currentClip) }
   minInGamut=false
   min=candidateChroma
  } else {
   max=candidateChroma
  }
 }
 return encodeLinearSRGB(currentClip)
}

func parseCSSLabColorFloat(name string, fields []string, alpha float64) ([4]float64, bool) {
	var result [4]float64
	if len(fields) != 3 { return result, false }
	lightnessScale := 100.0
	if name == "oklab" || name == "oklch" { lightnessScale = 1 }
	L, ok := parseCSSLabComponent(fields[0], lightnessScale)
	if !ok { return result, false }
	L = math.Max(0, math.Min(lightnessScale, L))
	// Do not collapse lightness endpoints before parsing chromatic components.
	var a, b float64
	if name == "lab" || name == "oklab" {
		axisScale := 125.0
		if name == "oklab" { axisScale = 0.4 }
		a, ok = parseCSSLabComponent(fields[1], axisScale)
		if !ok { return result, false }
		b, ok = parseCSSLabComponent(fields[2], axisScale)
		if !ok { return result, false }
	} else {
		chromaScale := 150.0
		if name == "oklch" { chromaScale = 0.4 }
		chroma, valid := parseCSSLabComponent(fields[1], chromaScale)
		if !valid { return result, false }
		chroma = math.Max(0, chroma)
		hue := 0.0
		if !strings.EqualFold(fields[2], "none") {
			hue, valid = parseHue(fields[2])
			if !valid { return result, false }
		}
		radians := hue * 2 * math.Pi
		a, b = chroma*math.Cos(radians), chroma*math.Sin(radians)
	}
	var rgb [3]float64
	if name == "lab" || name == "lch" {
		rgb = cssLabToSRGB(L, a, b)
	} else {
		rgb = cssOKLabToSRGB(L, a, b)
	}
	rgb = mapSRGBGamutOKLCH(rgb)
	result = [4]float64{clampUnit(rgb[0]), clampUnit(rgb[1]), clampUnit(rgb[2]), clampUnit(alpha)}
	return result, true
}

func parseCSSLabColor(name string, fields []string, alpha float64) color.Color {
	rgba, ok := parseCSSLabColorFloat(name, fields, alpha)
	if !ok { return nil }
	return color.NRGBA{
		R: uint8(rgba[0]*255+0.5), G: uint8(rgba[1]*255+0.5),
		B: uint8(rgba[2]*255+0.5), A: uint8(rgba[3]*255+0.5),
	}
}


// parseCSSColorFunctionFloat parses CSS Color 4 color() values without
// quantizing the converted sRGB channels to 8-bit. Gradient stops use this
// path so fractional source coordinates survive until interpolation.

// hslToRGBFloat converts normalized HSL components without 8-bit quantization.
func hslToRGBFloat(h, saturation, lightness float64) [3]float64 {
	if saturation == 0 { return [3]float64{lightness, lightness, lightness} }
	q := lightness * (1+saturation)
	if lightness >= 0.5 { q = lightness + saturation - lightness*saturation }
	p := 2*lightness-q
	hue := func(t float64) float64 {
		if t < 0 { t++ }; if t > 1 { t-- }
		if t < 1.0/6 { return p+(q-p)*6*t }
		if t < 0.5 { return q }
		if t < 2.0/3 { return p+(q-p)*(2.0/3-t)*6 }
		return p
	}
	return [3]float64{clampUnit(hue(h+1.0/3)),clampUnit(hue(h)),clampUnit(hue(h-1.0/3))}
}

func parseCSSColorFunctionFloat(raw string) ([4]float64, bool) {
	var result [4]float64
	value := strings.TrimSpace(strings.ToLower(raw))
	if !strings.HasSuffix(value, ")") { return result, false }
	open := strings.IndexByte(value, '(')
	if open <= 0 { return result, false }
	name := strings.TrimSpace(value[:open])
	if name == "rgb" || name == "rgba" || name == "hsl" || name == "hsla" || name == "hwb" {
		body := strings.TrimSpace(value[open+1:len(value)-1])
		commaSyntax := strings.Contains(body, ",")
		body = strings.ReplaceAll(body, ",", " ")
		body = strings.ReplaceAll(body, "/", " / ")
		fields := strings.Fields(body)
		alpha := 1.0
		if commaSyntax && len(fields) == 4 && name != "hwb" {
			parsed, ok := parseCSSAlpha(fields[3]); if !ok { return result, false }; alpha = parsed; fields = fields[:3]
		} else {
			slash := -1
			for i, field := range fields { if field == "/" { if slash >= 0 { return result, false }; slash = i } }
			if slash >= 0 {
				if slash+2 != len(fields) { return result, false }
				parsed, ok := parseCSSAlpha(fields[slash+1]); if !ok { return result, false }; alpha = parsed; fields = fields[:slash]
			}
		}
		if len(fields) != 3 { return result, false }
		var rgb [3]float64
		switch name {
		case "rgb", "rgba":
			percent := strings.HasSuffix(fields[0], "%")
			for i, field := range fields {
				if strings.HasSuffix(field, "%") != percent { return result, false }
				if strings.EqualFold(field, "none") { rgb[i] = 0; continue }
				if percent {
					v, err := strconv.ParseFloat(strings.TrimSuffix(field, "%"), 64)
					if err != nil || math.IsNaN(v) || math.IsInf(v, 0) { return result, false }
					rgb[i] = clampUnit(v/100)
				} else {
					v, err := strconv.ParseFloat(field, 64)
					if err != nil || math.IsNaN(v) || math.IsInf(v, 0) { return result, false }
					rgb[i] = clampUnit(v/255)
				}
			}
		case "hsl", "hsla", "hwb":
			h, ok := parseHue(fields[0]); if !ok { return result, false }
			second, ok := parsePercent(fields[1]); if !ok { return result, false }
			third, ok := parsePercent(fields[2]); if !ok { return result, false }
			if name == "hwb" {
				w, b := second, third
				if w+b >= 1 { gray := w/(w+b); rgb = [3]float64{gray,gray,gray} } else {
					base := hslToRGBFloat(h,1,0.5); factor := 1-w-b
					for i := range rgb { rgb[i] = base[i]*factor+w }
				}
			} else {
				rgb = hslToRGBFloat(h,second,third)
			}
		}
		result = [4]float64{clampUnit(rgb[0]),clampUnit(rgb[1]),clampUnit(rgb[2]),clampUnit(alpha)}
		return result, true
	}
	if name == "lab" || name == "lch" || name == "oklab" || name == "oklch" {
		body := strings.Fields(strings.ReplaceAll(value[open+1:len(value)-1], "/", " / "))
		slash := -1
		for i, field := range body {
			if field == "/" { if slash >= 0 { return result, false }; slash = i }
		}
		alpha := 1.0
		if slash >= 0 {
			if slash+2 != len(body) { return result, false }
			parsed, ok := parseCSSAlpha(body[slash+1]); if !ok { return result, false }; alpha = parsed
			body = body[:slash]
		}
		return parseCSSLabColorFloat(name, body, alpha)
	}
	if name != "color" { return result, false }
	fields := strings.Fields(strings.ReplaceAll(value[open+1:len(value)-1], "/", " / "))
	slash := -1
	for i, field := range fields {
		if field == "/" {
			if slash >= 0 {
				return result, false
			}
			slash = i
		}
	}
	alpha := 1.0
	if slash >= 0 {
		if slash+2 != len(fields) {
			return result, false
		}
		parsed, ok := parseCSSAlpha(fields[slash+1])
		if !ok {
			return result, false
		}
		alpha = parsed
		fields = fields[:slash]
	}
	if len(fields) != 4 {
		return result, false
	}
	space := fields[0]
	switch space {
	case "srgb", "srgb-linear", "display-p3", "display-p3-linear", "a98-rgb", "rec2020", "prophoto-rgb", "xyz", "xyz-d50", "xyz-d65":
	default:
		return result, false
	}
	channels := [3]float64{}
	for i, component := range fields[1:] {
		channel, ok := parseColorComponent(component)
		if !ok {
			return result, false
		}
		switch space {
		case "display-p3":
			channel = decodeSRGB(channel)
		case "a98-rgb":
			channel = decodeA98RGB(channel)
		case "rec2020":
			channel = decodeRec2020(channel)
		case "prophoto-rgb":
			channel = decodeProPhotoRGB(channel)
		}
		channels[i] = channel
	}
	switch space {
	case "display-p3", "display-p3-linear":
		channels = displayP3ToSRGB(channels)
	case "a98-rgb":
		channels = a98RGBToSRGB(channels)
	case "rec2020":
		channels = rec2020ToSRGB(channels)
	case "prophoto-rgb":
		channels = proPhotoRGBToSRGB(channels)
	case "xyz-d50":
		channels = xyzD50ToSRGB(channels)
	case "xyz", "xyz-d65":
		channels = xyzD65ToSRGB(channels)
	case "srgb-linear":
		for i, channel := range channels {
			channels[i] = encodeSRGB(channel)
		}
	}
	channels = mapSRGBGamutOKLCH(channels)
	result = [4]float64{
		clampUnit(channels[0]), clampUnit(channels[1]),
		clampUnit(channels[2]), clampUnit(alpha),
	}
	return result, true
}

func parseColor(s string) color.Color {
 s=strings.TrimSpace(strings.ToLower(s))
 switch s {
 case "", "none": return nil
 case "black": return color.RGBA{0,0,0,255}
 case "white": return color.RGBA{255,255,255,255}
 case "red": return color.RGBA{255,0,0,255}
 case "green": return color.RGBA{0,128,0,255}
 case "blue": return color.RGBA{0,0,255,255}
 case "yellow": return color.RGBA{255,255,0,255}
 case "gray","grey": return color.RGBA{128,128,128,255}
 case "silver": return color.RGBA{192,192,192,255}
 case "maroon": return color.RGBA{128,0,0,255}
 case "olive": return color.RGBA{128,128,0,255}
 case "lime": return color.RGBA{0,255,0,255}
 case "aqua","cyan": return color.RGBA{0,255,255,255}
 case "teal": return color.RGBA{0,128,128,255}
 case "navy": return color.RGBA{0,0,128,255}
 case "fuchsia","magenta": return color.RGBA{255,0,255,255}
 case "purple": return color.RGBA{128,0,128,255}
 case "orange": return color.RGBA{255,165,0,255}
 case "pink": return color.RGBA{255,192,203,255}
 case "rebeccapurple": return color.RGBA{102,51,153,255}
 case "transparent": return color.RGBA{}
 }
 if v,ok:=cssNamedColors[s];ok { return color.RGBA{R:uint8(v>>16),G:uint8(v>>8),B:uint8(v),A:255} }
 if strings.HasPrefix(s,"#") {
  h:=s[1:]
  if len(h)==3 || len(h)==4 {
   v:=[4]byte{0,0,0,255}; for i:=0;i<len(h);i++ { n,e:=strconv.ParseUint(string(h[i]),16,8);if e!=nil{return nil};v[i]=byte(n)*17 };return color.NRGBA{R:v[0],G:v[1],B:v[2],A:v[3]}
  }
  if len(h)==6 || len(h)==8 {
   v:=[4]byte{0,0,0,255};for i:=0;i<len(h)/2;i++ {n,e:=strconv.ParseUint(h[i*2:i*2+2],16,8);if e!=nil{return nil};v[i]=byte(n)};return color.NRGBA{R:v[0],G:v[1],B:v[2],A:v[3]}
  }
  return nil
 }
 if i:=strings.IndexByte(s,'(');i>0 && strings.HasSuffix(s,")") {
  name:=strings.TrimSpace(s[:i])
  body:=strings.TrimSpace(s[i+1:len(s)-1])
  legacyCommaSyntax:=strings.Contains(body,",")
  isRGB:=name=="rgb"||name=="rgba"
  isHSL:=name=="hsl"||name=="hsla"
  isLegacyFamily:=isRGB||isHSL
  fields:=[]string{}
  alpha:=1.0

  if legacyCommaSyntax {
   // Only rgb[a]() and hsl[a]() have legacy comma syntax. Keep its grammar
   // separate instead of normalizing commas into spaces, which can accept
   // invalid mixed modern/legacy forms.
   if !isLegacyFamily || strings.Contains(body,"/") { return nil }
   parts:=strings.Split(body,",")
   expected:=3
   if name=="rgba"||name=="hsla" { expected=4 }
   if len(parts)!=expected { return nil }
   for _,part:=range parts {
    tokens:=strings.Fields(part)
    if len(tokens)!=1 || strings.EqualFold(tokens[0],"none") { return nil }
    fields=append(fields,tokens[0])
   }
   if isRGB {
    percentage:=strings.HasSuffix(fields[0],"%")
    for _,channel:=range fields[1:3] {
     if strings.HasSuffix(channel,"%")!=percentage { return nil }
    }
   }
   if expected==4 {
    parsed,ok:=parseCSSAlpha(fields[3])
    if !ok { return nil }
    alpha=parsed
    fields=fields[:3]
   }
  } else {
   // Modern syntax uses whitespace between channels and a slash before
   // optional alpha. A fourth bare channel is never an alpha separator.
   body=strings.ReplaceAll(body,"/"," / ")
   fields=strings.Fields(body)
   slash:=-1
   for j,v:=range fields {
    if v=="/" {
     if slash>=0 { return nil }
     slash=j
    }
   }
   if slash>=0 {
    if slash+2!=len(fields) { return nil }
    parsed,ok:=parseCSSAlpha(fields[slash+1])
    if !ok { return nil }
    alpha=parsed
    fields=fields[:slash]
   }
   expected:=3
   if name=="color" { expected=4 }
   if len(fields)!=expected { return nil }
  }

  if name=="rgb"||name=="rgba" {
   vals:=[3]uint8{}
   for j,v:=range fields {
    n,ok:=parseRGBChannel(v)
    if !ok { return nil }
    vals[j]=n
   }
   return color.NRGBA{R:vals[0],G:vals[1],B:vals[2],A:uint8(clampUnit(alpha)*255+0.5)}
  }
  if name=="hsl"||name=="hsla" {
   h,ok:=parseHue(fields[0]);if !ok{return nil}
   sat,ok:=parsePercent(fields[1]);if !ok{return nil}
   light,ok:=parsePercent(fields[2]);if !ok{return nil}
   r,g,b:=hslToRGB(h,sat,light)
   return color.NRGBA{R:r,G:g,B:b,A:uint8(clampUnit(alpha)*255+0.5)}
  }
  if name=="lab"||name=="lch"||name=="oklab"||name=="oklch" {
   return parseCSSLabColor(name,fields,alpha)
  }
  if name=="hwb" {
   h,ok:=parseHue(fields[0]);if !ok{return nil}
   whiteness,ok:=parsePercent(fields[1]);if !ok{return nil}
   blackness,ok:=parsePercent(fields[2]);if !ok{return nil}
   r,g,b:=hwbToRGB(h,whiteness,blackness)
   return color.NRGBA{R:r,G:g,B:b,A:uint8(clampUnit(alpha)*255+0.5)}
  }
  if name=="color" {
   space:=fields[0]
   if space!="srgb"&&space!="srgb-linear"&&space!="display-p3"&&space!="display-p3-linear"&&space!="a98-rgb"&&space!="rec2020"&&space!="prophoto-rgb"&&space!="xyz"&&space!="xyz-d50"&&space!="xyz-d65" { return nil }
   channels:=[3]float64{}
   for j,raw:=range fields[1:] {
    value,ok:=parseColorComponent(raw);if !ok{return nil}
    switch space {
    case "display-p3": value=decodeSRGB(value)
    case "a98-rgb": value=decodeA98RGB(value)
    case "rec2020": value=decodeRec2020(value)
    case "prophoto-rgb": value=decodeProPhotoRGB(value)
    }
    channels[j]=value
   }
   switch space {
   case "display-p3","display-p3-linear": channels=displayP3ToSRGB(channels)
   case "a98-rgb": channels=a98RGBToSRGB(channels)
   case "rec2020": channels=rec2020ToSRGB(channels)
   case "prophoto-rgb": channels=proPhotoRGBToSRGB(channels)
   case "xyz-d50": channels=xyzD50ToSRGB(channels)
   case "xyz","xyz-d65": channels=xyzD65ToSRGB(channels)
   case "srgb-linear":
    for j,value:=range channels { channels[j]=encodeSRGB(value) }
   }
   channels=mapSRGBGamutOKLCH(channels)
   return color.NRGBA{R:uint8(channels[0]*255+0.5),G:uint8(channels[1]*255+0.5),B:uint8(channels[2]*255+0.5),A:uint8(clampUnit(alpha)*255+0.5)}
  }
 }
 return nil
}


var cssNamedColors=map[string]uint32{
 "aliceblue":0xF0F8FF,"antiquewhite":0xFAEBD7,"aquamarine":0x7FFFD4,"azure":0xF0FFFF,
 "beige":0xF5F5DC,"bisque":0xFFE4C4,"blanchedalmond":0xFFEBCD,"blueviolet":0x8A2BE2,
 "burlywood":0xDEB887,"brown":0xA52A2A,"cadetblue":0x5F9EA0,"chartreuse":0x7FFF00,"chocolate":0xD2691E,
 "coral":0xFF7F50,"cornflowerblue":0x6495ED,"cornsilk":0xFFF8DC,"crimson":0xDC143C,
 "darkblue":0x00008B,"darkcyan":0x008B8B,"darkgoldenrod":0xB8860B,"darkgray":0xA9A9A9,
 "darkgreen":0x006400,"darkgrey":0xA9A9A9,"darkkhaki":0xBDB76B,"darkmagenta":0x8B008B,
 "darkolivegreen":0x556B2F,"darkorange":0xFF8C00,"darkorchid":0x9932CC,"darkred":0x8B0000,
 "darksalmon":0xE9967A,"darkseagreen":0x8FBC8F,"darkslateblue":0x483D8B,"darkslategray":0x2F4F4F,
 "darkslategrey":0x2F4F4F,"darkturquoise":0x00CED1,"darkviolet":0x9400D3,"deeppink":0xFF1493,
 "deepskyblue":0x00BFFF,"dimgray":0x696969,"dimgrey":0x696969,"dodgerblue":0x1E90FF,
 "firebrick":0xB22222,"floralwhite":0xFFFAF0,"forestgreen":0x228B22,"gainsboro":0xDCDCDC,
 "ghostwhite":0xF8F8FF,"gold":0xFFD700,"goldenrod":0xDAA520,"greenyellow":0xADFF2F,
 "honeydew":0xF0FFF0,"hotpink":0xFF69B4,"indianred":0xCD5C5C,"indigo":0x4B0082,
 "ivory":0xFFFFF0,"khaki":0xF0E68C,"lavender":0xE6E6FA,"lavenderblush":0xFFF0F5,
 "lawngreen":0x7CFC00,"lemonchiffon":0xFFFACD,"lightblue":0xADD8E6,"lightcoral":0xF08080,
 "lightcyan":0xE0FFFF,"lightgoldenrodyellow":0xFAFAD2,"lightgray":0xD3D3D3,"lightgreen":0x90EE90,
 "lightgrey":0xD3D3D3,"lightpink":0xFFB6C1,"lightsalmon":0xFFA07A,"lightseagreen":0x20B2AA,
 "lightskyblue":0x87CEFA,"lightslategray":0x778899,"lightslategrey":0x778899,"lightsteelblue":0xB0C4DE,
 "lightyellow":0xFFFFE0,"limegreen":0x32CD32,"linen":0xFAF0E6,"mediumaquamarine":0x66CDAA,
 "mediumblue":0x0000CD,"mediumorchid":0xBA55D3,"mediumpurple":0x9370DB,"mediumseagreen":0x3CB371,
 "mediumslateblue":0x7B68EE,"mediumspringgreen":0x00FA9A,"mediumturquoise":0x48D1CC,"mediumvioletred":0xC71585,
 "midnightblue":0x191970,"mintcream":0xF5FFFA,"mistyrose":0xFFE4E1,"moccasin":0xFFE4B5,
 "navajowhite":0xFFDEAD,"oldlace":0xFDF5E6,"olivedrab":0x6B8E23,"orangered":0xFF4500,
 "orchid":0xDA70D6,"palegoldenrod":0xEEE8AA,"palegreen":0x98FB98,"paleturquoise":0xAFEEEE,
 "palevioletred":0xDB7093,"papayawhip":0xFFEFD5,"peachpuff":0xFFDAB9,"peru":0xCD853F,
 "plum":0xDDA0DD,"powderblue":0xB0E0E6,"rosybrown":0xBC8F8F,"royalblue":0x4169E1,
 "saddlebrown":0x8B4513,"salmon":0xFA8072,"sandybrown":0xF4A460,"seagreen":0x2E8B57,
 "seashell":0xFFF5EE,"sienna":0xA0522D,"skyblue":0x87CEEB,"slateblue":0x6A5ACD,
 "slategray":0x708090,"slategrey":0x708090,"snow":0xFFFAFA,"springgreen":0x00FF7F,
 "steelblue":0x4682B4,"tan":0xD2B48C,"thistle":0xD8BFD8,"tomato":0xFF6347,
 "turquoise":0x40E0D0,"violet":0xEE82EE,"wheat":0xF5DEB3,"whitesmoke":0xF5F5F5,
 "yellowgreen":0x9ACD32,
}

func clampUnit(v float64) float64 { if v<0{return 0};if v>1{return 1};return v }
func decodeSRGB(value float64) float64 {
 if value<=0.04045 { return value/12.92 }
 return math.Pow((value+0.055)/1.055,2.4)
}

func encodeSRGB(value float64) float64 {
 if value<=0.0031308 { return value*12.92 }
 return 1.055*math.Pow(value,1.0/2.4)-0.055
}

// displayP3ToSRGB converts linear Display-P3 channels through XYZ D65.
// decodeA98RGB converts an encoded Adobe RGB (1998) channel to linear light.
// decodeRec2020 converts an encoded Rec.2020 channel to linear light.
func decodeRec2020(value float64) float64 {
 const alpha=1.09929682680944
 const beta=0.018053968510807
 if value < 4.5*beta { return value/4.5 }
 return math.Copysign(math.Pow((math.Abs(value)+alpha-1)/alpha,1.0/0.45),value)
}

// rec2020ToSRGB converts linear Rec.2020 through XYZ D65 to sRGB.
func rec2020ToSRGB(rec [3]float64) [3]float64 {
 r,g,b:=rec[0],rec[1],rec[2]
 x:=0.6369580483012914*r+0.14461690358620832*g+0.1688809751641721*b
 y:=0.2627002120112671*r+0.6779980715188708*g+0.05930171646986196*b
 z:=0.028072693049087428*g+1.060985057710791*b
 return [3]float64{
  encodeSRGB(3.2409699419045226*x-1.537383177570094*y-0.498610760293*z),
  encodeSRGB(-0.9692436362808796*x+1.8759675015077202*y+0.04155505740717559*z),
  encodeSRGB(0.05563007969699366*x-0.20397695888897652*y+1.0569715142428786*z),
 }
}

// decodeProPhotoRGB applies the CSS Color 4 ProPhoto RGB (ROMM RGB)
// transfer function. Its linear toe is 1/16 and its encoding exponent is 1.8.
func decodeProPhotoRGB(value float64) float64 {
 if math.Abs(value) <= 1.0/32.0 { return value/16.0 }
 return math.Copysign(math.Pow(math.Abs(value),1.8),value)
}

// xyzD65ToSRGB converts CIE XYZ with a D65 white point into encoded sRGB.
func xyzD65ToSRGB(xyz [3]float64) [3]float64 {
 x,y,z:=xyz[0],xyz[1],xyz[2]
 return [3]float64{
  encodeSRGB(3.2409699419045226*x-1.537383177570094*y-0.498610760293*z),
  encodeSRGB(-0.9692436362808796*x+1.8759675015077202*y+0.04155505740717559*z),
  encodeSRGB(0.05563007969699366*x-0.20397695888897652*y+1.0569715142428786*z),
 }
}

// xyzD50ToSRGB adapts CIE XYZ from D50 to D65 using the Bradford-adapted
// matrix, then converts the result to encoded sRGB.
func xyzD50ToSRGB(xyz [3]float64) [3]float64 {
 x,y,z:=xyz[0],xyz[1],xyz[2]
 d65:=[3]float64{
  0.9555766*x-0.0230393*y+0.0631636*z,
  -0.0282895*x+1.0099416*y+0.0210077*z,
  0.0122982*x-0.0204830*y+1.3299098*z,
 }
 return xyzD65ToSRGB(d65)
}

// proPhotoRGBToSRGB converts linear ProPhoto RGB through its D50 XYZ
// connection space, adapts to D65, and encodes the resulting sRGB channels.
func proPhotoRGBToSRGB(rgb [3]float64) [3]float64 {
 r,g,b:=rgb[0],rgb[1],rgb[2]
 xyz:=[3]float64{
  0.7977666449*r+0.1351812974*g+0.0313477341*b,
  0.2880748288*r+0.7118352342*g+0.0000899368*b,
  0.8251046025*b,
 }
 return xyzD50ToSRGB(xyz)
}

func decodeA98RGB(value float64) float64 {
 return math.Copysign(math.Pow(math.Abs(value),563.0/256.0),value)
}

// a98RGBToSRGB converts linear Adobe RGB (1998) through XYZ D65 to sRGB.
func a98RGBToSRGB(a98 [3]float64) [3]float64 {
 r,g,b:=a98[0],a98[1],a98[2]
 x:=0.5766690429101305*r+0.1855582379065463*g+0.1882286462349947*b
 y:=0.29734497525053605*r+0.6273635662554661*g+0.0752914584939979*b
 z:=0.02703136138641234*r+0.07068885253582723*g+0.9913375368376388*b
 return [3]float64{
  encodeSRGB(3.2409699419045226*x-1.537383177570094*y-0.498610760293*z),
  encodeSRGB(-0.9692436362808796*x+1.8759675015077202*y+0.04155505740717559*z),
  encodeSRGB(0.05563007969699366*x-0.20397695888897652*y+1.0569715142428786*z),
 }
}

func displayP3ToSRGB(p3 [3]float64) [3]float64 {
 r,g,b:=p3[0],p3[1],p3[2]
 x:=0.4865709486482162*r+0.26566769316909306*g+0.1982172852343625*b
 y:=0.2289745640697488*r+0.6917385218365064*g+0.079286914093745*b
 z:=0.04511338185890264*g+1.043944368900976*b
 return [3]float64{
  encodeSRGB(3.2409699419045226*x-1.537383177570094*y-0.498610760293*z),
  encodeSRGB(-0.9692436362808796*x+1.8759675015077202*y+0.04155505740717559*z),
  encodeSRGB(0.05563007969699366*x-0.20397695888897652*y+1.0569715142428786*z),
 }
}

func parseColorComponent(raw string) (float64,bool) {
 // Missing CSS color components are represented as zero by this renderer's
 // current concrete-color model; missing-component metadata is not retained.
 if strings.EqualFold(raw,"none") { return 0,true }
 if strings.HasSuffix(raw,"%") {
  value,err:=strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(raw,"%")),64)
  if err!=nil||math.IsNaN(value)||math.IsInf(value,0){return 0,false}
  return value/100,true
 }
 value,err:=strconv.ParseFloat(raw,64)
 if err!=nil||math.IsNaN(value)||math.IsInf(value,0){return 0,false}
 return value,true
}

func parseCSSAlpha(s string)(float64,bool) { if strings.EqualFold(s,"none") { return 0,true }; if strings.HasSuffix(s,"%") {v,e:=strconv.ParseFloat(strings.TrimSuffix(s,"%"),64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,false};return clampUnit(v/100),true};v,e:=strconv.ParseFloat(s,64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,false};return clampUnit(v),true }
func parseRGBChannel(s string)(uint8,bool) { if strings.EqualFold(s,"none") { return 0,true }; if strings.HasSuffix(s,"%") {v,e:=strconv.ParseFloat(strings.TrimSuffix(s,"%"),64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,false};v=clampUnit(v/100)*255;return uint8(v+0.5),true};v,e:=strconv.ParseFloat(s,64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,false};if v<0{v=0};if v>255{v=255};return uint8(v+0.5),true }
func parsePercent(s string)(float64,bool) { if strings.EqualFold(s,"none") { return 0,true }; if !strings.HasSuffix(s,"%") {return 0,false};v,e:=strconv.ParseFloat(strings.TrimSuffix(s,"%"),64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,false};return clampUnit(v/100),true }
func parseHue(s string)(float64,bool) { if strings.EqualFold(s,"none") { return 0,true }; unit:="deg";if strings.HasSuffix(s,"turn"){unit="turn";s=strings.TrimSuffix(s,"turn")}else if strings.HasSuffix(s,"rad"){unit="rad";s=strings.TrimSuffix(s,"rad")}else if strings.HasSuffix(s,"grad"){unit="grad";s=strings.TrimSuffix(s,"grad")}else{s=strings.TrimSuffix(s,"deg")};v,e:=strconv.ParseFloat(s,64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,false};switch unit{case "turn":v*=360;case "rad":v*=180/math.Pi;case "grad":v*=0.9};v=math.Mod(v,360);if v<0{v+=360};return v/360,true }
func hwbToRGB(h, whiteness, blackness float64) (uint8,uint8,uint8) {
	if whiteness+blackness >= 1 {
		gray := whiteness / (whiteness + blackness)
		v := uint8(clampUnit(gray)*255 + 0.5)
		return v,v,v
	}
	r,g,b := hslToRGB(h,1,0.5)
	factor := 1-whiteness-blackness
	mix := func(channel uint8) uint8 {
		v := float64(channel)/255*factor + whiteness
		return uint8(clampUnit(v)*255 + 0.5)
	}
	return mix(r),mix(g),mix(b)
}

func hslToRGB(h,s,l float64)(uint8,uint8,uint8) {
 var r,g,b float64
 if s==0 {r=l;g=l;b=l} else {
  q:=l*(1+s);if l>=0.5{q=l+s-l*s};p:=2*l-q
  hue:=func(t float64)float64{if t<0{t++};if t>1{t--};if t<1.0/6{return p+(q-p)*6*t};if t<0.5{return q};if t<2.0/3{return p+(q-p)*(2.0/3-t)*6};return p}
  r=hue(h+1.0/3);g=hue(h);b=hue(h-1.0/3)
 }
 return uint8(clampUnit(r)*255+0.5),uint8(clampUnit(g)*255+0.5),uint8(clampUnit(b)*255+0.5)
}
func hex(b byte) byte { n,e:=strconv.ParseUint(string(b),16,8); if e!=nil{return 0}; return byte(n) }

// stripCSSComments removes CSS comments without changing quoted strings.
// A separating space prevents tokens on either side of a comment from joining.
func stripCSSComments(raw string) string {
	var out strings.Builder
	out.Grow(len(raw))
	var quote byte
	escaped := false
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if quote != 0 {
			out.WriteByte(ch)
			if escaped {
				escaped = false
				if ch == '\r' && i+1 < len(raw) && raw[i+1] == '\n' {
					i++
					out.WriteByte(raw[i])
				}
			} else if ch == '\\' {
				escaped = true
			} else if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				// An unescaped newline ends a CSS string token.
				quote = 0
			}
			continue
		}
		if ch == '\\' {
			out.WriteByte(ch)
			if i+1 < len(raw) {
				i++
				out.WriteByte(raw[i])
			}
			continue
		}
		if ch == '\'' || ch == '"' {
			quote = ch
			out.WriteByte(ch)
			continue
		}
		if ch == '/' && i+1 < len(raw) && raw[i+1] == '*' {
			i += 2
			for i < len(raw) && !(raw[i-1] == '*' && raw[i] == '/') {
				i++
			}
			out.WriteByte(' ')
			continue
		}
		out.WriteByte(ch)
	}
	return out.String()
}
// splitCSSDeclarations separates declarations only at top-level semicolons.
func splitCSSDeclarations(raw string) []string {
	var declarations []string
	start := 0
	var stack []byte
	var overflowDepth int
	invalid := false
	var quote byte
	escaped := false
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if quote == 0 && ch == '\\' {
			i++
			continue
		}
		if quote != 0 {
			if escaped {
				escaped = false
				if ch == '\r' && i+1 < len(raw) && raw[i+1] == '\n' {
					i++
				}
			} else if ch == '\\' {
				escaped = true
			} else if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				// A raw newline makes the current string invalid. Recover at
				// the next top-level declaration separator.
				quote = 0
				invalid = true
			}
			continue
		}
		switch ch {
		case '\'', '"':
			quote = ch
		case '(', '[':
			if overflowDepth > 0 {
				overflowDepth++
			} else if len(stack) >= maxCSSNestingDepth {
				overflowDepth = 1
				invalid = true
			} else {
				stack = append(stack, ch)
			}
		case ')', ']':
			if overflowDepth > 0 {
				overflowDepth--
			} else if len(stack) > 0 {
				open := stack[len(stack)-1]
				if (open == '(' && ch == ')') || (open == '[' && ch == ']') {
					stack = stack[:len(stack)-1]
				} else {
					stack = nil
					invalid = true
				}
			} else {
				invalid = true
			}
		case ';':
			if len(stack) == 0 && overflowDepth == 0 {
				if invalid {
					declarations = append(declarations, "")
				} else {
					declarations = append(declarations, raw[start:i])
				}
				start = i + 1
				invalid = false
			}
		}
	}
	if invalid {
		return append(declarations, "")
	}
	return append(declarations, raw[start:])
}
// splitCSSPropertyValue finds the first top-level colon and rejects unbalanced
// strings or delimiters instead of accepting a partial declaration.
func splitCSSPropertyValue(declaration string) (string, string, bool) {
	var stack []byte
	var quote byte
	escaped := false
	colon := -1
	for i := 0; i < len(declaration); i++ {
		ch := declaration[i]
		if quote == 0 && ch == '\\' {
			i++
			continue
		}
		if quote != 0 {
			if escaped {
				escaped = false
				if ch == '\r' && i+1 < len(declaration) && declaration[i+1] == '\n' {
					i++
				}
			} else if ch == '\\' {
				escaped = true
			} else if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				return "", "", false
			}
			continue
		}
		switch ch {
		case '\'', '"':
			quote = ch
		case '(', '[':
			if len(stack) >= maxCSSNestingDepth {
				return "", "", false
			}
			stack = append(stack, ch)
		case ')', ']':
			if len(stack) == 0 {
				return "", "", false
			}
			open := stack[len(stack)-1]
			if !((open == '(' && ch == ')') || (open == '[' && ch == ']')) {
				return "", "", false
			}
			stack = stack[:len(stack)-1]
		case ':':
			if len(stack) == 0 && colon < 0 {
				colon = i
			}
		}
	}
	if quote != 0 || escaped || len(stack) != 0 || colon < 0 {
		return "", "", false
	}
	return declaration[:colon], declaration[colon+1:], true
}
// stripCSSImportantDeclaration removes a trailing top-level !important flag.
// Text inside strings and nested functions is never treated as priority syntax.
func stripCSSImportantDeclaration(raw string) (string, bool) {
	value := strings.TrimSpace(raw)
	end := len(value)
	for end > 0 && isCSSSpace(value[end-1]) { end-- }

	// The priority flag is a CSS identifier token, so escapes such as
	// !impor\74 ant must be decoded before comparing it with "important".
	bang := strings.LastIndex(value[:end], "!")
	if bang < 0 { return value, false }
	backslashes := 0
	for i := bang - 1; i >= 0 && value[i] == '\\'; i-- { backslashes++ }
	if backslashes%2 == 1 { return value, false }

	wordStart := bang + 1
	for wordStart < end && isCSSSpace(value[wordStart]) { wordStart++ }
	decoded, valid := decodeCSSPropertyName(value[wordStart:end])
	if !valid || lowerASCII(decoded) != "important" { return value, false }

	var stack []byte
	var quote byte
	escaped := false
	for i := 0; i < bang; i++ {
		ch := value[i]
		if quote == 0 && ch == '\\' { i++; continue }
		if quote != 0 {
			if escaped {
				escaped = false
				if ch == '\r' && i+1 < bang && value[i+1] == '\n' { i++ }
			} else if ch == '\\' { escaped = true
			} else if ch == quote { quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' { return value, false }
			continue
		}
		switch ch {
		case '\'', '"': quote = ch
		case '(', '[':
			if len(stack) >= maxCSSNestingDepth { return value, false }
			stack = append(stack, ch)
		case ')', ']':
			if len(stack) == 0 { return value, false }
			open := stack[len(stack)-1]
			if !((open == '(' && ch == ')') || (open == '[' && ch == ']')) { return value, false }
			stack = stack[:len(stack)-1]
		}
	}
	if quote != 0 || escaped || len(stack) != 0 { return value, false }
	return strings.TrimSpace(value[:bang]), true
}
func isCSSSpace(ch byte) bool {
	return ch == ' ' || ch == 9 || ch == 10 || ch == 12 || ch == 13
}

func isCSSIdentByte(ch byte) bool {
	return ch == '-' || ch == '_' || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9' || ch >= 0x80
}

// decodeCSSPropertyName decodes CSS escapes in a property identifier.
// It intentionally handles identifier tokens only, not the full CSS tokenizer.
func decodeCSSPropertyName(raw string) (string, bool) {
	if !utf8.ValidString(raw) {
		return "", false
	}
	raw = strings.TrimSpace(raw)
	if raw == "" || !cssIdentifierStartsValid(raw) { return "", false }
	var out strings.Builder
	first := true
	for i := 0; i < len(raw); {
		ch := raw[i]
		if ch == '\\' {
			i++
			if i >= len(raw) || raw[i] == '\\n' || raw[i] == '\\r' || raw[i] == '\\f' {
				return "", false
			}
			start := i
			value := uint64(0)
			digits := 0
			for i < len(raw) && digits < 6 {
				d := raw[i]
				var n byte
				switch {
				case d >= '0' && d <= '9': n = d - '0'
				case d >= 'a' && d <= 'f': n = d - 'a' + 10
				case d >= 'A' && d <= 'F': n = d - 'A' + 10
				default: break
				}
				if !((d >= '0' && d <= '9') || (d >= 'a' && d <= 'f') || (d >= 'A' && d <= 'F')) { break }
				value = value*16 + uint64(n)
				digits++
				i++
			}
			if digits > 0 {
				if i < len(raw) && isCSSSpace(raw[i]) {
					if raw[i] == '\r' && i+1 < len(raw) && raw[i+1] == '\n' {
						i += 2 // CSS treats CRLF as one whitespace terminator.
					} else {
						i++
					}
				}
				if value == 0 || value > utf8.MaxRune || value >= 0xD800 && value <= 0xDFFF {
					out.WriteRune(utf8.RuneError)
				} else {
					out.WriteRune(rune(value))
				}
			} else {
				out.WriteByte(raw[start])
				i++
			}
		} else {
			if ch <= 0x20 || ch == 0x7f || ch == ':' || ch == ';' || ch == '(' || ch == ')' || ch == '[' || ch == ']' || ch == '"' || ch == '\\'' {
				return "", false
			}
			if first && !(ch == '-' || ch == '_' || ch >= 0x80 || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z') {
				return "", false
			}
			if !first && !(ch == '-' || ch == '_' || ch >= 0x80 || ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' || ch >= '0' && ch <= '9') {
				return "", false
			}
			out.WriteByte(ch)
			i++
		}
		first = false
	}
	decoded := out.String()
	if decoded == "" { return "", false }
	if strings.HasPrefix(decoded, "--") { return decoded, true }
	return lowerASCII(decoded), true
}

// cssIdentifierStartsValid implements the CSS identifier-start lookahead for
// the first source character, before escape decoding.
func cssIdentifierStartsValid(raw string) bool {
	nameStart := func(ch byte) bool {
		return ch == '_' || ch >= 0x80 ||
			ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z'
	}	validEscape := func(index int) bool {
		return index+1 < len(raw) && raw[index] == '\\' &&
			raw[index+1] != '\n' && raw[index+1] != '\r' && raw[index+1] != '\f'
	}	if raw[0] == '-' {
		if len(raw) < 2 { return false }
		return raw[1] == '-' || nameStart(raw[1]) || validEscape(1)
	}
	return nameStart(raw[0]) || validEscape(0)
}

// lowerASCII applies CSS property-name case folding without changing non-ASCII
// code points; CSS property names are ASCII-case-insensitive, not Unicode-folded.
func lowerASCII(value string) string {
	bytes := []byte(value)
	for i, ch := range bytes {
		if ch >= 'A' && ch <= 'Z' {
			bytes[i] = ch + ('a' - 'A')
		}
	}
	return string(bytes)
}

// validCSSDDeclaration checks the authored CSS Geometry Properties grammar.
// var() is deferred until computed-value time, after custom-property substitution.
func validCSSDDeclaration(raw string) bool {
 value := strings.TrimSpace(raw)
 switch strings.ToLower(value) {
 case "none", "inherit", "initial", "unset", "revert", "revert-layer":
  return true
 }
 lower := strings.ToLower(value)
 if !strings.HasPrefix(lower, "path(") || len(value) < 6 || value[len(value)-1] != ')' { return false }
 body := strings.TrimSpace(value[5:len(value)-1])
 if strings.Contains(strings.ToLower(body), "var(") { return true }
 if len(body) < 2 { return false }
 quote := body[0]
 if (quote != '"' && quote != '\'') || body[len(body)-1] != quote { return false }
 _, ok := decodeCSSString(body[1:len(body)-1])
 return ok
}

func hasCSSDProperty(n *svgNode) bool {
 if n == nil { return false }
 if _, ok := cssDeclarations(n.attrs["style"])["d"]; ok { return true }
 _, ok, _, _, _, _, _, _ := stylesheetProperty(n, "d")
 return ok
}

// cssDeclarations resolves duplicate inline declarations using CSS's
// important priority first and source order second.
func cssDeclarations(raw string) map[string]string {
	raw = stripCSSComments(raw)
	values := make(map[string]string)
	important := make(map[string]bool)
	for _, decl := range splitCSSDeclarations(raw) {
		property, rawValue, ok := splitCSSPropertyValue(decl)
		if !ok { continue }
		key, validProperty := decodeCSSPropertyName(property)
		if !validProperty { continue }
		value, isImportant := stripCSSImportantDeclaration(rawValue)
		if key == "d" && !validCSSDDeclaration(value) { continue }
		if important[key] && !isImportant { continue }
		values[key] = value
		important[key] = isImportant
	}
	return values
}

func hasStyleProperty(style,key string) bool {
	_, ok := cssDeclarations(style)[strings.ToLower(key)]
	return ok
}

type cssStyleRule struct { selector string; declarations map[string]string; important map[string]bool; declarationOrder map[string]int; namespaces map[string]string; ids, classes, types, order int; layer string; layerOrder int }
func consumeCSSIdentifierEscape(s string, i int) (int, bool) {
	if i>=len(s)||s[i]!='\\'||i+1>=len(s){return i,false}
	j:=i+1
	if s[j]=='\n'||s[j]=='\r'||s[j]=='\f'{return i,false}
	isHex:=func(c byte)bool{return c>='0'&&c<='9'||c>='a'&&c<='f'||c>='A'&&c<='F'}
	if isHex(s[j]){
		count:=0
		for j<len(s)&&count<6&&isHex(s[j]){j++;count++}
		if j<len(s)&&(s[j]==' '||s[j]=='\t'||s[j]=='\n'||s[j]=='\r'||s[j]=='\f'){
			if s[j]=='\r'&&j+1<len(s)&&s[j+1]=='\n'{j+=2}else{j++}
		}
		return j,true
	}
	_,size:=utf8.DecodeRuneInString(s[j:]);if size==0{return i,false}
	return j+size,true
}
func cssIdentifierEnd(s string, i int) (int, bool) {
	start:=i
	for i<len(s){
		if cssNameByte(s[i]){i++;continue}
		if s[i]=='\\'{next,ok:=consumeCSSIdentifierEscape(s,i);if !ok{return i,false};i=next;continue}
		break
	}
	return i,i>start
}
func decodeCSSIdentifier(raw string) (string,bool) {
	var out strings.Builder
	for i:=0;i<len(raw);{
		if raw[i]!='\\'{r,size:=utf8.DecodeRuneInString(raw[i:]);if r==utf8.RuneError&&size==1{return "",false};out.WriteRune(r);i+=size;continue}
		next,ok:=consumeCSSIdentifierEscape(raw,i);if !ok{return "",false}
		j:=i+1
		isHex:=func(c byte)bool{return c>='0'&&c<='9'||c>='a'&&c<='f'||c>='A'&&c<='F'}
		if j<len(raw)&&isHex(raw[j]){
			end:=j;for end<next&&isHex(raw[end]){end++}
			v,_:=strconv.ParseInt(raw[j:end],16,32);r:=rune(v)
			if r==0||r>utf8.MaxRune||r>=0xD800&&r<=0xDFFF{r=utf8.RuneError}
			out.WriteRune(r)
		}else{r,_:=utf8.DecodeRuneInString(raw[i+1:next]);out.WriteRune(r)}
		i=next
	}
	return out.String(),true
}
func cssNameByte(c byte) bool { return c=='-'||c=='_'||c>='0'&&c<='9'||c>='a'&&c<='z'||c>='A'&&c<='Z'||c>=0x80 }
type cssSelectorPart struct { compound string; combinator byte }
func parseCSSSelector(s string)([]cssSelectorPart,bool){
	var parts []cssSelectorPart
	var b strings.Builder
	quote:=byte(0);bracket,paren:=0,0
	flush:=func(comb byte){v:=strings.TrimSpace(b.String());b.Reset();if v!=""{parts=append(parts,cssSelectorPart{v,comb})}}
	for i:=0;i<len(s);i++{
		c:=s[i]
		if quote!=0{if c=='\\'{next,ok:=consumeCSSStringEscape(s,i);if !ok{return nil,false};b.WriteString(s[i:next]);i=next-1;continue};b.WriteByte(c);if c==quote{quote=0};continue}
		if c=='\\'{next,ok:=consumeCSSIdentifierEscape(s,i);if !ok{return nil,false};b.WriteString(s[i:next]);i=next-1;continue}
		if bracket>0&&(c=='"'||c=='\''){quote=c;b.WriteByte(c);continue}
		if c=='['{bracket++}
		if c==']'{bracket--;if bracket<0{return nil,false}}
		if bracket==0&&c=='('{paren++}
		if bracket==0&&c==')'{paren--;if paren<0{return nil,false}}
		if bracket==0&&paren==0&&(c=='>'||c=='+'||c=='~'||c==' '||c=='\t'||c=='\n'||c=='\r'||c=='\f'){
			if b.Len()>0{flush(' ')}
			if c=='>'||c=='+'||c=='~'{
				if len(parts)==0||parts[len(parts)-1].combinator!=' '{return nil,false}
				parts[len(parts)-1].combinator=c
			}
			continue
		}
		b.WriteByte(c)
	}
	if quote!=0||bracket!=0||paren!=0{return nil,false}
	flush(0)
	if len(parts)==0||parts[len(parts)-1].combinator!=0{return nil,false}
	return parts,true
}
func matchCSSAttribute(n *svgNode, selector string) bool {
	if n == nil { return false }
	name, op, want, flag, ok := parseCSSAttributeFlags(selector)
	if !ok { return false }
	matchesValue := func(got string) bool {
		if flag == "i" { got, want = lowerASCII(got), lowerASCII(want) }
		switch op {
		case "": return true
		case "=": return got == want
		case "~=":
			if want == "" { return false }
			for _, word := range strings.Fields(got) { if word == want { return true } }
			return false
		case "|=": return got == want || want != "" && strings.HasPrefix(got, want+"-")
		case "^=": return want != "" && strings.HasPrefix(got, want)
		case "$=": return want != "" && strings.HasSuffix(got, want)
		case "*=": return want != "" && strings.Contains(got, want)
		default: return false
		}
	}
	if name == "{*}*" {
		for _, value := range n.attrs {
			if matchesValue(value) { return true }
		}
		return false
	}
	if name == "*" {
		for key, value := range n.attrs {
			if !strings.HasPrefix(key, "{") && matchesValue(value) { return true }
		}
		return false
	}
	if strings.HasSuffix(name, "}*") {
		namespace := strings.TrimSuffix(name, "*")
		for key, value := range n.attrs {
			if strings.HasPrefix(key, namespace) && matchesValue(value) { return true }
		}
		return false
	}
	if strings.HasPrefix(name, "{*}") {
		local := strings.TrimPrefix(name, "{*}")
		for key, value := range n.attrs {
			if key == local || strings.HasSuffix(key, "}"+local) {
				if matchesValue(value) { return true }
			}
		}
		return false
	}
	got, present := n.attrs[name]
	return present && matchesValue(got)
}
func consumeCSSStringEscape(s string,i int)(int,bool){
	if i+1>=len(s)||s[i]!='\\'{return i,false}
	switch s[i+1]{
	case '\n':return i+2,true
	case '\r':if i+2<len(s)&&s[i+2]=='\n'{return i+3,true};return i+2,true
	case '\f':return i+2,true
	default:return consumeCSSIdentifierEscape(s,i)
	}
}
func decodeCSSString(raw string) (string,bool) {
	var out strings.Builder
	for i:=0;i<len(raw);{
		if raw[i]!='\\'{r,size:=utf8.DecodeRuneInString(raw[i:]);if r==utf8.RuneError&&size==1{return "",false};out.WriteRune(r);i+=size;continue}
		if i+1>=len(raw){return "",false}
		if raw[i+1]=='\n'{i+=2;continue}
		if raw[i+1]=='\r'{i+=2;if i<len(raw)&&raw[i]=='\n'{i++};continue}
		if raw[i+1]=='\f'{i+=2;continue}
		next,ok:=consumeCSSIdentifierEscape(raw,i);if !ok{return "",false}
		j:=i+1;isHex:=func(c byte)bool{return c>='0'&&c<='9'||c>='a'&&c<='f'||c>='A'&&c<='F'}
		if isHex(raw[j]){
			hexEnd:=j;for hexEnd<next&&isHex(raw[hexEnd]){hexEnd++}
			v,_:=strconv.ParseInt(raw[j:hexEnd],16,32);r:=rune(v)
			if r==0||r>utf8.MaxRune||r>=0xD800&&r<=0xDFFF{r=utf8.RuneError}
			out.WriteRune(r)
		}else{r,_:=utf8.DecodeRuneInString(raw[i+1:next]);out.WriteRune(r)}
		i=next
	}
	return out.String(),true
}
func decodeCSSIdentifierToken(raw string)(string,bool){
	raw=strings.TrimSpace(raw)
	end,ok:=cssIdentifierEnd(raw,0)
	if !ok||end!=len(raw){return "",false}
	return decodeCSSIdentifier(raw)
}
func cssAttributeSelectorEnd(s string,start int)(int,bool){
	if start>=len(s)||s[start]!='['{return start,false}
	quote:=byte(0)
	for i:=start+1;i<len(s);i++{
		c:=s[i]
		if quote!=0{if c=='\\'{next,ok:=consumeCSSStringEscape(s,i);if !ok{return i,false};i=next-1;continue};if c==quote{quote=0};continue}
		if c=='\\'{next,ok:=consumeCSSIdentifierEscape(s,i);if !ok{return i,false};i=next-1;continue}
		if c=='"'||c=='\''{quote=c;continue}
		if c==']'{return i+1,true}
	}
	return len(s),false
}
func decodeCSSNamespaceName(raw string) (string, bool) {
	if !strings.HasPrefix(raw, "{") { return decodeCSSIdentifierToken(raw) }
	end := strings.IndexByte(raw, '}')
	if end < 0 || end == len(raw)-1 { return "", false }
	localRaw := raw[end+1:]
	local := localRaw
	if localRaw != "*" { var valid bool; local, valid = decodeCSSIdentifierToken(localRaw); if !valid { return "", false } }
	if end == 1 { return local, true }
	return raw[:end+1] + local, true
}

func parseCSSAttributeFlags(s string)(name,op,value,flag string,ok bool){
	s=strings.TrimSpace(s)
	if !strings.HasPrefix(s,"[")||!strings.HasSuffix(s,"]"){return "","","","",false}
	inner:=strings.TrimSpace(s[1:len(s)-1])
	quote:=byte(0);operator:=-1;operatorText:=""
	for i:=0;i<len(inner);i++{
		ch:=inner[i]
		if quote!=0{if ch=='\\'{next,valid:=consumeCSSStringEscape(inner,i);if !valid{return "","","","",false};i=next-1;continue};if ch==quote{quote=0};continue}
		if ch=='\\'{next,valid:=consumeCSSIdentifierEscape(inner,i);if !valid{return "","","","",false};i=next-1;continue}
		if ch=='"'||ch=='\''{quote=ch;continue}
		for _,candidate:=range []string{"~=","|=","^=","$=","*=","="}{if strings.HasPrefix(inner[i:],candidate){operator=i;operatorText=candidate;break}}
		if operator>=0{break}
	}
	if quote!=0{return "","","","",false}
	if operator<0{
		raw:=strings.TrimSpace(inner)
		if raw==""{return "","","","",false}
		name,ok=decodeCSSNamespaceName(raw)
		return name,"","","",ok
	}
	rawName:=strings.TrimSpace(inner[:operator])
	name,ok=decodeCSSNamespaceName(rawName);if !ok||name==""{return "","","","",false}
	rest:=strings.TrimSpace(inner[operator+len(operatorText):])
	if rest==""{return "","","","",false}
	if rest[0]=='"'||rest[0]=='\''{
		q:=rest[0];end:=-1
		for i:=1;i<len(rest);i++{
			if rest[i]=='\\'{next,valid:=consumeCSSStringEscape(rest,i);if !valid{return "","","","",false};i=next-1;continue}
			if rest[i]==q{end=i;break}
		}
		if end<0{return "","","","",false}
		value,ok=decodeCSSString(rest[1:end]);if !ok{return "","","","",false}
		tail:=strings.Fields(rest[end+1:])
		if len(tail)>1{return "","","","",false}
		if len(tail)==1{flag=tail[0]}
	}else{
		fields:=strings.Fields(rest)
		if len(fields)==0||len(fields)>2{return "","","","",false}
		value,ok=decodeCSSIdentifierToken(fields[0]);if !ok{return "","","","",false}
		if len(fields)==2{flag=fields[1]}
	}
	flag=lowerASCII(flag)
	if flag!=""&&flag!="i"&&flag!="s"{return "","","","",false}
	if value=="" && operatorText=="" { return "","","","",false }
	return name,operatorText,value,flag,true
}
func parseCSSAttribute(s string)(name,op,value string,ok bool){
	name,op,value,_,ok=parseCSSAttributeFlags(s)
	return
}
func cssNthMatches(position, a, b int) bool {
	if position < 1 { return false }
	if a == 0 { return position == b }
	delta := position-b
	if delta%a != 0 { return false }
	return delta/a >= 0
}
func parseCSSNthExpression(raw string) (int,int,bool) {
	raw = strings.TrimSpace(raw)
	var compact strings.Builder
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if ch == ' ' || ch == '\t' || ch == '\r' || ch == '\n' || ch == '\f' {
			previousSign := i > 0 && (raw[i-1] == '+' || raw[i-1] == '-')
			next := i+1
			for next < len(raw) && (raw[next] == ' ' || raw[next] == '\t' || raw[next] == '\r' || raw[next] == '\n' || raw[next] == '\f') { next++ }
			nextSign := next < len(raw) && (raw[next] == '+' || raw[next] == '-')
			if !previousSign && !nextSign { return 0,0,false }
			continue
		}
		compact.WriteByte(ch)
	}
	s := lowerASCII(compact.String())
	switch s {
	case "odd": return 2,1,true
	case "even": return 2,0,true
	}
	if s == "" { return 0,0,false }
	if strings.Contains(s, "n") {
		if strings.Count(s, "n") != 1 { return 0,0,false }
		parts := strings.SplitN(s, "n", 2)
		a := 0
		switch parts[0] {
		case "", "+": a = 1
		case "-": a = -1
		default:
			v, err := strconv.Atoi(parts[0]); if err != nil { return 0,0,false }; a = v
		}
		b := 0
		if parts[1] != "" {
			v, err := strconv.Atoi(parts[1]); if err != nil { return 0,0,false }; b = v
		}
		return a,b,true
	}
	b, err := strconv.Atoi(s)
	if err != nil { return 0,0,false }
	return 0,b,true
}
func cssNthPosition(n *svgNode, fromEnd, ofType bool) int {
	if n==nil||n.parent==nil{return 0};position:=0
	for i,sibling:=range n.parent.children {
		if ofType&&sibling.name!=n.name { continue }
		position++
		if sibling==n { if fromEnd { total:=0;for _,candidate:=range n.parent.children{if !ofType||candidate.name==n.name{total++}};return total-position+1 };return position }
		_ = i
	}
	return 0
}
func splitCSSNthOfClause(raw string) (formula, selector string, hasOf bool, ok bool) {
	depth, bracket := 0, 0
	quote := byte(0)
	isSpace := func(ch byte) bool { return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '\f' }
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if quote != 0 {
			if ch == '\\' {
				next, valid := consumeCSSStringEscape(raw, i); if !valid { return "", "", false, false }; i = next-1; continue
			}
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '\\' {
			next, valid := consumeCSSIdentifierEscape(raw, i); if !valid { return "", "", false, false }; i = next-1; continue
		}
		if ch == '"' || ch == '\'' { quote = ch; continue }
		switch ch {
		case '[': bracket++
		case ']': bracket--; if bracket < 0 { return "", "", false, false }
		case '(':
			if bracket == 0 { depth++ }
		case ')':
			if bracket == 0 { depth--; if depth < 0 { return "", "", false, false } }
		}
		if depth == 0 && bracket == 0 && i+2 <= len(raw) && strings.EqualFold(raw[i:i+2], "of") && i > 0 && i+2 < len(raw) {
			if isSpace(raw[i-1]) && isSpace(raw[i+2]) {
				formula = strings.TrimSpace(raw[:i-1])
				selector = strings.TrimSpace(raw[i+3:])
				return formula, selector, true, formula != "" && selector != ""
			}
		}
	}
	if quote != 0 || depth != 0 || bracket != 0 { return "", "", false, false }
	trimmed := strings.TrimSpace(raw)
	return trimmed, "", false, trimmed != ""
}
func cssNthFilteredPosition(n *svgNode, fromEnd bool, selector string) int {
	if n==nil||n.parent==nil{return 0}
	position,total:=0,0
	for _,sibling:=range n.parent.children {
		matched:=false
		for _,candidate:=range splitCSSSelectorList(selector){if matchCSSSelector(sibling,candidate){matched=true;break}}
		if !matched{continue}
		total++
		if sibling==n{position=total}
	}
	if position==0{return 0}
	if fromEnd{return total-position+1}
	return position
}
func cssPseudo(n *svgNode, name, argument string) bool {
	if n == nil { return false }
	switch name {
	case "root": return n.parent == nil
	case "first-child": return cssNthPosition(n,false,false)==1
	case "last-child": return cssNthPosition(n,true,false)==1
	case "only-child": return cssNthPosition(n,false,false)==1 && cssNthPosition(n,true,false)==1
	case "nth-child","nth-last-child","nth-of-type","nth-last-of-type":
		formula,filter,hasOf,valid:=splitCSSNthOfClause(argument);if !valid{return false}
		if hasOf&&(name=="nth-of-type"||name=="nth-last-of-type"){return false}
		a,b,ok:=parseCSSNthExpression(formula);if !ok{return false}
		fromEnd:=name=="nth-last-child"||name=="nth-last-of-type"
		ofType:=name=="nth-of-type"||name=="nth-last-of-type"
		position:=cssNthPosition(n,fromEnd,ofType)
		if hasOf{position=cssNthFilteredPosition(n,fromEnd,filter)}
		return cssNthMatches(position,a,b)
	case "first-of-type": return cssNthPosition(n,false,true)==1
	case "last-of-type": return cssNthPosition(n,true,true)==1
	case "empty": return len(n.children)==0 && strings.TrimSpace(n.text)==""
	case "lang": return cssLanguageMatches(n, argument)
	case "dir": return cssDirectionMatches(n, argument)
	default: return false
	}
}
func validCSSDirArgument(argument string) bool {
	value, ok := decodeCSSIdentifierToken(strings.TrimSpace(argument))
	if !ok { return false }
	value = lowerASCII(value)
	return value == "ltr" || value == "rtl"
}

func cssDirectionMatches(n *svgNode, argument string) bool {
	wanted, ok := decodeCSSIdentifierToken(strings.TrimSpace(argument))
	if !ok { return false }
	wanted = lowerASCII(wanted)
	if wanted != "ltr" && wanted != "rtl" { return false }
	for current := n; current != nil; current = current.parent {
		if value, exists := current.attrs["dir"]; exists {
			value = lowerASCII(strings.TrimSpace(value))
			// "auto" requires bidi analysis of descendant text. Do not
			// guess or inherit through it when the direction is unknown.
			return value == wanted
		}
	}
	return false
}

func validCSSLangArgument(argument string) bool {
	items := splitCSSSelectorList(argument)
	if len(items) == 0 { return false }
	for _, raw := range items {
		raw = strings.TrimSpace(raw)
		if raw == "" { return false }
		if raw == "*" { continue }
		if len(raw) >= 2 && (raw[0] == '"' && raw[len(raw)-1] == '"' || raw[0] == '\\'' && raw[len(raw)-1] == '\\'') {
			if _, ok := decodeCSSString(raw[1:len(raw)-1]); !ok { return false }
		} else {
			identifier := strings.TrimSuffix(raw, "-*")
			if _, ok := decodeCSSIdentifierToken(identifier); !ok { return false }
		}
	}
	return true
}

// cssLanguageMatches implements the static language-range matching used by
// :lang(). The nearest explicit xml:lang/lang declaration wins; an empty
// declaration stops inheritance. Matching is ASCII case-insensitive and
// accepts a complete language tag or a hyphen-delimited subtag prefix.
func cssLanguageMatches(n *svgNode, argument string) bool {
	if n == nil { return false }
	var language string
	found := false
	for current := n; current != nil; current = current.parent {
		if value, ok := current.attrs["{http://www.w3.org/XML/1998/namespace}lang"]; ok {
			language, found = strings.TrimSpace(value), true
			break
		}
		if value, ok := current.attrs["lang"]; ok {
			language, found = strings.TrimSpace(value), true
			break
		}
	}
	if !found || language == "" { return false }
	language = lowerASCII(language)
	for _, raw := range splitCSSSelectorList(argument) {
		raw = strings.TrimSpace(raw)
		if raw == "" { continue }
		var languageRange string
		if len(raw) >= 2 && (raw[0] == '"' && raw[len(raw)-1] == '"' || raw[0] == '\\'' && raw[len(raw)-1] == '\\'') {
			decoded, ok := decodeCSSString(raw[1:len(raw)-1])
			if !ok { continue }
			languageRange = decoded
		} else {
			if raw == "*" {
				languageRange = "*"
			} else {
				identifier := strings.TrimSuffix(raw, "-*")
				decoded, ok := decodeCSSIdentifierToken(identifier)
				if !ok { continue }
				languageRange = decoded
				if strings.HasSuffix(raw, "-*") { languageRange += "-*" }
			}
		}
		languageRange = lowerASCII(strings.TrimSpace(languageRange))
		if languageRange == "*" { return true }
		if languageRange == "" { continue }
		if strings.HasSuffix(languageRange, "-*") {
			prefix := strings.TrimSuffix(languageRange, "-*")
			if language == prefix || strings.HasPrefix(language, prefix+"-") { return true }
			continue
		}
		if language == languageRange || strings.HasPrefix(language, languageRange+"-") { return true }
	}
	return false
}

func parseCSSPseudoAt(s string, start int) (name, argument string, next int, ok bool) {
	i:=start+1;begin:=i
	for i<len(s)&&cssNameByte(s[i]){i++}
	if i==begin{return "","",start,false}
	name=s[begin:i]
	if i<len(s)&&s[i]=='(' {
		depth:=1;j:=i+1;quote:=byte(0)
		for ;j<len(s);j++ {
			ch:=s[j]
			if quote!=0 {
				if ch=='\\' { next,valid:=consumeCSSStringEscape(s,j);if !valid{return "","",start,false};j=next-1;continue }
				if ch==quote{quote=0};continue
			}
			if ch=='\\' { next,valid:=consumeCSSIdentifierEscape(s,j);if !valid{return "","",start,false};j=next-1;continue }
			if ch=='"'||ch=='\''{quote=ch;continue}
			if ch=='('{depth++;if depth>maxCSSNestingDepth{return "","",start,false}}
			if ch==')'{depth--;if depth==0{break}}
		}
		if j>=len(s)||depth!=0{return "","",start,false}
		argument=strings.TrimSpace(s[i+1:j]);i=j+1
	}
	switch name {
	case "root","first-child","last-child","only-child","first-of-type","last-of-type","empty":
		if argument!=""{return "","",start,false}
	case "nth-child","nth-last-child","nth-of-type","nth-last-of-type","not","is","where":
		if argument==""{return "","",start,false}
	case "lang":
		if !validCSSLangArgument(argument) { return "","",start,false }
	case "dir":
		if !validCSSDirArgument(argument) { return "","",start,false }
	default: return "","",start,false
	}
	return name,argument,i,true
}
func cssSpecificity(selector string)(ids,classes,types int,ok bool) {
	parts,valid:=parseCSSSelector(strings.TrimSpace(selector));if !valid{return 0,0,0,false}
	for _,part:=range parts { a,b,c,valid:=cssCompoundSpecificity(part.compound);if !valid{return 0,0,0,false};ids+=a;classes+=b;types+=c }
	return ids,classes,types,true
}
func cssMaxSpecificity(selector string)(ids,classes,types int,ok bool) {
	return cssMaxSpecificityMode(selector, true)
}
func cssMaxSpecificityStrict(selector string)(ids,classes,types int,ok bool) {
	return cssMaxSpecificityMode(selector, false)
}
func cssMaxSpecificityMode(selector string, forgiving bool)(ids,classes,types int,ok bool) {
	ok=false
	for _,candidate:=range splitCSSSelectorList(selector) {
		a,b,c,valid:=cssSpecificity(candidate)
		if !valid {
			if !forgiving { return 0,0,0,false }
			continue
		}
		if !ok||a>ids||a==ids&&(b>classes||b==classes&&c>types){ids,classes,types=a,b,c;ok=true}
	}
	return
}
func splitCSSSelectorList(raw string) []string {
	var out []string
	start, depth, bracket := 0, 0, 0
	quote := byte(0)
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if quote != 0 {
			if ch == '\\' {
				next, ok := consumeCSSStringEscape(raw, i)
				if ok { i = next - 1; continue }
			}
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '\\' {
			next, ok := consumeCSSIdentifierEscape(raw, i)
			if ok { i = next - 1; continue }
		}
		if ch == '"' || ch == '\'' { quote = ch; continue }
		if ch == '[' { bracket++ }
		if ch == ']' { bracket-- }
		if bracket == 0 {
			if ch == '(' { depth++ }
			if ch == ')' { depth-- }
			if ch == ',' && depth == 0 {
				out = append(out, strings.TrimSpace(raw[start:i]))
				start = i + 1
			}
		}
	}
	out = append(out, strings.TrimSpace(raw[start:]))
	return out
}
func cssCompoundSpecificity(s string)(ids,classes,types int,ok bool){
	for i:=0;i<len(s);{
		switch s[i] {
		case '#','.' :
			marker:=s[i];i++;st:=i;end,valid:=cssIdentifierEnd(s,i);if !valid{return 0,0,0,false};i=end;if _,valid=decodeCSSIdentifier(s[st:i]);!valid{return 0,0,0,false};if marker=='#'{ids++}else{classes++}
		case '[':
			j,valid:=cssAttributeSelectorEnd(s,i);if !valid{return 0,0,0,false};if _,_,_,valid:=parseCSSAttribute(s[i:j]);!valid{return 0,0,0,false};classes++;i=j
		case ':':
			name,arg,next,valid:=parseCSSPseudoAt(s,i);if !valid{return 0,0,0,false};i=next
			switch name {
			case "where":
				if _,_,_,valid:=cssMaxSpecificity(arg);!valid{return 0,0,0,false}
			case "not":
				a,b,c,valid:=cssMaxSpecificityStrict(arg);if !valid{return 0,0,0,false};ids+=a;classes+=b;types+=c
			case "is":
				a,b,c,valid:=cssMaxSpecificity(arg);if !valid{return 0,0,0,false};ids+=a;classes+=b;types+=c
			case "nth-child","nth-last-child":
				formula,filter,hasOf,valid:=splitCSSNthOfClause(arg);if !valid{return 0,0,0,false};if _,_,valid:=parseCSSNthExpression(formula);!valid{return 0,0,0,false};classes++
				if hasOf{a,b,c,valid:=cssMaxSpecificityStrict(filter);if !valid{return 0,0,0,false};ids+=a;classes+=b;types+=c}
			case "nth-of-type","nth-last-of-type":
				if _,_,hasOf,valid:=splitCSSNthOfClause(arg);!valid||hasOf{return 0,0,0,false};if _,_,valid:=parseCSSNthExpression(arg);!valid{return 0,0,0,false};classes++
			default:classes++
			}
		case '*': i++
		case '{':
			_, end, valid := cssQualifiedNameEnd(s, i); if !valid { return 0,0,0,false }; i = end; types++
		default:
			st:=i;end,valid:=cssIdentifierEnd(s,i);if !valid{return 0,0,0,false};i=end;if _,valid=decodeCSSIdentifier(s[st:i]);!valid{return 0,0,0,false};types++
		}
	}
	return ids,classes,types,true
}
func matchCSSCompound(n *svgNode,s string)bool{
	for i:=0;i<len(s);{
		switch s[i] {
		case '#','.' :
			marker:=s[i];i++;st:=i;end,valid:=cssIdentifierEnd(s,i);if !valid{return false};i=end;v,valid:=decodeCSSIdentifier(s[st:i]);if !valid{return false}
			if marker=='#'{if n.attrs["id"]!=v{return false}}else{found:=false;for _,cl:=range strings.Fields(n.attrs["class"]){if cl==v{found=true;break}};if !found{return false}}
		case '[':
			j,valid:=cssAttributeSelectorEnd(s,i);if !valid||!matchCSSAttribute(n,s[i:j]){return false};i=j
		case ':':
			name,arg,next,valid:=parseCSSPseudoAt(s,i);if !valid{return false}
			switch name {
			case "not","is","where":
				matched:=false;for _,candidate:=range splitCSSSelectorList(arg){if matchCSSSelector(n,candidate){matched=true;break}}
				if name=="not"&&matched||name!="not"&&!matched{return false}
			default: if !cssPseudo(n,name,arg){return false}
			};i=next
		case '*':i++
		case '{':
			name, end, valid := cssQualifiedNameEnd(s, i); if !valid { return false }; i = end
			parts := strings.SplitN(name, "\x00", 2)
			if len(parts) == 1 {
				if parts[0] != "*" && n.namespaceURI != parts[0] { return false }
			} else if parts[0] == "*" {
				if parts[1] != "*" && n.name != parts[1] && !strings.HasSuffix(n.name, "}"+parts[1]) { return false }
			} else if n.namespaceURI != parts[0] || parts[1] != "*" && strings.TrimPrefix(n.name, "{"+parts[0]+"}") != parts[1] && n.name != parts[1] {
				return false
			}
		default:st:=i;end,valid:=cssIdentifierEnd(s,i);if !valid{return false};i=end;name,valid:=decodeCSSIdentifier(s[st:i]);if !valid||n.name!=name{return false}
		}
	}
	return true
}
func previousCSSSibling(n *svgNode) *svgNode {
	if n==nil||n.parent==nil{return nil}
	for i,sibling:=range n.parent.children{if sibling==n&&i>0{return n.parent.children[i-1]}}
	return nil
}
func matchCSSSelector(n *svgNode,selector string)bool{
	parts,ok:=parseCSSSelector(selector);if !ok{return false}
	var match func(*svgNode,int)bool
	match=func(node *svgNode,index int)bool{
		if node==nil||!matchCSSCompound(node,parts[index].compound){return false}
		if index==0{return true}
		switch parts[index-1].combinator {
		case '>': return match(node.parent,index-1)
		case '+': return match(previousCSSSibling(node),index-1)
		case '~':
			for p:=previousCSSSibling(node);p!=nil;p=previousCSSSibling(p){if match(p,index-1){return true}}
			return false
		default:
			for p:=node.parent;p!=nil;p=p.parent{if match(p,index-1){return true}}
			return false
		}
	}
	return match(n,len(parts)-1)
}
func skipCSSAtRule(raw string) (string, bool) {
	if len(raw) == 0 || raw[0] != '@' { return raw, false }
	quote, paren, bracket := byte(0), 0, 0
	for i := 1; i < len(raw); i++ {
		ch := raw[i]
		if quote != 0 {
			if ch == '\\' { next, ok := consumeCSSStringEscape(raw, i); if !ok { return raw, false }; i = next-1; continue }
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '\\' { next, ok := consumeCSSIdentifierEscape(raw, i); if !ok { return raw, false }; i = next-1; continue }
		if ch == '"' || ch == '\'' { quote = ch; continue }
		switch ch {
		case '(': paren++
		case ')': paren--; if paren < 0 { return raw, false }
		case '[': bracket++
		case ']': bracket--; if bracket < 0 { return raw, false }
		case ';':
			if paren == 0 && bracket == 0 { return raw[i+1:], true }
		case '{':
			if paren == 0 && bracket == 0 {
				_, close, ok := cssRuleBlockBounds(raw)
				if !ok { return raw, false }
				return raw[close+1:], true
			}
		}
	}
	return raw, false
}

func cssSkipWhitespace(raw string, i int) int {
	for i < len(raw) && (raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\r' || raw[i] == '\n' || raw[i] == '\f') { i++ }
	return i
}

func cssReadNamespaceToken(raw string, i int) (string, int, bool) {
	if i >= len(raw) { return "", i, false }
	start := i
	if raw[i] == '"' || raw[i] == '\'' {
		quote := raw[i]
		i++
		for i < len(raw) {
			if raw[i] == '\\' {
				next, ok := consumeCSSStringEscape(raw, i)
				if !ok { return "", i, false }
				i = next
				continue
			}
			if raw[i] == quote { return raw[start:i+1], i+1, true }
			if raw[i] == '\n' || raw[i] == '\r' || raw[i] == '\f' { return "", i, false }
			i++
		}
		return "", i, false
	}
	if i+4 <= len(raw) && strings.EqualFold(raw[i:i+4], "url(") {
		depth, quote := 1, byte(0)
		i += 4
		for i < len(raw) {
			ch := raw[i]
			if quote != 0 {
				if ch == '\\' { next, ok := consumeCSSStringEscape(raw, i); if !ok { return "", i, false }; i = next; continue }
				if ch == quote { quote = 0 }
				i++
				continue
			}
			if ch == '"' || ch == '\'' { quote = ch; i++; continue }
			if ch == '\\' { next, ok := consumeCSSIdentifierEscape(raw, i); if !ok { return "", i, false }; i = next; continue }
			if ch == '(' { depth++ }
			if ch == ')' { depth--; if depth == 0 { return raw[start:i+1], i+1, true } }
			i++
		}
		return "", i, false
	}
	for i < len(raw) && raw[i] != ' ' && raw[i] != '\t' && raw[i] != '\r' && raw[i] != '\n' && raw[i] != '\f' && raw[i] != ';' {
		if raw[i] == '\\' {
			next, ok := consumeCSSIdentifierEscape(raw, i)
			if !ok { return "", i, false }
			i = next
			continue
		}
		i++
	}
	if i == start { return "", i, false }
	return raw[start:i], i, true
}

func decodeCSSURLUnquoted(raw string) (string, bool) {
	for i := 0; i < len(raw); i++ {
		if raw[i] == '\\' {
			next, ok := consumeCSSIdentifierEscape(raw, i)
			if !ok { return "", false }
			i = next-1
			continue
		}
		if raw[i] == '"' || raw[i] == '\'' || raw[i] == '(' || raw[i] == ')' || raw[i] == ' ' || raw[i] == '\t' || raw[i] == '\r' || raw[i] == '\n' || raw[i] == '\f' { return "", false }
	}
	return decodeCSSString(raw)
}

func parseCSSNamespaceURI(token string) (string, bool) {
	token = strings.TrimSpace(token)
	if len(token) >= 2 && (token[0] == '"' || token[0] == '\'') && token[len(token)-1] == token[0] {
		return decodeCSSString(token[1:len(token)-1])
	}
	if len(token) >= 5 && strings.EqualFold(token[:4], "url(") && token[len(token)-1] == ')' {
		inside := strings.TrimSpace(token[4:len(token)-1])
		if len(inside) >= 2 && (inside[0] == '"' || inside[0] == '\'') && inside[len(inside)-1] == inside[0] {
			return decodeCSSString(inside[1:len(inside)-1])
		}
		return decodeCSSURLUnquoted(inside)
	}
	return "", false
}

func parseCSSNamespacePrelude(raw string) (map[string]string, string, bool) {
	namespaces := map[string]string{"xml": "http://www.w3.org/XML/1998/namespace"}
	for {
		trimmed := strings.TrimLeft(raw, " \t\r\n\f")
		if !strings.HasPrefix(trimmed, "@namespace") || len(trimmed) > len("@namespace") && cssNameByte(trimmed[len("@namespace")]) {
			if strings.HasPrefix(trimmed, "@import") || strings.HasPrefix(trimmed, "@charset") {
				remaining, ok := skipCSSAtRule(trimmed)
				if !ok { return namespaces, "", false }
				raw = remaining
				continue
			}
			return namespaces, trimmed, true
		}
		end := -1
		quote, depth := byte(0), 0
		for i := len("@namespace"); i < len(trimmed); i++ {
			ch := trimmed[i]
			if quote != 0 {
				if ch == '\\' { next, ok := consumeCSSStringEscape(trimmed, i); if !ok { return namespaces, "", false }; i = next-1; continue }
				if ch == quote { quote = 0 }
				continue
			}
			if ch == '"' || ch == '\'' { quote = ch; continue }
			if ch == '\\' { next, ok := consumeCSSIdentifierEscape(trimmed, i); if !ok { return namespaces, "", false }; i = next-1; continue }
			if ch == '(' { depth++ }
			if ch == ')' { depth--; if depth < 0 { return namespaces, "", false } }
			if ch == ';' && depth == 0 { end = i; break }
		}
		if end < 0 { return namespaces, "", false }
		declaration := strings.TrimSpace(trimmed[len("@namespace"):end])
		i := cssSkipWhitespace(declaration, 0)
		prefix := ""
		if i < len(declaration) && declaration[i] != '"' && declaration[i] != '\'' && !strings.HasPrefix(strings.ToLower(declaration[i:]), "url(") {
			token, next, ok := cssReadNamespaceToken(declaration, i)
			if !ok { raw = trimmed[end+1:]; continue }
			decoded, valid := decodeCSSIdentifierToken(token)
			if !valid { raw = trimmed[end+1:]; continue }
			prefix, i = decoded, cssSkipWhitespace(declaration, next)
		}
		uriToken, next, ok := cssReadNamespaceToken(declaration, i)
		if !ok || cssSkipWhitespace(declaration, next) != len(declaration) {
			raw = trimmed[end+1:]
			continue
		}
		uri, valid := parseCSSNamespaceURI(uriToken)
		if !valid || prefix == "xmlns" || prefix == "xml" && uri != "http://www.w3.org/XML/1998/namespace" {
			raw = trimmed[end+1:]
			continue
		}
		namespaces[prefix] = uri
		raw = trimmed[end+1:]
	}
}
func resolveCSSNamespaceSelectorList(raw string, namespaces map[string]string, forgiving bool) (string, bool) {
	items := splitCSSSelectorList(raw)
	if len(items) == 0 {
		return "", false
	}
	resolved := make([]string, 0, len(items))
	for _, item := range items {
		item = strings.TrimSpace(item)
		if item == "" {
			if forgiving {
				continue
			}
			return "", false
		}
		updated, ok := resolveCSSNamespaceSelectors(item, namespaces)
		if !ok {
			if forgiving {
				continue
			}
			return "", false
		}
		resolved = append(resolved, updated)
	}
	if len(resolved) == 0 {
		return "", false
	}
	return strings.Join(resolved, ", "), true
}

func resolveCSSNamespaceSelectors(selector string, namespaces map[string]string) (string, bool) {
	var out strings.Builder
	quote := byte(0)
	for i := 0; i < len(selector); i++ {
		ch := selector[i]
		if quote != 0 {
			out.WriteByte(ch)
			if ch == '\\' {
				next, ok := consumeCSSStringEscape(selector, i)
				if !ok { return "", false }
				out.WriteString(selector[i+1:next])
				i = next-1
				continue
			}
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '"' || ch == '\'' { quote = ch; out.WriteByte(ch); continue }
		if ch == '\\' {
			next, ok := consumeCSSIdentifierEscape(selector, i)
			if !ok { return "", false }
			out.WriteString(selector[i:next])
			i = next-1
			continue
		}
		if ch == ':' {
			name, argument, next, ok := parseCSSPseudoAt(selector, i)
			if !ok { return "", false }
			switch name {
			case "is", "where", "not":
				list, valid := resolveCSSNamespaceSelectorList(argument, namespaces, name != "not")
				if !valid { return "", false }
				out.WriteByte(':')
				if strings.HasPrefix(selector[i+1:next], ":") { out.WriteByte(':') }
				out.WriteString(name)
				out.WriteByte('(')
				out.WriteString(list)
				out.WriteByte(')')
				i = next-1
				continue
			case "nth-child", "nth-last-child":
				formula, filter, hasOf, valid := splitCSSNthOfClause(argument)
				if !valid { return "", false }
				if hasOf {
					list, valid := resolveCSSNamespaceSelectorList(filter, namespaces, false)
					if !valid { return "", false }
					out.WriteByte(':')
					out.WriteString(name)
					out.WriteByte('(')
					out.WriteString(formula)
					out.WriteString(" of ")
					out.WriteString(list)
					out.WriteByte(')')
					i = next-1
					continue
				}
				out.WriteString(selector[i:next])
				i = next-1
				continue
			}
		}
		if ch != '|' || i+1 < len(selector) && selector[i+1] == '=' {
			out.WriteByte(ch)
			continue
		}
		// A namespace separator is a single | between a prefix (or an empty
		// prefix) and a local name. Attribute operators |= are handled above.
		left := i-1
		for left >= 0 && (cssNameByte(selector[left]) || selector[left] == '\\' || selector[left] == '*') { left-- }
		prefixRaw := selector[left+1:i]
		if prefixRaw == "" && (i == 0 || selector[i-1] != '[' && selector[i-1] != ' ' && selector[i-1] != '\t' && selector[i-1] != '\n') {
			out.WriteByte(ch)
			continue
		}
		right := i+1
		if right < len(selector) && selector[right] == '*' {
			right++
		} else {
			var ok bool
			right, ok = cssIdentifierEnd(selector, right)
			if !ok { return "", false }
		}
		localRaw := selector[i+1:right]
		prefix := ""
		if prefixRaw == "*" {
			prefix = "*"
		} else if prefixRaw != "" {
			decoded, ok := decodeCSSIdentifierToken(prefixRaw)
			if !ok { return "", false }
			prefix = decoded
		}
		uri := ""
		switch {
		case prefix == "*":
			uri = "*"
		case prefix == "":
			// An empty namespace prefix explicitly selects no namespace; it
			// does not depend on an @namespace default declaration.
			uri = ""
		default:
			var exists bool
			uri, exists = namespaces[prefix]
			if !exists { return "", false }
		}
		local := localRaw
		if localRaw != "*" {
			decoded, ok := decodeCSSIdentifierToken(localRaw)
			if !ok { return "", false }
			local = decoded
		}
		out.WriteString("{" + uri + "}" + local)
		i = right-1
	}
	if quote != 0 { return "", false }
	return out.String(), true
}

func applyCSSDefaultNamespace(selector, namespaceURI string) (string, bool) {
	parts, ok := parseCSSSelector(selector)
	if !ok { return "", false }
	var out strings.Builder
	for i, part := range parts {
		compound, valid := applyCSSDefaultNamespaceCompound(part.compound, namespaceURI)
		if !valid { return "", false }
		out.WriteString(compound)
		if i < len(parts)-1 {
			switch part.combinator {
			case '>', '+', '~': out.WriteByte(part.combinator)
			default: out.WriteByte(' ')
			}
		}
	}
	return out.String(), true
}

func applyCSSDefaultNamespaceCompound(compound, namespaceURI string) (string, bool) {
	if compound == "" { return "", false }
	var out strings.Builder
	i := 0
	// The optional type or universal selector at the start of a compound
	// receives the default namespace. A leading explicit namespace selector
	// is already resolved and must be retained.
	if compound[0] != '{' && (compound[0] == '*' || cssNameByte(compound[0]) || compound[0] == '\\') {
		end := 1
		if compound[0] != '*' {
			var valid bool
			end, valid = cssIdentifierEnd(compound, 0)
			if !valid { return "", false }
		}
		out.WriteString("{" + namespaceURI + "}" + compound[:end])
		i = end
	}
	for i < len(compound) {
		if compound[i] != ':' {
			out.WriteByte(compound[i])
			i++
			continue
		}
		name, argument, next, valid := parseCSSPseudoAt(compound, i)
		if !valid { return "", false }
		out.WriteString(compound[i:next])
		if argument != "" || next > i && compound[next-1] == ')' {
			switch name {
			case "is", "where", "not":
				items := splitCSSSelectorList(argument)
				if len(items) == 0 { return "", false }
				var transformed []string
				for _, item := range items {
					updated, ok := applyCSSDefaultNamespace(item, namespaceURI)
					if !ok {
						// :not() uses a strict selector list, while :is() and
						// :where() discard invalid members.
						if name == "not" { return "", false }
						continue
					}
					transformed = append(transformed, updated)
				}
				if len(transformed) == 0 { return "", false }
				// Replace the argument just emitted with its namespace-resolved form.
				outText := out.String()
				out.Reset()
				out.WriteString(outText[:len(outText)-(next-i)])
				out.WriteByte(':')
				if strings.HasPrefix(compound[i+1:next], ":") { out.WriteByte(':') }
				out.WriteString(name)
				out.WriteByte('(')
				out.WriteString(strings.Join(transformed, ", "))
				out.WriteByte(')')
			case "nth-child", "nth-last-child":
				formula, filter, hasOf, valid := splitCSSNthOfClause(argument)
				if !valid { return "", false }
				if hasOf {
					updated, ok := applyCSSDefaultNamespace(filter, namespaceURI)
					if !ok { return "", false }
					outText := out.String()
					out.Reset()
					out.WriteString(outText[:len(outText)-(next-i)])
					out.WriteByte(':')
					out.WriteString(name)
					out.WriteByte('(')
					out.WriteString(formula)
					out.WriteString(" of ")
					out.WriteString(updated)
					out.WriteByte(')')
				}
			}
		}
		i = next
	}
	return out.String(), true
}
func cssQualifiedNameEnd(s string, start int) (string, int, bool) {
	if start >= len(s) || s[start] != '{' { return "", start, false }
	end := strings.IndexByte(s[start+1:], '}')
	if end < 0 { return "", start, false }
	end += start+1
	localStart := end+1
	if localStart < len(s) && s[localStart] == '*' { return s[start+1:end], localStart+1, true }
	localEnd, ok := cssIdentifierEnd(s, localStart)
	if !ok { return "", start, false }
	local, ok := decodeCSSIdentifier(s[localStart:localEnd])
	if !ok { return "", start, false }
	return s[start+1:end] + "\x00" + local, localEnd, true
}

func cssRuleBlockBounds(raw string) (int, int, bool) {
	quote := byte(0)
	open, depth := -1, 0
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if quote != 0 {
			if ch == '\\' {
				next, ok := consumeCSSStringEscape(raw, i)
				if !ok { return -1, -1, false }
				i = next-1
				continue
			}
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '\\' {
			next, ok := consumeCSSIdentifierEscape(raw, i)
			if !ok { return -1, -1, false }
			i = next-1
			continue
		}
		if ch == '"' || ch == '\'' { quote = ch; continue }
		if ch == '{' {
			if open < 0 { open = i }
			depth++
			if depth > maxCSSNestingDepth { return -1, -1, false }
		} else if ch == '}' && open >= 0 {
			depth--
			if depth == 0 { return open, i, true }
			if depth < 0 { return -1, -1, false }
		}
	}
	return open, -1, false
}

// parseCSSLayerName validates the supported dotted CSS layer-name grammar.
// Escaped dots are rejected because internal layer paths use literal dots.
func parseCSSLayerName(raw string) ([]string, bool) {
	raw = strings.Trim(raw, " \t\r\n\f")
	if raw == "" { return nil, false }
	var parts []string
	for i := 0; i < len(raw); {
		if !cssIdentifierStartsValid(raw[i:]) { return nil, false }
		end, ok := cssIdentifierEnd(raw, i)
		if !ok { return nil, false }
		part, ok := decodeCSSIdentifier(raw[i:end])
		if !ok || part == "" { return nil, false }
		parts = append(parts, part)
		i = end
		if i == len(raw) { break }
		if raw[i] != '.' { return nil, false }
		i++
		if i == len(raw) { return nil, false }
	}
	return parts, true
}

// Layer paths use length-prefixed segments instead of dotted concatenation.
// This keeps an escaped dot inside an identifier distinct from a nesting dot.
func appendCSSLayerPath(parent, segment string) string {
	return parent + strconv.Itoa(len(segment)) + ":" + segment
}

func splitCSSLayerNameList(raw string) ([]string, bool) {
	var names []string
	start := 0
	for i := 0; i < len(raw); i++ {
		if raw[i] == '\\' {
			next, ok := consumeCSSIdentifierEscape(raw, i)
			if !ok { return nil, false }
			i = next - 1
			continue
		}
		if raw[i] == ',' {
			names = append(names, raw[start:i])
			start = i + 1
		}
	}
	names = append(names, raw[start:])
	return names, true
}

)

func isSVGGeometryLengthProperty(key string) bool {
	switch key {
	case "x", "y", "width", "height", "r", "rx", "ry":
		return true
	}
	return false
}

// validSVGGeometryLengthValue validates the simple length-percentage grammar
// used by the SVG geometry properties currently resolved by this renderer.
// Presentation attributes additionally accept unitless numbers per SVG 2's
// presentation-attribute parsing rules; CSS declarations accept only unitless
// zero. CSS math and var() expressions are deferred to computed-value time.
func validSVGGeometryLengthValue(key, raw string, presentationAttribute bool) bool {
	value := strings.ToLower(strings.TrimSpace(raw))
	if value == "" { return false }
	switch value {
	case "inherit", "initial", "unset", "revert", "revert-layer":
		return true
	}
	if strings.HasPrefix(value, "var(") || strings.HasPrefix(value, "calc(") ||
		strings.HasPrefix(value, "min(") || strings.HasPrefix(value, "max(") ||
		strings.HasPrefix(value, "clamp(") {
		return true
	}
	if (key == "rx" || key == "ry") && value == "auto" { return true }
	match := cssGeometryLengthToken.FindStringSubmatch(value)
	if len(match) != 3 { return false }
	numberValue, err := strconv.ParseFloat(match[1], 64)
	if err != nil || !finiteMatrixValue(numberValue) { return false }
	unit := match[2]
	if unit == "" {
		if !presentationAttribute && numberValue != 0 { return false }
	} else if unit != "%" {
		switch unit {
		case "px", "in", "cm", "mm", "q", "pt", "pc", "em", "rem", "ex",
			"ch", "cap", "ic", "lh", "rlh", "vw", "vh", "vi", "vb",
			"vmin", "vmax", "svw", "svh", "lvw", "lvh", "dvw", "dvh":
		default:
			return false
		}
	}
	if key == "width" || key == "height" || key == "r" || key == "rx" || key == "ry" {
		return numberValue >= 0
	}
	return true
}

func collectCSSRules(root *svgNode) []cssStyleRule {
	var out []cssStyleRule
	order := 0
	layerOrder := make(map[string]int)
	layerParents := make(map[string]string)
	var ensureLayer func(name, parent string) int
	ensureLayer = func(name, parent string) int {
		if index, ok := layerOrder[name]; ok { return index }
		index := len(layerOrder)
		layerOrder[name] = index
		layerParents[name] = parent
		return index
	}
	var parseSheet func(raw string, namespaces map[string]string, currentLayer string)
	parseSheet = func(raw string, namespaces map[string]string, currentLayer string) {
		for len(raw) > 0 {
			raw = strings.TrimLeft(raw, " \t\r\n\f")
			if raw == "" { return }
			if raw[0] == '@' {
				nameEnd := 1
				for nameEnd < len(raw) && (raw[nameEnd] == '-' || raw[nameEnd] >= 'a' && raw[nameEnd] <= 'z' || raw[nameEnd] >= 'A' && raw[nameEnd] <= 'Z') { nameEnd++ }
				atName := strings.ToLower(raw[1:nameEnd])
				if atName != "layer" {
					remaining, ok := skipCSSAtRule(raw)
					if !ok { return }
					raw = remaining
					continue
				}
				rest := strings.TrimLeft(raw[nameEnd:], " \t\r\n\f")
				open, close, blockOK := cssRuleBlockBounds(rest)
				semi := strings.IndexByte(rest, ';')
				if blockOK && open >= 0 && (semi < 0 || open < semi) {
					layerName := strings.TrimSpace(stripCSSComments(rest[:open]))
					fullName := currentLayer
					if layerName == "" {
						segment := fmt.Sprintf("\x00anonymous_%d", len(layerOrder))
						fullName = appendCSSLayerPath(currentLayer, segment)
						ensureLayer(fullName, currentLayer)
					} else {
						parts, valid := parseCSSLayerName(layerName)
						if !valid {
							raw = rest[close+1:]
							continue
						}
						for _, segment := range parts {
							next := appendCSSLayerPath(fullName, segment)
							ensureLayer(next, fullName)
							fullName = next
						}
					}
					parseSheet(rest[open+1:close], namespaces, fullName)
					raw = rest[close+1:]
					continue
				}
				if semi < 0 { return }
				names, validList := splitCSSLayerNameList(stripCSSComments(rest[:semi]))
				parsedNames := make([][]string, 0, len(names))
				if validList {
					for _, rawName := range names {
						parts, valid := parseCSSLayerName(rawName)
						if !valid { validList = false; break }
						parsedNames = append(parsedNames, parts)
					}
				}
				if validList {
					for _, parts := range parsedNames {
						parent := currentLayer
						for _, segment := range parts {
							name := appendCSSLayerPath(parent, segment)
							ensureLayer(name, parent)
							parent = name
						}
					}
				}
				raw = rest[semi+1:]
				continue
			}
			open, close, blockOK := cssRuleBlockBounds(raw)
			if !blockOK { return }
			selector := strings.TrimSpace(raw[:open])
			body := raw[open+1:close]
			raw = raw[close+1:]
			decls := map[string]string{}
			imps := map[string]bool{}
			declOrder := map[string]int{}
			for declarationIndex, declaration := range splitCSSDeclarations(body) {
				property, value, ok := splitCSSPropertyValue(declaration)
				if !ok { continue }
				key, ok := decodeCSSPropertyName(property)
				if !ok { continue }
				value, important := stripCSSImportantDeclaration(value)
				if isSVGGeometryLengthProperty(key) && !validSVGGeometryLengthValue(key, value, false) { continue }
				if imps[key] && !important { continue }
				decls[key], imps[key], declOrder[key] = value, important, declarationIndex
			}
			for _, part := range splitCSSSelectorList(selector) {
				resolved, valid := resolveCSSNamespaceSelectors(part, namespaces)
				if !valid { continue }
				if defaultNamespace, exists := namespaces[""]; exists {
					resolved, valid = applyCSSDefaultNamespace(resolved, defaultNamespace)
					if !valid { continue }
				}
				ids, classes, types, ok := cssSpecificity(resolved)
				if !ok { continue }
				layerIndex := -1
				if currentLayer != "" { layerIndex = ensureLayer(currentLayer) }
				out = append(out, cssStyleRule{strings.TrimSpace(resolved), decls, imps, declOrder, namespaces, ids, classes, types, order, currentLayer, layerIndex})
				order++
			}
		}
	}
	var walk func(*svgNode)
	walk = func(node *svgNode) {
		if node == nil { return }
		if node.name == "style" {
			raw := stripCSSComments(node.text)
			parsedNamespaces, remaining, ok := parseCSSNamespacePrelude(raw)
			if ok { parseSheet(remaining, parsedNamespaces, "") }
		}
		for _, child := range node.children { walk(child) }
	}
	walk(root)

	// Flatten the layer tree in cascade order. Nested layers are grouped
	// within their parent, and the parent's own (implicit) sublayer follows
	// its nested children. This preserves grouping even when a child is first
	// encountered after a later top-level sibling.
	children := make(map[string][]string)
	var topLevel []string
	for name := range layerOrder {
		parent := layerParents[name]
		if parent != "" {
			children[parent] = append(children[parent], name)
		} else {
			topLevel = append(topLevel, name)
		}
	}
	byFirstDeclaration := func(names []string) {
		sort.Slice(names, func(i, j int) bool { return layerOrder[names[i]] < layerOrder[names[j]] })
	}
	byFirstDeclaration(topLevel)
	for parent := range children { byFirstDeclaration(children[parent]) }
	ordered := make(map[string]int, len(layerOrder))
	var visitLayer func(string)
	nextOrder := 0
	visitLayer = func(name string) {
		for _, child := range children[name] { visitLayer(child) }
		ordered[name] = nextOrder
		nextOrder++
	}
	for _, name := range topLevel { visitLayer(name) }
	for i := range out {
		if out[i].layer != "" { out[i].layerOrder = ordered[out[i].layer] }
	}
	return out
}

func markerCascadeProperty(n *svgNode, key, inherited string) string {
 type candidate struct {
  value string
  important bool
  layer string
  layerRank int
  origin int
  ids, classes, types int
  ruleOrder, declarationOrder int
  found bool
 }
 excludedLayers := make(map[string]bool)
 root := n
 for root != nil && root.parent != nil { root = root.parent }
 rules := collectCSSRules(root)
 for {
  best := candidate{}
  consider := func(value string, important bool, layer string, layerRank, origin, ids, classes, types, ruleOrder, declarationOrder int) {
   better := !best.found || important && !best.important || important == best.important && (layerRank > best.layerRank || layerRank == best.layerRank && (origin > best.origin || origin == best.origin && (ids > best.ids || ids == best.ids && (classes > best.classes || classes == best.classes && (types > best.types || types == best.types && (ruleOrder > best.ruleOrder || ruleOrder == best.ruleOrder && declarationOrder >= best.declarationOrder))))))
   if better { best = candidate{value:value, important:important, layer:layer, layerRank:layerRank, origin:origin, ids:ids, classes:classes, types:types, ruleOrder:ruleOrder, declarationOrder:declarationOrder, found:true} }
  }
  // Presentation attributes are author hints with zero specificity.
  if value, ok := n.attrs[key]; ok && !excludedLayers["\x00presentation"] { consider(value, false, "\x00presentation", -1, 0, 0, 0, 0, -1, 0) }
  if value, ok := n.attrs["marker"]; ok && !excludedLayers["\x00presentation"] { consider(value, false, "\x00presentation", -1, 0, 0, 0, 0, -1, 1) }
  for _, rule := range rules {
   layer := rule.layer; if layer == "" { layer = "\x00unlayered" }; if excludedLayers[layer] || !matchCSSSelector(n, rule.selector) { continue }
   for _, property := range []string{key, "marker"} {
    value, ok := rule.declarations[property]; if !ok { continue }
    important := rule.important[property]
    rank := 1<<30
    layer := rule.layer; if layer == "" { layer = "\x00unlayered" }
    if rule.layer != "" { rank = rule.layerOrder; if important { rank = (1<<30)-rule.layerOrder } } else if important { rank = -1 }
    consider(value, important, layer, rank, 1, rule.ids, rule.classes, rule.types, rule.order, rule.declarationOrder[property])
   }
  }
  inlineOrder := 0
  for _, declaration := range splitCSSDeclarations(stripCSSComments(n.attrs["style"])) {
   property, rawValue, ok := splitCSSPropertyValue(declaration); if !ok { inlineOrder++; continue }
   name, ok := decodeCSSPropertyName(property); if !ok { inlineOrder++; continue }
   if (name == key || name == "marker") && !excludedLayers["\x00unlayered"] {
    value, important := stripCSSImportantDeclaration(rawValue)
    rank := 1<<30; if important { rank = -1 }
    consider(value, important, "\x00unlayered", rank, 2, 0, 0, 0, 0, inlineOrder)
   }
   inlineOrder++
  }
  if !best.found { return inherited }
  value := strings.TrimSpace(best.value)
  switch strings.ToLower(value) {
  case "inherit", "unset": return inherited
  case "initial": return "none"
  case "revert": return "none" // No user-origin stylesheets are modeled; revert to the UA initial value.
  case "revert-layer":
   if best.layer == "" || excludedLayers[best.layer] { return inherited }
   excludedLayers[best.layer] = true
   continue
  default: return value
  }
 }
}

func stylesheetProperty(n *svgNode,key string)(string,bool,bool,int,int,int,int,int){
 return stylesheetPropertyExcludingLayers(n,key,nil)
}

func stylesheetPropertyExcludingLayers(n *svgNode,key string, excludedLayers map[string]bool)(string,bool,bool,int,int,int,int,int){
 root:=n;for root!=nil&&root.parent!=nil{root=root.parent};rules:=collectCSSRules(root);if excludedLayers==nil{excludedLayers=make(map[string]bool)}
 for {
  found,imp:=false,false;value:="";bi,bc,bt,bo:=-1,-1,-1,-1;bestLayerRank:=-1;bestLayer:=""
  for _,r:=range rules{if excludedLayers[r.layer]||!matchCSSSelector(n,r.selector){continue};v,ok:=r.declarations[key];if !ok{continue};ri:=r.important[key];layerRank:=1<<30;if r.layer!=""{layerRank=r.layerOrder;if ri{layerRank=(1<<30)-r.layerOrder}}else if ri{layerRank=-1};better:=!found||ri&&!imp||ri==imp&&(layerRank>bestLayerRank||layerRank==bestLayerRank&&(r.ids>bi||r.ids==bi&&(r.classes>bc||r.classes==bc&&(r.types>bt||r.types==bt&&r.order>=bo))));if better{value,found,imp,bestLayerRank,bi,bc,bt,bo,bestLayer=v,true,ri,layerRank,r.ids,r.classes,r.types,r.order,r.layer}}
  if !found{return "",false,false,-1,-1,-1,-1,-1}
  keyword:=strings.ToLower(strings.TrimSpace(value))
  switch keyword{case "revert": return "revert",true,imp,bi,bc,bt,bo,bestLayerRank;case "revert-layer": if excludedLayers[bestLayer]{return "",false,false,-1,-1,-1,-1,-1};excludedLayers[bestLayer]=true;continue}
  return value,true,imp,bi,bc,bt,bo,bestLayerRank
 }
}
// svgGeometryPresentationAttributeApplies enforces the SVG 2 §6.6
// element matrix for geometry attributes. CSS declarations remain independent
// of this XML-attribute eligibility check.
func svgGeometryPresentationAttributeApplies(n *svgNode, key string) bool {
	if n == nil || n.namespaceURI != "http://www.w3.org/2000/svg" {
		return false
	}
	switch key {
	case "cx", "cy":
		return n.name == "circle" || n.name == "ellipse"
	case "r":
		return n.name == "circle"
	case "x", "y", "width", "height":
		switch n.name {
		case "foreignObject", "image", "rect", "svg", "symbol", "use":
			return true
		}
	}
	return false
}

// svgPresentationAttributeApplies implements the SVG 2 §6.6 XML
// presentation-attribute whitelist. It deliberately does not decide whether
// a CSS declaration is valid: stylesheet and style-attribute declarations
// continue through the normal CSS cascade independently.
func svgPresentationAttributeApplies(n *svgNode, key string) bool {
	if n == nil || n.namespaceURI != "http://www.w3.org/2000/svg" {
		return false
	}
	if svgGeometryPresentationAttributeApplies(n, key) {
		return true
	}
	switch key {
	case "rx", "ry":
		return n.name == "rect" || n.name == "ellipse"
	case "d":
		return n.name == "path"
	case "fill":
		switch n.name {
		case "animate", "animateMotion", "animateTransform", "set":
			return false // These elements use fill as an animation timing attribute.
		}
		return true
	case "transform":
		// The host-language presentation attribute is selected by element
		// type below in styleProperty: these three elements use a distinct
		// XML attribute spelling rather than "transform".
		return n.name != "pattern" && n.name != "linearGradient" && n.name != "radialGradient"
	}
	switch key {
	case "alignment-baseline", "baseline-shift", "clip-path", "clip-rule",
		"color", "color-interpolation", "color-interpolation-filters", "cursor",
		"direction", "display", "dominant-baseline", "fill-opacity", "fill-rule",
		"filter", "flood-color", "flood-opacity", "font-family", "font-size",
		"font-size-adjust", "font-stretch", "font-style", "font-variant",
		"font-weight", "glyph-orientation-vertical", "image-rendering",
		"letter-spacing", "lighting-color", "marker-end", "marker-mid",
		"marker-start", "mask", "opacity", "overflow",
		"paint-order", "pointer-events", "shape-rendering", "stop-color",
		"stop-opacity", "stroke", "stroke-dasharray", "stroke-dashoffset",
		"stroke-linecap", "stroke-linejoin", "stroke-miterlimit",
		"stroke-opacity", "stroke-width", "text-anchor", "text-decoration",
		"text-overflow", "text-rendering", "transform-origin", "unicode-bidi",
		"vector-effect", "visibility", "white-space", "word-spacing",
		"writing-mode":
		return true
	}
	return false
}

func styleProperty(n *svgNode,key string)(string,bool){
 key=strings.ToLower(key)
 attributeName := key
 // XML presentation-attribute names are case-sensitive. These SVG host
 // attributes map to CSS properties with different or camel-cased names.
 switch key {
 case "preserveaspectratio":
	attributeName = "preserveAspectRatio"
 case "transform":
	if n != nil {
		switch n.name {
		case "pattern":
			attributeName = "patternTransform"
		case "linearGradient", "radialGradient":
			attributeName = "gradientTransform"
		}
	}
 }
 value,found:=n.attrs[attributeName]
 // A same-named XML attribute is a presentation hint only when SVG 2 §6.6
 // explicitly maps it. Preserve two separately parsed SVG 1.1 compatibility
 // attributes used by this renderer; they are not part of the SVG 2 whitelist.
 presentationAttributeApplies := svgPresentationAttributeApplies(n, key)
 if key == "transform" {
	// SVG 2 §6.6 defines mutually exclusive host-attribute spellings for
	// transform on pattern and gradient elements.
	switch n.name {
	case "pattern":
		presentationAttributeApplies = attributeName == "patternTransform"
	case "linearGradient", "radialGradient":
		presentationAttributeApplies = attributeName == "gradientTransform"
	default:
		presentationAttributeApplies = attributeName == "transform" && presentationAttributeApplies
	}
 }
 if found && key != "enable-background" && key != "preserveaspectratio" &&
	!presentationAttributeApplies {
	value,found = "",false
 }
 // Presentation attributes are parsed as CSS values, not declarations.
 // An !important token therefore makes the attribute value invalid; it must
 // not promote the attribute above author stylesheet declarations.
 if found {
	if isSVGGeometryLengthProperty(key) && !validSVGGeometryLengthValue(key, value, true) {
		// An invalid presentation attribute contributes the property's initial
		// value at presentation-hint origin; a valid author CSS declaration may
		// still override it later in the cascade.
		value = ""
	}
	if _, important := stripCSSImportantDeclaration(value); important {
		value = ""
	}
 }
 sheet,sheetOK,sheetImportant,_,_,_,_,_:=stylesheetProperty(n,key)
 inlineValue,inlineOK,inlineImportant:=cssDeclarationValue(n.attrs["style"],key)
 // Element-attached declarations outrank stylesheet rules at equal importance.
 // A normal inline declaration still loses to any important stylesheet rule.
 inlineWins:=inlineOK&&(inlineImportant||!sheetImportant)
 if inlineWins {
  switch strings.ToLower(strings.TrimSpace(inlineValue)) {
  case "revert":
   // Revert at the inline author origin exposes no modeled lower origin.
   return "",false
  case "revert-layer":
   // Inline declarations are in the unlayered author layer. Roll back that
   // layer, then allow the last applicable layered declaration to win.
   layered,ok,_,_,_,_,_,_:=stylesheetProperty(n,key)
   if ok {
    if strings.EqualFold(strings.TrimSpace(layered),"revert") { return "",false }
    return layered,true
   }
   return value,found
  default:
   return inlineValue,true
  }
 }
 if sheetOK {
  if strings.EqualFold(strings.TrimSpace(sheet),"revert") { return "",false }
  value,found=sheet,true
 }
 return value,found
}

// cssDeclarationValue returns the winning declaration in a style attribute,
// preserving source order among declarations with equal importance.
func cssDeclarationValue(raw,key string)(string,bool,bool){
 found,important:=false,false
 value:=""
 for _,decl:=range splitCSSDeclarations(stripCSSComments(raw)){
  property,rawValue,ok:=splitCSSPropertyValue(decl);if !ok{continue}
  name,ok:=decodeCSSPropertyName(property);if !ok||name!=key{continue}
  candidate,candidateImportant:=stripCSSImportantDeclaration(rawValue)
  if isSVGGeometryLengthProperty(key) && !validSVGGeometryLengthValue(key, candidate, false) { continue }
  if important&&!candidateImportant{continue}
  value,found,important=candidate,true,candidateImportant
 }
 return value,found,important
}

// cssCustomPropertyValue resolves a custom property's winning author declaration.
// Custom property names remain case-sensitive; layer ordering is reversed for
// important declarations, while inline declarations participate at style-attribute
// specificity. Missing declarations inherit from the nearest ancestor.
func cssCustomPropertyValue(n *svgNode, name string) (string, bool) {
 if n == nil { return "", false }
 type candidate struct {
  value string
  important bool
  layerRank int
  layer string
  inline bool
  ids, classes, types int
  ruleOrder, declarationOrder int
 }
 var candidates []candidate
 root := n
 for root != nil && root.parent != nil { root = root.parent }
 for _, rule := range collectCSSRules(root) {
  if !matchCSSSelector(n, rule.selector) { continue }
  value, ok := rule.declarations[name]
  if !ok { continue }
  layerRank := 1 << 30
  if rule.layer != "" {
   layerRank = rule.layerOrder
   if rule.important[name] { layerRank = (1 << 30) - rule.layerOrder }
  } else if rule.important[name] {
   layerRank = -1
  }
  candidates = append(candidates, candidate{
   value:value, important:rule.important[name], layerRank:layerRank, layer:rule.layer,
   ids:rule.ids, classes:rule.classes, types:rule.types,
   ruleOrder:rule.order, declarationOrder:rule.declarationOrder[name],
  })
 }
 inlineOrder := 0
 for _, declaration := range splitCSSDeclarations(stripCSSComments(n.attrs["style"])) {
  property, rawValue, ok := splitCSSPropertyValue(declaration)
  if ok {
   key, valid := decodeCSSPropertyName(property)
   if valid && key == name {
    value, important := stripCSSImportantDeclaration(rawValue)
    layerRank := 1 << 30
    // Element-attached declarations outrank stylesheet declarations of the
    // same importance. The inline flag breaks ties after layer precedence.
    if important { layerRank = 1 << 30 }
    candidates = append(candidates, candidate{
     value:value, important:important, layerRank:layerRank,
     layer:"\x00inline", inline:true, declarationOrder:inlineOrder,
    })
   }
  }
  inlineOrder++
 }
 better := func(a, b candidate) bool {
  switch {
  case a.important != b.important:
   return a.important
  case a.layerRank != b.layerRank:
   return a.layerRank > b.layerRank
  case a.inline != b.inline:
   return a.inline
  case a.ids != b.ids:
   return a.ids > b.ids
  case a.classes != b.classes:
   return a.classes > b.classes
  case a.types != b.types:
   return a.types > b.types
  case a.ruleOrder != b.ruleOrder:
   return a.ruleOrder > b.ruleOrder
  default:
   return a.declarationOrder >= b.declarationOrder
  }
 }
 for len(candidates) > 0 {
  best := 0
  for i := 1; i < len(candidates); i++ {
   if better(candidates[i], candidates[best]) { best = i }
  }
  winner := candidates[best]
  keyword := strings.ToLower(strings.TrimSpace(winner.value))
  switch keyword {
  case "revert-layer":
   layer := winner.layer
   kept := candidates[:0]
   for _, c := range candidates {
    if c.layer != layer { kept = append(kept, c) }
   }
   candidates = kept
   continue
  case "revert":
   // Reverting the local author declaration exposes inherited computed value.
   return cssCustomPropertyValue(n.parent, name)
  case "inherit", "unset":
   return cssCustomPropertyValue(n.parent, name)
  case "initial":
   return "", false
  default:
   return winner.value, true
  }
 }
 return cssCustomPropertyValue(n.parent, name)
}
// cssVarFunctionEnd finds the closing parenthesis for a var() function while
// respecting nested functions, strings, and CSS escapes.
func cssVarFunctionEnd(raw string, open int) (int, bool) {
 depth := 0
 var quote byte
 escaped := false
 for i := open; i < len(raw); i++ {
  ch := raw[i]
  if quote != 0 {
   if escaped { escaped = false; continue }
   if ch == '\\' { escaped = true; continue }
   if ch == quote { quote = 0 }
   continue
  }
  if ch == '\\' { i++; continue }
  if ch == '"' || ch == '\\'' { quote = ch; continue }
  if ch == '(' { depth++ }
  if ch == ')' {
   depth--
   if depth == 0 { return i, true }
   if depth < 0 { return -1, false }
  }
 }
 return -1, false
}

func cssVarArguments(body string) (string, string, bool, bool) {
 var quote byte
 escaped := false
 depth := 0
 for i := 0; i < len(body); i++ {
  ch := body[i]
  if quote != 0 {
   if escaped { escaped = false; continue }
   if ch == '\\' { escaped = true; continue }
   if ch == quote { quote = 0 }
   continue
  }
  if ch == '\\' { i++; continue }
  if ch == '"' || ch == '\\'' { quote = ch; continue }
  if ch == '(' { depth++ }
  if ch == ')' { depth--; if depth < 0 { return "", "", false, false } }
  if ch == ',' && depth == 0 {
   return strings.TrimSpace(body[:i]), strings.TrimSpace(body[i+1:]), true, true
  }
 }
 if quote != 0 || depth != 0 { return "", "", false, false }
 return strings.TrimSpace(body), "", false, true
}

// resolveCSSVariables substitutes var() functions, including nested fallback
// expressions. The stack detects cycles across custom-property references.
func resolveCSSVariables(n *svgNode, raw string) (string, error) {
 return resolveCSSVariablesWithStack(n, raw, make(map[string]bool), 0)
}

func resolveCSSVariablesWithStack(n *svgNode, raw string, stack map[string]bool, depth int) (string, error) {
 if depth > 64 { return "", fmt.Errorf("CSS var() nesting limit exceeded") }
 var out strings.Builder
 out.Grow(len(raw))
 var quote byte
 for i := 0; i < len(raw); {
  ch := raw[i]
  if quote != 0 {
   out.WriteByte(ch)
   if ch == '\\' && i+1 < len(raw) { i++; out.WriteByte(raw[i])
   } else if ch == quote { quote = 0 }
   i++
   continue
  }
  if ch == '\\' {
   out.WriteByte(ch)
   if i+1 < len(raw) { i++; out.WriteByte(raw[i]) }
   i++
   continue
  }
  if ch == '"' || ch == '\\'' { quote = ch; out.WriteByte(ch); i++; continue }
  if i+4 <= len(raw) && strings.EqualFold(raw[i:i+4], "var(") {
   close, ok := cssVarFunctionEnd(raw, i+3)
   if !ok { return "", fmt.Errorf("malformed CSS var() function") }
   name, fallback, hasFallback, valid := cssVarArguments(raw[i+4:close])
   if !valid { return "", fmt.Errorf("invalid CSS var() argument") }
   name, valid = decodeCSSPropertyName(name)
   if !valid || !strings.HasPrefix(name, "--") || len(name) <= 2 {
    return "", fmt.Errorf("invalid CSS custom property name in var()")
   }
   replacement, exists := cssCustomPropertyValue(n, name)
   var resolved string
   if exists && !stack[name] {
    stack[name] = true
    resolvedValue, resolveErr := resolveCSSVariablesWithStack(n, replacement, stack, depth+1)
    delete(stack, name)
    if resolveErr != nil { exists = false } else { resolved = resolvedValue }
   } else { exists = false }
   if !exists {
    if !hasFallback { return "", fmt.Errorf("unresolved or cyclic CSS custom property %s", name) }
    resolvedFallback, fallbackErr := resolveCSSVariablesWithStack(n, fallback, stack, depth+1)
    if fallbackErr != nil { return "", fallbackErr }
    resolved = resolvedFallback
   }
   out.WriteString(resolved)
   i = close+1
   continue
  }
  out.WriteByte(ch)
  i++
 }
 if quote != 0 { return "", fmt.Errorf("unterminated CSS string while resolving var()") }
 return out.String(), nil
}

func parsePaintColor(value string,current color.Color) color.Color {
	if strings.EqualFold(strings.TrimSpace(value),"currentcolor") { return current }
	return parseColor(value)
}

// parseSVGPaintReference parses the SVG2 paint-server form
// "url(<local-fragment> [<color>|none]?)". The boolean reports whether the
// value is a syntactically valid paint-server declaration; a nil fallback is
// intentionally distinct from an invalid declaration because omitted/none
// fallback paints are transparent when the referenced server cannot resolve.
func parseSVGPaintReference(raw string, current color.Color) (reference string, fallback color.Color, valid bool) {
	target, rest, ok := parseCSSURLFunction(raw)
	if !ok {
		return "", nil, false
	}
	target = strings.TrimSpace(target)
	if target == "" || strings.ContainsAny(target, " \t\r\n\f") {
		return "", nil, false
	}
	// Local fragments are keyed by their fragment identifier. Preserve an
	// external/relative IRI as an unresolved reference so its explicit SVG2
	// fallback can still be used when external resource loading is unavailable.
	if strings.HasPrefix(target, "#") {
		decoded, valid := decodeSVGFragmentIdentifier(target[1:])
		if !valid {
			return "", nil, false
		}
		target = decoded
	}
	reference = target
	rest = strings.TrimSpace(rest)
	if rest == "" || strings.EqualFold(rest, "none") {
		return reference, nil, true
	}
	fallback = parsePaintColor(rest, current)
	if fallback == nil {
		return "", nil, false
	}
	return reference, fallback, true
}

// parseOpacity accepts the number and percentage forms defined for SVG/CSS
// opacity properties. Other values retain the caller's fallback.
func parseOpacity(raw string, fallback float64) float64 {
	value := strings.TrimSpace(raw)
	if strings.HasSuffix(value, "%") {
		percentage := strings.TrimSpace(strings.TrimSuffix(value, "%"))
		parsed, err := strconv.ParseFloat(percentage, 64)
		if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) {
			return fallback
		}
		return parsed / 100
	}
	return number(value, fallback)
}

func inheritedSVGStyleForNode(n *svgNode) svgStyle {
	chain := make([]*svgNode, 0, 8)
	for current := n; current != nil; current = current.parent {
		chain = append(chain, current)
	}
	style := svgStyle{fill: color.Black, currentColor: color.Black, visibility: "visible", strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1, lineCap: "butt", lineJoin: "miter", miterLimit: 4, fontSize: 16}
	for i := len(chain) - 1; i >= 0; i-- {
		style = styleFor(chain[i], style)
	}
	return style
}


func parseCSSAbsoluteLength(value string, fallback float64) float64 {
	value = strings.TrimSpace(strings.ToLower(value))
	for _, unit := range []struct { suffix string; scale float64 }{
		{"px",1}, {"in",96}, {"cm",96/2.54}, {"mm",96/25.4}, {"pt",96/72}, {"pc",16},
	} {
		if strings.HasSuffix(value, unit.suffix) {
			n, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value, unit.suffix)),64)
			if err != nil || !finiteMatrixValue(n*unit.scale) { return fallback }
			return n*unit.scale
		}
	}
	n, err := strconv.ParseFloat(value,64)
	if err != nil || !finiteMatrixValue(n) { return fallback }
	return n
}

func computedFontSize(raw string, parent float64) float64 {
	return computedFontSizeWithRoot(raw,parent,16)
}

func computedFontSizeWithRoot(raw string, parent, rootFontSize float64) float64 {
	value := strings.TrimSpace(strings.ToLower(raw))
	if parent <= 0 || !finiteMatrixValue(parent) { parent = 16 }
	if rootFontSize <= 0 || !finiteMatrixValue(rootFontSize) { rootFontSize = 16 }
	switch {
	case strings.HasSuffix(value,"rem"):
		n,err:=strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value,"rem")),64)
		if err==nil && finiteMatrixValue(n*rootFontSize) && n>=0 { return n*rootFontSize }
	case strings.HasSuffix(value,"em"):
		n,err:=strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value,"em")),64)
		if err==nil && finiteMatrixValue(n*parent) && n>=0 { return n*parent }
	case strings.HasSuffix(value,"ex"):
		n,err:=strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value,"ex")),64)
		if err==nil && finiteMatrixValue(n*parent*0.5) && n>=0 { return n*parent*0.5 }
	case strings.HasSuffix(value,"%"):
		n,err:=strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value,"%")),64)
		if err==nil && finiteMatrixValue(n*parent/100) && n>=0 { return n*parent/100 }
	case value=="larger": return parent*1.2
	case value=="smaller": return parent/1.2
	default:
		if n:=parseCSSAbsoluteLength(value,math.NaN()); finiteMatrixValue(n) && n>=0 { return n }
	}
	return parent
}

// rootComputedFontSize returns the root element's computed font size. A rem
// used on the root itself resolves against the initial 16px root size.
func rootComputedFontSize(n *svgNode) float64 {
	root:=n
	for root!=nil && root.parent!=nil { root=root.parent }
	if root==nil { return 16 }
	value,ok:=styleProperty(root,"font-size")
	if !ok || strings.EqualFold(value,"initial") { return 16 }
	if strings.EqualFold(value,"inherit") || strings.EqualFold(value,"unset") { return 16 }
	return computedFontSizeWithRoot(value,16,16)
}

func styleFor(n *svgNode, parent svgStyle) svgStyle {
	s := parent
	// opacity is a non-inherited compositing property. Group opacity is
	// applied when the group is composited, not copied into each descendant.
	s.opacity = 1
	if s.fontSize <= 0 || !finiteMatrixValue(s.fontSize) { s.fontSize = 16 }
	s.nonScalingStroke = false
	property := func(key string) (string, bool) { return styleProperty(n,key) }
	if value, ok := property("font-size"); ok { if strings.EqualFold(value,"initial") { s.fontSize=16 } else if !strings.EqualFold(value,"inherit") && !strings.EqualFold(value,"unset") { s.fontSize=computedFontSizeWithRoot(value,parent.fontSize,rootComputedFontSize(n)) } }
	s.markerStart = computedMarkerProperty(n, "marker-start", parent.markerStart, parent.customPropertyFallback)
	s.markerMid = computedMarkerProperty(n, "marker-mid", parent.markerMid, parent.customPropertyFallback)
	s.markerEnd = computedMarkerProperty(n, "marker-end", parent.markerEnd, parent.customPropertyFallback)
	if value, ok := property("color"); ok {
		if strings.EqualFold(value, "initial") { s.currentColor = color.Black
		} else if !strings.EqualFold(value, "inherit") && !strings.EqualFold(value, "unset") {
			if parsed := parseColor(value); parsed != nil { s.currentColor = parsed }
		}
	}
	if v, ok := property("fill"); ok {
		if resolved, valid := resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, v, 0); valid { v = resolved } else { v = "unset" }
		switch {
		case strings.EqualFold(v, "context-fill"):
			s.fill, s.fillRef = parent.contextFill, parent.contextFillRef
			s.fillPaintContext, s.fillPaintBounds, s.fillPaintTransform, s.fillPaintUserTransform = true, parent.contextFillBounds, parent.contextFillTransform, parent.contextFillUserTransform
		case strings.EqualFold(v, "context-stroke"):
			s.fill, s.fillRef = parent.contextStroke, parent.contextStrokeRef
			s.fillPaintContext, s.fillPaintBounds, s.fillPaintTransform, s.fillPaintUserTransform = true, parent.contextStrokeBounds, parent.contextStrokeTransform, parent.contextStrokeUserTransform
		case strings.EqualFold(v, "inherit"), strings.EqualFold(v, "unset"):
			s.fill, s.fillRef = parent.fill, parent.fillRef
			s.fillPaintContext, s.fillPaintBounds, s.fillPaintTransform, s.fillPaintUserTransform = parent.fillPaintContext, parent.fillPaintBounds, parent.fillPaintTransform, parent.fillPaintUserTransform
		case strings.EqualFold(v, "initial"):
			s.fill, s.fillRef = color.Black, ""
			s.fillPaintContext = false
		default:
			s.fillPaintContext = false
			if reference, fallback, valid := parseSVGPaintReference(v, s.currentColor); valid {
				s.fillRef, s.fill = reference, fallback
			} else if reference := parseGradientReference(v); reference != "" {
				s.fillRef, s.fill = reference, nil
			} else if parsed := parsePaintColor(v, s.currentColor); parsed != nil || strings.EqualFold(strings.TrimSpace(v), "none") {
				s.fillRef, s.fill = "", parsed
			}
		}
	}
	if v, ok := property("stroke"); ok {
		if resolved, valid := resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, v, 0); valid { v = resolved } else { v = "unset" }
		switch {
		case strings.EqualFold(v, "context-fill"):
			s.stroke, s.strokeRef = parent.contextFill, parent.contextFillRef
			s.strokePaintContext, s.strokePaintBounds, s.strokePaintTransform, s.strokePaintUserTransform = true, parent.contextFillBounds, parent.contextFillTransform, parent.contextFillUserTransform
		case strings.EqualFold(v, "context-stroke"):
			s.stroke, s.strokeRef = parent.contextStroke, parent.contextStrokeRef
			s.strokePaintContext, s.strokePaintBounds, s.strokePaintTransform, s.strokePaintUserTransform = true, parent.contextStrokeBounds, parent.contextStrokeTransform, parent.contextStrokeUserTransform
		case strings.EqualFold(v, "inherit"), strings.EqualFold(v, "unset"):
			s.stroke, s.strokeRef = parent.stroke, parent.strokeRef
			s.strokePaintContext, s.strokePaintBounds, s.strokePaintTransform, s.strokePaintUserTransform = parent.strokePaintContext, parent.strokePaintBounds, parent.strokePaintTransform, parent.strokePaintUserTransform
		case strings.EqualFold(v, "initial"):
			s.stroke, s.strokeRef = nil, ""
			s.strokePaintContext = false
		default:
			s.strokePaintContext = false
			if reference, fallback, valid := parseSVGPaintReference(v, s.currentColor); valid {
				s.strokeRef, s.stroke = reference, fallback
			} else if reference := parseGradientReference(v); reference != "" {
				s.strokeRef, s.stroke = reference, nil
			} else if parsed := parsePaintColor(v, s.currentColor); parsed != nil || strings.EqualFold(strings.TrimSpace(v), "none") {
				s.strokeRef, s.stroke = "", parsed
			}
		}
	}
	if v, ok := property("vector-effect"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "non-scaling-stroke": s.nonScalingStroke = true
		case "inherit": s.nonScalingStroke = parent.nonScalingStroke
		case "none", "initial", "unset", "revert", "revert-layer": s.nonScalingStroke = false
		default: s.nonScalingStroke = false
		}
	}
	if v, ok := property("stroke-width"); ok {
		if strings.EqualFold(v, "initial") { s.strokeWidth = 1
		} else if !strings.EqualFold(v, "inherit") && !strings.EqualFold(v, "unset") { s.strokeWidth = number(v, 1) }
	}
	if v, ok := property("opacity"); ok {
		if strings.EqualFold(v, "inherit") { s.opacity = parent.opacity
		} else if strings.EqualFold(v, "initial") || strings.EqualFold(v, "unset") { s.opacity = 1
		} else { s.opacity = parseOpacity(v, 1) }
	}
	if v, ok := property("fill-opacity"); ok {
		if strings.EqualFold(v, "initial") { s.fillOpacity = 1
		} else if !strings.EqualFold(v, "inherit") && !strings.EqualFold(v, "unset") { s.fillOpacity = parseOpacity(v, 1) }
	}
	if v, ok := property("stroke-opacity"); ok {
		if strings.EqualFold(v, "initial") { s.strokeOpacity = 1
		} else if !strings.EqualFold(v, "inherit") && !strings.EqualFold(v, "unset") { s.strokeOpacity = parseOpacity(v, 1) }
	}
	if v, ok := property("fill-rule"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "initial": s.fillRule = "nonzero"
		case "inherit", "unset": s.fillRule = parent.fillRule
		default: s.fillRule = v
		}
	}
	if v, ok := property("clip-rule"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "initial": s.clipRule = "nonzero"
		case "inherit", "unset": s.clipRule = parent.clipRule
		default: s.clipRule = v
		}
	}
	// In a clipping context, clip-rule controls the fill algorithm for this
	// geometry node. Keep it separate for ordinary SVG painting.
	if s.clipGeometry && s.clipRule != "" { s.fillRule = s.clipRule }
	if v, ok := property("stroke-linecap"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "initial": s.lineCap = "butt"
		case "inherit", "unset": s.lineCap = parent.lineCap
		default: s.lineCap = v
		}
	}
	if v, ok := property("stroke-linejoin"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "initial": s.lineJoin = "miter"
		case "inherit", "unset": s.lineJoin = parent.lineJoin
		default: s.lineJoin = v
		}
	}
	if v, ok := property("stroke-miterlimit"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "initial": s.miterLimit = 4
		case "inherit", "unset": s.miterLimit = parent.miterLimit
		default: s.miterLimit = number(v, 4)
		}
	}
	if v, ok := property("stroke-dasharray"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "initial": s.dashArray = nil
		case "inherit", "unset": s.dashArray = append([]float64(nil), parent.dashArray...)
		default: s.dashArray = parseDashArray(v)
		}
	}
	if v, ok := property("stroke-dashoffset"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "initial": s.dashOffset = 0
		case "inherit", "unset": s.dashOffset = parent.dashOffset
		default: s.dashOffset = number(v, 0)
		}
	}
	if v, ok := property("visibility"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "initial": s.visibility = "visible"
		case "inherit", "unset": s.visibility = parent.visibility
		default: s.visibility = v
		}
	}
	if v, ok := property("color-interpolation-filters"); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "initial":
			s.colorInterpolationFilters = "linearRGB"
		case "inherit", "unset":
			s.colorInterpolationFilters = parent.colorInterpolationFilters
		default:
			s.colorInterpolationFilters = strings.TrimSpace(v)
		}
	}
	return s
}
func nodeProperty(n *svgNode,key string) string {
	value,_:=styleProperty(n,key)
	return strings.TrimSpace(value)
}

func withOpacity(c color.Color, opacity float64) color.Color {
	if c==nil { return nil }; if opacity<0 {opacity=0}; if opacity>1 {opacity=1}
	n:=color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A=uint8(float64(n.A)*opacity+0.5)
	return n
}
func blend(dst *image.RGBA,x,y int,c color.Color) {
	if c==nil || !image.Pt(x,y).In(dst.Bounds()) {return}
	sr,sg,sb,sa:=c.RGBA()
	if sa==0{return}
	i:=dst.PixOffset(x,y)
	inv:=uint32(65535)-sa
	dr,dg,db,da:=uint32(dst.Pix[i]),uint32(dst.Pix[i+1]),uint32(dst.Pix[i+2]),uint32(dst.Pix[i+3])
	dst.Pix[i]=uint8((sr+dr*257*inv/65535+128)/257)
	dst.Pix[i+1]=uint8((sg+dg*257*inv/65535+128)/257)
	dst.Pix[i+2]=uint8((sb+db*257*inv/65535+128)/257)
	dst.Pix[i+3]=uint8((sa+da*257*inv/65535+128)/257)
}
func fillRect(dst *image.RGBA,x0,y0,x1,y1 int,c color.Color) {
	if c==nil{return}; r:=image.Rect(x0,y0,x1,y1).Intersect(dst.Bounds())
	for y:=r.Min.Y;y<r.Max.Y;y++ { for x:=r.Min.X;x<r.Max.X;x++ { blend(dst,x,y,c) } }
}
func fillCircle(dst *image.RGBA,cx,cy,rx,ry float64,c color.Color) {
	if c==nil||rx<=0||ry<=0{return}
	x0:=max(dst.Bounds().Min.X,int(math.Floor(cx-rx-1)));x1:=min(dst.Bounds().Max.X-1,int(math.Ceil(cx+rx+1)))
	y0:=max(dst.Bounds().Min.Y,int(math.Floor(cy-ry-1)));y1:=min(dst.Bounds().Max.Y-1,int(math.Ceil(cy+ry+1)))
	const samples=4
	const total=samples*samples
	for y:=y0;y<=y1;y++{for x:=x0;x<=x1;x++{hits:=0
		for sy:=0;sy<samples;sy++{py:=(float64(y)+(float64(sy)+0.5)/samples-cy)/ry
			for sx:=0;sx<samples;sx++{px:=(float64(x)+(float64(sx)+0.5)/samples-cx)/rx;if px*px+py*py<=1{hits++}}
		}
		if hits>0{blendCoverage(dst,x,y,c,float64(hits)/total)}
	}}
}

func fillPolygon(dst *image.RGBA, pts []image.Point, c color.Color) {
	if c==nil||len(pts)<3{return}
	minX,maxX:=pts[0].X,pts[0].X
	minY,maxY:=pts[0].Y,pts[0].Y
	for _,p:=range pts[1:]{if p.X<minX{minX=p.X};if p.X>maxX{maxX=p.X};if p.Y<minY{minY=p.Y};if p.Y>maxY{maxY=p.Y}}
	minX=max(minX,dst.Bounds().Min.X);maxX=min(maxX,dst.Bounds().Max.X-1)
	minY=max(minY,dst.Bounds().Min.Y);maxY=min(maxY,dst.Bounds().Max.Y-1)
	const samples=4
	const total=samples*samples
	for y:=minY;y<=maxY;y++{for x:=minX;x<=maxX;x++{
		hits:=0
		for sy:=0;sy<samples;sy++{py:=float64(y)+(float64(sy)+0.5)/samples
			for sx:=0;sx<samples;sx++{px:=float64(x)+(float64(sx)+0.5)/samples;inside:=false
				for i,a:=range pts{b:=pts[(i+1)%len(pts)];if (float64(a.Y)>py)!=(float64(b.Y)>py){cross:=float64(b.X-a.X)*(py-float64(a.Y))/float64(b.Y-a.Y)+float64(a.X);if px<cross{inside=!inside}}}
				if inside{hits++}
			}
		}
		if hits>0{blendCoverage(dst,x,y,c,float64(hits)/total)}
	}}
}

func blendCoverage(dst *image.RGBA,x,y int,c color.Color,coverage float64) {
	if c==nil||coverage<=0||!image.Pt(x,y).In(dst.Bounds()){return}
	n:=color.NRGBAModel.Convert(c).(color.NRGBA)
	n.A=uint8(float64(n.A)*math.Min(1,coverage)+0.5)
	blend(dst,x,y,n)
}

func fillFloatSubpaths(dst *image.RGBA, paths [][]pathPoint, c color.Color, rule string) {
 if c == nil { return }
 minX,minY := float64(dst.Bounds().Max.X),float64(dst.Bounds().Max.Y)
 maxX,maxY := float64(dst.Bounds().Min.X),float64(dst.Bounds().Min.Y)
 for _, pts := range paths { for _, p := range pts { minX=math.Min(minX,p.x); maxX=math.Max(maxX,p.x); minY=math.Min(minY,p.y); maxY=math.Max(maxY,p.y) } }
 x0:=max(dst.Bounds().Min.X,int(math.Floor(minX))); x1:=min(dst.Bounds().Max.X-1,int(math.Ceil(maxX)))
 y0:=max(dst.Bounds().Min.Y,int(math.Floor(minY))); y1:=min(dst.Bounds().Max.Y-1,int(math.Ceil(maxY)))
 const samples=4
 const total=samples*samples
 for y:=y0;y<=y1;y++ { for x:=x0;x<=x1;x++ { hits:=0
  for sy:=0;sy<samples;sy++ { py:=float64(y)+(float64(sy)+0.5)/samples
   for sx:=0;sx<samples;sx++ { px:=float64(x)+(float64(sx)+0.5)/samples; winding:=0; crossings:=0
    for _,pts:=range paths { if len(pts)<2 {continue}; for i,a:=range pts { b:=pts[(i+1)%len(pts)]; if (a.y>py)==(b.y>py) {continue}; ix:=a.x+(py-a.y)*(b.x-a.x)/(b.y-a.y); if ix>px {crossings++;if b.y>a.y {winding++} else {winding--}} } }
    inside:=winding!=0; if rule=="evenodd" {inside=crossings%2==1}; if inside {hits++}
   }
  }
  if hits>0 {blendCoverage(dst,x,y,c,float64(hits)/total)}
 } }
}

func fillSubpaths(dst *image.RGBA,paths [][]image.Point,c color.Color,rule string) {
	if c==nil{return}
	minX,minY:=dst.Bounds().Max.X,dst.Bounds().Max.Y
	maxX,maxY:=dst.Bounds().Min.X-1,dst.Bounds().Min.Y-1
	for _,pts:=range paths{for _,p:=range pts{if p.X<minX{minX=p.X};if p.X>maxX{maxX=p.X};if p.Y<minY{minY=p.Y};if p.Y>maxY{maxY=p.Y}}}
	minX=max(minX,dst.Bounds().Min.X);maxX=min(maxX,dst.Bounds().Max.X-1)	minY=max(minY,dst.Bounds().Min.Y);maxY=min(maxY,dst.Bounds().Max.Y-1)
	const samples=4
	const total=samples*samples
	for y:=minY;y<=maxY;y++{for x:=minX;x<=maxX;x++{hits:=0
		for sy:=0;sy<samples;sy++{py:=float64(y)+(float64(sy)+0.5)/samples			for sx:=0;sx<samples;sx++{px:=float64(x)+(float64(sx)+0.5)/samples;winding:=0;crossings:=0
				for _,pts:=range paths{if len(pts)<2{continue};for i,a:=range pts{b:=pts[(i+1)%len(pts)];ay,by:=float64(a.Y),float64(b.Y);if (ay>py)==(by>py){continue};ix:=float64(a.X)+(py-ay)*float64(b.X-a.X)/(by-ay);if ix>px{crossings++;if by>ay{winding++}else{winding--}}}}
				inside:=winding!=0;if rule=="evenodd"{inside=crossings%2==1};if inside{hits++}
			}
		}
		if hits>0{blendCoverage(dst,x,y,c,float64(hits)/total)}
	}}
}

func drawLine(dst *image.RGBA,x0,y0,x1,y1 int,c color.Color,width float64) { drawStrokeSegment(dst,float64(x0),float64(y0),float64(x1),float64(y1),c,width,"round") }
func drawStrokeSegment(dst *image.RGBA,x0,y0,x1,y1 float64,c color.Color,width float64,capStyle string) {
	if c==nil||width<=0{return}
	dx,dy:=x1-x0,y1-y0;length:=math.Hypot(dx,dy);radius:=width/2
	if length==0{if capStyle=="round"{fillCircle(dst,x0,y0,radius,radius,c)};return}
	ux,uy:=dx/length,dy/length
	extend:=0.0;if capStyle=="square"{extend=radius}
	minX:=max(dst.Bounds().Min.X,int(math.Floor(math.Min(x0,x1)-radius-extend-1)));maxX:=min(dst.Bounds().Max.X-1,int(math.Ceil(math.Max(x0,x1)+radius+extend+1)))
	minY:=max(dst.Bounds().Min.Y,int(math.Floor(math.Min(y0,y1)-radius-extend-1)));maxY:=min(dst.Bounds().Max.Y-1,int(math.Ceil(math.Max(y0,y1)+radius+extend+1)))
	const samples=4
	const total=samples*samples
	for y:=minY;y<=maxY;y++{for x:=minX;x<=maxX;x++{hits:=0
		for sy:=0;sy<samples;sy++{py:=float64(y)+(float64(sy)+0.5)/samples
			for sx:=0;sx<samples;sx++{px:=float64(x)+(float64(sx)+0.5)/samples;rx,ry:=px-x0,py-y0;along:=rx*ux+ry*uy;perp:=math.Abs(rx*uy-ry*ux);inside:=false
				if capStyle=="round"{if along<0{inside=math.Hypot(rx,ry)<=radius}else if along>length{inside=math.Hypot(px-x1,py-y1)<=radius}else{inside=perp<=radius}
				}else if capStyle=="square"{inside=along>=-radius&&along<=length+radius&&perp<=radius
				}else{inside=along>=0&&along<=length&&perp<=radius}
				if inside{hits++}
			}
		}
		if hits>0{blendCoverage(dst,x,y,c,float64(hits)/total)}
	}}
}

func parsePoints(s string) []image.Point {
	f:=strings.FieldsFunc(strings.TrimSpace(s),func(r rune)bool{return r==','||r==' '||r=='\n'||r=='\t'||r=='\r'})
	out:=make([]image.Point,0,len(f)/2); for i:=0;i+1<len(f);i+=2 {x,e1:=strconv.ParseFloat(f[i],64);y,e2:=strconv.ParseFloat(f[i+1],64);if e1==nil&&e2==nil{out=append(out,image.Pt(int(math.Round(x)),int(math.Round(y))))}}
	return out
}

const (
	maxSVGDashArrayValues = 4096
	// maxSVGDashSegments bounds work and output allocation when a tiny dash
	// pattern is applied to extremely long SVG geometry.
	maxSVGDashSegments = 1 << 16
)

func parseDashArray(raw string) []float64 {
 raw=strings.TrimSpace(raw);if raw==""||raw=="none"{return nil}
 out:=make([]float64,0,min(len(raw)/2+1,maxSVGDashArrayValues))
 sum:=0.0
 for i:=0;i<len(raw); {
  for i<len(raw)&&(raw[i]==','||raw[i]==' '||raw[i]=='\n'||raw[i]=='\t'||raw[i]=='\r'){i++}
  if i>=len(raw){break}
  start:=i
  for i<len(raw)&&raw[i]!=','&&raw[i]!=' '&&raw[i]!='\n'&&raw[i]!='\t'&&raw[i]!='\r'{i++}
  if len(out)>=maxSVGDashArrayValues{return nil}
  v,err:=strconv.ParseFloat(raw[start:i],64)
  if err!=nil||v<0||math.IsNaN(v)||math.IsInf(v,0){return nil}
  sum+=v
  if math.IsInf(sum,0)||math.IsNaN(sum){return nil}
  out=append(out,v)
 }
 if len(out)==0{return nil}
 if len(out)%2==1 {
  if len(out)>maxSVGDashArrayValues/2{return nil}
  out=append(out,out...)
  sum*=2
 }
 if sum<=0||math.IsInf(sum,0)||math.IsNaN(sum){return nil}
 return out
}


func drawStrokeCap(dst *image.RGBA,end,adjacent image.Point,c color.Color,width float64,style string) {
 if style=="round"{fillCircle(dst,float64(end.X),float64(end.Y),width/2,width/2,c);return}
 if style!="square"{return}
 dx,dy:=float64(end.X-adjacent.X),float64(end.Y-adjacent.Y);length:=math.Hypot(dx,dy);if length==0{return};ux,uy:=dx/length,dy/length;r:=width/2
 ex,ey:=float64(end.X)+ux*r,float64(end.Y)+uy*r
 nx,ny:=-uy*r,ux*r
 pts:=[]image.Point{image.Pt(int(math.Round(float64(end.X)+nx)),int(math.Round(float64(end.Y)+ny))),image.Pt(int(math.Round(ex+nx)),int(math.Round(ey+ny))),image.Pt(int(math.Round(ex-nx)),int(math.Round(ey-ny))),image.Pt(int(math.Round(float64(end.X)-nx)),int(math.Round(float64(end.Y)-ny)))}
 fillPolygon(dst,pts,c)
}

func drawStrokeJoin(dst *image.RGBA,prev,vertex,next image.Point,c color.Color,width float64,join string,miterLimit float64) {
 if c==nil||width<=0{return}
 ax,ay:=float64(vertex.X-prev.X),float64(vertex.Y-prev.Y);bx,by:=float64(next.X-vertex.X),float64(next.Y-vertex.Y)
 al,bl:=math.Hypot(ax,ay),math.Hypot(bx,by);if al==0||bl==0{return};ax/=al;ay/=al;bx/=bl;by/=bl
 cross:=ax*by-ay*bx;if math.Abs(cross)<1e-9{return}
 r:=width/2;side:=1.0;if cross>0{side=-1}
 n1x,n1y:=side*-ay,side*ax;n2x,n2y:=side*-by,side*bx
 vx,vy:=float64(vertex.X),float64(vertex.Y)
 p1:=pathPoint{vx+n1x*r,vy+n1y*r};p2:=pathPoint{vx+n2x*r,vy+n2y*r}
 if join=="round"{fillCircle(dst,vx,vy,r,r,c);return}
 pts:=[]image.Point{vertex,image.Pt(int(math.Round(p1.x)),int(math.Round(p1.y))),image.Pt(int(math.Round(p2.x)),int(math.Round(p2.y)))}
 if join=="miter"{dx,dy:=p2.x-p1.x,p2.y-p1.y;t:=(dx*by-dy*bx)/cross;mx,my:=p1.x+ax*t,p1.y+ay*t;limit:=miterLimit;if limit<=0{limit=4};if math.Hypot(mx-vx,my-vy)<=limit*r{pts=[]image.Point{pts[1],image.Pt(int(math.Round(mx)),int(math.Round(my))),pts[2],vertex}}}
 fillPolygon(dst,pts,c)
}

func fillFloatPolygon(dst *image.RGBA,pts []pathPoint,c color.Color) {
 if len(pts)<3{return}
 fillFloatSubpaths(dst,[][]pathPoint{pts},c,"nonzero")
}

func drawFloatStrokeCap(dst *image.RGBA,end,adjacent pathPoint,c color.Color,width float64,style string) {
 if style=="round"{fillCircle(dst,end.x,end.y,width/2,width/2,c);return}
 if style!="square"{return}
 dx,dy:=end.x-adjacent.x,end.y-adjacent.y;length:=math.Hypot(dx,dy);if length==0{return}
 ux,uy:=dx/length,dy/length;r:=width/2
 ex,ey:=end.x+ux*r,end.y+uy*r;nx,ny:=-uy*r,ux*r
 fillFloatPolygon(dst,[]pathPoint{{end.x+nx,end.y+ny},{ex+nx,ey+ny},{ex-nx,ey-ny},{end.x-nx,end.y-ny}},c)
}

func parseFloatPoints(raw string) []pathPoint {
 fields:=strings.FieldsFunc(strings.TrimSpace(raw),func(r rune)bool{return r==','||r==' '||r=='\n'||r=='\t'||r=='\r'})
 out:=make([]pathPoint,0,len(fields)/2)
 for i:=0;i+1<len(fields);i+=2{x,e1:=strconv.ParseFloat(fields[i],64);y,e2:=strconv.ParseFloat(fields[i+1],64);if e1==nil&&e2==nil&&!math.IsNaN(x)&&!math.IsNaN(y)&&!math.IsInf(x,0)&&!math.IsInf(y,0){out=append(out,pathPoint{x,y})}}
 return out
}

func adaptiveEllipseSegments(rx,ry float64,m matrix) int {
 radius:=math.Max(math.Abs(rx),math.Abs(ry))*matrixMaxScale(m)
 if radius<=0.25||math.IsNaN(radius)||math.IsInf(radius,0){return 12}
 // Bound the transformed circle's sagitta to a quarter output pixel.
 angle:=math.Acos(math.Max(-1,math.Min(1,1-0.25/radius)))
 if angle<=0||math.IsNaN(angle){return 4096}
 n:=int(math.Ceil(math.Pi/angle))
 return min(4096,max(12,n))
}

func ellipseFloatPolygon(cx,cy,rx,ry float64,m matrix,segments int) []pathPoint {
 if segments<=0{segments=adaptiveEllipseSegments(rx,ry,m)}
 if segments<12{segments=12}
 out:=make([]pathPoint,segments)
 for i:=0;i<segments;i++{a:=2*math.Pi*float64(i)/float64(segments);x,y:=m.point(cx+rx*math.Cos(a),cy+ry*math.Sin(a));out[i]=pathPoint{x,y}}
 return out
}

func drawFloatStrokeJoin(dst *image.RGBA,prev,vertex,next pathPoint,c color.Color,width float64,join string,miterLimit float64) {
 if c==nil||width<=0||math.IsNaN(width)||math.IsInf(width,0){return}
 ax,ay:=vertex.x-prev.x,vertex.y-prev.y;bx,by:=next.x-vertex.x,next.y-vertex.y
 al,bl:=math.Hypot(ax,ay),math.Hypot(bx,by);if al==0||bl==0||math.IsInf(al,0)||math.IsInf(bl,0){return};ax/=al;ay/=al;bx/=bl;by/=bl
 cross:=ax*by-ay*bx;if math.Abs(cross)<1e-9{return};side:=1.0;if cross>0{side=-1};r:=width/2
 p1:=pathPoint{vertex.x+side*-ay*r,vertex.y+side*ax*r};p2:=pathPoint{vertex.x+side*-by*r,vertex.y+side*bx*r}
 if join=="round"{fillCircle(dst,vertex.x,vertex.y,r,r,c);return}
 pts:=[]pathPoint{vertex,p1,p2}
 if join=="miter"{if miter,ok:=strokeMiterPoint(vertex,p1,p2,ax,ay,bx,by,r,miterLimit);ok{pts=[]pathPoint{p1,miter,p2}}}
 fillFloatPolygon(dst,pts,c)
}

// strokeMiterPoint returns the intersection of the two offset edge lines only
// when every intermediate value is finite and the miter remains within the
// SVG miter limit. An unstable or excessively long miter falls back to bevel.
func strokeMiterPoint(vertex,p1,p2 pathPoint,ax,ay,bx,by,r,limit float64)(pathPoint,bool){
 if r<=0||math.IsNaN(r)||math.IsInf(r,0)||math.IsNaN(limit)||math.IsInf(limit,0){return pathPoint{},false}
 if limit<=0{limit=4}
 cross:=ax*by-ay*bx
 if math.Abs(cross)<1e-12{return pathPoint{},false}
 dx,dy:=p2.x-p1.x,p2.y-p1.y
 t:=(dx*by-dy*bx)/cross
 if math.IsNaN(t)||math.IsInf(t,0){return pathPoint{},false}
 mx,my:=p1.x+ax*t,p1.y+ay*t
 if math.IsNaN(mx)||math.IsInf(mx,0)||math.IsNaN(my)||math.IsInf(my,0){return pathPoint{},false}
 distance:=math.Hypot(mx-vertex.x,my-vertex.y)
 if math.IsNaN(distance)||math.IsInf(distance,0)||distance/r>limit{return pathPoint{},false}
 return pathPoint{mx,my},true
}

func affineStrokePolygon(dst *image.RGBA, pts []pathPoint, closed bool, col color.Color, width float64, style svgStyle, m matrix) {
 if col==nil || width<=0 || len(pts)<2 { return }
 if len(style.dashArray)>0 {
  runs:=splitDashRuns(pts,closed,style.dashArray,style.dashOffset)
  solid:=style; solid.dashArray=nil; solid.dashOffset=0
  for _,run:=range runs {
   runClosed:=closed&&len(runs)==1&&len(run)>2&&run[0]==run[len(run)-1]
   affineStrokeSolid(dst,run,runClosed,func(_, _ float64) color.Color { return col },width,solid,m)
  }
  return
 }
 affineStrokeSolid(dst,pts,closed,func(_, _ float64) color.Color { return col },width,style,m)
}

func affineStrokePaintPolygon(dst *image.RGBA, pts []pathPoint, closed bool, paint svgPaint, bounds floatBounds, opacity,width float64, style svgStyle, m matrix) {
	if paint==nil || width<=0 || len(pts)==0 || (len(pts)<2 && !closed) { return }
	sample:=func(x,y float64) color.Color { return withOpacity(paint.colorAt(x,y,bounds,m),opacity) }
	if style.nonScalingStroke {
		hostPoints:=transformFloatPoints(pts,m)
		hostStyle:=style
		if len(hostStyle.dashArray)>0 {
			runs:=splitDashRuns(hostPoints,closed,hostStyle.dashArray,hostStyle.dashOffset)
			hostStyle.dashArray=nil
			hostStyle.dashOffset=0
			for _,run:=range runs {
				runClosed:=closed&&len(runs)==1&&len(run)>2&&run[0]==run[len(run)-1]
				affineStrokeSolid(dst,run,runClosed,sample,width,hostStyle,identity())
			}
			return
		}
		affineStrokeSolid(dst,hostPoints,closed,sample,width,hostStyle,identity())
		return
	}
	if len(style.dashArray)>0 {
		runs:=splitDashRuns(pts,closed,style.dashArray,style.dashOffset)
		solid:=style;solid.dashArray=nil;solid.dashOffset=0
		for _,run:=range runs {
			runClosed:=closed&&len(runs)==1&&len(run)>2&&run[0]==run[len(run)-1]
			affineStrokeSolid(dst,run,runClosed,sample,width,solid,m)
		}
		return
	}
	affineStrokeSolid(dst,pts,closed,sample,width,style,m)
}

func resolveStrokeSVGPaint(style svgStyle, gradients map[string]*svgGradient, patterns map[string]*svgPattern) svgPaint {
	fillStyle:=style
	fillStyle.fill=style.stroke
	fillStyle.fillRef=style.strokeRef
	fillStyle.fillPaintContext=style.strokePaintContext
	fillStyle.fillPaintBounds=style.strokePaintBounds
	fillStyle.fillPaintTransform=style.strokePaintTransform
	fillStyle.fillPaintUserTransform=style.strokePaintUserTransform
	return resolveSVGPaint(fillStyle,gradients,patterns)
}

func splitDashRuns(pts []pathPoint,closed bool,pattern []float64,offset float64) [][]pathPoint {
 if len(pts)<2||len(pattern)==0||math.IsNaN(offset)||math.IsInf(offset,0){return nil}
 for _, p := range pts {
  if math.IsNaN(p.x)||math.IsInf(p.x,0)||math.IsNaN(p.y)||math.IsInf(p.y,0){return nil}
 }
 dash:=append([]float64(nil),pattern...)
 if len(dash)%2==1{dash=append(dash,pattern...)}
 total:=0.0
 for _,v:=range dash{
  if v<0||math.IsNaN(v)||math.IsInf(v,0){return nil}
  total+=v
  if math.IsInf(total,0)||math.IsNaN(total){return nil}
 }
 if total<=0{return nil}
 phase:=math.Mod(offset,total);if phase<0{phase+=total}
 idx:=0
 for phase>=dash[idx]&&dash[idx]>0{phase-=dash[idx];idx=(idx+1)%len(dash)}
 remain:=dash[idx]-phase;on:=idx%2==0
 path:=append([]pathPoint(nil),pts...)
 if closed&&path[0]!=path[len(path)-1]{path=append(path,path[0])}
 var runs [][]pathPoint;var current []pathPoint
 segments := 0
 advance:=func(){for tries:=0;tries<len(dash)*2;tries++{idx=(idx+1)%len(dash);remain=dash[idx];on=idx%2==0;if remain>0{return}};remain=math.Inf(1)}
 for i:=0;i+1<len(path);i++{
  a,b:=path[i],path[i+1];dx,dy:=b.x-a.x,b.y-a.y
  if math.IsInf(dx,0)||math.IsInf(dy,0)||math.IsNaN(dx)||math.IsNaN(dy){return nil}  length:=math.Hypot(dx,dy);if math.IsNaN(length)||math.IsInf(length,0){return nil};if length==0{continue};pos:=0.0
  for pos<length{
   if remain<=0{if on&&len(current)>1{runs=append(runs,current);current=nil};advance();continue}
   segments++
   if segments>maxSVGDashSegments{return nil}
   step:=math.Min(remain,length-pos)   nextPos:=pos+step
   // Floating-point addition can stop advancing when a tiny dash is applied
   // to a path whose accumulated distance is much larger. Reject instead of
   // spinning forever or allocating an unbounded number of dash fragments.
   if !(nextPos>pos){return nil}
   t0,t1:=pos/length,nextPos/length
   p0:=a
   if pos>0{p0=pathPoint{a.x+dx*t0,a.y+dy*t0}}
   p1:=b
   if nextPos<length{p1=pathPoint{a.x+dx*t1,a.y+dy*t1}}
   if on{if len(current)==0{current=[]pathPoint{p0}} else if current[len(current)-1] != p0{current=append(current,p0)};current=append(current,p1)}
   pos=nextPos;remain-=step
  }
 }
 if on&&len(current)>1{runs=append(runs,current)}
 if closed&&len(runs)>1{
  first,last:=runs[0],runs[len(runs)-1]
  if first[0] == last[len(last)-1]{
   merged:=append(append([]pathPoint(nil),last...),first[1:]...)
   runs[0]=merged;runs=runs[:len(runs)-1]
  }
 }
 return runs
}

func affineStrokeSolid(dst *image.RGBA,pts []pathPoint,closed bool,sample func(x,y float64) color.Color,width float64,style svgStyle,m matrix) {
 if dst==nil||sample==nil||width<=0||math.IsNaN(width)||math.IsInf(width,0){return}
 path:=append([]pathPoint(nil),pts...)
 for _,p:=range path{if math.IsNaN(p.x)||math.IsInf(p.x,0)||math.IsNaN(p.y)||math.IsInf(p.y,0){return}}
 if len(path)==0 || (len(path)<2 && !closed){return}
 if closed&&path[0]!=path[len(path)-1]{path=append(path,path[0])}
 r:=width/2
 // A wholly zero-length subpath is still stroked for round and square
 // caps. Its effective tangent is the positive x-axis (SVG 2 §9.4).
 allZero:=true
 for i:=1;i<len(path);i++ { if path[i]!=path[0] { allZero=false; break } }
 if allZero {
  var poly []pathPoint
  switch style.lineCap {
  case "round":
   poly=ellipseFloatPolygon(path[0].x,path[0].y,r,r,identity(),adaptiveEllipseSegments(r,r,m))
  case "square":
   x,y:=path[0].x,path[0].y
   poly=[]pathPoint{{x-r,y-r},{x+r,y-r},{x+r,y+r},{x-r,y+r}}
  default:
   return
  }
  fillFloatPolygonUnionPaint(dst,[][]pathPoint{transformFloatPoints(poly,m)},sample)
  return
 }
 polys:=make([][]pathPoint,0,len(path)*3)
 for i:=0;i+1<len(path);i++{
  a,b:=path[i],path[i+1];dx,dy:=b.x-a.x,b.y-a.y;length:=math.Hypot(dx,dy);if length==0{continue}
  nx,ny:=-dy/length*r,dx/length*r
  polys=append(polys,[]pathPoint{{a.x+nx,a.y+ny},{b.x+nx,b.y+ny},{b.x-nx,b.y-ny},{a.x-nx,a.y-ny}})
 }
 joinAt:=func(prev,v,next pathPoint){
  ax,ay:=v.x-prev.x,v.y-prev.y;bx,by:=next.x-v.x,next.y-v.y
  al,bl:=math.Hypot(ax,ay),math.Hypot(bx,by);if al==0||bl==0{return}
  ax,ay=ax/al,ay/al;bx,by=bx/bl,by/bl
  cross:=ax*by-ay*bx;if math.Abs(cross)<1e-10{return}
  side:=1.0;if cross>0{side=-1}
  p1:=pathPoint{v.x+side*-ay*r,v.y+side*ax*r};p2:=pathPoint{v.x+side*-by*r,v.y+side*bx*r}
  if style.lineJoin=="round"{disk:=ellipseFloatPolygon(v.x,v.y,r,r,identity(),adaptiveEllipseSegments(r,r,m));polys=append(polys,disk);return}
  poly:=[]pathPoint{v,p1,p2}
  if style.lineJoin=="miter"{if miter,ok:=strokeMiterPoint(v,p1,p2,ax,ay,bx,by,r,style.miterLimit);ok{poly=[]pathPoint{p1,miter,p2}}}
  polys=append(polys,poly)
 }
 if closed{
  n:=len(path)-1
  for i:=0;i<n;i++{joinAt(path[(i+n-1)%n],path[i],path[(i+1)%n])}
 }else{
  for i:=1;i<len(path)-1;i++{joinAt(path[i-1],path[i],path[i+1])}
  capAt:=func(end,adj pathPoint){
   if style.lineCap=="butt"{return}
   if style.lineCap=="round"{disk:=ellipseFloatPolygon(end.x,end.y,r,r,identity(),adaptiveEllipseSegments(r,r,m));polys=append(polys,disk);return}
   dx,dy:=end.x-adj.x,end.y-adj.y;l:=math.Hypot(dx,dy);if l==0{return};ux,uy:=dx/l,dy/l;nx,ny:=-uy*r,ux*r
   polys=append(polys,[]pathPoint{{end.x+nx,end.y+ny},{end.x+ux*r+nx,end.y+uy*r+ny},{end.x+ux*r-nx,end.y+uy*r-ny},{end.x-nx,end.y-ny}})
  }
  capAt(path[0],path[1]);capAt(path[len(path)-1],path[len(path)-2])
 }
 mapped:=make([][]pathPoint,len(polys))
 for i,poly:=range polys{mapped[i]=transformFloatPoints(poly,m)}
 fillFloatPolygonUnionPaint(dst,mapped,sample)
}


func fillFloatPolygonUnionPaint(dst *image.RGBA, polys [][]pathPoint, sample func(x,y float64) color.Color) {
	if dst == nil || sample == nil || len(polys) == 0 { return }
	minX,minY:=math.Inf(1),math.Inf(1);maxX,maxY:=math.Inf(-1),math.Inf(-1)
	for _, poly := range polys {
		for _, p := range poly {
			// A polygon with a non-finite vertex has undefined edges. Reject
			// the complete union rather than silently joining the remaining
			// vertices into a different shape.
			if math.IsNaN(p.x) || math.IsInf(p.x, 0) || math.IsNaN(p.y) || math.IsInf(p.y, 0) {
				return
			}
			minX = math.Min(minX, p.x)
			maxX = math.Max(maxX, p.x)
			minY = math.Min(minY, p.y)
			maxY = math.Max(maxY, p.y)
		}
	}
	b:=dst.Bounds()
	if math.IsInf(minX,0)||maxX<float64(b.Min.X)||minX>float64(b.Max.X)||maxY<float64(b.Min.Y)||minY>float64(b.Max.Y) { return }
	x0:=int(math.Max(float64(b.Min.X),math.Floor(math.Max(minX,float64(b.Min.X)-1))))
	y0:=int(math.Max(float64(b.Min.Y),math.Floor(math.Max(minY,float64(b.Min.Y)-1))))
	x1:=int(math.Min(float64(b.Max.X-1),math.Ceil(math.Min(maxX,float64(b.Max.X)))))
	y1:=int(math.Min(float64(b.Max.Y-1),math.Ceil(math.Min(maxY,float64(b.Max.Y)))))
	inside := func(poly []pathPoint, x, y float64) bool {
		if len(poly) < 3 { return false }
		hit := false
		for i, a := range poly {
			z := poly[(i+1)%len(poly)]
			if (a.y > y) != (z.y > y) && scanlineCrossesRight(a, z, x, y) { hit = !hit }
		}
		return hit
	}
	const samples=4
	for y:=y0;y<=y1;y++ { for x:=x0;x<=x1;x++ { hits:=0
		for sy:=0;sy<samples;sy++ { py:=float64(y)+(float64(sy)+0.5)/samples
			for sx:=0;sx<samples;sx++ { px:=float64(x)+(float64(sx)+0.5)/samples;covered:=false
				for _,poly:=range polys { if inside(poly,px,py){covered=true;break} }
				if covered {hits++}
			}
		}
		if hits>0 { if col:=sample(float64(x)+0.5,float64(y)+0.5);col!=nil {blendCoverage(dst,x,y,col,float64(hits)/(samples*samples))} }
	} }
}

func fillFloatPolygonUnion(dst *image.RGBA,polys [][]pathPoint,col color.Color) {
 if col==nil||len(polys)==0{return}
 minX,minY:=math.Inf(1),math.Inf(1);maxX,maxY:=math.Inf(-1),math.Inf(-1)
 for _, p := range polys {
  for _, v := range p {
   if math.IsNaN(v.x) || math.IsInf(v.x, 0) || math.IsNaN(v.y) || math.IsInf(v.y, 0) { return }
   minX=math.Min(minX,v.x);maxX=math.Max(maxX,v.x);minY=math.Min(minY,v.y);maxY=math.Max(maxY,v.y)
  }
 }
 b:=dst.Bounds();if math.IsInf(minX,0)||maxX<float64(b.Min.X)||minX>float64(b.Max.X)||maxY<float64(b.Min.Y)||minY>float64(b.Max.Y){return}
 x0:=int(math.Max(float64(b.Min.X),math.Floor(math.Max(minX,float64(b.Min.X)-1))))
 y0:=int(math.Max(float64(b.Min.Y),math.Floor(math.Max(minY,float64(b.Min.Y)-1))))
 x1:=int(math.Min(float64(b.Max.X-1),math.Ceil(math.Min(maxX,float64(b.Max.X)))))
 y1:=int(math.Min(float64(b.Max.Y-1),math.Ceil(math.Min(maxY,float64(b.Max.Y)))))
 inside:=func(poly []pathPoint,x,y float64)bool{hit:=false;if len(poly)<3{return false};for i,a:=range poly{z:=poly[(i+1)%len(poly)];if (a.y>y)!=(z.y>y)&&scanlineCrossesRight(a,z,x,y){hit=!hit}};return hit}
 const samples=4
 for y:=y0;y<=y1;y++{for x:=x0;x<=x1;x++{hits:=0
  for sy:=0;sy<samples;sy++{py:=float64(y)+(float64(sy)+0.5)/samples;for sx:=0;sx<samples;sx++{px:=float64(x)+(float64(sx)+0.5)/samples;covered:=false;for _,poly:=range polys{if inside(poly,px,py){covered=true;break}};if covered{hits++}}}
  if hits>0{blendCoverage(dst,x,y,col,float64(hits)/(samples*samples))}
 }}
}

func drawStyledPolylineFloat(dst *image.RGBA,pts []pathPoint,closed bool,c color.Color,width float64,s svgStyle) {
 if c==nil||width<=0||len(pts)<2{return}
 path:=append([]pathPoint(nil),pts...)
 if closed&&path[0]!=path[len(path)-1]{path=append(path,path[0])}
 dash:=s.dashArray
 if len(dash)==0 {
  for i:=0;i+1<len(path);i++{a,b:=path[i],path[i+1];drawStrokeSegment(dst,a.x,a.y,b.x,b.y,c,width,"butt")}
  if !closed{drawFloatStrokeCap(dst,path[0],path[1],c,width,s.lineCap);drawFloatStrokeCap(dst,path[len(path)-1],path[len(path)-2],c,width,s.lineCap)}
  for i:=1;i<len(path)-1;i++{drawFloatStrokeJoin(dst,path[i-1],path[i],path[i+1],c,width,s.lineJoin,s.miterLimit)}
  if closed&&len(path)>3{drawFloatStrokeJoin(dst,path[len(path)-2],path[0],path[1],c,width,s.lineJoin,s.miterLimit)}
  return
 }
 runs:=splitDashRuns(path,closed,dash,s.dashOffset)
 for _,run:=range runs{
  if len(run)<2{continue}
  for i:=0;i+1<len(run);i++{drawStrokeSegment(dst,run[i].x,run[i].y,run[i+1].x,run[i+1].y,c,width,"butt")}
  for i:=1;i+1<len(run);i++{drawFloatStrokeJoin(dst,run[i-1],run[i],run[i+1],c,width,s.lineJoin,s.miterLimit)}
  if closed && run[0] == run[len(run)-1] {
   drawFloatStrokeJoin(dst,run[len(run)-2],run[0],run[1],c,width,s.lineJoin,s.miterLimit)
  } else {
   drawFloatStrokeCap(dst,run[0],run[1],c,width,s.lineCap)
   drawFloatStrokeCap(dst,run[len(run)-1],run[len(run)-2],c,width,s.lineCap)
  }
 }
}

func drawStyledPolyline(dst *image.RGBA,pts []image.Point,closed bool,c color.Color,width float64,s svgStyle) {
 if c==nil||width<=0||len(pts)<2{return}
 path:=append([]image.Point(nil),pts...);if closed&&len(path)>1&&path[0]!=path[len(path)-1]{path=append(path,path[0])}
 dash:=s.dashArray
 if len(dash)==0 {
  for i:=0;i+1<len(path);i++{drawStrokeSegment(dst,float64(path[i].X),float64(path[i].Y),float64(path[i+1].X),float64(path[i+1].Y),c,width,"butt")}
  if !closed {drawStrokeCap(dst,path[0],path[1],c,width,s.lineCap);drawStrokeCap(dst,path[len(path)-1],path[len(path)-2],c,width,s.lineCap)}
  for i:=1;i<len(path)-1;i++{drawStrokeJoin(dst,path[i-1],path[i],path[i+1],c,width,s.lineJoin,s.miterLimit)}
  if closed&&len(path)>3{drawStrokeJoin(dst,path[len(path)-2],path[0],path[1],c,width,s.lineJoin,s.miterLimit)}
  return
 }
 floatPath:=make([]pathPoint,len(path))
 for i,p:=range path{floatPath[i]=pathPoint{float64(p.X),float64(p.Y)}}
 runs:=splitDashRuns(floatPath,closed,dash,s.dashOffset)
 for _,run:=range runs{
  if len(run)<2{continue}
  for i:=0;i+1<len(run);i++{drawStrokeSegment(dst,run[i].x,run[i].y,run[i+1].x,run[i+1].y,c,width,"butt")}
  for i:=1;i+1<len(run);i++{drawStrokeJoin(dst,image.Pt(int(math.Round(run[i-1].x)),int(math.Round(run[i-1].y))),image.Pt(int(math.Round(run[i].x)),int(math.Round(run[i].y))),image.Pt(int(math.Round(run[i+1].x)),int(math.Round(run[i+1].y))),c,width,s.lineJoin,s.miterLimit)}
  firstPrev:=pathPoint{run[1].x,run[1].y};firstEnd:=pathPoint{run[0].x,run[0].y}
  lastPrev:=pathPoint{run[len(run)-2].x,run[len(run)-2].y};lastEnd:=pathPoint{run[len(run)-1].x,run[len(run)-1].y}
  if closed && run[0] == run[len(run)-1] {
   drawStrokeJoin(dst,image.Pt(int(math.Round(lastPrev.x)),int(math.Round(lastPrev.y))),image.Pt(int(math.Round(run[0].x)),int(math.Round(run[0].y))),image.Pt(int(math.Round(run[1].x)),int(math.Round(run[1].y))),c,width,s.lineJoin,s.miterLimit)
  } else {
   drawStrokeCap(dst,image.Pt(int(math.Round(firstEnd.x)),int(math.Round(firstEnd.y))),image.Pt(int(math.Round(firstPrev.x)),int(math.Round(firstPrev.y))),c,width,s.lineCap)
   drawStrokeCap(dst,image.Pt(int(math.Round(lastEnd.x)),int(math.Round(lastEnd.y))),image.Pt(int(math.Round(lastPrev.x)),int(math.Round(lastPrev.y))),c,width,s.lineCap)
  }
 }
}

func strokePixels(s svgStyle,m matrix) float64 { return s.strokeWidth*math.Sqrt(math.Abs(m.a*m.d-m.b*m.c)) }

func ellipsePolygon(cx,cy,rx,ry float64,m matrix,segments int) []image.Point {
	if segments<12{segments=12}
	pts:=make([]image.Point,segments)
	for i:=0;i<segments;i++{a:=2*math.Pi*float64(i)/float64(segments);x,y:=m.point(cx+rx*math.Cos(a),cy+ry*math.Sin(a));pts[i]=image.Pt(int(math.Round(x)),int(math.Round(y)))}
	return pts
}

func transformFloatPoints(pts []pathPoint,m matrix) []pathPoint {
 out:=make([]pathPoint,len(pts))
 for i,p:=range pts{x,y:=m.point(p.x,p.y);out[i]=pathPoint{x,y}}
 return out
}


func localBounds(pts []pathPoint) image.Rectangle {
	if len(pts)==0{return image.Rectangle{}}
	minX,minY:=math.Inf(1),math.Inf(1);maxX,maxY:=math.Inf(-1),math.Inf(-1)
	for _,p:=range pts {minX=math.Min(minX,p.x);minY=math.Min(minY,p.y);maxX=math.Max(maxX,p.x);maxY=math.Max(maxY,p.y)}
	return image.Rect(int(math.Floor(minX)),int(math.Floor(minY)),int(math.Ceil(maxX)),int(math.Ceil(maxY)))
}

func fillShape(dst *image.RGBA,paths [][]pathPoint,s svgStyle,m matrix,gradients map[string]*svgGradient,patterns map[string]*svgPattern,bounds floatBounds) {
	if !bounds.usable() { return }
	mapped:=make([][]pathPoint,len(paths))
	for i,p:=range paths { mapped[i]=transformFloatPoints(p,m) }
	paint:=resolveSVGPaint(s,gradients,patterns)
	if paint==nil { return }
	opacity:=s.opacity*s.fillOpacity
	rasterizeFloatPaint(dst,mapped,s.fillRule,func(x,y float64) color.Color {
		return withOpacity(paint.colorAt(x,y,bounds,m),opacity)
	})
}

type floatBounds struct { minX,minY,maxX,maxY float64; valid bool }

func (b floatBounds) finite() bool {
	return b.valid && finiteMatrixValue(b.minX) && finiteMatrixValue(b.minY) &&
		finiteMatrixValue(b.maxX) && finiteMatrixValue(b.maxY) &&
		b.maxX >= b.minX && b.maxY >= b.minY
}

func (b floatBounds) usable() bool {
	// Finite endpoints can still have an unrepresentable span (for example,
	// -MaxFloat64 to +MaxFloat64). Such bounds are valid coordinates but
	// cannot safely participate in viewport/layout arithmetic.
	return b.finite() && finiteMatrixValue(b.width()) && finiteMatrixValue(b.height()) &&
		b.maxX > b.minX && b.maxY > b.minY
}

func (b floatBounds) width() float64 {
	if !b.finite() { return math.NaN() }
	return b.maxX - b.minX
}

func (b floatBounds) height() float64 {
	if !b.finite() { return math.NaN() }	return b.maxY - b.minY
}

func (b *floatBounds) addPoint(x,y float64) {
	if math.IsNaN(x)||math.IsNaN(y)||math.IsInf(x,0)||math.IsInf(y,0){return}
	if !b.valid { b.minX,b.maxX,b.minY,b.maxY=x,x,y,y;b.valid=true;return }
	b.minX=math.Min(b.minX,x);b.maxX=math.Max(b.maxX,x);b.minY=math.Min(b.minY,y);b.maxY=math.Max(b.maxY,y)}

// geometryFloatBounds returns exact, unrounded bounds for local geometry.
// Non-finite vertices invalidate the whole result rather than changing shape.
func geometryFloatBounds(paths [][]pathPoint) (floatBounds, bool) {
	var bounds floatBounds
	found := false
	for _, path := range paths {
		for _, point := range path {
			if !finiteMatrixValue(point.x) || !finiteMatrixValue(point.y) {
				return floatBounds{}, false
			}
			bounds.addPoint(point.x, point.y)
			found = true
		}
	}
	return bounds, found && bounds.valid
}
func (b *floatBounds) addBoundsChecked(other floatBounds, m matrix) error {
	if !other.valid {
		return nil
	}
	if !m.finite() {
		return fmt.Errorf("%w: non-finite geometry bounds transform", ErrUnsupportedTransform)
	}
	for _, point := range [][2]float64{{other.minX, other.minY}, {other.maxX, other.minY}, {other.maxX, other.maxY}, {other.minX, other.maxY}} {
		x, y := m.point(point[0], point[1])
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) {
			return fmt.Errorf("%w: geometry bounds transform overflow", ErrUnsupportedTransform)
		}
		b.addPoint(x, y)
	}
	return nil
}

func (b *floatBounds) addBounds(other floatBounds,m matrix) {
	if !other.valid{return}
	for _,p:=range [][2]float64{{other.minX,other.minY},{other.maxX,other.minY},{other.maxX,other.maxY},{other.minX,other.maxY}} {x,y:=m.point(p[0],p[1]);b.addPoint(x,y)}
}
// nodeGeometryBoundsForUseInstance resolves a use host's placement in its
// active parent viewport before measuring the referenced geometry. The
// viewport/font inputs mirror renderNodeContent's use-instance placement.
func intersectFloatBounds(a, b floatBounds) floatBounds {
	if !a.valid || !b.valid {
		return floatBounds{}
	}
	result := floatBounds{
		minX: math.Max(a.minX, b.minX),
		minY: math.Max(a.minY, b.minY),
		maxX: math.Min(a.maxX, b.maxX),
		maxY: math.Min(a.maxY, b.maxY),
	}
	if result.minX > result.maxX || result.minY > result.maxY {
		return floatBounds{}
	}
	result.valid = true
	return result
}

func nodeGeometryBoundsWithViewport(n *svgNode, ids map[string]*svgNode, useStack map[string]bool, viewportWidth, viewportHeight, fontSize, rootFontSize float64, budgets ...*temporarySurfaceBudget) (floatBounds, error) {
	var budget *temporarySurfaceBudget
	if len(budgets) > 0 {
		budget = budgets[0]
	}
	if useStack == nil {
		useStack = make(map[string]bool)
	}
	if n == nil || strings.EqualFold(nodeProperty(n, "display"), "none") {
		return floatBounds{}, nil
	}
	if n.name == "use" {
		return nodeGeometryBoundsForUseInstance(n, ids, useStack, viewportWidth, viewportHeight, fontSize, rootFontSize, budget)
	}
	shapeStyle := styleFor(n, svgStyle{fontSize: fontSize})
	if n.name == "image" {
		x := svgViewportLength(svgGeometryProperty(n, "x"), 0, viewportWidth, shapeStyle.fontSize, rootFontSize)
		y := svgViewportLength(svgGeometryProperty(n, "y"), 0, viewportHeight, shapeStyle.fontSize, rootFontSize)
		intrinsicWidth, intrinsicHeight := 0.0, 0.0
		if svgImageDimensionIsAuto(svgGeometryProperty(n, "width")) || svgImageDimensionIsAuto(svgGeometryProperty(n, "height")) {
			href := strings.TrimSpace(n.attrs["href"])
			if href == "" { href = strings.TrimSpace(n.attrs["xlink:href"]) }
			if href != "" {
				imageBudget := budget
				if imageBudget == nil { imageBudget = &temporarySurfaceBudget{} }
				explicitWidth := svgViewportLength(svgGeometryProperty(n, "width"), 0, viewportWidth, shapeStyle.fontSize, rootFontSize)
				explicitHeight := svgViewportLength(svgGeometryProperty(n, "height"), 0, viewportHeight, shapeStyle.fontSize, rootFontSize)
				source, release, decodeErr := decodeEmbeddedSVGImage(href, imageBudget, explicitWidth, explicitHeight)
				if decodeErr != nil { return floatBounds{}, decodeErr }
				intrinsicWidth, intrinsicHeight = float64(source.Bounds().Dx()), float64(source.Bounds().Dy())
				release()
			}
		}
		w, h, sizeErr := svgImageConcreteSize(svgGeometryProperty(n, "width"), svgGeometryProperty(n, "height"), viewportWidth, viewportHeight,
			shapeStyle.fontSize, rootFontSize, intrinsicWidth, intrinsicHeight)
		if sizeErr != nil {
			if svgImageDimensionIsAuto(svgGeometryProperty(n, "width")) || svgImageDimensionIsAuto(svgGeometryProperty(n, "height")) {
				if strings.TrimSpace(n.attrs["href"]) == "" && strings.TrimSpace(n.attrs["xlink:href"]) == "" { return floatBounds{}, nil }
			}
			return floatBounds{}, sizeErr
		}
		var bounds floatBounds
		if w > 0 && h > 0 {
			bounds.addPoint(x, y)
			bounds.addPoint(x+w, y+h)
		}
		return bounds, nil
	}
	if n.name == "rect" {
		x := svgViewportLength(svgGeometryProperty(n, "x"), 0, viewportWidth, shapeStyle.fontSize, rootFontSize)
		y := svgViewportLength(svgGeometryProperty(n, "y"), 0, viewportHeight, shapeStyle.fontSize, rootFontSize)
		w := svgViewportLength(svgGeometryProperty(n, "width"), 0, viewportWidth, shapeStyle.fontSize, rootFontSize)
		h := svgViewportLength(svgGeometryProperty(n, "height"), 0, viewportHeight, shapeStyle.fontSize, rootFontSize)
		if w < 0 || h < 0 {
			return floatBounds{}, errors.New("negative rectangle dimensions")
		}
		var bounds floatBounds
		if w > 0 && h > 0 {
			bounds.addPoint(x, y)
			bounds.addPoint(x+w, y+h)
		}
		return bounds, nil
	}
	if n.name == "circle" || n.name == "ellipse" {
		cx := svgViewportLength(svgGeometryProperty(n, "cx"), 0, viewportWidth, shapeStyle.fontSize, rootFontSize)
		cy := svgViewportLength(svgGeometryProperty(n, "cy"), 0, viewportHeight, shapeStyle.fontSize, rootFontSize)
		rx, ry := 0.0, 0.0
		if n.name == "circle" {
			r := svgCircleRadius(svgGeometryProperty(n, "r"), viewportWidth, viewportHeight, shapeStyle.fontSize, rootFontSize)
			rx, ry = r, r
		} else {
			rx, ry = svgEllipseRadii(svgGeometryProperty(n, "rx"), svgGeometryProperty(n, "ry"), viewportWidth, viewportHeight, shapeStyle.fontSize, rootFontSize)
		}
		var bounds floatBounds
		if rx > 0 && ry > 0 {
			bounds.addPoint(cx-rx, cy-ry)
			bounds.addPoint(cx+rx, cy+ry)
		}
		return bounds, nil
	}
	if n.name == "line" {
		x1 := svgViewportLength(svgGeometryProperty(n, "x1"), 0, viewportWidth, shapeStyle.fontSize, rootFontSize)
		y1 := svgViewportLength(svgGeometryProperty(n, "y1"), 0, viewportHeight, shapeStyle.fontSize, rootFontSize)
		x2 := svgViewportLength(svgGeometryProperty(n, "x2"), 0, viewportWidth, shapeStyle.fontSize, rootFontSize)
		y2 := svgViewportLength(svgGeometryProperty(n, "y2"), 0, viewportHeight, shapeStyle.fontSize, rootFontSize)
		var bounds floatBounds
		bounds.addPoint(x1, y1)
		bounds.addPoint(x2, y2)
		return bounds, nil
	}
	if n.name != "g" && n.name != "svg" && n.name != "symbol" {
		return nodeGeometryBounds(n, ids, useStack, budget)
	}
	var bounds floatBounds
	style := styleFor(n, svgStyle{fontSize: fontSize})
	childViewportWidth, childViewportHeight := viewportWidth, viewportHeight
	var nestedViewport matrix
	hasNestedViewport := false
	clipNestedViewport := false
	var nestedClipBounds floatBounds
	if n.name == "svg" {
		childViewportWidth, childViewportHeight = nestedSVGViewportSizeInParent(n, viewportWidth, viewportHeight, style.fontSize, rootFontSize)
		nestedPhysicalWidth, nestedPhysicalHeight := childViewportWidth, childViewportHeight
		var visible bool
		var err error
		nestedViewport, visible, err = nestedSVGViewportMatrix(n, identity(), childViewportWidth, childViewportHeight, viewportWidth, viewportHeight, style.fontSize, rootFontSize)
		if err != nil {
			return floatBounds{}, err
		}
		if !visible {
			return floatBounds{}, nil
		}
		if _, _, viewWidth, viewHeight, hasViewBox, viewErr := parseViewBox(n.attrs["viewBox"]); viewErr != nil {
			return floatBounds{}, viewErr
		} else if hasViewBox {
			childViewportWidth, childViewportHeight = viewWidth, viewHeight
		}
		hasNestedViewport = true
		overflow := strings.TrimSpace(nodeProperty(n, "overflow"))
		clipNestedViewport = nestedPhysicalWidth > 0 && nestedPhysicalHeight > 0 && !strings.EqualFold(overflow, "visible")
		if clipNestedViewport {
			clipX, clipY := nestedSVGViewportOrigin(n, viewportWidth, viewportHeight, style.fontSize, rootFontSize)
				clipTransform, transformErr := nodeTransform(n)
				if transformErr != nil {
					return floatBounds{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr)
				}
				nestedClipBounds.addPoint(clipX, clipY)
				nestedClipBounds.addPoint(clipX+nestedPhysicalWidth, clipY+nestedPhysicalHeight)
				var transformedClip floatBounds
				if err := transformedClip.addBoundsChecked(nestedClipBounds, clipTransform); err != nil {
					return floatBounds{}, err
				}
				nestedClipBounds = transformedClip
		}
	} else if n.name == "symbol" {
		if _, _, viewWidth, viewHeight, hasViewBox, err := parseViewBox(n.attrs["viewBox"]); err != nil {
			return floatBounds{}, err
		} else if hasViewBox && viewWidth > 0 && viewHeight > 0 {
			childViewportWidth, childViewportHeight = viewWidth, viewHeight
		}
	}
	for _, child := range n.children {
		childBounds, err := nodeGeometryBoundsWithViewport(child, ids, useStack, childViewportWidth, childViewportHeight, style.fontSize, rootFontSize, budget)
		if err != nil {
			return bounds, err
		}
		childTransform, err := nodeTransform(child)
		if err != nil {
			return bounds, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
		}
		if err := bounds.addBoundsChecked(childBounds, childTransform); err != nil {
			return bounds, err
		}
	}
	if hasNestedViewport {
		var mapped floatBounds
		if err := mapped.addBoundsChecked(bounds, nestedViewport); err != nil {
			return mapped, err
		}
		bounds = mapped
	}
	if clipNestedViewport {
		bounds = intersectFloatBounds(bounds, nestedClipBounds)
	}
	return bounds, nil
}

func nodeGeometryBoundsForUseInstance(n *svgNode, ids map[string]*svgNode, useStack map[string]bool, viewportWidth, viewportHeight, fontSize, rootFontSize float64, budgets ...*temporarySurfaceBudget) (floatBounds, error) {
	var bounds floatBounds
	var budget *temporarySurfaceBudget
	if len(budgets) > 0 {
		budget = budgets[0]
	}
	if useStack == nil {
		useStack = make(map[string]bool)
	}
	href, hasHref := n.attrs["href"]
	if !hasHref {
		href = n.attrs["xlink:href"]
	}
	id := parseSVGLocalFragmentReference(strings.TrimSpace(href))
	if id == "" || useStack[id] {
		return bounds, nil
	}
	if activeSVGReferenceDepth(useStack, nil, budget) >= maxSVGReferenceDepth {
		return bounds, ErrDocumentTooComplex
	}
	target := ids[id]
	if target == nil {
		return bounds, nil
	}
	instance := target
	if target.name == "symbol" {
		// A symbol establishes an SVG viewport when instantiated by use.
		// Resolve descendant percentages against the use dimensions even if
		// the symbol has no viewBox.
		clone := *target
		clone.name = "svg"
		clone.attrs = make(map[string]string, len(target.attrs)+2)
		for key, value := range target.attrs {
			clone.attrs[key] = value
		}
		delete(clone.attrs, "x")
		delete(clone.attrs, "y")
		if width := svgGeometryProperty(n, "width"); width != "" && validUseViewportDimensionOverride(width, fontSize, rootFontSize) {
			clone.attrs["width"] = width
		}
		if height := svgGeometryProperty(n, "height"); height != "" && validUseViewportDimensionOverride(height, fontSize, rootFontSize) {
			clone.attrs["height"] = height
		}
		instance = &clone
	}
	leaveUseReference := enterSVGReferenceStackWithBudget(useStack, id, budget)
	defer leaveUseReference()
	targetBounds, err := nodeGeometryBoundsWithViewport(instance, ids, useStack, viewportWidth, viewportHeight, fontSize, rootFontSize, budget)
	if err != nil {
		return bounds, err
	}
	targetTransform, err := nodeTransform(target)
	if err != nil {
		return bounds, err
	}
	useX := nestedSVGLengthWithFont(svgGeometryProperty(n, "x"), 0, viewportWidth, fontSize, rootFontSize)
	useY := nestedSVGLengthWithFont(svgGeometryProperty(n, "y"), 0, viewportHeight, fontSize, rootFontSize)
	instanceMatrix, err := multiplyFiniteMatrices(matrix{a: 1, d: 1, e: useX, f: useY}, targetTransform)
	if err != nil {
		return bounds, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
	}
	if err := bounds.addBoundsChecked(targetBounds, instanceMatrix); err != nil {
		return bounds, err
	}
	return bounds, nil
}
func nodeGeometryBounds(n *svgNode, ids map[string]*svgNode, useStack map[string]bool, budgets ...*temporarySurfaceBudget) (floatBounds,error) {
	var b floatBounds
	var budget *temporarySurfaceBudget
	if len(budgets) > 0 {
		budget = budgets[0]
	}
	if useStack == nil {
		useStack = make(map[string]bool)
	}
	// display:none removes this node and its entire subtree from rendering;
	// hidden geometry must not enlarge objectBoundingBox clip calculations.
	if strings.EqualFold(nodeProperty(n, "display"), "none") { return b, nil }
	switch n.name {
	case "rect", "image":
		viewportWidth, viewportHeight := 0.0, 0.0
		if budget != nil {
			viewportWidth, viewportHeight = budget.viewportWidth, budget.viewportHeight
		}
		x := svgViewportLength(svgGeometryProperty(n, "x"), 0, viewportWidth, 16, 16)
		y := svgViewportLength(svgGeometryProperty(n, "y"), 0, viewportHeight, 16, 16)
		w := svgViewportLength(svgGeometryProperty(n, "width"), 0, viewportWidth, 16, 16)
		h := svgViewportLength(svgGeometryProperty(n, "height"), 0, viewportHeight, 16, 16)
		if w < 0 || h < 0 { return b, errors.New("negative rectangle dimensions") }
		if w > 0 && h > 0 {
			b.addPoint(x, y)
			b.addPoint(x+w, y+h)
		}
	case "circle", "ellipse":
		viewportWidth, viewportHeight := 0.0, 0.0
		if budget != nil {
			viewportWidth, viewportHeight = budget.viewportWidth, budget.viewportHeight
		}
		cx := svgViewportLength(svgGeometryProperty(n, "cx"), 0, viewportWidth, 16, 16)
		cy := svgViewportLength(svgGeometryProperty(n, "cy"), 0, viewportHeight, 16, 16)
		rx, ry := 0.0, 0.0
		if n.name == "circle" {
			r := svgCircleRadius(svgGeometryProperty(n, "r"), viewportWidth, viewportHeight, 16, 16)
			rx, ry = r, r
		} else {
			rx, ry = svgEllipseRadii(svgGeometryProperty(n, "rx"), svgGeometryProperty(n, "ry"), viewportWidth, viewportHeight, 16, 16)
		}
		if rx > 0 && ry > 0 {
			b.addPoint(cx-rx, cy-ry)
			b.addPoint(cx+rx, cy+ry)
		}
	case "line":
		viewportWidth, viewportHeight := 0.0, 0.0
		if budget != nil {
			viewportWidth, viewportHeight = budget.viewportWidth, budget.viewportHeight
		}
		x1 := svgViewportLength(svgGeometryProperty(n, "x1"), 0, viewportWidth, 16, 16)
		y1 := svgViewportLength(svgGeometryProperty(n, "y1"), 0, viewportHeight, 16, 16)
		x2 := svgViewportLength(svgGeometryProperty(n, "x2"), 0, viewportWidth, 16, 16)
		y2 := svgViewportLength(svgGeometryProperty(n, "y2"), 0, viewportHeight, 16, 16)
		b.addPoint(x1, y1)
		b.addPoint(x2, y2)
	case "polygon","polyline":
		for _,p:=range parseFloatPoints(n.attrs["points"]){b.addPoint(p.x,p.y)}
	case "path":
		pathData,err:=svgPathData(n);if err!=nil{return b,fmt.Errorf("invalid path data: %w",err)}
		pathBounds,err:=exactPathBounds(pathData);if err!=nil{return b,fmt.Errorf("invalid path data: %w",err)}
		b=pathBounds
	case "use":
		href, hasHref := n.attrs["href"]
		if !hasHref {
			href = n.attrs["xlink:href"]
		}
		id:=parseSVGLocalFragmentReference(strings.TrimSpace(href))
		if id!=""&&!useStack[id] {
			if activeSVGReferenceDepth(useStack, nil, budget) >= maxSVGReferenceDepth { return b, ErrDocumentTooComplex }
			target:=ids[id]
			if target!=nil {
				leaveUseReference := enterSVGReferenceStackWithBudget(useStack, id, budget)
				defer leaveUseReference()
				tb,err:=nodeGeometryBounds(target,ids,useStack,budget)
				if err!=nil{return b,err}
				tm,err:=nodeTransform(target);if err!=nil{return b,err}
				useMatrix, composeErr := multiplyFiniteMatrices(matrix{a: 1, d: 1, e: number(svgGeometryProperty(n, "x"), 0), f: number(svgGeometryProperty(n, "y"), 0)}, tm)
				if composeErr != nil {
					return b, fmt.Errorf("%w: %v", ErrUnsupportedTransform, composeErr)
				}
				if err := b.addBoundsChecked(tb, useMatrix); err != nil {
					return b, err
				}
			}
		}
	case "g","svg","symbol":
		for _,child:=range n.children {
			cb,err:=nodeGeometryBounds(child,ids,useStack,budget);if err!=nil{return b,err}
			cm:=identity()
			if raw:=strings.TrimSpace(child.attrs["transform"]);raw!=""{cm,err=parseTransformList(raw);if err!=nil{return b,fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}}
			if err := b.addBoundsChecked(cb, cm); err != nil {
				return b, err
			}
		}
	}
	return b,nil
}

func clipGeometryNode(n *svgNode) *svgNode {
	clone:=&svgNode{name:n.name,attrs:make(map[string]string,len(n.attrs)),children:make([]*svgNode,0,len(n.children))}
	for k,v:=range n.attrs { if k!="stroke" { clone.attrs[k]=v } }
	if raw:=clone.attrs["style"];raw!="" {
		kept:=make([]string,0)
		for _,decl:=range strings.Split(raw,";") {
			p:=strings.SplitN(decl,":",2)
			if len(p)==2&&strings.EqualFold(strings.TrimSpace(p[0]),"stroke"){continue}
			if strings.TrimSpace(decl)!=""{kept=append(kept,strings.TrimSpace(decl))}
		}
		clone.attrs["style"]=strings.Join(kept,";")
	}
	for _,child:=range n.children { clone.children=append(clone.children,clipGeometryNode(child)) }
	return clone
}

func nodeTransform(n *svgNode) (matrix,error) {
	m:=identity()
	// SVG 2 maps patternTransform and gradientTransform to the CSS transform
	// property; styleProperty also resolves stylesheet and inline declarations.
	if raw:=strings.TrimSpace(nodeProperty(n, "transform"));raw!="" { return parseTransformList(raw) }
	return m,nil
}

const (
	// maxEmbeddedSVGResourceBytes bounds the aggregate decoded source bytes
	// retained by one render, including recursively referenced SVG documents.
	maxEmbeddedSVGResourceBytes int64 = 16 << 20
	// maxEmbeddedSVGReferenceDepth bounds nested SVG image documents separately
	// from use/clip/mask/filter reference traversal.
	maxEmbeddedSVGReferenceDepth = 16
)

type temporarySurfaceBudget struct {
	// Embedded SVG subresources will share this render-scoped budget instead of
	// recursively creating independent Render operations.
	usedEmbeddedSVGBytes int64
	preferredLanguages []string
	embeddedSVGStack map[string]bool
	embeddedSVGDepth int
	background *backgroundContext
	backgroundCaptureOwner *backgroundContext
	usedPixels int64
	maskStack map[string]bool
	filterStack map[string]bool
	activeReferenceScopes int
	viewportWidth, viewportHeight, viewportOriginX, viewportOriginY float64
	patternContexts *patternContextCache
	patternContextFailureGeneration uint64
}

// reserveEmbeddedSVGBytes accounts source bytes cumulatively for embedded SVG
// documents during a render. The returned release callback is idempotent.
func (b *temporarySurfaceBudget) reserveEmbeddedSVGBytes(size int64) (func(), error) {
	if b == nil || size < 0 || b.usedEmbeddedSVGBytes < 0 ||
		b.usedEmbeddedSVGBytes > maxEmbeddedSVGResourceBytes ||
		size > maxEmbeddedSVGResourceBytes-b.usedEmbeddedSVGBytes {
		return nil, ErrInputTooLarge
	}
	b.usedEmbeddedSVGBytes += size
	released := false
	return func() {
		if released { return }
		released = true
		b.usedEmbeddedSVGBytes -= size
	}, nil
}

// enterEmbeddedSVGReference detects recursive resource cycles and bounds
// nested embedded SVG documents. The returned callback always unwinds one
// stack frame and is safe to call more than once.
func (b *temporarySurfaceBudget) enterEmbeddedSVGReference(resourceID string) (func(), error) {
	if b == nil || strings.TrimSpace(resourceID) == "" {
		return nil, errors.New("invalid embedded SVG resource identity")
	}
	if b.embeddedSVGDepth >= maxEmbeddedSVGReferenceDepth {
		return nil, errors.New("embedded SVG nesting depth limit exceeded")
	}
	if b.embeddedSVGStack == nil {
		b.embeddedSVGStack = make(map[string]bool)
	}
	if b.embeddedSVGStack[resourceID] {
		return nil, errors.New("cyclic embedded SVG image reference")
	}
	b.embeddedSVGStack[resourceID] = true
	b.embeddedSVGDepth++
	released := false
	return func() {
		if released { return }
		released = true
		delete(b.embeddedSVGStack, resourceID)
		b.embeddedSVGDepth--
	}, nil
}

// activeSVGReferenceDepth counts all simultaneously active SVG reference
// mechanisms. Per-kind stacks still detect cycles, while this combined count
// prevents cross-kind nesting from bypassing the document complexity limit.
func activeSVGReferenceDepth(useStack, clipStack map[string]bool, budget *temporarySurfaceBudget) int {
	depth := len(useStack) + len(clipStack)
	if budget != nil {
		depth += len(budget.maskStack) + len(budget.filterStack)
		if budget.patternContexts != nil {
			depth += len(budget.patternContexts.buildingDefinitions)
		}
		// Contextual Pattern rendering creates fresh local use/clip maps.
		// The budget counter preserves scopes owned by the caller's traversal
		// context while those local maps are active. max() avoids counting the
		// same scopes twice when their original maps are still visible.
		if budget.activeReferenceScopes > depth {
			depth = budget.activeReferenceScopes
		}
	}
	return depth
}

func (b *temporarySurfaceBudget) notePatternContextFailure() {
	if b != nil {
		b.patternContextFailureGeneration++
	}
}

// pushViewport scopes percentage-coordinate resolution to one SVG viewport.
// The returned function restores the previous context when traversal leaves
// the nested SVG, including early returns caused by rendering errors.
func (b *temporarySurfaceBudget) pushViewport(width, height, originX, originY float64) func() {
	if b == nil {
		return func() {}
	}
	previousWidth, previousHeight := b.viewportWidth, b.viewportHeight
	previousOriginX, previousOriginY := b.viewportOriginX, b.viewportOriginY
	b.viewportWidth, b.viewportHeight = width, height
	b.viewportOriginX, b.viewportOriginY = originX, originY
	return func() {
		b.viewportWidth, b.viewportHeight = previousWidth, previousHeight
		b.viewportOriginX, b.viewportOriginY = previousOriginX, previousOriginY
	}
}

// patternContextCacheForRender returns the cache scoped to this render
// operation. Contextual Pattern tiles share the same temporary-surface budget
// as masks, filters, and other intermediate images.
func (b *temporarySurfaceBudget) patternContextCacheForRender() *patternContextCache {
	if b == nil {
		return nil
	}
	if b.patternContexts == nil {
		b.patternContexts = &patternContextCache{}
	}
	return b.patternContexts
}

// closePatternContextCache releases every contextual tile before the render
// operation returns, including when rendering exits with an error.
func (b *temporarySurfaceBudget) closePatternContextCache() {
	if b == nil || b.patternContexts == nil {
		return
	}
	b.patternContexts.close()
	b.patternContexts = nil
}
const maxTemporarySurfacePixels int64 = 16 << 20
func (b *temporarySurfaceBudget) reservePixels(pixels int64) (func(),error) {
 if b==nil || pixels<0 || b.usedPixels<0 || b.usedPixels>maxTemporarySurfacePixels || pixels>maxTemporarySurfacePixels-b.usedPixels {
  return nil,ErrTemporaryPixelLimit
 }
 b.usedPixels+=pixels
 released:=false
 return func(){if released{return};released=true;b.usedPixels-=pixels},nil
}

func (b *temporarySurfaceBudget) allocate(bounds image.Rectangle) (*image.RGBA,func(),error) {
	if bounds.Max.X < bounds.Min.X || bounds.Max.Y < bounds.Min.Y {
		return nil, nil, ErrTemporaryPixelLimit
	}
	// Subtract the signed coordinates as unsigned values so even rectangles
	// spanning the full int range cannot overflow before the budget check.
	w := uint64(int64(bounds.Max.X)) - uint64(int64(bounds.Min.X))
	h := uint64(int64(bounds.Max.Y)) - uint64(int64(bounds.Min.Y))
	if w > uint64(maxTemporarySurfacePixels) || h > uint64(maxTemporarySurfacePixels) ||
		(h != 0 && w > uint64(maxTemporarySurfacePixels)/h) {
		return nil, nil, ErrTemporaryPixelLimit
	}
	pixels := int64(w * h)
	release, err := b.reservePixels(pixels)
	if err != nil {
		return nil, nil, err
	}
	return image.NewRGBA(bounds), release, nil
}

func renderNode(dst *image.RGBA,n *svgNode,parent svgStyle,m matrix,gradients map[string]*svgGradient,patterns map[string]*svgPattern,ids map[string]*svgNode,useStack map[string]bool,clipStack map[string]bool,budget *temporarySurfaceBudget) error {
	if !conditionalProcessingMatches(n, budget.preferredLanguages) { return nil }
	if !m.finite() { return fmt.Errorf("%w: non-finite parent transform", ErrUnsupportedTransform) }
	if strings.EqualFold(nodeProperty(n,"display"),"none") { return nil }
	raw,_:=styleProperty(n,"clip-path")
	raw=strings.TrimSpace(raw)
	ref:=parseGradientReference(raw)
	if ref!="" && clipStack[ref] { return nil }
	if ref!="" {
		if activeSVGReferenceDepth(useStack, clipStack, budget)>=maxSVGReferenceDepth { return ErrDocumentTooComplex }
		clip:=ids[ref]
		if clip==nil||clip.name!="clipPath" { return renderNodeContent(dst,n,parent,m,gradients,patterns,ids,useStack,clipStack,budget) }
		units:=clip.attrs["clipPathUnits"]
		clipBase:=m
		targetTransform,err:=nodeTransform(n)
		if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
		clipBase,err=multiplyFiniteMatrices(m,targetTransform)
		if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
		if units=="objectBoundingBox" {
			parentViewportWidth, parentViewportHeight := budget.viewportWidth, budget.viewportHeight
			if parentViewportWidth <= 0 || parentViewportHeight <= 0 {
				parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
			}
			targetStyle := styleFor(n, parent)
			bounds, err := nodeGeometryBoundsWithViewport(n, ids, make(map[string]bool),
				parentViewportWidth, parentViewportHeight, targetStyle.fontSize, rootComputedFontSize(n), budget)
			if err != nil { return err }
			if !bounds.valid||bounds.maxX<=bounds.minX||bounds.maxY<=bounds.minY{return nil}
			bbox:=matrix{a:bounds.maxX-bounds.minX,d:bounds.maxY-bounds.minY,e:bounds.minX,f:bounds.minY}
			clipBase,err=multiplyFiniteMatrices(clipBase,bbox);if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
		} else if units=="" || units=="userSpaceOnUse" {
			// A <use> instance's x/y establishes the position of its referenced
			// subtree in the host user coordinate system. The objectBoundingBox
			// path already includes that offset in its measured bounds above.
			if n.name=="use" {
				// Resolve the use instance position in the same parent viewport
				// and computed font context as the actual referenced subtree.
				parentViewportWidth, parentViewportHeight := budget.viewportWidth, budget.viewportHeight
				if parentViewportWidth <= 0 || parentViewportHeight <= 0 {
					parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
				}
				useStyle := styleFor(n, parent)
				rootFontSize := rootComputedFontSize(n)
				useX := nestedSVGLengthWithFont(svgGeometryProperty(n, "x"), 0, parentViewportWidth, useStyle.fontSize, rootFontSize)
				useY := nestedSVGLengthWithFont(svgGeometryProperty(n, "y"), 0, parentViewportHeight, useStyle.fontSize, rootFontSize)
				useOffset:=matrix{a:1,d:1,e:useX,f:useY}
				clipBase,err=multiplyFiniteMatrices(clipBase,useOffset)
				if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
			}
		} else { return fmt.Errorf("unsupported clipPathUnits %q",units) }
		layer,releaseLayer,allocErr:=budget.allocate(dst.Bounds());if allocErr!=nil{return allocErr};defer releaseLayer()
		leaveClipReference := enterSVGReferenceStackWithBudget(clipStack, ref, budget)
		defer leaveClipReference()
		// Render the target without reapplying its own clip-path. Descendant
		// clip paths remain active, and a recursive reference still fails closed.
		clone:=*n
		clone.attrs=make(map[string]string,len(n.attrs))
		for key,value:=range n.attrs { if key!="clip-path" { clone.attrs[key]=value } }
		if style,ok:=clone.attrs["style"];ok {
			decls:=cssDeclarations(style)
			delete(decls,"clip-path")
			kept:=make([]string,0,len(decls))
			for key,value:=range decls { kept=append(kept,key+":"+value) }
			clone.attrs["style"]=strings.Join(kept,";")
		}
		if err:=renderNode(layer,&clone,parent,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
		mask,releaseMask,allocErr:=budget.allocate(dst.Bounds());if allocErr!=nil{return allocErr};defer releaseMask()
		clipMatrix:=clipBase
		if raw:=strings.TrimSpace(clip.attrs["transform"]);raw!="" { local,err:=parseTransformList(raw);if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)};clipMatrix,err=multiplyFiniteMatrices(clipMatrix,local);if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)} }
		clipStyle:=svgStyle{fill:color.White,visibility:"visible",strokeWidth:1,opacity:1,fillOpacity:1,strokeOpacity:1,lineCap:"butt",lineJoin:"miter",miterLimit:4}		// clipPath presentation properties (notably clip-rule) inherit into
		// its geometry children, just like properties on an ordinary group.
		clipStyle=styleFor(clip,clipStyle)
		// Carry clipping context through descendants so each geometry node's
		// own clip-rule declaration is honored without affecting normal paints.
		clipStyle.clipGeometry=true
		for _,child:=range clip.children { geometry:=clipGeometryNode(child);if err:=renderNode(mask,geometry,clipStyle,clipMatrix,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err} }		compositeMasked(dst,layer,mask)
		return nil
	}
	if maskRaw:=nodeProperty(n,"mask"); maskRaw!="" && !strings.EqualFold(maskRaw,"none") && !strings.EqualFold(maskRaw,"initial") && !strings.EqualFold(maskRaw,"unset") {
		ref:=parseGradientReference(maskRaw); maskNode:=ids[ref]
		if ref=="" || maskNode==nil || maskNode.name!="mask" { return fmt.Errorf("%w: mask reference",ErrUnsupportedElement) }
		if budget.maskStack==nil { budget.maskStack=make(map[string]bool) }; if budget.maskStack[ref] { return nil }; if activeSVGReferenceDepth(useStack, clipStack, budget)>=maxSVGReferenceDepth { return ErrDocumentTooComplex }
		parentViewportWidth, parentViewportHeight := budget.viewportWidth, budget.viewportHeight
		if parentViewportWidth <= 0 || parentViewportHeight <= 0 {
			parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		targetStyle := styleFor(n, parent)
		bounds, err := nodeGeometryBoundsWithViewport(n, ids, make(map[string]bool),
			parentViewportWidth, parentViewportHeight, targetStyle.fontSize, rootComputedFontSize(n), budget)
		if err != nil { return err }; if !bounds.valid || bounds.maxX<=bounds.minX || bounds.maxY<=bounds.minY{return nil}
		targetTransform,err:=nodeTransform(n); if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
		bbox:=matrix{a:bounds.maxX-bounds.minX,d:bounds.maxY-bounds.minY,e:bounds.minX,f:bounds.minY}
		maskUnits:=maskNode.attrs["maskUnits"]; regionMatrix:=m; x,y,w,h:=-0.1,-0.1,1.2,1.2
		if maskUnits=="" || maskUnits=="objectBoundingBox" {
			regionMatrix,err=multiplyFiniteMatrices(m,targetTransform);if err==nil{regionMatrix,err=multiplyFiniteMatrices(regionMatrix,bbox)};if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
		} else if maskUnits!="userSpaceOnUse" { return fmt.Errorf("unsupported maskUnits %q",maskUnits) } else {
			regionMatrix,err=multiplyFiniteMatrices(m,targetTransform);if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
			// The default region is expressed in the active user-space
			// viewport, not in the painted target's object bounds.
			x,y,w,h=-0.1*budget.viewportWidth,-0.1*budget.viewportHeight,1.2*budget.viewportWidth,1.2*budget.viewportHeight
		}
		coord:=func(key string, fallback float64) float64 {
			raw:=strings.TrimSpace(maskNode.attrs[key]); if raw=="" {return fallback}
			if strings.HasSuffix(raw,"%") {
				fraction:=number(strings.TrimSpace(strings.TrimSuffix(raw,"%")),math.NaN())/100
				if !finiteMatrixValue(fraction) {return fallback}
				if maskUnits=="userSpaceOnUse" {
					if key=="x"||key=="width" {return fraction*budget.viewportWidth}
					return fraction*budget.viewportHeight
				}
				return fraction
			}
			return number(raw,fallback)
		}
		x,y,w,h=coord("x",x),coord("y",y),coord("width",w),coord("height",h); if w<=0 || h<=0{return nil}
		regionMatrix,err=multiplyFiniteMatrices(regionMatrix,matrix{a:w,d:h,e:x,f:y});if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
		// Keep the transformed mask region as a quadrilateral. Its axis-aligned
		// bounds below are only a raster iteration bound; they must not widen
		// the actual clipping region when the target is rotated or skewed.
		regionInverse,invertible:=newAffineInverse(regionMatrix)
		if !invertible{return nil}
		pts:=[][2]float64{}; for _,p:=range [][2]float64{{0,0},{1,0},{0,1},{1,1}} {px,py:=regionMatrix.point(p[0],p[1]);pts=append(pts,[2]float64{px,py})}
		minX,minY,maxX,maxY:=pts[0][0],pts[0][1],pts[0][0],pts[0][1]; for _,p:=range pts[1:] {minX=math.Min(minX,p[0]);minY=math.Min(minY,p[1]);maxX=math.Max(maxX,p[0]);maxY=math.Max(maxY,p[1])}
		if math.IsNaN(minX)||math.IsNaN(minY)||math.IsNaN(maxX)||math.IsNaN(maxY)||math.IsInf(minX,0)||math.IsInf(minY,0)||math.IsInf(maxX,0)||math.IsInf(maxY,0){return nil}
		bounds:=dst.Bounds(); minX=math.Max(minX,float64(bounds.Min.X));minY=math.Max(minY,float64(bounds.Min.Y));maxX=math.Min(maxX,float64(bounds.Max.X));maxY=math.Min(maxY,float64(bounds.Max.Y));if maxX<=minX||maxY<=minY{return nil}
		region:=image.Rect(int(math.Floor(minX)),int(math.Floor(minY)),int(math.Ceil(maxX)),int(math.Ceil(maxY))); if region.Empty(){return nil}
		// Keep ordinary Mask intermediates bounded to the active region. A
		// Filter must see its complete SourceGraphic before the final Mask-region
		// clip: source pixels just outside the Mask can be shifted or blurred
		// into it. In that case retain the destination bounds for correctness.
		surfaceBounds := region
		if svgSubtreeHasFilter(n) || svgSubtreeHasFilter(maskNode) {
			surfaceBounds = dst.Bounds()
		}
		layer,releaseLayer,e:=budget.allocate(surfaceBounds); if e!=nil{return e}; defer releaseLayer(); maskLayer,releaseMask,e:=budget.allocate(surfaceBounds); if e!=nil{return e}; defer releaseMask()
		clone:=*n; clone.attrs=make(map[string]string,len(n.attrs)); for key,value:=range n.attrs {if key!="mask"{clone.attrs[key]=value}}
		if style,ok:=clone.attrs["style"];ok {decls:=cssDeclarations(style);delete(decls,"mask");kept:=make([]string,0,len(decls));for key,value:=range decls {kept=append(kept,key+":"+value)};clone.attrs["style"]=strings.Join(kept,";")}
		leaveMaskReference := enterSVGReferenceStackWithBudget(budget.maskStack, ref, budget)
		defer leaveMaskReference()
		if e := renderNode(layer, &clone, parent, m, gradients, patterns, ids, useStack, clipStack, budget); e != nil { return e }
		contentMatrix,composeErr:=multiplyFiniteMatrices(m,targetTransform);if composeErr!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}
		contentUnits:=maskNode.attrs["maskContentUnits"]; if contentUnits=="objectBoundingBox" {contentMatrix,composeErr=multiplyFiniteMatrices(contentMatrix,bbox);if composeErr!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}} else if contentUnits!="" && contentUnits!="userSpaceOnUse" {return fmt.Errorf("unsupported maskContentUnits %q",contentUnits)}
		maskStyle:=svgStyle{fill:color.Black,currentColor:color.Black,visibility:"visible",strokeWidth:1,opacity:1,fillOpacity:1,strokeOpacity:1,lineCap:"butt",lineJoin:"miter",miterLimit:4}; maskStyle=styleFor(maskNode,maskStyle)
		if raw:=strings.TrimSpace(maskNode.attrs["transform"]);raw!="" {local,e:=parseTransformList(raw);if e!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,e)};contentMatrix,e=multiplyFiniteMatrices(contentMatrix,local);if e!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,e)}}
		for _,child:=range maskNode.children {if e:=renderNode(maskLayer,child,maskStyle,contentMatrix,gradients,patterns,ids,useStack,clipStack,budget);e!=nil{return e}}
		maskType:strings.ToLower(strings.TrimSpace(nodeProperty(maskNode,"mask-type"))); if maskType==""{maskType="luminance"}; if maskType!="alpha" && maskType!="luminance"{return fmt.Errorf("unsupported mask-type %q",maskType)}
		// Only pixels intersecting the transformed mask region can contribute to
		// the final composite. Restrict coverage work to this clipped rectangle;
		// mask content outside it is intentionally ignored rather than cleared.
		for yy:=region.Min.Y;yy<region.Max.Y;yy++ {for xx:=region.Min.X;xx<region.Max.X;xx++ {i:=maskLayer.PixOffset(xx,yy);coverage:=0.0;const samples=4;for sy:=0;sy<samples;sy++{for sx:=0;sx<samples;sx++{u,v,ok:=regionInverse.point(regionMatrix,float64(xx)+(float64(sx)+0.5)/samples,float64(yy)+(float64(sy)+0.5)/samples);if ok&&u>=0&&u<1&&v>=0&&v<1{coverage++}}};coverage/=samples*samples;if coverage==0{maskLayer.Pix[i+3]=0;continue};a:=float64(maskLayer.Pix[i+3])/255*coverage;if maskType=="luminance" && a>0 {r:=float64(maskLayer.Pix[i])*255/float64(maskLayer.Pix[i+3])/255;g:=float64(maskLayer.Pix[i+1])*255/float64(maskLayer.Pix[i+3])/255;b:=float64(maskLayer.Pix[i+2])*255/float64(maskLayer.Pix[i+3])/255;linear:=func(v float64) float64 {if v<=0.04045{return v/12.92};return math.Pow((v+0.055)/1.055,2.4)}; a*=0.2126*linear(r)+0.7152*linear(g)+0.0722*linear(b)};maskLayer.Pix[i+3]=uint8(math.Max(0,math.Min(255,a*255+0.5)))}}
		for yy:=region.Min.Y;yy<region.Max.Y;yy++ {for xx:=region.Min.X;xx<region.Max.X;xx++ {i:=layer.PixOffset(xx,yy);mi:=maskLayer.PixOffset(xx,yy);a:=uint32(maskLayer.Pix[mi+3]);layer.Pix[i]=uint8(uint32(layer.Pix[i])*a/255);layer.Pix[i+1]=uint8(uint32(layer.Pix[i+1])*a/255);layer.Pix[i+2]=uint8(uint32(layer.Pix[i+2])*a/255);layer.Pix[i+3]=uint8(uint32(layer.Pix[i+3])*a/255);srcA:=layer.Pix[i+3];if srcA==0{continue};src:=color.NRGBA{R:uint8(min(255,uint32(layer.Pix[i])*255/uint32(srcA))),G:uint8(min(255,uint32(layer.Pix[i+1])*255/uint32(srcA))),B:uint8(min(255,uint32(layer.Pix[i+2])*255/uint32(srcA))),A:srcA};blend(dst,xx,yy,src)}}
		return nil
	}
	if filterRaw:=strings.TrimSpace(nodeProperty(n,"filter")); filterRaw!="" && !strings.EqualFold(filterRaw,"none") && !strings.EqualFold(filterRaw,"initial") && !strings.EqualFold(filterRaw,"unset") {
		ref:=parseGradientReference(filterRaw)
		if ref=="" { return fmt.Errorf("%w: filter reference",ErrUnsupportedElement) }
		return applySVGFilter(dst,n,parent,m,gradients,patterns,ids,useStack,clipStack,budget,ref)
	}
	if n.name=="g" || n.name=="svg" || n.name=="use" || n.name=="a" || n.name=="switch" {
		groupStyle:=styleFor(n,parent)
		opacity:=groupStyle.opacity
		if opacity<0 {opacity=0};if opacity>1 {opacity=1}
		parentViewportWidth, parentViewportHeight := budget.viewportWidth, budget.viewportHeight
		if parentViewportWidth <= 0 || parentViewportHeight <= 0 {
			parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		// Width/height describe the nested viewport in the containing
		// coordinate system. viewBox describes its user coordinate system and
		// must not replace the viewport dimensions when width/height are omitted.
		viewportWidth, viewportHeight := nestedSVGViewportSizeInParent(n, parentViewportWidth, parentViewportHeight, groupStyle.fontSize, rootComputedFontSize(n))
		overflow := strings.TrimSpace(nodeProperty(n,"overflow"))
		// Every nested <svg> establishes a viewport, including the default
		// 100%-by-100% viewport when width/height and viewBox are omitted.
		clipViewport := n.name=="svg" && viewportWidth > 0 && viewportHeight > 0 && !strings.EqualFold(overflow,"visible")
		if opacity<1 || clipViewport {
			layer,releaseLayer,allocErr:=budget.allocate(dst.Bounds());if allocErr!=nil{return allocErr};defer releaseLayer()
			childParent:=parent;childParent.opacity=opacity

			if err:=renderNodeContent(layer,n,childParent,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
			if clipViewport {
				clipTransform:=m
				if raw:=strings.TrimSpace(n.attrs["transform"]);raw!="" {
					local,err:=parseTransformList(raw);if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
					clipTransform,err=multiplyFiniteMatrices(clipTransform,local);if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
				}
				viewportX, viewportY := nestedSVGViewportOrigin(n, parentViewportWidth, parentViewportHeight, groupStyle.fontSize, rootComputedFontSize(n))
				if err:=compositeNestedSVGViewport(dst,layer,clipTransform,viewportX,viewportY,viewportWidth,viewportHeight,opacity);err!=nil{return err}
			} else { compositeOpacity(dst,layer,opacity) }
			return nil
		}
	}
	return renderNodeContent(dst,n,parent,m,gradients,patterns,ids,useStack,clipStack,budget)
}

// compositeNestedSVGViewport clips a nested SVG surface to its viewport in the
// parent user coordinate system before compositing it onto the destination.
func compositeNestedSVGViewport(dst, layer *image.RGBA, transform matrix, x, y, width, height, opacity float64) error {
	if width <= 0 || height <= 0 || opacity <= 0 { return nil }
	inverse, ok := newAffineInverse(transform)
	if !ok { return nil }
	// Surfaces normally share bounds, but keep compositing safe for callers
	// that provide offset or partially overlapping image rectangles.
	bounds := dst.Bounds().Intersect(layer.Bounds())
	for py:=bounds.Min.Y; py<bounds.Max.Y; py++ {
		for px:=bounds.Min.X; px<bounds.Max.X; px++ {
			ux, uy, ok := inverse.point(transform, float64(px)+0.5, float64(py)+0.5)
			if !ok || ux < x || ux >= x+width || uy < y || uy >= y+height { continue }
			i:=layer.PixOffset(px,py); a:=layer.Pix[i+3]; if a==0 { continue }
			c:=color.NRGBA{R:uint8(min(255,uint32(layer.Pix[i])*255/uint32(a))),G:uint8(min(255,uint32(layer.Pix[i+1])*255/uint32(a))),B:uint8(min(255,uint32(layer.Pix[i+2])*255/uint32(a))),A:uint8(float64(a)*opacity+0.5)}
			blend(dst,px,py,c)
		}
	}
	return nil
}

func svgSubtreeHasFilter(n *svgNode) bool {
	if n == nil {
		return false
	}
	if raw := strings.TrimSpace(nodeProperty(n, "filter")); raw != "" &&
		!strings.EqualFold(raw, "none") && !strings.EqualFold(raw, "initial") &&
		!strings.EqualFold(raw, "unset") {
		return true
	}
	for _, child := range n.children {
		if svgSubtreeHasFilter(child) {
			return true
		}
	}
	return false
}

func compositeMasked(dst,layer,mask *image.RGBA) {
	bounds := dst.Bounds().Intersect(layer.Bounds()).Intersect(mask.Bounds())
	for y:=bounds.Min.Y;y<bounds.Max.Y;y++ { for x:=bounds.Min.X;x<bounds.Max.X;x++ {
		mi,li:=mask.PixOffset(x,y),layer.PixOffset(x,y)
		ma,la:=uint32(mask.Pix[mi+3]),uint32(layer.Pix[li+3]);if ma==0||la==0{continue}
		a:=uint8(la*ma/255)
		src:=color.NRGBA{R:uint8(min(255,uint32(layer.Pix[li])*255/la)),G:uint8(min(255,uint32(layer.Pix[li+1])*255/la)),B:uint8(min(255,uint32(layer.Pix[li+2])*255/la)),A:a}
		blend(dst,x,y,src)
	} }
}

// compositeSurfaceOver applies a completed premultiplied foreground surface
// to the destination using source-over compositing. The optional opacity is
// applied to the foreground alpha, not baked into its intermediate pixels.
func compositeSurfaceOver(dst, layer *image.RGBA, opacity float64) {
	if opacity <= 0 {
		return
	}
	bounds := dst.Bounds().Intersect(layer.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			i := layer.PixOffset(x, y)
			a := layer.Pix[i+3]
			if a == 0 {
				continue
			}
			c := color.NRGBA{
				R: uint8(min(255, uint32(layer.Pix[i])*255/uint32(a))),
				G: uint8(min(255, uint32(layer.Pix[i+1])*255/uint32(a))),
				B: uint8(min(255, uint32(layer.Pix[i+2])*255/uint32(a))),
				A: uint8(float64(a)*opacity + 0.5),
			}
			blend(dst, x, y, c)
		}
	}
}

func compositeOpacity(dst, layer *image.RGBA, opacity float64) {
	compositeSurfaceOver(dst, layer, opacity)
}

// nestedSVGViewportMatrix applies a nested SVG element's x/y origin and viewBox mapping.
func nestedSVGLengthWithFont(raw string, fallback, reference, fontSize, rootFontSize float64) float64 {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if strings.HasSuffix(raw, "%") {
		value := number(strings.TrimSpace(strings.TrimSuffix(raw, "%")), math.NaN())
		if !finiteMatrixValue(value) { return fallback }
		return reference * value / 100
	}
	for _, unit := range []struct{ suffix string; scale float64 }{
		// CSS absolute lengths are defined relative to the 96dpi CSS pixel.
		{"rem", rootFontSize}, {"em", fontSize}, {"ex", fontSize * 0.5},
		{"in", 96}, {"cm", 96 / 2.54}, {"mm", 96 / 25.4},
		{"q", 96 / 101.6}, {"pt", 96 / 72}, {"pc", 16}, {"px", 1},
	} {
		if strings.HasSuffix(raw, unit.suffix) {
			value, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(raw, unit.suffix)), 64)
			resolved := value * unit.scale
			if err != nil || !finiteMatrixValue(resolved) { return fallback }
			return resolved
		}
	}
	return number(raw, fallback)
}

func svgViewportLength(raw string, fallback, reference, fontSize, rootFontSize float64) float64 {
	value := nestedSVGLengthWithFont(raw, fallback, reference, fontSize, rootFontSize)
	if !finiteMatrixValue(value) {
		return fallback
	}
	return value
}

func svgImageDimensionIsAuto(raw string) bool {
	raw = strings.TrimSpace(raw)
	return raw == "" || strings.EqualFold(raw, "auto")
}

// svgGeometryProperty resolves SVG geometry properties through the CSS
// cascade and substitutes custom properties at computed-value time, so
// measurement and painting use the same winning, computed declaration.
func svgGeometryProperty(n *svgNode, key string) string {
	if n == nil { return "" }
	value, ok := styleProperty(n, key)
	if !ok { return "" }
	value = strings.TrimSpace(value)
	// Geometry properties are non-inherited by default, but the CSS-wide
	// keywords still have their ordinary computed-value meanings.
	switch strings.ToLower(value) {
	case "inherit":
		return svgGeometryProperty(n.parent, key)
	case "initial", "unset", "revert", "revert-layer":
		// The SVG geometry property's initial value is represented by an
		// absent geometry value in this renderer (zero/auto is selected by
		// the property-specific length consumer).
		return ""
	}
	resolved, err := resolveCSSVariables(n, value)
	if err != nil {
		// Invalid-at-computed-value geometry declarations use the property's
		// initial value rather than falling back to a lower-priority attribute.
		return ""
	}
	return strings.TrimSpace(resolved)
}

// svgRectCornerRadii resolves SVG 2 rx/ry geometry properties. Percentages
// use the corresponding viewport axis; auto copies the other resolved radius.
// The used radii are clamped so rounded corners cannot overlap.
func svgCornerRadii(rawRX, rawRY string, viewportWidth, viewportHeight, width, height, fontSize, rootFontSize float64, clampToBox bool) (float64, float64) {
	resolve := func(raw string, reference float64) (float64, bool) {
		raw = strings.TrimSpace(raw)
		if raw == "" || strings.EqualFold(raw, "auto") { return 0, false }
		value := nestedSVGLengthWithFont(raw, math.NaN(), reference, fontSize, rootFontSize)
		if !finiteMatrixValue(value) || value < 0 { return 0, false }
		return value, true
	}
	rx, hasRX := resolve(rawRX, viewportWidth)
	ry, hasRY := resolve(rawRY, viewportHeight)
	switch {
	case !hasRX && !hasRY:
		rx, ry = 0, 0
	case !hasRX:
		rx = ry
	case !hasRY:
		ry = rx
	}
	if clampToBox {
		if rx > width/2 { rx = width/2 }
		if ry > height/2 { ry = height/2 }
	}
	return rx, ry
}

func svgRectCornerRadii(rawRX, rawRY string, viewportWidth, viewportHeight, width, height, fontSize, rootFontSize float64) (float64, float64) {
	return svgCornerRadii(rawRX, rawRY, viewportWidth, viewportHeight, width, height, fontSize, rootFontSize, true)
}

func svgEllipseRadii(rawRX, rawRY string, viewportWidth, viewportHeight, fontSize, rootFontSize float64) (float64, float64) {
	return svgCornerRadii(rawRX, rawRY, viewportWidth, viewportHeight, 0, 0, fontSize, rootFontSize, false)
}

// svgCircleRadius resolves the SVG 2 r geometry property. A negative or
// invalid radius has the initial used value zero and disables the circle.
func svgCircleRadius(raw string, viewportWidth, viewportHeight, fontSize, rootFontSize float64) float64 {
	value := svgViewportLength(raw, 0, svgViewportNormalizedDiagonal(viewportWidth, viewportHeight), fontSize, rootFontSize)
	if !finiteMatrixValue(value) || value < 0 { return 0 }
	return value
}


// svgImageConcreteSize applies SVG 2 image auto-sizing after intrinsic image
// dimensions are known. Explicit lengths retain the current viewport basis.
func svgImageConcreteSize(rawWidth, rawHeight string, viewportWidth, viewportHeight, fontSize, rootFontSize, intrinsicWidth, intrinsicHeight float64) (float64, float64, error) {
	widthAuto, heightAuto := svgImageDimensionIsAuto(rawWidth), svgImageDimensionIsAuto(rawHeight)
	width := svgViewportLength(rawWidth, 0, viewportWidth, fontSize, rootFontSize)
	height := svgViewportLength(rawHeight, 0, viewportHeight, fontSize, rootFontSize)
	if widthAuto { width = 0 }
	if heightAuto { height = 0 }
	if width < 0 || height < 0 {
		return 0, 0, errors.New("negative SVG image dimensions")
	}
	if widthAuto || heightAuto {
		if intrinsicWidth <= 0 || intrinsicHeight <= 0 || !finiteMatrixValue(intrinsicWidth) || !finiteMatrixValue(intrinsicHeight) {
			return 0, 0, errors.New("SVG image has invalid intrinsic dimensions")
		}
		ratio := intrinsicWidth / intrinsicHeight
		switch {
		case widthAuto && heightAuto:
			width, height = intrinsicWidth, intrinsicHeight
		case widthAuto:
			width = height * ratio
		case heightAuto:
			height = width / ratio
		}
	}
	if !finiteMatrixValue(width) || !finiteMatrixValue(height) {
		return 0, 0, errors.New("SVG image dimensions are not finite")
	}
	return width, height, nil
}


func svgViewportNormalizedDiagonal(width, height float64) float64 {
	if !finiteMatrixValue(width) || !finiteMatrixValue(height) || width < 0 || height < 0 {
		return math.NaN()
	}
	return math.Hypot(width, height) / math.Sqrt2
}

func nestedSVGLength(raw string, fallback, reference float64) float64 {
	return nestedSVGLengthWithFont(raw, fallback, reference, 16, 16)
}

// validUseViewportDimensionOverride reports whether a use-level dimension is
// a valid non-negative value. SVG 2 ignores negative or malformed overrides,
// allowing the referenced svg/symbol dimension to remain the used value.
func validUseViewportDimensionOverride(raw string, fontSize, rootFontSize float64) bool {
	value := nestedSVGLengthWithFont(raw, math.NaN(), 1, fontSize, rootFontSize)
	return finiteMatrixValue(value) && value >= 0
}

func nestedSVGParentViewportSize(parent matrix, dst image.Rectangle) (float64, float64) {
	// The destination bounds describe the axis-aligned extent of the
	// transformed viewport. For a non-singular affine transform, recover the
	// source viewport dimensions by solving:
	//
	//   dstWidth  = |a|*width + |c|*height
	//   dstHeight = |b|*width + |d|*height
	//
	// Using only the lengths of the matrix columns ignores the cross-axis
	// contribution of skew and can substantially mis-estimate percentages.
	a, b := math.Abs(parent.a), math.Abs(parent.b)
	c, d := math.Abs(parent.c), math.Abs(parent.d)
	dstWidth, dstHeight := float64(dst.Dx()), float64(dst.Dy())
	determinant := a*d - b*c
	if finiteMatrixValue(determinant) && math.Abs(determinant) > 1e-12 {
		width := (dstWidth*d - c*dstHeight) / determinant
		height := (a*dstHeight - b*dstWidth) / determinant
		if width > 0 && height > 0 && finiteMatrixValue(width) && finiteMatrixValue(height) {
			return width, height
		}
	}

	// Singular transforms (for example a 45-degree rotation, whose absolute
	// extent matrix has dependent rows) do not uniquely determine both source
	// dimensions. Retain the prior finite scale estimate as a deterministic
	// fallback rather than inventing a solution.
	sx := math.Hypot(parent.a, parent.b)
	sy := math.Hypot(parent.c, parent.d)
	parentWidth, parentHeight := 0.0, 0.0
	if sx > 0 && finiteMatrixValue(sx) { parentWidth = dstWidth / sx }
	if sy > 0 && finiteMatrixValue(sy) { parentHeight = dstHeight / sy }
	return parentWidth, parentHeight
}

func nestedSVGViewportProperty(n *svgNode, key string) string {
	value, ok := styleProperty(n, key)
	if !ok { return "" }
	resolved, err := resolveCSSVariables(n, value)
	if err != nil {
		// An unresolved/cyclic var() invalidates the winning CSS value at
		// computed-value time; nested viewport dimensions then use their
		// initial auto fallback and x/y use their initial zero fallback.
		return ""
	}
	return strings.TrimSpace(resolved)
}

func nestedSVGViewportSizeInParent(n *svgNode, parentWidth, parentHeight, fontSize, rootFontSize float64) (float64, float64) {
	return nestedSVGLengthWithFont(nestedSVGViewportProperty(n, "width"), parentWidth, parentWidth, fontSize, rootFontSize), nestedSVGLengthWithFont(nestedSVGViewportProperty(n, "height"), parentHeight, parentHeight, fontSize, rootFontSize)
}

// SVG x/y percentages are resolved against the containing viewport, not this
// nested SVG element's own width and height.
func nestedSVGViewportOrigin(n *svgNode, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize float64) (float64, float64) {
	return nestedSVGLengthWithFont(nestedSVGViewportProperty(n, "x"), 0, parentViewportWidth, fontSize, rootFontSize), nestedSVGLengthWithFont(nestedSVGViewportProperty(n, "y"), 0, parentViewportHeight, fontSize, rootFontSize)
}

func nestedSVGViewportMatrix(n *svgNode, parent matrix, viewportWidth, viewportHeight, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize float64) (matrix, bool, error) {
	x, y := nestedSVGViewportOrigin(n, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize)
	_, hasWidth := styleProperty(n, "width")
	_, hasHeight := styleProperty(n, "height")
	// viewportWidth/Height are already resolved against the containing
	// viewport by nestedSVGViewportSizeInParent. Re-parsing percentages here
	// would resolve them against the intermediate value a second time.
	width, height := viewportWidth, viewportHeight
	if hasWidth && width <= 0 || hasHeight && height <= 0 { return parent, false, nil }
	viewX, viewY, viewWidth, viewHeight, hasViewBox, err := parseViewBox(n.attrs["viewBox"])
	if err != nil { return matrix{}, false, err }
	local := matrix{a: 1, d: 1, e: x, f: y}
	if hasViewBox {
		// A zero viewBox extent makes this SVG element non-rendering. A
		// negative extent is handled by parseViewBox as an absent viewBox.
		if viewWidth == 0 || viewHeight == 0 { return parent, false, nil }
		if width <= 0 || height <= 0 { return matrix{}, false, errors.New("nested SVG has no usable viewport") }
		scaleX, scaleY := width/viewWidth, height/viewHeight
		preserveAspectRatio, err := computedPreserveAspectRatio(n)
		if err != nil { return matrix{}, false, err }
		align, mode, err := parsePreserveAspectRatio(preserveAspectRatio)
		if err != nil { return matrix{}, false, err }
		var tx, ty float64
		if align != "none" {
			scale := math.Min(scaleX, scaleY)
			if mode == "slice" { scale = math.Max(scaleX, scaleY) }
			extraX, extraY := width-viewWidth*scale, height-viewHeight*scale
			offsetX, offsetY := 0.0, 0.0
			if strings.HasPrefix(align, "xMid") { offsetX = extraX/2 } else if strings.HasPrefix(align, "xMax") { offsetX = extraX }
			if strings.HasSuffix(align, "YMid") { offsetY = extraY/2 } else if strings.HasSuffix(align, "YMax") { offsetY = extraY }
			scaleX, scaleY = scale, scale
			tx, ty = offsetX-viewX*scale, offsetY-viewY*scale
		} else { tx, ty = -viewX*scaleX, -viewY*scaleY }
		mapping := matrix{a: scaleX, d: scaleY, e: tx, f: ty}
		local, err = multiplyFiniteMatrices(local, mapping)
		if err != nil { return matrix{}, false, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err) }
	}
	result, err := multiplyFiniteMatrices(parent, local)
	if err != nil { return matrix{}, false, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err) }
	return result, true, nil
}

// systemLanguageMatches evaluates SVG 2 language matching. A preferred user
// language matches a candidate tag exactly or as a hyphen-delimited prefix.
func isASCIIAlphaString(s string) bool {
	if s == "" { return false }
	for i := 0; i < len(s); i++ { c := s[i]; if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z')) { return false } }
	return true
}

func isASCIIAlnumString(s string) bool {
	if s == "" { return false }
	for i := 0; i < len(s); i++ { c := s[i]; if !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) { return false } }
	return true
}

// validLanguageTag checks the BCP 47 language-tag grammar (RFC 5646).
// It validates syntax without attempting registry-based canonicalization.
func isGrandfatheredLanguageTag(tag string) bool {
	switch tag {
	case "art-lojban", "cel-gaulish", "en-gb-oed", "i-ami", "i-bnn", "i-default", "i-enochian", "i-hak", "i-klingon", "i-lux", "i-mingo", "i-navajo", "i-pwn", "i-tao", "i-tay", "i-tsu", "no-bok", "no-nyn", "sgn-be-fr", "sgn-be-nl", "sgn-ch-de", "zh-guoyu", "zh-hakka", "zh-min", "zh-min-nan", "zh-xiang":
		return true
	default:
		return false
	}
}
func validLanguageTag(value string) bool {
	if value == "" || len(value) > 255 { return false }
	// BCP 47 language tags are ASCII; reject non-ASCII before case folding so
	// Unicode characters that lowercase into ASCII cannot become valid tags.
	for i := 0; i < len(value); i++ {
		c := value[i]
		if c != '-' && !((c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9')) { return false }
	}
	tag := strings.ToLower(value)
	if isGrandfatheredLanguageTag(tag) { return true }
	parts := strings.Split(tag, "-")
	for _, part := range parts { if part == "" || len(part) > 8 || !isASCIIAlnumString(part) { return false } }
	i := 0
	if parts[0] == "x" {
		if len(parts) < 2 { return false };
		for _, part := range parts[1:] { if len(part) > 8 { return false } };
		return true
	}
	language := parts[i]
	if isASCIIAlphaString(language) && len(language) >= 2 && len(language) <= 3 {
		i++
		for extlangs := 0; i < len(parts) && extlangs < 3 && len(parts[i]) == 3 && isASCIIAlphaString(parts[i]); extlangs++ { i++ }
	} else if isASCIIAlphaString(language) && (len(language) == 4 || (len(language) >= 5 && len(language) <= 8)) {
		i++
	} else { return false }
	if i < len(parts) && len(parts[i]) == 4 && isASCIIAlphaString(parts[i]) { i++ }
	if i < len(parts) && ((len(parts[i]) == 2 && isASCIIAlphaString(parts[i])) || (len(parts[i]) == 3 && isASCIIDigitString(parts[i]))) { i++ }
	variants := make(map[string]bool)
	for i < len(parts) {
		part := parts[i]
		isVariant := (len(part) >= 5 && len(part) <= 8) || (len(part) == 4 && part[0] >= '0' && part[0] <= '9')
		if !isVariant { break }
		if variants[part] { return false }; variants[part] = true; i++
	}
	singletons := make(map[byte]bool)
	for i < len(parts) && len(parts[i]) == 1 && parts[i] != "x" {
		singleton := parts[i][0]; if singletons[singleton] { return false }; singletons[singleton] = true; i++
		start := i; for i < len(parts) && len(parts[i]) >= 2 { i++ }; if i == start { return false }
	}
	if i < len(parts) && parts[i] == "x" {
		i++; start := i; for i < len(parts) { if len(parts[i]) > 8 { return false }; i++ }; if i == start { return false }
	}
	return i == len(parts)
}

func isASCIIDigitString(s string) bool {
	if s == "" { return false }; for i := 0; i < len(s); i++ { if s[i] < '0' || s[i] > '9' { return false } }; return true
}

func systemLanguageMatches(value string, preferred []string) bool {
	for _, rawTag := range strings.Split(value, ",") {
		tag := strings.TrimSpace(rawTag)
		if !validLanguageTag(tag) { continue }
		tag = lowerASCII(tag)
		for _, rawLanguage := range preferred {
			language := strings.TrimSpace(rawLanguage)
			if !validLanguageTag(language) { continue }
			language = lowerASCII(language)
			if tag == language || strings.HasPrefix(tag, language+"-") { return true }
		}
	}
	return false
}

func isSVGWhitespace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f'
}

// requiredExtensionsSupported implements the all-of test for SVG extension
// URI tokens. The renderer currently has no registered extension handlers,
// so production calls pass a nil capability set and reject every non-empty
// requirement. Keeping the capability set explicit makes future additions
// auditable against actual implemented extension behavior.
func requiredExtensionsSupported(value string, supported map[string]struct{}) bool {
	tokens := strings.FieldsFunc(value, isSVGWhitespace)
	if len(tokens) == 0 { return false }
	for _, token := range tokens { if _, ok := supported[token]; !ok { return false } }
	return true
}

// conditionalProcessingMatches applies the SVG conditional-processing tests
// to any element. This renderer advertises no requiredExtensions URIs.
func conditionalProcessingMatches(n *svgNode, preferred []string) bool {
	if n == nil { return false }
	if value, present := n.attrs["requiredExtensions"]; present && !requiredExtensionsSupported(value, nil) { return false }
	if value, present := n.attrs["systemLanguage"]; present && !systemLanguageMatches(value, preferred) { return false }
	return true
}
func renderNodeContent(dst *image.RGBA,n *svgNode,parent svgStyle,m matrix,gradients map[string]*svgGradient,patterns map[string]*svgPattern,ids map[string]*svgNode,useStack map[string]bool,clipStack map[string]bool,budget *temporarySurfaceBudget) error {
	// Enter scopes at the content boundary rather than the outer renderNode
	// wrapper. ClipPath, Mask, and Filter render a clone of their target via
	// renderNode; placing the scope here ensures that clone enters exactly one
	// frame instead of duplicating the target's scope.
	var backgroundFrame *backgroundContext
	if n.name == "g" || n.name == "svg" || n.name == "switch" {
		value, err := computedEnableBackground(n, budget.currentEnableBackground())
		if err != nil {
			return err
		}
		restoreBackground := budget.pushBackgroundScope(value)
		defer restoreBackground()
		backgroundFrame = budget.background
	}
	// Resolve computed font context before geometry lengths such as em/ex/rem.
	containerStyle := styleFor(n, parent)
	rootFontSize := rootComputedFontSize(n)
	viewportWidth, viewportHeight := 0.0, 0.0
	parentViewportWidth, parentViewportHeight := 0.0, 0.0
	if n.name == "svg" {
		parentViewportWidth, parentViewportHeight = budget.viewportWidth, budget.viewportHeight
		if parentViewportWidth <= 0 || parentViewportHeight <= 0 {			parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())		}
		viewportWidth, viewportHeight = nestedSVGViewportSizeInParent(n, parentViewportWidth, parentViewportHeight, containerStyle.fontSize, rootFontSize)
	}
	viewBoxX, viewBoxY, viewBoxWidth, viewBoxHeight := 0.0, 0.0, 0.0, 0.0
	hasViewBox := false
	if n.name == "svg" {
		var viewBoxErr error
		viewBoxX, viewBoxY, viewBoxWidth, viewBoxHeight, hasViewBox, viewBoxErr = parseViewBox(n.attrs["viewBox"])
		if viewBoxErr != nil { return viewBoxErr }
	}
	if n.name == "svg" {
		// Descendant percentages use the nested SVG's user coordinate viewport.
		// A viewBox changes both its extent and its origin; without one, the
		// nested viewport starts at the local origin.
		contextWidth, contextHeight := viewportWidth, viewportHeight
		contextOriginX, contextOriginY := 0.0, 0.0
		if hasViewBox {
			contextWidth, contextHeight = viewBoxWidth, viewBoxHeight
			contextOriginX, contextOriginY = viewBoxX, viewBoxY
		}
		restoreViewport := budget.pushViewport(contextWidth, contextHeight, contextOriginX, contextOriginY)
		defer restoreViewport()
	}
	if raw:=strings.TrimSpace(n.attrs["transform"]);raw!="" {
		local,err:=parseTransformList(raw);if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
		m,err=multiplyFiniteMatrices(m,local);if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
	}
	if n.name == "svg" {
		var visible bool
		var err error
		m, visible, err = nestedSVGViewportMatrix(n, m, viewportWidth, viewportHeight, parentViewportWidth, parentViewportHeight, containerStyle.fontSize, rootFontSize)
		if err != nil { return err }
		if !visible { return nil }
	}
	if backgroundFrame != nil {
		if err := configureBackgroundRegion(backgroundFrame, m, dst.Bounds()); err != nil {
			return err
		}
		if err := budget.seedCurrentBackgroundScope(dst); err != nil {
			return err
		}
	}
	s:=containerStyle
	// A nested container with descendant BackgroundImage/BackgroundAlpha
	// consumers needs a private, incrementally updated snapshot. The completed
	// container contribution is published to its enclosing snapshot only once,
	// after all child-level filters have observed their preceding siblings.
	if backgroundFrame != nil && backgroundFrame.mode == enableBackgroundAccumulate &&
		containerHasDescendantBackgroundFilter(n, ids) && nearestBackgroundNewFrame(budget) != nil {
		restoreSnapshot, snapshotErr := budget.pushBackgroundSnapshot(dst.Bounds())
		if snapshotErr != nil {
			return snapshotErr
		}
		defer restoreSnapshot()
	}
	drawVisible:=s.visibility!="hidden"&&s.visibility!="collapse"
	switch n.name {
	case "svg","g","a","switch":
	case "title","desc","metadata","defs":
		return nil
	case "rect":
		if !drawVisible { break }
		viewportWidth, viewportHeight := budget.viewportWidth, budget.viewportHeight
		if viewportWidth <= 0 || viewportHeight <= 0 {
			viewportWidth, viewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		rootFontSize := rootComputedFontSize(n)
		x := svgViewportLength(svgGeometryProperty(n, "x"), 0, viewportWidth, s.fontSize, rootFontSize)
		y := svgViewportLength(svgGeometryProperty(n, "y"), 0, viewportHeight, s.fontSize, rootFontSize)
		w := svgViewportLength(svgGeometryProperty(n, "width"), 0, viewportWidth, s.fontSize, rootFontSize)
		h := svgViewportLength(svgGeometryProperty(n, "height"), 0, viewportHeight, s.fontSize, rootFontSize)
		// Negative width/height are invalid geometry values: the rect is
		// not rendered, but the rest of the SVG document remains renderable.
		if w < 0 || h < 0 { break }
		// SVG rectangles with a zero width or height are non-rendering
		// geometry; they must not paint stroke or vertex markers.
		if w == 0 || h == 0 { break }
		radiusX, radiusY := svgRectCornerRadii(svgGeometryProperty(n, "rx"), svgGeometryProperty(n, "ry"),
			viewportWidth, viewportHeight, w, h, s.fontSize, rootFontSize)
		local:=roundedRectPath(x,y,w,h,radiusX,radiusY,0.25/matrixMaxScale(m))
		fillShape(dst,[][]pathPoint{local},s,m,gradients,patterns,floatBounds{minX:x,minY:y,maxX:x+w,maxY:y+h,valid:true})
		renderStrokePaint(dst,local,true,s,m,gradients,patterns)
		// Marker placement follows the rectangle's semantic path vertices,
		// not the flattened samples used to rasterize its rounded corners.
		markerPoints := roundedRectMarkerVertices(x, y, w, h, radiusX, radiusY)
		if err:=renderMarkers(dst,n,[][]pathPoint{markerPoints},[]bool{true},nil,nil,s,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
	case "circle","ellipse":
		if !drawVisible { break }
		viewportWidth, viewportHeight := budget.viewportWidth, budget.viewportHeight
		if viewportWidth <= 0 || viewportHeight <= 0 {
			viewportWidth, viewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		rootFontSize := rootComputedFontSize(n)
		cx := svgViewportLength(svgGeometryProperty(n, "cx"), 0, viewportWidth, s.fontSize, rootFontSize)
		cy := svgViewportLength(svgGeometryProperty(n, "cy"), 0, viewportHeight, s.fontSize, rootFontSize)
		rx, ry := 0.0, 0.0
		if n.name == "circle" {
			r := svgCircleRadius(svgGeometryProperty(n, "r"), viewportWidth, viewportHeight, s.fontSize, rootFontSize)
			rx, ry = r, r
		} else {
			rx, ry = svgEllipseRadii(svgGeometryProperty(n, "rx"), svgGeometryProperty(n, "ry"), viewportWidth, viewportHeight, s.fontSize, rootFontSize)
		}
		// A circle/ellipse with a zero used radius is disabled by SVG and
		// must not emit marker artwork at its degenerate centerline.
		if rx == 0 || ry == 0 { break }
		local:=ellipseFloatPolygon(cx,cy,rx,ry,identity(),adaptiveEllipseSegments(rx,ry,m))
		fillShape(dst,[][]pathPoint{local},s,m,gradients,patterns,floatBounds{minX:cx-rx,minY:cy-ry,maxX:cx+rx,maxY:cy+ry,valid:true})
		renderStrokePaint(dst,local,true,s,m,gradients,patterns)
		// SVG 2 defines circle and ellipse through four quarter-arc
		// segments. Use those semantic vertices and analytic tangents for
		// markers; adaptive polygon samples are only for raster painting.
		markerPoints, markerIncoming, markerOutgoing := ellipseMarkerGeometry(cx, cy, rx, ry)
		if err:=renderMarkers(dst,n,[][]pathPoint{markerPoints},[]bool{true},[][]pathPoint{markerIncoming},[][]pathPoint{markerOutgoing},s,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
	case "line":
		if !drawVisible { break }
		viewportWidth, viewportHeight := budget.viewportWidth, budget.viewportHeight
		if viewportWidth <= 0 || viewportHeight <= 0 {
			viewportWidth, viewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		rootFontSize := rootComputedFontSize(n)
		local := []pathPoint{
			{svgViewportLength(svgGeometryProperty(n, "x1"), 0, viewportWidth, s.fontSize, rootFontSize), svgViewportLength(svgGeometryProperty(n, "y1"), 0, viewportHeight, s.fontSize, rootFontSize)},
			{svgViewportLength(svgGeometryProperty(n, "x2"), 0, viewportWidth, s.fontSize, rootFontSize), svgViewportLength(svgGeometryProperty(n, "y2"), 0, viewportHeight, s.fontSize, rootFontSize)},
		}
		renderStrokePaint(dst,local,false,s,m,gradients,patterns)
		if err:=renderMarkers(dst,n,[][]pathPoint{local},[]bool{false},nil,nil,s,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
	case "polygon","polyline":
		if !drawVisible { break }
		local:=parseFloatPoints(n.attrs["points"])
		if n.name=="polygon" { if bounds, ok := geometryFloatBounds([][]pathPoint{local}); ok { fillShape(dst,[][]pathPoint{local},s,m,gradients,patterns,bounds) } }
		renderStrokePaint(dst,local,n.name=="polygon",s,m,gradients,patterns)
		markerPoints:=local
		if n.name=="polygon" && len(local)>0 {
			// The equivalent path for a polygon closes back to its first vertex.
			markerPoints=append(append([]pathPoint(nil),local...),local[0])
		}
		if err:=renderMarkers(dst,n,[][]pathPoint{markerPoints},[]bool{n.name=="polygon"},nil,nil,s,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
	case "path":
		if !drawVisible { break }
		if err:=renderPathElement(dst,n,s,m,gradients,patterns);err!=nil{return err}
		pathData,err:=svgPathData(n);if err!=nil{return fmt.Errorf("invalid path data: %w",err)}
		paths,err:=parsePathWithTolerance(pathData,0.25/matrixMaxScale(m));if err!=nil{return err}
		markerPoints:=make([][]pathPoint,0,len(paths));closed:=make([]bool,0,len(paths));incoming:=make([][]pathPoint,0,len(paths));outgoing:=make([][]pathPoint,0,len(paths))
		for _,subpath:=range paths{points:=subpath.vertices;if len(points)==0{points=subpath.points};markerPoints=append(markerPoints,points);closed=append(closed,subpath.closed);incoming=append(incoming,subpath.incoming);outgoing=append(outgoing,subpath.outgoing)}
		if err:=renderMarkers(dst,n,markerPoints,closed,incoming,outgoing,s,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
	case "use":
		href, hasHref := n.attrs["href"]
		if !hasHref {
			href = n.attrs["xlink:href"]
		}
		id:=parseSVGLocalFragmentReference(strings.TrimSpace(href))
		target:=ids[id]
		if id!="" && target!=nil && !useStack[id] {
			if activeSVGReferenceDepth(useStack, clipStack, budget)>=maxSVGReferenceDepth { return ErrDocumentTooComplex }
			parentViewportWidth, parentViewportHeight := budget.viewportWidth, budget.viewportHeight
			if parentViewportWidth <= 0 || parentViewportHeight <= 0 {
				parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
			}
			useX := nestedSVGLengthWithFont(svgGeometryProperty(n, "x"), 0, parentViewportWidth, s.fontSize, rootComputedFontSize(n))
			useY := nestedSVGLengthWithFont(svgGeometryProperty(n, "y"), 0, parentViewportHeight, s.fontSize, rootComputedFontSize(n))
			useMatrix,composeErr:=multiplyFiniteMatrices(m,matrix{a:1,d:1,e:useX,f:useY});if composeErr!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}
			// A use instance is a reference to the target, not a direct rendering
			// of the referenced element. SVG 2 explicitly says conditional
			// processing does not prevent successful referencing via use. Remove
			// only the target root's tests; descendants still undergo their own
			// conditional-processing checks when rendered in this instance.
			clone := *target
			clone.attrs = make(map[string]string, len(target.attrs)+2)
			for key, value := range target.attrs { clone.attrs[key] = value }
			delete(clone.attrs, "requiredExtensions")
			delete(clone.attrs, "systemLanguage")
			instance := &clone
			if target.name == "symbol" {
				// A symbol is a reusable template, not a directly painted
				// graphics element. When instantiated by use, it establishes
				// an SVG viewport whose dimensions come from the use element.
				clone.name = "svg"
				delete(clone.attrs, "x")
				delete(clone.attrs, "y")
				if width := svgGeometryProperty(n, "width"); width != "" && validUseViewportDimensionOverride(width, s.fontSize, rootComputedFontSize(n)) {
					clone.attrs["width"] = width
				}
				if height := svgGeometryProperty(n, "height"); height != "" && validUseViewportDimensionOverride(height, s.fontSize, rootComputedFontSize(n)) {
					clone.attrs["height"] = height
				}
			}
			// SVG 2 defines the referenced use subtree's context element as
			// the use element itself. Capture its computed fill and stroke so
			// context-fill/context-stroke inside the instance resolve against
			// this use instance (and so nested use elements can establish a new
			// context from their own computed paint).
			useContext := s
			scope := cssCustomPropertyScope{host: n, targetRoot: target, instanceRoot: instance}
			if len(s.customPropertyFallback) > 0 { scope.hostBoundary = s.customPropertyFallback[0].targetRoot }
			useContext.customPropertyFallback = append([]cssCustomPropertyScope{scope}, s.customPropertyFallback...)
			useContext.contextFill, useContext.contextFillRef = s.fill, s.fillRef
			useContext.contextStroke, useContext.contextStrokeRef = s.stroke, s.strokeRef
			// Context paints use the complete referenced instance geometry as
			// their objectBoundingBox frame, not each descendant's local bounds.
			contextBounds, boundsErr := nodeGeometryBoundsWithViewport(instance, ids, make(map[string]bool), parentViewportWidth, parentViewportHeight, s.fontSize, rootComputedFontSize(n), budget)
			if boundsErr != nil { return boundsErr }
			contextTransform, transformErr := nodeTransform(instance)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			contextFrameTransform, transformErr := multiplyFiniteMatrices(useMatrix, contextTransform)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			if s.fillPaintContext {
				// The computed paint may itself be context-fill/context-stroke
				// inherited from an enclosing use. Preserve that originating
				// paint-server frame instead of rebasing it to this nested use.
				useContext.contextFillBounds, useContext.contextFillTransform, useContext.contextFillUserTransform = s.fillPaintBounds, s.fillPaintTransform, s.fillPaintUserTransform
			} else {
				useContext.contextFillBounds, useContext.contextFillTransform, useContext.contextFillUserTransform = contextBounds, contextFrameTransform, useMatrix
			}
			if s.strokePaintContext {
				useContext.contextStrokeBounds, useContext.contextStrokeTransform, useContext.contextStrokeUserTransform = s.strokePaintBounds, s.strokePaintTransform, s.strokePaintUserTransform
			} else {
				useContext.contextStrokeBounds, useContext.contextStrokeTransform, useContext.contextStrokeUserTransform = contextBounds, contextFrameTransform, useMatrix
			}
			err := renderWithSVGReferenceStack(useStack, id, func() error {
				return renderNode(dst, instance, useContext, useMatrix, gradients, patterns, ids, useStack, clipStack, budget)
			}, budget)
			if err != nil { return err }
		}
	case "image":
		if !drawVisible { break }
		if err := drawSVGImage(dst, n, m, s.opacity, budget, s.fontSize, rootComputedFontSize(n)); err != nil { return err }
	case "text","filter","mask","clipPath":
		return fmt.Errorf("%w: %s",ErrUnsupportedElement,n.name)
	default:
		return fmt.Errorf("%w: %s",ErrUnsupportedElement,n.name)
	}
	childStyle:=s
	if n.name=="g" || n.name=="svg" || n.name=="a" || n.name=="switch" { childStyle.opacity=1 }
	previousViewportWidth, previousViewportHeight := budget.viewportWidth, budget.viewportHeight
	previousViewportOriginX, previousViewportOriginY := budget.viewportOriginX, budget.viewportOriginY
	if n.name == "svg" {
		budget.viewportWidth, budget.viewportHeight = viewportWidth, viewportHeight
		budget.viewportOriginX, budget.viewportOriginY = 0, 0
		if hasViewBox {
			budget.viewportWidth, budget.viewportHeight = viewBoxWidth, viewBoxHeight
			budget.viewportOriginX, budget.viewportOriginY = viewBoxX, viewBoxY
		}
		// A nested SVG establishes a new percentage reference viewport. Parse
		// gradient definitions in this subtree against that viewport and shadow
		// same-ID outer definitions only for descendants of this nested SVG.
		if nested := parseGradientsWithViewportAndFallbackAndIDs(n, budget.viewportWidth, budget.viewportHeight, ids, ids); len(nested) > 0 {
			scoped := make(map[string]*svgGradient, len(gradients)+len(nested))
			for id, gradient := range gradients { scoped[id] = gradient }
			for id, gradient := range nested { scoped[id] = gradient }
			gradients = scoped
		}
	}
	defer func() {
		budget.viewportWidth, budget.viewportHeight = previousViewportWidth, previousViewportHeight
		budget.viewportOriginX, budget.viewportOriginY = previousViewportOriginX, previousViewportOriginY
	}()
	children := n.children
	if n.name == "switch" {
		children = nil
		for _, candidate := range n.children {
			if !conditionalProcessingMatches(candidate, budget.preferredLanguages) { continue }
			children = []*svgNode{candidate}
			break
		}
	}
	for _, child := range children {
		if err := renderNodeWithBackgroundCapture(dst, child, childStyle, m, gradients, patterns, ids, useStack, clipStack, budget); err != nil {
			return err
		}
	}
	return nil
}

// backgroundContainerIsolated reports whether a container's completed
// contents are composited as an isolated layer after its children are rendered.
func backgroundContainerIsolated(n *svgNode, parent svgStyle) bool {
	if n == nil || (n.name != "g" && n.name != "svg" && n.name != "a" && n.name != "switch") {
		return false
	}
	if styleFor(n, parent).opacity < 1 {
		return true
	}
	for _, property := range []string{"clip-path", "mask", "filter"} {
		value := strings.TrimSpace(nodeProperty(n, property))
		if value != "" && !strings.EqualFold(value, "none") &&
			!strings.EqualFold(value, "initial") && !strings.EqualFold(value, "unset") {
			return true
		}
	}
	return false
}

// containerHasDescendantBackgroundFilter reports whether a descendant
// filter reads the active backdrop. Such a container needs a private snapshot
// so its child filters can observe preceding siblings without publishing
// partial content to the enclosing backdrop if the container later fails.
func containerHasDescendantBackgroundFilter(n *svgNode, ids map[string]*svgNode) bool {
	isBackgroundInput := func(value string) bool {
		switch strings.TrimSpace(value) {
		case "BackgroundImage", "BackgroundAlpha":
			return true
		default:
			return false
		}
	}
	filterUsesBackground := func(filter *svgNode) bool {
		if filter == nil || filter.name != "filter" {
			return false
		}
		for _, primitive := range filter.children {
			for _, input := range filterPrimitiveInputValues(primitive) {
				if isBackgroundInput(input) {
					return true
				}
			}
		}
		return false
	}
	var visit func(*svgNode, map[string]bool, bool) bool
	visit = func(node *svgNode, useStack map[string]bool, checkSelf bool) bool {
		if node == nil {
			return false
		}
		if checkSelf {
			if ref := parseGradientReference(strings.TrimSpace(nodeProperty(node, "filter"))); ref != "" &&
				filterUsesBackground(ids[ref]) {
				return true
			}
			if node.name == "use" {
				href, hasHref := node.attrs["href"]
				if !hasHref {
					href = node.attrs["xlink:href"]
				}
				id := parseSVGLocalFragmentReference(strings.TrimSpace(href))
				if id != "" && !useStack[id] {
					if target := ids[id]; target != nil {
						// This predicate cannot return an error to its caller. At
						// the reference limit, conservatively report a possible
						// Background read so the caller preserves the backdrop;
						// the actual renderer will return ErrDocumentTooComplex.
						if len(useStack) >= maxSVGReferenceDepth {
							return true
						}
						useStack[id] = true
						defer delete(useStack, id)
						if visit(target, useStack, true) {
							return true
						}
					}
				}
			}
		}
		for _, child := range node.children {
			// Resource elements are not rendered as ordinary descendants. A
			// referenced symbol is visited explicitly through its use instance.
			switch child.name {
			case "defs", "symbol", "clipPath", "filter", "linearGradient",
				"radialGradient", "pattern", "mask", "marker":
				continue
			}
			if visit(child, useStack, true) {
				return true
			}
		}
		return false
	}
	return visit(n, make(map[string]bool), false)
}

// renderNodeWithBackgroundCapture establishes the child-compositing boundary
// used by active enable-background:new scopes. A child is rendered offscreen
// and published to the visible destination and the nearest background owner
// only after successful completion. Region-bearing owners clip only their
// backdrop contribution; normal visible painting remains unaffected.
func renderNodeWithBackgroundCapture(dst *image.RGBA, n *svgNode, parent svgStyle, m matrix, gradients map[string]*svgGradient, patterns map[string]*svgPattern, ids map[string]*svgNode, useStack map[string]bool, clipStack map[string]bool, budget *temporarySurfaceBudget) error {
	owner := nearestBackgroundNewFrame(budget)
	if owner != nil && (n.name == "g" || n.name == "svg") {
		value, valueErr := computedEnableBackground(n, budget.currentEnableBackground())
		if valueErr != nil {
			return valueErr
		}
		isolated := backgroundContainerIsolated(n, parent)
		// A non-isolated accumulate container does not create a new backdrop
		// boundary. Let its children publish one by one so later siblings can
		// observe earlier siblings through BackgroundImage/BackgroundAlpha.
		if value.mode == enableBackgroundAccumulate && !isolated &&
			!containerHasDescendantBackgroundFilter(n, ids) {
			return renderNode(dst, n, parent, m, gradients, patterns, ids, useStack, clipStack, budget)
		}
	}
	if owner == nil || budget.backgroundCaptureOwner == owner {
		return renderNode(dst, n, parent, m, gradients, patterns, ids, useStack, clipStack, budget)
	}
	if err := budget.ensureBackgroundSurface(dst.Bounds()); err != nil {
		return err
	}
	layer, release, err := budget.allocate(dst.Bounds())
	if err != nil {
		return err
	}
	defer release()
	previousCaptureOwner := budget.backgroundCaptureOwner
	budget.backgroundCaptureOwner = owner
	defer func() { budget.backgroundCaptureOwner = previousCaptureOwner }()
	if err := renderNode(layer, n, parent, m, gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		return err
	}
	compositeSurfaceOver(dst, layer, 1)
	budget.accumulateBackgroundSurface(layer, 1)
	return nil
}

func renderDocument(src io.Reader,dst *image.RGBA) (float64,float64,error) {
	root,err:=parseSVG(src);if err!=nil{return 0,0,err}
	return renderTree(root,dst)
}


func parseViewBox(raw string) (x, y, width, height float64, present bool, err error) {
	raw = strings.TrimSpace(raw)
	if raw == "" { return 0, 0, 0, 0, false, nil }
	values, parseErr := transformNumbers(raw)
	if parseErr != nil {
		return 0, 0, 0, 0, true, fmt.Errorf("invalid viewBox %q: %w", raw, parseErr)
	}
	if len(values) != 4 {
		return 0, 0, 0, 0, true, fmt.Errorf("invalid viewBox %q: expected four numbers, got %d", raw, len(values))
	}
	// SVG 2 distinguishes negative and zero extents: a negative extent
	// invalidates the viewBox (as if it were absent), while a zero extent
	// remains a present viewBox that disables rendering of the element.
	if values[2] < 0 || values[3] < 0 {
		return 0, 0, 0, 0, false, nil
	}
	return values[0], values[1], values[2], values[3], true, nil
}

// computedPreserveAspectRatio resolves the CSS-wide keywords for the SVG
// viewport property. The property is not inherited by default, but an explicit
// inherit keyword requests the parent's computed value.
func computedPreserveAspectRatio(n *svgNode) (string, error) {
	const initial = "xMidYMid meet"
	value, ok := styleProperty(n, "preserveAspectRatio")
	if !ok { return initial, nil }
	// preserveAspectRatio is a presentation property, so CSS custom properties
	// are substituted at computed-value time just like other CSS declarations.
	// An unresolved or cyclic var() makes this non-inherited property invalid at
	// computed-value time; its unset behavior is therefore the initial value.
	resolved, resolveErr := resolveCSSVariables(n, value)
	if resolveErr != nil { return initial, nil }
	value = resolved
	keyword := strings.TrimSpace(value)
	// CSS-wide keywords are identifier tokens too; decode escapes before matching.
	if decoded, valid := decodeCSSPropertyName(keyword); valid {
		keyword = decoded
	}
	keyword = lowerASCII(keyword)
	switch keyword {
	case "", "initial", "unset", "revert":
		return initial, nil
	case "inherit":
		if n.parent == nil { return initial, nil }
		return computedPreserveAspectRatio(n.parent)
	default:
		return value, nil
	}
}

func parsePreserveAspectRatio(raw string) (align, mode string, err error) {
	align, mode = "xMidYMid", "meet"
	fields := strings.Fields(raw)
	if len(fields) == 0 { return align, mode, nil }
	if fields[0] == "defer" {
		fields = fields[1:]
		if len(fields) == 0 { return "", "", errors.New("preserveAspectRatio defer requires an alignment") }
	}
	if len(fields) < 1 || len(fields) > 2 {
		return "", "", fmt.Errorf("invalid preserveAspectRatio value %q", raw)
	}
	align = fields[0]
	switch align {
	case "none", "xMinYMin", "xMidYMin", "xMaxYMin",
		"xMinYMid", "xMidYMid", "xMaxYMid",
		"xMinYMax", "xMidYMax", "xMaxYMax":
	default:
		return "", "", fmt.Errorf("invalid preserveAspectRatio alignment %q", align)
	}
	if len(fields) == 2 {
		mode = fields[1]
		if mode != "meet" && mode != "slice" {
			return "", "", fmt.Errorf("unsupported preserveAspectRatio mode %q", mode)
		}
	}
	// SVG 2 permits the optional meetOrSlice token with align=none, but
	// explicitly ignores it because none always uses non-uniform scaling.
	return align, mode, nil
}

func renderTree(root *svgNode, dst *image.RGBA) (float64, float64, error) {
	return renderTreeWithBudget(root, dst, nil)
}

// renderTreeWithBudget renders a document using a caller-owned resource budget
// when supplied. Per-document rendering state (IDs, gradients, patterns,
// viewport, and background scopes) remains isolated while aggregate pixel and
// embedded-resource accounting is shared.
func renderTreeWithBudget(root *svgNode, dst *image.RGBA, sharedBudget *temporarySurfaceBudget) (float64, float64, error) {
	if root == nil { return 0, 0, nil }
	// A zero root viewport dimension disables rendering even when a viewBox
	// is present. Negative dimensions are invalid CSS sizes and are ignored
	// by rootSVGIntrinsicSize rather than becoming negative viewport extents.
	if rootSVGHasZeroViewportDimension(root) {
		return 0, 0, nil
	}
	vx, vy, vw, vh, hasViewBox, viewBoxErr := parseViewBox(root.attrs["viewBox"])
	if viewBoxErr != nil { return 0, 0, viewBoxErr }
	if hasViewBox && (vw == 0 || vh == 0) {
		// A zero viewBox extent disables rendering of the root SVG element.
		return 0, 0, nil
	}
	if !hasViewBox {
		vw, vh = rootSVGIntrinsicSize(root, float64(dst.Bounds().Dx()), float64(dst.Bounds().Dy()))
	}
	if vw<=0||vh<=0{return 0,0,errors.New("SVG has no usable viewport")}
	sx:=float64(dst.Bounds().Dx())/vw;sy:=float64(dst.Bounds().Dy())/vh
	preserveAspectRatio, parErr := computedPreserveAspectRatio(root)
	if parErr != nil { return 0, 0, parErr }
	align, mode, parErr := parsePreserveAspectRatio(preserveAspectRatio)
	if parErr != nil { return 0, 0, parErr }
	var scaleX,scaleY,tx,ty float64
	if align=="none" {scaleX,scaleY=sx,sy;tx=-vx*sx;ty=-vy*sy} else {
		scale:=math.Min(sx,sy);if mode=="slice"{scale=math.Max(sx,sy)}
		extraX:=float64(dst.Bounds().Dx())-vw*scale;extraY:=float64(dst.Bounds().Dy())-vh*scale		offsetX,offsetY:=0.0,0.0		if strings.HasPrefix(align,"xMid"){offsetX=extraX/2}else if strings.HasPrefix(align,"xMax"){offsetX=extraX}
		if strings.HasSuffix(align,"YMid"){offsetY=extraY/2}else if strings.HasSuffix(align,"YMax"){offsetY=extraY}
		scaleX,scaleY=scale,scale;tx=offsetX-vx*scale;ty=offsetY-vy*scale
	}
	m:=matrix{a:scaleX,d:scaleY,e:tx,f:ty}
	base:=svgStyle{fill:color.Black,currentColor:color.Black,visibility:"visible",strokeWidth:1,opacity:1,fillOpacity:1,strokeOpacity:1,lineCap:"butt",lineJoin:"miter",miterLimit:4}
	base=styleFor(root,base)
	rootOpacity:=base.opacity
	base.opacity=1
	if raw:=strings.TrimSpace(root.attrs["transform"]);raw!="" {
		local,err:=parseTransformList(raw);if err!=nil{return 0,0,fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
		m,err=multiplyFiniteMatrices(m,local);if err!=nil{return 0,0,fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
	}
	ids:=make(map[string]*svgNode)
	var collectIDs func(*svgNode)
	collectIDs=func(n *svgNode) { if id:=n.attrs["id"];id!="" {ids[id]=n};for _,child:=range n.children {collectIDs(child)} }
	collectIDs(root)
	gradients:=parseGradientsWithViewportAndIDs(root, vw, vh, ids)
	// A duplicate ID is resolved by the document's final ID map entry. Do not
	// retain an earlier Gradient when a later element shadows it with a
	// different element type; Pattern indexing applies the same identity rule.
	for id := range gradients {
		target := ids[id]
		if target == nil || (target.name != "linearGradient" && target.name != "radialGradient") {
			delete(gradients, id)
		}
	}
	budget := sharedBudget
	ownsBudget := budget == nil
	if ownsBudget {
		budget = &temporarySurfaceBudget{}
	}
	if !conditionalProcessingMatches(root, budget.preferredLanguages) { return vw, vh, nil }
	previousViewportWidth, previousViewportHeight := budget.viewportWidth, budget.viewportHeight
	previousViewportOriginX, previousViewportOriginY := budget.viewportOriginX, budget.viewportOriginY
	previousBackground := budget.background
	previousPatternContexts := budget.patternContexts
	previousPatternFailureGeneration := budget.patternContextFailureGeneration
	if !ownsBudget {
		// A referenced SVG is a separate document: it gets its own background
		// and pattern-cache scope, but shares aggregate resource accounting.
		budget.background = nil
		budget.patternContexts = nil
		budget.patternContextFailureGeneration = 0
	}
	budget.viewportWidth, budget.viewportHeight = vw, vh
	budget.viewportOriginX, budget.viewportOriginY = vx, vy
	defer func() {
		budget.closePatternContextCache()
		if !ownsBudget {
			budget.viewportWidth, budget.viewportHeight = previousViewportWidth, previousViewportHeight
			budget.viewportOriginX, budget.viewportOriginY = previousViewportOriginX, previousViewportOriginY
			budget.background = previousBackground
			budget.patternContexts = previousPatternContexts
			budget.patternContextFailureGeneration = previousPatternFailureGeneration
		}
	}()
	rootBackground, backgroundErr := computedEnableBackground(root, budget.currentEnableBackground())
	if backgroundErr != nil {
		return 0, 0, backgroundErr
	}
	restoreRootBackground := budget.pushBackgroundScope(rootBackground)
	defer restoreRootBackground()
	if err := configureBackgroundRegion(budget.background, m, dst.Bounds()); err != nil {
		return 0, 0, err
	}
	if err := budget.seedCurrentBackgroundScope(dst); err != nil {
		return 0, 0, err
	}
	patterns,releasePatterns:=buildPatterns(root, gradients, ids, budget)
	defer releasePatterns()
	useStack:=make(map[string]bool)
	target:=dst
	var rootLayer *image.RGBA
	var releaseRoot func()
	var allocErr error
	if rootOpacity<1 { rootLayer,releaseRoot,allocErr=budget.allocate(dst.Bounds());if allocErr!=nil{return 0,0,allocErr};defer releaseRoot();target=rootLayer }
	for _, child := range root.children {
		if err := renderNodeWithBackgroundCapture(target, child, base, m, gradients, patterns, ids, useStack, make(map[string]bool), budget); err != nil {
			return 0, 0, err
		}
	}
	if rootLayer != nil {
		compositeOpacity(dst, rootLayer, math.Max(0, math.Min(1, rootOpacity)))
	}
	return vw,vh,nil
}