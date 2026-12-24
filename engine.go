package svg2image

import (
	"bufio"
	"encoding/binary"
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

func backgroundPointInRegion(frame *backgroundContext, x, y float64) bool {
	if frame == nil || !frame.hasRegion {
		return true
	}
	if !frame.regionMapped || frame.regionEmpty {
		return false
	}
	if x < float64(frame.regionDeviceBounds.Min.X) || x >= float64(frame.regionDeviceBounds.Max.X) ||
		y < float64(frame.regionDeviceBounds.Min.Y) || y >= float64(frame.regionDeviceBounds.Max.Y) {
		return false
	}
	ux, uy, ok := frame.regionInverse.point(frame.regionTransform, x, y)
	if !ok {
		return false
	}
	maxX, maxY := frame.region.x+frame.region.width, frame.region.y+frame.region.height
	return ux >= frame.region.x && ux < maxX && uy >= frame.region.y && uy < maxY
}

func backgroundPixelInRegion(frame *backgroundContext, x, y int) bool {
	return backgroundPointInRegion(frame, float64(x)+0.5, float64(y)+0.5)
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
		}
		// Accumulate frames borrow their ancestor's surface. Drop that borrowed
		// pointer on scope exit as well; otherwise a restored frame can retain
		// a stale reference to a snapshot that has already been released.
		frame.surface = nil
		b.background = previous
	}
}

// pushBackgroundSnapshot creates an isolated, budgeted working copy of the
// nearest new-scope canvas. Canvas isolation is independent of Background
// input availability: an unavailable new scope still owns a child-paint
// surface, and nested fragment rendering must not publish into its caller.
func (b *temporarySurfaceBudget) pushBackgroundSnapshot(bounds image.Rectangle) (func(), error) {
	if b == nil {
		return func() {}, nil
	}
	owner := nearestBackgroundNewFrame(b)
	if owner == nil {
		return func() {}, nil
	}
	// Snapshotting is a Background-input operation, not merely canvas
	// isolation. An unavailable nearest new scope is a hard boundary: do not
	// allocate its private canvas, replace an enclosing accumulate frame, or
	// fall through to an available ancestor.
	if !owner.available {
		return func() {}, nil
	}
	ownerHadSurface := owner.surface != nil
	ownerGeneration := owner.generation
	if err := b.ensureBackgroundSurface(bounds); err != nil {
		return nil, err
	}
	owner = nearestBackgroundNewFrame(b)
	if owner == nil || owner.surface == nil {
		return nil, errors.New("SVG background snapshot source is unavailable")
	}
	// Creating the owner's lazy surface is part of this snapshot operation:
	// if the second allocation fails, roll the first one back as well. A
	// failed snapshot must not leave a newly allocated empty backdrop (or a
	// generation bump) visible to the caller's retry.
	createdOwnerSurface := !ownerHadSurface && owner.surface != nil
	surface, release, err := b.allocate(bounds)
	if err != nil {
		if createdOwnerSurface {
			owner.release()
			owner.release = nil
			owner.surface = nil
			owner.generation = ownerGeneration
		}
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


// publishCurrentBackgroundSnapshot commits a successfully rendered nested
// accumulate-container snapshot to the enclosing new-scope backdrop. The
// snapshot is a full copy of the owner at entry, so publication replaces the
// owner's pixels rather than source-over compositing them a second time.
func (b *temporarySurfaceBudget) publishCurrentBackgroundSnapshot() {
	if b == nil || b.background == nil || b.background.surface == nil {
		return
	}
	snapshot := b.background
	owner := nearestBackgroundNewFrameIn(snapshot.parent)
	if owner == nil || owner.surface == nil || owner.surface == snapshot.surface {
		return
	}
	bounds := owner.surface.Bounds().Intersect(snapshot.surface.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if !backgroundPixelInRegion(owner, x, y) {
				continue
			}
			si := snapshot.surface.PixOffset(x, y)
			di := owner.surface.PixOffset(x, y)
			copy(owner.surface.Pix[di:di+4], snapshot.surface.Pix[si:si+4])
		}
	}
	owner.generation++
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

// synchronizeBackgroundSurface publishes the exact completed destination
// pixels into the active Background canvas. A child can be rendered through
// several nested transactions (for example group opacity, ClipPath, and Mask),
// so replaying only its temporary source layer onto the backdrop can diverge
// from the pixels actually committed to the parent destination. Synchronizing
// the committed destination preserves those transactions' final result while
// retaining the enable-background region as a hard publication boundary.
func (b *temporarySurfaceBudget) synchronizeBackgroundSurface(dst *image.RGBA) {
	if b == nil || dst == nil {
		return
	}
	frame := nearestBackgroundNewFrame(b)
	if frame == nil || frame.surface == nil {
		return
	}
	bounds := dst.Bounds().Intersect(frame.surface.Bounds())
	if frame.hasRegion {
		if !frame.regionMapped || frame.regionEmpty {
			return
		}
		bounds = bounds.Intersect(frame.regionDeviceBounds)
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			if !backgroundPixelInRegion(frame, x, y) {
				continue
			}
			si, di := dst.PixOffset(x, y), frame.surface.PixOffset(x, y)
			copy(frame.surface.Pix[di:di+4], dst.Pix[si:si+4])
		}
	}
	frame.generation++
}

const maxForeignObjectTextBytes = 1 << 20

type svgContentPart struct {
	text string
	child *svgNode
}

type svgNode struct {
	name string
	svgVersion SVGVersion
	// selectorName preserves the source element type when a node is
	// internally adapted to another rendering primitive (for example,
	// symbol instantiated as an svg viewport by feImage).
	selectorName string
	// styleInheritanceBoundary keeps selector ancestry available for internally
	// instantiated reference nodes without inheriting presentation properties
	// from their unrelated source-document ancestors.
	styleInheritanceBoundary bool
	// suppressClipPath is set only on the temporary clone used to paint a
	// target's unclipped source graphic before applying its computed clipPath.
	// It prevents the same stylesheet declaration from being re-applied to
	// that clone; descendant clip paths remain active.
	suppressClipPath bool
	effectiveBaseURI string
	documentBaseURI string
	namespaceURI string
	foreignNamespace bool
	attrs map[string]string
	deferNestedSVGViewportClip bool
	// useInstanceStyleRoot identifies the original referenced subtree for a
	// shallow-cloned <use> instance. Its descendants retain their original
	// parent pointers, so instance-root resource resolution must not treat the
	// clone as their DOM ancestor.
	useInstanceStyleRoot *svgNode
	text string
	hasText bool
	preserveMixedContent bool
	content []svgContentPart
	parent *svgNode
	children []*svgNode
	// cssRulesCache is populated once after XML parsing completes. The node
	// tree and stylesheet text are immutable during rendering, so every
	// computed-property lookup can share the parsed document rule set.
	cssRulesCache []cssStyleRule
	cssRulesCacheReady bool
}

const (
	maxForeignObjectLayoutNodes = 10000
	maxForeignObjectLayoutDepth = 128
	maxForeignObjectStyleDeclarations = 64
	maxForeignObjectStyleBytes = 16 << 10
)

const xhtmlNamespaceURI = "http://www.w3.org/1999/xhtml"
const svgNamespaceURI = "http://www.w3.org/2000/svg"

type foreignLayoutKind uint8

const (
	foreignLayoutBlock foreignLayoutKind = iota
	foreignLayoutInline
	foreignLayoutText
	foreignLayoutNestedSVG
	foreignLayoutNone
	foreignLayoutLineBreak
)

type foreignLayoutNode struct {
	kind foreignLayoutKind
	source *svgNode // Original XML node; retained for explicit nested-SVG paint planning.
	tag string
	text string
	style map[string]string
	children []*foreignLayoutNode
}

var foreignBlockElements = map[string]bool{
	"address":true, "article":true, "aside":true, "blockquote":true,
	"div":true, "dl":true, "fieldset":true, "figcaption":true,
	"figure":true, "footer":true, "form":true, "h1":true, "h2":true,
	"h3":true, "h4":true, "h5":true, "h6":true, "header":true,
	"hr":true, "main":true, "nav":true, "ol":true, "p":true,
	"pre":true, "section":true, "table":true, "ul":true,
}

var foreignUnsupportedElements = map[string]bool{
	"base":true, "embed":true, "iframe":true, "link":true,
	"meta":true, "object":true, "script":true, "style":true,
}

const (
	maxForeignObjectLayoutLines = 4096
	maxForeignObjectLayoutExtent = 1_000_000.0
)

type foreignLayoutBox struct {
	tag string
	source *svgNode
	style map[string]string
	x, y, width, height float64
	flowEndY float64
	clip bool
	clipX, clipY, clipWidth, clipHeight float64
	effectiveClip bool
	effectiveClipX, effectiveClipY, effectiveClipWidth, effectiveClipHeight float64
	lines []foreignLayoutLine
	children []*foreignLayoutBox
	paintItems []foreignLayoutPaintItem
}

type foreignLayoutTextRun struct {
	text string
	fontSize, lineHeight float64
	whiteSpace string
	style map[string]string
}

type foreignLayoutLine struct {
	text string
	x, y, top, width, height float64
	runs []foreignLayoutTextRun
}

const maxForeignObjectTextRuns = 16384

const (
	maxForeignGlyphDimension = 4096
	maxForeignGlyphPixels = 1 << 20
)

// foreignGlyphResult is a provider-owned, single-glyph raster in device
// independent pixels. Empty bounds with a positive advance represent spacing
// glyphs; mask pixels must be bounded by bounds and are never trusted directly.
type foreignGlyphResult struct {
	mask *image.Alpha
	bounds image.Rectangle
	advance float64
}

// foreignFontFace supplies deterministic metrics and coverage for one
// resolved face. Implementations must not perform unbounded font discovery.
type foreignFontFace interface {
	Glyph(rune) (foreignGlyphResult, bool, error)
	Kern(left, right rune) float64
}

type foreignFontFaceAtSize interface {
	GlyphAtSize(rune, float64) (foreignGlyphResult, bool, error)
	KernAtSize(left, right rune, fontSize float64) float64
}

type foreignFontFaceMetricsAtSize interface {
	MetricsAtSize(fontSize float64) (FontMetrics, error)
}

type foreignFontFaceXHeightAtSize interface {
	XHeightAtSize(fontSize float64) (float64, error)
}

func validateForeignFontXHeight(xHeight, fontSize float64) error {
	if !finiteMatrixValue(fontSize) || fontSize <= 0 ||
		!finiteMatrixValue(xHeight) || xHeight <= 0 || xHeight > fontSize {
		return errors.New("invalid foreignObject font x-height")
	}
	return nil
}

func validateForeignFontMetrics(metrics FontMetrics) error {
	if !finiteMatrixValue(metrics.Ascent) || !finiteMatrixValue(metrics.Descent) ||
		!finiteMatrixValue(metrics.LineGap) || metrics.Ascent <= 0 ||
		metrics.Descent < 0 || metrics.LineGap < 0 ||
		metrics.Ascent+metrics.Descent+metrics.LineGap > maxForeignObjectLayoutExtent {
		return errors.New("invalid foreignObject vertical font metrics")
	}
	return nil
}

func foreignTextLineBaseline(top, lineHeight float64, metrics []FontMetrics) (float64, error) {
	if !finiteMatrixValue(top) || !finiteMatrixValue(lineHeight) || lineHeight <= 0 || len(metrics) == 0 {
		return 0, errors.New("invalid foreignObject text line metrics")
	}
	var ascent, descent, lineGap float64
	for _, metric := range metrics {
		if err := validateForeignFontMetrics(metric); err != nil { return 0, err }
		ascent = math.Max(ascent, metric.Ascent)
		descent = math.Max(descent, metric.Descent)
		lineGap = math.Max(lineGap, metric.LineGap)
	}
	required := ascent + descent + lineGap
	if !finiteMatrixValue(required) || required > lineHeight+1e-9 {
		return 0, fmt.Errorf("%w: foreignObject line box is shorter than its font metrics", ErrUnsupportedElement)
	}
	baseline := top + (lineHeight-required)/2 + ascent
	if !finiteMatrixValue(baseline) { return 0, errors.New("non-finite foreignObject line baseline") }
	return baseline, nil
}

// foreignFontProvider resolves one requested family/style to a stable face.
// The bool result distinguishes a missing family from a provider failure.
type foreignFontProvider interface {
	Resolve(family, weight, style string) (foreignFontFace, bool, error)
}

type foreignFontFaceAdapter struct { face FontFace }

func (b *temporarySurfaceBudget) ownForeignFontFace(face FontFace) error {
	if b == nil || face == nil || b.fontFacesClosed { return errors.New("invalid render-scoped font face ownership") }
	b.ownedFontFaces = append(b.ownedFontFaces, face)
	return nil
}

func (b *temporarySurfaceBudget) closeForeignFontFaces() error {
	if b == nil || b.fontFacesClosed { return nil }
	b.fontFacesClosed = true
	var closeErrors []error
	for i:=len(b.ownedFontFaces)-1;i>=0;i-- {
		if err:=b.ownedFontFaces[i].Close();err!=nil { closeErrors=append(closeErrors,err) }
	}
	b.ownedFontFaces=nil
	b.resolvedForeignFonts=nil
	return errors.Join(closeErrors...)
}

func (f foreignFontFaceAdapter) Glyph(value rune) (foreignGlyphResult, bool, error) {
	if f.face == nil { return foreignGlyphResult{}, false, errors.New("nil public font face") }
	glyph, found, err := f.face.Glyph(value)
	if err != nil { return foreignGlyphResult{}, false, err }
	return foreignGlyphResult{mask:glyph.Mask,bounds:glyph.Bounds,advance:glyph.Advance}, found, nil
}

func (f foreignFontFaceAdapter) Kern(left, right rune) float64 {
	if f.face == nil { return 0 }
	return f.face.Kern(left, right)
}

func (f foreignFontFaceAdapter) GlyphAtSize(value rune, fontSize float64) (foreignGlyphResult, bool, error) {
	if f.face == nil { return foreignGlyphResult{}, false, errors.New("nil public font face") }
	if !finiteMatrixValue(fontSize) || fontSize <= 0 || fontSize > maxForeignObjectLayoutExtent {
		return foreignGlyphResult{}, false, errors.New("invalid foreignObject CSS font size")
	}
	sized, ok := f.face.(FontFaceAtSize)
	if !ok { return foreignGlyphResult{}, false, fmt.Errorf("%w: font face does not implement explicit-size metrics", ErrUnsupportedElement) }
	glyph, found, err := sized.GlyphAtSize(value, fontSize)
	if err != nil { return foreignGlyphResult{}, false, err }
	result := foreignGlyphResult{mask:glyph.Mask,bounds:glyph.Bounds,advance:glyph.Advance}
	if found { if err := validateForeignGlyphResult(result); err != nil { return foreignGlyphResult{}, false, err } }
	return result, found, nil
}

func (f foreignFontFaceAdapter) KernAtSize(left, right rune, fontSize float64) float64 {
	if f.face == nil { return math.NaN() }
	sized, ok := f.face.(FontFaceAtSize)
	if !ok { return math.NaN() }
	return sized.KernAtSize(left, right, fontSize)
}

func (f foreignFontFaceAdapter) XHeightAtSize(fontSize float64) (float64, error) {
	if f.face == nil { return 0, errors.New("nil public font face") }
	if !finiteMatrixValue(fontSize) || fontSize <= 0 || fontSize > maxForeignObjectLayoutExtent {
		return 0, errors.New("invalid foreignObject CSS font size")
	}
	provider, ok := f.face.(FontFaceXHeightAtSize)
	if !ok { return 0, fmt.Errorf("%w: font face does not provide selected-font x-height", ErrUnsupportedElement) }
	xHeight, err := provider.XHeightAtSize(fontSize)
	if err != nil { return 0, err }
	if err := validateForeignFontXHeight(xHeight, fontSize); err != nil { return 0, err }
	return xHeight, nil
}

func lookupForeignFontXHeightAtSize(face foreignFontFace, fontSize float64) (float64, error) {
	if face == nil || !finiteMatrixValue(fontSize) || fontSize <= 0 || fontSize > maxForeignObjectLayoutExtent {
		return 0, errors.New("invalid sized foreignObject x-height request")
	}
	provider, ok := face.(foreignFontFaceXHeightAtSize)
	if !ok { return 0, fmt.Errorf("%w: font face has no selected-font x-height", ErrUnsupportedElement) }
	xHeight, err := provider.XHeightAtSize(fontSize)
	if err != nil { return 0, err }
	if err := validateForeignFontXHeight(xHeight, fontSize); err != nil { return 0, err }
	return xHeight, nil
}

func (f foreignFontFaceAdapter) MetricsAtSize(fontSize float64) (FontMetrics, error) {
	if f.face == nil { return FontMetrics{}, errors.New("nil public font face") }
	if !finiteMatrixValue(fontSize) || fontSize <= 0 || fontSize > maxForeignObjectLayoutExtent {
		return FontMetrics{}, errors.New("invalid foreignObject CSS font size")
	}
	provider, ok := f.face.(FontFaceMetricsAtSize)
	if !ok { return FontMetrics{}, fmt.Errorf("%w: font face does not provide explicit-size vertical metrics", ErrUnsupportedElement) }
	metrics, err := provider.MetricsAtSize(fontSize)
	if err != nil { return FontMetrics{}, err }
	if err := validateForeignFontMetrics(metrics); err != nil { return FontMetrics{}, err }
	return metrics, nil
}

func lookupForeignFontMetricsAtSize(face foreignFontFace, fontSize float64) (FontMetrics, error) {
	if face == nil || !finiteMatrixValue(fontSize) || fontSize <= 0 || fontSize > maxForeignObjectLayoutExtent {
		return FontMetrics{}, errors.New("invalid sized foreignObject font-metrics request")
	}
	provider, ok := face.(foreignFontFaceMetricsAtSize)
	if !ok { return FontMetrics{}, fmt.Errorf("%w: font face has no explicit-size vertical metrics", ErrUnsupportedElement) }
	metrics, err := provider.MetricsAtSize(fontSize)
	if err != nil { return FontMetrics{}, err }
	if err := validateForeignFontMetrics(metrics); err != nil { return FontMetrics{}, err }
	return metrics, nil
}

func foreignTextRunMetricsAtSize(value string, faces []foreignFontFace, fontSize float64) ([]FontMetrics, error) {
	if len(faces) == 0 || len(faces) > maxForeignFontFamilies {
		return nil, errors.New("invalid foreignObject vertical-metrics face sequence")
	}
	measurement, err := measureForeignTextRunAtSize(value, faces, 0, fontSize, true)
	if err != nil {
		return nil, err
	}
	used := make(map[int]bool, len(measurement.placements))
	metrics := make([]FontMetrics, 0, len(faces))
	for _, placement := range measurement.placements {
		if placement.faceIndex < 0 || placement.faceIndex >= len(faces) {
			return nil, errors.New("foreignObject glyph references an invalid fallback face")
		}
		if used[placement.faceIndex] {
			continue
		}
		used[placement.faceIndex] = true
		value, err := lookupForeignFontMetricsAtSize(faces[placement.faceIndex], fontSize)
		if err != nil {
			return nil, err
		}
		metrics = append(metrics, value)
	}
	return metrics, nil
}

// foreignTextRunXHeightsAtSize reports x-height only for faces that actually
// supplied glyphs in this run. The map key is the original face index so
// callers can apply the metric to the matching glyph placements. A face that
// does not implement the optional x-height contract uses the CSS 0.5em
// fallback; provider/metric errors other than unsupported capability remain
// fatal and are not silently converted into fallback values.
func foreignTextRunXHeightsAtSize(value string, faces []foreignFontFace, fontSize float64) (map[int]float64, error) {
	if len(faces) == 0 || len(faces) > maxForeignFontFamilies {
		return nil, errors.New("invalid foreignObject x-height face sequence")
	}
	measurement, err := measureForeignTextRunAtSize(value, faces, 0, fontSize, true)
	if err != nil {
		return nil, err
	}
	used := make(map[int]bool, len(measurement.placements))
	xHeights := make(map[int]float64, len(measurement.placements))
	for _, placement := range measurement.placements {
		if placement.faceIndex < 0 || placement.faceIndex >= len(faces) {
			return nil, errors.New("foreignObject glyph references an invalid fallback face")
		}
		if used[placement.faceIndex] {
			continue
		}
		used[placement.faceIndex] = true
		xHeight, lookupErr := lookupForeignFontXHeightAtSize(faces[placement.faceIndex], fontSize)
		if lookupErr != nil {
			if errors.Is(lookupErr, ErrUnsupportedElement) {
				continue
			}
			return nil, lookupErr
		}
		xHeights[placement.faceIndex] = xHeight
	}
	return xHeights, nil
}

type foreignFontCacheKey struct { family, weight, style string }
type foreignFontCacheEntry struct { face foreignFontFace; found bool }

type foreignFontProviderAdapter struct { provider FontProvider; budget *temporarySurfaceBudget }

func (p foreignFontProviderAdapter) Resolve(family, weight, style string) (foreignFontFace, bool, error) {
	if p.provider == nil { return nil, false, errors.New("nil public font provider") }
	if p.budget != nil && p.budget.fontFacesClosed { return nil, false, errors.New("render-scoped font provider is closed") }
	key := foreignFontCacheKey{family:family, weight:weight, style:style}
	if p.budget != nil && p.budget.resolvedForeignFonts == nil { p.budget.resolvedForeignFonts = make(map[foreignFontCacheKey]foreignFontCacheEntry) }
	if p.budget != nil {
		if cached, ok := p.budget.resolvedForeignFonts[key]; ok {
			return cached.face, cached.found, nil
		}
	}
	face, found, err := p.provider.Resolve(family, weight, style)
	if err != nil { return nil, false, err }
	if !found {
		if p.budget != nil { p.budget.resolvedForeignFonts[key] = foreignFontCacheEntry{} }
		return nil, false, nil
	}
	if face == nil { return nil, true, errors.New("font provider returned a nil face") }
	if p.budget != nil {
		if err:=p.budget.ownForeignFontFace(face);err!=nil { _ = face.Close(); return nil,false,err }
		adapted := foreignFontFaceAdapter{face:face}
		p.budget.resolvedForeignFonts[key] = foreignFontCacheEntry{face:adapted, found:true}
		return adapted, true, nil
	}
	return foreignFontFaceAdapter{face:face}, true, nil
}

// foreignFontResource is an explicitly supplied font blob. The renderer never
// discovers fonts from the host filesystem or network. Data is copied when a
// render-scoped resource set is created, so later caller mutation cannot alter
// an in-flight face's backing bytes.
type foreignFontResource struct {
	family string
	weight string
	style string
	data []byte
}

const (
	maxForeignFontFamilies = 16
	maxForeignFontResources = 16
	maxForeignFontResourceBytes = 8 << 20
	maxForeignFontResourceSetBytes = 16 << 20
)

func normalizeForeignFontDescriptor(weight, style string) (string, string, error) {
	weight = strings.ToLower(strings.TrimSpace(weight))
	if weight == "" { weight = "normal" }
	switch weight {
	case "normal", "bold", "bolder", "lighter", "100", "200", "300", "400", "500", "600", "700", "800", "900":
	default:
		return "", "", errors.New("unsupported foreignObject font-weight descriptor")
	}
	style = strings.ToLower(strings.TrimSpace(style))
	if style == "" { style = "normal" }
	switch style {
	case "normal", "italic", "oblique":
	default:
		return "", "", errors.New("unsupported foreignObject font-style descriptor")
	}
	return weight, style, nil
}

// cloneForeignFontResources validates and snapshots caller-supplied font
// resources. Duplicate family/weight/style tuples are rejected to keep face
// selection deterministic. The returned byte slices are owned by the render.
func cloneForeignFontResources(resources []foreignFontResource) ([]foreignFontResource, error) {
	if len(resources) > maxForeignFontResources {
		return nil, ErrDocumentTooComplex
	}
	cloned := make([]foreignFontResource, 0, len(resources))
	seen := make(map[string]bool, len(resources))
	var total int
	for index, resource := range resources {
		family, err := normalizeForeignFontFamily(resource.family)
		if err != nil { return nil, fmt.Errorf("foreignObject font resource %d family: %w", index, err) }
		weight, style, err := normalizeForeignFontDescriptor(resource.weight, resource.style)
		if err != nil { return nil, fmt.Errorf("foreignObject font resource %d: %w", index, err) }
		if len(resource.data) == 0 || len(resource.data) > maxForeignFontResourceBytes {
			return nil, fmt.Errorf("foreignObject font resource %d: invalid source size", index)
		}
		if len(resource.data) > maxForeignFontResourceSetBytes-total {
			return nil, ErrInputTooLarge
		}
		key := strings.ToLower(family) + "\x00" + weight + "\x00" + style
		if seen[key] { return nil, errors.New("duplicate foreignObject font resource descriptor") }
		seen[key] = true
		total += len(resource.data)
		cloned = append(cloned, foreignFontResource{
			family: family, weight: weight, style: style,
			data: append([]byte(nil), resource.data...),
		})
	}
	return cloned, nil
}

const (
	maxForeignFontFamilyListBytes = 4096
	maxForeignFontFamilyNameBytes = 256
)

// parseForeignFontFamilyList supports a deliberately small CSS family-list
// grammar: comma-separated bare names or single/double-quoted names. CSS
// escapes and functions are rejected rather than interpreted inconsistently.
func parseForeignFontFamilyList(raw string) ([]string, error) {
	// Check byte limits before converting to runes or allocating the result.
	if len(raw) > maxForeignFontFamilyListBytes {
		return nil, ErrDocumentTooComplex
	}
	if !utf8.ValidString(raw) {
		return nil, errors.New("invalid UTF-8 in foreignObject font-family list")
	}
	if strings.TrimSpace(raw) == "" { return nil, errors.New("empty foreignObject font-family list") }
	var families []string
	start := 0
	var quote rune
	value := []rune(raw)
	for i, r := range value {
		if quote != 0 {
			if r == quote { quote = 0 }
			continue
		}
		switch r {
		case '\'', '"':
			quote = r
		case ',':
			family, err := normalizeForeignFontFamily(string(value[start:i]))
			if err != nil { return nil, err }
			families = append(families, family)
			if len(families) >= maxForeignFontFamilies { return nil, ErrDocumentTooComplex }
			start = i+1
		}
	}
	if quote != 0 { return nil, errors.New("unterminated foreignObject font-family quote") }
	family, err := normalizeForeignFontFamily(string(value[start:]))
	if err != nil { return nil, err }
	families = append(families, family)
	if len(families) > maxForeignFontFamilies { return nil, ErrDocumentTooComplex }
	return families, nil
}

func normalizeForeignFontFamily(raw string) (string, error) {
	if len(raw) > maxForeignFontFamilyNameBytes {
		return "", ErrDocumentTooComplex
	}
	value := strings.TrimSpace(raw)
	if len(value) > maxForeignFontFamilyNameBytes {
		return "", ErrDocumentTooComplex
	}
	if value == "" { return "", errors.New("empty foreignObject font-family entry") }
	if strings.ContainsAny(value, "\\{}()") { return "", errors.New("unsupported foreignObject font-family syntax") }
	if value[0] == '\'' || value[0] == '"' {
		quote := value[0]
		if len(value) < 2 || value[len(value)-1] != quote { return "", errors.New("invalid quoted foreignObject font-family") }
		value = strings.TrimSpace(value[1:len(value)-1])
		if value == "" || strings.ContainsRune(value, rune(quote)) { return "", errors.New("invalid quoted foreignObject font-family") }
	} else if strings.ContainsAny(value, "'\"") {
		return "", errors.New("mixed quoting in foreignObject font-family")
	}
	for _, r := range value {
		if r < 0x20 || r == 0x7f { return "", errors.New("control character in foreignObject font-family") }
	}
	return value, nil
}

func validForeignUnicodeScalar(value rune) bool {
	return value >= 0 && value <= utf8.MaxRune && !(value >= 0xD800 && value <= 0xDFFF)
}

// resolveForeignFontFace tries requested families in declaration order.
// A missing family advances to the next entry; provider errors abort resolution.
func resolveForeignFontFace(provider foreignFontProvider, families []string, weight, style string) (foreignFontFace, string, error) {
	if provider == nil { return nil, "", errors.New("foreignObject font provider is unavailable") }
	if len(families) == 0 || len(families) > maxForeignFontFamilies { return nil, "", errors.New("invalid foreignObject font family sequence") }
	for _, family := range families {
		if strings.TrimSpace(family) == "" { return nil, "", errors.New("empty foreignObject font family") }
		face, found, err := provider.Resolve(family, weight, style)
		if err != nil { return nil, "", fmt.Errorf("resolve foreignObject font family %q: %w", family, err) }
		if found && face != nil { return face, family, nil }
		if found && face == nil { return nil, "", errors.New("foreignObject font provider returned a nil face") }
	}
	return nil, "", nil
}

func lookupForeignGlyph(face foreignFontFace, value rune) (foreignGlyphResult, bool, error) {
	if face == nil { return foreignGlyphResult{}, false, errors.New("foreignObject font face is unavailable") }
	if !validForeignUnicodeScalar(value) { return foreignGlyphResult{}, false, errors.New("invalid Unicode scalar for foreignObject glyph lookup") }
	glyph, found, err := face.Glyph(value)
	if err != nil { return foreignGlyphResult{}, false, err }
	if !found { return foreignGlyphResult{}, false, nil }
	if err := validateForeignGlyphResult(glyph); err != nil { return foreignGlyphResult{}, false, err }
	return glyph, true, nil
}

func lookupForeignGlyphAtSize(face foreignFontFace, value rune, fontSize float64) (foreignGlyphResult, bool, error) {
	if face == nil || !validForeignUnicodeScalar(value) || !finiteMatrixValue(fontSize) || fontSize <= 0 {
		return foreignGlyphResult{}, false, errors.New("invalid sized foreignObject glyph lookup")
	}
	sized, ok := face.(foreignFontFaceAtSize)
	if !ok { return foreignGlyphResult{}, false, fmt.Errorf("%w: font face has no explicit-size metrics", ErrUnsupportedElement) }
	glyph, found, err := sized.GlyphAtSize(value, fontSize)
	if err != nil { return foreignGlyphResult{}, false, err }
	if !found { return foreignGlyphResult{}, false, nil }
	if err := validateForeignGlyphResult(glyph); err != nil { return foreignGlyphResult{}, false, err }
	return glyph, true, nil
}

func lookupForeignGlyphWithFallbackAtSize(faces []foreignFontFace, value rune, fontSize float64) (foreignGlyphResult, int, bool, error) {
	if len(faces) == 0 || len(faces) > maxForeignFontFamilies { return foreignGlyphResult{}, -1, false, errors.New("invalid sized foreignObject fallback sequence") }
	for index, face := range faces {
		if face == nil { continue }
		glyph, found, err := lookupForeignGlyphAtSize(face, value, fontSize)
		if err != nil { return foreignGlyphResult{}, -1, false, fmt.Errorf("foreignObject sized fallback face %d: %w", index, err) }
		if found { return glyph, index, true, nil }
	}
	return foreignGlyphResult{}, -1, false, nil
}

func foreignGlyphKerningAtSize(face foreignFontFace, left, right rune, fontSize float64) (float64, error) {
	if face == nil || !validForeignUnicodeScalar(left) || !validForeignUnicodeScalar(right) || !finiteMatrixValue(fontSize) || fontSize <= 0 {
		return 0, errors.New("invalid sized foreignObject kerning request")
	}
	// The adapter itself implements foreignFontFaceAtSize so it can bridge
	// the public sized-font API. Do not let that wrapper hide a legacy face
	// which lacks FontFaceAtSize: its NaN sentinel is not a kerning value and
	// must be reported as an unsupported capability, not malformed data.
	if adapted, ok := face.(foreignFontFaceAdapter); ok {
		if adapted.face == nil {
			return 0, errors.New("nil public font face")
		}
		if _, sized := adapted.face.(FontFaceAtSize); !sized {
			return 0, fmt.Errorf("%w: font face has no explicit-size kerning", ErrUnsupportedElement)
		}
	}
	sized, ok := face.(foreignFontFaceAtSize)
	if !ok { return 0, fmt.Errorf("%w: font face has no explicit-size kerning", ErrUnsupportedElement) }
	value := sized.KernAtSize(left, right, fontSize)
	if !finiteMatrixValue(value) || math.Abs(value) > maxForeignObjectLayoutExtent {
		return 0, errors.New("invalid sized foreignObject kerning adjustment")
	}
	return value, nil
}

func measureForeignTextRunAtSize(value string, faces []foreignFontFace, baseline, fontSize float64, allowMissing bool) (foreignTextMeasurement, error) {
	var result foreignTextMeasurement
	if !utf8.ValidString(value) || len(faces) == 0 || len(faces) > maxForeignFontFamilies ||
		!finiteMatrixValue(baseline) || math.Abs(baseline) > maxForeignObjectLayoutExtent ||
		!finiteMatrixValue(fontSize) || fontSize <= 0 || fontSize > maxForeignObjectLayoutExtent {
		return result, errors.New("invalid sized foreignObject text run")
	}
	previousRune, previousFace := rune(0), -1
	for _, current := range value {
		if len(result.placements)+len(result.missing) >= maxForeignGlyphPlacements { return foreignTextMeasurement{}, ErrDocumentTooComplex }
		glyph, faceIndex, found, err := lookupForeignGlyphWithFallbackAtSize(faces, current, fontSize)
		if err != nil { return foreignTextMeasurement{}, err }
		if !found {
			if !allowMissing { return foreignTextMeasurement{}, fmt.Errorf("missing foreignObject glyph U+%04X", current) }
			result.missing = append(result.missing, current); previousFace = -1; continue
		}
		if previousFace == faceIndex {
			kern, err := foreignGlyphKerningAtSize(faces[faceIndex], previousRune, current, fontSize)
			if err != nil { return foreignTextMeasurement{}, err }
			result.advance += kern
		}
		if !finiteMatrixValue(result.advance) || result.advance < 0 || result.advance > maxForeignObjectLayoutExtent {
			return foreignTextMeasurement{}, errors.New("sized foreignObject text advance exceeds limits")
		}
		result.placements = append(result.placements, foreignGlyphPlacement{value:current, faceIndex:faceIndex, originX:result.advance, baseline:baseline, glyph:glyph})
		result.advance += glyph.advance
		if !finiteMatrixValue(result.advance) || result.advance < 0 || result.advance > maxForeignObjectLayoutExtent {
			return foreignTextMeasurement{}, errors.New("sized foreignObject text advance exceeds limits")
		}
		previousRune, previousFace = current, faceIndex
	}
	return result, nil
}

// lookupForeignGlyphWithFallback searches already-resolved faces in family
// order. It reports the winning face index so callers never kern across faces.
func lookupForeignGlyphWithFallback(faces []foreignFontFace, value rune) (foreignGlyphResult, int, bool, error) {
	if !validForeignUnicodeScalar(value) { return foreignGlyphResult{}, -1, false, errors.New("invalid Unicode scalar for foreignObject glyph lookup") }
	if len(faces) == 0 || len(faces) > maxForeignFontFamilies { return foreignGlyphResult{}, -1, false, errors.New("invalid foreignObject fallback face sequence") }
	for index, face := range faces {
		if face == nil { continue }
		glyph, found, err := lookupForeignGlyph(face, value)
		if err != nil { return foreignGlyphResult{}, -1, false, fmt.Errorf("foreignObject fallback face %d: %w", index, err) }
		if found { return glyph, index, true, nil }
	}
	return foreignGlyphResult{}, -1, false, nil
}

const maxForeignGlyphPlacements = 16384

type foreignGlyphPlacement struct {
	value rune
	faceIndex int
	originX, baseline float64
	glyph foreignGlyphResult
}

type foreignTextMeasurement struct {
	placements []foreignGlyphPlacement
	missing []rune
	advance float64
}

// measureForeignTextRun lays out a single logical run without shaping. Kerning
// is applied only to adjacent glyphs supplied by the same face. Missing glyphs
// are either explicit errors or recorded omissions according to allowMissing.
func measureForeignTextRun(value string, faces []foreignFontFace, baseline float64, allowMissing bool) (foreignTextMeasurement, error) {
	var result foreignTextMeasurement
	if !utf8.ValidString(value) { return result, errors.New("invalid UTF-8 in foreignObject text run") }
	if len(faces) == 0 || len(faces) > maxForeignFontFamilies { return result, errors.New("invalid foreignObject face sequence") }
	if !finiteMatrixValue(baseline) || math.Abs(baseline) > maxForeignObjectLayoutExtent {
		return result, errors.New("invalid foreignObject text baseline")
	}
	var previousRune rune
	previousFace := -1
	for _, current := range value {
		if len(result.placements)+len(result.missing) >= maxForeignGlyphPlacements {
			return foreignTextMeasurement{}, ErrDocumentTooComplex
		}
		glyph, faceIndex, found, err := lookupForeignGlyphWithFallback(faces,current)
		if err != nil { return foreignTextMeasurement{}, err }
		if !found {
			if !allowMissing { return foreignTextMeasurement{}, fmt.Errorf("missing foreignObject glyph U+%04X",current) }
			result.missing=append(result.missing,current)
			previousFace=-1
			continue
		}
		if previousFace == faceIndex {
			kern,err:=foreignGlyphKerning(faces[faceIndex],previousRune,current)
			if err!=nil { return foreignTextMeasurement{},err }
			result.advance += kern
			if !finiteMatrixValue(result.advance) || result.advance < 0 || result.advance > maxForeignObjectLayoutExtent {
				return foreignTextMeasurement{}, errors.New("foreignObject text advance exceeds limits")
			}
		}
		origin:=result.advance
		result.placements=append(result.placements,foreignGlyphPlacement{
			value:current,faceIndex:faceIndex,originX:origin,baseline:baseline,glyph:glyph,
		})
		result.advance += glyph.advance
		if !finiteMatrixValue(result.advance) || result.advance < 0 || result.advance > maxForeignObjectLayoutExtent {
			return foreignTextMeasurement{}, errors.New("foreignObject text advance exceeds limits")
		}
		previousRune,previousFace=current,faceIndex
	}
	return result,nil
}

func foreignGlyphKerning(face foreignFontFace, left, right rune) (float64, error) {
	if face == nil || !validForeignUnicodeScalar(left) || !validForeignUnicodeScalar(right) {
		return 0, errors.New("invalid foreignObject kerning request")
	}
	value := face.Kern(left, right)
	if !finiteMatrixValue(value) || math.Abs(value) > maxForeignObjectLayoutExtent {
		return 0, errors.New("invalid foreignObject kerning adjustment")
	}
	return value, nil
}

func validateForeignGlyphResult(value foreignGlyphResult) error {
	if !finiteMatrixValue(value.advance) || value.advance < 0 || value.advance > maxForeignObjectLayoutExtent {
		return errors.New("invalid foreignObject glyph advance")
	}
	bounds := value.bounds
	if bounds.Dx() < 0 || bounds.Dy() < 0 || bounds.Dx() > maxForeignGlyphDimension || bounds.Dy() > maxForeignGlyphDimension {
		return errors.New("foreignObject glyph bounds exceed limits")
	}
	if bounds.Dx() > 0 && bounds.Dy() > maxForeignGlyphPixels/bounds.Dx() {
		return ErrDocumentTooComplex
	}
	if value.mask != nil && value.mask.Bounds() != bounds {
		return errors.New("foreignObject glyph mask bounds mismatch")
	}
	if value.mask == nil && !bounds.Empty() {
		return errors.New("foreignObject glyph has bounds without a mask")
	}
	return nil
}

func cloneForeignTextStyle(style map[string]string) map[string]string {
	if len(style) == 0 { return nil }
	clone := make(map[string]string, len(style))
	for key, value := range style { clone[key] = value }
	return clone
}

func equalForeignTextStyle(a, b map[string]string) bool {
	if len(a) != len(b) { return false }
	for key, value := range a { if b[key] != value { return false } }
	return true
}

// appendForeignTextRun coalesces adjacent text with identical computed style.
// The aggregate run counter bounds style fragmentation across the whole layout.
func appendForeignTextRun(line *foreignLayoutLine, text string, metrics foreignLayoutMetrics, runCount *int) error {
	if text == "" { return nil }
	if len(line.runs) > 0 {
		last := &line.runs[len(line.runs)-1]
		if last.fontSize == metrics.fontSize && last.lineHeight == metrics.lineHeight &&
			last.whiteSpace == metrics.whiteSpace && equalForeignTextStyle(last.style, metrics.style) {
			last.text += text
			line.text += text
			return nil
		}
	}
	if runCount == nil || *runCount >= maxForeignObjectTextRuns { return ErrDocumentTooComplex }
	(*runCount)++
	line.runs = append(line.runs, foreignLayoutTextRun{
		text:text, fontSize:metrics.fontSize, lineHeight:metrics.lineHeight,
		whiteSpace:metrics.whiteSpace, style:cloneForeignTextStyle(metrics.style),
	})
	if metrics.lineHeight > line.height { line.height = metrics.lineHeight }
	line.text += text
	return nil
}

func trimForeignLayoutLineSpace(line *foreignLayoutLine) float64 {
	if line == nil || !strings.HasSuffix(line.text, " ") { return 0 }
	line.text = strings.TrimSuffix(line.text, " ")
	removedAdvance := 0.0
	for len(line.runs) > 0 {
		last := &line.runs[len(line.runs)-1]
		if strings.HasSuffix(last.text, " ") && removedAdvance == 0 {
			removedAdvance = last.fontSize * 0.5
		}
		last.text = strings.TrimSuffix(last.text, " ")
		if last.text != "" { break }
		line.runs = line.runs[:len(line.runs)-1]
	}
	return removedAdvance
}

type foreignLayoutPaintKind uint8

const (
	foreignPaintBox foreignLayoutPaintKind = iota
	foreignPaintTextLine
	foreignPaintChild
	foreignPaintNestedSVG
)

// foreignLayoutPaintItem preserves the order in which box backgrounds,
// completed text lines, and block children enter the paint tree. It is a
// planning representation only; nested SVG operations are still fail-closed until delegated painting is transactional.
type foreignLayoutPaintItem struct {
	kind foreignLayoutPaintKind
	box *foreignLayoutBox
	line foreignLayoutLine
}

const maxForeignObjectPaintItems = 2*maxForeignObjectLayoutNodes + maxForeignObjectLayoutLines

// foreignNestedSVGFixedViewport resolves nested SVG dimensions against the
// active XHTML containing block. Invalid negative lengths use auto sizing;
// percentages resolve against the corresponding containing-block axis.
type foreignNestedSVGViewportContext struct {
	width, height float64
	metrics foreignLayoutMetrics
}

func foreignNestedSVGFixedViewport(node *svgNode, contexts ...foreignNestedSVGViewportContext) (float64, float64, error) {
	if len(contexts) > 1 {
		return 0, 0, fmt.Errorf("%w: nested SVG viewport accepts at most one layout context", ErrUnsupportedElement)
	}
	var containingWidth, containingHeight float64
	var metrics foreignLayoutMetrics
	if len(contexts) == 1 {
		containingWidth, containingHeight, metrics = contexts[0].width, contexts[0].height, contexts[0].metrics
	}
	if node == nil || node.name != "svg" || node.namespaceURI != svgNamespaceURI {
		return 0, 0, fmt.Errorf("%w: nested foreignObject SVG viewport requires an SVG node", ErrUnsupportedElement)
	}
	widthRaw, widthOK := node.attrs["width"]
	heightRaw, heightOK := node.attrs["height"]
	if !widthOK || !heightOK {
		return 0, 0, fmt.Errorf("%w: nested SVG in foreignObject requires explicit width and height", ErrUnsupportedElement)
	}
	if len(contexts) == 0 {
		// Legacy direct callers have no containing block against which a
		// percentage can be resolved. Keep that case explicitly unsupported.
		for _, raw := range []string{widthRaw, heightRaw} {
			trimmed := strings.TrimSpace(raw)
			if strings.HasSuffix(trimmed, "%") {
				return 0, 0, fmt.Errorf("%w: percentage nested SVG viewport requires a containing block", ErrUnsupportedElement)
			}
			if value, err := strconv.ParseFloat(trimmed, 64); err == nil && value > maxForeignObjectLayoutExtent {
				return 0, 0, fmt.Errorf("%w: nested SVG viewport exceeds layout extent", ErrUnsupportedElement)
			}
		}
	}
	if !finiteMatrixValue(containingWidth) || containingWidth < 0 ||
		!finiteMatrixValue(containingHeight) || containingHeight < 0 {
		return 0, 0, ErrDocumentTooComplex
	}
	// A negative or unsupported SVG viewport dimension is treated as auto
	// at this XHTML replaced-element boundary. Auto fills the containing
	// block on that axis; an explicit zero remains a zero-sized viewport.
	resolve := func(raw string, fallback float64) float64 {
		trimmed := strings.TrimSpace(raw)
		if strings.HasSuffix(trimmed, "%") {
			if len(contexts) == 0 {
				return fallback
			}
			percentage, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(trimmed, "%")), 64)
			if err == nil && finiteMatrixValue(percentage) && percentage >= 0 {
				value := fallback * percentage / 100
				if finiteMatrixValue(value) && value <= maxForeignObjectLayoutExtent {
					return value
				}
			}
			return fallback
		}
		value, valid := parseForeignCSSLengthWithFont(trimmed, false, metrics.fontSize, metrics.xHeight, metrics.rootFontSize)
		if valid && value >= 0 {
			return value
		}
		return fallback
	}
	width := resolve(widthRaw, containingWidth)
	height := resolve(heightRaw, containingHeight)
	return width, height, nil
}

type foreignLayoutMetrics struct {
	fontSize float64
	rootFontSize float64
	xHeight float64
	lineHeight float64
	// Positive values preserve unitless CSS line-height inheritance.
	lineHeightScale float64
	whiteSpace string
	style map[string]string
}

func parseForeignCSSLength(raw string, allowAuto bool) (float64, bool) {
	return parseForeignCSSLengthWithFont(raw, allowAuto, 16, 8, 16)
}

// parseForeignCSSLengthWithFont resolves font-relative units in the bounded
// foreignObject layout context. Render layout supplies the selected font's
// x-height when its lowercase x glyph is available; other callers may retain
// the CSS 0.5em fallback by supplying that value explicitly.
func parseForeignCSSLengthWithFont(raw string, allowAuto bool, fontSize, xHeight, rootFontSize float64) (float64, bool) {
	v := strings.TrimSpace(strings.ToLower(raw))
	if allowAuto && v == "auto" { return 0, true }
	if v == "" { return 0, false }
	unit := 1.0
	switch {
	case strings.HasSuffix(v, "rem"):
		if !finiteMatrixValue(rootFontSize) || rootFontSize <= 0 { return 0, false }
		unit, v = rootFontSize, strings.TrimSpace(strings.TrimSuffix(v, "rem"))
	case strings.HasSuffix(v, "em"):
		if !finiteMatrixValue(fontSize) || fontSize <= 0 { return 0, false }
		unit, v = fontSize, strings.TrimSpace(strings.TrimSuffix(v, "em"))
	case strings.HasSuffix(v, "ex"):
		if !finiteMatrixValue(fontSize) || fontSize <= 0 { return 0, false }
		if !finiteMatrixValue(xHeight) || xHeight <= 0 || xHeight > fontSize { xHeight = fontSize * 0.5 }
		unit, v = xHeight, strings.TrimSpace(strings.TrimSuffix(v, "ex"))
	default:
		for _, candidate := range []struct{ suffix string; scale float64 }{
			{"px",1}, {"in",96}, {"cm",96/2.54}, {"mm",96/25.4}, {"pt",96.0/72.0}, {"pc",16},
		} {
			if strings.HasSuffix(v, candidate.suffix) {
				unit = candidate.scale
				v = strings.TrimSpace(strings.TrimSuffix(v,candidate.suffix))
				break
			}
		}
	}
	n, err := strconv.ParseFloat(v,64)
	if err != nil || !finiteMatrixValue(n) || n < 0 { return 0,false }
	n *= unit
	if !finiteMatrixValue(n) || n > maxForeignObjectLayoutExtent { return 0,false }
	return n,true
}

func foreignBoxEdges(style map[string]string, prefix string, fontSize, xHeight, rootFontSize float64) ([4]float64, error) {
	var edges [4]float64
	if raw, ok := style[prefix]; ok {
		parts := strings.Fields(raw)
		if len(parts)<1 || len(parts)>4 { return edges, fmt.Errorf("invalid foreignObject %s shorthand",prefix) }
		values:=make([]float64,len(parts))
		for i,p:=range parts { v,ok:=parseForeignCSSLengthWithFont(p,false,fontSize,xHeight,rootFontSize);if !ok{return edges,fmt.Errorf("invalid foreignObject %s value %q",prefix,p)};values[i]=v }
		switch len(values) {
		case 1: edges=[4]float64{values[0],values[0],values[0],values[0]}
		case 2: edges=[4]float64{values[0],values[1],values[0],values[1]}
		case 3: edges=[4]float64{values[0],values[1],values[2],values[1]}
		case 4: edges=[4]float64{values[0],values[1],values[2],values[3]}
		}
	}
	keys:=[]string{prefix+"-top",prefix+"-right",prefix+"-bottom",prefix+"-left"}
	for i,key:=range keys { if raw,ok:=style[key];ok { v,valid:=parseForeignCSSLengthWithFont(raw,false,fontSize,xHeight,rootFontSize);if !valid{return edges,fmt.Errorf("invalid foreignObject %s value %q",key,raw)};edges[i]=v } }
	return edges,nil
}

func numberOnlyCSSValue(value string) bool {
	if value == "" { return false }
	_, err := strconv.ParseFloat(value,64)
	return err == nil
}

func foreignNodeMetrics(node *foreignLayoutNode, parent foreignLayoutMetrics, budget *temporarySurfaceBudget) (foreignLayoutMetrics,error) {
	m:=parent
	m.style=cloneForeignTextStyle(parent.style)
	for key,value:=range node.style { if m.style==nil { m.style=make(map[string]string) };m.style[key]=value }
	// These text properties are inherited. Resolve CSS-wide keywords before
	// spacing and kerning consumers parse their computed values.
	for _, property := range []string{"font-kerning", "letter-spacing", "word-spacing"} {
		raw, ok := node.style[property]
		if !ok { continue }
		switch strings.ToLower(strings.TrimSpace(raw)) {
		case "inherit", "unset":
			if inherited, exists := parent.style[property]; exists {
				m.style[property] = inherited
			} else {
				delete(m.style, property)
			}
		case "initial":
			switch property {
			case "font-kerning":
				m.style[property] = "auto"
			default:
				m.style[property] = "normal"
			}
		}
	}
	parentXHeight:=parent.xHeight
	if !finiteMatrixValue(parentXHeight)||parentXHeight<=0 { parentXHeight=parent.fontSize*0.5 }
	if raw,ok:=node.style["font-size"];ok { v,valid:=parseForeignCSSLengthWithFont(raw,false,parent.fontSize,parentXHeight,parent.rootFontSize);if !valid||v==0{return m,fmt.Errorf("unsupported foreignObject font-size %q",raw)};m.fontSize=v }
	xHeight,err:=foreignLayoutSelectedXHeight(m,budget)
	if err!=nil{return m,err}
	m.xHeight=xHeight
	if m.lineHeightScale > 0 { m.lineHeight = m.fontSize * m.lineHeightScale }
	if raw,ok:=node.style["line-height"];ok {
		value := strings.ToLower(strings.TrimSpace(raw))
		switch {
		case value == "normal":
			m.lineHeightScale = 1.2
			m.lineHeight = m.fontSize * m.lineHeightScale
		case strings.HasSuffix(value,"%"):
			n,err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(value,"%")),64)
			if err != nil || !finiteMatrixValue(n) || n <= 0 || n > maxForeignObjectLayoutExtent/100 { return m,fmt.Errorf("unsupported foreignObject line-height %q",raw) }
			m.lineHeightScale = 0
			m.lineHeight = m.fontSize * n / 100
			if !finiteMatrixValue(m.lineHeight) || m.lineHeight > maxForeignObjectLayoutExtent {
				return m,fmt.Errorf("unsupported foreignObject line-height %q",raw)
			}
		case numberOnlyCSSValue(value):
			n,err := strconv.ParseFloat(value,64)
			if err != nil || !finiteMatrixValue(n) || n <= 0 || n > maxForeignObjectLayoutExtent/m.fontSize { return m,fmt.Errorf("unsupported foreignObject line-height %q",raw) }
			m.lineHeightScale = n
			m.lineHeight = m.fontSize * n
		default:
			v,valid := parseForeignCSSLengthWithFont(value,false,m.fontSize,m.xHeight,parent.rootFontSize)
			if !valid || v == 0 { return m,fmt.Errorf("unsupported foreignObject line-height %q",raw) }
			m.lineHeightScale = 0
			m.lineHeight = v
		}
	}
	if raw,ok:=node.style["white-space"];ok {
		value := strings.ToLower(strings.TrimSpace(raw))
		switch value {
		case "inherit", "unset":
			// white-space is inherited; inherit and unset retain the parent value.
			m.whiteSpace = parent.whiteSpace
			if m.whiteSpace == "" { m.whiteSpace = "normal" }
			m.style["white-space"] = m.whiteSpace
		case "initial":
			m.whiteSpace = "normal"
			m.style["white-space"] = "normal"
		case "normal", "nowrap", "pre", "pre-wrap", "pre-line":
			m.whiteSpace = value
			m.style["white-space"] = value
		default:
			return m,fmt.Errorf("unsupported foreignObject white-space %q",raw)
		}
	}
	return m,nil
}

// foreignLayoutGlyphAdvance uses the same selected-font fallback chain as
// text painting. The half-em estimate remains only for layouts without an
// explicitly configured font provider/family; a configured face with no glyph
// contributes zero advance, matching the painter's missing-glyph behavior.
func foreignLayoutGlyphAdvance(value rune, metrics foreignLayoutMetrics, budget *temporarySurfaceBudget) (float64, error) {
	fallback := metrics.fontSize * 0.5
	if budget == nil || budget.fontProvider == nil || strings.TrimSpace(metrics.style["font-family"]) == "" {
		return fallback, nil
	}
	families, err := parseForeignFontFamilyList(metrics.style["font-family"])
	if err != nil { return 0, err }
	weight, style, err := normalizeForeignFontDescriptor(metrics.style["font-weight"], metrics.style["font-style"])
	if err != nil { return 0, err }
	faces := make([]foreignFontFace, 0, len(families))
	for _, family := range families {
		face, found, resolveErr := budget.fontProvider.Resolve(family, weight, style)
		if resolveErr != nil { return 0, fmt.Errorf("resolve foreignObject layout font family %q: %w", family, resolveErr) }
		if found {
			if face == nil { return 0, errors.New("foreignObject font provider returned a nil layout face") }
			faces = append(faces, face)
		}
	}
	if len(faces) == 0 { return fallback, nil }
	glyph, _, found, err := lookupForeignGlyphWithFallbackAtSize(faces, value, metrics.fontSize)
	if err != nil { return 0, err }
	if !found { return 0, nil }
	return glyph.advance, nil
}

// foreignLayoutLetterSpacing resolves CSS letter-spacing. Unlike box dimensions, letter-spacing permits negative lengths.
func foreignLayoutLetterSpacing(metrics foreignLayoutMetrics) (float64, error) {
	raw := strings.TrimSpace(strings.ToLower(metrics.style["letter-spacing"]))
	if raw == "" || raw == "normal" { return 0, nil }
	negative := strings.HasPrefix(raw, "-")
	value := raw
	if negative { value = strings.TrimSpace(strings.TrimPrefix(raw, "-")) }
	spacing, ok := parseForeignCSSLengthWithFont(value, false, metrics.fontSize, metrics.xHeight, metrics.rootFontSize)
	if !ok { return 0, fmt.Errorf("unsupported foreignObject letter-spacing %q", raw) }
	if negative { spacing = -spacing }
	return spacing, nil
}

// foreignLayoutWordSpacing resolves CSS word-spacing lengths and percentages.
// Percentages are relative to the selected font's space advance.
func foreignLayoutWordSpacing(metrics foreignLayoutMetrics, spaceAdvance float64) (float64, error) {
	raw := strings.TrimSpace(strings.ToLower(metrics.style["word-spacing"]))
	if raw == "" || raw == "normal" { return 0, nil }
	if strings.HasSuffix(raw, "%") {
		n, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(raw, "%")), 64)
		if err != nil || !finiteMatrixValue(n) || math.Abs(n) > maxForeignObjectLayoutExtent/100 {
			return 0, fmt.Errorf("unsupported foreignObject word-spacing %q", raw)
		}
		spacing := spaceAdvance * n / 100
		if !finiteMatrixValue(spacing) || math.Abs(spacing) > maxForeignObjectLayoutExtent {
			return 0, fmt.Errorf("unsupported foreignObject word-spacing %q", raw)
		}
		return spacing, nil
	}
	negative := strings.HasPrefix(raw, "-")
	value := raw
	if negative { value = strings.TrimSpace(strings.TrimPrefix(raw, "-")) }
	spacing, ok := parseForeignCSSLengthWithFont(value, false, metrics.fontSize, metrics.xHeight, metrics.rootFontSize)
	if !ok { return 0, fmt.Errorf("unsupported foreignObject word-spacing %q", raw) }
	if negative { spacing = -spacing }
	return spacing, nil
}

// foreignLayoutFontKerningEnabled resolves the inherited CSS font-kerning switch.
// SVG 2 replaces the removed SVG 1.1 kerning property with this CSS property.
func foreignLayoutFontKerningEnabled(metrics foreignLayoutMetrics) (bool, error) {
	raw := strings.ToLower(strings.TrimSpace(metrics.style["font-kerning"]))
	switch raw {
	case "", "auto", "normal":
		return true, nil
	case "none":
		return false, nil
	default:
		return false, fmt.Errorf("unsupported foreignObject font-kerning %q", raw)
	}
}

func foreignLayoutKerningCompatible(a, b foreignLayoutMetrics) (bool, error) {
	if a.fontSize != b.fontSize || !strings.EqualFold(strings.TrimSpace(a.style["font-family"]), strings.TrimSpace(b.style["font-family"])) { return false, nil }
	aKerning, err := foreignLayoutFontKerningEnabled(a)
	if err != nil { return false, err }
	bKerning, err := foreignLayoutFontKerningEnabled(b)
	if err != nil { return false, err }
	if aKerning != bKerning { return false, nil }
	aw, as, err := normalizeForeignFontDescriptor(a.style["font-weight"], a.style["font-style"])
	if err != nil { return false, err }
	bw, bs, err := normalizeForeignFontDescriptor(b.style["font-weight"], b.style["font-style"])
	if err != nil { return false, err }
	return aw == bw && as == bs, nil
}

// foreignLayoutGlyphKerning resolves both characters through the configured
// fallback chain and applies kerning only when the same face supplies them.
func foreignLayoutGlyphKerning(left, right rune, metrics foreignLayoutMetrics, budget *temporarySurfaceBudget) (float64, error) {
	enabled, enabledErr := foreignLayoutFontKerningEnabled(metrics)
	if enabledErr != nil { return 0, enabledErr }
	if !enabled { return 0, nil }
	if budget == nil || budget.fontProvider == nil || strings.TrimSpace(metrics.style["font-family"]) == "" { return 0, nil }
	families, err := parseForeignFontFamilyList(metrics.style["font-family"])
	if err != nil { return 0, err }
	weight, style, err := normalizeForeignFontDescriptor(metrics.style["font-weight"], metrics.style["font-style"])
	if err != nil { return 0, err }
	faces := make([]foreignFontFace, 0, len(families))
	for _, family := range families {
		face, found, resolveErr := budget.fontProvider.Resolve(family, weight, style)
		if resolveErr != nil { return 0, fmt.Errorf("resolve foreignObject kerning font family %q: %w", family, resolveErr) }
		if found {
			if face == nil { return 0, errors.New("foreignObject font provider returned a nil kerning face") }
			faces = append(faces, face)
		}
	}
	if len(faces) == 0 { return 0, nil }
	_, leftFace, leftFound, err := lookupForeignGlyphWithFallbackAtSize(faces, left, metrics.fontSize)
	if err != nil { return 0, err }
	_, rightFace, rightFound, err := lookupForeignGlyphWithFallbackAtSize(faces, right, metrics.fontSize)
	if err != nil { return 0, err }
	if !leftFound || !rightFound || leftFace != rightFace { return 0, nil }
	return foreignGlyphKerningAtSize(faces[leftFace], left, right, metrics.fontSize)
}

// foreignLayoutSelectedXHeight resolves the lowercase x glyph through the
// render-scoped fallback chain. The face that supplies that glyph defines the
// CSS ex metric for this layout context; absent optional metrics use 0.5em.
func foreignLayoutSelectedXHeight(metrics foreignLayoutMetrics, budget *temporarySurfaceBudget) (float64,error) {
	fallback:=metrics.fontSize*0.5
	if budget==nil||budget.fontProvider==nil{return fallback,nil}
	familyRaw:=strings.TrimSpace(metrics.style["font-family"])
	if familyRaw==""{return fallback,nil}
	families,err:=parseForeignFontFamilyList(familyRaw);if err!=nil{return 0,err}
	weight,style,err:=normalizeForeignFontDescriptor(metrics.style["font-weight"],metrics.style["font-style"]);if err!=nil{return 0,err}
	for _,family:=range families {
		face,found,resolveErr:=budget.fontProvider.Resolve(family,weight,style)
		if resolveErr!=nil{return 0,fmt.Errorf("resolve foreignObject x-height font family %q: %w",family,resolveErr)}
		if !found{continue}
		if face==nil{return 0,errors.New("foreignObject font provider returned a nil x-height face")}
		_,glyphFound,glyphErr:=lookupForeignGlyphAtSize(face,'x',metrics.fontSize)
		if glyphErr!=nil{return 0,fmt.Errorf("foreignObject x-height glyph lookup for family %q: %w",family,glyphErr)}
		if !glyphFound{continue}
		xHeight,metricErr:=lookupForeignFontXHeightAtSize(face,metrics.fontSize)
		if metricErr!=nil {
			if errors.Is(metricErr,ErrUnsupportedElement){return fallback,nil}
			return 0,fmt.Errorf("foreignObject x-height metric for family %q: %w",family,metricErr)
		}
		return xHeight,nil
	}
	return fallback,nil
}
// foreignObjectInheritedTextMetrics transfers the supported inherited text
// properties from the SVG host chain into the bounded XHTML layout context.
// It intentionally excludes SVG paint/compositing properties; XHTML descendants
// continue to resolve their own inline declarations in foreignNodeMetrics.
func foreignObjectInheritedTextMetrics(root *svgNode, host svgStyle) (foreignLayoutMetrics, error) {
	if root == nil || root.name != "foreignObject" || root.namespaceURI != svgNamespaceURI {
		return foreignLayoutMetrics{}, errors.New("foreignObject text context requires an SVG foreignObject")
	}
	metrics := foreignLayoutMetrics{
		fontSize: host.fontSize, rootFontSize: host.fontSize, xHeight: host.fontSize*0.5, lineHeight: host.fontSize * 1.2, lineHeightScale: 1.2,
		whiteSpace: "normal", style: map[string]string{"color": "black"},
	}
	if !finiteMatrixValue(metrics.fontSize) || metrics.fontSize <= 0 {
		return foreignLayoutMetrics{}, errors.New("invalid inherited foreignObject font size")
	}
	chain := make([]*svgNode, 0, 8)
	for node := root; node != nil; node = node.parent { chain = append(chain, node) }
	properties := []string{"font-family", "font-style", "font-weight", "font-kerning", "white-space", "letter-spacing", "word-spacing", "color"}
	for i := len(chain)-1; i >= 0; i-- {
		node := chain[i]
		for _, property := range properties {
			raw, ok := styleProperty(node, property)
			if !ok { continue }
			if resolved, valid := resolveCSSCustomPropertiesWithFallbacks(node, host.customPropertyFallback, raw, 0); valid {
				raw = strings.TrimSpace(resolved)
			} else {
				continue
			}
			raw = strings.TrimSpace(raw)
			switch strings.ToLower(raw) {
			case "inherit", "unset":
				continue
			case "initial":
				if property == "white-space" {
					// Keep the computed initial value explicit in the transferred
					// XHTML style map. A later descendant's inherit must inherit
					// normal, not mistake the absent map entry for no resolution.
					metrics.whiteSpace = "normal"
					metrics.style[property] = "normal"
				} else {
					delete(metrics.style, property)
				}
				continue
			}
			if property == "color" && parseColor(raw) == nil {
				return foreignLayoutMetrics{}, fmt.Errorf("unsupported inherited foreignObject text color %q", raw)
			}
			if property == "white-space" {
				raw = strings.ToLower(strings.TrimSpace(raw))
				if raw != "normal" && raw != "nowrap" && raw != "pre" && raw != "pre-wrap" && raw != "pre-line" {
					return foreignLayoutMetrics{}, fmt.Errorf("unsupported inherited foreignObject white-space %q", raw)
				}
				metrics.whiteSpace = raw
			}
			metrics.style[property] = raw
		}
	}
	metrics.style["font-size"] = strconv.FormatFloat(metrics.fontSize, 'f', -1, 64) + "px"
	return metrics, nil
}



type foreignLayoutClip struct {
	x, y, width, height float64
}

func intersectForeignLayoutClips(a, b foreignLayoutClip) foreignLayoutClip {
	left := math.Max(a.x, b.x)
	top := math.Max(a.y, b.y)
	right := math.Min(a.x+a.width, b.x+b.width)
	bottom := math.Min(a.y+a.height, b.y+b.height)
	if right < left { right = left }
	if bottom < top { bottom = top }
	return foreignLayoutClip{x:left, y:top, width:right-left, height:bottom-top}
}


type foreignLayoutPoint struct {
	x, y float64
}

type foreignLayoutPolygon [4]foreignLayoutPoint

// transformForeignLayoutClip preserves the four transformed corners. A
// rotated or skewed clip is not an axis-aligned rectangle; retaining the
// quadrilateral avoids incorrectly expanding it to an AABB.
func transformForeignLayoutClip(clip foreignLayoutClip, transform matrix) (foreignLayoutPolygon, error) {
	if !transform.finite() || !finiteMatrixValue(clip.x) || !finiteMatrixValue(clip.y) ||
		!finiteMatrixValue(clip.width) || !finiteMatrixValue(clip.height) ||
		clip.width < 0 || clip.height < 0 {
		return foreignLayoutPolygon{}, fmt.Errorf("%w: invalid foreignObject clip transform", ErrUnsupportedTransform)
	}
	corners := [4]foreignLayoutPoint{
		{x:clip.x, y:clip.y},
		{x:clip.x+clip.width, y:clip.y},
		{x:clip.x+clip.width, y:clip.y+clip.height},
		{x:clip.x, y:clip.y+clip.height},
	}
	var polygon foreignLayoutPolygon
	for i, corner := range corners {
		x, y := transform.point(corner.x, corner.y)
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) {
			return foreignLayoutPolygon{}, fmt.Errorf("%w: foreignObject clip transform overflow", ErrUnsupportedTransform)
		}
		polygon[i] = foreignLayoutPoint{x:x, y:y}
	}
	return polygon, nil
}


const (
	maxForeignLayoutClipPolygonVertices = 16
	maxForeignLayoutIntersectionVertices = 32
)

func foreignLayoutCross(a, b, p foreignLayoutPoint) float64 {
	return (b.x-a.x)*(p.y-a.y) - (b.y-a.y)*(p.x-a.x)
}

func foreignLayoutPolygonArea2(polygon []foreignLayoutPoint) float64 {
	var area float64
	for i, p := range polygon {
		next := polygon[(i+1)%len(polygon)]
		area += p.x*next.y - next.x*p.y
	}
	return area
}

func validateForeignLayoutConvexPolygon(polygon []foreignLayoutPoint) (float64, error) {
	if len(polygon) < 3 || len(polygon) > maxForeignLayoutClipPolygonVertices {
		return 0, fmt.Errorf("%w: invalid foreignObject clip polygon vertex count", ErrUnsupportedTransform)
	}
	for _, p := range polygon {
		if !finiteMatrixValue(p.x) || !finiteMatrixValue(p.y) {
			return 0, fmt.Errorf("%w: non-finite foreignObject clip vertex", ErrUnsupportedTransform)
		}
	}
	// Reject self-intersecting boundaries before treating a zero signed
	// area as an empty (degenerate) clip. A bow-tie polygon can have exactly
	// zero shoelace area while still describing an invalid outer clip.
	for i, a := range polygon {
		b := polygon[(i+1)%len(polygon)]
		for j := i+1; j < len(polygon); j++ {
			// Adjacent edges share a legitimate endpoint and are not tested.
			if j == i || j == (i+1)%len(polygon) || (j+1)%len(polygon) == i {
				continue
			}
			c, d := polygon[j], polygon[(j+1)%len(polygon)]
			abC, abD := foreignLayoutCross(a,b,c), foreignLayoutCross(a,b,d)
			cdA, cdB := foreignLayoutCross(c,d,a), foreignLayoutCross(c,d,b)
			if !finiteMatrixValue(abC) || !finiteMatrixValue(abD) || !finiteMatrixValue(cdA) || !finiteMatrixValue(cdB) {
				return 0, fmt.Errorf("%w: foreignObject clip polygon intersection overflow", ErrUnsupportedTransform)
			}
			if ((abC > 1e-12 && abD < -1e-12) || (abC < -1e-12 && abD > 1e-12)) &&
				((cdA > 1e-12 && cdB < -1e-12) || (cdA < -1e-12 && cdB > 1e-12)) {
				return 0, fmt.Errorf("%w: foreignObject clip polygon self-intersects", ErrUnsupportedTransform)
			}
		}
	}
	area := foreignLayoutPolygonArea2(polygon)
	if !finiteMatrixValue(area) {
		return 0, fmt.Errorf("%w: foreignObject clip polygon area overflow", ErrUnsupportedTransform)
	}
	if math.Abs(area) <= 1e-12 { return 0, nil }
	orientation := 1.0
	if area < 0 { orientation = -1 }
	sign := 0.0
	for i, a := range polygon {
		b, c := polygon[(i+1)%len(polygon)], polygon[(i+2)%len(polygon)]
		cross := foreignLayoutCross(a,b,c)
		if !finiteMatrixValue(cross) { return 0, fmt.Errorf("%w: foreignObject clip polygon cross-product overflow",ErrUnsupportedTransform) }
		if math.Abs(cross) <= 1e-12 { continue }
		if sign == 0 { sign = cross } else if sign*cross < 0 {
			return 0, fmt.Errorf("%w: foreignObject clip polygon is not convex",ErrUnsupportedTransform)
		}
	}
	return orientation,nil
}

func appendForeignLayoutClipPoint(points []foreignLayoutPoint, point foreignLayoutPoint) []foreignLayoutPoint {
	if len(points)>0 {
		last:=points[len(points)-1]
		if math.Abs(last.x-point.x)<=1e-10 && math.Abs(last.y-point.y)<=1e-10 { return points }
	}
	return append(points,point)
}

// intersectForeignLayoutPolygons clips one convex polygon by another using
// Sutherland-Hodgman, retaining transformed boundaries instead of AABBs.
func intersectForeignLayoutPolygons(subject, clip []foreignLayoutPoint) ([]foreignLayoutPoint,error) {
	_,err:=validateForeignLayoutConvexPolygon(subject); if err!=nil{return nil,err}
	clipOrientation,err:=validateForeignLayoutConvexPolygon(clip); if err!=nil{return nil,err}
	if math.Abs(foreignLayoutPolygonArea2(subject))<=1e-12 || clipOrientation==0{return nil,nil}
	output:=append([]foreignLayoutPoint(nil),subject...)
	for edgeIndex,edgeStart:=range clip {
		edgeEnd:=clip[(edgeIndex+1)%len(clip)]
		input:=output; output=nil
		if len(input)==0{return nil,nil}
		dx,dy:=edgeEnd.x-edgeStart.x,edgeEnd.y-edgeStart.y
		tolerance:=1e-10*math.Max(1,math.Abs(dx)+math.Abs(dy))
		previous:=input[len(input)-1]
		previousDistance:=foreignLayoutCross(edgeStart,edgeEnd,previous)*clipOrientation
		previousInside:=previousDistance>=-tolerance
		for _,current:=range input {
			currentDistance:=foreignLayoutCross(edgeStart,edgeEnd,current)*clipOrientation
			currentInside:=currentDistance>=-tolerance
			if currentInside!=previousInside {
				denominator:=previousDistance-currentDistance
				if denominator==0||!finiteMatrixValue(denominator){return nil,fmt.Errorf("%w: unstable foreignObject clip intersection",ErrUnsupportedTransform)}
				t:=previousDistance/denominator
				point:=foreignLayoutPoint{x:previous.x+t*(current.x-previous.x),y:previous.y+t*(current.y-previous.y)}
				if !finiteMatrixValue(t)||!finiteMatrixValue(point.x)||!finiteMatrixValue(point.y){return nil,fmt.Errorf("%w: foreignObject clip intersection overflow",ErrUnsupportedTransform)}
				output=appendForeignLayoutClipPoint(output,point)
			}
			if currentInside{output=appendForeignLayoutClipPoint(output,current)}
			if len(output)>maxForeignLayoutIntersectionVertices{return nil,fmt.Errorf("%w: foreignObject clip intersection vertex budget exceeded",ErrDocumentTooComplex)}
			previous,previousDistance,previousInside=current,currentDistance,currentInside
		}
		if len(output)>1 {
			first,last:=output[0],output[len(output)-1]
			if math.Abs(first.x-last.x)<=1e-10&&math.Abs(first.y-last.y)<=1e-10{output=output[:len(output)-1]}
		}
	}
	if len(output)<3||math.Abs(foreignLayoutPolygonArea2(output))<=1e-12{return nil,nil}
	// Sutherland-Hodgman preserves winding but its first vertex depends on
	// the subject/clip traversal order. Rotate the cycle to a deterministic
	// topmost-then-leftmost vertex without reversing its winding.
	first := 0
	for i := 1; i < len(output); i++ {
		if output[i].y < output[first].y ||
			(output[i].y == output[first].y && output[i].x < output[first].x) {
			first = i
		}
	}
	if first != 0 {
		canonical := make([]foreignLayoutPoint, 0, len(output))
		canonical = append(canonical, output[first:]...)
		canonical = append(canonical, output[:first]...)
		output = canonical
	}
	return output,nil
}

func foreignLayoutPolygonContains(polygon []foreignLayoutPoint, x, y, orientation float64) bool {
	point:=foreignLayoutPoint{x:x,y:y}
	for i,a:=range polygon {
		b:=polygon[(i+1)%len(polygon)]
		distance:=foreignLayoutCross(a,b,point)*orientation
		tolerance:=1e-10*math.Max(1,math.Abs(b.x-a.x)+math.Abs(b.y-a.y))
		if distance < -tolerance { return false }
	}
	return true
}

// rasterizeForeignLayoutClipMask creates a bounded pixel-center alpha mask.
// Its allocation is charged to the render-scoped temporary surface budget.
func rasterizeForeignLayoutClipMask(bounds image.Rectangle, polygon []foreignLayoutPoint, budget *temporarySurfaceBudget) (*image.Alpha,func(),error) {
	orientation,err:=validateForeignLayoutConvexPolygon(polygon)
	if err!=nil{return nil,nil,err}
	if orientation==0{return image.NewAlpha(image.Rectangle{}),func(){},nil}
	if budget==nil{return nil,nil,ErrTemporaryPixelLimit}
	if bounds.Empty(){return image.NewAlpha(image.Rectangle{}),func(){},nil}
	minX,minY,maxX,maxY:=polygon[0].x,polygon[0].y,polygon[0].x,polygon[0].y
	for _,p:=range polygon[1:] { minX=math.Min(minX,p.x);minY=math.Min(minY,p.y);maxX=math.Max(maxX,p.x);maxY=math.Max(maxY,p.y) }
	minX=math.Max(minX,float64(bounds.Min.X));minY=math.Max(minY,float64(bounds.Min.Y))
	maxX=math.Min(maxX,float64(bounds.Max.X));maxY=math.Min(maxY,float64(bounds.Max.Y))
	if maxX<=minX||maxY<=minY{return image.NewAlpha(image.Rectangle{}),func(){},nil}
	maskBounds:=image.Rect(int(math.Floor(minX)),int(math.Floor(minY)),int(math.Ceil(maxX)),int(math.Ceil(maxY))).Intersect(bounds)
	if maskBounds.Empty(){return image.NewAlpha(image.Rectangle{}),func(){},nil}
	pixels:=int64(maskBounds.Dx())*int64(maskBounds.Dy())
	release,err:=budget.reservePixels(pixels);if err!=nil{return nil,nil,err}
	mask:=image.NewAlpha(maskBounds)
	const samplesPerAxis=4
	sampleCount:=samplesPerAxis*samplesPerAxis
	for y:=maskBounds.Min.Y;y<maskBounds.Max.Y;y++ { for x:=maskBounds.Min.X;x<maskBounds.Max.X;x++ {
		covered:=0
		for sy:=0;sy<samplesPerAxis;sy++ { for sx:=0;sx<samplesPerAxis;sx++ {
			sampleX:=float64(x)+(float64(sx)+0.5)/samplesPerAxis
			sampleY:=float64(y)+(float64(sy)+0.5)/samplesPerAxis
			if foreignLayoutPolygonContains(polygon,sampleX,sampleY,orientation){covered++}
		} }
		mask.Pix[mask.PixOffset(x,y)]=uint8((covered*255+sampleCount/2)/sampleCount)
	} }
	return mask,release,nil
}

// applyForeignLayoutClipMask multiplies premultiplied RGBA channels by mask
// coverage in-place, preserving the premultiplied-alpha invariant.
func applyForeignLayoutClipMask(src *image.RGBA, mask *image.Alpha) {
	if src==nil||mask==nil{return}
	for y:=src.Bounds().Min.Y;y<src.Bounds().Max.Y;y++ { for x:=src.Bounds().Min.X;x<src.Bounds().Max.X;x++ {
		coverage:=uint32(0)
		if image.Pt(x,y).In(mask.Bounds()) { coverage=uint32(mask.Pix[mask.PixOffset(x,y)]) }
		offset:=src.PixOffset(x,y)
		for channel:=0;channel<4;channel++ { src.Pix[offset+channel]=uint8(uint32(src.Pix[offset+channel])*coverage/255) }
	} }
}

// compositeForeignLayoutSurface applies a device-space convex clip polygon to
// an owned intermediate surface, then composites it with group opacity.
// The intermediate is intentionally consumed/mutated; its owner retains
// responsibility for releasing its allocation.
func compositeForeignLayoutSurface(dst, layer *image.RGBA, polygon []foreignLayoutPoint, budget *temporarySurfaceBudget, opacity float64) error {
	if dst==nil||layer==nil{return errors.New("nil foreignObject composite surface")}
	if !finiteMatrixValue(opacity)||opacity<0||opacity>1{return errors.New("invalid foreignObject group opacity")}
	if opacity==0{return nil}
	mask,release,err:=rasterizeForeignLayoutClipMask(dst.Bounds(),polygon,budget)
	if err!=nil{return err}
	defer release()
	applyForeignLayoutClipMask(layer,mask)
	compositeSurfaceOver(dst,layer,opacity)
	return nil
}


// foreignLayoutBoxDeviceClip resolves a layout box's accumulated overflow clip
// into device space and intersects it with an inherited device-space clip.
// The inherited polygon is copied/intersected; callers retain ownership.
func foreignLayoutBoxDeviceClip(box *foreignLayoutBox, transform matrix, inherited []foreignLayoutPoint) ([]foreignLayoutPoint,error) {
	if box==nil{return nil,errors.New("nil foreignObject layout box")}
	if !box.effectiveClip{return nil,errors.New("foreignObject layout box has no resolved clip")}
	if !transform.finite(){return nil,fmt.Errorf("%w: invalid foreignObject layout clip transform",ErrUnsupportedTransform)}
	clip:=foreignLayoutClip{x:box.effectiveClipX,y:box.effectiveClipY,width:box.effectiveClipWidth,height:box.effectiveClipHeight}
	if !finiteMatrixValue(clip.x)||!finiteMatrixValue(clip.y)||!finiteMatrixValue(clip.width)||!finiteMatrixValue(clip.height)||clip.width<0||clip.height<0{
		return nil,fmt.Errorf("%w: invalid foreignObject layout clip",ErrUnsupportedTransform)
	}
	if clip.width==0||clip.height==0{return nil,nil}
	transformed,err:=transformForeignLayoutClip(clip,transform)
	if err!=nil{return nil,err}
	result:=append([]foreignLayoutPoint(nil),transformed[:]...)
	if len(inherited)==0{return result,nil}
	result,err=intersectForeignLayoutPolygons(result,inherited)
	if err!=nil{return nil,err}
	return result,nil
}

// paintForeignLayoutBoxBackground paints only the CSS content-plus-padding box.
// The transformed rectangle is antialiased and clipped to the inherited polygon.
// This primitive is intentionally separate from traversal and group opacity.
func paintForeignLayoutBoxBackground(dst *image.RGBA, box *foreignLayoutBox, transform matrix, inherited []foreignLayoutPoint, budget *temporarySurfaceBudget) error {
	if dst == nil || box == nil { return errors.New("nil foreignObject background target") }
	if !transform.finite() { return fmt.Errorf("%w: invalid foreignObject background transform", ErrUnsupportedTransform) }
	if box.width < 0 || box.height < 0 || !finiteMatrixValue(box.x) || !finiteMatrixValue(box.y) || !finiteMatrixValue(box.width) || !finiteMatrixValue(box.height) || box.width > maxForeignObjectLayoutExtent || box.height > maxForeignObjectLayoutExtent {
		return fmt.Errorf("%w: invalid foreignObject background geometry", ErrUnsupportedTransform)
	}
	if box.width == 0 || box.height == 0 { return nil }
	raw, ok := box.style["background-color"]
	if !ok || strings.TrimSpace(raw) == "" { return nil }
	background := parseColor(raw)
	if background == nil { return fmt.Errorf("unsupported foreignObject background-color %q", raw) }
	quad, err := transformForeignLayoutClip(foreignLayoutClip{x:box.x,y:box.y,width:box.width,height:box.height}, transform)
	if err != nil { return err }
	polygon := append([]foreignLayoutPoint(nil), quad[:]...)
	if len(inherited) != 0 {
		polygon, err = intersectForeignLayoutPolygons(polygon, inherited)
		if err != nil { return err }
	}
	mask, release, err := rasterizeForeignLayoutClipMask(dst.Bounds(), polygon, budget)
	if err != nil { return err }
	defer release()
	for y:=mask.Bounds().Min.Y; y<mask.Bounds().Max.Y; y++ {
		for x:=mask.Bounds().Min.X; x<mask.Bounds().Max.X; x++ {
			coverage := mask.Pix[mask.PixOffset(x,y)]
			if coverage != 0 { blendCoverage(dst,x,y,background,float64(coverage)/255) }
		}
	}
	return nil
}

// paintForeignLayoutTextLine resolves explicitly registered font faces and
// composites one laid-out line into the staging surface. Glyph positions are
// expressed relative to the line's CSS baseline; unsupported font/style/color
// declarations fail closed before the staging layer is committed.
func paintForeignLayoutTextLine(dst *image.RGBA, box *foreignLayoutBox, line foreignLayoutLine, transform matrix, clip []foreignLayoutPoint, budget *temporarySurfaceBudget) error {
	if dst == nil || box == nil || budget == nil { return errors.New("invalid foreignObject text paint context") }
	if strings.TrimSpace(line.text)=="" { return nil }
	if budget.fontProvider==nil { return fmt.Errorf("%w: foreignObject font provider is unavailable",ErrUnsupportedElement) }
	if !box.effectiveClip { return errors.New("foreignObject text box has no resolved clip") }
	localClip:=floatBounds{minX:box.effectiveClipX,minY:box.effectiveClipY,maxX:box.effectiveClipX+box.effectiveClipWidth,maxY:box.effectiveClipY+box.effectiveClipHeight,valid:true}
	type resolvedRun struct { run foreignLayoutTextRun; faces []foreignFontFace; paint color.Color }
	resolved:=make([]resolvedRun,0,len(line.runs))
	vertical:=make([]FontMetrics,0,len(line.runs))
	for _,run:=range line.runs {
		familyRaw:=run.style["font-family"]
		if strings.TrimSpace(familyRaw)=="" { return fmt.Errorf("%w: foreignObject text requires explicit font-family",ErrUnsupportedElement) }
		families,err:=parseForeignFontFamilyList(familyRaw);if err!=nil{return err}
		weight,style,err:=normalizeForeignFontDescriptor(run.style["font-weight"],run.style["font-style"]);if err!=nil{return err}
		faces:=make([]foreignFontFace,0,len(families))
		for _,family:=range families {
			face,found,resolveErr:=budget.fontProvider.Resolve(family,weight,style)
			if resolveErr!=nil{return fmt.Errorf("resolve foreignObject font family %q: %w",family,resolveErr)}
			if found { if face==nil{return errors.New("foreignObject font provider returned a nil face")};faces=append(faces,face) }
		}
		if len(faces)==0{return fmt.Errorf("%w: no registered font matches foreignObject family list",ErrUnsupportedElement)}
		metrics,err:=foreignTextRunMetricsAtSize(run.text,faces,run.fontSize)
		if err!=nil{return err}
		paint:=color.Color(color.Black)
		if raw:=strings.TrimSpace(run.style["color"]);raw!="" { paint=parseColor(raw);if paint==nil{return fmt.Errorf("unsupported foreignObject text color %q",raw)} }
		resolved=append(resolved,resolvedRun{run:run,faces:faces,paint:paint})
		vertical=append(vertical,metrics...)
	}
	baseline:=line.y
	if line.height>0 && len(vertical)>0 {
		var err error
		baseline,err=foreignTextLineBaseline(line.top,line.height,vertical)
		if err!=nil{return err}
	}
	cursor:=0.0
	for _,item:=range resolved {
		measurement,err:=measureForeignTextRunAtSize(item.run.text,item.faces,baseline,item.run.fontSize,true)
		if err!=nil{return err}
		for _,placement:=range measurement.placements {
			origin:=line.x+cursor+placement.originX
			translated:=matrix{a:1,d:1,e:origin,f:baseline}
			glyphTransform,err:=multiplyFiniteMatrices(transform,translated);if err!=nil{return err}
			if err:=compositeForeignGlyphMask(dst,placement.glyph,glyphTransform,localClip,item.paint,1);err!=nil{return err}
		}
		cursor+=measurement.advance
		if !finiteMatrixValue(cursor)||cursor>maxForeignObjectLayoutExtent{return ErrDocumentTooComplex}
	}
	return nil
}

// paintForeignLayoutTree paints supported operations in source order into a
// budget-owned staging surface. Unsupported text operations abort before the
// destination is changed, so callers never observe a partially painted tree.
func paintForeignLayoutTree(dst *image.RGBA, root *foreignLayoutBox, transform matrix, budget *temporarySurfaceBudget) error {
	return paintForeignLayoutTreeClipped(dst, root, transform, nil, budget)
}

// paintForeignLayoutTreeClipped adds the outer foreignObject viewport clip to
// the XHTML box/overflow clips. The viewport polygon is already in device
// space, so transforms are applied only to local box geometry and never twice.
func paintForeignLayoutTreeClipped(dst *image.RGBA, root *foreignLayoutBox, transform matrix, viewportClip []foreignLayoutPoint, budget *temporarySurfaceBudget) error {
	return paintForeignLayoutTreeClippedOpacity(dst,root,transform,viewportClip,budget,1)
}

func paintForeignLayoutTreeClippedOpacity(dst *image.RGBA, root *foreignLayoutBox, transform matrix, viewportClip []foreignLayoutPoint, budget *temporarySurfaceBudget, opacity float64) error {
	return paintForeignLayoutTreeClippedOpacityWithNestedSVG(dst, root, transform, viewportClip, budget, opacity, nil)
}

// paintForeignLayoutTreeClippedOpacityWithNestedSVG keeps the XHTML traversal
// renderer-agnostic; only this narrow callback may delegate a retained SVG node.
func paintForeignLayoutTreeClippedOpacityWithNestedSVG(dst *image.RGBA, root *foreignLayoutBox, transform matrix, viewportClip []foreignLayoutPoint, budget *temporarySurfaceBudget, opacity float64, renderNested func(*image.RGBA, *foreignLayoutBox, matrix, []foreignLayoutPoint, *temporarySurfaceBudget) error) error {
	if dst == nil || root == nil { return errors.New("nil foreignObject paint target") }
	if !finiteMatrixValue(opacity)||opacity<0||opacity>1{return errors.New("invalid foreignObject group opacity")}
	if opacity==0{return nil}
	if budget == nil { return ErrTemporaryPixelLimit }
	if len(viewportClip) != 0 {
		if _, err := validateForeignLayoutConvexPolygon(viewportClip); err != nil { return err }
	}
	layer, release, err := allocateForeignLayoutSurface(budget, dst.Bounds())
	if err != nil { return err }
	defer release()
	var paintBox func(*foreignLayoutBox, []foreignLayoutPoint) error
	paintBox = func(box *foreignLayoutBox, inherited []foreignLayoutPoint) error {
		clip, err := foreignLayoutBoxDeviceClip(box, transform, inherited)
		if err != nil { return err }
		if len(clip) == 0 { return nil }
		for _, item := range box.paintItems {
			switch item.kind {
			case foreignPaintBox:
				if item.box != box { return errors.New("foreignObject box paint item ownership mismatch") }
				if err := paintForeignLayoutBoxBackground(layer, box, transform, clip, budget); err != nil { return err }
			case foreignPaintTextLine:
				if strings.TrimSpace(item.line.text) != "" {
					if err:=paintForeignLayoutTextLine(layer,box,item.line,transform,clip,budget);err!=nil{return err}
				}
			case foreignPaintChild:
				if item.box == nil { return errors.New("nil foreignObject child paint item") }
				if err := paintBox(item.box, clip); err != nil { return err }
			case foreignPaintNestedSVG:
				if item.box == nil || item.box.source == nil { return errors.New("nil nested SVG foreignObject paint item") }
				// A zero-area SVG viewport is a complete no-op. Do not enter
				// delegated SVG rendering: descendants cannot contribute pixels,
				// and resource/reference traversal must not affect later siblings.
				if item.box.width == 0 || item.box.height == 0 { continue }
				if renderNested == nil { return fmt.Errorf("%w: nested SVG foreignObject delegated paint integration",ErrUnsupportedElement) }
				if err := renderNested(layer, item.box, transform, clip, budget); err != nil { return err }
			default:
				return fmt.Errorf("%w: unknown foreignObject paint operation %d", ErrUnsupportedElement, item.kind)
			}
		}
		return nil
	}
	if err := paintBox(root, viewportClip); err != nil { return err }
	compositeSurfaceOver(dst, layer, opacity)
	return nil
}

// allocateForeignLayoutSurface returns a budget-owned intermediate surface.
// The caller must invoke release exactly once (the callback is idempotent).
func allocateForeignLayoutSurface(budget *temporarySurfaceBudget,bounds image.Rectangle)(*image.RGBA,func(),error){
	if budget==nil{return nil,nil,ErrTemporaryPixelLimit}
	return budget.allocate(bounds)
}

func layoutForeignObject(root *foreignLayoutNode, width, height float64) (*foreignLayoutBox,error) {
	return layoutForeignObjectWithMetrics(root,width,height,foreignLayoutMetrics{fontSize:16,rootFontSize:16,xHeight:8,lineHeight:19.2,lineHeightScale:1.2,whiteSpace:"normal"})
}

func layoutForeignObjectWithMetrics(root *foreignLayoutNode, width, height float64, inherited foreignLayoutMetrics) (*foreignLayoutBox,error) {
	return layoutForeignObjectWithMetricsAndBudget(root,width,height,inherited,nil)
}

func layoutForeignObjectWithMetricsAndBudget(root *foreignLayoutNode, width, height float64, inherited foreignLayoutMetrics, budget *temporarySurfaceBudget) (*foreignLayoutBox,error) {
	if root==nil || !finiteMatrixValue(width)||!finiteMatrixValue(height)||width<=0||height<=0||width>maxForeignObjectLayoutExtent||height>maxForeignObjectLayoutExtent {
		return nil,errors.New("invalid foreignObject layout viewport")
	}
	if !finiteMatrixValue(inherited.fontSize)||inherited.fontSize<=0||!finiteMatrixValue(inherited.lineHeight)||inherited.lineHeight<=0 {
		return nil,errors.New("invalid inherited foreignObject layout metrics")
	}
	if !finiteMatrixValue(inherited.rootFontSize) || inherited.rootFontSize <= 0 { inherited.rootFontSize = inherited.fontSize }
	inherited.style=cloneForeignTextStyle(inherited.style)
	// Callers may provide inherited font and line-height metrics directly,
	// without a separately computed unitless line-height. In that case the
	// initial line-height is normal/relative and must scale with font-size.
	// An explicit CSS length is kept absolute by foreignNodeMetrics, which
	// sets lineHeightScale to zero after resolving that declaration.
	if inherited.lineHeightScale == 0 && strings.TrimSpace(inherited.style["line-height"]) == "" {
		scale := inherited.lineHeight / inherited.fontSize
		if !finiteMatrixValue(scale) || scale <= 0 || scale > maxForeignObjectLayoutExtent {
			return nil, errors.New("invalid inherited foreignObject line-height scale")
		}
		inherited.lineHeightScale = scale
	}
	lineCount:=0
	paintItemCount:=0
	runCount:=0
	var layout func(*foreignLayoutNode,float64,float64,float64,foreignLayoutMetrics,foreignLayoutClip)(*foreignLayoutBox,error)
	layout=func(node *foreignLayoutNode,x,y,available float64,parent foreignLayoutMetrics,inheritedClip foreignLayoutClip)(*foreignLayoutBox,error){
		if node.kind == foreignLayoutNestedSVG {
			containingHeight := height
			if raw, ok := parent.style["height"]; ok {
				if resolved, valid := parseForeignCSSLengthWithFont(raw, true, parent.fontSize, parent.xHeight, parent.rootFontSize); valid && raw != "auto" {
					containingHeight = resolved
				}
			}
			width, height, err := foreignNestedSVGFixedViewport(node.source, foreignNestedSVGViewportContext{width: available, height: containingHeight, metrics: parent})
			if err != nil { return nil, err }

			// A zero-area replaced SVG viewport has no painted area and must
			// not reserve flow space on its other, non-zero axis. In particular,
			// width="0" height="N" must not push a following sibling down by N.
			flowEndY := y
			if width > 0 && height > 0 {
				flowEndY += height
			}
			if !finiteMatrixValue(x) || !finiteMatrixValue(y) ||
				x < 0 || y < 0 || !finiteMatrixValue(flowEndY) ||
				flowEndY > maxForeignObjectLayoutExtent {
				return nil, ErrDocumentTooComplex
			}
			// Keep the foreign layout box at the inline-flow origin. The SVG
			// renderer resolves the nested root's x/y viewport position itself;
			// applying it here as well would translate the viewport twice.
			box := &foreignLayoutBox{tag:"svg", source:node.source, x:x, y:y, width:width, height:height, flowEndY:flowEndY}
			return box, nil
		}
		metrics,err:=foreignNodeMetrics(node,parent,budget);if err!=nil{return nil,err}
		margin,err:=foreignBoxEdges(node.style,"margin",metrics.fontSize,metrics.xHeight,metrics.rootFontSize);if err!=nil{return nil,err}
		padding,err:=foreignBoxEdges(node.style,"padding",metrics.fontSize,metrics.xHeight,metrics.rootFontSize);if err!=nil{return nil,err}
		contentWidth:=available-margin[1]-margin[3]-padding[1]-padding[3]
		if raw,ok:=node.style["width"];ok {v,valid:=parseForeignCSSLengthWithFont(raw,true,metrics.fontSize,metrics.xHeight,metrics.rootFontSize);if !valid{return nil,fmt.Errorf("unsupported foreignObject width %q",raw)};if raw!="auto" {contentWidth=v}}
		if contentWidth<0||contentWidth>maxForeignObjectLayoutExtent{return nil,ErrDocumentTooComplex}
		box:=&foreignLayoutBox{tag:node.tag,source:node.source,style:node.style,x:x+margin[3],y:y+margin[0],width:contentWidth+padding[1]+padding[3]}
		paintItemCount++
		if paintItemCount>maxForeignObjectPaintItems{return nil,ErrDocumentTooComplex}
		box.paintItems=append(box.paintItems,foreignLayoutPaintItem{kind:foreignPaintBox,box:box})
		cursorY:=box.y+padding[0]
		line:=foreignLayoutLine{x:box.x+padding[3],y:cursorY+metrics.fontSize,top:cursorY,width:0,height:metrics.lineHeight}
		lineAfterExplicitBreak := false
		var previousRune rune
		var previousRuneMetrics foreignLayoutMetrics
		previousRuneValid := false
		previousCharacterValid := false
		flush:=func(force bool) error {
			previousRuneValid = false
			previousCharacterValid = false
			if force || line.text!="" || len(box.lines)==0 {
				align := strings.ToLower(strings.TrimSpace(metrics.style["text-align"]))
				offset := 0.0
				switch align {
				case "", "left":
				case "center":
					offset = (contentWidth-line.width)/2
				case "right":
					offset = contentWidth-line.width
				default:
					return fmt.Errorf("unsupported foreignObject text-align value %q", align)
				}
				if offset < 0 { offset = 0 }
				line.x = box.x + padding[3] + offset
				lineCount++
				if lineCount>maxForeignObjectLayoutLines { return ErrDocumentTooComplex }
				box.lines=append(box.lines,line)
				paintItemCount++
				if paintItemCount>maxForeignObjectPaintItems{return ErrDocumentTooComplex}
				box.paintItems=append(box.paintItems,foreignLayoutPaintItem{kind:foreignPaintTextLine,line:line})
				cursorY+=line.height
			}
			line=foreignLayoutLine{x:box.x+padding[3],y:cursorY+metrics.fontSize,top:cursorY,width:0,height:metrics.lineHeight}
			return nil
		}
		var pendingCollapsedSpace *foreignLayoutMetrics
		var appendTextWithMetrics func(string, foreignLayoutMetrics) error
		appendTextWithMetrics=func(raw string, textMetrics foreignLayoutMetrics)error{
			raw = strings.ReplaceAll(raw, "\r\n", "\n")
			raw = strings.ReplaceAll(raw, "\r", "\n")
			raw = strings.ReplaceAll(raw, "\f", "\n")
			collapsesWhitespace := textMetrics.whiteSpace=="normal"||textMetrics.whiteSpace=="nowrap"||textMetrics.whiteSpace=="pre-line"
				if previousRuneValid {
				compatible, compatibilityErr := foreignLayoutKerningCompatible(previousRuneMetrics, textMetrics)
				if compatibilityErr != nil { return compatibilityErr }
				if !compatible { previousRuneValid = false }
			}
			for _,r:=range raw {
					if collapsesWhitespace && strings.ContainsRune(" \t\r\n\f",r) && !(textMetrics.whiteSpace=="pre-line" && r=='\n') {
						previousRuneValid=false
						if line.text!="" && pendingCollapsedSpace==nil { pending:=textMetrics; pendingCollapsedSpace=&pending }
						continue
					}
					if r=='\n'&&(textMetrics.whiteSpace=="pre"||textMetrics.whiteSpace=="pre-wrap"||textMetrics.whiteSpace=="pre-line") {
						previousRuneValid=false
						previousCharacterValid=false
						pendingCollapsedSpace=nil
						if err:=flush(true);err!=nil{return err}
						lineAfterExplicitBreak=true
						continue
					}
				if pendingCollapsedSpace!=nil {
					spaceMetrics:=*pendingCollapsedSpace
					spaceAdvance,advanceErr:=foreignLayoutGlyphAdvance(' ',spaceMetrics,budget);if advanceErr!=nil{return advanceErr}
					wordSpacing,spacingErr:=foreignLayoutWordSpacing(spaceMetrics,spaceAdvance);if spacingErr!=nil{return spacingErr}
					spaceAdvance+=wordSpacing
					if spaceMetrics.whiteSpace!="nowrap"&&line.width>0&&line.width+spaceAdvance>contentWidth { if err:=flush(false);err!=nil{return err} } else {
						spaceSpacing:=float64(0)
						if previousCharacterValid { spaceSpacing,advanceErr=foreignLayoutLetterSpacing(spaceMetrics);if advanceErr!=nil{return advanceErr} }
						if !finiteMatrixValue(line.width+spaceAdvance+spaceSpacing)||line.width+spaceAdvance+spaceSpacing<0{return errors.New("invalid foreignObject letter-spacing-adjusted space advance")}
						if err:=appendForeignTextRun(&line," ",spaceMetrics,&runCount);err!=nil{return err}
						line.width+=spaceAdvance+spaceSpacing
						previousCharacterValid=true
					}
					pendingCollapsedSpace=nil
				}
				advance:=textMetrics.fontSize*2
				kern:=float64(0)
				letterSpacing:=float64(0)
				if r!='\t' {
					var advanceErr error
					advance,advanceErr=foreignLayoutGlyphAdvance(r,textMetrics,budget)
					if advanceErr!=nil{return advanceErr}
					if r==' ' {
						wordSpacing,spacingErr:=foreignLayoutWordSpacing(textMetrics,advance)
						if spacingErr!=nil{return spacingErr}
						advance+=wordSpacing
					}
					if previousRuneValid {
						kern,advanceErr=foreignLayoutGlyphKerning(previousRune,r,textMetrics,budget)
						if advanceErr!=nil{return advanceErr}
					}
					if previousCharacterValid {
						letterSpacing,advanceErr=foreignLayoutLetterSpacing(textMetrics)
						if advanceErr!=nil{return advanceErr}
					}
				}
				if line.width>0&&line.width+advance+kern+letterSpacing>contentWidth {
					if textMetrics.whiteSpace=="pre-wrap" {
						// pre-wrap preserves spaces and only takes a soft wrap at an
						// existing whitespace opportunity; an unbreakable word may overflow.
						if strings.HasSuffix(line.text," ")||strings.HasSuffix(line.text,"\t") {
							if err:=flush(false);err!=nil{return err}
						}
					} else if textMetrics.whiteSpace!="nowrap"&&textMetrics.whiteSpace!="pre" {
						if collapsesWhitespace && strings.HasSuffix(line.text," ") && len(line.runs)>0 && line.runs[len(line.runs)-1].whiteSpace!="pre-wrap" {
							line.width-=trimForeignLayoutLineSpace(&line)
						}
						if err:=flush(false);err!=nil{return err}
					}
				}
				if line.width==0 { kern=0; letterSpacing=0 }
				if !finiteMatrixValue(line.width+advance+kern+letterSpacing) || line.width+advance+kern+letterSpacing<0 {
					return errors.New("invalid foreignObject spacing-adjusted line advance")
				}
				if err:=appendForeignTextRun(&line,string(r),textMetrics,&runCount);err!=nil{return err}
				line.width+=advance+kern+letterSpacing
				previousRune=r
				previousRuneMetrics=textMetrics
				previousRuneValid=r!='\t'&&r!=' '
				previousCharacterValid=r!='\t'
				lineAfterExplicitBreak=false
			}
			return nil
		}
		var appendInline func(*foreignLayoutNode, foreignLayoutMetrics) error
		appendInline=func(inline *foreignLayoutNode, inherited foreignLayoutMetrics) error {
			inlineMetrics,err:=foreignNodeMetrics(inline,inherited,budget)
			if err!=nil{return err}
			for _,part:=range inline.children {
				switch part.kind {
				case foreignLayoutText:
					if err:=appendTextWithMetrics(part.text,inlineMetrics);err!=nil{return err}
				case foreignLayoutInline:
					if err:=appendInline(part,inlineMetrics);err!=nil{return err}
				case foreignLayoutNone:
					continue
				case foreignLayoutLineBreak:
					breakMetrics, err := foreignNodeMetrics(part, inlineMetrics, budget)
					if err != nil { return err }
					pendingCollapsedSpace = nil
					if breakMetrics.lineHeight > line.height { line.height = breakMetrics.lineHeight }
					if err := flush(true); err != nil { return err }
					lineAfterExplicitBreak = true
				case foreignLayoutNestedSVG:
					return fmt.Errorf("%w: nested SVG foreignObject layout integration",ErrUnsupportedElement)
				case foreignLayoutBlock:
					return fmt.Errorf("%w: block child inside inline foreignObject content",ErrUnsupportedElement)
				}
			}
			return nil
		}
		for _,child:=range node.children {
			switch child.kind {
			case foreignLayoutText:
				if err:=appendTextWithMetrics(child.text,metrics);err!=nil{return nil,err}
			case foreignLayoutInline:
				if err:=appendInline(child,metrics);err!=nil{return nil,err}
			case foreignLayoutBlock:
				pendingCollapsedSpace=nil
				if line.text!="" {if err:=flush(false);err!=nil{return nil,err}}
				childBox,err:=layout(child,box.x+padding[3],cursorY,contentWidth,metrics,inheritedClip);if err!=nil{return nil,err}
				box.children=append(box.children,childBox)
				paintItemCount++
				if paintItemCount>maxForeignObjectPaintItems{return nil,ErrDocumentTooComplex}
				box.paintItems=append(box.paintItems,foreignLayoutPaintItem{kind:foreignPaintChild,box:childBox})
				cursorY=childBox.flowEndY
			case foreignLayoutNone:
				continue
			case foreignLayoutLineBreak:
				breakMetrics, err := foreignNodeMetrics(child, metrics, budget)
				if err != nil { return nil, err }
				pendingCollapsedSpace = nil
				if breakMetrics.lineHeight > line.height { line.height = breakMetrics.lineHeight }
				if err := flush(true); err != nil { return nil, err }
				lineAfterExplicitBreak = true
			case foreignLayoutNestedSVG:
				pendingCollapsedSpace=nil
				if line.text!="" { if err:=flush(false);err!=nil{return nil,err} }
				nestedBox,err:=layout(child,box.x+padding[3],cursorY,contentWidth,metrics,inheritedClip)
				if err!=nil{return nil,err}
				if nestedBox.width>contentWidth { return nil,fmt.Errorf("%w: nested SVG viewport exceeds XHTML containing block",ErrUnsupportedElement) }
				box.children=append(box.children,nestedBox)
				paintItemCount++
				if paintItemCount>maxForeignObjectPaintItems{return nil,ErrDocumentTooComplex}
				box.paintItems=append(box.paintItems,foreignLayoutPaintItem{kind:foreignPaintNestedSVG,box:nestedBox})
				cursorY=nestedBox.flowEndY
				line=foreignLayoutLine{x:box.x+padding[3],y:cursorY+metrics.fontSize,top:cursorY,width:0,height:metrics.lineHeight}
			}
		}
		pendingCollapsedSpace=nil
		if line.text!=""||len(box.lines)==0||lineAfterExplicitBreak {if err:=flush(lineAfterExplicitBreak);err!=nil{return nil,err}}
		contentHeight:=cursorY-(box.y+padding[0])
		if contentHeight<0 {contentHeight=0}
		if raw,ok:=node.style["height"];ok {
			fixedHeight,valid:=parseForeignCSSLengthWithFont(raw,true,metrics.fontSize,metrics.xHeight,metrics.rootFontSize)
			if !valid {return nil,fmt.Errorf("unsupported foreignObject height %q",raw)}
			if raw!="auto" {contentHeight=fixedHeight}
		}
		box.height=contentHeight+padding[0]+padding[2]
		if overflow,ok:=node.style["overflow"];ok {
			switch strings.ToLower(strings.TrimSpace(overflow)) {
			case "visible":
			case "hidden":
				box.clip=true
			default:
				return nil,fmt.Errorf("unsupported foreignObject overflow value %q",overflow)
			}
		}
		if box.clip {
			box.clipX,box.clipY,box.clipWidth,box.clipHeight=box.x,box.y,box.width,box.height
		}
		effectiveClip:=inheritedClip
		if box.clip {
			effectiveClip=intersectForeignLayoutClips(inheritedClip,foreignLayoutClip{x:box.clipX,y:box.clipY,width:box.clipWidth,height:box.clipHeight})
		}
		box.effectiveClip=true
		box.effectiveClipX,box.effectiveClipY=effectiveClip.x,effectiveClip.y
		box.effectiveClipWidth,box.effectiveClipHeight=effectiveClip.width,effectiveClip.height
		box.flowEndY=box.y+box.height+margin[2]
		if box.height>maxForeignObjectLayoutExtent||box.flowEndY>height+maxForeignObjectLayoutExtent {return nil,ErrDocumentTooComplex}
		return box,nil
	}
	outerClip := foreignLayoutClip{x:0,y:0,width:width,height:height}
	rootBox, err := layout(root,0,0,width,inherited,outerClip)
	if err != nil {
		return nil, err
	}
	// Parent overflow clips depend on final box dimensions, which are not
	// known while descendants are being laid out. Resolve effective clips in
	// a second top-down pass after the complete box tree has been measured.
	resolveForeignLayoutBoxEffectiveClips(rootBox, outerClip)
	return rootBox, nil
}

// resolveForeignLayoutBoxEffectiveClips propagates finalized ancestor clips
// after layout. During bottom-up measurement a parent's effective clip is not
// available yet, so passing it to children would propagate an empty rectangle.
func resolveForeignLayoutBoxEffectiveClips(box *foreignLayoutBox, inherited foreignLayoutClip) {
	if box == nil {
		return
	}
	effective := inherited
	if box.clip {
		effective = intersectForeignLayoutClips(inherited, foreignLayoutClip{
			x: box.clipX, y: box.clipY, width: box.clipWidth, height: box.clipHeight,
		})
	}
	box.effectiveClip = true
	box.effectiveClipX, box.effectiveClipY = effective.x, effective.y
	box.effectiveClipWidth, box.effectiveClipHeight = effective.width, effective.height
	for _, child := range box.children {
		resolveForeignLayoutBoxEffectiveClips(child, effective)
	}
}

var foreignAllowedStyleProperties = map[string]bool{
	"background-color":true, "color":true, "display":true,
	"font-family":true, "font-size":true, "font-style":true, "font-weight":true,
	"height":true, "line-height":true, "overflow":true, "margin":true, "margin-bottom":true,
	"margin-left":true, "margin-right":true, "margin-top":true,
	"padding":true, "padding-bottom":true, "padding-left":true,
	"padding-right":true, "padding-top":true, "text-align":true,
	"white-space":true, "width":true,
}

func parseForeignInlineStyle(raw string) (map[string]string, error) {
	if len(raw) > maxForeignObjectStyleBytes {
		return nil, ErrDocumentTooComplex
	}
	result := make(map[string]string)
	if strings.TrimSpace(raw) == "" { return result, nil }
	declarations := strings.Split(raw, ";")
	if len(declarations) > maxForeignObjectStyleDeclarations {
		return nil, ErrDocumentTooComplex
	}
	for _, declaration := range declarations {
		declaration = strings.TrimSpace(declaration)
		if declaration == "" { continue }
		name, value, ok := strings.Cut(declaration, ":")
		if !ok { return nil, fmt.Errorf("invalid foreignObject inline style declaration %q", declaration) }
		name, value = strings.ToLower(strings.TrimSpace(name)), strings.TrimSpace(value)
		if name == "" || value == "" { return nil, fmt.Errorf("invalid foreignObject inline style declaration %q", declaration) }
		if !foreignAllowedStyleProperties[name] { continue }
		if strings.ContainsAny(value, "{}") || strings.Contains(strings.ToLower(value), "url(") || strings.Contains(strings.ToLower(value), "expression(") {
			return nil, fmt.Errorf("unsupported foreignObject inline style value for %q", name)
		}
		result[name] = value
	}
	return result, nil
}

// promoteXHTMLNestedSVGNamespace applies the SVG/HTML integration-point
// rule to an <svg> element encountered in XHTML foreignObject content. XML
// namespace inheritance otherwise leaves unprefixed descendants in XHTML;
// once an SVG integration point is entered, unprefixed descendants belong to
// SVG until an explicitly foreign namespace is encountered. The original
// namespace state is restored after delegated rendering.
func promoteXHTMLNestedSVGNamespace(root *svgNode) func() {
	type namespaceState struct {
		node *svgNode
		name string
		namespaceURI string
		foreignNamespace bool
	}
	changed := make([]namespaceState, 0, 16)
	var visit func(*svgNode)
	visit = func(node *svgNode) {
		if node == nil || node.namespaceURI != xhtmlNamespaceURI {
			return
		}
		changed = append(changed, namespaceState{
			node: node, name: node.name, namespaceURI: node.namespaceURI,
			foreignNamespace: node.foreignNamespace,
		})
		// parseSVG retains expanded names for foreign-namespace elements.
		// Once the XHTML <svg> integration point is delegated to the SVG
		// renderer, restore the local XML name together with its SVG namespace.
		node.name = strings.TrimPrefix(node.name, "{"+node.namespaceURI+"}")
		node.namespaceURI = svgNamespaceURI
		node.foreignNamespace = false
		// foreignObject is an SVG/HTML integration point: its own element
		// belongs to SVG, but its descendants remain XHTML content.
		if strings.EqualFold(node.name, "foreignObject") {
			return
		}
		for _, child := range node.children {
			visit(child)
		}
	}
	visit(root)
	return func() {
		for i := len(changed)-1; i >= 0; i-- {
			state := changed[i]
			state.node.name = state.name
			state.node.namespaceURI = state.namespaceURI
			state.node.foreignNamespace = state.foreignNamespace
		}
	}
}

func buildForeignLayoutTree(root *svgNode) (*foreignLayoutNode, error) {
	if root == nil || root.name != "foreignObject" || root.namespaceURI != svgNamespaceURI {
		return nil, errors.New("foreignObject layout requires an SVG foreignObject root")
	}
	count := 0
	var build func(*svgNode, int) (*foreignLayoutNode, error)
	build = func(node *svgNode, depth int) (*foreignLayoutNode, error) {
		count++
		if count > maxForeignObjectLayoutNodes || depth > maxForeignObjectLayoutDepth {
			return nil, ErrDocumentTooComplex
		}
		localName := strings.TrimPrefix(node.name, "{"+node.namespaceURI+"}")
		if node.namespaceURI == svgNamespaceURI || node.namespaceURI == xhtmlNamespaceURI && strings.EqualFold(localName, "svg") {
			if !strings.EqualFold(localName, "svg") { return nil, fmt.Errorf("%w: SVG %s inside foreignObject", ErrUnsupportedElement, localName) }
			return &foreignLayoutNode{kind:foreignLayoutNestedSVG, source:node, tag:"svg"}, nil
		}
		if node.namespaceURI != xhtmlNamespaceURI {
			return nil, fmt.Errorf("%w: foreignObject namespace %q", ErrUnsupportedElement, node.namespaceURI)
		}
		if node.name == "" { return nil, errors.New("empty XHTML element name") }
		tag := strings.ToLower(localName)
		if foreignUnsupportedElements[tag] {
			return nil, fmt.Errorf("%w: XHTML element %s inside foreignObject", ErrUnsupportedElement, tag)
		}
		style, err := parseForeignInlineStyle(node.attrs["style"])
		if err != nil { return nil, err }
		kind := foreignLayoutInline
		if foreignBlockElements[tag] { kind = foreignLayoutBlock }
		if raw, ok := style["display"]; ok {
			switch strings.ToLower(strings.TrimSpace(raw)) {
			case "none":
				return &foreignLayoutNode{kind:foreignLayoutNone, source:node, tag:tag, style:style}, nil
			case "block":
				kind = foreignLayoutBlock
			case "inline":
				kind = foreignLayoutInline
			default:
				return nil, fmt.Errorf("unsupported foreignObject display value %q", raw)
			}
		}
		// XHTML <br> generates a forced line break, not an empty inline box.
		// It is handled by the inline formatter so nested inline wrappers retain
		// source order and the same bounded line/run accounting as text.
		if tag == "br" {
			if kind != foreignLayoutInline {
				return nil, fmt.Errorf("%w: XHTML br with non-inline display", ErrUnsupportedElement)
			}
			for _, part := range node.content {
				if part.child != nil || strings.TrimSpace(part.text) != "" {
					return nil, fmt.Errorf("%w: XHTML br must be empty", ErrUnsupportedElement)
				}
			}
			return &foreignLayoutNode{kind:foreignLayoutLineBreak, source:node, tag:tag, style:style}, nil
		}
		out := &foreignLayoutNode{kind:kind, source:node, tag:tag, style:style}
		for _, part := range node.content {
			if part.child != nil {
				child, err := build(part.child, depth+1)
				if err != nil { return nil, err }
				out.children = append(out.children, child)
			} else if part.text != "" {
				count++
				if count > maxForeignObjectLayoutNodes { return nil, ErrDocumentTooComplex }
				out.children = append(out.children, &foreignLayoutNode{kind:foreignLayoutText, text:part.text})
			}
		}
		return out, nil
	}
	if len(root.content) == 0 { return &foreignLayoutNode{kind:foreignLayoutBlock,tag:"foreign-root"}, nil }
	container := &foreignLayoutNode{kind:foreignLayoutBlock,tag:"foreign-root"}
	for _, part := range root.content {
		if part.child == nil {
			if strings.TrimSpace(part.text) != "" { return nil, errors.New("non-whitespace text directly under foreignObject") }
			continue
		}
		child, err := build(part.child, 1)
		if err != nil { return nil, err }
		container.children = append(container.children, child)
	}
	return container, nil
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
	// Context paint Pattern percentages are resolved against the viewport of
	// the referencing graphics element, not a nested Marker viewport.
	contextPaintViewportWidth float64
	contextPaintViewportHeight float64
	contextPaintViewportOriginX float64
	contextPaintViewportOriginY float64
	contextPaintViewportSet bool
	fillPaintContext bool
	fillPaintBounds floatBounds
	fillPaintTransform matrix
	fillPaintUserTransform matrix
	// paintUserTransform preserves the referencing user-space CTM while Pattern
	// content is rasterized in a separate tile coordinate system.
	paintUserTransform matrix
	paintUserTransformSet bool
	// paintUserBoundsTransform maps child geometry bounds from Pattern tile
	// coordinates into the user-space frame used by nested userSpaceOnUse
	// paint servers. Geometry itself may be rasterized in normalized
	// objectBoundingBox coordinates, which are not that paint server's frame.
	paintUserBoundsTransform matrix
	paintUserBoundsTransformSet bool
	// paintUserSampleTransform maps off-screen Pattern tile pixels back into
	// the referencing document's device space. User-space and contextual paints
	// consume device-space sample points together with their own user-to-device
	// CTM; geometry rasterization itself remains in tile pixel coordinates.
	paintUserSampleTransform matrix
	paintUserSampleTransformSet bool
	strokePaintContext bool
	strokePaintBounds floatBounds
	strokePaintTransform matrix
	strokePaintUserTransform matrix
	currentColor color.Color
	visibility string
	colorInterpolationFilters string
	maskType string
	stroke color.Color
	strokeWidth float64
	// viewportDiagonal is the normalized diagonal of the active SVG user-space viewport.
	viewportDiagonal float64
	rootFontSize float64
	opacity float64
	fillOpacity float64
	strokeOpacity float64
	fillRule string
	clipRule string
	clipGeometry bool
	clip string // non-inherited SVG 1.1 legacy clip property
	lineCap string
	lineJoin string
	miterLimit float64
	dashArray []float64
	dashArrayRaw string
	// dashArrayPathLengthScale marks entries expressed as numbers/lengths.
	// Percentage-based entries are viewport-relative and are not calibrated
	// by the pathLength attribute.
	dashArrayPathLengthScale []bool
	dashArrayPathLengthUnscaled []float64
	dashOffset float64
	dashOffsetRaw string
	dashOffsetPathLengthScale bool
	dashOffsetPathLengthUnscaled float64
	nonScalingStroke bool
	markerStart string
	markerMid string
	markerEnd string
	fontSize float64
	fontFamily string
	fontWeight string
	fontStyle string
	xHeight float64
	// customPropertyFallback carries inherited use-host scopes into referenced
	// instance trees; entries are ordered nearest host first.
	customPropertyFallback []cssCustomPropertyScope
}

type matrix struct { a,b,c,d,e,f float64 }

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
// foreignObjectDeviceFontMetrics describes the device-space image of a
// CSS-pixel em square under the complete SVG affine transform. The two axis
// lengths are retained separately and the singular values bound every
// orientation; callers must not collapse non-uniform transforms to one
// guessed glyph scale.
type foreignObjectDeviceFontMetrics struct {
	xAxis, yAxis float64
	minScale, maxScale float64
}

func resolveForeignObjectDeviceFontMetrics(transform matrix, cssFontSize float64) (foreignObjectDeviceFontMetrics, error) {
	if !transform.finite() || !finiteMatrixValue(cssFontSize) || cssFontSize <= 0 {
		return foreignObjectDeviceFontMetrics{}, fmt.Errorf("%w: invalid foreignObject font transform or size", ErrUnsupportedTransform)
	}
	maxScale := matrixMaxScale(transform)
	// The smallest singular value is computed from |det(A)| / sigmaMax.
	// Normalize first to avoid overflowing the determinant for large matrices.
	scale := math.Max(math.Max(math.Abs(transform.a), math.Abs(transform.b)), math.Max(math.Abs(transform.c), math.Abs(transform.d)))
	if !finiteMatrixValue(maxScale) || !finiteMatrixValue(scale) || scale == 0 {
		return foreignObjectDeviceFontMetrics{}, fmt.Errorf("%w: singular foreignObject font transform", ErrUnsupportedTransform)
	}
	a,b,c,d := transform.a/scale,transform.b/scale,transform.c/scale,transform.d/scale
	determinant := math.Abs(math.FMA(a,d,-b*c))
	if !finiteMatrixValue(determinant) || determinant == 0 {
		return foreignObjectDeviceFontMetrics{}, fmt.Errorf("%w: singular foreignObject font transform", ErrUnsupportedTransform)
	}
	minScale := (determinant / (maxScale/scale)) * scale
	result := foreignObjectDeviceFontMetrics{
		xAxis: math.Hypot(transform.a,transform.b)*cssFontSize,
		yAxis: math.Hypot(transform.c,transform.d)*cssFontSize,
		minScale: minScale*cssFontSize,
		maxScale: maxScale*cssFontSize,
	}
	if !finiteMatrixValue(result.xAxis) || !finiteMatrixValue(result.yAxis) ||
		!finiteMatrixValue(result.minScale) || !finiteMatrixValue(result.maxScale) ||
		result.minScale <= 0 || result.maxScale < result.minScale {
		return foreignObjectDeviceFontMetrics{}, fmt.Errorf("%w: foreignObject font metric overflow", ErrUnsupportedTransform)
	}
	return result,nil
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
	if !m.finite() {
		return affineInverse{}, false
	}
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

 
// inverseAffineMatrix materializes the affine inverse for composition with
// other transforms. Point sampling should continue to use affineInverse.point
// to avoid unnecessary loss of precision.
func inverseAffineMatrix(m matrix) (matrix, bool) {
	inv, ok := newAffineInverse(m)
	if !ok { return matrix{}, false }
	a := (inv.d / inv.det) * inv.invScaleX
	c := (-inv.c / inv.det) * inv.invScaleX
	b := (-inv.b / inv.det) * inv.invScaleY
	d := (inv.a / inv.det) * inv.invScaleY
	result := matrix{a:a, b:b, c:c, d:d}
	result.e = -(result.a*m.e + result.c*m.f)
	result.f = -(result.b*m.e + result.d*m.f)
	return result, result.finite()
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


type utf16XMLReader struct {
	r io.Reader
	order binary.ByteOrder
	pending []byte
}

func (r *utf16XMLReader) readUnit() (uint16, error) {
	var b [2]byte
	n, err := io.ReadFull(r.r, b[:])
	if err != nil {
		if err == io.EOF && n == 0 { return 0, io.EOF }
		if err == io.ErrUnexpectedEOF || err == io.EOF { return 0, errors.New("invalid UTF-16 XML byte length") }
		return 0, err
	}
	return r.order.Uint16(b[:]), nil
}

func (r *utf16XMLReader) Read(p []byte) (int, error) {
	if len(p) == 0 { return 0, nil }
	written := 0
	for written < len(p) {
		if len(r.pending) == 0 {
			u, err := r.readUnit()
			if err != nil {
				if written > 0 { return written, nil }
				return 0, err
			}
			var runeValue rune
			switch {
			case u >= 0xD800 && u <= 0xDBFF:
				v, err := r.readUnit()
				if err != nil { return written, errors.New("unpaired UTF-16 high surrogate in XML") }
				if v < 0xDC00 || v > 0xDFFF { return written, errors.New("invalid UTF-16 surrogate pair in XML") }
				runeValue = 0x10000 + (rune(u-0xD800) << 10) + rune(v-0xDC00)
			case u >= 0xDC00 && u <= 0xDFFF:
				return written, errors.New("unpaired UTF-16 low surrogate in XML")
			default:
				runeValue = rune(u)
			}
			r.pending = utf8.AppendRune(r.pending[:0], runeValue)
		}
		n := copy(p[written:], r.pending)
		written += n
		r.pending = r.pending[n:]
	}
	return written, nil
}

var xmlDeclaredEncodingPattern = regexp.MustCompile(`(?i)(?:^|[ \t\r\n])encoding[ \t\r\n]*=[ \t\r\n]*["']([^"']+)["']`)

func validateXMLInputEncoding(declaration []byte, detected string) error {
	match := xmlDeclaredEncodingPattern.FindSubmatch(declaration)
	if len(match) == 0 { return nil }
	declared := strings.ToUpper(string(match[1]))
	if detected == "UTF-16" {
		if declared != "UTF-16" { return fmt.Errorf("XML encoding %q does not match UTF-16 byte-order mark", declared) }
		return nil
	}
	if declared != "UTF-8" { return fmt.Errorf("XML encoding %q is unsupported without a matching decoder", declared) }
	return nil
}

// xmlNumericReferenceReader validates XML character references before encoding/xml
// converts them to runes. The standard decoder replaces surrogate references
// with U+FFFD, which would otherwise hide malformed XML from token validation.
type xmlNumericReferenceReader struct {
	reader *bufio.Reader
	pending []byte
	err error

	// Track the small part of XML lexical context that determines whether
	// character references are recognized. References are not expanded in
	// comments, CDATA sections, or processing instructions.
	mode uint8
	quote byte
	probe string
	terminator []byte
}

const (
	xmlReferenceText uint8 = iota
	xmlReferenceMarkupStart
	xmlReferenceTag
	xmlReferenceComment
	xmlReferenceCDATA
	xmlReferencePI
)

func (r *xmlNumericReferenceReader) recognizesReferences() bool {
	switch r.mode {
	case xmlReferenceText:
		return true
	case xmlReferenceTag:
		return r.quote != 0
	default:
		return false
	}
}

func (r *xmlNumericReferenceReader) advanceLexicalState(b byte) {
	switch r.mode {
	case xmlReferenceText:
		if b == '<' {
			r.mode = xmlReferenceMarkupStart
			r.probe = ""
		}
	case xmlReferenceMarkupStart:
		r.probe += string(b)
		if r.probe == "!--" {
			r.mode = xmlReferenceComment
			r.terminator = r.terminator[:0]
			r.probe = ""
			return
		}
		if r.probe == "![CDATA[" {
			r.mode = xmlReferenceCDATA
			r.terminator = r.terminator[:0]
			r.probe = ""
			return
		}
		if r.probe == "?" {
			r.mode = xmlReferencePI
			r.terminator = r.terminator[:0]
			r.probe = ""
			return
		}
		if strings.HasPrefix("!--", r.probe) || strings.HasPrefix("![CDATA[", r.probe) {
			return
		}
		r.mode = xmlReferenceTag
		r.probe = ""
		r.advanceTagState(b)
	case xmlReferenceTag:
		r.advanceTagState(b)
	case xmlReferenceComment:
		r.advanceTerminator(b, "-->", xmlReferenceText)
	case xmlReferenceCDATA:
		r.advanceTerminator(b, "]]>", xmlReferenceText)
	case xmlReferencePI:
		r.advanceTerminator(b, "?>", xmlReferenceText)
	}
}

func (r *xmlNumericReferenceReader) advanceTagState(b byte) {
	if r.quote != 0 {
		if b == r.quote {
			r.quote = 0
		}
		return
	}
	switch b {
	case '\'', '"':
		r.quote = b
	case '>':
		r.mode = xmlReferenceText
	}
}

func (r *xmlNumericReferenceReader) advanceTerminator(b byte, end string, next uint8) {
	r.terminator = append(r.terminator, b)
	if len(r.terminator) > len(end) {
		r.terminator = r.terminator[len(r.terminator)-len(end):]
	}
	if len(r.terminator) != len(end) {
		return
	}
	for i := range end {
		if r.terminator[i] != end[i] {
			return
		}
	}
	r.mode = next
	r.terminator = r.terminator[:0]
}

func (r *xmlNumericReferenceReader) readReference() error {
	first, err := r.reader.ReadByte()
	if err != nil {
		if err == io.EOF { r.pending = append(r.pending, '&'); return nil }
		return err
	}
	if first != '#' {
		r.pending = append(r.pending, '&', first)
		return nil
	}
	base := uint64(10)
	prefix := "&#"
	b, err := r.reader.ReadByte()
	if err != nil { return fmt.Errorf("unterminated XML numeric character reference") }
	if b == 'x' {
		base, prefix = 16, "&#x"
		b, err = r.reader.ReadByte()
		if err != nil { return fmt.Errorf("unterminated XML numeric character reference") }
	}
	var value uint64
	digits := 0
	for {
		if b == ';' {
			if digits == 0 { return fmt.Errorf("empty XML numeric character reference") }
			break
		}
		var digit uint64
		switch {
		case b >= '0' && b <= '9': digit = uint64(b-'0')
		case base == 16 && b >= 'a' && b <= 'f': digit = uint64(b-'a'+10)
		case base == 16 && b >= 'A' && b <= 'F': digit = uint64(b-'A'+10)
		default: return fmt.Errorf("malformed XML numeric character reference")
		}
		if digit >= base || value > (0x10FFFF-digit)/base {
			return fmt.Errorf("XML numeric character reference is out of range")
		}
		value = value*base + digit
		digits++
		b, err = r.reader.ReadByte()
		if err != nil { return fmt.Errorf("unterminated XML numeric character reference") }
	}
	if value > 0x10FFFF || value >= 0xD800 && value <= 0xDFFF || !isValidXML10String(string(rune(value))) {
		return fmt.Errorf("invalid XML character reference")
	}
	r.pending = append(r.pending, prefix...)
	r.pending = append(r.pending, strconv.FormatUint(value, int(base))...)
	r.pending = append(r.pending, ';')
	return nil
}

func (r *xmlNumericReferenceReader) Read(p []byte) (int, error) {
	if len(p) == 0 { return 0, nil }
	for len(r.pending) < len(p) && r.err == nil {
		b, err := r.reader.ReadByte()
		if err != nil { r.err = err; break }
		if b == '&' && r.recognizesReferences() {
			if err := r.readReference(); err != nil { r.err = err }
			continue
		}
		r.advanceLexicalState(b)
		r.pending = append(r.pending, b)
	}
	n := copy(p, r.pending)
	r.pending = r.pending[n:]
	if n > 0 { return n, nil }
	return 0, r.err
}

func parseSVG(r io.Reader) (*svgNode,error) {
	input := bufio.NewReader(r)
	inputEncoding := "UTF-8"
	var utf16Order binary.ByteOrder
	if prefix, _ := input.Peek(4); len(prefix) >= 2 {
		switch {
		case len(prefix) >= 2 && prefix[0] == 0xFE && prefix[1] == 0xFF:
			_, _ = input.Discard(2)
			inputEncoding, utf16Order = "UTF-16", binary.BigEndian
		case len(prefix) >= 2 && prefix[0] == 0xFF && prefix[1] == 0xFE:
			_, _ = input.Discard(2)
			inputEncoding, utf16Order = "UTF-16", binary.LittleEndian
		case len(prefix) >= 4 && prefix[0] == 0x00 && prefix[1] == 0x3C && prefix[2] == 0x00 && (prefix[3] == 0x3F || prefix[3] == 's'):
			// Appendix F: XML declaration (<?) or an un-declared SVG root (<s)
			// both identify the UTF-16 big-endian byte signature.
			inputEncoding, utf16Order = "UTF-16", binary.BigEndian
		case len(prefix) >= 4 && prefix[0] == 0x3C && prefix[1] == 0x00 && (prefix[2] == 0x3F || prefix[2] == 's') && prefix[3] == 0x00:
			inputEncoding, utf16Order = "UTF-16", binary.LittleEndian
		}
	}
	if utf16Order != nil {
		input = bufio.NewReader(&utf16XMLReader{r: input, order: utf16Order})
	}
	if inputEncoding == "UTF-8" {
		if prefix, _ := input.Peek(3); len(prefix) == 3 && prefix[0] == 0xEF && prefix[1] == 0xBB && prefix[2] == 0xBF {
			_, _ = input.Discard(3)
		}
	}
	input = bufio.NewReader(&xmlNumericReferenceReader{reader: input})
	dec:=xml.NewDecoder(input)
	// The UTF-16 stream has already been decoded to UTF-8 above. encoding/xml
	// still consults CharsetReader for a UTF-16 declaration, so pass through
	// only that already-decoded stream and reject every unsupported charset.
	dec.CharsetReader = func(charset string, decoded io.Reader) (io.Reader, error) {
		if inputEncoding == "UTF-16" && strings.EqualFold(charset, "UTF-16") {
			return decoded, nil
		}
		return nil, fmt.Errorf("unsupported XML encoding %q", charset)
	}
	var root *svgNode
	stack:=make([]*svgNode,0,16)
	elementNames := make([]xml.Name, 0, 16)
	namespaceScopes := make([]map[string]string, 0, 16)
	rootUsesSVGNamespace := false
	elementCount:=0
	foreignObjectTextBytes := 0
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
			if err := validateXMLInputEncoding(instruction.Inst, inputEncoding); err != nil {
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
			// Legacy SVG files commonly omit the default namespace declaration.
			// Model that compatibility as an implicit SVG default namespace on
			// the root, so an explicit xmlns="" on a descendant still resets
			// the namespace exactly as XML Namespaces requires.
			if root == nil && rawElementName.Space == "" && rawElementName.Local == "svg" {
				if _, explicitlyDeclared := namespaceScope[""]; !explicitlyDeclared {
					namespaceScope[""] = svgNamespaceURI
				}
			}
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
				rootUsesSVGNamespace = t.Name.Space == svgNamespaceURI
			}
			foreignNoNamespace := t.Name.Space == "" && root != nil && rootUsesSVGNamespace
			effectiveNamespaceURI := t.Name.Space
			if t.Name.Space != "" && t.Name.Space != svgNamespaceURI {
				// Foreign-namespace elements retain their expanded identity so
				// they cannot alias supported SVG element names.
				name = "{" + t.Name.Space + "}" + t.Name.Local
			}
			n:=&svgNode{name:name,namespaceURI:effectiveNamespaceURI,foreignNamespace:foreignNoNamespace,attrs:make(map[string]string,len(t.Attr))}
			if name == "foreignObject" && effectiveNamespaceURI == svgNamespaceURI {
				n.preserveMixedContent = true
			} else if len(stack) > 0 {
				n.preserveMixedContent = stack[len(stack)-1].preserveMixedContent
			}
			// Mixed-content preservation is a fragment property, not merely a
			// one-step parent flag. Re-establish it from the open-element stack
			// for every descendant of foreignObject so namespace transitions and
			// nested SVG integration points cannot silently drop text/element
			// ordering from the XHTML layout source.
			if !n.preserveMixedContent {
				for i := len(stack)-1; i >= 0; i-- {
					ancestor := stack[i]
					if ancestor.namespaceURI == svgNamespaceURI && ancestor.name == "foreignObject" {
						n.preserveMixedContent = true
						break
					}
				}
			}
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
				if a.Name.Space == "http://www.w3.org/XML/1998/namespace" && a.Name.Local == "lang" {
					// Retain the expanded XML name for namespace-aware attribute
					// selectors and a canonical alias for language inheritance.
					n.attrs["xml:lang"] = a.Value
				}
			}
			normalizeSVGFilterIdentifierAttributes(n)
			if len(stack)>0 {
				p:=stack[len(stack)-1]
				n.parent=p
				p.children=append(p.children,n)
				if p.preserveMixedContent {
					p.content = append(p.content, svgContentPart{child:n})
				}
			} else if root==nil { root=n } else { return nil,errors.New("multiple root elements") }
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
				expected := elementNames[len(elementNames)-1]
				return nil, fmt.Errorf("mismatched closing element %q (namespace %q), want %q (namespace %q)", t.Name.Local, t.Name.Space, expected.Local, expected.Space)
			}
			stack=stack[:len(stack)-1]
			elementNames=elementNames[:len(elementNames)-1]
			namespaceScopes = namespaceScopes[:len(namespaceScopes)-1]
		case xml.CharData:
			if !isValidXML10String(string(t)) {
				return nil, errors.New("invalid XML character in character data")
			}
			if len(stack) > 0 {
				stack[len(stack)-1].hasText = stack[len(stack)-1].hasText || len(t) > 0
			}
			if len(stack) > 0 && stack[len(stack)-1].name == "style" {
				stack[len(stack)-1].text += string(t)
				if len(stack[len(stack)-1].text) > 1<<20 { return nil, ErrDocumentTooComplex }
			}
			if len(stack) > 0 && stack[len(stack)-1].preserveMixedContent {
				current := stack[len(stack)-1]
				// Whitespace surrounding the foreignObject fragment's root
				// elements is XML formatting, not fragment content. Keep all
				// character data inside XHTML descendants, where its position
				// relative to inline elements is significant.
				if current.name != "foreignObject" || !isXMLWhitespace(t) {
					foreignObjectTextBytes += len(t)
					if foreignObjectTextBytes > maxForeignObjectTextBytes {
						return nil, ErrDocumentTooComplex
					}
					current.content = append(current.content, svgContentPart{text: string(t)})
				}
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
	// Parse author stylesheets once per immutable document. CSS property
	// lookups are frequent during deep <use> expansion; collecting rules on
	// every property lookup repeatedly traverses the entire XML tree.
	root.cssRulesCache = collectCSSRules(root)
	root.cssRulesCacheReady = true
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
		v *= 96.0 / 72.0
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
 // Do not collapse chromatic colors at the OKLab lightness endpoints.
 // Their non-zero a/b components still carry hue/chroma and must pass through
 // the same chroma-reduction procedure as other out-of-gamut colors.

 const jnd=0.02
 const epsilon=0.0001
 clippedLinear:=clipLinearSRGB(linear)
 // Preserve exact sRGB primary endpoints. Matrix round-off and the local-MINDE
 // search can otherwise leave small secondary-channel residues for wide-gamut
 // primaries such as Display-P3 and Rec.2020 red.
 primary:=-1
 for i:=0;i<3;i++ { if clippedLinear[i]>=1-1e-12 { a,b:=(i+1)%3,(i+2)%3; if clippedLinear[a]<=1e-12&&clippedLinear[b]<=1e-12 { primary=i;break } } }
 if primary>=0 { return encodeLinearSRGB(clippedLinear) }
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
		// CSS Color 4 clamps negative LCH/OKLCH chroma to zero; it is not an invalid component.
		if chroma < 0 { chroma = 0 }
		hue := 0.0
		if !strings.EqualFold(fields[2], "none") {
			hue, valid = parseHue(fields[2])
			if !valid { return result, false }
		}
		radians := hue * 2 * math.Pi
		a, b = chroma*math.Cos(radians), chroma*math.Sin(radians)
	}
	// Keep chromatic components at the lightness endpoints. Neutral endpoint
	// colors naturally convert to black/white, while non-zero chroma must still
	// participate in gamut mapping instead of being discarded by lightness.
	var rgb [3]float64
	if name == "lab" || name == "lch" {
		rgb = cssLabToSRGB(L, a, b)
	} else {
		rgb = cssOKLabToSRGB(L, a, b)
	}
	// At the exact lightness endpoints, constant-lightness gamut mapping can
	// reduce every non-zero chroma to the neutral endpoint. Preserve the
	// representable channel differences by clipping directly instead; neutral
	// endpoint colors still resolve to exact black or white.
	if L == 0 || L == lightnessScale {
		rgb = [3]float64{clampUnit(rgb[0]), clampUnit(rgb[1]), clampUnit(rgb[2])}
	} else {
		rgb = mapSRGBGamutOKLCH(rgb)
	}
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
	hasMissingComponent := false
	for i, component := range fields[1:] {
		if strings.EqualFold(component, "none") {
			hasMissingComponent = true
		}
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
	if alpha == 0 {
		return [4]float64{}, true
	}
	// sRGB inputs are clipped channel-by-channel; perceptual gamut mapping
	// must not change values such as color(srgb 2 -1 0.5).
	if !hasMissingComponent && space != "srgb" && space != "srgb-linear" {
		channels = mapSRGBGamutOKLCH(channels)
	}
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
   hasMissingComponent:=false
   for j,raw:=range fields[1:] {
    if strings.EqualFold(raw,"none") { hasMissingComponent=true }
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
   if alpha==0 { return color.NRGBA{} }
   if !hasMissingComponent && space!="srgb" && space!="srgb-linear" { channels=mapSRGBGamutOKLCH(channels) }
   return color.NRGBA{R:uint8(clampUnit(channels[0])*255+0.5),G:uint8(clampUnit(channels[1])*255+0.5),B:uint8(clampUnit(channels[2])*255+0.5),A:uint8(clampUnit(alpha)*255+0.5)}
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
//
// CSS Color 4's current rec2020 definition uses the BT.1886 display
// transfer function (gamma 2.40). The earlier BT.2020 camera OETF with its
// 4.5-linear toe and 0.45 exponent is not the display-referred transfer
// function used by the CSS color() space.
func decodeRec2020(value float64) float64 {
 return math.Copysign(math.Pow(math.Abs(value), 2.4), value)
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
func parseHue(s string)(float64,bool) { if strings.EqualFold(s,"none") { return 0,true }; unit:="deg";if strings.HasSuffix(s,"turn"){unit="turn";s=strings.TrimSuffix(s,"turn")}else if strings.HasSuffix(s,"grad"){unit="grad";s=strings.TrimSuffix(s,"grad")}else if strings.HasSuffix(s,"rad"){unit="rad";s=strings.TrimSuffix(s,"rad")}else{s=strings.TrimSuffix(s,"deg")};v,e:=strconv.ParseFloat(s,64);if e!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,false};switch unit{case "turn":v*=360;case "rad":v*=180/math.Pi;case "grad":v*=0.9};v=math.Mod(v,360);if v<0{v+=360};return v/360,true }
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
// Comments are removed without inserting whitespace, so adjacent source tokens
// may become one token after comment removal, as required by CSS Syntax.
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
			commentStart := i
			i += 2
			for i < len(raw) && !(raw[i-1] == '*' && raw[i] == '/') {
				i++
			}
			// Comments normally concatenate adjacent CSS name characters. In a
			// namespace prelude, however, comments between the at-keyword,
			// optional prefix, and URI token delimit grammar tokens. Preserve
			// only those token boundaries; comments inside ordinary identifiers
			// (for example theme/*c*/dark) still collapse to one identifier.
			prefix := out.String()
			boundary := strings.LastIndexAny(prefix, ";{}")
			segment := strings.TrimSpace(prefix[boundary+1:])
			if cssHasAtKeyword(segment, "@namespace") {
				next := i + 1
				for next < len(raw) && (raw[next] == ' ' || raw[next] == '\t' || raw[next] == '\r' || raw[next] == '\n' || raw[next] == '\f') { next++ }
				lastToken := segment[len("@namespace"):]
				if strings.TrimSpace(lastToken) == "" || next < len(raw) && (raw[next] == '\'' || raw[next] == '"' || strings.HasPrefix(strings.ToLower(raw[next:]), "url(")) {
					if out.Len() > 0 {
						current := out.String()
						if current[len(current)-1] != ' ' && current[len(current)-1] != '\t' && current[len(current)-1] != '\r' && current[len(current)-1] != '\n' && current[len(current)-1] != '\f' { out.WriteByte(' ') }
					}
				}
			}
			_ = commentStart
			continue
		}
		out.WriteByte(ch)
	}
	return out.String()
}
// splitCSSDeclarations separates declarations only at top-level semicolons.
func splitCSSDeclarations(raw string) []string {
	budget := maxCSSHasTraversalNodes
	declarations, ok := splitCSSDeclarationsWithinBudget(raw, &budget)
	if !ok { return nil }
	return declarations
}

// splitCSSDeclarationsWithinBudget charges the declaration block once before
// tokenization, preventing repeated declaration scans from escaping a caller's
// cumulative stylesheet budget.
func splitCSSDeclarationsWithinBudget(raw string, budget *int) ([]string, bool) {
	if budget == nil || len(raw) > *budget { if budget != nil { *budget = 0 }; return nil, false }
	*budget -= len(raw)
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
		case '(', '[', '{':
			if overflowDepth > 0 {
				overflowDepth++
			} else if len(stack) >= maxCSSNestingDepth {
				overflowDepth = 1
				invalid = true
			} else {
				stack = append(stack, ch)
			}
		case ')', ']', '}':
			if overflowDepth > 0 {
				overflowDepth--
			} else if len(stack) > 0 {
				open := stack[len(stack)-1]
				if (open == '(' && ch == ')') || (open == '[' && ch == ']') || (open == '{' && ch == '}') {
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
		return append(declarations, ""), true
	}
	return append(declarations, raw[start:]), true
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
		case '(', '[', '{':
			if len(stack) >= maxCSSNestingDepth {
				return "", "", false
			}
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) == 0 {
				return "", "", false
			}
			open := stack[len(stack)-1]
			if !((open == '(' && ch == ')') || (open == '[' && ch == ']') || (open == '{' && ch == '}')) {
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
	value := cssTrimWhitespace(raw)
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
		case '(', '[', '{':
			if len(stack) >= maxCSSNestingDepth { return value, false }
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) == 0 { return value, false }
			open := stack[len(stack)-1]
			if !((open == '(' && ch == ')') || (open == '[' && ch == ']') || (open == '{' && ch == '}')) { return value, false }
			stack = stack[:len(stack)-1]
		}
	}
	if quote != 0 || escaped || len(stack) != 0 { return value, false }
	return cssTrimWhitespace(value[:bang]), true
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
	raw = strings.Trim(raw, " \t\n\r\f")
	if raw == "" || !cssIdentifierStartsValid(raw) { return "", false }
	var out strings.Builder
	first := true
	for i := 0; i < len(raw); {
		ch := raw[i]
		if ch == '\\' {
			i++
			if i >= len(raw) || raw[i] == '\n' || raw[i] == '\r' || raw[i] == '\f' {
				return "", false
			}
			// Keep the property-name decoder strict about textual newline
			// escape spellings: these are rejected rather than normalized
			// into ordinary identifier letters.
			if raw[i] == 'n' || raw[i] == 'r' {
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
			// CSS identifiers admit name code points unescaped; punctuation
			// must use a valid escape and is decoded by the branch above.
			if !isCSSIdentByte(ch) {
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
	}
	validEscape := func(index int) bool {
		return index+1 < len(raw) && raw[index] == '\\' &&
			raw[index+1] != '\n' && raw[index+1] != '\r' && raw[index+1] != '\f'
	}
	if raw[0] == '-' {
		if len(raw) < 2 { return false }
		return raw[1] == '-' || nameStart(raw[1]) || validEscape(1)
	}
	return nameStart(raw[0]) || validEscape(0)
}

// cssTrimWhitespace trims only the five CSS Syntax whitespace code points.
func cssTrimWhitespace(value string) string {
	return strings.Trim(value, " \t\n\r\f")
}

// cssWhitespaceFields splits tokens at all five CSS Syntax whitespace code points.
func cssWhitespaceFields(value string) []string {
	return strings.FieldsFunc(value, func(r rune) bool {
		return r == ' ' || r == '\t' || r == '\n' || r == '\r' || r == '\f'
	})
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

type cssSelectorMatch struct {
	selector string
	ids, classes, types int
}

type cssStyleRule struct {
	selector string
	selectors []cssSelectorMatch
	declarations map[string]string
	important map[string]bool
	declarationOrder map[string]int
	namespaces map[string]string
	ids, classes, types, order int
	layer string
	layerOrder int
}

// matchCSSStyleRule returns the specificity of the most specific selector in
// a rule's selector list that matches the element. CSS assigns specificity per
// matching selector-list member, not independently to each emitted member.
func matchCSSStyleRule(n *svgNode, rule cssStyleRule) (ids, classes, types int, matched bool) {
	if len(rule.selectors) == 0 {
		if matchCSSSelector(n, rule.selector) {
			return rule.ids, rule.classes, rule.types, true
		}
		return 0, 0, 0, false
	}
	for _, candidate := range rule.selectors {
		if !matchCSSSelector(n, candidate.selector) { continue }
		if !matched || candidate.ids > ids ||
			candidate.ids == ids && (candidate.classes > classes ||
			candidate.classes == classes && candidate.types > types) {
			ids, classes, types = candidate.ids, candidate.classes, candidate.types
		}
		matched = true
	}
	return
}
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
	budget:=maxCSSHasTraversalNodes
	return decodeCSSIdentifierWithinBudget(raw,&budget)
}
func decodeCSSIdentifierWithinBudget(raw string,budget *int) (string,bool) {
	if budget==nil||len(raw)>*budget{if budget!=nil{*budget=0};return "",false};*budget-=len(raw)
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
	budget:=maxCSSHasTraversalNodes
	return parseCSSSelectorWithinBudget(s,&budget)
}

// parseCSSSelectorWithinBudget charges inspected selector bytes, including
// bytes consumed by escapes and strings, against the caller's shared budget.
func parseCSSSelectorWithinBudget(s string,budget *int)([]cssSelectorPart,bool){
	if budget==nil{return nil,false}
	var parts []cssSelectorPart
	var b strings.Builder
	quote:=byte(0);bracket,paren:=0,0
	flush:=func(comb byte){v:=cssTrimWhitespace(b.String());b.Reset();if v!=""{parts=append(parts,cssSelectorPart{v,comb})}}
	for i:=0;i<len(s);i++{
		if *budget<=0{return nil,false}
		*budget--
		c:=s[i]
		if quote!=0{if c=='\\'{next,ok:=consumeCSSStringEscape(s,i);if !ok{return nil,false};extra:=next-i-1;if extra>*budget{*budget=0;return nil,false};*budget-=extra;b.WriteString(s[i:next]);i=next-1;continue};b.WriteByte(c);if c==quote{quote=0};continue}
		if c=='\\'{next,ok:=consumeCSSIdentifierEscape(s,i);if !ok{return nil,false};extra:=next-i-1;if extra>*budget{*budget=0;return nil,false};*budget-=extra;b.WriteString(s[i:next]);i=next-1;continue}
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
	budget := maxCSSHasTraversalNodes
	return matchCSSAttributeWithinBudget(n, selector, &budget)
}

// matchCSSAttributeWithinBudget charges namespace-wildcard attribute-map scans
// to the active selector evaluation. Exact-name lookups remain constant-time.
func matchCSSAttributeWithinBudget(n *svgNode, selector string, budget *int) bool {
	if n == nil || budget == nil { return false }
	name, op, want, flag, ok := parseCSSAttributeFlags(selector)
	if !ok { return false }
	matchesValue := func(got string) bool {
		if flag == "i" { got, want = lowerASCII(got), lowerASCII(want) }
		switch op {
		case "": return true
		case "=": return got == want
		case "~=":
			if want == "" { return false }
			for _, word := range cssWhitespaceFields(got) { if word == want { return true } }
			return false
		case "|=": return got == want || want != "" && strings.HasPrefix(got, want+"-")
		case "^=": return want != "" && strings.HasPrefix(got, want)
		case "$=": return want != "" && strings.HasSuffix(got, want)
		case "*=": return want != "" && strings.Contains(got, want)
		default: return false
		}
	}
	if name != "{*}*" && name != "*" && !strings.HasSuffix(name, "}*") && !strings.HasPrefix(name, "{*}") {
		got, present := n.attrs[name]
		return present && matchesValue(got)
	}
	for key, value := range n.attrs {
		cost := 1 + len(key) + len(value)
		if cost > *budget { *budget = 0; return false }
		*budget -= cost
		matchedName := false
		switch {
		case name == "{*}*":
			matchedName = true
		case name == "*":
			matchedName = !strings.HasPrefix(key, "{")
		case strings.HasSuffix(name, "}*"):
			matchedName = strings.HasPrefix(key, strings.TrimSuffix(name, "*"))
		case strings.HasPrefix(name, "{*}"):
			local := strings.TrimPrefix(name, "{*}")
			matchedName = key == local || strings.HasSuffix(key, "}"+local)
		}
		if matchedName && matchesValue(value) { return true }
	}
	return false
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
	budget:=maxCSSHasTraversalNodes
	return decodeCSSStringWithinBudget(raw,&budget)
}
func decodeCSSStringWithinBudget(raw string,budget *int) (string,bool) {
	if budget==nil||len(raw)>*budget{if budget!=nil{*budget=0};return "",false};*budget-=len(raw)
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
	budget:=maxCSSHasTraversalNodes
	return decodeCSSIdentifierTokenWithinBudget(raw,&budget)
}
func decodeCSSIdentifierTokenWithinBudget(raw string,budget *int)(string,bool) {
	if budget==nil{return "",false}
	raw=cssTrimWhitespace(raw)
	end,ok:=cssIdentifierEnd(raw,0)
	if !ok||end!=len(raw){return "",false}
	return decodeCSSIdentifierWithinBudget(raw,budget)
}
func cssAttributeSelectorEnd(s string,start int)(int,bool){
	budget:=len(s)-start
	return cssAttributeSelectorEndWithinBudget(s,start,&budget)
}
func cssAttributeSelectorEndWithinBudget(s string,start int,budget *int)(int,bool){
	if budget==nil||start>=len(s)||s[start]!='['{return start,false}
	if *budget<=0{return start,false};*budget--
	quote:=byte(0)
	for i:=start+1;i<len(s);i++{
		c:=s[i]
		// The closing bracket is a boundary sentinel, not part of the
		// attribute payload scan. Recognize it before charging the budget
		// so an exact-size budget retains one unit at successful completion.
		if quote==0 && c==']' { return i+1,true }
		if *budget<=0{return i,false};*budget--
		if quote!=0{
			if c==92{next,ok:=consumeCSSStringEscape(s,i);if !ok{return i,false};extra:=next-i-1;if extra>*budget{*budget=0;return i,false};*budget-=extra;i=next-1;continue}
			if c==quote{quote=0};continue
		}
		if c==92{next,ok:=consumeCSSIdentifierEscape(s,i);if !ok{return i,false};extra:=next-i-1;if extra>*budget{*budget=0;return i,false};*budget-=extra;i=next-1;continue}
		if c=='"'||c=='\''{quote=c;continue}
	}
	return len(s),false
}
func decodeCSSNamespaceName(raw string) (string, bool) {
	budget:=maxCSSHasTraversalNodes
	return decodeCSSNamespaceNameWithinBudget(raw,&budget)
}
func decodeCSSNamespaceNameWithinBudget(raw string,budget *int) (string,bool) {
	if budget==nil||len(raw)>*budget{if budget!=nil{*budget=0};return "",false};*budget-=len(raw)
	if raw == "*" { return "*", true }
	if !strings.HasPrefix(raw, "{") { return decodeCSSIdentifierTokenWithinBudget(raw,budget) }
	end := strings.IndexByte(raw, '}')
	if end < 0 || end == len(raw)-1 { return "", false }
	localRaw := raw[end+1:]
	local := localRaw
	if localRaw != "*" { var valid bool; local, valid = decodeCSSIdentifierTokenWithinBudget(localRaw,budget); if !valid { return "", false } }
	if end == 1 { return local, true }
	return raw[:end+1] + local, true
}

func parseCSSAttributeFlags(s string)(name,op,value,flag string,ok bool) {
	budget:=maxCSSHasTraversalNodes
	return parseCSSAttributeFlagsWithinBudget(s,&budget)
}
func parseCSSAttributeFlagsWithinBudget(s string,budget *int)(name,op,value,flag string,ok bool) {
	if budget==nil||len(s)>*budget{if budget!=nil{*budget=0};return "","","","",false};*budget-=len(s)
	// Normalize comments at the attribute-selector boundary as well as at the
	// stylesheet boundary. The scanner is string-aware, so comment-like text
	// inside a quoted attribute value (for example "a/*b*/c") remains literal.
	s = stripCSSComments(s)
	// The complete attribute source span is charged above. Nested decoding
	// uses a separate bounded allowance: namespace-name decoding performs a
	// validation/decode pass and then a decode pass, while quoted values add
	// their own decode pass. Three source lengths cover those bounded passes
	// without charging the caller's shared selector budget a second time.
	decodeBudget:=len(s)*3
	s=cssTrimWhitespace(s)
	if !strings.HasPrefix(s,"[")||!strings.HasSuffix(s,"]"){return "","","","",false}
	inner:=cssTrimWhitespace(s[1:len(s)-1])
	quote:=byte(0);operator:=-1;operatorText:=""
	for i:=0;i<len(inner);i++{
		ch:=inner[i]
		if quote!=0{if ch=='\\'{next,valid:=consumeCSSStringEscape(inner,i);if !valid{return "","","","",false};i=next-1;continue};if ch==quote{quote=0};continue}
		if ch=='\\'{next,valid:=consumeCSSIdentifierEscape(inner,i);if !valid{return "","","","",false};i=next-1;continue}
		if ch=='"'||ch=='\''{quote=ch;continue}
		for _,candidate:=range []string{"~=","|=","^=","$=","*=","="}{
			if !strings.HasPrefix(inner[i:],candidate) { continue }
			// In a namespace-qualified attribute selector, the '*' after
			// '}' is the local-name wildcard; the following '=' is the
			// attribute matcher. Keep '*=' as an operator everywhere else.
			if candidate=="*=" && i>0 && inner[i-1]=='}' {
				// In [{*}*="value"], the first '*' is the local-name
				// wildcard and the '=' is the attribute matcher. Treat the
				// equals sign as the operator explicitly; otherwise the
				// generic '*=' token path can consume the namespace wildcard.
				operator=i+1
				operatorText="="
				break
			}
			operator=i;operatorText=candidate;break
		}
		if operator>=0{break}
	}
	if quote!=0{return "","","","",false}
	if operator<0{
		raw:=cssTrimWhitespace(inner)
		if raw==""{return "","","","",false}
		name,ok=decodeCSSNamespaceNameWithinBudget(raw,&decodeBudget)
		return name,"","","",ok
	}
	rawName:=cssTrimWhitespace(inner[:operator])
	name,ok=decodeCSSNamespaceNameWithinBudget(rawName,&decodeBudget);if !ok||name==""{return "","","","",false}
	rest:=cssTrimWhitespace(inner[operator+len(operatorText):])
	if rest==""{return "","","","",false}
	if rest[0]=='"'||rest[0]=='\''{
		q:=rest[0];end:=-1
		for i:=1;i<len(rest);i++{
			if rest[i]=='\\'{next,valid:=consumeCSSStringEscape(rest,i);if !valid{return "","","","",false};i=next-1;continue}
			if rest[i]==q{end=i;break}
		}
		if end<0{return "","","","",false}
		value,ok=decodeCSSStringWithinBudget(rest[1:end],&decodeBudget);if !ok{return "","","","",false}
		tail:=cssWhitespaceFields(rest[end+1:])
		if len(tail)>1{return "","","","",false}
		if len(tail)==1{flag=tail[0]}
	}else{
		fields:=cssWhitespaceFields(rest)
		if len(fields)==0||len(fields)>2{return "","","","",false}
		value,ok=decodeCSSIdentifierTokenWithinBudget(fields[0],&decodeBudget);if !ok{return "","","","",false}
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
	// Compare using unsigned differences so extreme, but valid, parsed
	// coefficients cannot overflow signed int subtraction or negation.
	if a > 0 {
		if b > position { return false }
		delta := uint(position) - uint(b)
		return delta%uint(a) == 0
	}
	if b < position { return false }
	delta := uint(b - position)
	magnitude := uint(-(a + 1)) + 1
	return delta%magnitude == 0
}
func parseCSSNthExpression(raw string) (int,int,bool) {
	budget:=maxCSSHasTraversalNodes
	return parseCSSNthExpressionWithinBudget(raw,&budget)
}
func parseCSSNthExpressionWithinBudget(raw string,budget *int) (int,int,bool) {
	if budget==nil||len(raw)>*budget{return 0,0,false};*budget-=len(raw)
	raw = cssTrimWhitespace(raw)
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
	budget:=maxCSSHasTraversalNodes
	return cssNthPositionBudget(n,fromEnd,ofType,&budget)
}
func cssNthPositionBudget(n *svgNode, fromEnd, ofType bool, budget *int) int {
	if n==nil||n.parent==nil||budget==nil{return 0}
	position,total:=0,0
	for _,sibling:=range n.parent.children {
		if *budget<=0{return 0};*budget = *budget - 1
		if ofType&&(cssNodeTypeName(sibling)!=cssNodeTypeName(n)||sibling.namespaceURI!=n.namespaceURI){continue}
		total++
		if sibling==n{position=total;if !fromEnd{return position}}
	}
	if position==0{return 0};if fromEnd{return total-position+1};return position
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
				formula = cssTrimWhitespace(raw[:i-1])
				selector = cssTrimWhitespace(raw[i+3:])
				return formula, selector, true, formula != "" && selector != ""
			}
		}
	}
	if quote != 0 || depth != 0 || bracket != 0 { return "", "", false, false }
	trimmed := cssTrimWhitespace(raw)
	return trimmed, "", false, trimmed != ""
}
func cssNthFilteredPosition(n *svgNode, fromEnd bool, selector string, budget *int, boundary *svgNode) int {
	if n==nil||n.parent==nil||budget==nil{return 0}
	position,total:=0,0
	selectors,splitOK:=splitCSSSelectorListWithinBudget(selector,budget);if !splitOK{return 0}
	for _,sibling:=range n.parent.children {
		if *budget<=0{return 0};*budget = *budget - 1
		matched:=false
		for _,candidate:=range selectors{
			if *budget<=0{return 0}
			if matchCSSSelectorWithinBudget(sibling,candidate,boundary,budget){matched=true;break}
		}
		if !matched{continue}
		total++
		if sibling==n{position=total;if !fromEnd{return position}}
	}
	if position==0{return 0}
	if fromEnd{return total-position+1}
	return position
}

func cssHasRelativeParts(raw string) (byte, string, bool) {
	budget:=maxCSSHasTraversalNodes
	return cssHasRelativePartsWithinBudget(raw,&budget)
}
func cssHasRelativePartsWithinBudget(raw string,budget *int) (byte, string, bool) {
	raw = cssTrimWhitespace(raw)
	if raw == "" { return 0, "", false }
	combinator := byte(' ')
	if raw[0] == '>' || raw[0] == '+' || raw[0] == '~' {
		combinator = raw[0]
		raw = cssTrimWhitespace(raw[1:])
	}
	if raw == "" { return 0, "", false }
	if _, ok := parseCSSSelectorWithinBudget(raw,budget); !ok { return 0, "", false }
	return combinator, raw, true
}

func cssContainsHasPseudo(raw string) bool {
	budget:=maxCSSHasTraversalNodes
	return cssContainsHasPseudoWithinBudget(raw,0,&budget)
}
func cssContainsHasPseudoWithinBudget(raw string,depth int,budget *int) bool {
	if budget==nil||depth>maxCSSNestingDepth||len(raw)>*budget{return true}
	*budget-=len(raw)
	return cssContainsHasPseudoDepth(raw,depth)
}

func cssContainsHasPseudoDepth(raw string, depth int) bool {
	if depth > maxCSSNestingDepth { return true }
	brackets := 0
	quote := byte(0)
	for i := 0; i < len(raw); {
		ch := raw[i]
		if quote != 0 {
			if ch == '\\' {
				next, valid := consumeCSSStringEscape(raw, i)
				if !valid { return false }
				i = next
				continue
			}
			if ch == quote { quote = 0 }
			i++
			continue
		}
		if ch == '"' || ch == '\'' { quote = ch; i++; continue }
		if ch == '\\' {
			next, valid := consumeCSSIdentifierEscape(raw, i)
			if !valid { return false }
			i = next
			continue
		}
		if ch == '[' { brackets++; i++; continue }
		if ch == ']' && brackets > 0 { brackets--; i++; continue }
		if brackets == 0 && ch == ':' {
			name, argument, next, valid := parseCSSPseudoAt(raw, i)
			if !valid { i++; continue }
			if name == "has" { return true }
			if argument != "" && cssContainsHasPseudoDepth(argument, depth+1) {
				return true
			}
			i = next
			continue
		}
		i++
	}
	return false
}

func cssHasMaxSpecificity(argument string) (ids, classes, types int, ok bool) {
	budget:=maxCSSHasTraversalNodes
	return cssHasMaxSpecificityWithinBudget(argument,&budget)
}
func cssHasMaxSpecificityWithinBudget(argument string,budget *int) (ids, classes, types int, ok bool) {
	candidates,valid:=splitCSSSelectorListWithinBudget(argument,budget);if !valid{return 0,0,0,false}
	for _,raw:=range candidates {
		_,selector,valid:=cssHasRelativePartsWithinBudget(raw,budget)
		if !valid||cssContainsHasPseudoWithinBudget(raw,0,budget){return 0,0,0,false}
		a,b,c,valid:=cssSpecificityWithinBudget(selector,budget)
		if !valid{return 0,0,0,false}
		if !ok||a>ids||a==ids&&(b>classes||b==classes&&c>types){ids,classes,types,ok=a,b,c,true}
	}
	return
}

const maxCSSHasTraversalNodes = 10000

func cssHasMatches(anchor *svgNode, argument string) bool { return cssHasMatchesWithin(anchor, argument, nil) }

func cssHasMatchesWithin(anchor *svgNode, argument string, outerBoundary *svgNode) bool {
	remaining:=maxCSSHasTraversalNodes
	return cssHasMatchesWithinBudget(anchor,argument,outerBoundary,&remaining)
}

func cssHasMatchesWithinBudget(anchor *svgNode, argument string, outerBoundary *svgNode, budget *int) bool {
	if anchor == nil || budget==nil || *budget<=0 { return false }
	if _, _, _, valid := cssHasMaxSpecificity(argument); !valid { return false }
	withinOuter := func(node *svgNode) bool {
		if outerBoundary == nil { return true }
		for current := node; current != nil; current = current.parent {
			if budget==nil||*budget<=0{return false}
			*budget--
			if current == outerBoundary { return true }
		}
		return false
	}
	rawSelectors,splitOK:=splitCSSSelectorListWithinBudget(argument,budget);if !splitOK{return false}
	for _, raw := range rawSelectors {
		leading, selector, valid := cssHasRelativePartsWithinBudget(raw,budget)
		if !valid { return false }
		parts, valid := parseCSSSelectorWithinBudget(selector,budget)
		if !valid { return false }
		roots := make([]*svgNode, 0)
		appendRoot := func(node *svgNode) bool {
			if *budget<=0 { return false }
			*budget = *budget - 1
			roots = append(roots, node)
			return true
		}
		switch leading {
		case '>':
			for _, child := range anchor.children { if !appendRoot(child) { return false } }
		case '+', '~':
			// The leftmost compound is constrained below; the rightmost
			// candidate may be a later sibling in a chained selector.
			for current:=anchor; ; {
				sibling,ok:=nextCSSSiblingBudget(current,budget)
				if !ok{return false};if sibling==nil||!withinOuter(sibling){break}
				if !appendRoot(sibling){return false}
				current=sibling
			}
		default:
			for _, child := range anchor.children { if !appendRoot(child) { return false } }
		}
		for _, root := range roots {
			stack := []*svgNode{root}
			for len(stack) > 0 {
				if *budget <= 0 { return false }
				candidate := stack[len(stack)-1]
				stack = stack[:len(stack)-1]
				*budget = *budget - 1
				if matchCSSRelativeCandidate(anchor, leading, candidate, parts, outerBoundary, budget) { return true }
				for i := len(candidate.children)-1; i >= 0; i-- {
					stack = append(stack, candidate.children[i])
				}
			}
		}
		if *budget <= 0 { return false }
	}
	return false
}

// matchCSSRelativeCandidate evaluates a parsed :has() selector from right to
// left. The leftmost compound is anchored by the leading relative combinator;
// intermediate sibling/ancestor relationships may therefore cross the
// candidate subtree, but may not cross the :has() anchor.
func matchCSSRelativeCandidate(anchor *svgNode, leading byte, candidate *svgNode, parts []cssSelectorPart, outerBoundary *svgNode, budget *int) bool {
	if anchor == nil || candidate == nil || len(parts) == 0 || budget == nil { return false }
	withinOuter := func(node *svgNode) bool {
		if outerBoundary == nil { return true }
		for current := node; current != nil; current = current.parent {
			if *budget <= 0 { return false }
			*budget = *budget - 1
			if current == outerBoundary { return true }
		}
		return false
	}
	var match func(*svgNode, int) bool
	match = func(node *svgNode, index int) bool {
		if *budget <= 0 { return false }
		*budget = *budget - 1
		if node == nil || !withinOuter(node) || !matchCSSCompoundWithinBudget(node, parts[index].compound, outerBoundary, budget) { return false }
		if index == 0 {
			switch leading {
			case '>':
				return node.parent == anchor
			case '+':
				sibling,ok:=nextCSSSiblingBudget(anchor,budget);return ok&&node==sibling
			case '~':
				for current:=anchor; ; {
					var ok bool
					current,ok=nextCSSSiblingBudget(current,budget)
					if !ok||current==nil{return false}
					if current==node{return true}
				}
			default:
				for parent := node.parent; parent != nil; parent = parent.parent {
					if *budget <= 0 { return false }
					*budget = *budget - 1
					if parent == anchor { return true }
					if parent == outerBoundary && outerBoundary != nil { break }
				}
				return false
			}
		}
		switch parts[index-1].combinator {
		case '>':
			return match(node.parent, index-1)
		case '+':
			sibling,ok:=previousCSSSiblingBudget(node,budget);return ok&&match(sibling,index-1)
		case '~':
			for current:=node; ; {
				var ok bool
				current,ok=previousCSSSiblingBudget(current,budget)
				if !ok||current==nil{return false}
				if match(current,index-1){return true}
			}
		default:
			for parent := node.parent; parent != nil; parent = parent.parent {
				if !withinOuter(parent) { break }
				if match(parent, index-1) { return true }
			}
			return false
		}
	}
	return match(candidate, len(parts)-1)
}

func nextCSSSibling(n *svgNode) *svgNode {
	if n==nil||n.parent==nil{return nil}
	for i,sibling:=range n.parent.children{if sibling==n&&i+1<len(n.parent.children){return n.parent.children[i+1]}}
	return nil
}
func nextCSSSiblingBudget(n *svgNode,budget *int)(*svgNode,bool){
	if n==nil||n.parent==nil{return nil,true};if budget==nil{return nil,false}
	for i,sibling:=range n.parent.children{if *budget<=0{return nil,false};*budget=*budget-1;if sibling==n{if i+1<len(n.parent.children){return n.parent.children[i+1],true};return nil,true}}
	return nil,true
}
func cssNodeTypeName(n *svgNode) string {
	if n == nil { return "" }
	if n.selectorName != "" { return n.selectorName }
	return n.name
}

func previousCSSSiblingBudget(n *svgNode,budget *int)(*svgNode,bool){
	if n==nil||n.parent==nil{return nil,true};if budget==nil{return nil,false}
	for i,sibling:=range n.parent.children{if *budget<=0{return nil,false};*budget=*budget-1;if sibling==n{if i>0{return n.parent.children[i-1],true};return nil,true}}
	return nil,true
}

func cssPseudo(n *svgNode, name, argument string) bool {
	budget:=maxCSSHasTraversalNodes
	return cssPseudoWithinBudget(n,name,argument,&budget,nil)
}

func cssPseudoWithinBudget(n *svgNode, name, argument string, budget *int, boundary *svgNode) bool {
	if n == nil || budget==nil || *budget<=0 { return false }
	switch name {
	case "root", "scope": return n.parent == nil
	case "first-child": return cssNthPositionBudget(n,false,false,budget)==1
	case "last-child": return cssNthPositionBudget(n,true,false,budget)==1
	case "only-child": return cssNthPositionBudget(n,false,false,budget)==1 && cssNthPositionBudget(n,true,false,budget)==1
	case "nth-child","nth-last-child","nth-of-type","nth-last-of-type":
		formula,filter,hasOf,valid:=splitCSSNthOfClause(argument);if !valid{return false}
		if hasOf&&(name=="nth-of-type"||name=="nth-last-of-type"){return false}
		a,b,ok:=parseCSSNthExpression(formula);if !ok{return false}
		fromEnd:=name=="nth-last-child"||name=="nth-last-of-type"
		ofType:=name=="nth-of-type"||name=="nth-last-of-type"
		position:=cssNthPositionBudget(n,fromEnd,ofType,budget)
		if hasOf{position=cssNthFilteredPosition(n,fromEnd,filter,budget,boundary)}
		return cssNthMatches(position,a,b)
	case "first-of-type": return cssNthPositionBudget(n,false,true,budget)==1
	case "last-of-type": return cssNthPositionBudget(n,true,true,budget)==1
	case "empty": return len(n.children)==0 && !n.hasText
	case "lang": return cssLanguageMatches(n, argument)
	case "dir": return cssDirectionMatches(n, argument)
	default: return false
	}
}
func validCSSDirArgument(argument string) bool {
	value, ok := decodeCSSIdentifierToken(cssTrimWhitespace(argument))
	if !ok { return false }
	value = lowerASCII(value)
	return value == "ltr" || value == "rtl"
}

func cssDirectionMatches(n *svgNode, argument string) bool {
	wanted, ok := decodeCSSIdentifierToken(cssTrimWhitespace(argument))
	if !ok { return false }
	wanted = lowerASCII(wanted)
	if wanted != "ltr" && wanted != "rtl" { return false }
	for current := n; current != nil; current = current.parent {
		if value, exists := current.attrs["dir"]; exists {
			value = lowerASCII(cssTrimWhitespace(value))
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
		raw = cssTrimWhitespace(raw)
		if raw == "" { return false }
		if raw == "*" { continue }
		quote := raw[0]
		if len(raw) >= 2 && (quote == '"' || quote == 39) && raw[len(raw)-1] == quote {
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
		// xml:lang has precedence over lang on the same element. An explicitly
		// empty value stops inheritance, including across foreign namespaces.
		if value, ok := current.attrs["{http://www.w3.org/XML/1998/namespace}lang"]; ok {
			language, found = value, true
			break
		}
		if value, ok := current.attrs["xml:lang"]; ok {
			language, found = value, true
			break
		}
		if value, ok := current.attrs["lang"]; ok {
			language, found = value, true
			break
		}
	}
	if !found || strings.TrimSpace(language) == "" { return false }
	language = lowerASCII(language)
	for _, raw := range splitCSSSelectorList(argument) {
		raw = cssTrimWhitespace(raw)
		if raw == "" { continue }
		var languageRange string
		quote := raw[0]
		if len(raw) >= 2 && (quote == '"' || quote == 39) && raw[len(raw)-1] == quote {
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
		languageRange = lowerASCII(cssTrimWhitespace(languageRange))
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
	budget:=maxCSSHasTraversalNodes
	return parseCSSPseudoAtWithinBudget(s,start,&budget)
}

func parseCSSPseudoAtWithinBudget(s string,start int,budget *int)(name,argument string,next int,ok bool) {
	if budget==nil{return "","",start,false}
	i:=start+1;begin:=i
	if *budget<=0{return "","",start,false};*budget--
	for i<len(s)&&cssNameByte(s[i]){if *budget<=0{return "","",start,false};*budget--;i++}
	if i==begin{return "","",start,false}
	name=strings.ToLower(s[begin:i])
	if i<len(s)&&s[i]=='(' {
		depth:=1;j:=i+1;quote:=byte(0)
		for ;j<len(s);j++ {
			if *budget<=0{return "","",start,false};*budget--
			ch:=s[j]
			if quote!=0 {
				if ch=='\\' { next,valid:=consumeCSSStringEscape(s,j);if !valid{return "","",start,false};extra:=next-j-1;if extra>*budget{*budget=0;return "","",start,false};*budget-=extra;j=next-1;continue }
				if ch==quote{quote=0};continue
			}
			if ch=='\\' { next,valid:=consumeCSSIdentifierEscape(s,j);if !valid{return "","",start,false};j=next-1;continue }
			if ch=='"'||ch=='\''{quote=ch;continue}
			if ch=='('{depth++;if depth>maxCSSNestingDepth{return "","",start,false}}
			if ch==')'{depth--;if depth==0{break}}
		}
		if j>=len(s)||depth!=0{return "","",start,false}
		argument=cssTrimWhitespace(s[i+1:j]);i=j+1
	}
	if name=="lang"||name=="dir" {
		if len(argument)>*budget{*budget=0;return "", "", start, false}
		*budget-=len(argument)
	}
	switch name {
	case "root","scope","first-child","last-child","only-child","first-of-type","last-of-type","empty":
		if argument!=""{return "","",start,false}
	case "nth-child","nth-last-child","nth-of-type","nth-last-of-type","not","is","where","has":
		if argument==""{return "","",start,false}
	case "lang":
		if !validCSSLangArgument(argument) { return "","",start,false }
	case "dir":
		if !validCSSDirArgument(argument) { return "","",start,false }
	default: return "","",start,false
	}
	return name,argument,i,true
}
func addCSSSpecificity(current, increment int) (int, bool) {
	maxInt := int(^uint(0) >> 1)
	if increment < 0 || current > maxInt-increment {
		return 0, false
	}
	return current + increment, true
}

func cssSpecificity(selector string)(ids,classes,types int,ok bool) {
	budget:=newCSSSelectorEvaluationBudget(selector)
	return cssSpecificityWithinBudget(selector,&budget)
}
// cssFlatClassSpecificityWithinBudget recognizes a selector consisting
// solely of adjacent class selectors (for example ".a.b.c"). It is an
// allocation-light fast path for long, representable specificity tuples.
// A non-matching syntax leaves the caller's budget untouched for the general
// parser; a recognized selector still obeys the shared evaluation budget.
func cssFlatClassSpecificityWithinBudget(selector string, budget *int) (classes int, handled, ok bool) {
	if selector == "" || budget == nil || selector[0] != '.' { return 0, false, false }
	remaining := *budget
	// The identifier scanner itself is intentionally allocation-free, but it
	// must still be bounded by the caller's budget. A cheap byte-length
	// preflight prevents a huge class token from being scanned in full before
	// decodeCSSIdentifierWithinBudget rejects it on the second pass.
	if len(selector) > remaining {
		return 0, false, false
	}
	for i := 0; i < len(selector); {
		if selector[i] != '.' { return 0, false, false }
		if remaining <= 0 { *budget = 0; return 0, true, false }
		remaining--
		i++
		start := i
		end, valid := cssIdentifierEnd(selector, i)
		if !valid || !cssIdentifierStartsValid(selector[start:end]) { return 0, false, false }
		if _, valid := decodeCSSIdentifierWithinBudget(selector[start:end], &remaining); !valid {
			*budget = remaining
			return 0, true, false
		}
		var addOK bool
		classes, addOK = addCSSSpecificity(classes, 1)
		if !addOK { *budget = remaining; return 0, true, false }
		i = end
		if i == len(selector) { break }
		if selector[i] != '.' { return 0, false, false }
	}
	*budget = remaining
	return classes, true, true
}

func cssSpecificityWithinBudget(selector string,budget *int)(ids,classes,types int,ok bool) {
	if budget==nil{return 0,0,0,false}
	// Flat class-only compounds are common in generated SVG stylesheets.
	// Count them in one bounded pass instead of allocating a selector-part
	// slice and then rescanning every token in the compound parser.
	if classes, handled, valid := cssFlatClassSpecificityWithinBudget(selector, budget); handled {
		return 0, classes, 0, valid
	}
	parts,valid:=parseCSSSelectorWithinBudget(cssTrimWhitespace(selector),budget);if !valid{return 0,0,0,false}
	for _,part:=range parts {
		a,b,c,valid:=cssCompoundSpecificityWithinBudget(part.compound,budget);if !valid{return 0,0,0,false}
		if ids,valid=addCSSSpecificity(ids,a);!valid{return 0,0,0,false}
		if classes,valid=addCSSSpecificity(classes,b);!valid{return 0,0,0,false}
		if types,valid=addCSSSpecificity(types,c);!valid{return 0,0,0,false}
	}
	return ids,classes,types,true
}
func cssMaxSpecificity(selector string)(ids,classes,types int,ok bool) {
	return cssMaxSpecificityMode(selector, true)
}
func cssMaxSpecificityStrict(selector string)(ids,classes,types int,ok bool) {
	return cssMaxSpecificityMode(selector, false)
}
func cssMaxSpecificityMode(selector string, forgiving bool)(ids,classes,types int,ok bool) {
	budget:=maxCSSHasTraversalNodes
	return cssMaxSpecificityWithinBudget(selector,forgiving,&budget)
}
func cssMaxSpecificityWithinBudget(selector string,forgiving bool,budget *int)(ids,classes,types int,ok bool) {
	candidates,valid:=splitCSSSelectorListWithinBudget(selector,budget);if !valid{return 0,0,0,false}
	for _,candidate:=range candidates {
		a,b,c,valid:=cssSpecificityWithinBudget(candidate,budget)
		if !valid { if !forgiving{return 0,0,0,false};continue }
		if !ok||a>ids||a==ids&&(b>classes||b==classes&&c>types){ids,classes,types=a,b,c;ok=true}
	}
	return
}
func splitCSSSelectorList(raw string) []string {
	budget:=maxCSSHasTraversalNodes
	items,_:=splitCSSSelectorListWithinBudget(raw,&budget)
	return items
}

// splitCSSSelectorListWithinBudget charges list scanning, including escaped
// and quoted bytes, to the active selector evaluation rather than starting a
// fresh unbounded pass for nested logical or filtered positional selectors.
func splitCSSSelectorListWithinBudget(raw string,budget *int)([]string,bool) {
	if budget==nil{return nil,false}
	var out []string
	start, depth, bracket := 0, 0, 0
	quote := byte(0)
	for i := 0; i < len(raw); i++ {
		if *budget<=0{return nil,false}
		*budget--
		ch := raw[i]
		if quote != 0 {
			if ch == '\\' {
				next, ok := consumeCSSStringEscape(raw, i)
				if !ok{return nil,false}
				extra:=next-i-1;if extra>*budget{*budget=0;return nil,false};*budget-=extra
				i = next - 1; continue
			}
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '\\' {
			next, ok := consumeCSSIdentifierEscape(raw, i)
			if !ok{return nil,false}
			extra:=next-i-1;if extra>*budget{*budget=0;return nil,false};*budget-=extra
			i = next - 1; continue
		}
		if ch == '"' || ch == '\'' { quote = ch; continue }
		if ch == '[' { bracket++ }
		if ch == ']' { bracket-- }
		if bracket == 0 {
			if ch == '(' { depth++ }
			if ch == ')' { depth-- }
			if ch == ',' && depth == 0 {
				out = append(out, cssTrimWhitespace(raw[start:i]))
				start = i + 1
			}
		}
	}
	if quote!=0||bracket!=0||depth!=0{return nil,false}
	out = append(out, cssTrimWhitespace(raw[start:]))
	return out,true
}
func cssCompoundSpecificity(s string)(ids,classes,types int,ok bool){budget:=maxCSSHasTraversalNodes;return cssCompoundSpecificityWithinBudget(s,&budget)}
func cssCompoundSpecificityWithinBudget(s string,budget *int)(ids,classes,types int,ok bool){
	if budget==nil{return 0,0,0,false};for i:=0;i<len(s);{if *budget<=0{return 0,0,0,false};*budget--;
		switch s[i] {
		case '#','.' :
			marker:=s[i];i++;st:=i;end,valid:=cssIdentifierEnd(s,i);if !valid{return 0,0,0,false};i=end;if _,valid=decodeCSSIdentifierWithinBudget(s[st:i],budget);!valid{return 0,0,0,false};if marker=='#'{ids++}else{classes++}
		case '[':
			j,valid:=cssAttributeSelectorEndWithinBudget(s,i,budget);if !valid{return 0,0,0,false};if _,_,_,_,valid:=parseCSSAttributeFlagsWithinBudget(s[i:j],budget);!valid{return 0,0,0,false};classes++;i=j
		case ':':
			name,arg,next,valid:=parseCSSPseudoAtWithinBudget(s,i,budget);if !valid{return 0,0,0,false};i=next
			switch name {
			case "where":
				if _,_,_,valid:=cssMaxSpecificityWithinBudget(arg,true,budget);!valid{return 0,0,0,false}
			case "not":
				a,b,c,valid:=cssMaxSpecificityWithinBudget(arg,false,budget);if !valid{return 0,0,0,false};ids,valid=addCSSSpecificity(ids,a);if !valid{return 0,0,0,false};classes,valid=addCSSSpecificity(classes,b);if !valid{return 0,0,0,false};types,valid=addCSSSpecificity(types,c);if !valid{return 0,0,0,false}
			case "is":
				a,b,c,valid:=cssMaxSpecificityWithinBudget(arg,true,budget);if !valid{return 0,0,0,false};ids,valid=addCSSSpecificity(ids,a);if !valid{return 0,0,0,false};classes,valid=addCSSSpecificity(classes,b);if !valid{return 0,0,0,false};types,valid=addCSSSpecificity(types,c);if !valid{return 0,0,0,false}
			case "has":
				a,b,c,valid:=cssHasMaxSpecificityWithinBudget(arg,budget);if !valid{return 0,0,0,false};ids,valid=addCSSSpecificity(ids,a);if !valid{return 0,0,0,false};classes,valid=addCSSSpecificity(classes,b);if !valid{return 0,0,0,false};types,valid=addCSSSpecificity(types,c);if !valid{return 0,0,0,false}
			case "nth-child","nth-last-child":
				if len(arg)>*budget{*budget=0;return 0,0,0,false};*budget-=len(arg);formula,filter,hasOf,valid:=splitCSSNthOfClause(arg);if !valid{return 0,0,0,false};if _,_,valid:=parseCSSNthExpression(formula);!valid{return 0,0,0,false};classes++
				if hasOf{a,b,c,valid:=cssMaxSpecificityWithinBudget(filter,false,budget);if !valid{return 0,0,0,false};ids,valid=addCSSSpecificity(ids,a);if !valid{return 0,0,0,false};classes,valid=addCSSSpecificity(classes,b);if !valid{return 0,0,0,false};types,valid=addCSSSpecificity(types,c);if !valid{return 0,0,0,false}}
			case "nth-of-type","nth-last-of-type":
				if len(arg)>*budget{return 0,0,0,false};*budget-=len(arg);if _,_,hasOf,valid:=splitCSSNthOfClause(arg);!valid||hasOf{return 0,0,0,false};if _,_,valid:=parseCSSNthExpression(arg);!valid{return 0,0,0,false};classes++
			default:classes++
			}
		case '*': i++
		case '{':
			_, end, valid := cssQualifiedNameEndWithinBudget(s, i, budget); if !valid { return 0,0,0,false }; i = end; types++
		default:
			st:=i;end,valid:=cssIdentifierEnd(s,i);if !valid{return 0,0,0,false};i=end;if _,valid=decodeCSSIdentifier(s[st:i]);!valid{return 0,0,0,false};types++
		}
	}
	return ids,classes,types,true
}
func matchCSSCompoundWithin(n *svgNode, s string, boundary *svgNode) bool {
	budget:=maxCSSHasTraversalNodes
	return matchCSSCompoundWithinBudget(n,s,boundary,&budget)
}

func matchCSSCompoundWithinBudget(n *svgNode, s string, boundary *svgNode, budget *int) bool {
	if n == nil || budget == nil { return false }
	for i:=0;i<len(s);{
		if *budget <= 0 { return false }
		*budget--
		switch s[i] {
		case '#','.' :
			marker:=s[i];i++;st:=i;end,valid:=cssIdentifierEnd(s,i);if !valid{return false};extra:=end-i;if extra>*budget{*budget=0;return false};*budget-=extra;i=end;v,valid:=decodeCSSIdentifierWithinBudget(s[st:i],budget);if !valid{return false}
			if marker=='#'{if n.attrs["id"]!=v{return false}}else{found:=false;for _,cl:=range cssWhitespaceFields(n.attrs["class"]){if len(cl)>*budget{*budget=0;return false};*budget-=len(cl);if cl==v{found=true;break}};if !found{return false}}
		case '[':
			j,valid:=cssAttributeSelectorEndWithinBudget(s,i,budget);if !valid||!matchCSSAttributeWithinBudget(n,s[i:j],budget){return false};i=j
		case ':':
			name,arg,next,valid:=parseCSSPseudoAtWithinBudget(s,i,budget);if !valid{return false}
			switch name {
			case "not","is","where":
				matched:=false
				candidates,splitOK:=splitCSSSelectorListWithinBudget(arg,budget);if !splitOK{return false}
				for _,candidate:=range candidates{
					if name=="not" {
						if _,_,_,valid:=cssSpecificityWithinBudget(candidate,budget);!valid{return false}
					}
					if budget==nil||*budget<=0{return false}
					if matchCSSSelectorWithinBudget(n, candidate, boundary, budget){matched=true}
				}
				if name=="not"&&matched||name!="not"&&!matched{return false}
			case "has":
				if !cssHasMatchesWithinBudget(n, arg, boundary, budget){return false}
			default:
				if budget==nil||*budget<=0{return false}
				*budget = *budget - 1
				if !cssPseudoWithinBudget(n,name,arg,budget,boundary){return false}
			};i=next
		case '*':i++
		case '{':
			name, end, valid := cssQualifiedNameEndWithinBudget(s, i, budget); if !valid { return false }; i = end
			parts := strings.SplitN(name, "\x00", 2)
			if len(parts) == 1 {
				if parts[0] != "*" && n.namespaceURI != parts[0] { return false }
			} else if parts[0] == "*" {
				if parts[1] != "*" && cssNodeTypeName(n) != parts[1] && !strings.HasSuffix(cssNodeTypeName(n), "}"+parts[1]) { return false }
			} else if n.namespaceURI != parts[0] || parts[1] != "*" && strings.TrimPrefix(cssNodeTypeName(n), "{"+parts[0]+"}") != parts[1] && cssNodeTypeName(n) != parts[1] {
				return false
			}
		default:st:=i;end,valid:=cssIdentifierEnd(s,i);if !valid{return false};extra:=end-i-1;if extra>*budget{*budget=0;return false};*budget-=extra;i=end;name,valid:=decodeCSSIdentifierWithinBudget(s[st:i],budget);if !valid||cssNodeTypeName(n)!=name{return false}
		}
	}
	return true
}
func previousCSSSibling(n *svgNode) *svgNode {
	if n==nil||n.parent==nil{return nil}
	for i,sibling:=range n.parent.children{if sibling==n&&i>0{return n.parent.children[i-1]}}
	return nil
}
// newCSSSelectorEvaluationBudget accounts for bounded re-scanning of nested
// functional selector arguments. Each nesting level may scan the remaining
// suffix while descending, so a fixed flat byte budget incorrectly rejects a
// selector exactly at maxCSSNestingDepth. The cap keeps adversarial input
// bounded while allowing the full configured nesting boundary.
func newCSSSelectorEvaluationBudget(selector string) int {
	// A nested functional selector is revisited by the selector-list splitter,
	// compound parser, and pseudo-function parser at each recursive level.
	// Account for those bounded passes instead of budgeting for a single scan
	// per level; otherwise a selector at maxCSSNestingDepth can be rejected
	// before its innermost simple selector is evaluated.
	const (
		selectorBudgetPasses = 32
		maxSelectorEvaluationBudget = 16_000_000
	)
	budget := maxCSSHasTraversalNodes
	perDepth := len(selector)
	maxVariableBudget := maxSelectorEvaluationBudget - budget
	if perDepth > maxVariableBudget/maxCSSNestingDepth/selectorBudgetPasses {
		return maxSelectorEvaluationBudget
	}
	return budget + perDepth*maxCSSNestingDepth*selectorBudgetPasses
}

func matchCSSSelector(n *svgNode, selector string) bool {
	return matchCSSSelectorWithin(n, selector, nil)
}

func matchCSSSelectorWithin(n *svgNode, selector string, boundary *svgNode) bool {
	budget:=newCSSSelectorEvaluationBudget(selector)
	return matchCSSSelectorWithinBudget(n,selector,boundary,&budget)
}

// cssCompoundHasScopePseudo reports a top-level :scope pseudo-class. It
// skips attribute selectors and escaped identifier bytes so attribute values
// and escaped colons cannot be mistaken for the pseudo-class.
func cssCompoundHasScopePseudo(compound string) bool {
	bracket, quote := 0, byte(0)
	for i := 0; i < len(compound); {
		ch := compound[i]
		if quote != 0 {
			if ch == '\\' { next, ok := consumeCSSStringEscape(compound, i); if !ok { return false }; i = next; continue }
			if ch == quote { quote = 0 }
			i++
			continue
		}
		if ch == '\\' { next, ok := consumeCSSIdentifierEscape(compound, i); if !ok { return false }; i = next; continue }
		if bracket > 0 {
			if ch == '"' || ch == '\'' { quote = ch } else if ch == ']' { bracket-- }
			i++
			continue
		}
		if ch == '[' { bracket++; i++; continue }
		if ch == ':' {
			name, _, next, ok := parseCSSPseudoAt(compound, i)
			if ok && name == "scope" { return true }
			if ok { i = next; continue }
		}
		i++
	}
	return false
}

func matchCSSSelectorWithinBudget(n *svgNode, selector string, boundary *svgNode, budget *int) bool {
	parts, ok := parseCSSSelectorWithinBudget(selector,budget)
	if !ok { return false }
	within := func(node *svgNode) bool {
		if boundary == nil { return true }
		for current := node; current != nil; current = current.parent {
			if budget==nil||*budget<=0{return false}
			*budget--
			if current == boundary { return true }
		}
		return false
	}
	var match func(*svgNode, int) bool
	match = func(node *svgNode, index int) bool {
		if budget==nil||*budget<=0{return false}
		*budget = *budget - 1
		// In this selector engine, :scope is anchored to the element being
		// tested, not treated as a freely searchable ancestor in a descendant
		// chain. Keep it usable in standalone and same-compound selectors
		// (":scope", "svg:scope") while preventing ":scope rect" from
		// succeeding merely because the document root is an ancestor.
		if index < len(parts)-1 && cssCompoundHasScopePseudo(parts[index].compound) { return false }
		if node == nil || !within(node) || !matchCSSCompoundWithinBudget(node, parts[index].compound, boundary,budget) { return false }
		if index == 0 { return true }
		switch parts[index-1].combinator {
		case '>':
			return match(node.parent, index-1)
		case '+':
			p,ok:=previousCSSSiblingBudget(node,budget);return ok&&match(p,index-1)
		case '~':
			for current:=node; ; {
				var ok bool
				current,ok=previousCSSSiblingBudget(current,budget)
				if !ok||current==nil||!within(current){return false}
				if match(current,index-1){return true}
			}
		default:
			for p := node.parent; p != nil; p = p.parent {
				if !within(p) { break }
				if match(p, index-1) { return true }
			}
			return false
		}
	}
	return match(n, len(parts)-1)
}
func skipCSSAtRule(raw string) (string, bool) {
	if len(raw) == 0 || raw[0] != '@' { return raw, false }
	quote := byte(0)
	var delimiters []byte
	overDepth := 0
	malformedPrelude := false
	for i := 1; i < len(raw); i++ {
		ch := raw[i]
		if quote != 0 {
			if ch == '\\' { next, ok := consumeCSSStringEscape(raw, i); if !ok { return raw, false }; i = next-1; continue }
			if ch == quote {
				quote = 0
			} else if ch == '\n' || ch == '\r' || ch == '\f' {
				// A raw newline ends a bad-string token. Keep scanning so the
				// malformed at-rule can recover at its next top-level boundary.
				quote = 0
			}
			continue
		}
		if ch == '\\' { next, ok := consumeCSSIdentifierEscape(raw, i); if !ok { return raw, false }; i = next-1; continue }
		if ch == '"' || ch == '\'' { quote = ch; continue }
		switch ch {
		case '(', '[':
			if overDepth > 0 {
				overDepth++
			} else if len(delimiters) >= maxCSSNestingDepth {
				overDepth = 1
			} else {
				delimiters = append(delimiters, ch)
			}
		case ')', ']':
			if overDepth > 0 {
				overDepth--
			} else if len(delimiters) == 0 || (delimiters[len(delimiters)-1] == '(') != (ch == ')') {
				// Keep scanning from the stylesheet-level boundary after a
				// mismatched closer. The at-rule is invalid, but its block can
				// still be skipped so following rules remain available to recovery.
				malformedPrelude = true
				delimiters = nil
				overDepth = 0
			} else {
				delimiters = delimiters[:len(delimiters)-1]
			}
		case ';':
			if len(delimiters) == 0 && overDepth == 0 { return raw[i+1:], true }
		case '{':
			if len(delimiters) == 0 && overDepth == 0 {
				_, close, ok := cssRuleBlockBounds(raw)
				if !ok && close < 0 { return raw, false }
				return raw[close+1:], !malformedPrelude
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
		if depth > maxCSSNestingDepth { return "", i, false }
		i += 4
		for i < len(raw) {
			ch := raw[i]
			if quote != 0 {
				if ch == '\\' { next, ok := consumeCSSStringEscape(raw, i); if !ok { return "", i, false }; i = next; continue }
				if ch == quote { quote = 0
				} else if ch == '\n' || ch == '\r' || ch == '\f' {
					return "", i, false
				}
				i++
				continue
			}
			if ch == '"' || ch == '\'' { quote = ch; i++; continue }
			if ch == '\\' { next, ok := consumeCSSIdentifierEscape(raw, i); if !ok { return "", i, false }; i = next; continue }
			if ch == '(' {
				depth++
				if depth > maxCSSNestingDepth { return "", i, false }
			}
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
	token = cssTrimWhitespace(token)
	if len(token) >= 2 && (token[0] == '"' || token[0] == '\'') && token[len(token)-1] == token[0] {
		return decodeCSSString(token[1:len(token)-1])
	}
	if len(token) >= 5 && strings.EqualFold(token[:4], "url(") && token[len(token)-1] == ')' {
		inside := cssTrimWhitespace(token[4:len(token)-1])
		if len(inside) >= 2 && (inside[0] == '"' || inside[0] == '\'') && inside[len(inside)-1] == inside[0] {
			return decodeCSSString(inside[1:len(inside)-1])
		}
		return decodeCSSURLUnquoted(inside)
	}
	return "", false
}

// cssHasAtKeyword reports whether raw starts with the named CSS at-keyword.
// Known at-keywords are ASCII-case-insensitive and must end at an identifier boundary.
func cssHasAtKeyword(raw, keyword string) bool {
	if len(raw) < len(keyword) {
		return false
	}
	for i := 0; i < len(keyword); i++ {
		got, want := raw[i], keyword[i]
		if got >= 'A' && got <= 'Z' {
			got += 'a' - 'A'
		}
		if got != want {
			return false
		}
	}
	if len(raw) == len(keyword) {
		return true
	}
	// At-keyword recognition is ASCII-case-insensitive, but a following
	// non-ASCII code point must remain available to the prelude tokenizer.
	// In particular, NBSP is not CSS whitespace: in an @namespace prelude
	// it belongs to the namespace-prefix identifier rather than being
	// discarded or causing the at-rule scanner to miss the declaration.
	next := raw[len(keyword)]
	return !(next == '-' || next == '_' ||
		next >= '0' && next <= '9' ||
		next >= 'a' && next <= 'z' ||
		next >= 'A' && next <= 'Z')
}

func parseCSSNamespacePrelude(raw string) (map[string]string, string, bool) {
	budget := maxCSSHasTraversalNodes
	return parseCSSNamespacePreludeWithinBudget(raw, &budget)
}

// parseCSSNamespacePreludeWithinBudget bounds the complete namespace prelude scan.
// Charging the source span up front also bounds repeated whitespace, escape, and
// delimiter passes performed while extracting individual declarations.
func parseCSSNamespacePreludeWithinBudget(raw string, budget *int) (map[string]string, string, bool) {
	if budget == nil || len(raw) > *budget { if budget != nil { *budget = 0 }; return nil, "", false }
	*budget -= len(raw)
	namespaces := map[string]string{"xml": "http://www.w3.org/XML/1998/namespace"}
	for {
		trimmed := strings.TrimLeft(raw, " \t\r\n\f")
		if !cssHasAtKeyword(trimmed, "@namespace") {
			if cssHasAtKeyword(trimmed, "@import") || cssHasAtKeyword(trimmed, "@charset") {
				remaining, ok := skipCSSAtRule(trimmed)
				if !ok { return namespaces, "", false }
				raw = remaining
				continue
			}
			return namespaces, trimmed, true
		}
		end := -1
		quote := byte(0)
		var delimiters []byte
		overDepth := 0
		invalid := false
		for i := len("@namespace"); i < len(trimmed); i++ {
			ch := trimmed[i]
			if quote != 0 {
				if ch == '\\' { next, ok := consumeCSSStringEscape(trimmed, i); if !ok { return namespaces, "", false }; i = next-1; continue }
				if ch == quote { quote = 0 }
				continue
			}
			if ch == '"' || ch == '\'' { quote = ch; continue }
			if ch == '\\' { next, ok := consumeCSSIdentifierEscape(trimmed, i); if !ok { return namespaces, "", false }; i = next-1; continue }
			switch ch {
			case '(', '[':
				if overDepth > 0 {
					overDepth++
				} else if len(delimiters) >= maxCSSNestingDepth {
					overDepth = 1
					invalid = true
				} else {
					delimiters = append(delimiters, ch)
				}
			case ')', ']':
				if overDepth > 0 {
					overDepth--
				} else if len(delimiters) == 0 || (delimiters[len(delimiters)-1] == '(') != (ch == ')') {
					invalid = true
					delimiters = nil
					overDepth = 0
				} else {
					delimiters = delimiters[:len(delimiters)-1]
				}
			case ';':
				if len(delimiters) == 0 && overDepth == 0 { end = i; break }
			}
			if end >= 0 { break }
		}
		if end < 0 { return namespaces, "", false }
		if invalid {
			raw = trimmed[end+1:]
			continue
		}
		declaration := cssTrimWhitespace(trimmed[len("@namespace"):end])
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
		if _, exists := namespaces[prefix]; !exists && len(namespaces) >= maxCSSNamespaceCount { return nil, "", false }
		namespaces[prefix] = uri
		raw = trimmed[end+1:]
	}
}
func resolveCSSNamespaceSelectorList(raw string, namespaces map[string]string, forgiving bool) (string, bool) {
	budget := maxCSSHasTraversalNodes
	return resolveCSSNamespaceSelectorListWithinBudget(raw, namespaces, forgiving, &budget)
}

func resolveCSSNamespaceSelectorListWithinBudget(raw string, namespaces map[string]string, forgiving bool, budget *int) (string, bool) {
	items, splitOK := splitCSSSelectorListWithinBudget(raw, budget)
	if !splitOK { return "", false }
	if len(items) == 0 {
		return "", false
	}
	resolved := make([]string, 0, len(items))
	for _, item := range items {
		item = cssTrimWhitespace(item)
		if item == "" {
			if forgiving {
				continue
			}
			return "", false
		}
		updated, ok := resolveCSSNamespaceSelectorsWithinBudget(item, namespaces, budget)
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
	budget := maxCSSHasTraversalNodes
	return resolveCSSNamespaceSelectorsWithinBudget(selector, namespaces, &budget)
}

// resolveCSSNamespaceSelectorsWithinBudget bounds namespace rewriting by the
// active selector budget before recursive logical-pseudo rewriting begins.
func resolveCSSNamespaceSelectorsWithinBudget(selector string, namespaces map[string]string, budget *int) (string, bool) {
	if budget == nil || len(selector) > *budget { if budget != nil { *budget = 0 }; return "", false }
	*budget -= len(selector)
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
			// The complete selector span was charged once on entry. Pseudo
			// parsing and recursive rewriting inspect subranges of that same
			// span, so give those bounded rescans independent local budgets
			// rather than charging the shared caller budget a second time.
			parseBudget := maxCSSHasTraversalNodes
			name, argument, next, ok := parseCSSPseudoAtWithinBudget(selector, i, &parseBudget)
			if !ok { return "", false }
			switch name {
			case "is", "where", "not":
				childBudget := maxCSSHasTraversalNodes
				list, valid := resolveCSSNamespaceSelectorListWithinBudget(argument, namespaces, name != "not", &childBudget)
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
					childBudget := maxCSSHasTraversalNodes
					list, valid := resolveCSSNamespaceSelectorListWithinBudget(filter, namespaces, false, &childBudget)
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
		for left >= 0 {
			if cssNameByte(selector[left]) || selector[left] == '\\' || selector[left] == '*' {
				left--
				continue
			}
			// A hexadecimal CSS escape may consume one whitespace character
			// (or a CRLF pair) as its terminator. That whitespace is part of
			// the identifier token, even though it is not a name byte.
			if selector[left] == ' ' || selector[left] == '\t' ||
				selector[left] == '\n' || selector[left] == '\r' || selector[left] == '\f' {
				terminatorStart := left
				if selector[left] == '\n' && left > 0 && selector[left-1] == '\r' {
					terminatorStart--
				}
				escapeStart := terminatorStart - 1
				hexDigits := 0
				for escapeStart >= 0 && hexDigits < 6 {
					ch := selector[escapeStart]
					if ch >= '0' && ch <= '9' || ch >= 'a' && ch <= 'f' || ch >= 'A' && ch <= 'F' {
						escapeStart--
						hexDigits++
						continue
					}
					break
				}
				if hexDigits > 0 && escapeStart >= 0 && selector[escapeStart] == '\\' {
					if next, valid := consumeCSSIdentifierEscape(selector, escapeStart); valid && next == left+1 {
						left = escapeStart - 1
						continue
					}
				}
			}
			break
		}
		prefixRaw := selector[left+1:i]
		// The prefix has already been copied to out while scanning from left
		// to right. Namespace-qualified names replace that prefix rather than
		// append to it (for example, s|r\\65 ct becomes {urn:svg}rect).
		if prefixRaw != "" {
			written := out.String()
			if len(written) < len(prefixRaw) { return "", false }
			out.Reset()
			out.WriteString(written[:len(written)-len(prefixRaw)])
		}
		// A leading empty prefix is a valid namespace-qualified type
		// selector (|E or |*). Preserve only the unsupported column
		// combinator token (||); all other single pipes must be parsed as
		// namespace separators, including at the start of a compound or
		// inside :is(), :where(), and nth-child() selector lists.
		if prefixRaw == "" && i+1 < len(selector) && selector[i+1] == '|' {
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
			// Emit an explicit combinator with surrounding whitespace. The
			// selector tokenizer intentionally normalizes whitespace, so this
			// keeps rewritten functional selector lists syntactically clear
			// without changing their matching semantics.
			switch part.combinator {
			case '>', '+', '~':
				out.WriteByte(' ')
				out.WriteByte(part.combinator)
				out.WriteByte(' ')
			default:
				out.WriteByte(' ')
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
	budget := maxCSSHasTraversalNodes
	return cssQualifiedNameEndWithinBudget(s, start, &budget)
}

// cssQualifiedNameEndWithinBudget bounds namespace-prefix scans and local-name
// decoding with the caller's active selector budget.
func cssQualifiedNameEndWithinBudget(s string, start int, budget *int) (string, int, bool) {
	if budget == nil || start >= len(s) || s[start] != '{' { return "", start, false }
	end := start + 1
	for end < len(s) && s[end] != '}' {
		if *budget <= 0 { return "", start, false }
		*budget--
		end++
	}
	if end >= len(s) { return "", start, false }
	if *budget <= 0 { return "", start, false }
	*budget--
	localStart := end + 1
	// Matcher callers may also supply the canonical qualified-name form
	// emitted by this helper: {namespace}\x00local. Accept that internal
	// separator as well as the source selector form {namespace}local.
	if localStart < len(s) && s[localStart] == '\x00' {
		if *budget <= 0 { return "", start, false }
		*budget--
		localStart++
	}
	if localStart < len(s) && s[localStart] == '*' {
		if *budget <= 0 { return "", start, false }
		*budget--
		return s[start+1:end], localStart+1, true
	}
	localEnd, ok := cssIdentifierEnd(s, localStart)
	if !ok { return "", start, false }
	local, ok := decodeCSSIdentifierWithinBudget(s[localStart:localEnd], budget)
	if !ok { return "", start, false }
	return s[start+1:end] + "\x00" + local, localEnd, true
}

func cssRuleBlockBounds(raw string) (int, int, bool) {
	budget := maxCSSHasTraversalNodes
	return cssRuleBlockBoundsWithinBudget(raw, &budget)
}

func cssRuleBlockBoundsWithinBudget(raw string, budget *int) (int, int, bool) {
	if budget == nil || len(raw) > *budget { if budget != nil { *budget = 0 }; return -1, -1, false }
	*budget -= len(raw)
	quote := byte(0)
	open, depth := -1, 0
	overDepth := false
	for i := 0; i < len(raw); i++ {
		ch := raw[i]
		if quote != 0 {
			if ch == '\\' {
				next, ok := consumeCSSStringEscape(raw, i)
				if !ok { return -1, -1, false }
				i = next-1
				continue
			}
			if ch == quote {
				quote = 0
				continue
			}
			// A raw newline terminates a CSS string token. Recover at the
			// qualified-rule boundary so a malformed selector cannot swallow
			// every valid rule that follows it in the same style element.
			if ch == '\n' || ch == '\r' || ch == '\f' {
				quote = 0
			}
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
			if depth > maxCSSNestingDepth { overDepth = true }
		} else if ch == '}' && open >= 0 {
			depth--
			if depth == 0 { return open, i, !overDepth }
			if depth < 0 { return -1, -1, false }
		}
	}
	return open, -1, false
}

// parseCSSLayerName decodes the supported CSS layer-name grammar.
// Escaped dots remain inside one identifier segment; appendCSSLayerPath
// escapes them in the canonical path so they cannot alias nested-layer separators.
func parseCSSLayerName(raw string) ([]string, bool) {
	budget := maxCSSHasTraversalNodes
	return parseCSSLayerNameWithinBudget(raw, &budget)
}

func parseCSSLayerNameWithinBudget(raw string, budget *int) ([]string, bool) {
	if budget == nil || len(raw) > *budget { if budget != nil { *budget = 0 }; return nil, false }
	*budget -= len(raw)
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

// Layer paths use canonical dotted names for ordinary identifiers. A dot
// that belongs to an escaped identifier is escaped in the stored path, so it
// cannot alias the separator between nested layer names. Anonymous segments
// retain their reserved NUL-prefixed identity and remain unique per stylesheet.
func appendCSSLayerPath(parent, segment string) string {
	segment = strings.ReplaceAll(segment, "\\\\", "\\\\\\\\")
	segment = strings.ReplaceAll(segment, ".", "\\\\.")
	if parent == "" { return segment }
	return parent + "." + segment
}

func appendCSSLayerPathWithinBudget(parent, segment string, budget *int) (string, bool) {
	// Charge for the complete length-prefixed path construction before
	// allocating the escaped path. Counting only the final dotted string
	// underestimates work for short segments and lets an exhausted budget
	// accept a path that should be rejected.
	escapedSegmentLen := len(segment) +
		strings.Count(segment, "\\\\") +
		strings.Count(segment, ".")
	cost := len(parent) + len(strconv.Itoa(len(segment))) + 1 + escapedSegmentLen
	if budget == nil || cost > *budget {
		if budget != nil {
			*budget = 0
		}
		return "", false
	}
	path := appendCSSLayerPath(parent, segment)
	*budget -= cost
	return path, true
}

func splitCSSLayerNameList(raw string) ([]string, bool) {
	budget := maxCSSHasTraversalNodes
	return splitCSSLayerNameListWithinBudget(raw, &budget)
}

func splitCSSLayerNameListWithinBudget(raw string, budget *int) ([]string, bool) {
	if budget == nil || len(raw) > *budget { if budget != nil { *budget = 0 }; return nil, false }
	*budget -= len(raw)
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


var cssGeometryLengthToken = regexp.MustCompile("^([+-]?(?:[0-9]+(?:[.][0-9]*)?|[.][0-9]+)(?:e[+-]?[0-9]+)?)([a-z%]*)$")

// validSVGGeometryComputedLengthValue applies non-negative range
// constraints after cascade selection and custom-property substitution.
// Declaration parsing must not discard a negative CSS candidate, because
// doing so would incorrectly expose a lower-priority XML presentation hint.
func validSVGGeometryComputedLengthValue(key, raw string) bool {
	if key != "r" && key != "rx" && key != "ry" && key != "width" && key != "height" {
		return true
	}
	value := strings.ToLower(strings.TrimSpace(raw))
	if strings.HasPrefix(value, "var(") || strings.HasPrefix(value, "calc(") ||
		strings.HasPrefix(value, "min(") || strings.HasPrefix(value, "max(") ||
		strings.HasPrefix(value, "clamp(") {
		return true
	}
	match := cssGeometryLengthToken.FindStringSubmatch(value)
	if len(match) != 3 { return false }
	numberValue, err := strconv.ParseFloat(match[1], 64)
	return err == nil && finiteMatrixValue(numberValue) && numberValue >= 0
}

// svgGeometryCSSSizeConstraintPropertyApplies identifies SVG elements whose
// used geometry size is constrained by the CSS min/max width and height
// properties. These are CSS sizing properties, not SVG presentation
// attributes; image remains eligible in SVG 1.1 because it is a replaced
// element even though CSS geometry properties were introduced in SVG 2.
func svgGeometryCSSSizeConstraintPropertyApplies(n *svgNode, key string) bool {
	if n == nil || !isSVGElementNode(n) {
		return false
	}
	axis := ""
	switch key {
	case "min-width", "max-width":
		axis = "width"
	case "min-height", "max-height":
		axis = "height"
	default:
		return false
	}
	if n.name == "image" {
		return true
	}
	return svgGeometryCSSPropertyApplies(n, axis)
}

func isSVGGeometryLengthProperty(key string) bool {
	switch key {
	case "cx", "cy", "r", "rx", "ry", "x", "y", "x1", "y1", "x2", "y2", "width", "height":
		return true
	}
	return false
}

// validSVGGeometryLengthValue validates the basic length-percentage
// token grammar used by SVG geometry properties. Presentation attributes
// additionally accept unitless numbers under SVG 2 attribute parsing; CSS
// declarations accept only unitless zero. Literal negative radius values
// are discarded before cascade resolution; var() and math functions are
// deferred to computed time so negative computed results use the initial
// value without falling back to lower-priority declarations.
func validSVGGeometryLengthValue(key, raw string, presentationAttribute bool) bool {
	value := strings.ToLower(strings.TrimSpace(raw))
	if value == "" { return false }
	switch value {
	case "inherit", "initial", "unset", "revert", "revert-layer":
		return true
	}
	if cssValueContainsVarFunction(value) || strings.HasPrefix(value, "calc(") ||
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
		// Presentation attributes accept any unitless number as a px length.
		// CSS declarations only accept unitless zero; a nonzero unitless number
		// is an invalid geometry property value.
		if !presentationAttribute && numberValue != 0 {
			return false
		}
	} else if unit != "%" {
		switch unit {
		case "px", "in", "cm", "mm", "q", "pt", "pc",
			"em", "rem", "ex", "rex", "ch", "rch", "cap", "rcap", "ic", "ric", "lh", "rlh",
			"vw", "vh", "vi", "vb", "vmin", "vmax",
			"svw", "svh", "svi", "svb", "svmin", "svmax",
			"lvw", "lvh", "lvi", "lvb", "lvmin", "lvmax",
			"dvw", "dvh", "dvi", "dvb", "dvmin", "dvmax",
			"cqw", "cqh", "cqi", "cqb", "cqmin", "cqmax":
		default:
			return false
		}
	}
	// Negative XML presentation attributes are invalid presentation hints.
	// CSS declarations must remain in the cascade even when their eventual
	// computed geometry value is negative: the winning declaration computes
	// to the property's initial value rather than exposing a lower-priority
	// presentation attribute.
	if presentationAttribute && (key == "r" || key == "rx" || key == "ry" || key == "width" || key == "height") {
		return numberValue >= 0
	}
	return true
}


 // cssMediaQueryMatchesSVG intentionally evaluates only unconditional media
 // types whose result is deterministic for this renderer's screen context.
 // Feature queries and compound expressions are left inactive until the
 // renderer exposes a viewport/device media environment.
 func cssMediaQueryMatchesSVG(query string) bool {
	// Media-query lists are comma-separated OR expressions. Keep this parser
	// independent from selector-list tokenization: media types have their own
	// grammar, and selector recovery must not affect whether "screen" or "all"
	// activates an SVG stylesheet.
	for _, member := range strings.Split(query, ",") {
		fields := cssWhitespaceFields(strings.ToLower(cssTrimWhitespace(member)))
		if len(fields) == 0 || len(fields) > 2 {
			continue
		}
		modifier := ""
		mediaType := fields[0]
		if mediaType == "not" || mediaType == "only" {
			if len(fields) != 2 {
				continue
			}
			modifier, mediaType = fields[0], fields[1]
		}
		if mediaType != "all" && mediaType != "screen" && mediaType != "print" {
			continue
		}
		matches := mediaType == "all" || mediaType == "screen"
		if modifier == "not" {
			matches = !matches
		}
		if matches {
			return true
		}
	}
	return false
}
const maxCSSLayerCount = 4096
// Canonical layer identities retain every ancestor path. Their aggregate
// storage can be quadratic in the number of dotted segments, so account for
// it separately from the stylesheet token-scan budget.
const maxCSSLayerPathBytes = 2 * 1024 * 1024
const maxCSSNamespaceCount = 256

func collectCSSRules(root *svgNode) []cssStyleRule {
	var out []cssStyleRule
	order := 0
	layerOrder := make(map[string]int)
	layerParents := make(map[string]string)
	var ensureLayer func(name, parent string) int
	ensureLayer = func(name, parent string) int {
		if index, ok := layerOrder[name]; ok { return index }
		if len(layerOrder) >= maxCSSLayerCount { return -1 }
		index := len(layerOrder)
		layerOrder[name] = index
		layerParents[name] = parent
		return index
	}
	layerPathBudget := maxCSSLayerPathBytes
	var parseSheet func(raw string, namespaces map[string]string, currentLayer string, budget, pathBudget *int)
	parseSheet = func(raw string, namespaces map[string]string, currentLayer string, budget, pathBudget *int) {
		// Charge every recursive stylesheet slice to one style-element budget.
		// Nested blocks are intentionally charged again when visited: this bounds
		// cumulative rescanning across @media/@layer recursion, not just depth.
		if budget == nil || len(raw) > *budget { if budget != nil { *budget = 0 }; return }
		*budget -= len(raw)
		for len(raw) > 0 {
			if *budget <= 0 { return }
			raw = strings.TrimLeft(raw, " \t\r\n\f")
			if raw == "" { return }
			// A stray closing brace at the top level is a parse error token,
			// not a reason to consume the next otherwise valid at-rule.
			if raw[0] == '}' {
				raw = raw[1:]
				continue
			}
			if raw[0] == '@' {
				nameEnd := 1
				for nameEnd < len(raw) && (raw[nameEnd] == '-' || raw[nameEnd] >= 'a' && raw[nameEnd] <= 'z' || raw[nameEnd] >= 'A' && raw[nameEnd] <= 'Z') { nameEnd++ }
				atName := strings.ToLower(raw[1:nameEnd])
rest := strings.TrimLeft(raw[nameEnd:], " \t\r\n\f")
				if atName == "media" {
					open, close, blockOK := cssRuleBlockBoundsWithinBudget(rest, budget)
					if !blockOK || open < 0 || close < 0 {
						remaining, ok := skipCSSAtRule(raw)
						if !ok { return }
						raw = remaining
						continue
					}
					query := cssTrimWhitespace(stripCSSComments(rest[:open]))
					if cssMediaQueryMatchesSVG(query) {
						parseSheet(rest[open+1:close], namespaces, currentLayer, budget, pathBudget)
					}
					raw = rest[close+1:]
					continue
				}
				// Unsupported at-rules are skipped as complete balanced units.
				if atName != "layer" {
					remaining, ok := skipCSSAtRule(raw)
					if !ok { return }
					raw = remaining
					continue
				}
				open, close, blockOK := cssRuleBlockBoundsWithinBudget(rest, budget)
				semi := strings.IndexByte(rest, ';')
				if !blockOK && open >= 0 && close >= 0 && (semi < 0 || open < semi) {
					raw = rest[close+1:]
					continue
				}
				if blockOK && open >= 0 && (semi < 0 || open < semi) {
					layerName := cssTrimWhitespace(stripCSSComments(rest[:open]))
					fullName := currentLayer
					if layerName == "" {
						segment := fmt.Sprintf("\x00anonymous_%d", len(layerOrder))
						var pathOK bool
						fullName, pathOK = appendCSSLayerPathWithinBudget(currentLayer, segment, pathBudget)
						if !pathOK || ensureLayer(fullName, currentLayer) < 0 { *budget = 0; return }
					} else {
						parts, valid := parseCSSLayerNameWithinBudget(layerName, budget)
						if !valid {
							raw = rest[close+1:]
							continue
						}
						for _, segment := range parts {
							next, pathOK := appendCSSLayerPathWithinBudget(fullName, segment, pathBudget)
							if !pathOK || ensureLayer(next, fullName) < 0 { *budget = 0; return }
							fullName = next
						}
					}
					parseSheet(rest[open+1:close], namespaces, fullName, budget, pathBudget)
					raw = rest[close+1:]
					continue
				}
				if semi < 0 { return }
				names, validList := splitCSSLayerNameListWithinBudget(stripCSSComments(rest[:semi]), budget)
				parsedNames := make([][]string, 0, len(names))
				if validList {
					for _, rawName := range names {
						parts, valid := parseCSSLayerNameWithinBudget(rawName, budget)
						if !valid { validList = false; break }
						parsedNames = append(parsedNames, parts)
					}
				}
				if validList {
					for _, parts := range parsedNames {
						parent := currentLayer
						for _, segment := range parts {
							name, pathOK := appendCSSLayerPathWithinBudget(parent, segment, pathBudget)
							if !pathOK || ensureLayer(name, parent) < 0 { *budget = 0; return }
							parent = name
						}
					}
				}
				raw = rest[semi+1:]
				continue
			}
			open, close, blockOK := cssRuleBlockBoundsWithinBudget(raw, budget)
			if !blockOK {
				if open >= 0 && close >= 0 {
					raw = raw[close+1:]
					continue
				}
				return
			}
			selector := cssTrimWhitespace(raw[:open])
			body := raw[open+1:close]
			raw = raw[close+1:]
			decls := map[string]string{}
			imps := map[string]bool{}
			declOrder := map[string]int{}
			declarations, declarationsOK := splitCSSDeclarationsWithinBudget(body, budget)
			if !declarationsOK { return }
			for declarationIndex, declaration := range declarations {
				property, value, ok := splitCSSPropertyValue(declaration)
				if !ok { continue }
				key, ok := decodeCSSPropertyName(property)
				if !ok { continue }
				value, important := stripCSSImportantDeclaration(value)
				// Invalid CSS Geometry Properties d declarations are discarded
				// before cascade, just like other invalid property values.
				if key == "d" && !validCSSDDeclaration(value) { continue }
				if isSVGGeometryLengthProperty(key) && !validSVGGeometryLengthValue(key, value, false) { continue }
				// Invalid SVG 2 path-length values are discarded before cascade.
				if key == "path-length" && !validSVGPathLengthCSSValue(value) { continue }
				if imps[key] && !important { continue }
				decls[key], imps[key], declOrder[key] = value, important, declarationIndex
			}
			// CSS 2.1 rule-set selectors are an unforgiving selector list:
			// one invalid member invalidates the entire rule, not just that
			// member. Validate every selector before publishing any of them.
			type selectorEntry struct {
				value string
				ids, classes, types int
			}
			selectorBudget := budget
			parts, partsOK := splitCSSSelectorListWithinBudget(selector, selectorBudget)
			parsedSelectors := make([]selectorEntry, 0, len(parts))
			validRule := partsOK && len(parts) > 0
			for _, part := range parts {
				resolved, valid := resolveCSSNamespaceSelectorsWithinBudget(part, namespaces, selectorBudget)
				if !valid {
					validRule = false
					break
				}
				if defaultNamespace, exists := namespaces[""]; exists {
					resolved, valid = applyCSSDefaultNamespace(resolved, defaultNamespace)
					if !valid {
						validRule = false
						break
					}
				}
				ids, classes, types, ok := cssSpecificityWithinBudget(resolved, selectorBudget)
				if !ok {
					validRule = false
					break
				}
				parsedSelectors = append(parsedSelectors, selectorEntry{
					value: strings.TrimSpace(resolved), ids: ids, classes: classes, types: types,
				})
			}
			if !validRule {
				continue
			}
			layerIndex := -1
			if currentLayer != "" {
				// The layer was registered when its @layer block was entered.
				layerIndex = layerOrder[currentLayer]
			}
			selectorMatches := make([]cssSelectorMatch, 0, len(parsedSelectors))
			for _, parsed := range parsedSelectors {
				selectorMatches = append(selectorMatches, cssSelectorMatch{
					selector: parsed.value, ids: parsed.ids, classes: parsed.classes, types: parsed.types,
				})
			}
			out = append(out, cssStyleRule{
				selector: parsedSelectors[0].value,
				selectors: selectorMatches,
				declarations: decls, important: imps, declarationOrder: declOrder,
				namespaces: namespaces, order: order, layer: currentLayer, layerOrder: layerIndex,
			})
			order++
		}
	}
	var walk func(*svgNode)
	walk = func(node *svgNode) {
		if node == nil { return }
		if node.name == "style" {
			raw := stripCSSComments(node.text)
			namespaceBudget := maxCSSHasTraversalNodes
			parsedNamespaces, remaining, ok := parseCSSNamespacePreludeWithinBudget(raw, &namespaceBudget)
			if ok {
				stylesheetBudget := maxCSSHasTraversalNodes
				styleRuleStart := len(out)
				// Layer order is global across style elements, but a stylesheet
				// rejected for exhausting its resource budget must not leave
				// partial layer registrations behind for later style elements.
				layerOrderBefore := make(map[string]int, len(layerOrder))
				for name, index := range layerOrder {
					layerOrderBefore[name] = index
				}
				layerParentsBefore := make(map[string]string, len(layerParents))
				for name, parent := range layerParents {
					layerParentsBefore[name] = parent
				}
				pathBudgetBefore := layerPathBudget
				parseSheet(remaining, parsedNamespaces, "", &stylesheetBudget, &layerPathBudget)
				if stylesheetBudget <= 0 {
					// Do not publish a partially parsed stylesheet or its layer
					// registrations when its shared scan budget is exhausted.
					out = out[:styleRuleStart]
					layerOrder = layerOrderBefore
					layerParents = layerParentsBefore
					layerPathBudget = pathBudgetBefore
				}
			}
		}
		for _, child := range node.children { walk(child) }
	}
	walk(root)

	// Flatten the layer tree in cascade order. A parent layer is ordered
	// after its nested sublayers: direct declarations in the parent therefore
	// outrank declarations in its children for normal importance, while the
	// important cascade reverses that order. Sibling layers (including
	// reopened names) retain their first-declaration order.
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
	nextOrder := 0
	// Post-order traversal places every parent after all of its sublayers.
	// Keep it iterative so stylesheet-controlled nesting cannot consume the
	// Go call stack.
	type layerVisit struct {
		name string
		visited bool
	}
	stack := make([]layerVisit, 0, len(layerOrder)*2)
	for i := len(topLevel)-1; i >= 0; i-- {
		stack = append(stack, layerVisit{name: topLevel[i]})
	}
	for len(stack) > 0 {
		last := len(stack)-1
		visit := stack[last]
		stack = stack[:last]
		if _, exists := ordered[visit.name]; exists { continue }
		if visit.visited {
			ordered[visit.name] = nextOrder
			nextOrder++
			continue
		}
		stack = append(stack, layerVisit{name: visit.name, visited: true})
		for i := len(children[visit.name])-1; i >= 0; i-- {
			child := children[visit.name][i]
			if _, exists := ordered[child]; !exists {
				stack = append(stack, layerVisit{name: child})
			}
		}
	}
	for i := range out {
		if out[i].layer != "" { out[i].layerOrder = ordered[out[i].layer] }
	}
	return out
}

// validMarkerPropertyValue validates the specified-value grammar shared by
// marker-start, marker-mid, marker-end, and the marker shorthand. var() is
// deferred to computed-value time; CSS-wide keywords are valid independently.
func validMarkerPropertyValue(raw string) bool {
	value := strings.TrimSpace(raw)
	switch strings.ToLower(value) {
	case "none", "inherit", "initial", "unset", "revert", "revert-layer":
		return true
	}
	// A var() reference must be the complete specified value for this
	// property. Merely containing the substring "var(" is not sufficient:
	// trailing tokens and identifier suffixes make the declaration invalid.
	if open, ok := cssVarFunctionTokenAt(value, 0); ok {
		end, balanced := cssVarFunctionEnd(value, open)
		if !balanced || strings.TrimSpace(value[end+1:]) != "" {
			return false
		}
		name, _, hasFallback, argsValid := cssVarArguments(value[open+1:end])
		decoded, nameValid := decodeCSSPropertyName(name)
		return argsValid && nameValid && strings.HasPrefix(decoded, "--") && len(decoded) > 2 &&
			(!hasFallback || strings.TrimSpace(value[open+1:end]) != "")
	}
	target, rest, ok := parseCSSURLFunction(value)
	// CSS url() requires a non-empty URL token. The shared tokenizer accepts
	// an empty payload for callers that need to distinguish an empty URI;
	// Marker properties do not define an empty local reference.
	return ok && strings.TrimSpace(target) != "" && strings.TrimSpace(rest) == ""
}

func markerCascadeCandidates(n *svgNode, key string) []cssCascadeCandidate {
	if n == nil {
		return nil
	}
	// The SVG marker shorthand contributes to each longhand's candidate
	// stream. Invalid specified values are discarded before the cascade;
	// var() remains deferred until computed-value time.
	candidates := append(cssCascadeCandidates(n, key), cssCascadeCandidates(n, "marker")...)
	valid := candidates[:0]
	for _, candidate := range candidates {
		if validMarkerPropertyValue(candidate.value) {
			valid = append(valid, candidate)
		}
	}
	candidates = valid
	// Presentation attributes are lower-priority hints, not members of the
	// unlayered author layer. Keep the historical shorthand-after-longhand
	// tie-break when both XML attributes are present.
	if value, ok := n.attrs[key]; ok && validMarkerPropertyValue(value) {
		candidates = append(candidates, cssCascadeCandidate{
			value: value, layer: "\x00presentation", layerRank: -1,
			declarationOrder: 0,
		})
	}
	if value, ok := n.attrs["marker"]; ok && validMarkerPropertyValue(value) {
		candidates = append(candidates, cssCascadeCandidate{
			value: value, layer: "\x00presentation", layerRank: -1,
			declarationOrder: 1,
		})
	}
	return candidates
}


func markerCascadeProperty(n *svgNode, key, inherited string) string {
	winner, ok := resolveCSSCascadeCandidates(markerCascadeCandidates(n, key), func(value string) (string, bool) {
		return value, true
	})
	if !ok {
		return inherited
	}
	value := strings.TrimSpace(winner.value)
	switch strings.ToLower(value) {
	case "inherit", "unset":
		return inherited
	case "initial", "revert":
		// User-origin stylesheets are not modeled; author revert reaches
		// the UA initial value for inherited Marker references.
		return "none"
	default:
		return value
	}
}

// stylesheetWinningLayer returns the author cascade layer that supplied the
// winning stylesheet declaration. It is used when var() substitution turns
// the winning value into a CSS-wide rollback keyword: the original cascade
// context must remain available after substitution.
func stylesheetWinningLayer(n *svgNode, key string, excludedLayers map[string]bool) string {
	root := n
	for root != nil && root.parent != nil { root = root.parent }
	var found, important bool
	var bestLayer string
	bestRank, bestID, bestClass, bestType, bestOrder := -1, -1, -1, -1, -1
	rules := root.cssRulesCache
	if !root.cssRulesCacheReady {
		rules = collectCSSRules(root)
	}
	for _, rule := range rules {
		ids, classes, types, matched := matchCSSStyleRule(n, rule)
		if excludedLayers[rule.layer] || !matched { continue }
		value, ok := rule.declarations[key]
		if !ok { continue }
		if isSVGGeometryLengthProperty(key) && !validSVGGeometryLengthValue(key, value, false) { continue }
		ri := rule.important[key]
		rank := 1 << 30
		if rule.layer != "" {
			rank = rule.layerOrder
			if ri { rank = (1 << 30) - rule.layerOrder }
		} else if ri { rank = -1 }
		better := !found || ri && !important || ri == important &&
			(rank > bestRank || rank == bestRank &&
			(ids > bestID || ids == bestID &&
			(classes > bestClass || classes == bestClass &&
			(types > bestType || types == bestType && rule.order >= bestOrder))))
		if better {
			found, important, bestLayer = true, ri, rule.layer
			bestRank, bestID, bestClass, bestType, bestOrder = rank, ids, classes, types, rule.order
		}
	}
	if !found { return "" }
	return bestLayer
}

func stylesheetProperty(n *svgNode,key string)(string,bool,bool,int,int,int,int,int){
 return stylesheetPropertyExcludingLayers(n,key,nil)
}

func stylesheetPropertyExcludingLayers(n *svgNode, key string, excludedLayers map[string]bool) (string, bool, bool, int, int, int, int, int) {
 if excludedLayers == nil { excludedLayers = make(map[string]bool) }
 candidates := cssCascadeCandidates(n, key)
 // This helper intentionally selects stylesheet declarations only. Inline
 // declarations are compared by styleProperty and the clip rollback resolver.
 kept := candidates[:0]
 for _, candidate := range candidates {
  if candidate.inline || excludedLayers[candidate.layer] { continue }
  if isSVGGeometryLengthProperty(key) && !validSVGGeometryLengthValue(key, candidate.value, false) { continue }
  kept = append(kept, candidate)
 }
 candidates = kept
 winner, ok := resolveCSSCascadeCandidates(candidates, func(value string) (string, bool) {
  return value, true
 })
 if !ok {
  return "", false, false, -1, -1, -1, -1, -1
 }
 return winner.value, true, winner.important, winner.ids, winner.classes, winner.types, winner.ruleOrder, winner.layerRank
}

func stylesheetPropertyExcludingLayerImportance(n *svgNode, key, excludedLayer string, important bool) (string, bool, bool, int, int, int, int, int) {
	candidates := cssCascadeCandidates(n, key)
	kept := candidates[:0]
	for _, candidate := range candidates {
		if candidate.inline || (candidate.layer == excludedLayer && candidate.important == important) {
			continue
		}
		if isSVGGeometryLengthProperty(key) && !validSVGGeometryLengthValue(key, candidate.value, false) {
			continue
		}
		kept = append(kept, candidate)
	}
	winner, ok := resolveCSSCascadeCandidates(kept, func(value string) (string, bool) {
		return value, true
	})
	if !ok {
		return "", false, false, -1, -1, -1, -1, -1
	}
	return winner.value, true, winner.important, winner.ids, winner.classes, winner.types, winner.ruleOrder, winner.layerRank
}

// svgGeometryPresentationAttributeApplies enforces the SVG 2 §6.6
// element matrix for geometry attributes. CSS declarations remain independent
// of this XML-attribute eligibility check.
// isSVGElementNode accepts parser-resolved SVG nodes and namespace-less
// synthetic SVG nodes used by internal adapters and focused unit tests.
// Explicitly foreign no-namespace descendants are marked foreignNamespace
// by the XML parser and remain excluded.
func isSVGElementNode(n *svgNode) bool {
	return n != nil && !n.foreignNamespace &&
		(n.namespaceURI == "" || n.namespaceURI == svgNamespaceURI)
}

func svgGeometryPresentationAttributeApplies(n *svgNode, key string) bool {
	if !isSVGElementNode(n) {
		return false
	}
	switch key {
	case "cx", "cy":
		return n.name == "circle" || n.name == "ellipse"
	case "r":
		return n.name == "circle"
	case "rx", "ry":
		return n.name == "rect" || n.name == "ellipse"
	case "x1", "y1", "x2", "y2":
		return n.name == "line"
	case "x", "y", "width", "height":
		// SVG 2 §6.6 maps these XML presentation attributes on use and
		// symbol as well as the ordinary viewport/shape elements. This is
		// deliberately broader than CSS geometry-property applicability:
		// use, symbol, and nested svg retain XML-only sizing/placement.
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

// svgPathLengthPropertyAppliesTo implements SVG 2's path-length property
// applicability list. The property is non-inherited but supports explicit
// CSS-wide keywords through the ordinary cascade.
func svgPathLengthPropertyAppliesTo(n *svgNode) bool {
	if n == nil || n.namespaceURI != svgNamespaceURI { return false }
	switch n.name {
	case "circle", "ellipse", "line", "path", "polygon", "polyline", "rect":
		return true
	}
	return false
}

func svgPresentationAttributeApplies(n *svgNode, key string) bool {
	if !isSVGElementNode(n) {
		return false
	}
	if svgGeometryPresentationAttributeApplies(n, key) {
		return true
	}
	if key == "flood-color" || key == "flood-opacity" {
		// Filter Effects Level 1 extends these presentation attributes to
		// feDropShadow, which is not part of SVG 1.1 Appendix M.2's shared set.
		if n.name == "feDropShadow" {
			return true
		}
	}
	if svg11PresentationAttributeProperty(key) {
		// SVG 1.1 Appendix M.2 applies one shared element set to this entire
		// property list. Do not widen it using SVG 2 any-element behavior.
		if key == "fill" {
			switch n.name {
			case "animate", "animateMotion", "animateTransform", "set":
				return false // The animation elements use fill as a timing attribute.
			}
		}
		return svg11PresentationAttributeElementApplies(n)
	}
	switch key {
	case "path-length":
		return svgPathLengthPropertyAppliesTo(n)
	case "rx", "ry":
		return n.name == "rect" || n.name == "ellipse"
	case "d":
		return n.name == "path"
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
		"filter", "flood-color", "flood-opacity", "font-family", "font-kerning", "font-size",
		"font-size-adjust", "font-stretch", "font-style", "font-variant",
		"font-weight", "glyph-orientation-vertical", "image-rendering",
		"letter-spacing", "lighting-color", "marker-end", "marker-mid",
		"marker-start", "mask", "opacity", "overflow",
		"paint-order", "pointer-events", "preserveaspectratio", "shape-rendering", "stop-color",
		"stop-opacity", "stroke", "stroke-dasharray", "stroke-dashoffset",
		"stroke-linecap", "stroke-linejoin", "stroke-miterlimit",
		"stroke-opacity", "stroke-width", "text-anchor", "text-decoration",
		"text-overflow", "text-rendering", "transform-box", "transform-origin", "unicode-bidi",
		"vector-effect", "visibility", "white-space", "word-spacing",
		"writing-mode":
		return true
	}
	return false
}

// svg11PresentationAttributeProperty is the complete property-name column
// of SVG 1.1 Second Edition Appendix M.2. SVG 2-only properties deliberately
// remain in the separate fallback whitelist below.
func svg11PresentationAttributeProperty(key string) bool {
	switch key {
	case "alignment-baseline", "baseline-shift", "clip-path", "clip-rule",
		"clip", "color-interpolation-filters", "color-interpolation",
		"color-profile", "color-rendering", "color", "cursor", "direction",
		"display", "dominant-baseline", "enable-background", "fill-opacity",
		"fill-rule", "fill", "filter", "flood-color", "flood-opacity",
		"font-family", "font-size-adjust", "font-size", "font-stretch",
		"font-style", "font-variant", "font-weight",
		"glyph-orientation-horizontal", "glyph-orientation-vertical",
		"image-rendering", "kerning", "letter-spacing", "lighting-color",
		"marker-end", "marker-mid", "marker-start", "mask", "opacity",
		"overflow", "pointer-events", "shape-rendering", "stop-color",
		"stop-opacity", "stroke-dasharray", "stroke-dashoffset",
		"stroke-linecap", "stroke-linejoin", "stroke-miterlimit",
		"stroke-opacity", "stroke-width", "stroke", "text-anchor",
		"text-decoration", "text-rendering", "unicode-bidi", "visibility",
		"word-spacing", "writing-mode":
		return true
	default:
		return false
	}
}

// svg11PresentationAttributeElementApplies implements the shared element
// set in SVG 1.1 Second Edition Appendix M.2. It is intentionally separate
// from the broader SVG 2 presentation-attribute mapping.
func svg11PresentationAttributeElementApplies(n *svgNode) bool {
	if !isSVGElementNode(n) {
		return false
	}
	switch n.name {
	case "a", "altGlyph", "animate", "animateColor", "circle", "clipPath",
		"defs", "ellipse", "feBlend", "feColorMatrix", "feComponentTransfer",
		"feComposite", "feConvolveMatrix", "feDiffuseLighting",
		"feDisplacementMap", "feFlood", "feGaussianBlur", "feImage",
		"feMerge", "feMorphology", "feOffset", "feSpecularLighting",
		"feTile", "feTurbulence", "filter", "font", "foreignObject",
		"g", "glyph", "glyphRef", "image", "line", "linearGradient",
		"marker", "mask", "missing-glyph", "path", "pattern", "polygon",
		"polyline", "radialGradient", "rect", "stop", "svg", "switch",
		"symbol", "text", "textPath", "tref", "tspan", "use":
		return true
	default:
		return false
	}
}

// svg11PropertyAppliesTo enforces selected SVG 1.1 property-specific
// applies-to constraints. Appendix M.2 only governs whether an XML
// presentation attribute may be written; it does not widen the CSS property.
func svg11PropertyAppliesTo(n *svgNode, key string) bool {
	if !isSVGElementNode(n) {
		return false
	}
	switch key {
	case "clip-rule":
		if !svgGraphicsElement(n.name) {
			return false
		}
		for ancestor := n.parent; ancestor != nil; ancestor = ancestor.parent {
			if isSVGElementNode(ancestor) && ancestor.name == "clipPath" {
				return true
			}
		}
		return false
	case "color-interpolation":
		// Gradients select their own stop interpolation space. Treat the
		// presentation attribute as applicable to the gradient definition
		// itself; otherwise styleProperty drops the attribute before the
		// gradient's computed inherited value can be resolved.
		return svgGraphicsElement(n.name) || svgContainerElement(n.name) ||
			n.name == "linearGradient" || n.name == "radialGradient" || n.name == "animateColor"
	case "filter":
		return svgGraphicsElement(n.name) || svgContainerElement(n.name)
	case "lighting-color":
		return n.name == "feDiffuseLighting" || n.name == "feSpecularLighting"
	case "clip":
		// The legacy clip property can carry a computed value on SVG
		// container/graphics elements so descendants using clip:inherit (or
		// var() that substitutes to inherit) receive the actual parent value.
		// Only nested viewport containers consume that value as a viewport
		// clip in the renderer; this applicability check must not erase the
		// parent's computed value before inheritance is resolved.
		return svgGraphicsElement(n.name) || svgContainerElement(n.name) ||
			n.name == "image" || n.name == "foreignObject"
	case "overflow":
		// SVG 1.1 §6.17 identifies svg, symbol, image, and foreignObject
		// as viewport-establishing elements; §14.3.3 additionally names
		// pattern and marker for overflow.
		return n.name == "svg" || n.name == "symbol" || n.name == "image" || n.name == "foreignObject" || n.name == "pattern" || n.name == "marker"
	case "color-interpolation-filters":
		// This property is inherited: declarations on SVG containers (including
		// the root, groups, and defs ancestors) must participate in the cascade
		// so filter primitives receive the computed value through inheritance.
		return true
	case "stop-color", "stop-opacity":
		return n.name == "stop"
	case "flood-color", "flood-opacity":
		// Filter Effects Level 1 extends these presentation properties to
		// feDropShadow as well as feFlood.
		return n.name == "feFlood" || n.name == "feDropShadow"
	case "marker-start", "marker-mid", "marker-end":
		return svgGraphicsElement(n.name)
	}
	return true
}


func svgContainerElement(name string) bool {
	switch name {
	case "a", "defs", "g", "marker", "mask", "pattern", "svg", "switch", "symbol":
		return true
	}
	return false
}

func svgFilterPrimitiveElement(name string) bool {
	switch name {
	case "feBlend", "feColorMatrix", "feComponentTransfer", "feComposite",
		"feConvolveMatrix", "feDiffuseLighting", "feDisplacementMap",
		"feDropShadow", "feFlood", "feGaussianBlur", "feImage", "feMerge", "feMorphology",
		"feOffset", "feSpecularLighting", "feTile", "feTurbulence":
		return true
	}
	return false
}

func svgGraphicsElement(name string) bool {
	switch name {
	case "circle", "ellipse", "image", "line", "path", "polygon",
		"polyline", "rect", "text", "use":
		return true
	}
	return false
}


func validSVGPathLengthCSSValue(raw string) bool {
 value := strings.TrimSpace(raw)
 lower := strings.ToLower(value)
 switch lower {
 case "none", "inherit", "initial", "unset", "revert", "revert-layer":
  return true
 }
 if strings.Contains(lower, "var(") { return true }
 if strings.Contains(value, "%") { return false }
 if strings.HasPrefix(lower, "calc(") || strings.HasPrefix(lower, "min(") ||
  strings.HasPrefix(lower, "max(") || strings.HasPrefix(lower, "clamp(") {
  resolved, ok := svgCSSMathLength(value, 0, 16, 16)
  return ok && resolved >= 0
 }
 if numberValue, err := strconv.ParseFloat(value, 64); err == nil {
  return finiteMatrixValue(numberValue) && numberValue == 0
 }
 resolved := nestedSVGLengthWithFont(value, math.NaN(), 0, 16, 16)
 return finiteMatrixValue(resolved) && resolved >= 0
}

// marker viewport attributes are SVG presentation-attribute names that are not
// CSS properties; styleProperty must still resolve their XML attributes on a
// marker element.
var markerPresentationAttributes = map[string]string{
	"refx": "refX", "refy": "refY",
	"markerunits": "markerUnits", "markerwidth": "markerWidth", "markerheight": "markerHeight",
}

func styleProperty(n *svgNode,key string, allowGeometryInheritance ...bool)(string,bool){
 key=strings.ToLower(key)
 // A clip-path source-layer clone must not regain its root clip through
 // indirect style queries (nodeProperty, bounds preflight, marker analysis,
 // etc.). Keep this suppression at the common computed-property boundary;
 // descendants are separate nodes and retain their own clip-path values.
 if key == "clip-path" && n != nil && n.suppressClipPath {
  return "", false
 }
 resolveCSSWideInheritance := func(value string, found bool) (string, bool) {
  if found {
   keyword := strings.ToLower(strings.TrimSpace(value))
   if (key == "clip-path" || key == "preserveaspectratio") && (keyword == "initial" || keyword == "unset") {
    // clip-path is not inherited by default, but the universal inherit keyword
    // still explicitly resolves against the parent computed value. Initial and
    // unset compute to the non-inherited initial value (none).
    return "", false
   }
   if keyword == "inherit" {
    // Referenced instances use their explicit host computed style as the
    // inheritance parent. Their retained source ancestry is selector-only.
    if n.styleInheritanceBoundary {
     return "", false
    }
    // enable-background is resolved against the renderer's active
    // background-scope frame, not merely the XML parent node. Preserve the
    // keyword here so computedEnableBackground can apply the supplied scope
    // value even for cloned or detached render nodes.
    if key == "enable-background" {
     return value, true
    }
    if n.parent == nil { return "", false }
    return styleProperty(n.parent, key, true)
   }
  }
  return value, found
 }
 if key == "path-length" && !svgPathLengthPropertyAppliesTo(n) {
  return "", false
 }
 // clip-rule is inherited. Resolve its CSS declarations on every SVG
 // element so non-rendering containers (for example defs and clipPath) can
 // pass the computed value to descendant geometry. Its visual effect remains
 // limited to clipping geometry by svgStyle.clipGeometry in styleFor.
 // CSS Transforms applies to SVG transformable elements independently
 // of the SVG 1.1 presentation-attribute property table. In particular,
 // Pattern and gradient CSS transforms use host-specific XML attribute
 // spellings, but stylesheet declarations still participate in the cascade.
 allowNonApplicableGeometryInheritance := len(allowGeometryInheritance) > 0 && allowGeometryInheritance[0] && isSVGGeometryLengthProperty(key) && isSVGElementNode(n)
 allowExplicitClipPathInheritance := len(allowGeometryInheritance) > 0 && allowGeometryInheritance[0] && key == "clip-path"
 if !svg11PropertyAppliesTo(n, key) && !allowNonApplicableGeometryInheritance && !allowExplicitClipPathInheritance &&
	!(isSVGGeometryLengthProperty(key) && svgGeometryCSSPropertyApplies(n, key)) &&
	!svgGeometryCSSSizeConstraintPropertyApplies(n, key) &&
	!(key == "clip-rule" && isSVGElementNode(n)) &&
	!(key == "transform" && isSVGElementNode(n)) &&
	!(n != nil && (n.foreignNamespace || n.namespaceURI != "" && n.namespaceURI != svgNamespaceURI)) {
	// SVG presentation-attribute applicability constrains SVG elements, not
	// CSS selector matching on foreign-namespace elements. Such elements can
	// still receive supported CSS properties (including inherited language
	// selector results) from the author stylesheet.
	return "", false
 }
 attributeName := key
 // XML presentation-attribute names are case-sensitive. These SVG host
 // attributes map to CSS properties with different or camel-cased names.
 switch key {
 case "preserveaspectratio":
	attributeName = "preserveAspectRatio"
case "path-length":
	attributeName = "pathLength"
 case "transform":
	if n != nil {
		switch n.name {
		case "pattern":
			attributeName = "patternTransform"
		case "linearGradient", "radialGradient":
			attributeName = "gradientTransform"
		}
	}
 default:
	if attr, ok := markerPresentationAttributes[key]; ok {
		attributeName = attr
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
 } else if _, ok := markerPresentationAttributes[key]; ok {
	// Marker host attributes (refX/refY/markerUnits/...) are valid XML
	// presentation attributes on a marker element even though they are not
	// CSS properties.
	presentationAttributeApplies = true
 } else if key == "clip-rule" && n.name == "" {
	// Detached style nodes are used by the style engine's focused tests and
	// internal synthetic geometry contexts. They have no element name against
	// which SVG's graphics-element applicability can be checked; preserve the
	// explicit presentation hint while keeping named non-graphics elements
	// subject to the normal SVG applicability rules.
	presentationAttributeApplies = true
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
		// Invalid presentation attributes contribute the property's initial
		// value at presentation-hint origin; valid author CSS may override it.
		value = ""
		found = false
	}
	if _, important := stripCSSImportantDeclaration(value); important {
		value = ""
	}
}
 sheet,sheetOK,_,_,_,_,_,_:=stylesheetProperty(n,key)
 inlineValue,inlineOK,inlineImportant:=cssDeclarationValue(n.attrs["style"],key)
 if key == "path-length" {
  if sheetOK && !validSVGPathLengthCSSValue(sheet) { sheetOK = false }
  if inlineOK && !validSVGPathLengthCSSValue(inlineValue) { inlineOK = false }
 }
 // An inline geometry declaration that resolves to a negative/literal value
 // invalid for this property (e.g. r:-5) computes to the property's initial
 // value; it must not fall back to the lower-priority presentation attribute.
 if inlineOK && isSVGGeometryLengthProperty(key) && !validSVGGeometryLengthValue(key, inlineValue, false) {
  inlineOK = false
 }
 if sheetOK && isSVGGeometryLengthProperty(key) && !validSVGGeometryLengthValue(key, sheet, false) {
  sheetOK = false
 }
 // An invalid presentation attribute (e.g. a negative r) must not be reused
 // when no valid author declaration overrides it.
 if found && isSVGGeometryLengthProperty(key) && !validSVGGeometryLengthValue(key, value, true) {
  value = ""
  found = false
 }
 // Compare the inline declaration against the actual winning
 // stylesheet candidate. Geometry properties give an element-attached
 // !important declaration priority over stylesheet layers; other properties
 // retain their established property-cascade ordering. Use the shared
 // comparator for the remaining comparisons.
 var sheetCandidate cssCascadeCandidate
 hasSheetCandidate := false
 for _, candidate := range cssCascadeCandidates(n, key) {
  if candidate.inline { continue }
  if !hasSheetCandidate || cssCascadeCandidateWins(candidate, sheetCandidate) {
   sheetCandidate, hasSheetCandidate = candidate, true
  }
 }
 inlineLayerRank := 1 << 30
 if inlineImportant { inlineLayerRank = -1 }
 inlineCandidate := cssCascadeCandidate{value:inlineValue, important:inlineImportant, layerRank:inlineLayerRank, layer:"", inline:true}
 inlineWins := inlineOK && (!sheetOK ||
  !hasSheetCandidate ||
  // Geometry declarations use the element-attached style step ahead of
  // stylesheet layers even when both declarations are !important. Keep the
  // general property comparator's layer-first important behavior for
  // properties whose established cascade handling relies on it.
  isSVGGeometryLengthProperty(key) && inlineImportant && sheetCandidate.important ||
  cssCascadeCandidateWins(inlineCandidate, sheetCandidate))
 if inlineWins {
  switch strings.ToLower(strings.TrimSpace(inlineValue)) {
  case "revert":
   // Revert at the inline author origin exposes no modeled lower origin.
   return "",false
  case "revert-layer":
   // Inline declarations belong to the unlayered author cascade bucket.
   // Rolling back that layer must also discard unlayered stylesheet rules;
   // otherwise a normal unlayered rule incorrectly masks the preceding
   // named layer. Keep named layers eligible and preserve presentation
   // attributes as the lower-priority fallback when no layer remains.
   layered,ok,_,_,_,_,_,_:=stylesheetPropertyExcludingLayerImportance(n,key,"",inlineImportant)
   if ok {
    if strings.EqualFold(strings.TrimSpace(layered),"revert") { return "",false }
    return resolveCSSWideInheritance(layered,true)
   }
   return value,found
  default:
   return resolveCSSWideInheritance(inlineValue,true)
  }
 }
 if sheetOK {
  if strings.EqualFold(strings.TrimSpace(sheet),"revert") { return "",false }
  value,found=sheet,true
 }
 return resolveCSSWideInheritance(value,found)
}

// cssDeclarationValue returns the winning declaration in a style attribute,
// preserving source order among declarations with equal importance.
func cssDeclarationValue(raw,key string)(string,bool,bool){
 found,important:=false,false
 value:=""
 for _,decl:=range splitCSSDeclarations(stripCSSComments(raw)){
  property,rawValue,ok:=splitCSSPropertyValue(decl);if !ok{continue}
  name,decodeOK:=decodeCSSPropertyName(property)
  if !decodeOK{continue}
  if name!=key{continue}
  candidate,candidateImportant:=stripCSSImportantDeclaration(rawValue)
  // Invalid CSS d declarations are discarded during declaration parsing,
  // preserving earlier valid declarations and lower-priority hints.
  if key == "d" && !validCSSDDeclaration(candidate) { continue }
  if isSVGGeometryLengthProperty(key) && !validSVGGeometryLengthValue(key, candidate, false) { continue }
   // Invalid path-length declarations must not suppress earlier valid values.
   if key == "path-length" && !validSVGPathLengthCSSValue(candidate) { continue }
  if important&&!candidateImportant{continue}
  value,found,important=candidate,true,candidateImportant
 }
 return value,found,important
}

// cssCustomPropertyValue resolves a custom property's winning author declaration.
// Custom property names remain case-sensitive; layer ordering is reversed for
// important declarations, while inline declarations participate at style-attribute
// specificity. Missing declarations inherit from the nearest ancestor.
// cssCascadeCandidate preserves the declaration metadata needed to evaluate
// cascade rollback after var() substitution. source distinguishes stylesheet
// rules from declarations attached directly to an element.
type cssCascadeCandidate struct {
 value string
 important bool
 layerRank int
 layer string
 inline bool
 ids, classes, types int
 ruleOrder, declarationOrder int
}

// cssCascadeCandidates gathers author stylesheet and inline declarations for
// one property. Callers apply property-specific validity checks before using
// candidates; this collector deliberately preserves declaration source and
// cascade metadata instead of prematurely reducing the stream to a winner.
func cssCascadeCandidates(n *svgNode, name string) []cssCascadeCandidate {
 if n == nil { return nil }
 var candidates []cssCascadeCandidate
 root := n
 for root != nil && root.parent != nil { root = root.parent }
 for _, rule := range collectCSSRules(root) {
  ids, classes, types, matched := matchCSSStyleRule(n, rule)
  if !matched { continue }
  value, ok := rule.declarations[name]
  if !ok { continue }
  important := rule.important[name]
  layerRank := 1 << 30
  if rule.layer != "" {
   layerRank = rule.layerOrder
   if important { layerRank = (1 << 30) - rule.layerOrder }
  } else if important {
   layerRank = -1
  }
  candidates = append(candidates, cssCascadeCandidate{
   value:value, important:important, layerRank:layerRank, layer:rule.layer,
   ids:ids, classes:classes, types:types,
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
    // Inline declarations are ranked in the element-attached cascade step
    // before stylesheet layer ordering is compared. The layer rank is kept
    // only as metadata for uniform candidate handling.
    if important {
     // Element-attached !important declarations outrank every author
     // stylesheet layer. The reversed layer order applies among stylesheet
     // declarations, but must not demote inline style into the unlayered
     // stylesheet bucket.
     layerRank = 1 << 31
    }
    candidates = append(candidates, cssCascadeCandidate{
     value:value, important:important, layerRank:layerRank,
     layer:"", inline:true, declarationOrder:inlineOrder,
    })
   }
  }
  inlineOrder++
 }
 return candidates
}

func cssCascadeCandidateWins(a, b cssCascadeCandidate) bool {
	if a.important != b.important {
		return a.important
	}
	// Layer precedence is encoded in layerRank for both importance tiers:
	// normal declarations use increasing rank (unlayered last), while
	// important declarations use reversed rank (first named layer highest,
	// unlayered last). Compare the rank before inline specificity so an
	// important declaration in a named layer beats an inline important
	// declaration in the unlayered bucket.
	if a.layerRank != b.layerRank {
		return a.layerRank > b.layerRank
	}
	if a.inline != b.inline {
		// Inline style wins within the same layer bucket.
		return a.inline
	}
	if a.ids != b.ids {
		return a.ids > b.ids
	}
	if a.classes != b.classes {
		return a.classes > b.classes
	}
	if a.types != b.types {
		return a.types > b.types
	}
	if a.ruleOrder != b.ruleOrder {
		return a.ruleOrder > b.ruleOrder
	}
	return a.declarationOrder >= b.declarationOrder
}

// cssCustomPropertyValue resolves a custom property's winning author declaration.
// Custom property names remain case-sensitive; layer ordering is reversed for
// important declarations, while inline declarations participate at style-attribute
// specificity. Missing declarations inherit from the nearest ancestor.
// resolveCSSCascadeCandidates applies post-substitution CSS-wide rollback to a
// metadata-preserving author candidate stream. The resolver callback performs
// property-contextual var() substitution; a failed substitution computes to
// unset and does not expose a lower-priority declaration. User and UA origins
// are intentionally not modeled by this author-only stream.
func resolveCSSCascadeCandidates(candidates []cssCascadeCandidate, substitute func(string) (string, bool)) (cssCascadeCandidate, bool) {
	remaining := append([]cssCascadeCandidate(nil), candidates...)
	for len(remaining) > 0 {
		best := 0
		for i := 1; i < len(remaining); i++ {
			if cssCascadeCandidateWins(remaining[i], remaining[best]) {
				best = i
			}
		}
		winner := remaining[best]
		value, valid := substitute(winner.value)
		if !valid {
			winner.value = "unset"
			return winner, true
		}
		winner.value = value
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "revert":
			// With no user-origin declarations in the model, the caller
			// interprets author revert as the property's lower-origin result.
			return winner, true
		case "revert-layer":
			// Build a fresh slice: rollback is a cascade-wide filter and must
			// not mutate the candidate stream while it is being inspected.
			// The layer name, rather than its precedence rank, identifies
			// the rollback bucket. The implicit unlayered author layer has an
			// empty name for both stylesheet and inline declarations; named
			// layers remain distinct even when importance reverses their rank.
			kept := make([]cssCascadeCandidate, 0, len(remaining))
			for _, candidate := range remaining {
				// Roll back only declarations with the same importance in
				// the reverted layer. Keep the other importance tier eligible
				// once the winning tier has been exhausted.
				if candidate.important != winner.important || candidate.layer != winner.layer {
					kept = append(kept, candidate)
				}
			}
			remaining = kept
			continue
		default:
			return winner, true
		}
	}
	return cssCascadeCandidate{}, false
}

func cssCustomPropertyValue(n *svgNode, name string) (string, bool) {
	value, exists, _ := cssCustomPropertyValueWithNode(n, name)
	return value, exists
}

// cssCustomPropertyValueWithNode returns the element on which the winning
// custom-property value is computed. Inherited custom properties carry their
// already-computed value; var() references inside them must not be rebound to
// declarations introduced by a descendant.
func cssCustomPropertyValueWithNode(n *svgNode, name string) (string, bool, *svgNode) {
	if n == nil { return "", false, nil }
	candidates := cssCascadeCandidates(n, name)
	for len(candidates) > 0 {
		best := 0
		for i := 1; i < len(candidates); i++ {
			if cssCascadeCandidateWins(candidates[i], candidates[best]) { best = i }
		}
		winner := candidates[best]
		keyword := strings.ToLower(strings.TrimSpace(winner.value))
		switch keyword {
		case "revert-layer":
			layer := winner.layer
			kept := candidates[:0]
			for _, candidate := range candidates {
				// Revert-layer rolls back only the current importance tier.
				// The opposite tier remains eligible after the current tier
				// has been exhausted, matching the ordinary property cascade.
				if candidate.important != winner.important || candidate.layer != layer {
					kept = append(kept, candidate)
				}
			}
			candidates = kept
			continue
		case "revert":
			// The renderer does not model lower cascade origins. An author
			// revert therefore has no declaration to expose and computes as
			// invalid for this custom-property lookup; var() may use its
			// explicit fallback, but must not inherit the parent's value.
			return "", false, nil
		case "inherit", "unset":
			if n.styleInheritanceBoundary {
				return "", false, nil
			}
			return cssCustomPropertyValueWithNode(n.parent, name)
		case "initial":
			return "", false, nil
		default:
			return winner.value, true, n
		}
	}
	if n.styleInheritanceBoundary {
		return "", false, nil
	}
	return cssCustomPropertyValueWithNode(n.parent, name)
}
// cssVarFunctionEnd finds the closing parenthesis for a var() function while
// respecting nested functions, strings, and CSS escapes.
func cssVarFunctionEnd(raw string, open int) (int, bool) {
	if open < 0 || open >= len(raw) || raw[open] != '(' { return -1, false }
	stack := []byte{'('}
	var quote byte
	escaped := false
	for i := open + 1; i < len(raw); i++ {
		ch := raw[i]
		if quote != 0 {
			if escaped { escaped = false; continue }
			if ch == '\\' { escaped = true; continue }
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '\\' { i++; continue }
		if ch == '/' && i+1 < len(raw) && raw[i+1] == '*' {
			end := strings.Index(raw[i+2:], "*/")
			if end < 0 { return -1, false }
			i += end + 3
			continue
		}
		if ch == '"' || ch == '\'' { quote = ch; continue }
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) > 0 && ((stack[len(stack)-1] == '(' && ch == ')') || (stack[len(stack)-1] == '[' && ch == ']') || (stack[len(stack)-1] == '{' && ch == '}')) {
				stack = stack[:len(stack)-1]
				if len(stack) == 0 { return i, true }
			}
		}
	}
	return -1, false
}

func cssVarArguments(body string) (string, string, bool, bool) {
	body = stripCSSComments(body)
	var quote byte
	escaped := false
	var stack []byte
	for i := 0; i < len(body); i++ {
		ch := body[i]
		if quote != 0 {
			if escaped { escaped = false; continue }
			if ch == '\\' { escaped = true; continue }
			if ch == quote { quote = 0 }
			continue
		}
		if ch == '\\' { i++; continue }
		if ch == '"' || ch == '\'' { quote = ch; continue }
		switch ch {
		case '(', '[', '{':
			stack = append(stack, ch)
		case ')', ']', '}':
			if len(stack) > 0 && ((stack[len(stack)-1] == '(' && ch == ')') || (stack[len(stack)-1] == '[' && ch == ']') || (stack[len(stack)-1] == '{' && ch == '}')) {
				stack = stack[:len(stack)-1]
			}
		case ',':
			if len(stack) == 0 { return strings.Trim(body[:i], " \t\n\r\f"), strings.Trim(body[i+1:], " \t\n\r\f"), true, true }
		}
	}
	if quote != 0 || len(stack) != 0 { return "", "", false, false }
	return strings.Trim(body, " \t\n\r\f"), "", false, true
}

// cssVarFunctionHasIdentifierPrefix checks the preceding CSS token boundary.
// Comments are removed before tokenization and do not create a boundary.
func cssVarFunctionHasIdentifierPrefix(raw string, start int) bool {
	boundary := start
	for boundary >= 2 && raw[boundary-1] == '/' && raw[boundary-2] == '*' {
		commentStart := strings.LastIndex(raw[:boundary-2], "/*")
		if commentStart < 0 { break }
		boundary = commentStart
	}
	if boundary == 0 { return false }
	previous := raw[boundary-1]
	return isCSSIdentByte(previous) || previous == '\\'
}

func cssVarFunctionTokenAt(raw string, start int) (int, bool) {
	if start < 0 || start >= len(raw) {
		return 0, false
	}
	// A var() function token must start at an identifier boundary.
	// Otherwise the byte-wise scan can match the suffix of myvar().
	if cssVarFunctionHasIdentifierPrefix(raw, start) {
		return 0, false
	}
	i := start
	var name strings.Builder
	for i < len(raw) {
		ch := raw[i]
		// CSS comments are removed before tokenization, including comments
		// embedded in an identifier or between its name and opening paren.
		if ch == '/' && i+1 < len(raw) && raw[i+1] == '*' {
			end := strings.Index(raw[i+2:], "*/")
			if end < 0 {
				return 0, false
			}
			i += end + 4
			continue
		}
		if ch == '\\' {
			escapeStart := i
			i++
			if i >= len(raw) || raw[i] == '\n' || raw[i] == '\r' || raw[i] == '\f' {
				return 0, false
			}
			digits := 0
			for i < len(raw) && digits < 6 {
				c := raw[i]
				if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
					break
				}
				i++
				digits++
			}
			if digits > 0 {
				if i < len(raw) && isCSSSpace(raw[i]) {
					if raw[i] == '\r' && i+1 < len(raw) && raw[i+1] == '\n' {
						i += 2
					} else {
						i++
					}
				}
			} else {
				i++
			}
			name.WriteString(raw[escapeStart:i])
			continue
		}
		if ch >= 'a' && ch <= 'z' || ch >= 'A' && ch <= 'Z' ||
			ch >= '0' && ch <= '9' || ch == '_' || ch == '-' || ch >= 0x80 {
			name.WriteByte(ch)
			i++
			continue
		}
		break
	}
	if i == start || i >= len(raw) || raw[i] != '(' {
		return 0, false
	}
	nameValue, valid := decodeCSSPropertyName(name.String())
	if !valid || !strings.EqualFold(nameValue, "var") {
		return 0, false
	}
	return i, true
}

 
// cssValueContainsVarFunction detects a var() function token using CSS
// identifier decoding, including escaped function names such as v\\61 r().
// It deliberately ignores strings, comments, and identifier suffixes.
func cssValueContainsVarFunction(raw string) bool {
	var quote byte
	for i := 0; i < len(raw); {
		ch := raw[i]
		if quote != 0 {
			if ch == '\\' && i+1 < len(raw) {
				i += 2
				continue
			}
			if ch == quote { quote = 0 }
			i++
			continue
		}
		if ch == '"' || ch == '\'' {
			quote = ch
			i++
			continue
		}
		if ch == '/' && i+1 < len(raw) && raw[i+1] == '*' {
			end := strings.Index(raw[i+2:], "*/")
			if end < 0 { return false }
			i += end + 4
			continue
		}
		if _, ok := cssVarFunctionTokenAt(raw, i); ok {
			return true
		}
		if ch == '\\' {
			// Skip a non-function escape as one CSS escape sequence so that
			// escaped punctuation cannot be mistaken for a token boundary.
			i++
			if i >= len(raw) { break }
			digits := 0
			for i < len(raw) && digits < 6 {
				c := raw[i]
				if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) { break }
				i++
				digits++
			}
			if digits == 0 {
				i++
			} else if i < len(raw) && isCSSSpace(raw[i]) {
				if raw[i] == '\r' && i+1 < len(raw) && raw[i+1] == '\n' { i += 2 } else { i++ }
			}
			continue
		}
		i++
	}
	return false
}

// cssCustomPropertyDependencyCycle checks the complete var() dependency graph.
// Fallback references participate in the graph even when the primary reference
// is currently available, as required by CSS custom-property cycle detection.
func cssCustomPropertyDependencyCycle(n *svgNode, name string, visiting, visited map[string]bool, depth int) bool {
	if depth > 64 { return true }
	value, exists, definitionNode := cssCustomPropertyValueWithNode(n, name)
	if !exists || definitionNode == nil { return false }
	key := fmt.Sprintf("%p:%s", definitionNode, name)
	if visiting[key] { return true }
	if visited[key] { return false }
	visiting[key] = true
	for i := 0; i < len(value); i++ {
		if value[i] == '\\' { i++; continue }
		if value[i] == '"' || value[i] == '\'' {
			quote := value[i]
			for i++; i < len(value); i++ {
				if value[i] == '\\' { i++; continue }
				if value[i] == quote { break }
			}
			continue
		}
		if value[i] == '/' && i+1 < len(value) && value[i+1] == '*' {
			end := strings.Index(value[i+2:], "*/")
			if end < 0 { break }
			i += end + 3
			continue
		}
		open, ok := cssVarFunctionTokenAt(value, i)
		if !ok { continue }
		close, balanced := cssVarFunctionEnd(value, open)
		if !balanced { continue }
		dependency, _, _, valid := cssVarArguments(value[open+1:close])
		if valid {
			dependency, valid = decodeCSSPropertyName(dependency)
			if valid && strings.HasPrefix(dependency, "--") && len(dependency) > 2 &&
				cssCustomPropertyDependencyCycle(definitionNode, dependency, visiting, visited, depth+1) {
				delete(visiting, key)
				return true
			}
		}
	}
	delete(visiting, key)
	visited[key] = true
	return false
}

func cssCustomPropertyHasDependencyCycle(n *svgNode, name string) bool {
	return cssCustomPropertyDependencyCycle(n, name, make(map[string]bool), make(map[string]bool), 0)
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
  if ch == 34 || ch == 39 { quote = ch; out.WriteByte(ch); i++; continue }
  if ch == '/' && i+1 < len(raw) && raw[i+1] == '*' {
   end := strings.Index(raw[i+2:], "*/")
   if end < 0 { return "", fmt.Errorf("unterminated CSS comment") }
   commentEnd := i + end + 4
   // A comment between identifier characters does not create a token
   // boundary. Preserve it in the unresolved text so that removing it
   // cannot turn an identifier suffix into a standalone var() function.
   afterIdent := commentEnd < len(raw) && (isCSSIdentByte(raw[commentEnd]) || raw[commentEnd] == '\\')
   // Reuse the tokenizer's backwards boundary check: it skips the comment
   // and tests the identifier immediately before it. This is important
   // because a comment is removed for tokenization, not treated as whitespace.
   if afterIdent && cssVarFunctionHasIdentifierPrefix(raw, commentEnd) {
    out.WriteString(raw[i:commentEnd])
   }
   i = commentEnd
   continue
  }
  if open, isVar := cssVarFunctionTokenAt(raw, i); isVar {
   close, ok := cssVarFunctionEnd(raw, open)
   if !ok { return "", fmt.Errorf("malformed CSS var() function") }
   name, fallback, hasFallback, valid := cssVarArguments(raw[open+1:close])
   if !valid { return "", fmt.Errorf("invalid CSS var() argument") }
   name, valid = decodeCSSPropertyName(name)
   if !valid || !strings.HasPrefix(name, "--") || len(name) <= 2 {
    return "", fmt.Errorf("invalid CSS custom property name in var()")
   }
   replacement, exists, definitionNode := cssCustomPropertyValueWithNode(n, name)
   var resolved string
   key := ""
   if definitionNode != nil { key = fmt.Sprintf("%p:%s", definitionNode, name) }
   if exists && key != "" && !stack[key] && !cssCustomPropertyHasDependencyCycle(n, name) {
    stack[key] = true
    resolvedValue, resolveErr := resolveCSSVariablesWithStack(definitionNode, replacement, stack, depth+1)
    delete(stack, key)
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


// parseSVGNodePaintReference resolves the URL component of an SVG2 paint
// value using the referring element's XML Base and document identity. External
// and unsupported IRIs remain unresolved strings; they must never be reduced
// to a fragment ID that could accidentally alias a local paint server.
func parseSVGNodePaintReference(node *svgNode, raw string, current color.Color) (reference string, fallback color.Color, valid bool) {
	reference, fallback, valid = parseSVGPaintReference(raw, current)
	if !valid {
		return "", nil, false
	}
	target, _, ok := parseCSSURLFunction(raw)
	if !ok {
		return "", nil, false
	}
	if id := svgNodeCSSURLPaintReference(node, raw); id != "" {
		return id, fallback, true
	}
	return strings.TrimSpace(target), fallback, true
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
		{"px",1}, {"in",96}, {"cm",96/2.54}, {"mm",96/25.4}, {"pt",96.0/72.0}, {"pc",16},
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
	// Root-relative units are based on the computed root font size, including
	// custom-property substitution in the root's winning font-size declaration.
	resolved, err := resolveCSSVariables(root, value)
	if err != nil { return 16 }
	return computedFontSizeWithRoot(resolved,16,16)
}

// rootComputedFontSizeWithBudget shares the document-root cache with nested
// reference feature scans and memoizes the root's computed font-size once per
// render. The document tree is immutable during a render operation.
func rootComputedFontSizeWithBudget(n *svgNode, budget *temporarySurfaceBudget) float64 {
	root := svgDocumentRoot(n, budget)
	if root == nil { return 16 }
	if budget == nil { return rootComputedFontSize(root) }
	if budget.rootFontSizeChecked != nil && budget.rootFontSizeChecked[root] {
		return budget.rootFontSizeByDocument[root]
	}
	value, ok := styleProperty(root, "font-size")
	result := 16.0
	if ok && !strings.EqualFold(value, "initial") &&
		!strings.EqualFold(value, "inherit") && !strings.EqualFold(value, "unset") {
		if resolved, err := resolveCSSVariables(root, value); err == nil {
			result = computedFontSizeWithRoot(resolved, 16, 16)
		}
	}
	if budget.rootFontSizeByDocument == nil { budget.rootFontSizeByDocument = make(map[*svgNode]float64) }
	if budget.rootFontSizeChecked == nil { budget.rootFontSizeChecked = make(map[*svgNode]bool) }
	budget.rootFontSizeByDocument[root] = result
	budget.rootFontSizeChecked[root] = true
	return result
}

// resolveSVGClipCascade applies the shared author candidate resolver to
// SVG 1.1 clip. Invalid declarations without var() are discarded before
// cascade; values containing var() are validated after substitution. The
// presentation attribute is deliberately handled by styleFor only after the
// author candidate stream is exhausted.
// resolveSVGOpacityCascade applies post-substitution cascade rollback to
// opacity and its inherited fill/stroke variants. Syntactically invalid raw
// declarations are discarded before cascade; invalid substituted values are
// returned as unset by the shared resolver.
// resolveSVGPaintCascade applies shared post-substitution cascade rollback
// to inherited SVG fill/stroke paint values. Raw invalid paint declarations
// are discarded before cascade; invalid substituted values compute as unset.
// resolveSVGColorCascade applies post-substitution rollback to the
// inherited SVG color property. Invalid raw colors are discarded before
// cascade; invalid substituted colors compute as unset.
// resolveSVGVectorEffectCascade handles the non-inherited SVG vector-effect
// property with post-substitution rollback and presentation-hint fallback.
func resolveSVGVectorEffectCascade(n *svgNode, parent svgStyle) (string, bool) {
	if n == nil || !svg11PropertyAppliesTo(n, "vector-effect") {
		return "", false
	}
	valid := func(raw string) bool {
		value := strings.ToLower(strings.TrimSpace(raw))
		if value == "none" || value == "non-scaling-stroke" ||
			value == "inherit" || value == "initial" || value == "unset" ||
			value == "revert" || value == "revert-layer" ||
			strings.Contains(value, "var(") {
			return true
		}
		return false
	}
	candidates := cssCascadeCandidates(n, "vector-effect")
	kept := candidates[:0]
	for _, candidate := range candidates {
		if valid(candidate.value) {
			kept = append(kept, candidate)
		}
	}
	if hint, exists := n.attrs["vector-effect"]; exists && svgPresentationAttributeApplies(n, "vector-effect") && valid(hint) {
		kept = append(kept, cssCascadeCandidate{
			value: hint, layer: "\x00presentation", layerRank: -1,
		})
	}
	winner, ok := resolveCSSCascadeCandidates(kept, func(value string) (string, bool) {
		return resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, value, 0)
	})
	if !ok {
		return "", false
	}
	return winner.value, true
}

// resolveSVGStrokeCascade applies post-substitution rollback to inherited
// stroke geometry and stroke-style properties. Each property retains its own
// grammar; invalid raw declarations are filtered before cascade, while
// invalid values produced by var() compute as unset after selection.
func resolveSVGStrokeCascade(n *svgNode, key string, parent svgStyle) (string, bool) {
	if n == nil || !svg11PropertyAppliesTo(n, key) {
		return "", false
	}
	valid := func(raw string) bool {
		value := strings.TrimSpace(raw)
		keyword := strings.ToLower(value)
		switch keyword {
		case "inherit", "initial", "unset", "revert", "revert-layer":
			return true
		}
		if strings.Contains(strings.ToLower(value), "var(") {
			return true
		}
		switch key {
		case "stroke-width":
			parsed := svgStrokeLength(value, math.NaN(), parent)
			return finiteMatrixValue(parsed) && parsed >= 0
		case "stroke-dasharray":
			return keyword == "none" || len(parseDashArrayWithViewport(value, parent)) > 0
		case "stroke-dashoffset":
			return finiteMatrixValue(svgStrokeLength(value, math.NaN(), parent))
		case "stroke-linecap":
			return keyword == "butt" || keyword == "round" || keyword == "square"
		case "stroke-linejoin":
			return keyword == "miter" || keyword == "round" || keyword == "bevel" ||
				keyword == "miter-clip" || keyword == "arcs"
		case "stroke-miterlimit":
			parsed, err := strconv.ParseFloat(value, 64)
			return err == nil && finiteMatrixValue(parsed) && parsed >= 1
		default:
			return false
		}
	}
	candidates := cssCascadeCandidates(n, key)
	kept := candidates[:0]
	for _, candidate := range candidates {
		if valid(candidate.value) {
			kept = append(kept, candidate)
		}
	}
	if hint, exists := n.attrs[key]; exists && svgPresentationAttributeApplies(n, key) && valid(hint) {
		kept = append(kept, cssCascadeCandidate{
			value: hint, layer: "\x00presentation", layerRank: -1,
		})
	}
	winner, ok := resolveCSSCascadeCandidates(kept, func(value string) (string, bool) {
		return resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, value, 0)
	})
	if !ok {
		return "", false
	}
	return winner.value, true
}

func resolveSVGColorCascade(n *svgNode, parent svgStyle) (string, bool) {
	if n == nil || !svg11PropertyAppliesTo(n, "color") {
		return "", false
	}
	validColor := func(raw string) bool {
		value := strings.TrimSpace(raw)
		keyword := strings.ToLower(value)
		if keyword == "inherit" || keyword == "initial" || keyword == "unset" ||
			keyword == "revert" || keyword == "revert-layer" || keyword == "currentcolor" ||
			strings.Contains(strings.ToLower(value), "var(") {
			return true
		}
		return parseColor(value) != nil
	}
	candidates := cssCascadeCandidates(n, "color")
	kept := candidates[:0]
	for _, candidate := range candidates {
		if validColor(candidate.value) {
			kept = append(kept, candidate)
		}
	}
	if hint, exists := n.attrs["color"]; exists && svgPresentationAttributeApplies(n, "color") && validColor(hint) {
		kept = append(kept, cssCascadeCandidate{
			value: hint, layer: "\x00presentation", layerRank: -1,
		})
	}
	winner, ok := resolveCSSCascadeCandidates(kept, func(value string) (string, bool) {
		return resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, value, 0)
	})
	if !ok {
		return "", false
	}
	return winner.value, true
}

func resolveSVGPaintCascade(n *svgNode, key string, parent svgStyle, currentColor color.Color) (string, bool) {
	if n == nil || !svg11PropertyAppliesTo(n, key) {
		return "", false
	}
	validPaint := func(raw string) bool {
		if _, _, valid := parseSVGPaintReference(raw, currentColor); valid {
			return true
		}
		if svgNodeCSSURLReference(n, raw) != "" {
			return true
		}
		return parsePaintColor(raw, currentColor) != nil || strings.EqualFold(strings.TrimSpace(raw), "none")
	}
	validCandidate := func(raw string) bool {
		value := strings.TrimSpace(raw)
		keyword := strings.ToLower(value)
		if keyword == "inherit" || keyword == "initial" || keyword == "unset" ||
			keyword == "revert" || keyword == "revert-layer" ||
			keyword == "context-fill" || keyword == "context-stroke" ||
			strings.Contains(strings.ToLower(value), "var(") {
			return true
		}
		return validPaint(value)
	}
	candidates := cssCascadeCandidates(n, key)
	kept := candidates[:0]
	for _, candidate := range candidates {
		if validCandidate(candidate.value) {
			kept = append(kept, candidate)
		}
	}
	if hint, exists := n.attrs[key]; exists && svgPresentationAttributeApplies(n, key) && validCandidate(hint) {
		kept = append(kept, cssCascadeCandidate{
			value: hint, layer: "\x00presentation", layerRank: -1,
		})
	}
	winner, ok := resolveCSSCascadeCandidates(kept, func(value string) (string, bool) {
		return resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, value, 0)
	})
	if !ok {
		return "", false
	}
	return winner.value, true
}

func resolveSVGOpacityCascade(n *svgNode, key string, parent svgStyle) (string, bool) {
	if n == nil || !svg11PropertyAppliesTo(n, key) {
		return "", false
	}
	candidates := cssCascadeCandidates(n, key)
	kept := candidates[:0]
	for _, candidate := range candidates {
		raw := strings.TrimSpace(candidate.value)
		keyword := strings.ToLower(raw)
		if keyword != "inherit" && keyword != "initial" && keyword != "unset" &&
			keyword != "revert" && keyword != "revert-layer" &&
			!strings.Contains(strings.ToLower(raw), "var(") &&
			!finiteMatrixValue(parseOpacity(raw, math.NaN())) {
			continue
		}
		kept = append(kept, candidate)
	}
	// Presentation attributes are CSS hints below every author declaration.
	if hint, exists := n.attrs[key]; exists && svgPresentationAttributeApplies(n, key) {
		raw := strings.TrimSpace(hint)
		keyword := strings.ToLower(raw)
		if keyword == "inherit" || keyword == "initial" || keyword == "unset" ||
			keyword == "revert" || keyword == "revert-layer" ||
			strings.Contains(strings.ToLower(raw), "var(") ||
			finiteMatrixValue(parseOpacity(raw, math.NaN())) {
			kept = append(kept, cssCascadeCandidate{
				value: hint, layer: "\x00presentation", layerRank: -1,
			})
		}
	}
	winner, ok := resolveCSSCascadeCandidates(kept, func(value string) (string, bool) {
		return resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, value, 0)
	})
	if !ok {
		return "", false
	}
	return winner.value, true
}

// resolveSVGMaskTypeCascade keeps declaration metadata through var() substitution
// so CSS-wide revert-layer values can still roll back the correct author layer.
// mask-type is inherited; invalid-at-computed-value values behave as unset.
// resolveSVGColorInterpolationFiltersCascade retains author-layer metadata
// until var() substitution is complete, including CSS-wide rollback keywords.
func resolveSVGColorInterpolationFiltersCascade(n *svgNode, parent svgStyle) (string, bool) {
	// The filter resource root is retained as an inheritance host by the
	// renderer: existing filter-level declarations feed every primitive unless
	// a primitive overrides them. Keep that host value in the same cascade
	// resolver even though the property primarily applies to primitives.
	if n == nil || (n.name != "filter" && !svg11PropertyAppliesTo(n, "color-interpolation-filters")) {
		return "", false
	}
	valid := func(raw string) bool {
		value := strings.ToLower(strings.TrimSpace(raw))
		switch value {
		case "auto", "srgb", "linearrgb", "inherit", "initial", "unset", "revert", "revert-layer":
			return true
		}
		return strings.Contains(value, "var(")
	}
	candidates := cssCascadeCandidates(n, "color-interpolation-filters")
	kept := candidates[:0]
	for _, candidate := range candidates {
		if valid(candidate.value) {
			kept = append(kept, candidate)
		}
	}
	if hint, exists := n.attrs["color-interpolation-filters"]; exists &&
		(n.name == "filter" || svgPresentationAttributeApplies(n, "color-interpolation-filters")) && valid(hint) {
		kept = append(kept, cssCascadeCandidate{value: hint, layer: "\x00presentation", layerRank: -1})
	}
	winner, ok := resolveCSSCascadeCandidates(kept, func(raw string) (string, bool) {
		return resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, raw, 0)
	})
	if !ok {
		return "", false
	}
	value := strings.ToLower(strings.TrimSpace(winner.value))
	switch value {
	case "initial", "revert":
		return "linearRGB", true
	case "inherit", "unset":
		if parent.colorInterpolationFilters == "" {
			return "linearRGB", true
		}
		return parent.colorInterpolationFilters, true
	case "auto", "srgb", "linearrgb":
		return value, true
	default:
		if parent.colorInterpolationFilters == "" {
			return "linearRGB", true
		}
		return parent.colorInterpolationFilters, true
	}
}

func resolveSVGMaskTypeCascade(n *svgNode, parent svgStyle) (string, bool) {
	if n == nil || !svg11PropertyAppliesTo(n, "mask-type") {
		return "", false
	}
	candidates := cssCascadeCandidates(n, "mask-type")
	// mask-type is also accepted through the SVG mask resource's legacy XML
	// attribute spelling. Treat it as a presentation hint below every author
	// declaration, just like the other SVG presentation attributes.
	if hint, exists := n.attrs["mask-type"]; exists {
		value := strings.ToLower(strings.TrimSpace(hint))
		if value == "alpha" || value == "luminance" {
			candidates = append(candidates, cssCascadeCandidate{
				value: hint, layer: "\x00presentation", layerRank: -1,
			})
		}
	}
	winner, ok := resolveCSSCascadeCandidates(candidates, func(raw string) (string, bool) {
		return resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, raw, 0)
	})
	if !ok {
		return "", false
	}
	value := strings.ToLower(strings.TrimSpace(winner.value))
	switch value {
	case "initial", "revert":
		// The renderer models author declarations only; author revert reaches
		// the lower-origin initial value for this property.
		return "luminance", true
	case "inherit", "unset":
		if parent.maskType == "" {
			return "luminance", true
		}
		return parent.maskType, true
	case "alpha", "luminance":
		return value, true
	default:
		// Invalid values after substitution compute as unset. Do not revive a
		// lower-priority declaration after the winning declaration is selected.
		if parent.maskType == "" {
			return "luminance", true
		}
		return parent.maskType, true
	}
}

// computedSVGClipFromTree reconstructs the computed clip value along the
// actual DOM ancestry. It is used only as a defensive fallback for explicit
// inherit when a renderer entry point supplies an incomplete inherited style
// context (for example, a container traversed through a separately staged
// rendering path). The property remains non-inherited unless a declaration
// explicitly requests inherit.
func computedSVGClipFromTree(n *svgNode) string {
	if n == nil {
		return "auto"
	}
	var ancestors []*svgNode
	for current := n; current != nil; current = current.parent {
		ancestors = append(ancestors, current)
	}
	style := svgStyle{clip: "auto", fontSize: 16}
	for i := len(ancestors) - 1; i >= 0; i-- {
		style = styleFor(ancestors[i], style)
	}
	if strings.TrimSpace(style.clip) == "" {
		return "auto"
	}
	return style.clip
}

func resolveSVGClipCascade(n *svgNode, parent svgStyle) (string, bool) {
	if n == nil || !svg11PropertyAppliesTo(n, "clip") {
		return "", false
	}
	candidates := cssCascadeCandidates(n, "clip")
	kept := candidates[:0]
	for _, candidate := range candidates {
		raw := strings.TrimSpace(candidate.value)
		keyword := strings.ToLower(raw)
		if keyword != "inherit" && keyword != "initial" && keyword != "unset" &&
			keyword != "revert" && keyword != "revert-layer" &&
			!strings.Contains(strings.ToLower(raw), "var(") {
			if _, _, valid := parseSVG11ClipValue(raw); !valid {
				continue
			}
		}
		kept = append(kept, candidate)
	}
	// The legacy XML clip attribute is a presentation hint. It participates
	// below every author declaration, but remains available when revert-layer
	// removes the winning author layer, including an inline style declaration.
	if hint, exists := n.attrs["clip"]; exists {
		raw := strings.TrimSpace(hint)
		keyword := strings.ToLower(raw)
		if keyword == "inherit" || keyword == "initial" || keyword == "unset" ||
			keyword == "revert" || keyword == "revert-layer" ||
			strings.Contains(strings.ToLower(raw), "var(") {
			kept = append(kept, cssCascadeCandidate{value: hint, layer: "\x00presentation", layerRank: -1})
		} else if _, _, valid := parseSVG11ClipValue(raw); valid {
			kept = append(kept, cssCascadeCandidate{value: hint, layer: "\x00presentation", layerRank: -1})
		}
	}
	winner, ok := resolveCSSCascadeCandidates(kept, func(raw string) (string, bool) {
		return resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, raw, 0)
	})
	if !ok {
		return "", false
	}
	value := strings.TrimSpace(winner.value)
	switch strings.ToLower(value) {
	case "revert":
		// SVG presentation attributes are collected below stylesheet
		// declarations as the property's presentation-hint fallback. When an
		// author declaration reverts, restore that hint rather than treating
		// it as if no presentation attribute had been specified.
		if hint, exists := n.attrs["clip"]; exists && svgPresentationAttributeApplies(n, "clip") {
			resolved, valid := resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, hint, 0)
			if valid {
				resolved = strings.TrimSpace(resolved)
				if _, _, validClip := parseSVG11ClipValue(resolved); validClip {
					return resolved, true
				}
			}
		}
		return "auto", true
	case "inherit":
		// The explicit CSS-wide keyword is defined against the parent's
		// computed value. Prefer the actual DOM ancestry when available:
		// staged rendering paths can pass a style snapshot that predates the
		// parent's own non-inherited clip declaration. Reconstructing the
		// ancestor chain also preserves an intervening clip:auto/initial.
		inherited := ""
		if n.parent != nil {
			inherited = strings.TrimSpace(computedSVGClipFromTree(n.parent))
		}
		if inherited == "" {
			inherited = strings.TrimSpace(parent.clip)
		}
		if inherited == "" {
			inherited = "auto"
		}
		return inherited, true
	case "initial", "unset":
		return "auto", true
	default:
		if _, _, valid := parseSVG11ClipValue(value); valid {
			return value, true
		}
		// Invalid-at-computed-value declarations become unset. They do not
		// reveal a lower-priority author declaration or presentation hint.
		return "auto", true
	}
}


// svgComputedFontXHeight resolves the first available face that supplies the
// lowercase x glyph in the computed SVG font family chain. It shares the
// render-scoped cache and preserves the 0.5em fallback for unsupported metrics.
func svgComputedFontXHeight(s svgStyle,budget *temporarySurfaceBudget)(float64,error) {
	fallback:=s.fontSize*0.5
	if budget==nil||budget.fontProvider==nil||strings.TrimSpace(s.fontFamily)=="" {return fallback,nil}
	families,err:=parseForeignFontFamilyList(s.fontFamily);if err!=nil{return 0,err}
	weight,style,err:=normalizeForeignFontDescriptor(s.fontWeight,s.fontStyle);if err!=nil{return 0,err}
	for _,family:=range families {
		face,found,resolveErr:=budget.fontProvider.Resolve(family,weight,style)
		if resolveErr!=nil{return 0,fmt.Errorf("resolve SVG x-height font family %q: %w",family,resolveErr)}
		if !found {continue}
		if face==nil{return 0,errors.New("SVG font provider returned a nil x-height face")}
		_,glyphFound,glyphErr:=lookupForeignGlyphAtSize(face,'x',s.fontSize)
		if glyphErr!=nil{return 0,fmt.Errorf("SVG x-height glyph lookup for family %q: %w",family,glyphErr)}
		if !glyphFound {continue}
		xHeight,metricErr:=lookupForeignFontXHeightAtSize(face,s.fontSize)
		if metricErr!=nil {
			if errors.Is(metricErr,ErrUnsupportedElement){return fallback,nil}
			return 0,fmt.Errorf("SVG x-height metric for family %q: %w",family,metricErr)
		}
		return xHeight,nil
	}
	return fallback,nil
}

func styleFor(n *svgNode, parent svgStyle) svgStyle {
	return styleForWithBudget(n, parent, nil)
}

func styleForWithBudget(n *svgNode, parent svgStyle, budget *temporarySurfaceBudget) svgStyle {
	s := parent
	// opacity is a non-inherited compositing property. Group opacity is
	// applied when the group is composited, not copied into each descendant.
	s.opacity = 1
	if s.fontSize <= 0 || !finiteMatrixValue(s.fontSize) { s.fontSize = 16 }
	s.nonScalingStroke = false
	s.clip = "auto"
	property := func(key string) (string, bool) { return styleProperty(n,key) }
	if s.maskType == "" { s.maskType = "luminance" }
	if value, ok := resolveSVGClipCascade(n, parent); ok {
		s.clip = value
	} else if hint, exists := n.attrs["clip"]; exists && svgPresentationAttributeApplies(n, "clip") {
		// SVG presentation attributes are the lowest-priority fallback after
		// all author declarations (including revert-layer) are exhausted.
		if _, _, valid := parseSVG11ClipValue(hint); valid {
			s.clip = strings.TrimSpace(hint)
		}
	}
	if value, ok := resolveSVGMaskTypeCascade(n, parent); ok {
		s.maskType = value
	}
	if value, ok := property("font-size"); ok {
		if resolved, valid := resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, value, 0); valid { value = resolved } else { value = "unset" }
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "initial": s.fontSize = 16
		case "inherit", "unset": s.fontSize = parent.fontSize
		default: s.fontSize = computedFontSizeWithRoot(value, parent.fontSize, rootComputedFontSize(n))
		}
	}
	if value,ok:=property("font-family");ok {
		if resolved,valid:=resolveCSSCustomPropertiesWithFallbacks(n,parent.customPropertyFallback,value,0);valid {value=resolved} else {value="unset"}
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "initial": s.fontFamily=""
		case "inherit","unset": s.fontFamily=parent.fontFamily
		default: s.fontFamily=strings.TrimSpace(value)
		}
	}
	if value,ok:=property("font-weight");ok {
		if resolved,valid:=resolveCSSCustomPropertiesWithFallbacks(n,parent.customPropertyFallback,value,0);valid {value=resolved} else {value="unset"}
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "initial": s.fontWeight="normal"
		case "inherit","unset": s.fontWeight=parent.fontWeight
		default: s.fontWeight=strings.TrimSpace(value)
		}
	}
	if value,ok:=property("font-style");ok {
		if resolved,valid:=resolveCSSCustomPropertiesWithFallbacks(n,parent.customPropertyFallback,value,0);valid {value=resolved} else {value="unset"}
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "initial": s.fontStyle="normal"
		case "inherit","unset": s.fontStyle=parent.fontStyle
		default: s.fontStyle=strings.TrimSpace(value)
		}
	}
	s.markerStart = computedMarkerProperty(n, "marker-start", parent.markerStart, parent.customPropertyFallback)
	s.markerMid = computedMarkerProperty(n, "marker-mid", parent.markerMid, parent.customPropertyFallback)
	s.markerEnd = computedMarkerProperty(n, "marker-end", parent.markerEnd, parent.customPropertyFallback)
	if value, ok := resolveSVGColorCascade(n, parent); ok {
		switch strings.ToLower(strings.TrimSpace(value)) {
		case "initial", "revert":
			s.currentColor = color.Black
		case "inherit", "unset", "currentcolor":
			s.currentColor = parent.currentColor
		default:
			if parsed := parseColor(value); parsed != nil {
				s.currentColor = parsed
			} else {
				s.currentColor = parent.currentColor
			}
		}
	}
	if v, ok := resolveSVGPaintCascade(n, "fill", parent, s.currentColor); ok {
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
		case strings.EqualFold(v, "initial"), strings.EqualFold(v, "revert"):
			s.fill, s.fillRef = color.Black, ""
			s.fillPaintContext = false
		default:
			s.fillPaintContext = false
			if reference, fallback, valid := parseSVGNodePaintReference(n, v, s.currentColor); valid {
				s.fillRef, s.fill = reference, fallback
			} else if reference := svgNodeCSSURLReference(n, v); reference != "" {
				s.fillRef, s.fill = reference, nil
			} else if parsed := parsePaintColor(v, s.currentColor); parsed != nil || strings.EqualFold(strings.TrimSpace(v), "none") {
				s.fillRef, s.fill = "", parsed
			} else {
				// fill is inherited. A winning declaration that becomes invalid
				// after substitution computes as unset; restore the complete
				// inherited paint state, including context-paint metadata.
				s.fill, s.fillRef = parent.fill, parent.fillRef
				s.fillPaintContext, s.fillPaintBounds, s.fillPaintTransform, s.fillPaintUserTransform = parent.fillPaintContext, parent.fillPaintBounds, parent.fillPaintTransform, parent.fillPaintUserTransform
			}
		}
	}
	if v, ok := resolveSVGPaintCascade(n, "stroke", parent, s.currentColor); ok {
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
		case strings.EqualFold(v, "initial"), strings.EqualFold(v, "revert"):
			s.stroke, s.strokeRef = nil, ""
			s.strokePaintContext = false
		default:
			s.strokePaintContext = false
			if reference, fallback, valid := parseSVGNodePaintReference(n, v, s.currentColor); valid {
				s.strokeRef, s.stroke = reference, fallback
			} else if reference := svgNodeCSSURLReference(n, v); reference != "" {
				s.strokeRef, s.stroke = reference, nil
			} else if parsed := parsePaintColor(v, s.currentColor); parsed != nil || strings.EqualFold(strings.TrimSpace(v), "none") {
				s.strokeRef, s.stroke = "", parsed
			} else {
				// stroke is inherited; invalid-at-computed-value behaves as unset.
				s.stroke, s.strokeRef = parent.stroke, parent.strokeRef
				s.strokePaintContext, s.strokePaintBounds, s.strokePaintTransform, s.strokePaintUserTransform = parent.strokePaintContext, parent.strokePaintBounds, parent.strokePaintTransform, parent.strokePaintUserTransform
			}
		}
	}
	if v, ok := resolveSVGVectorEffectCascade(n, parent); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "inherit":
			s.nonScalingStroke = parent.nonScalingStroke
		case "non-scaling-stroke":
			s.nonScalingStroke = true
		default:
			s.nonScalingStroke = false
		}
	}
	if v, ok := resolveSVGStrokeCascade(n, "stroke-width", parent); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "initial", "revert":
			s.strokeWidth = 1
		case "inherit", "unset":
			s.strokeWidth = parent.strokeWidth
		default:
			parsed := svgStrokeLength(v, math.NaN(), parent)
			if finiteMatrixValue(parsed) && parsed >= 0 {
				s.strokeWidth = parsed
			} else {
				s.strokeWidth = parent.strokeWidth
			}
		}
	}
	if v, ok := resolveSVGOpacityCascade(n, "opacity", parent); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "inherit":
			s.opacity = parent.opacity
		case "initial", "unset", "revert":
			s.opacity = 1
		default:
			s.opacity = parseOpacity(v, 1)
		}
	}
	if v, ok := resolveSVGOpacityCascade(n, "fill-opacity", parent); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "initial", "revert":
			s.fillOpacity = 1
		case "inherit", "unset":
			s.fillOpacity = parent.fillOpacity
		default:
			s.fillOpacity = parseOpacity(v, parent.fillOpacity)
		}
	}
	if v, ok := resolveSVGOpacityCascade(n, "stroke-opacity", parent); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "initial", "revert":
			s.strokeOpacity = 1
		case "inherit", "unset":
			s.strokeOpacity = parent.strokeOpacity
		default:
			s.strokeOpacity = parseOpacity(v, parent.strokeOpacity)
		}
	}
	resolveProperty := func(raw string) string {
		if resolved, valid := resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, raw, 0); valid {
			return strings.TrimSpace(resolved)
		}
		// All properties handled by this helper below are inherited; an invalid
		// computed value therefore behaves as unset and inherits the parent.
		return "unset"
	}
	if v, ok := property("fill-rule"); ok {
		resolved := resolveProperty(v)
		switch strings.ToLower(resolved) {
		case "initial": s.fillRule = "nonzero"
		case "inherit", "unset": s.fillRule = parent.fillRule
		case "nonzero", "evenodd": s.fillRule = strings.ToLower(resolved)
		default: s.fillRule = parent.fillRule
		}
	}
	if v, ok := property("clip-rule"); ok {
		resolved := resolveProperty(v)
		switch strings.ToLower(resolved) {
		case "initial": s.clipRule = "nonzero"
		case "inherit", "unset": s.clipRule = parent.clipRule
		case "nonzero", "evenodd": s.clipRule = strings.ToLower(resolved)
		default: s.clipRule = parent.clipRule
		}
	}
	// In a clipping context, clip-rule controls the fill algorithm for this
	// geometry node. Keep it separate for ordinary SVG painting.
	if s.clipGeometry && s.clipRule != "" { s.fillRule = s.clipRule }
	if v, ok := resolveSVGStrokeCascade(n, "stroke-linecap", parent); ok {
		resolved := resolveProperty(v)
		switch strings.ToLower(resolved) {
		case "initial", "revert": s.lineCap = "butt"
		case "inherit", "unset": s.lineCap = parent.lineCap
		case "butt", "round", "square": s.lineCap = strings.ToLower(resolved)
		default: s.lineCap = parent.lineCap
		}
	}
	if v, ok := resolveSVGStrokeCascade(n, "stroke-linejoin", parent); ok {
		resolved := resolveProperty(v)
		switch strings.ToLower(resolved) {
		case "initial", "revert": s.lineJoin = "miter"
		case "inherit", "unset": s.lineJoin = parent.lineJoin
		case "miter", "miter-clip", "round", "bevel", "arcs": s.lineJoin = strings.ToLower(resolved)
		default: s.lineJoin = parent.lineJoin
		}
	}
	if v, ok := resolveSVGStrokeCascade(n, "stroke-miterlimit", parent); ok {
		resolved := resolveProperty(v)
		switch strings.ToLower(resolved) {
		case "initial", "revert": s.miterLimit = 4
		case "inherit", "unset": s.miterLimit = parent.miterLimit
		default:
			parsed, err := strconv.ParseFloat(strings.TrimSpace(resolved), 64)
			if err == nil && finiteMatrixValue(parsed) && parsed >= 1 { s.miterLimit = parsed } else { s.miterLimit = parent.miterLimit }
		}
	}
	if v, ok := resolveSVGStrokeCascade(n, "stroke-dasharray", parent); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "initial", "none", "revert":
			s.dashArray = nil
			s.dashArrayRaw = "none"
			s.dashArrayPathLengthScale = nil
			s.dashArrayPathLengthUnscaled = nil
		case "inherit", "unset":
			s.dashArray = append([]float64(nil), parent.dashArray...)
			s.dashArrayRaw = parent.dashArrayRaw
			s.dashArrayPathLengthScale = append([]bool(nil), parent.dashArrayPathLengthScale...)
			s.dashArrayPathLengthUnscaled = append([]float64(nil), parent.dashArrayPathLengthUnscaled...)
		default:
			parsed, scaleEntries, unscaledParts := parseDashArrayWithViewportPathLength(v, parent)
			if len(parsed) == 0 {
				s.dashArray = append([]float64(nil), parent.dashArray...)
				s.dashArrayRaw = parent.dashArrayRaw
				s.dashArrayPathLengthScale = append([]bool(nil), parent.dashArrayPathLengthScale...)
				s.dashArrayPathLengthUnscaled = append([]float64(nil), parent.dashArrayPathLengthUnscaled...)
			} else {
				s.dashArray = parsed
				s.dashArrayRaw = v
				s.dashArrayPathLengthScale = scaleEntries
				s.dashArrayPathLengthUnscaled = unscaledParts
			}
		}
	}
	if v, ok := resolveSVGStrokeCascade(n, "stroke-dashoffset", parent); ok {
		switch strings.ToLower(strings.TrimSpace(v)) {
		case "initial", "revert":
			s.dashOffset = 0
			s.dashOffsetRaw = "0"
			s.dashOffsetPathLengthScale = true
			s.dashOffsetPathLengthUnscaled = 0
		case "inherit", "unset":
			s.dashOffset = parent.dashOffset
			s.dashOffsetRaw = parent.dashOffsetRaw
			s.dashOffsetPathLengthScale = parent.dashOffsetPathLengthScale
			s.dashOffsetPathLengthUnscaled = parent.dashOffsetPathLengthUnscaled
		default:
			parsed := svgStrokeLength(v, math.NaN(), parent)
			if finiteMatrixValue(parsed) {
				s.dashOffset = parsed
				s.dashOffsetRaw = v
				_, unscaledPart, validParts := svgStrokeLengthPathLengthParts(v, parent)
				if validParts {
					s.dashOffsetPathLengthUnscaled = unscaledPart
					s.dashOffsetPathLengthScale = math.Abs(parsed-unscaledPart) > 1e-12 || !strings.Contains(v, "%")
				} else {
					s.dashOffsetPathLengthUnscaled = 0
					s.dashOffsetPathLengthScale = !strings.Contains(v, "%")
				}
 			} else {
				s.dashOffset = parent.dashOffset
				s.dashOffsetRaw = parent.dashOffsetRaw
				s.dashOffsetPathLengthScale = parent.dashOffsetPathLengthScale
				s.dashOffsetPathLengthUnscaled = parent.dashOffsetPathLengthUnscaled
			}
		}
	}
	if v, ok := property("visibility"); ok {
		resolved := resolveProperty(v)
		switch strings.ToLower(resolved) {
		case "initial": s.visibility = "visible"
		case "inherit", "unset": s.visibility = parent.visibility
		case "visible", "hidden", "collapse": s.visibility = strings.ToLower(resolved)
		default: s.visibility = parent.visibility
		}
	}
	if value, ok := resolveSVGColorInterpolationFiltersCascade(n, parent); ok {
		s.colorInterpolationFilters = value
	}
	return s
}
func nodeProperty(n *svgNode,key string) string {
	value,_:=styleProperty(n,key)
	value = strings.TrimSpace(value)
	// A computed mask value of none is the absence of a mask reference.
	// Keep nodeProperty's resource-reference contract consistent with callers
	// that treat an empty value as no mask; styleProperty remains available
	// when the authored/computed CSS keyword itself is significant.
	if strings.EqualFold(key, "mask") && strings.EqualFold(value, "none") {
		return ""
	}
	return value
}

func withOpacity(c color.Color, opacity float64) color.Color {
	if c==nil { return nil }; if opacity<0 {opacity=0}; if opacity>1 {opacity=1}
	n:=toNRGBA(c)
	n.A=uint8(float64(n.A)*opacity+0.5)
	return n
}

// toNRGBA converts a color to 8-bit NRGBA, rounding 16-bit channels directly
// (value/257) instead of the Go model's 16→8→8-bit double quantization, which
// would drop a full-range 0x80 channel to 0x7f.
func toNRGBA(c color.Color) color.NRGBA {
	if nrgba, ok := c.(color.NRGBA); ok {
		return nrgba
	}
	if nrgba64, ok := c.(color.NRGBA64); ok {
		return color.NRGBA{
			R: uint8((rgba64To8(nrgba64.R))),
			G: uint8(rgba64To8(nrgba64.G)),
			B: uint8(rgba64To8(nrgba64.B)),
			A: uint8(rgba64To8(nrgba64.A)),
		}
	}
	return color.NRGBAModel.Convert(c).(color.NRGBA)
}

func rgba64To8(v uint16) uint32 { return (uint32(v) + 128) / 257 }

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

// compositeForeignGlyphMask composites one validated glyph mask through an
// affine transform. clip, when valid, is expressed in glyph-local coordinates.
func compositeForeignGlyphMask(dst *image.RGBA, glyph foreignGlyphResult, transform matrix, clip floatBounds, paint color.Color, opacity float64) error {
	if dst == nil || paint == nil { return nil }
	if err:=validateForeignGlyphResult(glyph); err!=nil { return err }
	if !transform.finite() || !finiteMatrixValue(opacity) || opacity < 0 || opacity > 1 {
		return errors.New("invalid foreignObject glyph composite parameters")
	}
	if clip.valid && (!finiteMatrixValue(clip.minX) || !finiteMatrixValue(clip.minY) ||
		!finiteMatrixValue(clip.maxX) || !finiteMatrixValue(clip.maxY) ||
		clip.maxX <= clip.minX || clip.maxY <= clip.minY) {
		return errors.New("invalid foreignObject glyph clip bounds")
	}
	if opacity == 0 || glyph.mask == nil || glyph.bounds.Empty() { return nil }
	inverse,ok:=newAffineInverse(transform)
	if !ok { return nil }
	b:=glyph.bounds
	corners:=[4][2]float64{
		{float64(b.Min.X),float64(b.Min.Y)},
		{float64(b.Max.X),float64(b.Min.Y)},
		{float64(b.Min.X),float64(b.Max.Y)},
		{float64(b.Max.X),float64(b.Max.Y)},
	}
	minX,minY:=math.Inf(1),math.Inf(1)
	maxX,maxY:=math.Inf(-1),math.Inf(-1)
	for _,corner:=range corners {
		x,y:=transform.point(corner[0],corner[1])
		if !finiteMatrixValue(x)||!finiteMatrixValue(y) { return errors.New("foreignObject glyph transform overflow") }
		minX=math.Min(minX,x); maxX=math.Max(maxX,x)
		minY=math.Min(minY,y); maxY=math.Max(maxY,y)
	}
	x0:=int(math.Max(float64(dst.Bounds().Min.X),math.Min(float64(dst.Bounds().Max.X),math.Floor(minX))))
	y0:=int(math.Max(float64(dst.Bounds().Min.Y),math.Min(float64(dst.Bounds().Max.Y),math.Floor(minY))))
	x1:=int(math.Max(float64(dst.Bounds().Min.X),math.Min(float64(dst.Bounds().Max.X),math.Ceil(maxX))))
	y1:=int(math.Max(float64(dst.Bounds().Min.Y),math.Min(float64(dst.Bounds().Max.Y),math.Ceil(maxY))))
	bounds:=image.Rect(x0,y0,x1,y1)
	if bounds.Empty() { return nil }
	paintColor:=toNRGBA(paint)
	for y:=bounds.Min.Y;y<bounds.Max.Y;y++ {
		for x:=bounds.Min.X;x<bounds.Max.X;x++ {
			localX,localY,valid:=inverse.point(transform,float64(x)+0.5,float64(y)+0.5)
			if !valid { continue }
			if localX<float64(b.Min.X)||localX>=float64(b.Max.X)||localY<float64(b.Min.Y)||localY>=float64(b.Max.Y) { continue }
			if clip.valid && (localX<clip.minX||localX>=clip.maxX||localY<clip.minY||localY>=clip.maxY) { continue }
			sampleX,sampleY:=int(math.Floor(localX)),int(math.Floor(localY))
			coverage:=float64(glyph.mask.AlphaAt(sampleX,sampleY).A)/255*opacity
			if coverage<=0 { continue }
			blendCoverage(dst,x,y,paintColor,coverage)
		}
	}
	return nil
}

func blendCoverage(dst *image.RGBA,x,y int,c color.Color,coverage float64) {
	if c==nil||coverage<=0||!image.Pt(x,y).In(dst.Bounds()){return}
	n:=toNRGBA(c)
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

func fillSubpaths(dst *image.RGBA, paths [][]image.Point, c color.Color, rule string) {
	if c == nil {
		return
	}
	minX, minY := dst.Bounds().Max.X, dst.Bounds().Max.Y
	maxX, maxY := dst.Bounds().Min.X-1, dst.Bounds().Min.Y-1
	for _, pts := range paths {
		for _, p := range pts {
			if p.X < minX { minX = p.X }
			if p.X > maxX { maxX = p.X }
			if p.Y < minY { minY = p.Y }
			if p.Y > maxY { maxY = p.Y }
		}
	}
	minX = max(minX, dst.Bounds().Min.X)
	maxX = min(maxX, dst.Bounds().Max.X-1)
	minY = max(minY, dst.Bounds().Min.Y)
	maxY = min(maxY, dst.Bounds().Max.Y-1)
	const samples = 4
	const total = samples * samples
	for y := minY; y <= maxY; y++ {
		for x := minX; x <= maxX; x++ {
			hits := 0
			for sy := 0; sy < samples; sy++ {
				py := float64(y) + (float64(sy)+0.5)/samples
				for sx := 0; sx < samples; sx++ {
					px := float64(x) + (float64(sx)+0.5)/samples
					winding, crossings := 0, 0
					for _, pts := range paths {
						if len(pts) < 2 { continue }
						for i, a := range pts {
							b := pts[(i+1)%len(pts)]
							ay, by := float64(a.Y), float64(b.Y)
							if (ay > py) == (by > py) { continue }
							ix := float64(a.X) + (py-ay)*float64(b.X-a.X)/(by-ay)
							if ix > px {
								crossings++
								if by > ay { winding++ } else { winding-- }
							}
						}
					}
					inside := winding != 0
					if rule == "evenodd" { inside = crossings%2 == 1 }
					if inside { hits++ }
				}
			}
			if hits > 0 { blendCoverage(dst, x, y, c, float64(hits)/total) }
		}
	}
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

// normalizedSVGViewportDiagonal is the SVG normalized diagonal used by
// length-percentage stroke properties: hypot(width, height) / sqrt(2).
func normalizedSVGViewportDiagonal(width, height float64) float64 {
	if !finiteMatrixValue(width) || !finiteMatrixValue(height) || width < 0 || height < 0 {
		return 0
	}
	return math.Hypot(width, height) / math.Sqrt2
}

// svgStrokeLength resolves a stroke length-percentage in the current SVG
// user-space viewport. The normalized diagonal is the percentage basis for
// stroke-width, stroke-dasharray, and stroke-dashoffset.
func svgStrokeLength(raw string, fallback float64, parent svgStyle) float64 {
	if parent.viewportDiagonal <= 0 || !finiteMatrixValue(parent.viewportDiagonal) {
		// Absolute/font-relative lengths remain meaningful without a viewport;
		// a percentage or viewport-dependent math expression does not.
		lower := strings.ToLower(strings.TrimSpace(raw))
		if strings.Contains(lower, "%") || strings.HasPrefix(lower, "calc(") ||
			strings.HasPrefix(lower, "min(") || strings.HasPrefix(lower, "max(") ||
			strings.HasPrefix(lower, "clamp(") {
			return fallback
		}
		rootFontSize := parent.rootFontSize
		if rootFontSize <= 0 { rootFontSize = 16 }
		return svgViewportLength(raw, fallback, 0, parent.fontSize, rootFontSize, parent.xHeight)
	}
	rootFontSize := parent.rootFontSize
	if rootFontSize <= 0 { rootFontSize = 16 }
	return svgViewportLength(raw, fallback, parent.viewportDiagonal, parent.fontSize, rootFontSize, parent.xHeight)
}



// svgReResolveInheritedDashArray recalculates retained percentage-bearing dash
// components after an SVG element establishes a new descendant viewport.
func svgReResolveInheritedDashArray(style *svgStyle) {
	if style == nil || style.dashArrayRaw == "" || !strings.Contains(style.dashArrayRaw, "%") {
		return
	}
	values, scaleEntries, unscaledParts := parseDashArrayWithViewportPathLength(style.dashArrayRaw, *style)
	if len(values) == 0 {
		return
	}
	style.dashArray = values
	style.dashArrayPathLengthScale = scaleEntries
	style.dashArrayPathLengthUnscaled = unscaledParts
}

// svgReResolveInheritedDashOffset recalculates a retained percentage-bearing
// computed value when an SVG element establishes a new descendant viewport.
func svgReResolveInheritedDashOffset(style *svgStyle) {
	if style == nil || style.dashOffsetRaw == "" || !strings.Contains(style.dashOffsetRaw, "%") {
		return
	}
	parsed := svgStrokeLength(style.dashOffsetRaw, math.NaN(), *style)
	if !finiteMatrixValue(parsed) {
		return
	}
	style.dashOffset = parsed
	_, unscaled, valid := svgStrokeLengthPathLengthParts(style.dashOffsetRaw, *style)
	if valid {
		style.dashOffsetPathLengthUnscaled = unscaled
		style.dashOffsetPathLengthScale = math.Abs(parsed-unscaled) > 1e-12
	} else {
		style.dashOffsetPathLengthUnscaled = 0
		style.dashOffsetPathLengthScale = false
	}
}

// parseDashArrayWithViewport parses the SVG dash list while retaining CSS
// length-percentage components (including whitespace inside calc()).

// svgStrokeLengthPathLengthParts resolves a dash length and separates the
// percentage-derived portion that pathLength must not calibrate. CSS math
// expressions retain the selected branch's percentage coefficient so the
// split remains exact at min()/max()/clamp() transition points.
func svgStrokeLengthPathLengthParts(raw string, parent svgStyle) (value, unscaled float64, valid bool) {
	value = svgStrokeLength(raw, math.NaN(), parent)
	if !finiteMatrixValue(value) {
		return 0, 0, false
	}
	if !strings.Contains(raw, "%") {
		return value, 0, true
	}
	lower := strings.ToLower(strings.TrimSpace(raw))
	isMathExpression := strings.HasPrefix(lower, "calc(") ||
		strings.HasPrefix(lower, "min(") || strings.HasPrefix(lower, "max(") ||
		strings.HasPrefix(lower, "clamp(")
	if !isMathExpression {
		return value, value, true
	}
	fontSize, rootFontSize := parent.fontSize, parent.rootFontSize
	if fontSize <= 0 {
		fontSize = 16
	}
	if rootFontSize <= 0 {
		rootFontSize = 16
	}
	reference := parent.viewportDiagonal
	if !finiteMatrixValue(reference) || reference <= 0 {
		return value, 0, true
	}
	percentagePart, ok := svgCSSMathLengthPercentagePart(raw, reference, fontSize, rootFontSize, parent.xHeight)
	if !ok || !finiteMatrixValue(percentagePart) {
		return value, value, true
	}
	return value, percentagePart, true
}

func parseDashArrayWithViewport(raw string, parent svgStyle) []float64 {
	values, _, _ := parseDashArrayWithViewportPathLength(raw, parent)
	return values
}

// parseDashArrayWithViewportPathLength also records which entries are subject
// to pathLength calibration. A percentage contribution is viewport-relative
// and must remain unchanged by pathLength.
func parseDashArrayWithViewportPathLength(raw string, parent svgStyle) ([]float64, []bool, []float64) {
	raw = strings.TrimSpace(raw)
	if raw == "" || strings.EqualFold(raw, "none") { return nil, nil, nil }
	values := make([]float64, 0, min(len(raw)/2+1, maxSVGDashArrayValues))
	scaleEntries := make([]bool, 0, cap(values))
	unscaledParts := make([]float64, 0, cap(values))
	start, depth := 0, 0
	flush := func(end int) bool {
		component := strings.TrimSpace(raw[start:end])
		if component == "" || len(values) >= maxSVGDashArrayValues { return false }
		value, unscaledPart, valid := svgStrokeLengthPathLengthParts(component, parent)
		if !valid || value < 0 { return false }
		values = append(values, value)
		scaleEntries = append(scaleEntries, math.Abs(value-unscaledPart) > 1e-12 || !strings.Contains(component, "%"))
		unscaledParts = append(unscaledParts, unscaledPart)
		return true
	}
	for i := 0; i < len(raw); i++ {
		switch raw[i] {
		case '(':
			depth++
		case ')':
			depth--
			if depth < 0 { return nil, nil, nil }
		case ',', ' ', '\t', '\n', '\r', '\f':
			if depth == 0 {
				if !flush(i) { return nil, nil, nil }
				start = i + 1
				for start < len(raw) && (raw[start] == ',' || raw[start] == ' ' || raw[start] == '\t' || raw[start] == '\n' || raw[start] == '\r' || raw[start] == '\f') { start++ }
				i = start - 1
			}
		}
	}
	if depth != 0 || !flush(len(raw)) || len(values) == 0 { return nil, nil, nil }
	sum := 0.0
	for _, value := range values { sum += value; if !finiteMatrixValue(sum) { return nil, nil, nil } }
	// A valid all-zero list is not an invalid declaration: SVG defines it
	// as an undashed solid stroke. Keep the zero entries so cascade validation
	// accepts it and splitDashRuns can apply the solid-path rule.
	if sum < 0 { return nil, nil, nil }
	if len(values)%2 == 1 {
		values = append(values, values...)
		scaleEntries = append(scaleEntries, scaleEntries...)
		unscaledParts = append(unscaledParts, unscaledParts...)
	}
	return values, scaleEntries, unscaledParts
}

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
	points, ok := parseSVGPointList(raw)
	if !ok {
		return nil
	}
	return points
}

// parseSVGPointList parses the SVG 1.1 points grammar as coordinate pairs.
// Unlike path data, each coordinate pair requires comma-wsp between x and y;
// signs alone do not delimit adjacent point coordinates. Malformed input is
// rejected as a whole so callers never render a silently truncated point list.
func parseSVGPointList(raw string) ([]pathPoint, bool) {
	skipWhitespace := func(i int) int {
		for i < len(raw) && (raw[i] == ' ' || raw[i] == '\n' || raw[i] == '\r' || raw[i] == '\t') {
			i++
		}
		return i
	}
	parseNumber := func(i int) (float64, int, bool) {
		start := i
		if i < len(raw) && (raw[i] == '+' || raw[i] == '-') {
			i++
		}
		digits := 0
		for i < len(raw) && raw[i] >= '0' && raw[i] <= '9' {
			i++
			digits++
		}
		if i < len(raw) && raw[i] == '.' {
			i++
			for i < len(raw) && raw[i] >= '0' && raw[i] <= '9' {
				i++
				digits++
			}
		}
		if digits == 0 {
			return 0, start, false
		}
		if i < len(raw) && (raw[i] == 'e' || raw[i] == 'E') {
			i++
			if i < len(raw) && (raw[i] == '+' || raw[i] == '-') {
				i++
			}
			exponentStart := i
			for i < len(raw) && raw[i] >= '0' && raw[i] <= '9' {
				i++
			}
			if exponentStart == i {
				return 0, start, false
			}
		}
		value, err := strconv.ParseFloat(raw[start:i], 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return 0, start, false
		}
		return value, i, true
	}
	consumeSeparator := func(i int) (int, bool) {
		start := i
		i = skipWhitespace(i)
		hadWhitespace := i > start
		if i < len(raw) && raw[i] == ',' {
			i++
			return skipWhitespace(i), true
		}
		return i, hadWhitespace
	}

	i := skipWhitespace(0)
	if i == len(raw) {
		return nil, true
	}
	points := make([]pathPoint, 0, 8)
	for {
		x, next, ok := parseNumber(i)
		if !ok {
			return nil, false
		}
		i, ok = consumeSeparator(next)
		if !ok || i >= len(raw) {
			return nil, false
		}
		y, next, ok := parseNumber(i)
		if !ok {
			return nil, false
		}
		if len(points) >= maxSVGPathPoints {
			return nil, false
		}
		points = append(points, pathPoint{x: x, y: y})
		if next == len(raw) {
			return points, true
		}
		i, ok = consumeSeparator(next)
		if !ok || i >= len(raw) {
			return nil, false
		}
	}
}

func adaptiveEllipseSegments(rx, ry float64, m matrix) int {
	return adaptiveEllipseSegmentsWithTolerance(rx, ry, m, 0.25)
}

// adaptiveEllipseSegmentsWithTolerance bounds the transformed ellipse
// polygon's maximum sagitta in output pixels. pathLength uses a tighter
// tolerance than raster fill so dash calibration is not dominated by coarse
// display tessellation.
func adaptiveEllipseSegmentsWithTolerance(rx, ry float64, m matrix, tolerance float64) int {
	if tolerance <= 0 || math.IsNaN(tolerance) || math.IsInf(tolerance, 0) {
		tolerance = 0.25
	}
	radius := math.Max(math.Abs(rx), math.Abs(ry)) * matrixMaxScale(m)
	// An overflowed transformed radius is not a meaningful finite ellipse
	// scale. Fall back to the minimum tessellation rather than allocating the
	// maximum number of segments for invalid geometry.
	if math.IsNaN(radius) || math.IsInf(radius, 0) {
		return 12
	}
	if radius <= tolerance {
		return 12
	}
	angle := math.Acos(math.Max(-1, math.Min(1, 1-tolerance/radius)))
	if angle <= 0 || math.IsNaN(angle) {
		return 4096
	}
	required := math.Ceil(math.Pi / angle)
	// Compare in floating-point space before converting to int: extreme but
	// finite radii can require more segments than the platform int can hold.
	if math.IsInf(required, 0) || required >= 4096 {
		return 4096
	}
	return max(12, int(required))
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

// pathTangentAtPoint returns the forward path direction at a dash event.
// At a vertex it prefers the following non-zero segment; at the final endpoint
// it falls back to the preceding segment.
// pathTangentAtPointAfter resolves a point occurrence at or after minDistance
// along the original subpath. Carrying path distance disambiguates repeated
// coordinates at self-intersections and closed-path seams.
func pathTangentAtPointAfter(path []pathPoint, point pathPoint, minDistance float64) (pathPoint, float64, bool) {
	var fallback pathPoint
	fallbackDistance := 0.0
	hasFallback := false
	distance := 0.0
	for i := 0; i+1 < len(path); i++ {
		a, b := path[i], path[i+1]
		dx, dy := b.x-a.x, b.y-a.y
		length := math.Hypot(dx, dy)
		if length == 0 || math.IsInf(length, 0) || math.IsNaN(length) {
			continue
		}
		ux, uy := dx/length, dy/length
		relX, relY := point.x-a.x, point.y-a.y
		along := relX*ux + relY*uy
		if math.IsNaN(along) || math.IsInf(along, 0) {
			distance += length
			continue
		}
		t := along / length
		if t < 0 || t > 1 {
			distance += length
			continue
		}
		px, py := a.x+ux*along, a.y+uy*along
		scale := math.Max(1, math.Max(math.Abs(point.x), math.Abs(point.y)))
		if math.Hypot(px-point.x, py-point.y) > 1e-10*scale {
			distance += length
			continue
		}
		position := distance + along
		distanceTolerance := 1e-10 * math.Max(1, math.Abs(position))
		if position+distanceTolerance < minDistance {
			distance += length
			continue
		}
		direction := pathPoint{ux, uy}
		if t < 1-1e-10 {
			return direction, position, true
		}
		fallback, fallbackDistance, hasFallback = direction, position, true
		distance += length
	}
	if hasFallback {
		return fallback, fallbackDistance, true
	}
	return pathPoint{}, 0, false
}

func pathTangentAtPoint(path []pathPoint, point pathPoint) (pathPoint, bool) {
	tangent, _, ok := pathTangentAtPointAfter(path, point, 0)
	return tangent, ok
}

// affineStrokeZeroLengthDashCap paints a zero-length dash using the tangent
// of the original path instead of an arbitrary positive-X tangent.
func pathTangentAtDistance(path []pathPoint, target float64) pathPoint {
	var first, last pathPoint
	total := 0.0
	for i := 0; i+1 < len(path); i++ {
		dx, dy := path[i+1].x-path[i].x, path[i+1].y-path[i].y
		length := math.Hypot(dx, dy)
		if length == 0 || math.IsNaN(length) || math.IsInf(length, 0) { continue }
		direction := pathPoint{dx/length, dy/length}
		if total == 0 { first = direction }
		last = direction
		if target < total+length { return direction }
		total += length
	}
	if target >= total { return last }
	return first
}

func affineStrokeZeroLengthDashCap(dst *image.RGBA, point pathPoint, sourcePath []pathPoint, pathDistance float64, sample func(float64, float64) color.Color, width float64, style svgStyle, m matrix) {
	if dst == nil || sample == nil || width <= 0 || style.lineCap == "butt" { return }
	tangent := pathTangentAtDistance(sourcePath, pathDistance)
	r := width / 2
	var polygon []pathPoint
	switch style.lineCap {
	case "round":
		polygon = ellipseFloatPolygon(point.x, point.y, r, r, identity(), adaptiveEllipseSegments(r, r, m))
	case "square":
		nx, ny := -tangent.y, tangent.x
		polygon = []pathPoint{
			{point.x-r*tangent.x-r*nx, point.y-r*tangent.y-r*ny},
			{point.x+r*tangent.x-r*nx, point.y+r*tangent.y-r*ny},
			{point.x+r*tangent.x+r*nx, point.y+r*tangent.y+r*ny},
			{point.x-r*tangent.x+r*nx, point.y-r*tangent.y+r*ny},
		}
	default:
		return
	}
	fillFloatPolygonUnionPaint(dst, [][]pathPoint{transformFloatPoints(polygon, m)}, sample)
	return
}

func affineStrokePolygon(dst *image.RGBA, pts []pathPoint, closed bool, col color.Color, width float64, style svgStyle, m matrix) {
 if col==nil || width<=0 || len(pts)<2 { return }
 if len(style.dashArray)>0 {
  runs:=splitDashRunsDetailed(pts,closed,style.dashArray,style.dashOffset)
  solid:=style; solid.dashArray=nil; solid.dashOffset=0
  sample:=func(_, _ float64) color.Color { return col }
  for _,run:=range runs {
   if len(run.points)==2 && run.points[0]==run.points[1] {
    affineStrokeZeroLengthDashCap(dst,run.points[0],pts,run.startDistance,sample,width,solid,m)
    continue
   }
   runClosed:=closed&&len(runs)==1&&len(run.points)>2&&run.points[0]==run.points[len(run.points)-1]
   affineStrokeSolid(dst,run.points,runClosed,sample,width,solid,m)
  }
  return
 }
 affineStrokeSolid(dst,pts,closed,func(_, _ float64) color.Color { return col },width,style,m)
}

func affineStrokePaintPolygon(dst *image.RGBA, pts []pathPoint, closed bool, paint svgPaint, bounds floatBounds, opacity,width float64, style svgStyle, m matrix) {
	if paint==nil || width<=0 || len(pts)==0 || (len(pts)<2 && !closed) { return }
	paintBounds := bounds
	paintTransform := m
	if svgPaintUsesUserSpace(paint) {
		// context-stroke owns a captured user-space frame; use it instead of
		// the current path's independent raster CTM.
		if style.strokePaintContext {
			paintTransform = style.strokePaintUserTransform
		} else if style.paintUserTransformSet {
			paintTransform = style.paintUserTransform
		}
		if style.paintUserBoundsTransformSet {
			var ok bool
			paintBounds, ok = transformFloatBounds(bounds, style.paintUserBoundsTransform)
			if !ok {
				return
			}
		}
	}
	sample:=func(x,y float64) color.Color {
		if style.paintUserSampleTransformSet && svgPaintNeedsDeviceSampleCoordinates(paint) {
			x, y = style.paintUserSampleTransform.point(x, y)
		}
		return withOpacity(paint.colorAt(x,y,paintBounds,paintTransform),opacity)
	}
	if style.nonScalingStroke {
		hostPoints:=transformFloatPoints(pts,m)
		hostStyle:=style
		if len(hostStyle.dashArray)>0 {
			runs:=splitDashRunsDetailed(hostPoints,closed,hostStyle.dashArray,hostStyle.dashOffset)
			hostStyle.dashArray=nil
			hostStyle.dashOffset=0
			for _,run:=range runs {
				if len(run.points)==2 && run.points[0]==run.points[1] {
					affineStrokeZeroLengthDashCap(dst,run.points[0],hostPoints,run.startDistance,sample,width,hostStyle,identity())
					continue
				}
				runClosed:=closed&&len(runs)==1&&len(run.points)>2&&run.points[0]==run.points[len(run.points)-1]
				affineStrokeSolid(dst,run.points,runClosed,sample,width,hostStyle,identity())
			}
			return
		}
		affineStrokeSolid(dst,hostPoints,closed,sample,width,hostStyle,identity())
		return
	}
	if len(style.dashArray)>0 {
		runs:=splitDashRunsDetailed(pts,closed,style.dashArray,style.dashOffset)
		solid:=style;solid.dashArray=nil;solid.dashOffset=0
		for _,run:=range runs {
			if len(run.points)==2 && run.points[0]==run.points[1] {
				affineStrokeZeroLengthDashCap(dst,run.points[0],pts,run.startDistance,sample,width,solid,m)
				continue
			}
			runClosed:=closed&&len(runs)==1&&len(run.points)>2&&run.points[0]==run.points[len(run.points)-1]
			affineStrokeSolid(dst,run.points,runClosed,sample,width,solid,m)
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

type dashRun struct {
	points []pathPoint
	startDistance float64
	endDistance float64
}

func splitDashRuns(pts []pathPoint, closed bool, pattern []float64, offset float64) [][]pathPoint {
	detailed := splitDashRunsDetailed(pts, closed, pattern, offset)
	runs := make([][]pathPoint, len(detailed))
	for i := range detailed { runs[i] = detailed[i].points }
	return runs
}

func splitDashRunsDetailed(pts []pathPoint,closed bool,pattern []float64,offset float64) []dashRun {
 if len(pts)<2||len(pattern)==0||math.IsNaN(offset)||math.IsInf(offset,0){return nil}
 for _, p := range pts {
  if math.IsNaN(p.x)||math.IsInf(p.x,0)||math.IsNaN(p.y)||math.IsInf(p.y,0){return nil}
 }
 dash:=append([]float64(nil),pattern...)
 if len(dash)%2==1{dash=append(dash,pattern...)}
 total:=0.0
 for _,v:=range dash{
  if v<0||math.IsNaN(v)||math.IsInf(v,-1){return nil}
  total+=v
  if math.IsNaN(total){return nil}
 }
 path:=append([]pathPoint(nil),pts...)
 if closed&&path[0]!=path[len(path)-1]{path=append(path,path[0])}
 // SVG defines an all-zero dash pattern as an undashed (solid) stroke.
 if total<=0{return []dashRun{{points:path}}}
 phase := 0.0
 if math.IsInf(total, 1) {
  phase = offset
  if phase < 0 { phase = 0 }
 } else {
  phase = math.Mod(offset, total)
  if phase < 0 { phase += total }
 }
 // Select the first dash entry whose cumulative end is at or beyond the
 // offset. Equality is significant: ending exactly at an on-entry produces
 // a zero-length dash at the subpath origin, which round/square caps can paint.
 idx:=0
 cumulative:=0.0
 remain:=0.0
 for i,value:=range dash {
  cumulative+=value
  if cumulative>=phase {
   idx=i
   remain=cumulative-phase
   break
  }
 }
 on:=idx%2==0
 // A zero-length subpath still has a dash position at distance zero.
 // Preserve that zero-length dash when the initial phase is in an on entry;
 // affineStrokeSolid applies the appropriate round/square cap (butt paints none).
 allPathZero:=true
 for i:=1;i<len(path);i++{if path[i]!=path[0]{allPathZero=false;break}}
 if allPathZero{
  if on{return []dashRun{{points:[]pathPoint{path[0],path[0]}}}}
  return nil
 }
 var runs []dashRun;var current []pathPoint;currentStartDistance:=0.0;pathDistance:=0.0
 segments := 0
 // Advance exactly one entry at a time: zero-length dash entries are
 // observable with round/square caps and must not be silently discarded.
 advance:=func(){idx=(idx+1)%len(dash);remain=dash[idx];on=idx%2==0}
 for i:=0;i+1<len(path);i++{
  a,b:=path[i],path[i+1];dx,dy:=b.x-a.x,b.y-a.y
  if math.IsInf(dx, 0) || math.IsInf(dy, 0) || math.IsNaN(dx) || math.IsNaN(dy) {
			return nil
		}
		length := math.Hypot(dx, dy)
		if math.IsNaN(length) || math.IsInf(length, 0) {
			return nil
		}
		if length == 0 {
			continue
		}
		segmentDistance:=pathDistance
		pos := 0.0
  for pos<length{
   if remain<=0{
    // Only a zero-length entry or an exact initial phase boundary reaches
    // this branch. Positive entries are advanced immediately when consumed.
    if on&&remain==0{
     at:=a
     if pos>0{t:=pos/length;at=pathPoint{a.x+dx*t,a.y+dy*t}}
     // A zero-length dash is a separate cap event, even when adjacent to
     // another dash through a zero-length gap.
     runs=append(runs,dashRun{points:[]pathPoint{at,at},startDistance:segmentDistance+pos,endDistance:segmentDistance+pos})
    }
    advance()
    continue
   }
   segments++
   if segments>maxSVGDashSegments{return nil}
   step := math.Min(remain, length-pos)
			nextPos := pos + step
   // Floating-point addition can stop advancing when a tiny dash is applied
   // to a path whose accumulated distance is much larger. Reject instead of
   // spinning forever or allocating an unbounded number of dash fragments.
   if !(nextPos>pos){return nil}
   t0,t1:=pos/length,nextPos/length
   p0:=a
   if pos>0{p0=pathPoint{a.x+dx*t0,a.y+dy*t0}}
   p1:=b
   if nextPos<length{p1=pathPoint{a.x+dx*t1,a.y+dy*t1}}
   if on{if len(current)==0{currentStartDistance=segmentDistance+pos;current=[]pathPoint{p0}} else if current[len(current)-1] != p0{current=append(current,p0)};current=append(current,p1)}
   pos=nextPos
   remain-=step
   if remain<=0{
    // End the current positive dash before moving to the next pattern entry.
    // This prevents an exhausted on-entry from being mistaken for a new
    // zero-length dash at the next path segment.
    if on&&len(current)>1{runs=append(runs,dashRun{points:current,startDistance:currentStartDistance,endDistance:segmentDistance+nextPos})}
    if on{current=nil}
    advance()
   }
  }
  pathDistance+=length
  if math.IsInf(pathDistance,0)||math.IsNaN(pathDistance){return nil}
 }
 if on&&len(current)>1{runs=append(runs,dashRun{points:current,startDistance:currentStartDistance,endDistance:pathDistance})}
 // Keep dash intervals separate at the closed-path seam. SVG 2 computes
 // each dash interval independently and applies its own start/end caps;
 // coincident endpoints do not turn two intervals into one joined dash.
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

func fillShape(dst *image.RGBA, paths [][]pathPoint, s svgStyle, m matrix, gradients map[string]*svgGradient, patterns map[string]*svgPattern, bounds floatBounds, budget *temporarySurfaceBudget) error {
	if !bounds.usable() { return nil }
	mapped := make([][]pathPoint, len(paths))
	for i, path := range paths { mapped[i] = transformFloatPoints(path, m) }
	paint := resolveSVGPaint(s, gradients, patterns)
	if paint == nil { return nil }
	sampleTransform := m
	paintBounds := bounds
	if svgPaintUsesUserSpace(paint) {
		// context-fill owns a captured user-space frame. Nested <use>
		// instances advance this frame independently of the tile raster CTM.
		if s.fillPaintContext {
			sampleTransform = s.fillPaintUserTransform
		} else if s.paintUserTransformSet {
			sampleTransform = s.paintUserTransform
		}
		if s.paintUserBoundsTransformSet {
			var ok bool
			paintBounds, ok = transformFloatBounds(bounds, s.paintUserBoundsTransform)
			if !ok {
				return fmt.Errorf("%w: invalid nested Pattern paint bounds", ErrUnsupportedTransform)
			}
		}
	}
	sampleInDeviceSpace := s.paintUserSampleTransformSet && svgPaintNeedsDeviceSampleCoordinates(paint)
	opacity := s.opacity * s.fillOpacity
	var failureGeneration uint64
	if budget != nil { failureGeneration = budget.patternContextFailureGeneration }
	samplePaint := func(x, y float64) (color.Color, error) {
		if sampleInDeviceSpace {
			x, y = s.paintUserSampleTransform.point(x, y)
		}
		c := paint.colorAt(x, y, paintBounds, sampleTransform)
		if budget != nil && budget.patternContextFailureGeneration != failureGeneration &&
			budget.patternContextFailureErr != nil && budget.patternContextFailureErrGeneration > failureGeneration {
			// A depth overflow discovered while building a nested Pattern must
			// fail that enclosing tile so it cannot publish partial pixels.
			// Once the outermost Pattern lookup has unwound, however, the
			// invalid paint server contributes transparent paint only; do not
			// abort the document traversal and suppress independent siblings.
			if budget.patternContextFailureErr == ErrDocumentTooComplex &&
				(budget.patternContexts == nil || len(budget.patternContexts.buildingDefinitions) == 0) {
				return withOpacity(c, opacity), nil
			}
			return nil, budget.patternContextFailureErr
		}
		return withOpacity(c, opacity), nil
	}
	if s.clipGeometry {
		return rasterizeFloatPaintWithError(dst, mapped, s.fillRule, samplePaint)
	}
	return rasterizeFloatPaintWithError(dst, mapped, s.fillRule, samplePaint)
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
	if !b.finite() { return math.NaN() }
	return b.maxY - b.minY
}

 
// transformFloatBounds maps all four corners of a finite geometry box and
// returns its axis-aligned bounds in the destination user-space frame.
func transformFloatBounds(bounds floatBounds, transform matrix) (floatBounds, bool) {
	if !bounds.usable() || !transform.finite() {
		return floatBounds{}, false
	}
	var result floatBounds
	for _, point := range [][2]float64{
		{bounds.minX, bounds.minY}, {bounds.maxX, bounds.minY},
		{bounds.maxX, bounds.maxY}, {bounds.minX, bounds.maxY},
	} {
		x, y := transform.point(point[0], point[1])
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) {
			return floatBounds{}, false
		}
		result.addPoint(x, y)
	}
	return result, result.usable()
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
	if !other.finite() {
		return fmt.Errorf("%w: invalid source geometry bounds", ErrUnsupportedTransform)
	}
	if !m.finite() {
		return fmt.Errorf("%w: non-finite geometry bounds transform", ErrUnsupportedTransform)
	}
	// Accumulate into a temporary rectangle so a failed corner transform
	// cannot leave the receiver partially updated.
	var transformed floatBounds
	for _, point := range [][2]float64{{other.minX, other.minY}, {other.maxX, other.minY}, {other.maxX, other.maxY}, {other.minX, other.maxY}} {
		x, y := m.point(point[0], point[1])
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) {
			return fmt.Errorf("%w: geometry bounds transform overflow", ErrUnsupportedTransform)
		}
		transformed.addPoint(x, y)
	}
	if !transformed.finite() {
		return fmt.Errorf("%w: invalid transformed geometry bounds", ErrUnsupportedTransform)
	}
	b.addPoint(transformed.minX, transformed.minY)
	b.addPoint(transformed.maxX, transformed.maxY)
	return nil
}

func (b *floatBounds) addBounds(other floatBounds,m matrix) {
	if !other.valid{return}
	for _,p:=range [][2]float64{{other.minX,other.minY},{other.maxX,other.minY},{other.maxX,other.maxY},{other.minX,other.maxY}} {x,y:=m.point(p[0],p[1]);b.addPoint(x,y)}
}

// svgTransformStrokeBounds expands local geometry for an ordinary stroke,
// then maps the complete padded rectangle through the element's affine
// transform. Padding is applied before the transform because stroke width is
// expressed in the element's local user coordinate system.
func svgTransformStrokeBounds(bounds floatBounds, padding float64, transform matrix) (floatBounds, error) {
	padded, ok := svgExpandFloatBoundsForStroke(bounds, padding)
	if !ok {
		return floatBounds{}, fmt.Errorf("%w: invalid local stroke bounds", ErrUnsupportedTransform)
	}
	var transformed floatBounds
	if err := transformed.addBoundsChecked(padded, transform); err != nil {
		return floatBounds{}, err
	}
	return transformed, nil
}

// svgNodeTransformStrokeBounds combines the node's computed ordinary-stroke
// extent with its own transform. Unsupported paint extents (markers and
// non-scaling strokes) deliberately fail closed instead of returning geometry
// bounds that could clip visible paint.
func svgNodeTransformStrokeBounds(n *svgNode, parent svgStyle, geometry floatBounds) (floatBounds, error) {
	padding, ok := svgStrokeBoundsExpansion(n, parent)
	if !ok {
		return floatBounds{}, fmt.Errorf("%w: unsupported stroke paint bounds", ErrUnsupportedTransform)
	}
	transform, err := nodeTransform(n)
	if err != nil {
		return floatBounds{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
	}
	return svgTransformStrokeBounds(geometry, padding, transform)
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

type svgBoundsOptions struct {
	parentStyle svgStyle
	includeStroke bool
	omitZeroOpacity bool
	// omitUnpainted excludes geometry-only shapes that have no computed fill,
	// stroke, or marker paint. Context-paint object bounds use painted
	// descendants so an explicitly unpainted child cannot expand the frame.
	omitUnpainted bool
	// ignoreNestedViewportClip keeps geometric object bounds independent
	// of the nested SVG's physical viewport overflow clip. SVG objectBoundingBox
	// is derived from geometry before clipping effects are applied.
	ignoreNestedViewportClip bool
	skipUseHostTransform bool
}

func svgBoundsShapeHasNoPaint(n *svgNode, style svgStyle) bool {
	if n == nil {
		return false
	}
	switch n.name {
	case "rect", "circle", "ellipse", "line", "polygon", "polyline", "path":
	default:
		return false
	}
	if style.fill != nil || style.fillRef != "" || style.stroke != nil || style.strokeRef != "" || svgStyleHasMarkerPaint(style) {
		return false
	}
	// A filter can synthesize pixels independently of SourceGraphic paint.
	if raw := strings.TrimSpace(nodeProperty(n, "filter")); raw != "" &&
		!strings.EqualFold(raw, "none") && !strings.EqualFold(raw, "initial") &&
		!strings.EqualFold(raw, "unset") && !strings.EqualFold(raw, "revert") {
		return false
	}
	return true
}

// nodeLocalGeometryBounds measures a node's own local coordinate-space
// geometry without applying that node's transform. Descendant transforms are
// included for containers, matching the SVG group's local geometry. Keeping
// the current node transform out of this helper prevents transform-origin
// resolution from recursively asking for its own reference box.
// markerContentGeometryBounds measures the Marker child subtree in its
// content coordinate system. The caller applies markerViewportContentMatrix
// afterwards, keeping viewBox/refX/refY mapping shared with raster painting.
// markerSubtreeHasUnsupportedPaintRegion detects mask/filter effects in a
// Marker descendant tree, including referenced use instances. Marker bounds
// do not yet compose these resource regions, so callers must fail closed.
func markerSubtreeHasUnsupportedPaintRegion(n *svgNode, ids map[string]*svgNode, useStack map[string]bool, allowRootMask bool) bool {
	if n == nil { return false }
	for _, property := range []string{"mask", "filter"} {
		if allowRootMask && (property == "mask" || property == "filter") { continue }
		raw := strings.TrimSpace(nodeProperty(n, property))
		if raw != "" && !strings.EqualFold(raw, "none") && !strings.EqualFold(raw, "initial") && !strings.EqualFold(raw, "unset") { return true }
	}
	if n.name == "use" {
		href, ok := n.attrs["href"]
		if !ok { href = n.attrs["xlink:href"] }
		id := svgNodeLocalFragmentReference(n, href)
		if id == "" || ids[id] == nil { return true }
		if useStack == nil { useStack = make(map[string]bool) }
		if useStack[id] { return true }
		useStack[id] = true
		unsupported := markerSubtreeHasUnsupportedPaintRegion(ids[id], ids, useStack, false)
		delete(useStack, id)
		if unsupported { return true }
	}
	for _, child := range n.children {
		if markerSubtreeHasUnsupportedPaintRegion(child, ids, useStack, false) { return true }
	}
	return false
}

// markerObjectBoundingBoxMaskBounds clips local geometry to a directly
// attached objectBoundingBox mask region. More complex mask coordinate systems
// remain explicitly unsupported by the Marker bounds estimator.
func markerObjectBoundingBoxMaskBounds(n *svgNode, bounds floatBounds, ids map[string]*svgNode) (floatBounds, bool, error) {
	raw := strings.TrimSpace(nodeProperty(n, "mask"))
	if raw == "" || strings.EqualFold(raw, "none") || strings.EqualFold(raw, "initial") || strings.EqualFold(raw, "unset") {
		return bounds, true, nil
	}
	id := svgNodeCSSURLReference(n, raw)
	mask := ids[id]
	if id == "" || mask == nil || mask.name != "mask" {
		return floatBounds{}, false, fmt.Errorf("%w: invalid Marker mask reference", ErrUnsupportedTransform)
	}
	if !bounds.valid { return bounds, true, nil }
	units := strings.TrimSpace(mask.attrs["maskUnits"])
	// The bounds estimator only handles an explicitly described mask region.
	// An entirely empty detached mask node has neither a declared coordinate
	// system nor region geometry; do not silently assume the full SVG defaults
	// for this incomplete resource representation.
	if units == "" && mask.attrs["x"] == "" && mask.attrs["y"] == "" &&
		mask.attrs["width"] == "" && mask.attrs["height"] == "" {
		return floatBounds{}, false, nil
	}
	if units == "userSpaceOnUse" {
		return bounds, true, nil
	}
	if units != "" && units != "objectBoundingBox" {
		return floatBounds{}, false, nil
	}
	coord := func(key string, fallback float64) (float64, bool) {
		value := strings.TrimSpace(mask.attrs[key])
		if value == "" { return fallback, true }
		if strings.HasSuffix(value, "%") {
			v := number(strings.TrimSpace(strings.TrimSuffix(value, "%")), math.NaN())
			if !finiteMatrixValue(v) { return 0, false }
			return v / 100, true
		}
		v := number(value, math.NaN())
		return v, finiteMatrixValue(v)
	}
	x, okX := coord("x", -0.1); y, okY := coord("y", -0.1)
	w, okW := coord("width", 1.2); h, okH := coord("height", 1.2)
	if !okX || !okY || !okW || !okH { return floatBounds{}, false, nil }
	if w <= 0 || h <= 0 { return floatBounds{}, true, nil }
	maskRegion := floatBounds{
		minX: bounds.minX + x*(bounds.maxX-bounds.minX),
		minY: bounds.minY + y*(bounds.maxY-bounds.minY),
		maxX: bounds.minX + (x+w)*(bounds.maxX-bounds.minX),
		maxY: bounds.minY + (y+h)*(bounds.maxY-bounds.minY),
		valid: true,
	}
	return intersectFloatBounds(bounds, maskRegion), true, nil
}

func markerUserSpaceMaskRegionBounds(n *svgNode, ids map[string]*svgNode, viewportWidth, viewportHeight, originX, originY float64, transforms ...matrix) (floatBounds, bool, error) {
	raw := strings.TrimSpace(nodeProperty(n, "mask"))
	if raw == "" || strings.EqualFold(raw, "none") || strings.EqualFold(raw, "initial") || strings.EqualFold(raw, "unset") {
		return floatBounds{}, true, nil
	}
	id := svgNodeCSSURLReference(n, raw)
	mask := ids[id]
	if id == "" || mask == nil || mask.name != "mask" {
		return floatBounds{}, false, fmt.Errorf("%w: invalid Marker mask reference", ErrUnsupportedTransform)
	}
	if strings.TrimSpace(mask.attrs["maskUnits"]) != "userSpaceOnUse" {
		return floatBounds{}, true, nil
	}
	coord := func(key string, fallback, percentageBase float64) (float64, bool) {
		value := strings.TrimSpace(mask.attrs[key])
		if value == "" { return fallback, true }
		if strings.HasSuffix(value, "%") {
			v := number(strings.TrimSpace(strings.TrimSuffix(value, "%")), math.NaN())
			if !finiteMatrixValue(v) { return 0, false }
			resolved := v * percentageBase / 100
			if key == "x" { resolved += originX } else if key == "y" { resolved += originY }
			return resolved, true
		}
		v := number(value, math.NaN())
		return v, finiteMatrixValue(v)
	}
	x, okX := coord("x", originX-0.1*viewportWidth, viewportWidth)
	y, okY := coord("y", originY-0.1*viewportHeight, viewportHeight)
	w, okW := coord("width", 1.2*viewportWidth, viewportWidth)
	h, okH := coord("height", 1.2*viewportHeight, viewportHeight)
	if !okX || !okY || !okW || !okH { return floatBounds{}, false, nil }
	if w <= 0 || h <= 0 {
		return floatBounds{minX:x, minY:y, maxX:x, maxY:y, valid:true}, true, nil
	}
	// userSpaceOnUse coordinates are expressed in the masked element's
	// local user coordinate system. Return the local region so it can be
	// intersected with local geometry before the element transform is applied.
	region := floatBounds{minX:x, minY:y, maxX:x+w, maxY:y+h, valid:true}
	if len(transforms) > 1 { return floatBounds{}, false, fmt.Errorf("%w: multiple Marker mask transforms", ErrUnsupportedTransform) }
	if len(transforms) == 1 {
		var transformed floatBounds
		if err := transformed.addBoundsChecked(region, transforms[0]); err != nil { return floatBounds{}, false, err }
		region = transformed
	}
	return region, true, nil
}

// markerObjectBoundingBoxFilterBounds returns the filter region as a conservative
// output bound. Filter primitives can create pixels outside the source geometry,
// so the filter region replaces rather than intersects the source bounds.
func markerObjectBoundingBoxFilterBounds(n *svgNode, bounds floatBounds, ids map[string]*svgNode) (floatBounds, bool, error) {
	raw := strings.TrimSpace(nodeProperty(n, "filter"))
	if raw == "" || strings.EqualFold(raw, "none") || strings.EqualFold(raw, "initial") || strings.EqualFold(raw, "unset") { return bounds, true, nil }
	id := svgNodeCSSURLReference(n, raw)
	filter := ids[id]
	if id == "" || filter == nil || filter.name != "filter" { return floatBounds{}, false, fmt.Errorf("%w: invalid Marker filter reference", ErrUnsupportedTransform) }
	// Filter href inheritance can change both the region and primitive graph.
	// Resolve the effective Filter before using inherited region attributes or defaults.
	var inheritErr error
	filter, inheritErr = resolveSVGFilterInheritance(filter, ids)
	if inheritErr != nil { return floatBounds{}, false, fmt.Errorf("%w: %v", ErrUnsupportedTransform, inheritErr) }
	if !bounds.valid { return bounds, true, nil }
	units := strings.TrimSpace(filter.attrs["filterUnits"])
	if units != "" && units != "objectBoundingBox" { return floatBounds{}, false, nil }
	coord := func(key string, fallback float64) (float64, bool) {
		value := strings.TrimSpace(filter.attrs[key])
		if value == "" { return fallback, true }
		if strings.HasSuffix(value, "%") {
			v := number(strings.TrimSpace(strings.TrimSuffix(value, "%")), math.NaN())
			if !finiteMatrixValue(v) { return 0, false }
			return v / 100, true
		}
		v := number(value, math.NaN())
		return v, finiteMatrixValue(v)
	}
	x, okX := coord("x", -0.1); y, okY := coord("y", -0.1)
	w, okW := coord("width", 1.2); h, okH := coord("height", 1.2)
	if !okX || !okY || !okW || !okH || w < 0 || h < 0 { return floatBounds{}, false, nil }
	if w == 0 || h == 0 { return floatBounds{}, true, nil }
	// Resolve the origin and extent independently. Computing the far edge
	// from (offset+size)*objectExtent can introduce avoidable rounding drift
	// (for example, 10%+70% of a 10-unit box becoming 7.999999999999999).
	// Adding the scaled size to the already-resolved origin preserves the
	// intended region dimensions and avoids that extra accumulation.
	regionMinX := bounds.minX + x*bounds.width()
	regionMinY := bounds.minY + y*bounds.height()
	region := floatBounds{
		minX: regionMinX,
		minY: regionMinY,
		maxX: regionMinX + w*bounds.width(),
		maxY: regionMinY + h*bounds.height(),
		valid: true,
	}
	if !region.usable() { return floatBounds{}, false, nil }
	return region, true, nil
}

// markerUserSpaceFilterBounds returns a conservative output region for a
// directly attached userSpaceOnUse Filter. Numeric coordinates are interpreted
// in Marker content user space; percentages are resolved against the active
// viewport. Omitted coordinates use the SVG Filter defaults in that user
// coordinate system: -10% origin offsets and a 120% viewport extent.
func markerUserSpaceFilterBounds(n *svgNode, bounds floatBounds, ids map[string]*svgNode, viewportWidth, viewportHeight, originX, originY float64) (floatBounds, bool, error) {
	raw := strings.TrimSpace(nodeProperty(n, "filter"))
	if raw == "" || strings.EqualFold(raw, "none") || strings.EqualFold(raw, "initial") || strings.EqualFold(raw, "unset") {
		return bounds, true, nil
	}
	id := svgNodeCSSURLReference(n, raw)
	filter := ids[id]
	if id == "" || filter == nil || filter.name != "filter" {
		return floatBounds{}, false, fmt.Errorf("%w: invalid Marker filter reference", ErrUnsupportedTransform)
	}
	var inheritErr error
	filter, inheritErr = resolveSVGFilterInheritance(filter, ids)
	if inheritErr != nil { return floatBounds{}, false, inheritErr }
	if !bounds.valid { return bounds, true, nil }
	if strings.TrimSpace(filter.attrs["filterUnits"]) != "userSpaceOnUse" { return floatBounds{}, false, nil }
	coord := func(key string, fallback, percentageBase float64) (float64, bool) {
		value := strings.TrimSpace(filter.attrs[key])
		if value == "" { return fallback, true }
		if strings.HasSuffix(value, "%") {
			v := number(strings.TrimSpace(strings.TrimSuffix(value, "%")), math.NaN())
			if !finiteMatrixValue(v) || !finiteMatrixValue(percentageBase) { return 0, false }
			resolved := v * percentageBase / 100
			if key == "x" { resolved += originX } else if key == "y" { resolved += originY }
			return resolved, true
		}
		v := number(value, math.NaN())
		return v, finiteMatrixValue(v)
	}
	x, okX := coord("x", originX-0.1*viewportWidth, viewportWidth)
	y, okY := coord("y", originY-0.1*viewportHeight, viewportHeight)
	w, okW := coord("width", 1.2*viewportWidth, viewportWidth)
	h, okH := coord("height", 1.2*viewportHeight, viewportHeight)
	if !okX || !okY || !okW || !okH || w < 0 || h < 0 { return floatBounds{}, false, nil }
	if w == 0 || h == 0 { return floatBounds{}, true, nil }
	region := floatBounds{minX:x, minY:y, maxX:x+w, maxY:y+h, valid:true}
	if !region.usable() { return floatBounds{}, false, nil }
	return region, true, nil
}

func markerContentGeometryBounds(marker *svgNode, ids map[string]*svgNode, useStack map[string]bool,
	viewportWidth, viewportHeight, fontSize, rootFontSize float64,
	budget *temporarySurfaceBudget, parentStyle svgStyle) (floatBounds, error) {
	var bounds floatBounds
	if marker == nil || marker.name != "marker" {
		return bounds, fmt.Errorf("%w: invalid Marker resource", ErrUnsupportedTransform)
	}
	markerStyle := styleFor(marker, parentStyle)
	// A Marker resource with zero group opacity contributes no painted pixels.
	// Keep this check at the resource boundary: opacity is non-inherited and
	// must not be multiplied into each child while measuring its geometry.
	if markerStyle.opacity <= 0 { return bounds, nil }
	xHeight, err := svgComputedFontXHeight(markerStyle, budget)
	if err != nil { return bounds, err }
	markerStyle.xHeight = xHeight
	width, err := markerViewportLength(marker.attrs["markerWidth"], viewportWidth)
	if err != nil { return bounds, err }
	height, err := markerViewportLength(marker.attrs["markerHeight"], viewportHeight)
	if err != nil { return bounds, err }
	if width <= 0 || height <= 0 { return bounds, nil }

	contentWidth, contentHeight := width, height
	viewX, viewY := 0.0, 0.0
	if parsedX, parsedY, viewWidth, viewHeight, present, viewErr := parseViewBox(marker.attrs["viewBox"]); viewErr != nil {
		return bounds, viewErr
	} else if present {
		if viewWidth <= 0 || viewHeight <= 0 { return bounds, nil }
		contentWidth, contentHeight = viewWidth, viewHeight
		viewX, viewY = parsedX, parsedY
	}
	if budget == nil {
		budget = &temporarySurfaceBudget{viewportWidth: contentWidth, viewportHeight: contentHeight}
	}
	restoreViewport := budget.pushViewport(contentWidth, contentHeight, viewX, viewY)
	defer restoreViewport()
	for _, child := range marker.children {
		// Direct Marker children establish their own non-inherited opacity
		// compositing boundary. Fully transparent children have no paint bounds.
		if styleFor(child, markerStyle).opacity <= 0 { continue }
		if markerSubtreeHasNestedClipPath(child, ids, nil) {
			return floatBounds{}, fmt.Errorf("%w: nested Marker child clip-path bounds are not supported", ErrUnsupportedTransform)
		}
		if markerSubtreeHasUnsupportedPaintRegion(child, ids, nil, true) {
			return floatBounds{}, fmt.Errorf("%w: Marker descendant mask/filter bounds are not supported", ErrUnsupportedTransform)
		}
		childBounds, childErr := nodeGeometryBoundsWithViewport(child, ids, useStack,
			contentWidth, contentHeight, markerStyle.fontSize, rootFontSize, budget,
			svgBoundsOptions{parentStyle: markerStyle, includeStroke: true, omitZeroOpacity: true})
		if childErr != nil { return floatBounds{}, childErr }
		var maskSupported bool
		childBounds, maskSupported, childErr = markerObjectBoundingBoxMaskBounds(child, childBounds, ids)
		if childErr != nil { return floatBounds{}, childErr }
		if !maskSupported { return floatBounds{}, fmt.Errorf("%w: unsupported Marker mask coordinate system", ErrUnsupportedTransform) }
		maskRaw := strings.TrimSpace(nodeProperty(child, "mask"))
		filterRaw := strings.TrimSpace(nodeProperty(child, "filter"))
		if filterRaw != "" && !strings.EqualFold(filterRaw, "none") && filterRaw != "initial" && filterRaw != "unset" {
			if maskRaw != "" && !strings.EqualFold(maskRaw, "none") && maskRaw != "initial" && maskRaw != "unset" {
				return floatBounds{}, fmt.Errorf("%w: combined Marker mask and filter bounds are not supported", ErrUnsupportedTransform)
			}
			clipRaw := strings.TrimSpace(nodeProperty(child, "clip-path"))
			if clipRaw != "" && !strings.EqualFold(clipRaw, "none") && clipRaw != "initial" && clipRaw != "unset" {
				return floatBounds{}, fmt.Errorf("%w: combined Marker filter and clip-path bounds are not supported", ErrUnsupportedTransform)
			}
		}
		childBounds, clipSupported, clipErr := markerChildClipPathBounds(child, childBounds, ids, useStack,
			contentWidth, contentHeight, markerStyle.fontSize, rootFontSize, budget, markerStyle)
		if clipErr != nil { return floatBounds{}, clipErr }
		if !clipSupported { return floatBounds{}, fmt.Errorf("%w: unsupported Marker child clip-path", ErrUnsupportedTransform) }
		var childViewBox floatBounds
		childHasViewBox := false
		if child.name == "svg" || child.name == "symbol" {
			vx, vy, vw, vh, present, viewErr := parseViewBox(child.attrs["viewBox"])
			if viewErr != nil { return floatBounds{}, viewErr }
			if present && vw >= 0 && vh >= 0 {
				childViewBox = floatBounds{minX:vx, minY:vy, maxX:vx+vw, maxY:vy+vh, valid:true}
				childHasViewBox = true
			}
		}
		childTransform, transformErr := nodeTransformWithContext(child, ids, useStack,
			contentWidth, contentHeight, markerStyle.fontSize, rootFontSize,
			budget, markerStyle, childViewBox, childHasViewBox)
		if transformErr != nil { return floatBounds{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		maskRegion, userMaskSupported, userMaskErr := markerUserSpaceMaskRegionBounds(child, ids, contentWidth, contentHeight, viewX, viewY)
		if userMaskErr != nil { return floatBounds{}, userMaskErr }
		if !userMaskSupported { return floatBounds{}, fmt.Errorf("%w: unsupported Marker userSpaceOnUse mask region", ErrUnsupportedTransform) }
		// Apply mask clipping in the element's local coordinate system. The
		// same element transform must then map both the clipped geometry and
		// its mask region together into Marker content coordinates.
		if maskRegion.valid { childBounds = intersectFloatBounds(childBounds, maskRegion) }
		// Resolve the filter output region in the element's local user space
		// before applying the element transform. A Filter region replaces the
		// source geometry extent (it may both expand and contract it), and the
		// same affine mapping must be applied to either result.
		filterRaw = strings.TrimSpace(nodeProperty(child, "filter"))
		filterBounds := childBounds
		if filterRaw != "" && !strings.EqualFold(filterRaw, "none") &&
			!strings.EqualFold(filterRaw, "initial") && !strings.EqualFold(filterRaw, "unset") {
			var filterSupported bool
			var filterErr error
			filterBounds, filterSupported, filterErr = markerObjectBoundingBoxFilterBounds(child, childBounds, ids)
			if filterErr != nil { return floatBounds{}, filterErr }
			if !filterSupported {
				filterBounds, filterSupported, filterErr = markerUserSpaceFilterBounds(child, childBounds, ids, contentWidth, contentHeight, viewX, viewY)
				if filterErr != nil { return floatBounds{}, filterErr }
			}
			if !filterSupported {
				return floatBounds{}, fmt.Errorf("%w: unsupported Marker filter coordinate system", ErrUnsupportedTransform)
			}
		}
		var transformedChildBounds floatBounds
		if addErr := transformedChildBounds.addBoundsChecked(filterBounds, childTransform); addErr != nil {
			return floatBounds{}, addErr
		}
		if addErr := bounds.addBoundsChecked(transformedChildBounds, identity()); addErr != nil {
			return floatBounds{}, addErr
		}
	}
	// Keep this as the unclipped content-geometry extent. Marker viewport
	// overflow is applied by markerResourcePaintBoundsInHostSpace, where the
	// caller has the host-space viewport transform and clipping policy.
	return bounds, nil
}

// markerClipPathBoundsInContentSpace measures the axis-aligned extent of a
// supported SVG clipPath in Marker content coordinates. The returned bounds
// are conservative: they may include gaps between disjoint clip children.
// It supports userSpaceOnUse and a constrained objectBoundingBox mapping for
// direct geometry children; unsupported resource forms fail closed.
func markerClipPathResourceHasNestedClipPath(clip *svgNode, _ map[string]*svgNode) bool {
	if clip == nil { return false }
	rootValue := strings.TrimSpace(nodeProperty(clip, "clip-path"))
	return rootValue != "" && !strings.EqualFold(rootValue, "none") &&
		!strings.EqualFold(rootValue, "initial") && !strings.EqualFold(rootValue, "unset")
}

func markerObjectBoundingBoxClipChildLengthsSupported(child *svgNode) bool {
	if child == nil { return false }
	for _, key := range []string{"x", "y", "width", "height", "cx", "cy", "r", "rx", "ry", "x1", "y1", "x2", "y2"} {
		raw, ok := child.attrs[key]
		if !ok { continue }
		raw = strings.TrimSpace(raw)
		if strings.HasSuffix(raw, "%") { raw = strings.TrimSpace(strings.TrimSuffix(raw, "%")) }
		value, err := strconv.ParseFloat(raw, 64)
		if err != nil || !finiteMatrixValue(value) { return false }
	}
	if child.name == "polygon" || child.name == "polyline" {
		fields := strings.FieldsFunc(strings.TrimSpace(child.attrs["points"]), func(r rune) bool {
			return r == ',' || r == ' ' || r == '\n' || r == '\t' || r == '\r'
		})
		minimum := 4
		if child.name == "polygon" { minimum = 6 }
		if len(fields) < minimum || len(fields)%2 != 0 { return false }
		for _, field := range fields {
			value, err := strconv.ParseFloat(field, 64)
			if err != nil || !finiteMatrixValue(value) { return false }
		}
	}
	return true
}

func markerClipPathBoundsInContentSpace(clip *svgNode, ids map[string]*svgNode, useStack map[string]bool,
	viewportWidth, viewportHeight, fontSize, rootFontSize float64, budget *temporarySurfaceBudget,
	parentStyle svgStyle, objectBounds ...floatBounds) (floatBounds, bool, error) {
	return markerClipPathBoundsInContentSpaceRecursive(clip, ids, useStack,
		viewportWidth, viewportHeight, fontSize, rootFontSize, budget, parentStyle,
		objectBounds, make(map[*svgNode]bool))
}

func markerClipPathBoundsInContentSpaceRecursive(clip *svgNode, ids map[string]*svgNode, useStack map[string]bool,
	viewportWidth, viewportHeight, fontSize, rootFontSize float64, budget *temporarySurfaceBudget,
	parentStyle svgStyle, objectBounds []floatBounds, clipStack map[*svgNode]bool) (floatBounds, bool, error) {
	var bounds floatBounds
	if clip == nil || clip.name != "clipPath" || clip.namespaceURI != "" && clip.namespaceURI != svgNamespaceURI || clipStack[clip] {
		return bounds, false, nil
	}
	// A clipPath resource's own clip-path would require defining and mapping
	// the resource element's object box. Keep that case fail-closed; nested
	// clip-paths on its direct geometry children are composed recursively below.
	if markerClipPathResourceHasNestedClipPath(clip, ids) { return bounds, false, nil }
	clipStack[clip] = true
	defer delete(clipStack, clip)

	units := strings.TrimSpace(clip.attrs["clipPathUnits"])
	objectBoundingBox := units == "objectBoundingBox"
	if objectBoundingBox {
		if len(objectBounds) != 1 || !objectBounds[0].usable() { return bounds, false, nil }
		viewportWidth, viewportHeight = 1, 1
	}
	if units == "" { units = "userSpaceOnUse" }
	if units != "userSpaceOnUse" && !objectBoundingBox { return bounds, false, nil }
	if objectBoundingBox {
		for _, child := range clip.children {
			switch child.name {
			case "path", "rect", "circle", "ellipse", "line", "polygon", "polyline":
			default: return bounds, false, nil
			}
			if !markerObjectBoundingBoxClipChildLengthsSupported(child) { return bounds, false, nil }
		}
	}
	clipStyle := styleFor(clip, parentStyle)
	for _, child := range clip.children {
		if !svgClipPathChildIsGeometry(child) { return floatBounds{}, false, nil }
		if child.name == "use" {
			if !svgClipPathUseHasDirectGeometryReference(child, ids) ||
				markerSubtreeHasNestedClipPath(child, ids, nil) {
				return floatBounds{}, false, nil
			}
		}
		childBounds, err := nodeGeometryBoundsWithViewport(child, ids, useStack,
			viewportWidth, viewportHeight, clipStyle.fontSize, rootFontSize, budget,
			svgBoundsOptions{parentStyle: clipStyle})
		if err != nil { return floatBounds{}, false, err }
		childBounds, childClipSupported, childClipErr := markerChildClipPathBoundsRecursive(child,
			childBounds, ids, useStack, viewportWidth, viewportHeight, clipStyle.fontSize,
			rootFontSize, budget, clipStyle, clipStack)
		if childClipErr != nil { return floatBounds{}, false, childClipErr }
		if !childClipSupported { return floatBounds{}, false, nil }
		childStyle := styleFor(child, clipStyle)
		var childViewBox floatBounds
		childHasViewBox := false
		if child.name == "svg" || child.name == "symbol" {
			vx, vy, vw, vh, present, viewErr := parseViewBox(child.attrs["viewBox"])
			if viewErr != nil { return floatBounds{}, false, viewErr }
			if present && vw >= 0 && vh >= 0 {
				childViewBox = floatBounds{minX:vx, minY:vy, maxX:vx+vw, maxY:vy+vh, valid:true}
				childHasViewBox = true
			}
		}
		childTransform, err := nodeTransformWithContext(child, ids, useStack,
			viewportWidth, viewportHeight, childStyle.fontSize, rootFontSize,
			budget, clipStyle, childViewBox, childHasViewBox)
		if err != nil { return floatBounds{}, false, err }
		if err := bounds.addBoundsChecked(childBounds, childTransform); err != nil {
			return floatBounds{}, false, err
		}
	}
	clipViewBox, clipHasViewBox := svgActiveAncestorViewBox(clip)
	clipTransform, err := nodeTransformWithContext(clip, ids, useStack,
		viewportWidth, viewportHeight, clipStyle.fontSize, rootFontSize,
		budget, parentStyle, clipViewBox, clipHasViewBox)
	if err != nil { return floatBounds{}, false, err }
	var transformed floatBounds
	if err := transformed.addBoundsChecked(bounds, clipTransform); err != nil {
		return floatBounds{}, false, err
	}
	if objectBoundingBox {
		box := objectBounds[0]
		mapping := matrix{a: box.width(), d: box.height(), e: box.minX, f: box.minY}
		var mapped floatBounds
		if err := mapped.addBoundsChecked(transformed, mapping); err != nil { return floatBounds{}, false, err }
		transformed = mapped
	}
	return transformed, true, nil
}

// markerChildClipPathBounds intersects one Marker child's local paint bounds
// with its directly referenced, supported clipPath. The clipPath AABB is a
// conservative extent, not an exact representation of the clip region.
// markerSubtreeHasNestedClipPath reports clip-path references below the
// measured root. Those references cannot be ignored: until recursive clip
// composition is implemented, accepting the subtree would overstate paint.
func markerSubtreeHasNestedClipPath(root *svgNode, ids map[string]*svgNode, referenceStack map[string]bool) bool {
	var visit func(*svgNode, bool) bool
	visit = func(n *svgNode, isRoot bool) bool {
		if n == nil { return false }
		if !isRoot {
			value := strings.TrimSpace(nodeProperty(n, "clip-path"))
			if value != "" && !strings.EqualFold(value, "none") &&
				!strings.EqualFold(value, "initial") && !strings.EqualFold(value, "unset") {
				return true
			}
		}
		if n.name == "use" {
			href, ok := n.attrs["href"]
			if !ok { href = n.attrs["xlink:href"] }
			id := svgNodeLocalFragmentReference(n, href)
			if id != "" {
				target := ids[id]
				if target != nil {
					if referenceStack == nil { referenceStack = make(map[string]bool) }
					if referenceStack[id] { return true }
					referenceStack[id] = true
					found := visit(target, false)
					delete(referenceStack, id)
					if found { return true }
				}
			}
		}
		for _, child := range n.children {
			if visit(child, false) { return true }
		}
		return false
	}
	return visit(root, true)
}

func markerChildClipPathBounds(child *svgNode, childBounds floatBounds, ids map[string]*svgNode,
	useStack map[string]bool, viewportWidth, viewportHeight, fontSize, rootFontSize float64,
	budget *temporarySurfaceBudget, parentStyle svgStyle) (floatBounds, bool, error) {
	return markerChildClipPathBoundsRecursive(child, childBounds, ids, useStack,
		viewportWidth, viewportHeight, fontSize, rootFontSize, budget, parentStyle, make(map[*svgNode]bool))
}

func markerChildClipPathBoundsRecursive(child *svgNode, childBounds floatBounds, ids map[string]*svgNode,
	useStack map[string]bool, viewportWidth, viewportHeight, fontSize, rootFontSize float64,
	budget *temporarySurfaceBudget, parentStyle svgStyle, clipStack map[*svgNode]bool) (floatBounds, bool, error) {
	raw := strings.TrimSpace(nodeProperty(child, "clip-path"))
	if raw == "" || strings.EqualFold(raw, "none") || strings.EqualFold(raw, "initial") || strings.EqualFold(raw, "unset") {
		return childBounds, true, nil
	}
	id := svgNodeCSSURLReference(child, raw)
	if id == "" {
		return floatBounds{}, false, nil
	}
	clip := ids[id]
	if clip == nil || clip.name != "clipPath" || clip.namespaceURI != svgNamespaceURI || useStack[id] {
		return floatBounds{}, false, nil
	}
	var objectBounds []floatBounds
	if strings.TrimSpace(clip.attrs["clipPathUnits"]) == "objectBoundingBox" {
		switch child.name {
		case "path", "rect", "circle", "ellipse", "line":
		default:
			return floatBounds{}, false, nil
		}
		for _, clipChild := range clip.children {
			if !markerObjectBoundingBoxClipChildLengthsSupported(clipChild) {
				return floatBounds{}, false, nil
			}
		}
		fillBounds, boundsErr := nodeGeometryBoundsWithViewport(child, ids, useStack,
			viewportWidth, viewportHeight, fontSize, rootFontSize, budget,
			svgBoundsOptions{parentStyle: parentStyle})
		if boundsErr != nil { return floatBounds{}, false, boundsErr }
		objectBounds = []floatBounds{fillBounds}
	}
	clipBounds, supported, err := markerClipPathBoundsInContentSpaceRecursive(clip, ids, useStack,
		viewportWidth, viewportHeight, fontSize, rootFontSize, budget, parentStyle, objectBounds, clipStack)
	if err != nil || !supported {
		return floatBounds{}, supported, err
	}
	if !childBounds.valid || !clipBounds.valid {
		return floatBounds{}, true, nil
	}
	return intersectFloatBounds(childBounds, clipBounds), true, nil
}

func nodeLocalGeometryBounds(n *svgNode, ids map[string]*svgNode, useStack map[string]bool,
	viewportWidth, viewportHeight, fontSize, rootFontSize float64,
	budget *temporarySurfaceBudget, parentStyle svgStyle, includeStroke bool) (floatBounds, error) {
	return nodeGeometryBoundsWithViewport(n, ids, useStack, viewportWidth, viewportHeight,
		fontSize, rootFontSize, budget, svgBoundsOptions{parentStyle: parentStyle, includeStroke: includeStroke})
}

// nodeTransformContextForNode computes fill/stroke reference boxes before
// transform resolution. The supplied viewBox is already in the node's user
// coordinate system; this function never calls nodeTransform on n itself.
func nodeTransformContextForNode(n *svgNode, ids map[string]*svgNode, useStack map[string]bool,
	viewportWidth, viewportHeight, fontSize, rootFontSize float64,
	budget *temporarySurfaceBudget, parentStyle svgStyle, viewBox floatBounds, hasViewBox bool) (svgTransformContext, error) {
	fillBox, err := nodeLocalGeometryBounds(n, ids, useStack, viewportWidth, viewportHeight,
		fontSize, rootFontSize, budget, parentStyle, false)
	if err != nil { return svgTransformContext{}, err }
	// A non-scaling stroke has no local-space stroke expansion: its painted
	// width is established after the element transform. SVG 2 therefore
	// resolves stroke-box to fill-box for transform reference geometry, and
	// must not ask the local bounds traversal to estimate a device-space
	// stroke extent here.
	strokeBox := fillBox
	if !styleForWithBudget(n, parentStyle, budget).nonScalingStroke {
		strokeBox, err = nodeLocalGeometryBounds(n, ids, useStack, viewportWidth, viewportHeight,
			fontSize, rootFontSize, budget, parentStyle, true)
		if err != nil { return svgTransformContext{}, err }
	}
	context := svgTransformContext{
		viewportWidth: viewportWidth, viewportHeight: viewportHeight,
		fontSize: fontSize, rootFontSize: rootFontSize,
		localFillBox: fillBox, localStrokeBox: strokeBox,
		viewBox: viewBox, hasViewBox: hasViewBox,
	}
	if budget != nil {
		context.viewportOriginX = budget.viewportOriginX
		context.viewportOriginY = budget.viewportOriginY
	}
	return context, nil
}

func nodeGeometryBoundsWithViewport(n *svgNode, ids map[string]*svgNode, useStack map[string]bool, viewportWidth, viewportHeight, fontSize, rootFontSize float64, budget *temporarySurfaceBudget, options ...svgBoundsOptions) (floatBounds, error) {
	// Geometry queries are also used independently of the full renderer. When
	// callers omit the document ID index, build one from the supplied subtree
	// so <use> references resolve consistently with renderSVG. Recursive calls
	// receive this same index and do not rebuild it.
	if len(ids) == 0 {
		// An empty caller-provided index is equivalent to an omitted index:
		// geometry queries over a parsed subtree must still resolve local
		// fragment references such as <use href="#shape">. A populated index
		// remains authoritative and is reused by recursive calls.
		ids = make(map[string]*svgNode)
		var collectIDs func(*svgNode)
		collectIDs = func(node *svgNode) {
			if node == nil { return }
			if id := node.attrs["id"]; id != "" { ids[id] = node }
			for _, child := range node.children { collectIDs(child) }
		}
		collectIDs(n)
	}
	if useStack == nil {
		useStack = make(map[string]bool)
	}
	parentStyle := svgStyle{fontSize: fontSize}
	if len(options) > 0 {
		parentStyle = options[0].parentStyle
	}
	if svgNodeDisplayNone(n, parentStyle) {
		return floatBounds{}, nil
	}
	if len(options) > 0 && options[0].omitZeroOpacity && styleForWithBudget(n, parentStyle, budget).opacity <= 0 {
		return floatBounds{}, nil
	}
	// Geometry callers may omit a render budget. Keep a lightweight viewport
	// scope anyway so descendant view-box transforms resolve identically.
	if budget == nil {
		budget = &temporarySurfaceBudget{viewportWidth: viewportWidth, viewportHeight: viewportHeight}
	}
	if n.name == "use" {
		boundsOptions := svgBoundsOptions{parentStyle: parentStyle}
		if len(options) > 0 {
			boundsOptions = options[0]
		}
		return nodeGeometryBoundsForUseInstance(n, ids, useStack, viewportWidth, viewportHeight, fontSize, rootFontSize, budget, boundsOptions)
	}
	includeStroke := false
	if len(options) > 0 {
		includeStroke = options[0].includeStroke
	}
	shapeStyle := styleForWithBudget(n, parentStyle, budget)
	if len(options) > 0 && options[0].omitUnpainted && svgBoundsShapeHasNoPaint(n, shapeStyle) {
		return floatBounds{}, nil
	}
	selectedXHeight,xHeightErr:=svgComputedFontXHeight(shapeStyle,budget)
	if xHeightErr!=nil{return floatBounds{},xHeightErr}
	shapeStyle.xHeight=selectedXHeight
	paintBounds := func(bounds floatBounds) (floatBounds, error) {
		if !includeStroke {
			return bounds, nil
		}
		switch n.name {
		case "rect", "circle", "ellipse", "line", "polygon", "polyline", "path":
		default:
			return bounds, nil
		}
		padding, ok := svgStrokeBoundsExpansion(n, parentStyle)
		if !ok {
			return floatBounds{}, fmt.Errorf("%w: unsupported stroke paint bounds", ErrUnsupportedTransform)
		}
		expanded, ok := svgExpandFloatBoundsForStroke(bounds, padding)
		if !ok {
			return floatBounds{}, fmt.Errorf("%w: stroke bounds expansion overflow", ErrUnsupportedTransform)
		}
		return expanded, nil
	}
	if n.name == "image" {
		x := svgViewportCoordinate(svgGeometryProperty(n, "x", shapeStyle.customPropertyFallback), 0, viewportWidth, svgViewportOriginX(budget), shapeStyle.fontSize, rootFontSize,shapeStyle.xHeight)
		y := svgViewportCoordinate(svgGeometryProperty(n, "y", shapeStyle.customPropertyFallback), 0, viewportHeight, svgViewportOriginY(budget), shapeStyle.fontSize, rootFontSize,shapeStyle.xHeight)
		intrinsicWidth, intrinsicHeight := 0.0, 0.0
		hasIntrinsicWidth, hasIntrinsicHeight, hasIntrinsicRatio := false, false, false
		href, hasHref := n.attrs["href"]
		if !hasHref {
			href = n.attrs["xlink:href"]
		}
		href = strings.TrimSpace(href)
		if svgImageDimensionIsAuto(svgGeometryProperty(n, "width", shapeStyle.customPropertyFallback)) || svgImageDimensionIsAuto(svgGeometryProperty(n, "height", shapeStyle.customPropertyFallback)) ||
			svgDimensionIsNegative(svgGeometryProperty(n, "width", shapeStyle.customPropertyFallback), viewportWidth, shapeStyle.fontSize, rootFontSize,shapeStyle.xHeight) ||
			svgDimensionIsNegative(svgGeometryProperty(n, "height", shapeStyle.customPropertyFallback), viewportHeight, shapeStyle.fontSize, rootFontSize,shapeStyle.xHeight) {
			if href != "" {
				imageBudget := budget
				if imageBudget == nil { imageBudget = &temporarySurfaceBudget{} }
				explicitWidth := svgViewportLength(svgGeometryProperty(n, "width", shapeStyle.customPropertyFallback), 0, viewportWidth, shapeStyle.fontSize, rootFontSize,shapeStyle.xHeight)
				explicitHeight := svgViewportLength(svgGeometryProperty(n, "height", shapeStyle.customPropertyFallback), 0, viewportHeight, shapeStyle.fontSize, rootFontSize,shapeStyle.xHeight)
				if svgDimensionIsNegative(svgGeometryProperty(n, "width", shapeStyle.customPropertyFallback), viewportWidth, shapeStyle.fontSize, rootFontSize,shapeStyle.xHeight) { explicitWidth = 0 }
				if svgDimensionIsNegative(svgGeometryProperty(n, "height", shapeStyle.customPropertyFallback), viewportHeight, shapeStyle.fontSize, rootFontSize,shapeStyle.xHeight) { explicitHeight = 0 }
				source, release, decodeErr := decodeEmbeddedSVGImage(href, imageBudget, explicitWidth, explicitHeight)
				if decodeErr != nil { return floatBounds{}, decodeErr }
				intrinsicWidth, intrinsicHeight, hasIntrinsicWidth, hasIntrinsicHeight, hasIntrinsicRatio = svgImageIntrinsicSizing(source)
				release()
			}
		}
		w, h, sizeErr := svgImageConcreteSize(svgGeometryProperty(n, "width", shapeStyle.customPropertyFallback), svgGeometryProperty(n, "height", shapeStyle.customPropertyFallback), viewportWidth, viewportHeight,
			shapeStyle.fontSize, rootFontSize, intrinsicWidth, intrinsicHeight, hasIntrinsicWidth, hasIntrinsicHeight, hasIntrinsicRatio,shapeStyle.xHeight)
		if sizeErr != nil {
			if svgImageDimensionIsAuto(svgGeometryProperty(n, "width", shapeStyle.customPropertyFallback)) || svgImageDimensionIsAuto(svgGeometryProperty(n, "height", shapeStyle.customPropertyFallback)) ||
				svgDimensionIsNegative(svgGeometryProperty(n, "width", shapeStyle.customPropertyFallback), viewportWidth, shapeStyle.fontSize, rootFontSize,shapeStyle.xHeight) ||
				svgDimensionIsNegative(svgGeometryProperty(n, "height", shapeStyle.customPropertyFallback), viewportHeight, shapeStyle.fontSize, rootFontSize,shapeStyle.xHeight) {
				if href == "" { return floatBounds{}, nil }
			}
			return floatBounds{}, sizeErr
		}
		w, h = svgImageConstrainConcreteSize(n, svgGeometryProperty(n, "width", shapeStyle.customPropertyFallback), svgGeometryProperty(n, "height", shapeStyle.customPropertyFallback),
			w, h, viewportWidth, viewportHeight, shapeStyle.fontSize, rootFontSize, hasIntrinsicRatio,shapeStyle.xHeight)
		var bounds floatBounds
		if w > 0 && h > 0 {
			bounds.addPoint(x, y)
			bounds.addPoint(x+w, y+h)
		}
		return paintBounds(bounds)
	}
	if n.name == "rect" || n.name == "foreignObject" {
		x := svgViewportCoordinate(svgGeometryProperty(n, "x", shapeStyle.customPropertyFallback), 0, viewportWidth, svgViewportOriginX(budget), shapeStyle.fontSize, rootFontSize, shapeStyle.xHeight)
		y := svgViewportCoordinate(svgGeometryProperty(n, "y", shapeStyle.customPropertyFallback), 0, viewportHeight, svgViewportOriginY(budget), shapeStyle.fontSize, rootFontSize, shapeStyle.xHeight)
		w := svgViewportLength(svgGeometryProperty(n, "width", shapeStyle.customPropertyFallback), 0, viewportWidth, shapeStyle.fontSize, rootFontSize, shapeStyle.xHeight)
		h := svgViewportLength(svgGeometryProperty(n, "height", shapeStyle.customPropertyFallback), 0, viewportHeight, shapeStyle.fontSize, rootFontSize, shapeStyle.xHeight)
		w = svgConstrainGeometrySize(n, "width", w, viewportWidth, shapeStyle.fontSize, rootFontSize, shapeStyle.xHeight)
		h = svgConstrainGeometrySize(n, "height", h, viewportHeight, shapeStyle.fontSize, rootFontSize, shapeStyle.xHeight)
		// Negative width/height compute to auto; on rect auto has a used
		// value of zero. Bounds therefore remain empty instead of failing.
		if w < 0 { w = 0 }
		if h < 0 { h = 0 }
		var bounds floatBounds
		if w > 0 && h > 0 {
			bounds.addPoint(x, y)
			bounds.addPoint(x+w, y+h)
		}
		return paintBounds(bounds)
	}
	if n.name == "circle" || n.name == "ellipse" {
		cx := svgViewportCoordinate(svgGeometryProperty(n, "cx", shapeStyle.customPropertyFallback), 0, viewportWidth, svgViewportOriginX(budget), shapeStyle.fontSize, rootFontSize, shapeStyle.xHeight)
		cy := svgViewportCoordinate(svgGeometryProperty(n, "cy", shapeStyle.customPropertyFallback), 0, viewportHeight, svgViewportOriginY(budget), shapeStyle.fontSize, rootFontSize, shapeStyle.xHeight)
		rx, ry := 0.0, 0.0
		if n.name == "circle" {
			r := svgCircleRadius(svgGeometryProperty(n, "r", shapeStyle.customPropertyFallback), viewportWidth, viewportHeight, shapeStyle.fontSize, rootFontSize, shapeStyle.xHeight)
			rx, ry = r, r
		} else {
			rx, ry = svgEllipseRadiiForVersion(svgGeometryProperty(n, "rx", shapeStyle.customPropertyFallback), svgGeometryProperty(n, "ry", shapeStyle.customPropertyFallback), viewportWidth, viewportHeight, shapeStyle.fontSize, rootFontSize, n.svgVersion, shapeStyle.xHeight)
		}
		var bounds floatBounds
		if rx > 0 && ry > 0 {
			bounds.addPoint(cx-rx, cy-ry)
			bounds.addPoint(cx+rx, cy+ry)
		}
		return paintBounds(bounds)
	}
	if n.name == "line" {
		endpoints := svgLineEndpoints(n, viewportWidth, viewportHeight, shapeStyle.fontSize, rootFontSize, shapeStyle.xHeight)
		var bounds floatBounds
		bounds.addPoint(endpoints[0].x, endpoints[0].y)
		bounds.addPoint(endpoints[1].x, endpoints[1].y)
		return paintBounds(bounds)
	}
	if n.name != "g" && n.name != "svg" && n.name != "symbol" && n.name != "clipPath" && n.name != "mask" {
		bounds, err := nodeGeometryBoundsWithStyle(n, ids, useStack, budget, shapeStyle)
		if err != nil {
			return floatBounds{}, err
		}
		return paintBounds(bounds)
	}
	var bounds floatBounds
	style := shapeStyle
	childViewportWidth, childViewportHeight := viewportWidth, viewportHeight
	var nestedViewport matrix
	hasNestedViewport := false
	clipNestedViewport := false
	var nestedClipBounds floatBounds
	if n.name == "svg" {
		childViewportWidth, childViewportHeight = nestedSVGViewportSizeInParent(n, viewportWidth, viewportHeight, style.fontSize, rootFontSize, style.xHeight)
		nestedPhysicalWidth, nestedPhysicalHeight := childViewportWidth, childViewportHeight
		var visible bool
		var err error
		nestedViewport, visible, err = nestedSVGViewportMatrixWithParentOrigin(n, identity(), childViewportWidth, childViewportHeight, viewportWidth, viewportHeight, style.fontSize, rootFontSize, svgViewportOriginX(budget), svgViewportOriginY(budget), style.xHeight)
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
		clipNestedViewport = n.parent != nil && nestedPhysicalWidth > 0 && nestedPhysicalHeight > 0 && nestedSVGViewportClipsOverflow(n)
		if clipNestedViewport {
			// Child bounds are mapped through nestedViewport before clipping
			// below, so keep the physical viewport rectangle in the same
			// containing-user coordinate system. Applying the inverse here
			// would produce viewBox-space coordinates and then compare them
			// against already-mapped bounds.
			clipX, clipY := nestedSVGViewportOriginWithParentOrigin(n, viewportWidth, viewportHeight, style.fontSize, rootFontSize, svgViewportOriginX(budget), svgViewportOriginY(budget), style.xHeight)
			nestedClipBounds.addPoint(clipX, clipY)
			nestedClipBounds.addPoint(clipX+nestedPhysicalWidth, clipY+nestedPhysicalHeight)
		}
	} else if n.name == "symbol" {
		if _, _, viewWidth, viewHeight, hasViewBox, err := parseViewBox(n.attrs["viewBox"]); err != nil {
			return floatBounds{}, err
		} else if hasViewBox && viewWidth > 0 && viewHeight > 0 {
			// With a viewBox, symbol descendants use its user-space extent.
			childViewportWidth, childViewportHeight = viewWidth, viewHeight
		} else if n.useInstanceStyleRoot != nil && n.useInstanceStyleRoot.name == "symbol" {
			// Without a viewBox, the symbol's user coordinate system is
			// the concrete <use> instance viewport. In particular, nested
			// SVG percentage geometry must resolve against use width/height,
			// not against the outer document viewport.
			childViewportWidth, childViewportHeight = nestedSVGViewportSizeInParent(
				n, viewportWidth, viewportHeight, style.fontSize, rootFontSize, style.xHeight)
		}
	}
	if n.name == "svg" && budget != nil {
		contextWidth, contextHeight := childViewportWidth, childViewportHeight
		contextOriginX, contextOriginY := 0.0, 0.0
		if viewX, viewY, viewWidth, viewHeight, hasViewBox, viewErr := parseViewBox(n.attrs["viewBox"]); viewErr != nil {
			return floatBounds{}, viewErr
		} else if hasViewBox {
			contextWidth, contextHeight = viewWidth, viewHeight
			contextOriginX, contextOriginY = viewX, viewY
		}
		restoreViewport := budget.pushViewport(contextWidth, contextHeight, contextOriginX, contextOriginY)
		defer restoreViewport()
	}
	for _, child := range n.children {
		childBounds, err := nodeGeometryBoundsWithViewport(child, ids, useStack, childViewportWidth, childViewportHeight, style.fontSize, rootFontSize, budget, svgBoundsOptions{parentStyle: style, includeStroke: includeStroke, omitZeroOpacity: len(options) > 0 && options[0].omitZeroOpacity, omitUnpainted: len(options) > 0 && options[0].omitUnpainted, ignoreNestedViewportClip: len(options) > 0 && options[0].ignoreNestedViewportClip, skipUseHostTransform: true})
		if err != nil {
			return bounds, err
		}
		var childViewBox floatBounds
		childHasViewBox := false
		if child.name == "svg" || child.name == "symbol" {
			vx, vy, vw, vh, present, viewErr := parseViewBox(child.attrs["viewBox"])
			if viewErr != nil { return bounds, viewErr }
			if present && vw >= 0 && vh >= 0 {
				childViewBox = floatBounds{minX: vx, minY: vy, maxX: vx + vw, maxY: vy + vh, valid: true}
				childHasViewBox = true
			}
		}
		childTransform, err := nodeTransformWithContext(child, ids, useStack,
			childViewportWidth, childViewportHeight, style.fontSize, rootFontSize,
			budget, style, childViewBox, childHasViewBox)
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
	if clipNestedViewport && !(len(options) > 0 && options[0].ignoreNestedViewportClip) {
		bounds = intersectFloatBounds(bounds, nestedClipBounds)
	}
	return bounds, nil
}

// svgSubtreeHasClippedNestedViewport reports whether a referenced SVG's
// descendants establish an overflow-clipped nested viewport. In that case the
// descendant viewport is the effective geometric clip for the referenced
// content; adding the outer referenced viewport as an independent bounds
// contribution would incorrectly expand the clipped result back to the full
// use rectangle.
func svgSubtreeHasClippedNestedViewport(root *svgNode) bool {
	if root == nil { return false }
	var visit func(*svgNode) bool
	visit = func(n *svgNode) bool {
		if n == nil { return false }
		// The referenced root SVG is itself the instance viewport. Its
		// descendants have already been mapped and intersected with that
		// viewport by nodeGeometryBoundsWithViewport; treating only a
		// descendant SVG as a clipped viewport makes the caller union the
		// root viewport rectangle back into the painted geometry bounds.
		if n.name == "svg" && nestedSVGViewportClipsOverflow(n) {
			return true
		}
		for _, child := range n.children {
			if visit(child) { return true }
		}
		return false
	}
	// The root is the referenced SVG instance viewport itself. Its viewport
	// rectangle is added by nodeGeometryBoundsForUseInstance; only a clipped
	// descendant viewport should suppress that root-viewport contribution.
	for _, child := range root.children {
		if visit(child) {
			return true
		}
	}
	return false
}

func nodeGeometryBoundsForUseInstance(n *svgNode, ids map[string]*svgNode, useStack map[string]bool, viewportWidth, viewportHeight, fontSize, rootFontSize float64, budget *temporarySurfaceBudget, options ...svgBoundsOptions) (floatBounds, error) {
	var bounds floatBounds
	boundsOptions := svgBoundsOptions{parentStyle: svgStyle{fontSize: fontSize}}
	if len(options) > 0 {
		boundsOptions = options[0]
	}
	if useStack == nil {
		useStack = make(map[string]bool)
	}
	href, hasHref := n.attrs["href"]
	if !hasHref {
		href = n.attrs["xlink:href"]
	}
	id := svgNodeLocalFragmentReference(n, href)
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
	if target.name == "symbol" || target.name == "svg" {
		// Both symbol and referenced SVG elements establish an instance
		// viewport. The use width/height override that viewport; symbols are
		// promoted to SVG and have no independent x/y placement.
		clone := *target
		clone.attrs = make(map[string]string, len(target.attrs)+2)
		for key, value := range target.attrs {
			clone.attrs[key] = value
		}
		if target.name == "symbol" {
			clone.name = "svg"
			clone.useInstanceStyleRoot = target
			delete(clone.attrs, "x")
			delete(clone.attrs, "y")
		}
		if width := svgUseViewportDimensionAttribute(n, "width"); width != "" && validUseViewportDimensionOverride(width, viewportWidth, fontSize, rootFontSize) {
			clone.attrs["width"] = width
		}
		if height := svgUseViewportDimensionAttribute(n, "height"); height != "" && validUseViewportDimensionOverride(height, viewportHeight, fontSize, rootFontSize) {
			clone.attrs["height"] = height
		}
		instance = &clone
	}
	// Resolve the referencing <use> style once. The same inherited style
	// feeds target geometry, transform-origin resolution, and x/y placement;
	// recomputing it at each stage needlessly repeats cascade and custom-
	// property work along deeply nested reference chains.
	useStyle := styleForWithBudget(n, boundsOptions.parentStyle, budget)
	leaveUseReference := enterSVGReferenceStackWithBudget(useStack, id, budget)
	defer leaveUseReference()
	// A Symbol is a template subtree in its own viewBox user space. Measure
	// its descendants before applying the instance viewport mapping; promoting
	// it to an SVG for this measurement would map the bounds here and then
	// make the outer <use> transform path treat them as viewport-space bounds.
	geometryRoot := instance
	if target.name == "symbol" {
		geometryClone := *target
		// Keep the symbol template's user coordinate system while carrying
		// the concrete instance width/height into descendant percentage
		// resolution. The geometry walker uses these dimensions only when
		// the symbol has no viewBox.
		geometryClone.attrs = instance.attrs
		geometryClone.useInstanceStyleRoot = target
		geometryRoot = &geometryClone
	}
	targetBounds, err := nodeGeometryBoundsWithViewport(geometryRoot, ids, useStack, viewportWidth, viewportHeight, fontSize, rootFontSize, budget, svgBoundsOptions{parentStyle: useStyle, includeStroke: boundsOptions.includeStroke, omitZeroOpacity: boundsOptions.omitZeroOpacity, omitUnpainted: boundsOptions.omitUnpainted, ignoreNestedViewportClip: boundsOptions.ignoreNestedViewportClip, skipUseHostTransform: true})
	if err != nil {
		return bounds, err
	}
	var targetViewBox floatBounds
	targetHasViewBox := false
	if instance.name == "svg" || instance.name == "symbol" {
		vx, vy, vw, vh, present, viewErr := parseViewBox(instance.attrs["viewBox"])
		if viewErr != nil { return bounds, viewErr }
		if present && vw >= 0 && vh >= 0 {
			targetViewBox = floatBounds{minX: vx, minY: vy, maxX: vx + vw, maxY: vy + vh, valid: true}
			targetHasViewBox = true
		}
	}
	targetTransform, err := nodeTransformWithContext(instance, ids, useStack,
		viewportWidth, viewportHeight, fontSize, rootFontSize, budget,
		useStyle, targetViewBox, targetHasViewBox)
	if err != nil {
		return bounds, err
	}
	selectedXHeight, xHeightErr := svgComputedFontXHeight(useStyle, budget)
	if xHeightErr != nil {
		return bounds, xHeightErr
	}
	useStyle.xHeight = selectedXHeight
	// Match the renderer's <use> placement resolver: percentage x/y
	// coordinates resolve against the active viewport extent. The viewBox
	// mapping translates the resulting user coordinate separately; adding
	// its minimum a second time would shift the instance.
	useX := svgViewportCoordinate(svgUseGeometryAttribute(n, "x"), 0,
		viewportWidth, svgViewportOriginX(budget), useStyle.fontSize, rootFontSize, useStyle.xHeight)
	useY := svgViewportCoordinate(svgUseGeometryAttribute(n, "y"), 0,
		viewportHeight, svgViewportOriginY(budget), useStyle.fontSize, rootFontSize, useStyle.xHeight)
	instanceMatrix := identity()
	if !boundsOptions.skipUseHostTransform {
		hostTransform, transformErr := nodeTransformWithContext(n, ids, useStack,
			viewportWidth, viewportHeight, useStyle.fontSize, rootFontSize, budget,
			boundsOptions.parentStyle, floatBounds{}, false)
		if transformErr != nil {
			return bounds, fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr)
		}
		instanceMatrix, err = multiplyFiniteMatrices(instanceMatrix, hostTransform)
		if err != nil {
			return bounds, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
		}
	}
	instanceMatrix, err = multiplyFiniteMatrices(instanceMatrix, matrix{a: 1, d: 1, e: useX, f: useY})
	if err == nil {
		instanceMatrix, err = multiplyFiniteMatrices(instanceMatrix, targetTransform)
	}
	if err != nil {
		return bounds, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
	}
	if target.name == "symbol" {
		instanceWidth, instanceHeight := nestedSVGViewportSizeInParent(instance,
			viewportWidth, viewportHeight, useStyle.fontSize, rootFontSize, useStyle.xHeight)
			viewportTransform, visible, viewportErr := nestedSVGViewportMatrixWithParentOrigin(instance, identity(),
				instanceWidth, instanceHeight, viewportWidth, viewportHeight,
				useStyle.fontSize, rootFontSize, svgViewportOriginX(budget), svgViewportOriginY(budget), useStyle.xHeight)
		if viewportErr != nil { return bounds, viewportErr }
		if !visible { return bounds, nil }
		instanceMatrix, err = multiplyFiniteMatrices(instanceMatrix, viewportTransform)
		if err != nil { return bounds, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err) }
	}
	if err := bounds.addBoundsChecked(targetBounds, instanceMatrix); err != nil {
		return bounds, err
	}
	// A referenced SVG with an overflow-clipped root establishes a concrete
	// viewport for the use instance. Preserve that viewport in the instance
	// bounds as well as clipping descendant geometry to it: callers measuring
	// the use host need the XML width/height rectangle, even when nested
	// referenced content paints only a smaller region inside the viewport.
	if (instance.name == "svg" || instance.name == "symbol") &&
		instance.useInstanceStyleRoot == nil &&
		nestedSVGViewportClipsOverflow(instance) &&
		!svgSubtreeHasClippedNestedViewport(instance) {
		// targetBounds has already passed through the nested SVG viewBox
		// mapping in nodeGeometryBoundsWithViewport. Its viewport rectangle
		// must therefore be expressed in the mapped parent user space, not
		// in the original viewBox coordinate system. Using targetViewBox here
		// mixes coordinate spaces and can leave the use bounds equal only to
		// the smaller painted descendant geometry.
		instanceViewportWidth, instanceViewportHeight := nestedSVGViewportSizeInParent(instance,
			viewportWidth, viewportHeight, useStyle.fontSize, rootFontSize)
		originX, originY := nestedSVGViewportOrigin(instance,
			viewportWidth, viewportHeight, useStyle.fontSize, rootFontSize)
		var viewportBounds floatBounds
		if instanceViewportWidth > 0 && instanceViewportHeight > 0 {
			viewportBounds.addPoint(originX, originY)
			viewportBounds.addPoint(originX+instanceViewportWidth, originY+instanceViewportHeight)
		}
		if err := bounds.addBoundsChecked(viewportBounds, instanceMatrix); err != nil {
			return bounds, err
		}
	}
	return bounds, nil
}
// svgSubtreeHasGeometryOnlyPaintBounds reports whether a subtree's painted
// extent can be conservatively derived from the geometry bounds implementation.
// It deliberately rejects paint effects whose extents need separate modeling;
// callers must not treat nodeGeometryBounds as a complete painted-bounds oracle.
// svgExpandFloatBoundsForStroke expands local geometry bounds by a
// previously validated stroke padding. Empty geometry remains empty; invalid
// padding or non-finite arithmetic fails closed.
func svgExpandFloatBoundsForStroke(bounds floatBounds, padding float64) (floatBounds, bool) {
	if !finiteMatrixValue(padding) || padding < 0 {
		return floatBounds{}, false
	}
	if !bounds.valid {
		return floatBounds{}, true
	}
	if !bounds.finite() {
		return floatBounds{}, false
	}
	if padding == 0 {
		return bounds, true
	}
	result := floatBounds{
		minX: bounds.minX - padding,
		minY: bounds.minY - padding,
		maxX: bounds.maxX + padding,
		maxY: bounds.maxY + padding,
		valid: true,
	}
	if !result.finite() {
		return floatBounds{}, false
	}
	return result, true
}

// svgStrokeBoundsExpansion returns conservative local-space padding for a
// supported ordinary stroke. The caller must transform padded geometry bounds
// with the same element transform used for the underlying geometry.
// Non-scaling strokes and markers need viewport/resource-aware bounds.
// svgStyleHasMarkerPaint reports whether computed style can paint any Marker
// resource. Keep this check shared by stroke and <use> bounds classification:
// Marker extents are not yet represented by the local geometry bounds model.
func svgStyleHasMarkerPaint(style svgStyle) bool {
	for _, value := range []string{style.markerStart, style.markerMid, style.markerEnd} {
		value = strings.TrimSpace(value)
		if value != "" && !strings.EqualFold(value, "none") {
			return true
		}
	}
	return false
}

func svgStrokeBoundsExpansion(n *svgNode, parent svgStyle) (float64, bool) {
	style := styleFor(n, parent)
	if style.nonScalingStroke || svgStyleHasMarkerPaint(style) {
		return 0, false
	}
	if style.stroke == nil {
		return 0, true
	}
	width := style.strokeWidth
	if !finiteMatrixValue(width) || width < 0 {
		return 0, false
	}
	if width == 0 {
		return 0, true
	}
	// A presentation attribute that is not one of the enumerated values must be
	// rejected at the bounds check even though the cascade falls back to the
	// inherited default for painting.
	if rawCap, ok := n.attrs["stroke-linecap"]; ok {
		switch strings.ToLower(strings.TrimSpace(rawCap)) {
		case "inherit", "initial", "unset", "revert":
		case "butt", "round", "square":
		default:
			return 0, false
		}
	}
	if rawJoin, ok := n.attrs["stroke-linejoin"]; ok {
		switch strings.ToLower(strings.TrimSpace(rawJoin)) {
		case "inherit", "initial", "unset", "revert":
		case "miter", "miter-clip", "round", "bevel", "arcs":
		default:
			return 0, false
		}
	}
	expansion := width / 2
	// A square line cap projects farther than half the stroke width on an
	// axis-aligned bounding box for diagonal segments. sqrt(2) is a safe
	// orientation-independent bound; butt and round caps stay within half.
	switch strings.ToLower(strings.TrimSpace(style.lineCap)) {
	case "", "butt", "round":
	case "square":
		expansion *= math.Sqrt2
	default:
		return 0, false
	}
	// The miter-limit expansion only widens the bound at joins; a square cap's
	// own conservative extent must not be scaled by the miter limit as well.
	if strings.EqualFold(strings.TrimSpace(style.lineJoin), "miter") ||
		strings.EqualFold(strings.TrimSpace(style.lineJoin), "miter-clip") {
		if !finiteMatrixValue(style.miterLimit) || style.miterLimit < 1 {
			return 0, false
		}
		if !strings.EqualFold(strings.TrimSpace(style.lineCap), "square") {
			expansion *= style.miterLimit
		}
	} else if style.lineJoin != "" && !strings.EqualFold(strings.TrimSpace(style.lineJoin), "round") &&
		!strings.EqualFold(strings.TrimSpace(style.lineJoin), "bevel") &&
		!strings.EqualFold(strings.TrimSpace(style.lineJoin), "arcs") {
		return 0, false
	}
	if !finiteMatrixValue(expansion) {
		return 0, false
	}
	return expansion, true
}

func svgSubtreeHasGeometryOnlyPaintBounds(n *svgNode, parent svgStyle) bool {
	if n == nil || svgNodeDisplayNone(n, parent) {
		return true
	}
	switch n.name {
	case "g", "svg":
	case "rect", "circle", "ellipse", "line", "polygon", "polyline", "path":
	default:
		return false
	}
	style := styleFor(n, parent)
	if style.stroke != nil || style.nonScalingStroke ||
		strings.TrimSpace(style.markerStart) != "" ||
		strings.TrimSpace(style.markerMid) != "" ||
		strings.TrimSpace(style.markerEnd) != "" {
		return false
	}
	for _, property := range []string{"filter", "mask", "clip-path"} {
		value := strings.TrimSpace(nodeProperty(n, property))
		if value != "" && !strings.EqualFold(value, "none") &&
			!strings.EqualFold(value, "initial") && !strings.EqualFold(value, "unset") {
			return false
		}
	}
	for _, child := range n.children {
		if !svgSubtreeHasGeometryOnlyPaintBounds(child, style) {
			return false
		}
	}
	return true
}



// svgSubtreeHasSupportedPaintBounds reports whether a subtree can be measured
// conservatively by nodeGeometryBoundsWithViewport in includeStroke mode.
// It accepts ordinary stroke and resolvable use instances, but rejects paint
// effects whose extents are not yet modeled by the embedded-SVG raster path.
func svgSubtreeHasSupportedPaintBounds(n *svgNode, parent svgStyle, ids map[string]*svgNode, stack map[string]bool) bool {
	if n == nil || svgNodeDisplayNone(n, parent) {
		return true
	}
	style := styleFor(n, parent)
	for _, property := range []string{"filter", "mask", "clip-path"} {
		value := strings.TrimSpace(nodeProperty(n, property))
		if value != "" && !strings.EqualFold(value, "none") &&
			!strings.EqualFold(value, "initial") && !strings.EqualFold(value, "unset") {
			return false
		}
	}
	switch n.name {
	case "rect", "circle", "ellipse", "line", "polygon", "polyline", "path":
		_, ok := svgStrokeBoundsExpansion(n, parent)
		return ok
	case "g", "svg", "symbol":
		for _, child := range n.children {
			if !svgSubtreeHasSupportedPaintBounds(child, style, ids, stack) {
				return false
			}
		}
		return true
	case "use":
		if style.nonScalingStroke || svgStyleHasMarkerPaint(style) {
			return false
		}
		href, ok := n.attrs["href"]
		if !ok { href = n.attrs["xlink:href"] }
		id := svgNodeLocalFragmentReference(n, href)
		target := ids[id]
		if id == "" || target == nil || stack[id] {
			return false
		}
		if stack == nil { stack = make(map[string]bool) }
		stack[id] = true
		supported := svgSubtreeHasSupportedPaintBounds(target, style, ids, stack)
		delete(stack, id)
		return supported
	default:
		return false
	}
}

func nodeGeometryBounds(n *svgNode, ids map[string]*svgNode, useStack map[string]bool, budgets ...*temporarySurfaceBudget) (floatBounds,error) {
	var budget *temporarySurfaceBudget
	if len(budgets) > 0 {
		budget = budgets[0]
	}
	// The legacy bounds API has no explicit viewport arguments. When it is
	// given a parsed root SVG, seed the lightweight viewport scope from the
	// authored root dimensions so descendant transform-box:view-box (the SVG
	// default) resolves against the same viewport as raster rendering.
	if budget == nil && n != nil && n.name == "svg" {
		width := svgViewportLength(svgGeometryProperty(n, "width", nil), 0, 0, 16, 16)
		height := svgViewportLength(svgGeometryProperty(n, "height", nil), 0, 0, 16, 16)
		if width > 0 && height > 0 {
			budget = &temporarySurfaceBudget{viewportWidth: width, viewportHeight: height}
		}
	}
	// This legacy analytical helper also accepts synthetic node trees. Carry
	// that compatibility through group recursion so descendants inherit the
	// selected computed font metrics instead of being revalidated as parsed
	// document nodes. Render and referenced-instance preflight use the strict
	// default below.
	return nodeGeometryBoundsWithStyle(n, ids, useStack, budget, svgStyle{fontSize: 16}, true)
}

func svgNodeDisplayNone(n *svgNode, parentStyle svgStyle) bool {
	if n == nil {
		return true
	}
	value, ok := styleProperty(n, "display")
	if !ok {
		return false
	}
	if resolved, valid := resolveCSSCustomPropertiesWithFallbacks(n, parentStyle.customPropertyFallback, value, 0); valid {
		value = resolved
	} else {
		// An invalid-at-computed-value display declaration behaves as unset;
		// display is non-inherited, so it cannot hide this subtree.
		value = "unset"
	}
	return strings.EqualFold(strings.TrimSpace(value), "none")
}

func nodeGeometryBoundsWithStyle(n *svgNode, ids map[string]*svgNode, useStack map[string]bool, budget *temporarySurfaceBudget, parentStyle svgStyle, allowSyntheticForeignObject ...bool) (floatBounds,error) {
	var b floatBounds
	allowSynthetic := len(allowSyntheticForeignObject) > 0 && allowSyntheticForeignObject[0]
	if svgNodeDisplayNone(n, parentStyle) {
		return b, nil
	}
	computedStyle := styleForWithBudget(n, parentStyle, budget)
	selectedXHeight, xHeightErr := svgComputedFontXHeight(computedStyle, budget)
	if xHeightErr != nil {
		return b, xHeightErr
	}
	computedStyle.xHeight = selectedXHeight
	rootFontSize := rootComputedFontSizeWithBudget(n, budget)
	if useStack == nil {
		useStack = make(map[string]bool)
	}
	switch n.name {
	case "image":
		viewportWidth, viewportHeight := 0.0, 0.0
		if budget != nil { viewportWidth, viewportHeight = budget.viewportWidth, budget.viewportHeight }
		return nodeGeometryBoundsWithViewport(n, nil, useStack, viewportWidth, viewportHeight, computedStyle.fontSize, rootFontSize, budget, svgBoundsOptions{parentStyle: computedStyle})
	case "foreignObject":
		// The bounds preflight runs before renderNodeContent. Reject a
		// namespace-less synthetic foreignObject here as well, so a nested
		// <use> cannot reach the foreign-layout geometry helper with an
		// invalid node and leak its internal precondition error.
		if !allowSynthetic && (n.namespaceURI != svgNamespaceURI || n.foreignNamespace) {
			return b, ErrUnsupportedElement
		}
		fallthrough
	case "rect":
		viewportWidth, viewportHeight := 0.0, 0.0
		if budget != nil {
			viewportWidth, viewportHeight = budget.viewportWidth, budget.viewportHeight
		}
		x := svgViewportCoordinate(svgGeometryProperty(n, "x", computedStyle.customPropertyFallback), 0, viewportWidth, svgViewportOriginX(budget), computedStyle.fontSize, rootFontSize, computedStyle.xHeight)
		y := svgViewportCoordinate(svgGeometryProperty(n, "y", computedStyle.customPropertyFallback), 0, viewportHeight, svgViewportOriginY(budget), computedStyle.fontSize, rootFontSize, computedStyle.xHeight)
		w := svgViewportLength(svgGeometryProperty(n, "width", computedStyle.customPropertyFallback), 0, viewportWidth, computedStyle.fontSize, rootFontSize, computedStyle.xHeight)
		h := svgViewportLength(svgGeometryProperty(n, "height", computedStyle.customPropertyFallback), 0, viewportHeight, computedStyle.fontSize, rootFontSize, computedStyle.xHeight)
		w = svgConstrainGeometrySize(n, "width", w, viewportWidth, computedStyle.fontSize, rootFontSize, computedStyle.xHeight)
		h = svgConstrainGeometrySize(n, "height", h, viewportHeight, computedStyle.fontSize, rootFontSize, computedStyle.xHeight)
		// For rect, negative width/height compute to auto and use zero.
		if w < 0 { w = 0 }
		if h < 0 { h = 0 }
		if w > 0 && h > 0 {
			b.addPoint(x, y)
			b.addPoint(x+w, y+h)
		}
	case "circle", "ellipse":
		viewportWidth, viewportHeight := 0.0, 0.0
		if budget != nil {
			viewportWidth, viewportHeight = budget.viewportWidth, budget.viewportHeight
		}
		cx := svgViewportLength(svgGeometryProperty(n, "cx", computedStyle.customPropertyFallback), 0, viewportWidth, computedStyle.fontSize, rootFontSize, computedStyle.xHeight)
		cy := svgViewportLength(svgGeometryProperty(n, "cy", computedStyle.customPropertyFallback), 0, viewportHeight, computedStyle.fontSize, rootFontSize, computedStyle.xHeight)
		rx, ry := 0.0, 0.0
		if n.name == "circle" {
			r := svgCircleRadius(svgGeometryProperty(n, "r", computedStyle.customPropertyFallback), viewportWidth, viewportHeight, computedStyle.fontSize, rootFontSize, computedStyle.xHeight)
			rx, ry = r, r
		} else {
			rx, ry = svgEllipseRadiiForVersion(svgGeometryProperty(n, "rx", computedStyle.customPropertyFallback), svgGeometryProperty(n, "ry", computedStyle.customPropertyFallback), viewportWidth, viewportHeight, computedStyle.fontSize, rootFontSize, n.svgVersion, computedStyle.xHeight)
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
		endpoints := svgLineEndpointsWithOrigin(n, viewportWidth, viewportHeight, computedStyle.fontSize, rootFontSize, svgViewportOriginX(budget), svgViewportOriginY(budget), computedStyle.xHeight)
		b.addPoint(endpoints[0].x, endpoints[0].y)
		b.addPoint(endpoints[1].x, endpoints[1].y)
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
		id:=svgNodeLocalFragmentReference(n, href)
		if id!=""&&!useStack[id] {
			if activeSVGReferenceDepth(useStack, nil, budget) >= maxSVGReferenceDepth { return b, ErrDocumentTooComplex }
			target:=ids[id]
			if target!=nil {
				leaveUseReference := enterSVGReferenceStackWithBudget(useStack, id, budget)
				defer leaveUseReference()
				tb,err:=nodeGeometryBoundsWithStyle(target,ids,useStack,budget,computedStyle,allowSynthetic)
				if err!=nil{return b,err}
				viewportWidth, viewportHeight := 0.0, 0.0
				if budget != nil { viewportWidth, viewportHeight = budget.viewportWidth, budget.viewportHeight }
				parentStyle := computedStyle
				targetTransform, transformErr := nodeTransformWithContext(target, ids, useStack,
					viewportWidth, viewportHeight, parentStyle.fontSize, rootComputedFontSizeWithBudget(n, budget),
					budget, parentStyle, floatBounds{}, false)
				if transformErr != nil { return b, transformErr }
				tm := targetTransform
				useX := svgViewportCoordinate(svgUseGeometryAttribute(n, "x"), 0, viewportWidth, svgViewportOriginX(budget), computedStyle.fontSize, rootFontSize, computedStyle.xHeight)
				useY := svgViewportCoordinate(svgUseGeometryAttribute(n, "y"), 0, viewportHeight, svgViewportOriginY(budget), computedStyle.fontSize, rootFontSize, computedStyle.xHeight)
				useMatrix, composeErr := multiplyFiniteMatrices(matrix{a: 1, d: 1, e: useX, f: useY}, tm)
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
			cb,err:=nodeGeometryBoundsWithStyle(child,ids,useStack,budget,computedStyle,allowSynthetic);if err!=nil{return b,err}
			viewportWidth, viewportHeight := 0.0, 0.0
			if budget != nil { viewportWidth, viewportHeight = budget.viewportWidth, budget.viewportHeight }
			parentStyle := computedStyle
			var childViewBox floatBounds
			childHasViewBox := false
			if child.name == "svg" || child.name == "symbol" {
				vx, vy, vw, vh, present, viewErr := parseViewBox(child.attrs["viewBox"])
				if viewErr != nil { return b, viewErr }
				if present && vw >= 0 && vh >= 0 {
					childViewBox = floatBounds{minX:vx,minY:vy,maxX:vx+vw,maxY:vy+vh,valid:true}
					childHasViewBox = true
				}
			}
			cm, err := nodeTransformWithContext(child, ids, useStack,
				viewportWidth, viewportHeight, parentStyle.fontSize, rootComputedFontSizeWithBudget(n, budget),
				budget, parentStyle, childViewBox, childHasViewBox)
			if err != nil { return b, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err) }
			if err := b.addBoundsChecked(cb, cm); err != nil {
				return b, err
			}
		}
	}
	return b,nil
}



// validateSVGClipPathResourceReferenceDepth walks resource-level clip-path
// links before allocating nested target/mask surfaces. Deep acyclic chains
// must fail at the structural boundary without recursively constructing
// hundreds of intermediate render layers. A repeated resource edge is
// ignored (the resource's own child geometry remains valid). The current
// resource is already included in activeDepth by the caller.
var errSVGClipPathResourceCycle = fmt.Errorf("recursive SVG clipPath resource reference")

func validateSVGClipPathResourceReferenceDepth(clip *svgNode, ids map[string]*svgNode, activeDepth int) error {
	seen := map[*svgNode]bool{}
	for current := clip; current != nil; {
		if seen[current] {
			// A resource-level cycle invalidates the complete clip silhouette.
			// Returning success here used to let the current resource's own
			// geometry paint, which is not fail-closed behavior.
			return errSVGClipPathResourceCycle
		}
		seen[current] = true
		// clipPath resource-level clipping is a resource dependency.
		// Prefer the authored presentation attribute: styleProperty may
		// report the property's ordinary initial value for resource elements
		// whose presentation-property applicability is filtered elsewhere.
		raw := current.attrs["clip-path"]
		if strings.TrimSpace(raw) == "" {
			if computed, found := styleProperty(current, "clip-path"); found {
				raw = computed
			}
		}
		raw = strings.TrimSpace(raw)
		if raw == "" || strings.EqualFold(raw, "none") ||
			strings.EqualFold(raw, "initial") || strings.EqualFold(raw, "unset") {
			return nil
		}
		if resolved, valid := resolveCSSCustomPropertiesWithFallbacks(current, nil, raw, 0); valid {
			raw = resolved
		} else {
			return nil
		}
		id := svgNodeCSSURLReference(current, raw)
		if id == "" {
			return nil
		}
		next := ids[id]
		if !isSVGElementNode(next) || next.name != "clipPath" {
			return nil
		}
		activeDepth++
		if activeDepth > maxSVGReferenceDepth {
			return ErrDocumentTooComplex
		}
		current = next
	}
	return nil
}

func svgClipPathUseTargetCreatesActiveClipCycle(clip *svgNode, ids map[string]*svgNode, active map[string]bool, clipStyle svgStyle) bool {
	if clip == nil { return false }
	for _, child := range clip.children {
		if !isSVGElementNode(child) || child.name != "use" || svgNodeDisplayNone(child, clipStyle) { continue }
		href, ok := child.attrs["href"]
		if !ok { href = child.attrs["xlink:href"] }
		id := svgNodeLocalFragmentReference(child, href)
		target := ids[id]
		if !isSVGElementNode(target) { continue }
		raw := target.attrs["clip-path"]
		if strings.TrimSpace(raw) == "" {
			if computed, found := styleProperty(target, "clip-path"); found { raw = computed }
		}
		if resolved, valid := resolveCSSCustomPropertiesWithFallbacks(target, nil, raw, 0); valid { raw = resolved }
		ref := svgNodeCSSURLReference(target, strings.TrimSpace(raw))
		if ref != "" && active[ref] { return true }
	}
	return false
}

func svgClipPathUseHasDirectGeometryReference(n *svgNode, ids map[string]*svgNode) bool {
	if !isSVGElementNode(n) || n.name != "use" {
		return false
	}
	href, ok := n.attrs["href"]
	if !ok {
		href = n.attrs["xlink:href"]
	}
	id := svgNodeLocalFragmentReference(n, href)
	target := ids[id]
	if !isSVGElementNode(target) {
		return false
	}
	switch target.name {
	case "path", "text", "rect", "circle", "ellipse", "line", "polygon", "polyline":
		return true
	default:
		// SVG 1.1 §14.3.5 requires a use child of clipPath to
		// reference a path, text, or basic shape directly. References
		// through groups, symbols, or another use are indirect errors.
		return false
	}
}

// svgClipPathChildIsPermitted reports the SVG 1.1 ClipPath content model.
// Direct children are graphics geometry, use, descriptive metadata, or
// animation elements. Container/view elements (g, svg, symbol, switch, etc.)
// are not made valid merely because they contain renderable descendants.
func svgClipPathChildIsPermitted(n *svgNode) bool {
	if !isSVGElementNode(n) {
		return true
	}
	if svgClipPathChildIsGeometry(n) {
		return true
	}
	switch n.name {
	case "desc", "title", "metadata",
		"animate", "animateMotion", "animateTransform", "set":
		return true
	default:
		return false
	}
}

func svgClipPathChildIsGeometry(n *svgNode) bool {
	if !isSVGElementNode(n) {
		return false
	}
	switch n.name {
	case "path", "text", "rect", "circle", "ellipse", "line", "polygon", "polyline":
		// SVG 1.1 §14.3.5 permits graphics elements as direct clipPath
		// children, but not container elements such as <g>. A group may
		// contain valid geometry, yet accepting it here silently broadens
		// the grammar and changes an invalid resource into a usable clip.
		return true
	case "use":
		return true
	default:
		return false
	}
}

func clipGeometryNode(n *svgNode) *svgNode {
	// Preserve XML identity and ancestry in the clip shadow tree. Presentation
	// attribute applicability, CSS selectors, and inherited resource context
	// depend on these fields just as they do during ordinary SVG rendering.
	clone:=&svgNode{
		name:n.name, namespaceURI:n.namespaceURI, foreignNamespace:n.foreignNamespace,
		effectiveBaseURI:n.effectiveBaseURI, documentBaseURI:n.documentBaseURI,
		text:n.text, hasText:n.hasText, preserveMixedContent:n.preserveMixedContent,
		parent:n.parent, attrs:make(map[string]string,len(n.attrs)),
		children:make([]*svgNode,0,len(n.children)),
	}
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
	for _,child:=range n.children {
		childClone:=clipGeometryNode(child)
		childClone.parent=clone
		clone.children=append(clone.children,childClone)
	}
	return clone
}

func nodeTransform(n *svgNode) (matrix,error) {
	m:=identity()
	// SVG 2 maps patternTransform and gradientTransform to the CSS transform
	// property; styleProperty also resolves stylesheet and inline declarations.
	if raw:=strings.TrimSpace(nodeProperty(n, "transform"));raw!="" { return parseSVGTransformOrCSS(raw) }
	return m,nil
}

// nodeTransformWithContext resolves SVG transform-origin/transform-box against
// precomputed local geometry. The same helper is used by raster traversal and
// viewport-aware geometry accumulation so their affine matrices stay aligned.
// Elements without either property retain the established transform path.
// svgActiveAncestorViewBox returns the nearest SVG viewport's user-space
// viewBox for resource nodes (such as clipPath) referenced outside normal
// descendant traversal. The resource itself is not a viewport, so its
// transform-box:view-box must use the referencing document's active viewBox.
func svgActiveAncestorViewBox(n *svgNode) (floatBounds, bool) {
	for ancestor := n; ancestor != nil; ancestor = ancestor.parent {
		if ancestor.name != "svg" || !isSVGElementNode(ancestor) {
			continue
		}
		vx, vy, vw, vh, present, err := parseViewBox(ancestor.attrs["viewBox"])
		if err != nil || !present || vw <= 0 || vh <= 0 {
			return floatBounds{}, false
		}
		return floatBounds{minX: vx, minY: vy, maxX: vx + vw, maxY: vy + vh, valid: true}, true
	}
	return floatBounds{}, false
}

func svgDefaultTransformOrigin(n *svgNode) string {
	// SVG 2's user-agent stylesheet places ordinary SVG elements at the
	// viewport origin. Root SVG viewports (and SVG children of foreignObject)
	// retain the CSS initial center origin.
	if n != nil && n.name == "svg" && (n.parent == nil || n.parent.name == "foreignObject") {
		return "50% 50%"
	}
	return "0 0"
}

func computedSVGTransformOrigin(n *svgNode, depth int) string {
	const initial = "50% 50%"
	if n == nil || depth > maxCSSNestingDepth {
		return initial
	}
	raw, ok := styleProperty(n, "transform-origin")
	if !ok || strings.TrimSpace(raw) == "" {
		return svgDefaultTransformOrigin(n)
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "initial", "unset":
		return initial
	case "revert", "revert-layer":
		return svgDefaultTransformOrigin(n)
	case "inherit":
		if n.parent != nil {
			return computedSVGTransformOrigin(n.parent, depth+1)
		}
		return initial
	}
	resolved, err := resolveCSSVariables(n, raw)
	if err != nil {
		// A declaration invalid at computed-value time behaves as unset.
		return initial
	}
	return strings.TrimSpace(resolved)
}

func computedSVGTransformBoxValue(n *svgNode, depth int) string {
	const initial = "view-box"
	if n == nil || depth > maxCSSNestingDepth {
		return initial
	}
	raw, ok := styleProperty(n, "transform-box")
	if !ok || strings.TrimSpace(raw) == "" {
		return initial
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "initial", "unset", "revert", "revert-layer":
		return initial
	case "inherit":
		if n.parent != nil {
			return computedSVGTransformBoxValue(n.parent, depth+1)
		}
		return initial
	}
	resolved, err := resolveCSSVariables(n, raw)
	if err != nil {
		return initial
	}
	resolved = strings.TrimSpace(resolved)
	if _, err := parseSVGTransformBox(resolved); err != nil {
		return initial
	}
	return resolved
}

// computedSVGTransformBox applies the SVG stroke-box/non-scaling-stroke
// interaction after resolving the non-inherited transform-box value. A
// non-scaling stroke has no transform-scaled stroke extent to contribute to
// its reference box, so stroke-box resolves to the fill box for that element.
func computedSVGTransformBox(n *svgNode, depth int, parentStyle svgStyle) string {
	raw := computedSVGTransformBoxValue(n, depth)
	kind, err := parseSVGTransformBox(raw)
	if err == nil && kind == svgTransformStrokeBox && styleFor(n, parentStyle).nonScalingStroke {
		return "fill-box"
	}
	return raw
}

// nodeTransformWithContext resolves SVG transform-origin/transform-box against
// precomputed local geometry. The same helper is used by raster traversal and
// viewport-aware geometry accumulation so their affine matrices stay aligned.
func nodeTransformWithContext(n *svgNode, ids map[string]*svgNode, useStack map[string]bool,
	viewportWidth, viewportHeight, fontSize, rootFontSize float64,
	budget *temporarySurfaceBudget, parentStyle svgStyle,
	viewBox floatBounds, hasViewBox bool) (matrix, error) {
	rawTransform := strings.TrimSpace(nodeProperty(n, "transform"))
	if rawTransform == "" {
		return identity(), nil
	}
	// SVG elements have a user-agent transform-origin default of 0 0 and
	// transform-box defaults to view-box. Resolve those defaults through the
	// same active viewport context as explicit CSS values; bypassing this path
	// would incorrectly rotate nested-viewBox content around the document
	// origin. Root SVG viewports retain the CSS initial center origin.
	rawOrigin := computedSVGTransformOrigin(n, 0)
	rawBox := computedSVGTransformBox(n, 0, parentStyle)
	// For descendants of an SVG viewport, transform-box:view-box refers to
	// the active viewport's user-space viewBox, not to the descendant
	// element's own bounds. Both traversals maintain this scope.
	if !hasViewBox && budget != nil && budget.viewportWidth > 0 && budget.viewportHeight > 0 {
		viewBox = floatBounds{
			minX: budget.viewportOriginX, minY: budget.viewportOriginY,
			maxX: budget.viewportOriginX + budget.viewportWidth,
			maxY: budget.viewportOriginY + budget.viewportHeight,
			valid: true,
		}
		hasViewBox = true
	}
	kind, err := parseSVGTransformBox(rawBox)
	if err != nil {
		rawBox = "view-box"
		kind = svgTransformViewBox
	}
	var context svgTransformContext
	if kind == svgTransformViewBox {
		context = svgTransformContext{
			viewportWidth: viewportWidth, viewportHeight: viewportHeight,
			fontSize: fontSize, rootFontSize: rootFontSize,
			viewBox: viewBox, hasViewBox: hasViewBox,
		}
		if budget != nil {
			context.viewportOriginX = budget.viewportOriginX
			context.viewportOriginY = budget.viewportOriginY
		}
	} else {
		context, err = nodeTransformContextForNode(n, ids, useStack,
			viewportWidth, viewportHeight, fontSize, rootFontSize, budget,
			parentStyle, viewBox, hasViewBox)
		if err != nil {
			return matrix{}, err
		}
	}
	box, err := svgTransformReferenceBox(kind, context)
	if err != nil {
		return matrix{}, err
	}
	if _, _, originErr := parseTransformOrigin(rawOrigin, box, fontSize, rootFontSize); originErr != nil {
		// Invalid-at-computed-value transform-origin falls back to the CSS
		// initial value rather than aborting the SVG document.
		rawOrigin = "50% 50%"
	}
	return resolveSVGTransform(rawTransform, rawOrigin, rawBox, context)
}

const (
	// maxEmbeddedSVGResourceBytes bounds the aggregate decoded source bytes
	// retained by one render, including recursively referenced SVG documents.
	maxEmbeddedSVGResourceBytes int64 = 16 << 20
	// maxEmbeddedSVGReferenceDepth bounds nested SVG image documents separately
	// from use/clip/mask/filter reference traversal.
	maxEmbeddedSVGReferenceDepth = 16
)

const maxFilterConvolutionOperations int64 = 128 << 20

type temporarySurfaceBudget struct {
	usedFilterConvolutionOperations int64
	fontProvider foreignFontProvider
	resolvedForeignFonts map[foreignFontCacheKey]foreignFontCacheEntry
	ownedFontFaces []FontFace
	fontFacesClosed bool
	// Embedded SVG subresources will share this render-scoped budget instead of
	// recursively creating independent Render operations.
	usedEmbeddedSVGBytes int64
	preferredLanguages []string
	svgVersion SVGVersion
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
	patternContextFailureErr error
	patternContextFailureErrGeneration uint64
	patternDepthLimitedDefinitions map[*svgNode]map[string]bool
	// contextPaintUsage caches whether a document contains context-fill or
	// context-stroke declarations. Nested <use> instances need aggregate
	// geometry bounds only when such a paint can consume them.
	contextPaintUsage map[*svgNode]bool
	contextPaintUsageChecked map[*svgNode]bool
	gradientResolutionUsage map[*svgNode]bool
	gradientResolutionUsageChecked map[*svgNode]bool
	// documentRootByNode memoizes parent-chain resolution for deeply nested
	// reference targets. Without this, each nested <use> climbs to the root
	// again, turning a linear reference chain into repeated quadratic work.
	documentRootByNode map[*svgNode]*svgNode
	rootFontSizeByDocument map[*svgNode]float64
	rootFontSizeChecked map[*svgNode]bool
}

// reserveFilterConvolutionOperations charges the render-scoped CPU work
// before entering the pixel-by-kernel loops. This is an implementation resource
// budget, not a protocol-level maximum kernel size.
func (b *temporarySurfaceBudget) reserveFilterConvolutionOperations(bounds image.Rectangle, coefficientCount int) error {
	if b == nil || coefficientCount < 1 {
		return fmt.Errorf("invalid SVG filter convolution work request")
	}
	if bounds.Max.X < bounds.Min.X || bounds.Max.Y < bounds.Min.Y {
		return fmt.Errorf("invalid SVG filter convolution bounds")
	}
	maxInt64 := int64(^uint64(0) >> 1)
	// Subtract in unsigned space: image.Rectangle.Dx/Dy can overflow int
	// when a valid half-open rectangle spans both signed extremes.
	width := uint64(bounds.Max.X) - uint64(bounds.Min.X)
	height := uint64(bounds.Max.Y) - uint64(bounds.Min.Y)
	if width > uint64(maxInt64) || height > uint64(maxInt64) {
		return ErrDocumentTooComplex
	}
	w, h := int64(width), int64(height)
	if h != 0 && w > maxInt64/h {
		return ErrDocumentTooComplex
	}
	pixels := w * h
	coefficients := int64(coefficientCount)
	if pixels > maxFilterConvolutionOperations/coefficients {
		return ErrDocumentTooComplex
	}
	work := pixels * coefficients
	if b.usedFilterConvolutionOperations < 0 ||
		b.usedFilterConvolutionOperations > maxFilterConvolutionOperations-work {
		return ErrDocumentTooComplex
	}
	b.usedFilterConvolutionOperations += work
	return nil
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

// svgNodeTreeContainsContextPaint conservatively detects context paint
// tokens in presentation attributes, inline styles, and embedded stylesheets.
// It scans the document tree rather than only the referenced subtree because
// stylesheet rules in <style> elements can target referenced descendants.
func svgNodeTreeContainsContextPaint(n *svgNode) bool {
	if n == nil { return false }
	contains := func(value string) bool {
		value = strings.ToLower(value)
		return strings.Contains(value, "context-fill") || strings.Contains(value, "context-stroke")
	}
	for _, value := range n.attrs {
		if contains(value) { return true }
	}
	if contains(n.text) { return true }
	for _, child := range n.children {
		if svgNodeTreeContainsContextPaint(child) { return true }
	}
	return false
}

// svgDocumentRoot resolves a node's owning SVG document root. Render-time
// memoization also records every traversed ancestor so successive nested
// <use> instances do not repeatedly walk the same parent chain.
func svgDocumentRoot(n *svgNode, budget *temporarySurfaceBudget) *svgNode {
	if n == nil { return nil }
	if budget == nil {
		for n.parent != nil { n = n.parent }
		return n
	}
	if root, ok := budget.documentRootByNode[n]; ok { return root }
	if budget.documentRootByNode == nil { budget.documentRootByNode = make(map[*svgNode]*svgNode) }
	chain := make([]*svgNode, 0, 8)
	current := n
	var root *svgNode
	for current != nil {
		if cached, ok := budget.documentRootByNode[current]; ok {
			root = cached
			break
		}
		chain = append(chain, current)
		if current.parent == nil {
			root = current
			break
		}
		current = current.parent
	}
	for _, node := range chain { budget.documentRootByNode[node] = root }
	return root
}

// svgDocumentUsesContextPaint memoizes the conservative document-wide scan
// for this render. When no context paint exists, per-use object-bounds work is
// unnecessary; skipping it prevents quadratic repeated subtree walks for deep
// chains of nested <use> elements.
func svgDocumentUsesContextPaint(n *svgNode, budget *temporarySurfaceBudget) bool {
	root := svgDocumentRoot(n, budget)
	if root == nil { return false }
	if budget == nil { return svgNodeTreeContainsContextPaint(root) }
	if budget.contextPaintUsageChecked == nil {
		budget.contextPaintUsageChecked = make(map[*svgNode]bool)
		budget.contextPaintUsage = make(map[*svgNode]bool)
	}
	if budget.contextPaintUsageChecked[root] { return budget.contextPaintUsage[root] }
	found := svgNodeTreeContainsContextPaint(root)
	budget.contextPaintUsage[root] = found
	budget.contextPaintUsageChecked[root] = true
	return found
}

// svgDocumentNeedsGradientResolution avoids repeatedly walking every nested
// <use> target to discover gradients when the document has no gradient paint
// servers. The scan is conservative: a gradient definition and any url()
// paint/resource token are enough to keep the full resolver enabled.
func svgDocumentNeedsGradientResolution(n *svgNode, budget *temporarySurfaceBudget) bool {
	root := svgDocumentRoot(n, budget)
	if root == nil { return false }
	if budget != nil && budget.gradientResolutionUsageChecked != nil && budget.gradientResolutionUsageChecked[root] {
		return budget.gradientResolutionUsage[root]
	}
	hasGradient, hasURL := false, false
	var scan func(*svgNode)
	scan = func(node *svgNode) {
		if node == nil || hasGradient && hasURL { return }
		if node.name == "linearGradient" || node.name == "radialGradient" { hasGradient = true }
		for _, value := range node.attrs {
			if strings.Contains(strings.ToLower(value), "url(") { hasURL = true; break }
		}
		if !hasURL && strings.Contains(strings.ToLower(node.text), "url(") { hasURL = true }
		for _, child := range node.children { scan(child) }
	}
	scan(root)
	needed := hasGradient && hasURL
	if budget != nil {
		if budget.gradientResolutionUsageChecked == nil {
			budget.gradientResolutionUsageChecked = make(map[*svgNode]bool)
			budget.gradientResolutionUsage = make(map[*svgNode]bool)
		}
		budget.gradientResolutionUsage[root] = needed
		budget.gradientResolutionUsageChecked[root] = true
	}
	return needed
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

// notePatternContextDepthFailure records a structural-limit failure as one
// atomic state transition. The error generation must identify the generation
// produced by this exact failure so paint sampling can propagate the cause.
func (b *temporarySurfaceBudget) notePatternContextDepthFailure() {
	if b == nil {
		return
	}
	b.patternContextFailureGeneration++
	b.patternContextFailureErr = ErrDocumentTooComplex
	b.patternContextFailureErrGeneration = b.patternContextFailureGeneration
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
const maxTemporarySurfacePixels = 16 << 20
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
	// Reject namespace-less synthetic foreignObject nodes before any computed
	// style, transform, use-bounds, or paint preflight can reach the geometry
	// helper. Parsed SVG foreignObject elements carry the SVG namespace URI.
	// Foreign-namespaced elements retain the normal SVG 1.1 ignore behavior.
	if n != nil && n.name == "foreignObject" && n.namespaceURI == "" && !n.foreignNamespace {
		return ErrUnsupportedElement
	}
	parentTransform := m
	// SVG resource/template elements define reusable content but do not
	// paint when encountered directly or through <use>. A referenced symbol
	// is promoted to an SVG viewport by the <use> branch before it reaches here.
	if n != nil && isSVGElementNode(n) {
		switch n.name {
		case "defs", "symbol", "clipPath", "filter", "linearGradient",
			"radialGradient", "pattern", "mask", "marker":
			return nil
		}
	}
	// SVG 1.1 §23.1: unknown foreign-namespaced elements are retained by
	// the XML parser but ignored by the SVG renderer. Return before applying
	// SVG styles, transforms, references, or traversing descendants. XHTML
	// under foreignObject is handled by its dedicated bounded layout path.
	if n.foreignNamespace || n.namespaceURI != "" && n.namespaceURI != svgNamespaceURI {
		return nil
	}
	// SVG 1.1 §5.8.1: conditional-processing tests affect direct rendering,
	// but do not make an element unavailable to a referencing element such as
	// <use>. renderWithSVGReferenceStack marks the referenced target ID while
	// its shadow-tree instance is rendered; bypass only the target's own test.
	// Descendants still undergo their own conditional-processing tests.
	referencedUseTarget := n.attrs["id"] != "" && useStack[n.attrs["id"]]
	if !referencedUseTarget && conditionalProcessingAppliesToDirectRendering(n) &&
		!conditionalProcessingMatches(n, budget.preferredLanguages) { return nil }
	if !m.finite() { return fmt.Errorf("%w: non-finite parent transform", ErrUnsupportedTransform) }
	if svgNodeDisplayNone(n, parent) { return nil }
	raw := ""
	if !n.suppressClipPath {
		raw, _ = styleProperty(n, "clip-path")
	}
	// CSS custom properties are substituted at computed-value time. An invalid
	// substitution makes this non-inherited property compute to its initial none.
	if resolved, valid := resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, raw, 0); valid {
		raw = resolved
	} else {
		raw = "none"
	}
	raw=strings.TrimSpace(raw)
	ref:=svgNodeCSSURLReference(n, raw)
	if ref != "" && clipStack[ref] {
		// A repeated edge inside clip geometry contributes no silhouette:
		// painting the child here would leak unclipped pixels through a
		// self-reference or mutual ClipPath cycle. Outside a clip geometry
		// traversal, retain the host element's ordinary paint; only the
		// unavailable clipping effect is ignored.
		if parent.clipGeometry {
			return nil
		}
		return renderNodeContent(dst, n, parent, m, gradients, patterns, ids, useStack, clipStack, budget)
	}
	// Mask rendering stages the target by recursively invoking renderNode
	// on a clone with only its mask removed. That clone deliberately retains
	// clip-path, so the mask transaction can compose both effects. Defer this
	// element's clip-path branch when a real mask is also present; otherwise
	// the early clip compositor would return before the mask branch is reached.
	maskRawForClip := strings.TrimSpace(nodeProperty(n, "mask"))
	maskRefForClip := svgNodeCSSURLReference(n, maskRawForClip)
	maskComposesClip := maskRawForClip != "" && !strings.EqualFold(maskRawForClip, "none") &&
		!strings.EqualFold(maskRawForClip, "initial") && !strings.EqualFold(maskRawForClip, "unset") &&
		maskRefForClip != "" && ids[maskRefForClip] != nil && ids[maskRefForClip].name == "mask"
	if ref!="" && !maskComposesClip {
		if activeSVGReferenceDepth(useStack, clipStack, budget)>=maxSVGReferenceDepth { return ErrDocumentTooComplex }
		clip:=ids[ref]
		if clip==nil||clip.name!="clipPath" { return renderNodeContent(dst,n,parent,m,gradients,patterns,ids,useStack,clipStack,budget) }
		// display does not apply to the clipPath resource itself: a referenced
		// clipPath remains available even when its own computed display is none.
		// Child geometry still evaluates display normally in clipStyle below.
		// Validate direct <use> references before geometry bounds are
		// computed. Invalid references make this clipPath unavailable, but
		// do not make the referencing graphics element or document invalid.
		// A display:none child contributes no geometry and is exempt.
		clipStyleForValidation := styleForWithBudget(clip, parent, budget)
		for _, child := range clip.children {
			if !svgClipPathChildIsPermitted(child) {
				return fmt.Errorf("%w: <%s> is not permitted as a direct clipPath child", ErrUnsupportedElement, child.name)
			}
			if child.name == "use" && !svgNodeDisplayNone(child, clipStyleForValidation) &&
				!svgClipPathUseHasDirectGeometryReference(child, ids) {
				// SVG 1.1 treats an indirect use target as an invalid clipPath
				// resource. Ignore the resource and paint the host normally;
				// rejecting the entire document is unnecessarily destructive.
				return fmt.Errorf("%w: <use> in clipPath must reference a direct geometry element", ErrUnsupportedElement)
			}
		}
		// The resource passed the display check above. Its display value
		// does not propagate to the child geometry; each child is evaluated
		// in the clipPath's inherited style context below.
		// Keep the ClipPath reference active during target geometry preflight,
		// not only during rasterization. ObjectBoundingBox needs to traverse
		// the target's <use> chain before the clip transform can be composed;
		// that traversal must still see this ClipPath in the shared reference
		// budget so it cannot accept a chain that rasterization later expands
		// beyond the document-wide limit.
		leaveClipReference := enterSVGReferenceStackWithBudget(clipStack, ref, budget)
		defer leaveClipReference()
		if validationErr := validateSVGClipPathResourceReferenceDepth(clip, ids, activeSVGReferenceDepth(useStack, clipStack, budget)); validationErr != nil {
			if validationErr == errSVGClipPathResourceCycle {
				// Cyclic resource-level clipping produces an empty silhouette.
				return nil
			}
			return validationErr
		}
		// A directly referenced geometry element may itself reference this
		// ClipPath. That edge must be checked while the resource is active;
		// otherwise recursive clipping can leak the host's unmasked geometry.
		if svgClipPathUseTargetCreatesActiveClipCycle(clip, ids, clipStack, clipStyleForValidation) {
			return nil
		}
		// A repeated resource edge is ignored at the edge itself. The
		// current clipPath's own child silhouettes remain usable; the raster
		// phase below applies the same rule while intersecting nested clips.
		units:=clip.attrs["clipPathUnits"]
		clipBase:=m
		parentViewportWidth, parentViewportHeight := budget.viewportWidth, budget.viewportHeight
		parentViewportOriginX, parentViewportOriginY := budget.viewportOriginX, budget.viewportOriginY
		if parentViewportWidth <= 0 || parentViewportHeight <= 0 {
			parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		if units=="objectBoundingBox" {
			// A <use> instance inherits the active viewport of its host. Capture
			// the complete viewport frame before instance preflight (bounds,
			// transforms, and resource resolution), then explicitly restore that
			// frame while rendering the shadow-tree instance. This prevents
			// reference-side calculations from changing percentage resolution
			// for userSpaceOnUse paint servers inside the referenced subtree.
			parentViewportWidth, parentViewportHeight := budget.viewportWidth, budget.viewportHeight
			if parentViewportWidth <= 0 || parentViewportHeight <= 0 {
				parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
			}
			targetStyle := styleForWithBudget(n, parent, budget)
			targetXHeight, styleErr := svgComputedFontXHeight(targetStyle, budget)
			if styleErr != nil { return styleErr }
			targetStyle.xHeight = targetXHeight
			targetTransform, transformErr := nodeTransformWithContext(n, ids, useStack,
				parentViewportWidth, parentViewportHeight, targetStyle.fontSize, rootComputedFontSizeWithBudget(n, budget),
				budget, parent, floatBounds{}, false)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			clipBase, transformErr = multiplyFiniteMatrices(m, targetTransform)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			var bounds floatBounds
			// Resolve the referenced instance through the shared geometry
			// walker. In particular, nested <svg> descendants inside a
			// <symbol> contribute their own percentage-resolved x/y/width/
			// height and viewBox mapping to the target's objectBoundingBox.
			// The walker also applies the instance viewport's overflow
			// constraints, so overflow-visible descendants cannot expand
			// the reference box beyond the symbol instance.
			geometryBounds, boundsErr := nodeGeometryBoundsWithViewport(n, ids, make(map[string]bool),
				parentViewportWidth, parentViewportHeight, targetStyle.fontSize,
				rootComputedFontSizeWithBudget(n, budget), budget,
				svgBoundsOptions{parentStyle: targetStyle, skipUseHostTransform: true})
			if boundsErr != nil {
				return boundsErr
			}
			bounds = geometryBounds
			if !bounds.valid {
				return nil
			}
			if bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY {
				// A zero-area geometric reference box cannot define the
				// objectBoundingBox coordinate system. SVG treats this
				// clipping effect as unavailable; it must not suppress the
				// target's own paint (notably a stroked horizontal/vertical
				// line). Suppress only the host's clip-path and render it
				// normally; descendant clipping remains active.
				unclipped := *n
				unclipped.suppressClipPath = true
				return renderNodeContent(dst, &unclipped, parent, m,
					gradients, patterns, ids, useStack, clipStack, budget)
			}
			bbox:=matrix{a:bounds.maxX-bounds.minX,d:bounds.maxY-bounds.minY,e:bounds.minX,f:bounds.minY}
			composedClipBase, matrixErr := multiplyFiniteMatrices(clipBase, bbox)
			if matrixErr != nil {
				return fmt.Errorf("%w: %v", ErrUnsupportedTransform, matrixErr)
			}
			clipBase = composedClipBase
		} else if units=="" || units=="userSpaceOnUse" {
			// SVG 2 treats <use> x/y as a supplemental transform on the
			// referencing use element itself. The current user coordinate
			// system for userSpaceOnUse clip geometry therefore includes the
			// host transform list followed by the use x/y translation.
			targetStyle := styleForWithBudget(n, parent, budget)
			targetXHeight, styleErr := svgComputedFontXHeight(targetStyle, budget)
			if styleErr != nil { return styleErr }
			targetStyle.xHeight = targetXHeight
			targetTransform, transformErr := nodeTransformWithContext(n, ids, useStack,
				parentViewportWidth, parentViewportHeight, targetStyle.fontSize,
				rootComputedFontSizeWithBudget(n, budget), budget, parent, floatBounds{}, false)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			clipBase, transformErr = multiplyFiniteMatrices(m, targetTransform)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			// The <use> x/y geometry properties are a supplemental transform
			// on the referencing element. A userSpaceOnUse clipPath attached to
			// that element follows the same transformed coordinate system as its
			// geometry; omitting this translation leaves the clip at the
			// unshifted origin, clipping translated instances against the wrong
			// region (and allowing paint outside a translated host clip).
			usePlacement, placementErr := svgUsePlacementWithViewportOrigin(n,
				parentViewportWidth, parentViewportHeight, parentViewportOriginX, parentViewportOriginY,
				targetStyle.fontSize, rootComputedFontSizeWithBudget(n, budget), targetStyle.xHeight)
			if placementErr != nil { return placementErr }
			clipBase, transformErr = multiplyFiniteMatrices(clipBase, usePlacement)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		} else { return fmt.Errorf("unsupported clipPathUnits %q",units) }
		layer,releaseLayer,allocErr:=budget.allocate(dst.Bounds());if allocErr!=nil{return allocErr};defer releaseLayer()
		// Render the target without reapplying its own clip-path. Descendant
		// clip paths remain active, and a recursive reference still fails closed.
		clone:=*n
		// The target layer must contain the target's unclipped paint. Removing
		// only an authored attribute/style declaration is insufficient: the
		// winning clip-path may come from a stylesheet and would be re-applied
		// to this clone, intersecting the clip mask with itself (or another
		// lower-priority clip). Suppress only the clone root; descendants keep
		// their own computed clipping.
		clone.suppressClipPath = true
		clone.attrs=make(map[string]string,len(n.attrs))
		for key,value:=range n.attrs { if key!="clip-path" { clone.attrs[key]=value } }
		if style,ok:=clone.attrs["style"];ok {
			decls:=cssDeclarations(style)
			delete(decls,"clip-path")
			kept:=make([]string,0,len(decls))
			for key,value:=range decls { kept=append(kept,key+":"+value) }
			clone.attrs["style"]=strings.Join(kept,";")
		}
		// The target is rendered before its ClipPath mask is applied. If its
		// Mask/Filter subtree reads BackgroundImage or BackgroundAlpha, isolate
		// those intermediate contributions so unclipped pixels cannot escape
		// into the enclosing backdrop. The caller publishes the final clipped
		// target layer after this function returns.
		restoreClipBackground := func() {}
		targetReadsBackground := subtreeHasBackgroundFilter(&clone, ids)
		if !targetReadsBackground {
			// The target's own Mask is a referenced subtree and is not included
			// by the descendant scan rooted at the target node.
			if maskRef := svgNodeCSSURLReference(&clone, strings.TrimSpace(nodeProperty(&clone, "mask"))); maskRef != "" {
				if mask := ids[maskRef]; mask != nil && mask.name == "mask" {
					targetReadsBackground = subtreeHasBackgroundFilter(mask, ids)
				}
			}
		}
		if targetReadsBackground && nearestBackgroundNewFrame(budget) != nil {
			var snapshotErr error
			restoreClipBackground, snapshotErr = budget.pushBackgroundSnapshot(dst.Bounds())
			if snapshotErr != nil {
				return snapshotErr
			}
		}
		renderTargetErr := renderNode(layer,&clone,parent,m,gradients,patterns,ids,useStack,clipStack,budget)
		restoreClipBackground()
		if renderTargetErr != nil {
			return renderTargetErr
		}
		mask,releaseMask,allocErr:=budget.allocate(dst.Bounds());if allocErr!=nil{return allocErr};defer releaseMask()
		// Rendering the target layer may traverse referenced nested SVG
		// viewports. ClipPath geometry, however, is evaluated in the host
		// element's user-space viewport, not whichever viewport was most
		// recently active while painting the target. Restore the captured host
		// viewport explicitly before resolving/rasterizing the clip resource.
		clipViewportWidth, clipViewportHeight := parentViewportWidth, parentViewportHeight
		clipViewportOriginX, clipViewportOriginY := parentViewportOriginX, parentViewportOriginY
		if units == "objectBoundingBox" {
			// clipBase already maps the normalized objectBoundingBox coordinate
			// system into the target's user space. Percentage lengths in the
			// ClipPath children must therefore resolve against the unit square,
			// not the document viewport; otherwise a 75% clip rectangle is
			// expanded by the document's viewport dimensions before bbox scaling.
			clipViewportWidth, clipViewportHeight = 1, 1
			clipViewportOriginX, clipViewportOriginY = 0, 0
		}
		restoreClipViewport := budget.pushViewport(clipViewportWidth, clipViewportHeight,
			clipViewportOriginX, clipViewportOriginY)
		defer restoreClipViewport()
		clipMatrix := clipBase
		clipStyle := inheritedSVGStyleForNode(clip)
		clipViewBox, clipHasViewBox := svgActiveAncestorViewBox(clip)
		clipTransform, transformErr := nodeTransformWithContext(clip, ids, useStack,
			parentViewportWidth, parentViewportHeight, clipStyle.fontSize, rootComputedFontSizeWithBudget(clip, budget),
			budget, clipStyle, clipViewBox, clipHasViewBox)
		if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		clipMatrix, transformErr = multiplyFiniteMatrices(clipMatrix, clipTransform)
		if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		// clipPath presentation properties (notably clip-rule) inherit into
		// its geometry children, just like properties on an ordinary group.
		// Carry clipping context through descendants so each geometry node's
		// own clip-rule declaration is honored without affecting normal paints.
		clipStyle.clipGeometry=true
		for _,child:=range clip.children {
			if !isSVGElementNode(child) {
				// Foreign-namespace children do not become SVG clip geometry.
				// Namespace-empty nodes are retained for internal/programmatic
				// SVG trees, consistent with the renderer's SVG-node predicate.
				continue
			}
			switch child.name {
			case "desc", "title", "metadata",
				"animate", "animateColor", "animateMotion", "animateTransform", "set", "script":
				// Descriptive children do not define clip geometry. This
				// renderer is static, so animation elements do not contribute
				// independently painted silhouettes.
				continue
			}
			if !svgClipPathChildIsGeometry(child) {
				return fmt.Errorf("%w: <%s> is not permitted as SVG 1.1 clipPath geometry", ErrUnsupportedElement, child.name)
			}
			if child.name == "use" && !svgClipPathUseHasDirectGeometryReference(child, ids) {
				return fmt.Errorf("%w: <use> in clipPath must reference a direct geometry element", ErrUnsupportedElement)
			}
			geometry := clipGeometryNode(child)
			if err := renderNode(mask, geometry, clipStyle, clipMatrix, gradients, patterns, ids, useStack, clipStack, budget); err != nil { return err }
		}
		// SVG 1.1 §14.3.5: clip-path on the clipPath resource itself
		// intersects the aggregate child silhouette. Re-render the resource
		// children through a synthetic group so the ordinary clip-path pipeline
		// computes the referenced clip in the resource's active coordinate
		// system (including objectBoundingBox against the aggregate bounds).
		finalMask := mask
		// Resource-level presentation attributes must be read from the authored
		// ClipPath node before styleProperty: resource elements can receive the
		// property's initial value from applicability filtering, masking the
		// actual clip-path URL (the same distinction used by preflight).
		resourceClip := clip.attrs["clip-path"]
		if strings.TrimSpace(resourceClip) == "" {
			if computed, found := styleProperty(clip, "clip-path"); found {
				resourceClip = computed
			}
		}
		resourceClip = strings.TrimSpace(resourceClip)
		if resourceClip != "" && !strings.EqualFold(resourceClip, "none") &&
			!strings.EqualFold(resourceClip, "initial") && !strings.EqualFold(resourceClip, "unset") {
			resourceClipRef := svgNodeCSSURLReference(clip, resourceClip)
			{
				// Always traverse the edge, including a repeated reference. The
				// ordinary renderNode cycle guard sees clipGeometry=true and drops
				// that edge to an empty silhouette instead of bypassing the
				// intersection and accidentally retaining this resource's paint.
				intersectionMask, releaseIntersectionMask, intersectionErr := budget.allocate(dst.Bounds())
				if intersectionErr != nil {
					return intersectionErr
				}
				defer releaseIntersectionMask()
				resourceGroup := &svgNode{
					name: "g", namespaceURI: svgNamespaceURI,
					attrs: map[string]string{"clip-path": resourceClip},
					children: make([]*svgNode, 0, len(clip.children)),
				}
				// Build a proper temporary parent chain for the resource's child
				// geometry. Parsed nodes normally point at the source ClipPath,
				// but detached/internal nodes (and retries after an allocation
				// failure) must resolve inherited style and selector ancestry
				// against this synthetic intersection group consistently.
				for _, child := range clip.children {
					childClone := clipGeometryNode(child)
					childClone.parent = resourceGroup
					resourceGroup.children = append(resourceGroup.children, childClone)
				}
				if err := renderNode(intersectionMask, resourceGroup, clipStyle, clipMatrix,
					gradients, patterns, ids, useStack, clipStack, budget); err != nil {
					return err
				}
				finalMask = intersectionMask
			}
		}
		compositeMasked(dst, layer, finalMask)
		return nil
	}
	if maskRaw:=nodeProperty(n,"mask"); maskRaw!="" && !strings.EqualFold(maskRaw,"none") && !strings.EqualFold(maskRaw,"initial") && !strings.EqualFold(maskRaw,"unset") {
		ref:=svgNodeCSSURLReference(n, maskRaw)
		var maskNode *svgNode
		if ref=="" {
			// A syntactically valid URL that resolves outside this SVG document
			// is an unavailable external Mask resource, not a malformed local
			// fragment. External resource loading is not implemented; ignore
			// that Mask and render the referencing element normally.
			_, rest, validURL := parseCSSURLFunction(maskRaw)
			if !validURL || strings.TrimSpace(rest) != "" {
				return fmt.Errorf("%w: mask reference", ErrUnsupportedElement)
			}
		} else {
			maskNode = ids[ref]
		}
		// Resolve mask URLs through the final document ID map. An existing
		// target of the wrong element type is not a Mask resource and must be
		// reported as an unsupported element rather than silently ignored.
		// The final ID map remains authoritative for duplicate identifiers.
		if maskNode != nil && maskNode.name != "mask" {
			return fmt.Errorf("%w: mask reference %q targets <%s>", ErrUnsupportedElement, ref, maskNode.name)
		}
		if maskNode != nil && maskNode.name == "mask" {
		if budget.maskStack==nil { budget.maskStack=make(map[string]bool) }; if budget.maskStack[ref] { return nil }; if activeSVGReferenceDepth(useStack, clipStack, budget)>=maxSVGReferenceDepth { return ErrDocumentTooComplex }
		// Keep the mask reference active from the start of resource processing,
		// including bounds and transform resolution, through nested rendering.
		// This makes cycle detection and the shared depth budget cover one scope.
		leaveMaskReference := enterSVGReferenceStackWithBudget(budget.maskStack, ref, budget)
		defer leaveMaskReference()
		parentViewportWidth, parentViewportHeight := budget.viewportWidth, budget.viewportHeight
		if parentViewportWidth <= 0 || parentViewportHeight <= 0 {
			parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		targetStyle := styleForWithBudget(n, parent, budget)
		maskUnits:=maskNode.attrs["maskUnits"]
		// A userSpaceOnUse Mask does not depend on the target's object
		// bounding box. A marker-only host can have zero-area geometry of its
		// own (for example, a line with stroke="none") while its Marker
		// instances still paint visible output. Do not reject that output
		// before rendering the complete host paint.
		bbox := matrix{a: 1, d: 1}
		if maskUnits == "" || maskUnits == "objectBoundingBox" {
			bounds, boundsErr := nodeGeometryBoundsWithViewport(n, ids, make(map[string]bool),
				parentViewportWidth, parentViewportHeight, targetStyle.fontSize, rootComputedFontSizeWithBudget(n, budget), budget,
				svgBoundsOptions{parentStyle: targetStyle, ignoreNestedViewportClip: true})
			if boundsErr != nil { return boundsErr }
			if !bounds.valid || bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY { return nil }
			bbox = matrix{a: bounds.maxX-bounds.minX, d: bounds.maxY-bounds.minY, e: bounds.minX, f: bounds.minY}
		}
		targetTransform, err := nodeTransformWithContext(n, ids, useStack,
			parentViewportWidth, parentViewportHeight, targetStyle.fontSize, rootComputedFontSizeWithBudget(n, budget),
			budget, parent, floatBounds{}, false)
		if err != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, err) }
		// User-space Mask coordinates on a nested <svg> are expressed in
		// that viewport's active user coordinate system. targetTransform only
		// resolves the element's transform property; it does not include the
		// nested viewport x/y and viewBox mapping established by
		// renderNodeContent. Compose that mapping once for userSpaceOnUse.
		targetUserMatrix, matrixErr := multiplyFiniteMatrices(m, targetTransform)
		if matrixErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, matrixErr) }
		if n.name == "svg" {
			physicalWidth, physicalHeight := nestedSVGViewportSizeInParent(n, parentViewportWidth, parentViewportHeight,
				targetStyle.fontSize, rootComputedFontSizeWithBudget(n, budget), targetStyle.xHeight)
			targetUserMatrix, _, matrixErr = nestedSVGViewportMatrixWithParentOrigin(n, targetUserMatrix,
				physicalWidth, physicalHeight, parentViewportWidth, parentViewportHeight,
				targetStyle.fontSize, rootComputedFontSizeWithBudget(n, budget),
				svgViewportOriginX(budget), svgViewportOriginY(budget), targetStyle.xHeight)
			if matrixErr != nil { return matrixErr }
		}
		regionMatrix:=m; x,y,w,h:=-0.1,-0.1,1.2,1.2
		if maskUnits=="" || maskUnits=="objectBoundingBox" {
			regionMatrix,err=multiplyFiniteMatrices(m,targetTransform);if err==nil{regionMatrix,err=multiplyFiniteMatrices(regionMatrix,bbox)};if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
		} else if maskUnits!="userSpaceOnUse" { return fmt.Errorf("unsupported maskUnits %q",maskUnits) } else {
			regionMatrix=targetUserMatrix
			usePlacement, placementErr := svgUseSupplementalTransform(n, parentViewportWidth, parentViewportHeight,
				targetStyle.fontSize, rootComputedFontSizeWithBudget(n, budget), targetStyle.xHeight)
			if placementErr != nil { return placementErr }
			regionMatrix,err=multiplyFiniteMatrices(regionMatrix,usePlacement);if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
			// The default region is expressed in the active user-space
			// viewport, not in the painted target's object bounds. Percentage
			// coordinates resolve to viewport extents in user units; the
			// viewBox transform itself handles min-x/min-y separately.
			x,y,w,h=-0.1*budget.viewportWidth,-0.1*budget.viewportHeight,1.2*budget.viewportWidth,1.2*budget.viewportHeight
		}
		coord:=func(key string, fallback float64) float64 {
			raw:=strings.TrimSpace(maskNode.attrs[key]); if raw=="" {return fallback}
			if strings.HasSuffix(raw,"%") {
				fraction:=number(strings.TrimSpace(strings.TrimSuffix(raw,"%")),math.NaN())/100
				if !finiteMatrixValue(fraction) {return fallback}
				if maskUnits=="userSpaceOnUse" {
					if key=="x" || key=="width" {return fraction*budget.viewportWidth}
					return fraction*budget.viewportHeight
				}
				return fraction
			}
			if maskUnits=="userSpaceOnUse" {
				return nestedSVGLengthWithFont(raw, fallback, 0, targetStyle.fontSize,
					rootComputedFontSizeWithBudget(n, budget), targetStyle.xHeight)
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
		rasterBounds:=dst.Bounds(); minX=math.Max(minX,float64(rasterBounds.Min.X));minY=math.Max(minY,float64(rasterBounds.Min.Y));maxX=math.Min(maxX,float64(rasterBounds.Max.X));maxY=math.Min(maxY,float64(rasterBounds.Max.Y));if maxX<=minX||maxY<=minY{return nil}
		region:=image.Rect(int(math.Floor(minX)),int(math.Floor(minY)),int(math.Ceil(maxX)),int(math.Ceil(maxY))); if region.Empty(){return nil}
		// Keep ordinary Mask intermediates bounded to the active region. A
		// Filter must see its complete SourceGraphic before the final Mask-region
		// clip: source pixels just outside the Mask can be shifted or blurred
		// into it. In that case retain the destination bounds for correctness.
		surfaceBounds := region
		if svgSubtreeHasFilter(n) || svgSubtreeHasFilter(maskNode) ||
			svgTreeHasClippedNestedViewport(n) || svgTreeHasClippedNestedViewport(maskNode) {
			// A nested viewport performs transformed, supersampled clipping in
			// device space. Preserve the full coordinate frame until that clip
			// is complete; the Mask region remains the final compositing limit.
			surfaceBounds = dst.Bounds()
		}
		layer,releaseLayer,e:=budget.allocate(surfaceBounds); if e!=nil{return e}; defer releaseLayer(); maskLayer,releaseMask,e:=budget.allocate(surfaceBounds); if e!=nil{return e}; defer releaseMask()
		clone:=*n; clone.attrs=make(map[string]string,len(n.attrs)); for key,value:=range n.attrs {if key!="mask"{clone.attrs[key]=value}}
		if style,ok:=clone.attrs["style"];ok {decls:=cssDeclarations(style);delete(decls,"mask");kept:=make([]string,0,len(decls));for key,value:=range decls {kept=append(kept,key+":"+value)};clone.attrs["style"]=strings.Join(kept,";")}
		if e := renderNode(layer, &clone, parent, m, gradients, patterns, ids, useStack, clipStack, budget); e != nil { return e }
		contentMatrix,composeErr:=multiplyFiniteMatrices(m,targetTransform);if composeErr!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}
		contentUnits:=maskNode.attrs["maskContentUnits"]; if contentUnits=="objectBoundingBox" {contentMatrix,composeErr=multiplyFiniteMatrices(contentMatrix,bbox);if composeErr!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}} else if contentUnits=="" || contentUnits=="userSpaceOnUse" {
			contentMatrix=targetUserMatrix
			usePlacement, placementErr := svgUseSupplementalTransform(n, parentViewportWidth, parentViewportHeight,
				targetStyle.fontSize, rootComputedFontSizeWithBudget(n, budget), targetStyle.xHeight)
			if placementErr != nil { return placementErr }
			contentMatrix,composeErr=multiplyFiniteMatrices(contentMatrix,usePlacement);if composeErr!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}
		} else {return fmt.Errorf("unsupported maskContentUnits %q",contentUnits)}
		maskStyle:=inheritedSVGStyleForNode(maskNode)
		maskTransform, transformErr := nodeTransformWithContext(maskNode, ids, useStack,
			parentViewportWidth, parentViewportHeight, maskStyle.fontSize, rootComputedFontSizeWithBudget(maskNode, budget),
			budget, maskStyle, floatBounds{}, false)
		if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		contentMatrix, transformErr = multiplyFiniteMatrices(contentMatrix, maskTransform)
		if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		// A Mask is a consumer of the current backdrop, not a new visible
		// contribution to its caller. If Mask content contains filters that read
		// BackgroundImage/BackgroundAlpha, render those children against a private
		// snapshot so their nested accumulation cannot modify the caller's
		// Background pair. The snapshot is intentionally discarded on restore:
		// only the resulting mask alpha is consumed by the masked element.
		if subtreeHasBackgroundFilter(maskNode, ids) &&
			nearestBackgroundNewFrame(budget) != nil {
			restoreMaskBackground, snapshotErr := budget.pushBackgroundSnapshot(surfaceBounds)
			if snapshotErr != nil {
				return snapshotErr
			}
			defer restoreMaskBackground()
		}
		for _,child:=range maskNode.children {if e:=renderNode(maskLayer,child,maskStyle,contentMatrix,gradients,patterns,ids,useStack,clipStack,budget);e!=nil{return e}}
		maskType:=maskStyle.maskType; if maskType!="alpha" && maskType!="luminance"{return fmt.Errorf("unsupported mask-type %q",maskType)}
		// Only pixels intersecting the transformed mask region can contribute to
		// the final composite. Restrict coverage work to this clipped rectangle;
		// mask content outside it is intentionally ignored rather than cleared.
		for yy:=region.Min.Y;yy<region.Max.Y;yy++ {for xx:=region.Min.X;xx<region.Max.X;xx++ {i:=maskLayer.PixOffset(xx,yy);if maskLayer.Pix[i+3]==0 {continue};coverage:=0.0;const samples=4;for sy:=0;sy<samples;sy++{for sx:=0;sx<samples;sx++{u,v,ok:=regionInverse.point(regionMatrix,float64(xx)+(float64(sx)+0.5)/samples,float64(yy)+(float64(sy)+0.5)/samples);// Use a stable half-open edge convention. Matrix inversion can put a
					// sample that lies mathematically on an edge a few ulps to either
					// side; normalize only that numerical noise so equivalent nested
					// viewBox and flattened transforms classify the same sample.
					const edgeEpsilon = 1e-10
					if ok && u >= -edgeEpsilon && u < 1-edgeEpsilon &&
						v >= -edgeEpsilon && v < 1-edgeEpsilon { coverage++ }}};coverage/=samples*samples;if coverage==0{maskLayer.Pix[i+3]=0;continue};a:=float64(maskLayer.Pix[i+3])/255*coverage;if maskType=="luminance" && a>0 {r:=float64(maskLayer.Pix[i])*255/float64(maskLayer.Pix[i+3])/255;g:=float64(maskLayer.Pix[i+1])*255/float64(maskLayer.Pix[i+3])/255;b:=float64(maskLayer.Pix[i+2])*255/float64(maskLayer.Pix[i+3])/255;linear:=func(v float64) float64 {if v<=0.04045{return v/12.92};return math.Pow((v+0.055)/1.055,2.4)}; a*=0.2126*linear(r)+0.7152*linear(g)+0.0722*linear(b)};maskLayer.Pix[i+3]=uint8(math.Max(0,math.Min(255,a*255+0.5)))}}
		for yy:=region.Min.Y;yy<region.Max.Y;yy++ {for xx:=region.Min.X;xx<region.Max.X;xx++ {i:=layer.PixOffset(xx,yy);mi:=maskLayer.PixOffset(xx,yy);a:=uint32(maskLayer.Pix[mi+3]);layer.Pix[i]=uint8(uint32(layer.Pix[i])*a/255);layer.Pix[i+1]=uint8(uint32(layer.Pix[i+1])*a/255);layer.Pix[i+2]=uint8(uint32(layer.Pix[i+2])*a/255);layer.Pix[i+3]=uint8(uint32(layer.Pix[i+3])*a/255);srcA:=layer.Pix[i+3];if srcA==0{continue};src:=color.NRGBA{R:uint8(min(255,uint32(layer.Pix[i])*255/uint32(srcA))),G:uint8(min(255,uint32(layer.Pix[i+1])*255/uint32(srcA))),B:uint8(min(255,uint32(layer.Pix[i+2])*255/uint32(srcA))),A:srcA};blend(dst,xx,yy,src)}}
		return nil
		}
	}
	if filterRaw:=strings.TrimSpace(nodeProperty(n,"filter")); filterRaw!="" && !strings.EqualFold(filterRaw,"none") && !strings.EqualFold(filterRaw,"initial") && !strings.EqualFold(filterRaw,"unset") {
		ref:=svgNodeCSSURLReference(n, filterRaw)
		if ref=="" { return fmt.Errorf("%w: filter reference",ErrUnsupportedElement) }
		// A URL fragment resolves through the final document ID map. A
		// missing target leaves the filter unavailable, but an existing target
		// of the wrong element type is an invalid Filter IRI and must not be
		// silently treated as though the filter property were absent.
		if target := ids[ref]; target != nil {
			if target.name != "filter" {
				return fmt.Errorf("%w: filter reference %q targets <%s>", ErrUnsupportedElement, ref, target.name)
			}
			return applySVGFilter(dst,n,parent,m,gradients,patterns,ids,useStack,clipStack,budget,ref,parentTransform)
		}
	}
	if n.name=="g" || n.name=="svg" || n.name=="use" || n.name=="a" || n.name=="switch" {
		groupStyle:=styleForWithBudget(n,parent,budget)
		selectedXHeight,xHeightErr:=svgComputedFontXHeight(groupStyle,budget)
		if xHeightErr!=nil{return xHeightErr}
		groupStyle.xHeight=selectedXHeight
		opacity:=groupStyle.opacity
		if opacity<0 {opacity=0};if opacity>1 {opacity=1}
		parentViewportWidth, parentViewportHeight := budget.viewportWidth, budget.viewportHeight
		if parentViewportWidth <= 0 || parentViewportHeight <= 0 {
			parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		// Width/height describe the nested viewport in the containing
		// coordinate system. viewBox describes its user coordinate system and
		// must not replace the viewport dimensions when width/height are omitted.
		viewportWidth, viewportHeight := nestedSVGViewportSizeInParent(n, parentViewportWidth, parentViewportHeight, groupStyle.fontSize, rootComputedFontSizeWithBudget(n, budget), groupStyle.xHeight)
		// Every nested <svg> establishes a viewport, including the default
		// 100%-by-100% viewport when width/height and viewBox are omitted.
		// The viewport clips descendants only when the computed overflow
		// requires clipping. Legacy clip:auto contributes no clip region and
		// must not override overflow:visible.
		clipViewport := n.name == "svg" && !n.deferNestedSVGViewportClip &&
			viewportWidth > 0 && viewportHeight > 0 &&
			nestedSVGViewportClipsOverflow(n)
		// Always apply the nested viewport compositor when overflow requires
		// clipping. A geometry-bounds proof that children fit inside the
		// viewport is not sufficient to elide this stage: rasterized edge
		// coverage can differ from the compositor's coverage, and ancestor
		// ClipPath/Mask/Filter effects observe that difference. Keeping one
		// clipping path makes contained and overflowing equivalents identical.
		clipRect, hasClipRect := svg11ClipBounds(groupStyle.clip, n, viewportWidth, viewportHeight, groupStyle.fontSize, groupStyle.xHeight)
		// CSS clip:auto means that the legacy clip property contributes no
		// clipping region. The nested SVG viewport is clipped independently
		// by its computed overflow value; do not let clip:auto override
		// overflow:visible.
		clipSurface := n.name == "svg" && viewportWidth > 0 && viewportHeight > 0 && (clipViewport || hasClipRect)
		if opacity<1 || clipSurface {
			layer,releaseLayer,allocErr:=budget.allocate(dst.Bounds());if allocErr!=nil{return allocErr};defer releaseLayer()
			childParent:=parent;childParent.opacity=opacity

			if err:=renderNodeContent(layer,n,childParent,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
			if clipSurface {
				// Keep the physical viewport clip in the containing coordinate
				// system, but resolve legacy clip:rect() in this SVG's user space.
				var transformViewBox floatBounds
				hasTransformViewBox := false
				if n.name == "svg" {
					viewBoxX, viewBoxY, viewBoxWidth, viewBoxHeight, hasTransformViewBox, viewBoxErr := parseViewBox(n.attrs["viewBox"])
					if viewBoxErr != nil { return viewBoxErr }
					if hasTransformViewBox {
						transformViewBox = floatBounds{minX: viewBoxX, minY: viewBoxY,
							maxX: viewBoxX + viewBoxWidth, maxY: viewBoxY + viewBoxHeight, valid: true}
					}
				}
				localTransform, transformErr := nodeTransformWithContext(n, ids, useStack,
					parentViewportWidth, parentViewportHeight, groupStyle.fontSize, rootComputedFontSizeWithBudget(n, budget),
					budget, childParent, transformViewBox, hasTransformViewBox)
				if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
				// The viewport clip lives in the same local user coordinate
				// system as its descendants. In particular, transform-box:view-box
				// resolves CSS transform-origin against the viewBox, so clipping
				// the physical x/y/width/height rectangle with only the CSS
				// transform omits the viewBox mapping and produces a different
				// affine path from renderNodeContent.
				localViewportTransform, _, mapErr := nestedSVGViewportMatrixWithParentOrigin(n, identity(),
					viewportWidth, viewportHeight, parentViewportWidth, parentViewportHeight,
					groupStyle.fontSize, rootComputedFontSizeWithBudget(n, budget),
					svgViewportOriginX(budget), svgViewportOriginY(budget), groupStyle.xHeight)
				if mapErr != nil { return mapErr }
				viewportClipTransform, transformErr := multiplyFiniteMatrices(m, localViewportTransform)
				if transformErr == nil {
					viewportClipTransform, transformErr = multiplyFiniteMatrices(viewportClipTransform, localTransform)
				}
				if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
				// Express the physical viewport rectangle in the local user
				// coordinate system by inverting the viewport/viewBox mapping.
				// This matters for preserveAspectRatio meet (letterboxing) and
				// slice (cropping): the clip is not always the viewBox bounds.
				viewportX, viewportY := nestedSVGViewportOriginWithParentOrigin(n,
					parentViewportWidth, parentViewportHeight, groupStyle.fontSize,
					rootComputedFontSizeWithBudget(n, budget), svgViewportOriginX(budget),
					svgViewportOriginY(budget), groupStyle.xHeight)
			localInverse, invertible := newAffineInverse(localViewportTransform)
			if !invertible { return nil }
			clipMinX, clipMinY := math.Inf(1), math.Inf(1)
			clipMaxX, clipMaxY := math.Inf(-1), math.Inf(-1)
			for _, corner := range [][2]float64{
				{viewportX, viewportY}, {viewportX + viewportWidth, viewportY},
				{viewportX + viewportWidth, viewportY + viewportHeight}, {viewportX, viewportY + viewportHeight},
			} {
				ux, uy, valid := localInverse.point(localViewportTransform, corner[0], corner[1])
				if !valid { return nil }
				clipMinX, clipMinY = math.Min(clipMinX, ux), math.Min(clipMinY, uy)
				clipMaxX, clipMaxY = math.Max(clipMaxX, ux), math.Max(clipMaxY, uy)
			}
			clipX, clipY := clipMinX, clipMinY
			clipWidth, clipHeight := clipMaxX-clipMinX, clipMaxY-clipMinY
				if hasClipRect {
					if err := compositeNestedSVGClip(dst, layer, viewportClipTransform,
						clipX, clipY, clipWidth, clipHeight, clipViewport,
						viewportClipTransform, clipRect, opacity); err != nil { return err }
				} else if err := compositeNestedSVGViewport(dst, layer, viewportClipTransform,
					clipX, clipY, clipWidth, clipHeight, opacity); err != nil { return err }
			} else { compositeOpacity(dst,layer,opacity) }
			return nil
		}
	}
	return renderNodeContent(dst,n,parent,m,gradients,patterns,ids,useStack,clipStack,budget)
}

// compositeNestedSVGViewport clips a nested SVG surface to a rectangular
// region in the coordinate system mapped by transform before compositing it
// onto the destination. For nested SVG elements this is the child user space
// after the viewport/viewBox mapping.
func compositeNestedSVGViewport(dst, layer *image.RGBA, transform matrix, x, y, width, height, opacity float64) error {
	if width <= 0 || height <= 0 || opacity <= 0 { return nil }
	inverse, ok := newAffineInverse(transform)
	if !ok { return nil }
	// Surfaces normally share bounds, but keep compositing safe for callers
	// that provide offset or partially overlapping image rectangles. Restrict
	// the scan to the transformed viewport AABB; the per-sample inverse test
	// below remains authoritative for rotated and fractional boundaries.
	bounds := dst.Bounds().Intersect(layer.Bounds())
	viewportBounds, valid := nestedSVGViewportDeviceBounds(transform, x, y, width, height, bounds)
	if !valid { return nil }
	bounds = bounds.Intersect(viewportBounds)
	if bounds.Empty() { return nil }
	insideViewport := func(deviceX, deviceY float64) bool {
		ux, uy, valid := inverse.point(transform, deviceX, deviceY)
		return valid && ux >= x && ux < x+width && uy >= y && uy < y+height
	}
	// Supersample the physical viewport boundary so fractional x/y/width/
	// height and transformed edges contribute partial pixel coverage instead
	// of a binary pixel-center decision.
	const samplesPerAxis = 4
	const sampleCount = samplesPerAxis * samplesPerAxis
	for py:=bounds.Min.Y; py<bounds.Max.Y; py++ {
		for px:=bounds.Min.X; px<bounds.Max.X; px++ {
			i := layer.PixOffset(px, py)
			a := layer.Pix[i+3]
			// Most pixels in a full-frame intermediate are transparent. Avoid
			// sixteen inverse-transform samples for pixels that cannot contribute.
			if a == 0 {
				continue
			}
			// Most painted pixels are wholly inside a nested viewport. Since
			// an affine transform maps the viewport to a convex parallelogram,
			// all four device-pixel corners inside the viewport prove complete
			// pixel coverage. Avoid the sixteen-point boundary supersample for
			// those interior pixels; retain the full grid for edge intersections.
			covered := 0
			if insideViewport(float64(px), float64(py)) &&
				insideViewport(float64(px+1), float64(py)) &&
				insideViewport(float64(px), float64(py+1)) &&
				insideViewport(float64(px+1), float64(py+1)) {
				covered = sampleCount
			} else {
				for sy := 0; sy < samplesPerAxis; sy++ {
					for sx := 0; sx < samplesPerAxis; sx++ {
						deviceX := float64(px) + (float64(sx)+0.5)/samplesPerAxis
						deviceY := float64(py) + (float64(sy)+0.5)/samplesPerAxis
						if insideViewport(deviceX, deviceY) {
							covered++
						}
					}
				}
			}
			if covered == 0 { continue }
			coverage := float64(covered) / float64(sampleCount)
			c:=color.NRGBA{R:uint8(min(255,uint32(layer.Pix[i])*255/uint32(a))),G:uint8(min(255,uint32(layer.Pix[i+1])*255/uint32(a))),B:uint8(min(255,uint32(layer.Pix[i+2])*255/uint32(a))),A:uint8(float64(a)*opacity*coverage+0.5)}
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

// svgSubtreeHasClippedNestedViewport reports whether rendering the subtree
// can invoke a nested SVG viewport compositor. Mask source surfaces must keep
// the complete device coordinate frame for that compositor; cropping the
// intermediate to the Mask region before the nested viewport transaction can
// change edge coverage when child paint extends beyond a non-zero viewBox.
func svgTreeHasClippedNestedViewport(n *svgNode) bool {
	if n == nil {
		return false
	}
	if n.name == "svg" && n.parent != nil && nestedSVGViewportClipsOverflow(n) {
		return true
	}
	for _, child := range n.children {
		if svgTreeHasClippedNestedViewport(child) {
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

type svgCSSMathDimension uint8

const (
	svgCSSMathNumber svgCSSMathDimension = iota
	svgCSSMathLengthDimension
	svgCSSMathPercentage
	svgCSSMathLengthPercentage
)

type svgCSSMathValue struct {
	// value stores a unitless number or the absolute-length component.
	// percentage stores the unresolved percentage component so mixed
	// <length-percentage> calculations retain their type until a basis exists.
	value float64
	percentage float64
	dimension svgCSSMathDimension
}

func svgCSSMathAddDimension(a, b svgCSSMathDimension) (svgCSSMathDimension, bool) {
	if a == svgCSSMathNumber || b == svgCSSMathNumber {
		return svgCSSMathNumber, a == svgCSSMathNumber && b == svgCSSMathNumber
	}
	if a == b { return a, true }
	return svgCSSMathLengthPercentage, true
}

func svgCSSMathCompatible(a, b svgCSSMathDimension) bool {
	if a == svgCSSMathNumber || b == svgCSSMathNumber { return a == b }
	return true
}

func (v svgCSSMathValue) resolved(reference float64) float64 {
	return v.value + v.percentage*reference/100
}

func isSVGMathWhitespace(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '\f'
}

// CSS comments are removed before tokenization. Math expressions contain
// no strings, so removing comments before token parsing is unambiguous.
func stripSVGMathComments(raw string) (string, bool) {
	var out strings.Builder
	for i := 0; i < len(raw); {
		if i+1 < len(raw) && raw[i] == '/' && raw[i+1] == '*' {
			end := strings.Index(raw[i+2:], "*/")
			if end < 0 { return "", false }
			// CSS comments are removed before tokenization; they do not
			// themselves create whitespace between adjacent tokens.
			i += end + 4
			continue
		}
		out.WriteByte(raw[i])
		i++
	}
	return out.String(), true
}

type svgCSSMathParser struct {
	raw string
	pos int
	reference, fontSize, rootFontSize, xHeight float64
}

func (p *svgCSSMathParser) spaces() {
	for p.pos < len(p.raw) && (p.raw[p.pos] == ' ' || p.raw[p.pos] == '\t' || p.raw[p.pos] == '\n' || p.raw[p.pos] == '\r' || p.raw[p.pos] == '\f') { p.pos++ }
}

func (p *svgCSSMathParser) consume(ch byte) bool {
	p.spaces()
	if p.pos < len(p.raw) && p.raw[p.pos] == ch { p.pos++; return true }
	return false
}

func (p *svgCSSMathParser) expression() (svgCSSMathValue, bool) {
	left, ok := p.term()
	if !ok { return svgCSSMathValue{}, false }
	for {
		p.spaces()
		if p.pos >= len(p.raw) || (p.raw[p.pos] != '+' && p.raw[p.pos] != '-') { return left, true }
		// CSS calc-style sums require whitespace on both sides of binary
		// plus/minus. Without it the token stream is not a valid sum.
		if p.pos == 0 || !isSVGMathWhitespace(p.raw[p.pos-1]) || p.pos+1 >= len(p.raw) || !isSVGMathWhitespace(p.raw[p.pos+1]) {
			return svgCSSMathValue{}, false
		}
		op := p.raw[p.pos]; p.pos++
		p.spaces()
		right, valid := p.term()
		if !valid { return svgCSSMathValue{}, false }
		dimension, compatible := svgCSSMathAddDimension(left.dimension, right.dimension)
		if !compatible {
			// A unitless zero remains a <number> in calc(); it is not
			// implicitly promoted to a length or percentage.
			return svgCSSMathValue{}, false
		}
		left.dimension = dimension
		if op == '+' {
			left.value += right.value
			left.percentage += right.percentage
		} else {
			left.value -= right.value
			left.percentage -= right.percentage
		}
		if !finiteMatrixValue(left.value) || !finiteMatrixValue(left.percentage) { return svgCSSMathValue{}, false }
	}
}

func (p *svgCSSMathParser) term() (svgCSSMathValue, bool) {
	left, ok := p.unary()
	if !ok { return svgCSSMathValue{}, false }
	for {
		p.spaces()
		if p.pos >= len(p.raw) || (p.raw[p.pos] != '*' && p.raw[p.pos] != '/') { return left, true }
		op := p.raw[p.pos]; p.pos++
		right, valid := p.unary()
		if !valid { return svgCSSMathValue{}, false }
		if op == '*' {
			if left.dimension != svgCSSMathNumber && right.dimension != svgCSSMathNumber { return svgCSSMathValue{}, false }
			if left.dimension != svgCSSMathNumber {
				left.value *= right.value
				left.percentage *= right.value
			} else if right.dimension != svgCSSMathNumber {
				number := left.value
				left = svgCSSMathValue{value: right.value * number, percentage: right.percentage * number, dimension: right.dimension}
			} else {
				left.value *= right.value
			}
		} else {
			if right.dimension != svgCSSMathNumber || right.value == 0 { return svgCSSMathValue{}, false }
			left.value /= right.value
			left.percentage /= right.value
		}
		if !finiteMatrixValue(left.value) { return svgCSSMathValue{}, false }
	}
}

func (p *svgCSSMathParser) unary() (svgCSSMathValue, bool) {
	p.spaces()
	if p.pos < len(p.raw) && (p.raw[p.pos] == '+' || p.raw[p.pos] == '-') {
		// A unary sign is part of the numeric token; whitespace after it
		// would tokenize a delimiter and a separate value.
		if p.pos+1 >= len(p.raw) || isSVGMathWhitespace(p.raw[p.pos+1]) { return svgCSSMathValue{}, false }
		sign := p.raw[p.pos]; p.pos++
		v, ok := p.unary()
		if ok && sign == '-' { v.value = -v.value; v.percentage = -v.percentage }
		return v, ok
	}
	return p.primary()
}

func (p *svgCSSMathParser) primary() (svgCSSMathValue, bool) {
	p.spaces()
	if p.consume('(') {
		v, ok := p.expression()
		if !ok || !p.consume(')') { return svgCSSMathValue{}, false }
		return v, true
	}
	start := p.pos
	for p.pos < len(p.raw) && ((p.raw[p.pos] >= 'a' && p.raw[p.pos] <= 'z') || p.raw[p.pos] == '-') { p.pos++ }
	if p.pos > start {
		name := p.raw[start:p.pos]
		// CSS function tokens require the opening parenthesis to be
		// adjacent to the function name (comments count as whitespace).
		if p.pos >= len(p.raw) || p.raw[p.pos] != '(' { return svgCSSMathValue{}, false }
		p.pos++
		if name == "calc" {
			v, ok := p.expression()
			if !ok || !p.consume(')') { return svgCSSMathValue{}, false }
			return v, true
		}
		if name != "min" && name != "max" && name != "clamp" { return svgCSSMathValue{}, false }
		if name == "clamp" {
			readBound := func() (svgCSSMathValue, bool, bool) {
				p.spaces()
				if strings.HasPrefix(p.raw[p.pos:], "none") {
					end := p.pos + len("none")
					if end == len(p.raw) || isSVGMathWhitespace(p.raw[end]) || p.raw[end] == ',' || p.raw[end] == ')' {
						p.pos = end
						return svgCSSMathValue{}, false, true
					}
				}
				v, ok := p.expression()
				return v, true, ok
			}
			lower, hasLower, ok := readBound()
			if !ok || !p.consume(',') { return svgCSSMathValue{}, false }
			middle, ok := p.expression()
			if !ok || !p.consume(',') { return svgCSSMathValue{}, false }
			upper, hasUpper, ok := readBound()
			if !ok || !p.consume(')') { return svgCSSMathValue{}, false }
			if hasLower && !svgCSSMathCompatible(lower.dimension, middle.dimension) ||
				hasUpper && !svgCSSMathCompatible(upper.dimension, middle.dimension) {
				return svgCSSMathValue{}, false
			}
			// clamp(MIN, VAL, MAX) = max(MIN, min(VAL, MAX));
			// either endpoint may be the Level 4 keyword none.
			result := middle
			if hasUpper && result.resolved(p.reference) > upper.resolved(p.reference) { result = upper }
			if hasLower && result.resolved(p.reference) < lower.resolved(p.reference) { result = lower }
			return result, true
		}
		args := make([]svgCSSMathValue, 0, 3)
		for {
			v, ok := p.expression()
			if !ok { return svgCSSMathValue{}, false }
			args = append(args, v)
			p.spaces()
			if p.consume(')') { break }
			if !p.consume(',') { return svgCSSMathValue{}, false }
		}
		for _, v := range args[1:] { if !svgCSSMathCompatible(v.dimension, args[0].dimension) { return svgCSSMathValue{}, false } }
		result := args[0]
		for _, v := range args[1:] {
			if name == "min" && v.resolved(p.reference) < result.resolved(p.reference) ||
				name == "max" && v.resolved(p.reference) > result.resolved(p.reference) { result = v }
		}
		return result, true
	}
	p.pos = start
	numStart := p.pos
	if p.pos < len(p.raw) && (p.raw[p.pos] == '.' || p.raw[p.pos] >= '0' && p.raw[p.pos] <= '9') {
		for p.pos < len(p.raw) && (p.raw[p.pos] >= '0' && p.raw[p.pos] <= '9' || p.raw[p.pos] == '.') { p.pos++ }
		if p.pos < len(p.raw) && (p.raw[p.pos] == 'e' || p.raw[p.pos] == 'E') {
			p.pos++
			if p.pos < len(p.raw) && (p.raw[p.pos] == '+' || p.raw[p.pos] == '-') { p.pos++ }
			for p.pos < len(p.raw) && p.raw[p.pos] >= '0' && p.raw[p.pos] <= '9' { p.pos++ }
		}
	}
	if p.pos == numStart { return svgCSSMathValue{}, false }
	n, err := strconv.ParseFloat(p.raw[numStart:p.pos], 64)
	if err != nil || !finiteMatrixValue(n) { return svgCSSMathValue{}, false }
	unitStart := p.pos
	for p.pos < len(p.raw) && ((p.raw[p.pos] >= 'a' && p.raw[p.pos] <= 'z') || p.raw[p.pos] == '%') { p.pos++ }
	unit := p.raw[unitStart:p.pos]
	if unit == "" { return svgCSSMathValue{value:n, dimension:svgCSSMathNumber}, true }
	var scale float64
	switch unit {
	case "%":
		return svgCSSMathValue{percentage: n, dimension:svgCSSMathPercentage}, true
	case "px": scale = 1
	case "in": scale = 96
	case "cm": scale = 96 / 2.54
	case "mm": scale = 96 / 25.4
	case "q": scale = 96 / 101.6
	case "pt": scale = 96 / 72
	case "pc": scale = 16
	case "em": scale = p.fontSize
	case "rem": scale = p.rootFontSize
	case "ex": scale = p.fontSize * 0.5
		if p.xHeight > 0 && finiteMatrixValue(p.xHeight) && p.xHeight <= p.fontSize { scale = p.xHeight }
	default: return svgCSSMathValue{}, false
	}
	value := n * scale
	if !finiteMatrixValue(value) { return svgCSSMathValue{}, false }
	return svgCSSMathValue{value:value, dimension:svgCSSMathLengthDimension}, true
}

// svgCSSMathLengthPercentagePart returns the percentage-derived contribution
// from the selected CSS math branch. The parser retains the selected branch's
// absolute and percentage terms, so this remains exact even at min()/max()/clamp()
// transition points where numerical differentiation is ambiguous.
// parseSVGCSSMathValue parses a CSS length-percentage math expression once
// and returns its typed components for both resolution and pathLength splitting.
func parseSVGCSSMathValue(raw string, reference, fontSize, rootFontSize float64, xHeight ...float64) (svgCSSMathValue, bool) {
 raw = strings.ToLower(strings.TrimSpace(raw))
 var commentsOK bool
 raw, commentsOK = stripSVGMathComments(raw)
 if !commentsOK { return svgCSSMathValue{}, false }
 raw = strings.TrimSpace(raw)
 if !strings.HasPrefix(raw, "calc(") && !strings.HasPrefix(raw, "min(") && !strings.HasPrefix(raw, "max(") && !strings.HasPrefix(raw, "clamp(") { return svgCSSMathValue{}, false }
 usedXHeight := 0.0
 if len(xHeight)>0 && validateForeignFontXHeight(xHeight[0],fontSize)==nil { usedXHeight=xHeight[0] }
 p:=svgCSSMathParser{raw:raw,reference:reference,fontSize:fontSize,rootFontSize:rootFontSize,xHeight:usedXHeight}
 v,ok:=p.expression(); p.spaces()
 if !ok || p.pos!=len(p.raw) || v.dimension==svgCSSMathNumber || !finiteMatrixValue(v.value) || !finiteMatrixValue(v.percentage) { return svgCSSMathValue{},false }
 return v,true
}

// parseSVGCSSMathValue parses a CSS length-percentage math expression once
// and returns its typed components for both resolution and pathLength splitting.

func svgCSSMathLengthPercentagePart(raw string, reference, fontSize, rootFontSize float64, xHeight ...float64) (float64, bool) {
 v,ok:=parseSVGCSSMathValue(raw,reference,fontSize,rootFontSize,xHeight...)
 if !ok { return 0,false }
 part:=v.percentage*reference/100
 return part,finiteMatrixValue(part)
}

func svgCSSMathLength(raw string, reference, fontSize, rootFontSize float64, xHeight ...float64) (float64, bool) {
 v,ok:=parseSVGCSSMathValue(raw,reference,fontSize,rootFontSize,xHeight...)
 if !ok { return 0,false }
 resolved:=v.resolved(reference)
 if !finiteMatrixValue(resolved) { return 0,false }
 return resolved,true
}

// svgExLengthScale uses a selected-font x-height when supplied. If it is
// unavailable or invalid, CSS's 0.5em fallback is retained.
func svgExLengthScale(fontSize float64, xHeight []float64) float64 {
	if len(xHeight) > 0 && validateForeignFontXHeight(xHeight[0], fontSize) == nil {
		return xHeight[0]
	}
	return fontSize * 0.5
}

func nestedSVGLengthWithFont(raw string, fallback, reference, fontSize, rootFontSize float64, xHeight ...float64) float64 {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if strings.HasSuffix(raw, "%") {
		value := number(strings.TrimSpace(strings.TrimSuffix(raw, "%")), math.NaN())
		if !finiteMatrixValue(value) { return fallback }
		return reference * value / 100
	}
	for _, unit := range []struct{ suffix string; scale float64 }{
		// CSS absolute lengths are defined relative to the 96dpi CSS pixel.
		{"rem", rootFontSize}, {"em", fontSize}, {"ex", svgExLengthScale(fontSize, xHeight)},
		{"in", 96}, {"cm", 96 / 2.54}, {"mm", 96 / 25.4},
		{"q", 96 / 101.6}, {"pt", 96.0 / 72.0}, {"pc", 16}, {"px", 1},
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

func svgViewportLength(raw string, fallback, reference, fontSize, rootFontSize float64, xHeight ...float64) float64 {
	trimmed := strings.TrimSpace(raw)
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "calc(") || strings.HasPrefix(lower, "min(") ||
		strings.HasPrefix(lower, "max(") || strings.HasPrefix(lower, "clamp(") {
		value, valid := svgCSSMathLength(trimmed, reference, fontSize, rootFontSize, xHeight...)
		if !valid { return fallback }
		return value
	}
	value := nestedSVGLengthWithFont(trimmed, fallback, reference, fontSize, rootFontSize, xHeight...)
	if !finiteMatrixValue(value) { return fallback }
	return value
}

// svgViewportCoordinate resolves a coordinate length-percentage from the
// active viewBox origin. Size properties continue to use svgViewportLength.
func svgViewportCoordinate(raw string, fallback, reference, _ float64, fontSize, rootFontSize float64, xHeight ...float64) float64 {
	// A percentage coordinate resolves to a length in the active user
	// coordinate system. A non-zero viewBox minX/minY changes the mapping
	// from user space to the viewport; it is not an additional offset to add
	// to x/y (or cx/cy) geometry values. Adding the viewBox origin here
	// double-counts that translation and displaces percentage-positioned
	// content, notably <use> instances inside transformed nested SVG viewports.
	return svgViewportLength(raw, fallback, reference, fontSize, rootFontSize, xHeight...)
}

func svgViewportOriginX(budget *temporarySurfaceBudget) float64 {
	if budget == nil { return 0 }
	return budget.viewportOriginX
}
func svgViewportOriginY(budget *temporarySurfaceBudget) float64 {
	if budget == nil { return 0 }
	return budget.viewportOriginY
}


// svgConstrainGeometrySize applies CSS min/max sizing constraints to the used
// width or height of SVG elements that accept the corresponding geometry
// property. Percentages resolve against the containing SVG viewport axis.
func svgGeometrySizeConstraintValues(n *svgNode, axis string, viewportSize, fontSize, rootFontSize float64, xHeight ...float64) (minimum, maximum float64, hasMinimum, hasMaximum bool) {
	if n == nil || !finiteMatrixValue(viewportSize) {
		return 0, math.Inf(1), false, false
	}
	geometryProperty := "width"
	minProperty, maxProperty := "min-width", "max-width"
	if axis == "height" {
		geometryProperty = "height"
		minProperty, maxProperty = "min-height", "max-height"
	}
	if !svgGeometryCSSPropertyApplies(n, geometryProperty) {
		return 0, math.Inf(1), false, false
	}
	var resolveConstraint func(*svgNode, string) (float64, bool)
	resolveConstraint = func(node *svgNode, property string) (float64, bool) {
		if node == nil { return 0, false }
		raw, ok := styleProperty(node, property)
		if !ok { return 0, false }
		raw = strings.TrimSpace(raw)
		if strings.EqualFold(raw, "inherit") {
			return resolveConstraint(node.parent, property)
		}
		if raw == "" || strings.EqualFold(raw, "none") || strings.EqualFold(raw, "auto") ||
			strings.EqualFold(raw, "initial") || strings.EqualFold(raw, "unset") ||
			strings.EqualFold(raw, "revert") || strings.EqualFold(raw, "revert-layer") {
			return 0, false
		}
		resolved, err := resolveCSSVariables(node, raw)
		if err != nil { return 0, false }
		resolved = strings.TrimSpace(resolved)
		lower := strings.ToLower(resolved)
		var value float64
		if strings.HasPrefix(lower, "calc(") || strings.HasPrefix(lower, "min(") ||
			strings.HasPrefix(lower, "max(") || strings.HasPrefix(lower, "clamp(") {
			var valid bool
			value, valid = svgCSSMathLength(resolved, viewportSize, fontSize, rootFontSize,xHeight...)
			if !valid { return 0, false }
		} else {
			value = nestedSVGLengthWithFont(resolved, math.NaN(), viewportSize, fontSize, rootFontSize,xHeight...)
		}
		if !finiteMatrixValue(value) || value < 0 { return 0, false }
		return value, true
	}
	minimum, hasMinimum = resolveConstraint(n, minProperty)
	maximum, hasMaximum = resolveConstraint(n, maxProperty)
	if !hasMinimum { minimum = 0 }
	if !hasMaximum { maximum = math.Inf(1) }
	// CSS 2.1's replaced-element constraint table requires max >= min.
	if maximum < minimum { maximum = minimum }
	return minimum, maximum, hasMinimum, hasMaximum
}

func svgConstrainGeometrySize(n *svgNode, axis string, used, viewportSize, fontSize, rootFontSize float64, xHeight ...float64) float64 {
	if n == nil || !finiteMatrixValue(used) { return used }
	// CSS min-width/min-height constraints must not turn an invalid negative
	// SVG geometry dimension into a valid zero-sized shape. Preserve the
	// negative used value so the geometry renderer can reject it.
	if used < 0 { return used }
	minimum, maximum, _, _ := svgGeometrySizeConstraintValues(n, axis, viewportSize, fontSize, rootFontSize,xHeight...)
	if used > maximum { used = maximum }
	if used < minimum { used = minimum }
	return used
}

// svgImageConstrainConcreteSize applies the CSS replaced-element min/max
// constraint table when both image dimensions are auto. The table transfers
// constraints through the intrinsic aspect ratio; one explicitly specified
// dimension keeps the independent-axis behavior defined by CSS 2.1.
func svgImageConstrainConcreteSize(n *svgNode, rawWidth, rawHeight string, width, height, viewportWidth, viewportHeight, fontSize, rootFontSize float64, hasIntrinsicRatio bool, xHeight ...float64) (float64, float64) {
	widthAuto := svgImageDimensionIsAuto(rawWidth) || svgDimensionIsNegative(rawWidth, viewportWidth, fontSize, rootFontSize,xHeight...)
	heightAuto := svgImageDimensionIsAuto(rawHeight) || svgDimensionIsNegative(rawHeight, viewportHeight, fontSize, rootFontSize,xHeight...)
	if !widthAuto || !heightAuto || width <= 0 || height <= 0 || !finiteMatrixValue(width) || !finiteMatrixValue(height) {
		return svgConstrainGeometrySize(n, "width", width, viewportWidth, fontSize, rootFontSize,xHeight...),
			svgConstrainGeometrySize(n, "height", height, viewportHeight, fontSize, rootFontSize,xHeight...)
	}
	minW, maxW, _, _ := svgGeometrySizeConstraintValues(n, "width", viewportWidth, fontSize, rootFontSize,xHeight...)
	minH, maxH, _, _ := svgGeometrySizeConstraintValues(n, "height", viewportHeight, fontSize, rootFontSize,xHeight...)
	if !hasIntrinsicRatio {
		// Without an intrinsic ratio, the two axes are constrained independently.
		// The ratio of a fallback/default object size is not an intrinsic ratio
		// and must not transfer a min/max constraint to the other axis.
		if width > maxW { width = maxW }
		if width < minW { width = minW }
		if height > maxH { height = maxH }
		if height < minH { height = minH }
		return width, height
	}
	ratio := width / height
	tooWide, tooNarrow := width > maxW, width < minW
	tooTall, tooShort := height > maxH, height < minH
	switch {
	case !tooWide && !tooNarrow && !tooTall && !tooShort:
		// Intrinsic size already satisfies all constraints.
	case tooWide && !tooTall && !tooShort:
		width, height = maxW, math.Max(minH, maxW/ratio)
	case tooNarrow && !tooTall && !tooShort:
		width, height = minW, math.Min(maxH, minW/ratio)
	case tooTall && !tooWide && !tooNarrow:
		width, height = math.Max(minW, maxH*ratio), maxH
	case tooShort && !tooWide && !tooNarrow:
		width, height = math.Min(maxW, minH*ratio), minH
	case tooWide && tooTall:
		if maxW/width <= maxH/height {
			width, height = maxW, math.Max(minH, maxW/ratio)
		} else {
			width, height = math.Max(minW, maxH*ratio), maxH
		}
	case tooNarrow && tooShort:
		if minW/width <= minH/height {
			width, height = math.Min(maxW, minH*ratio), minH
		} else {
			width, height = minW, math.Min(maxH, minW/ratio)
		}
	case tooNarrow && tooTall:
		width, height = minW, maxH
	case tooWide && tooShort:
		width, height = maxW, minH
	}
	return width, height
}

func svgImageDimensionIsAuto(raw string) bool {
	raw = strings.TrimSpace(raw)
	return raw == "" || strings.EqualFold(raw, "auto")
}

func svgDimensionIsNegative(raw string, reference, fontSize, rootFontSize float64, xHeight ...float64) bool {
	if svgImageDimensionIsAuto(raw) { return false }
	// Geometry dimensions accept the SVG/CSS length math functions. Resolve
	// those expressions before checking negativity; parsing only simple
	// numbers and units would incorrectly let a negative calc() bypass the
	// property's auto fallback.
	value := svgViewportLength(raw, math.NaN(), reference, fontSize, rootFontSize,xHeight...)
	return finiteMatrixValue(value) && value < 0
}

// svgGeometryCSSPropertyApplies enforces the SVG 2 geometry-property
// host matrix for CSS declarations. It is intentionally separate from XML
// presentation-attribute mapping: some viewport attributes remain meaningful
// on elements that do not accept the corresponding CSS property.
// svgComputedStyleForNode reconstructs the inherited style chain for
// geometry-only consumers that do not run through the paint traversal.
// Keep this aligned with the style context used by rendering so font-relative
// geometry lengths have identical used values in bounds and painting.
func svgComputedStyleForNode(n *svgNode) svgStyle {
	if n == nil {
		return svgStyle{fontSize: 16}
	}
	parent := svgStyle{fontSize: 16}
	if n.parent != nil {
		parent = svgComputedStyleForNode(n.parent)
	}
	return styleFor(n, parent)
}

// svgElementHasSVGViewportAncestor reports whether an SVG element is nested
// inside another SVG viewport. CSS width/height sizing properties apply to
// the outermost <svg> element, but nested <svg> elements retain XML-only
// viewport dimensions (SVG 2 §7.8).
func svgElementHasSVGViewportAncestor(n *svgNode) bool {
	for ancestor := n.parent; ancestor != nil; ancestor = ancestor.parent {
		if isSVGElementNode(ancestor) && (ancestor.name == "svg" || ancestor.name == "symbol") {
			return true
		}
	}
	return false
}

func svgGeometryCSSPropertyApplies(n *svgNode, key string) bool {
	// CSS geometry declarations participate in the modern CSS cascade even
	// when the source document retains an SVG 1.1 version marker. The marker
	// remains relevant to legacy XML attribute value handling, not CSS rules.
	if !isSVGElementNode(n) {
		return false
	}
	switch key {
	case "cx", "cy":
		return n.name == "circle" || n.name == "ellipse"
	case "r":
		return n.name == "circle"
	case "rx", "ry":
		return n.name == "rect" || n.name == "ellipse"
	case "x1", "y1", "x2", "y2":
		return n.name == "line"
	case "x", "y":
		// SVG 2 Geometry Properties §7.6–7.7: use/symbol retain XML
		// positioning attributes, but do not accept x/y as CSS properties.
		switch n.name {
		case "svg", "rect", "image", "foreignObject":
			return true
		}
	case "width", "height":
		switch n.name {
		case "rect", "image", "foreignObject":
			return true
		case "svg":
			// A symbol promoted to an SVG instance viewport keeps the symbol's
			// XML width/height attributes; CSS sizing declarations on the source
			// symbol do not become applicable merely because it is instantiated.
			if n.useInstanceStyleRoot != nil && n.useInstanceStyleRoot.name == "symbol" {
				return false
			}
			// SVG 2 §7.8 restricts CSS width/height sizing properties to the
			// outermost <svg>. Nested <svg> elements still accept the XML
			// attributes, but same-named CSS declarations are ignored.
			return !svgElementHasSVGViewportAncestor(n)
		}
	}
	return false
}

// svgGeometryProperty resolves SVG geometry properties through the CSS
// cascade and substitutes custom properties at computed-value time, so
// measurement and painting use the same winning, computed declaration.
func svgGeometryProperty(n *svgNode, key string, inherited ...[]cssCustomPropertyScope) string {
	var fallbacks []cssCustomPropertyScope
	if len(inherited) > 0 {
		fallbacks = inherited[0]
	}
	if n == nil { return "" }
	geometryProperty := false
	switch key {
	case "cx", "cy", "r", "rx", "ry", "x", "y", "x1", "y1", "x2", "y2", "width", "height":
		geometryProperty = true
	}
	var value string
	var ok bool
	if geometryProperty && !svgGeometryCSSPropertyApplies(n, key) {
		// CSS geometry-property applicability is narrower than the SVG XML
		// presentation-attribute map. In particular, <use> and <symbol> retain
		// XML width/height attributes but do not accept those names as CSS
		// properties; <use> x/y likewise remain XML-only geometry.
		if !svgGeometryPresentationAttributeApplies(n, key) {
			return ""
		}
		value, ok = n.attrs[key]
		if ok && n.svgVersion == SVGVersion11 && (key == "rx" || key == "ry") && strings.EqualFold(strings.TrimSpace(value), "auto") {
			return ""
		}
		if ok && !validSVGGeometryLengthValue(key, value, true) {
			return ""
		}
	} else {
		value, ok = styleProperty(n, key)
	}
	if !ok { return "" }
	value = strings.TrimSpace(value)
	// Geometry properties are non-inherited by default, but the CSS-wide
	// keywords still have their ordinary computed-value meanings.
	switch strings.ToLower(value) {
	case "inherit":
		return svgGeometryProperty(n.parent, key, fallbacks)
	case "initial", "unset", "revert", "revert-layer":
		// The SVG geometry property's initial value is represented by an
		// absent geometry value in this renderer (zero/auto is selected by
		// the property-specific length consumer).
		return ""
	}
	resolved, valid := resolveCSSCustomPropertiesWithFallbacks(n, fallbacks, value, 0)
	if !valid {
		// Invalid-at-computed-value geometry declarations use the property's
		// initial value rather than falling back to a lower-priority attribute.
		return ""
	}
	resolved = strings.TrimSpace(resolved)
	if !validSVGGeometryComputedLengthValue(key, resolved) {
		return ""
	}
	return resolved
}


 // svgLineEndpoints is the single used-value resolver for line geometry.
 // Painting, analytical bounds, and marker placement must share these exact
 // coordinates so CSS variables, font metrics, and viewport percentages cannot
 // drift between consumers.
 func svgLineEndpoints(n *svgNode, viewportWidth, viewportHeight, fontSize, rootFontSize float64, xHeight ...float64) []pathPoint {
	return svgLineEndpointsWithOrigin(n, viewportWidth, viewportHeight, fontSize, rootFontSize, 0, 0, xHeight...)
}

func svgLineEndpointsWithOrigin(n *svgNode, viewportWidth, viewportHeight, fontSize, rootFontSize, originX, originY float64, xHeight ...float64) []pathPoint {
	return []pathPoint{
		{svgViewportCoordinate(svgGeometryProperty(n, "x1"), 0, viewportWidth, originX, fontSize, rootFontSize,xHeight...), svgViewportCoordinate(svgGeometryProperty(n, "y1"), 0, viewportHeight, originY, fontSize, rootFontSize,xHeight...)},
		{svgViewportCoordinate(svgGeometryProperty(n, "x2"), 0, viewportWidth, originX, fontSize, rootFontSize,xHeight...), svgViewportCoordinate(svgGeometryProperty(n, "y2"), 0, viewportHeight, originY, fontSize, rootFontSize,xHeight...)},
	}
}

// svgRectCornerRadii resolves SVG 2 rx/ry geometry properties. Percentages
// use the corresponding viewport axis; auto copies the other resolved radius.
// The used radii are clamped so rounded corners cannot overlap.
func svgCornerRadii(rawRX, rawRY string, viewportWidth, viewportHeight, width, height, fontSize, rootFontSize float64, clampToBox bool, xHeight ...float64) (float64, float64) {
	resolve := func(raw string, reference float64) (float64, bool) {
		raw = strings.TrimSpace(raw)
		if raw == "" || strings.EqualFold(raw, "auto") { return 0, false }
		lower := strings.ToLower(raw)
		var value float64
		if strings.HasPrefix(lower, "calc(") || strings.HasPrefix(lower, "min(") ||
			strings.HasPrefix(lower, "max(") || strings.HasPrefix(lower, "clamp(") {
			resolved, valid := svgCSSMathLength(raw, reference, fontSize, rootFontSize,xHeight...)
			if !valid || resolved < 0 { return 0, false }
			value = resolved
		} else {
			value = nestedSVGLengthWithFont(raw, math.NaN(), reference, fontSize, rootFontSize,xHeight...)
		}
		if !finiteMatrixValue(value) || value < 0 { return 0, false }
		return value, true
	}
	rx, hasRX := resolve(rawRX, viewportWidth)
	ry, hasRY := resolve(rawRY, viewportHeight)
	// SVG 2: when one radius is auto, it copies the other used radius. The
	// copied radius is taken from the other axis' resolved value before the
	// per-axis box clamp below.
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
	// Copy the unclamped counterpart after clamping so an auto radius is not
	// silently shrunk to the other axis' box limit when its own box is larger.
	if !hasRX && hasRY { rx = ry }
	if !hasRY && hasRX { ry = rx }
	return rx, ry
}

func svgRectCornerRadii(rawRX, rawRY string, viewportWidth, viewportHeight, width, height, fontSize, rootFontSize float64, xHeight ...float64) (float64, float64) {
	return svgCornerRadii(rawRX, rawRY, viewportWidth, viewportHeight, width, height, fontSize, rootFontSize, true,xHeight...)
}

func svgEllipseRadii(rawRX, rawRY string, viewportWidth, viewportHeight, fontSize, rootFontSize float64, xHeight ...float64) (float64, float64) {
	return svgCornerRadii(rawRX, rawRY, viewportWidth, viewportHeight, 0, 0, fontSize, rootFontSize, false,xHeight...)
}

func svgEllipseRadiiForVersion(rawRX, rawRY string, viewportWidth, viewportHeight, fontSize, rootFontSize float64, version SVGVersion, xHeight ...float64) (float64, float64) {
	if version != SVGVersion11 {
		return svgEllipseRadii(rawRX, rawRY, viewportWidth, viewportHeight, fontSize, rootFontSize, xHeight...)
	}
	// SVG 1.1 gives omitted/invalid ellipse radii their zero initial value;
	// SVG 2 changes the initial value to auto, which copies the other radius.
	rx, _ := svgCornerRadii(rawRX, "", viewportWidth, viewportHeight, 0, 0, fontSize, rootFontSize, false, xHeight...)
	_, ry := svgCornerRadii("", rawRY, viewportWidth, viewportHeight, 0, 0, fontSize, rootFontSize, false, xHeight...)
	return rx, ry
}

// svgCircleRadius resolves the SVG 2 r geometry property. A negative or
// invalid radius has the initial used value zero and disables the circle.
func svgCircleRadius(raw string, viewportWidth, viewportHeight, fontSize, rootFontSize float64, xHeight ...float64) float64 {
	reference := svgViewportNormalizedDiagonal(viewportWidth, viewportHeight)
	resolved := strings.TrimSpace(raw)
	lower := strings.ToLower(resolved)
	var value float64
	if strings.HasPrefix(lower, "calc(") || strings.HasPrefix(lower, "min(") ||
		strings.HasPrefix(lower, "max(") || strings.HasPrefix(lower, "clamp(") {
		var valid bool
		value, valid = svgCSSMathLength(resolved, reference, fontSize, rootFontSize,xHeight...)
		if !valid { return 0 }
	} else {
		value = svgViewportLength(resolved, 0, reference, fontSize, rootFontSize,xHeight...)
	}
	// A negative computed r has the initial used value zero.
	if !finiteMatrixValue(value) || value < 0 { return 0 }
	return value
}


// svgImageConcreteSize applies SVG 2 image auto-sizing after intrinsic image
// dimensions are known. Explicit lengths retain the current viewport basis.
func svgImageConcreteSize(rawWidth, rawHeight string, viewportWidth, viewportHeight, fontSize, rootFontSize, intrinsicWidth, intrinsicHeight float64, hasIntrinsicWidth, hasIntrinsicHeight, hasIntrinsicRatio bool, xHeight ...float64) (float64, float64, error) {
	widthAuto := svgImageDimensionIsAuto(rawWidth) || svgDimensionIsNegative(rawWidth, viewportWidth, fontSize, rootFontSize)
	heightAuto := svgImageDimensionIsAuto(rawHeight) || svgDimensionIsNegative(rawHeight, viewportHeight, fontSize, rootFontSize)
	width := svgViewportLength(rawWidth, 0, viewportWidth, fontSize, rootFontSize,xHeight...)
	height := svgViewportLength(rawHeight, 0, viewportHeight, fontSize, rootFontSize,xHeight...)
	if widthAuto { width = 0 }
	if heightAuto { height = 0 }
	if widthAuto || heightAuto {
		if !finiteMatrixValue(intrinsicWidth) || !finiteMatrixValue(intrinsicHeight) ||
			intrinsicWidth < 0 || intrinsicHeight < 0 {
			return 0, 0, errors.New("SVG image has invalid intrinsic sizing metadata")
		}
		ratio := 0.0
		if hasIntrinsicRatio && intrinsicWidth > 0 && intrinsicHeight > 0 {
			ratio = intrinsicWidth / intrinsicHeight
		}
		switch {
		case widthAuto && heightAuto:
			// A replaced image may expose only one usable intrinsic dimension.
			// Preserve that dimension and use the default object size for the
			// unavailable axis instead of rejecting an otherwise valid source.
			// When a ratio exists, the intrinsic metadata helper has already
			// supplied the ratio-constrained default object dimensions.
			if hasIntrinsicRatio && intrinsicWidth > 0 && intrinsicHeight > 0 {
				width, height = intrinsicWidth, intrinsicHeight
			} else {
				switch {
				case hasIntrinsicWidth && intrinsicWidth > 0 && hasIntrinsicHeight && intrinsicHeight > 0:
					width, height = intrinsicWidth, intrinsicHeight
				case hasIntrinsicWidth && intrinsicWidth > 0:
					width, height = intrinsicWidth, 150
				case hasIntrinsicHeight && intrinsicHeight > 0:
					width, height = 300, intrinsicHeight
				default:
					width, height = 300, 150
				}
			}
		case widthAuto && ratio > 0:
			width = height * ratio
		case widthAuto && hasIntrinsicWidth:
			width = intrinsicWidth
		case widthAuto:
			width = 300
		case heightAuto && ratio > 0:
			height = width / ratio
		case heightAuto && hasIntrinsicHeight:
			height = intrinsicHeight
		case heightAuto:
			height = 150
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
	// Preserve the legacy helper contract: font-relative units require an
	// explicit font context and therefore fall back here. Production viewport
	// resolution uses nestedSVGLengthWithFont with the computed font sizes.
	return nestedSVGLengthWithFont(raw, fallback, reference, math.NaN(), math.NaN())
}

// validUseViewportDimensionOverride reports whether a use-level dimension is
// a valid non-negative value. SVG 2 ignores negative or malformed overrides,
// allowing the referenced svg/symbol dimension to remain the used value.
func svgUseGeometryAttribute(n *svgNode, key string) string {
	if n == nil || (key != "x" && key != "y" && key != "width" && key != "height") {
		return ""
	}
	// Keep <use> on the same SVG 2 geometry-property applicability and
	// computed-value path as other geometry-bearing SVG elements.
	return svgGeometryProperty(n, key)
}

// svgUseViewportDimensionAttribute returns the XML width/height attribute used
// to size a referenced SVG viewport. The referenced viewport override is
// established by the <use> element's width/height attributes; CSS width and
// height declarations on the <use> host must not be re-applied as a second
// viewport-sizing mechanism. x/y remain geometry properties and continue to
// use svgUseGeometryAttribute.
func svgUseViewportDimensionAttribute(n *svgNode, key string) string {
	if n == nil || n.name != "use" || (key != "width" && key != "height") {
		return ""
	}
	// <use> width/height are XML-only geometry attributes, but they still
	// participate in computed-value substitution (including var()). The
	// shared geometry resolver enforces that CSS width/height do not apply to
	// <use>, while resolving CSS-wide keywords and custom properties on the
	// XML presentation attribute consistently with the rest of SVG geometry.
	return svgGeometryProperty(n, key)
}

// svgUsePlacementWithViewportOrigin resolves the <use> x/y translation in
// the same viewport coordinate frame for normal instance rendering and
// host clip-path construction.
func svgUsePlacementWithViewportOrigin(n *svgNode, viewportWidth, viewportHeight, originX, originY,
	fontSize, rootFontSize, xHeight float64) (matrix, error) {
	if n == nil || n.name != "use" { return identity(), nil }
	x := svgViewportCoordinate(svgUseGeometryAttribute(n, "x"), 0,
		viewportWidth, originX, fontSize, rootFontSize, xHeight)
	y := svgViewportCoordinate(svgUseGeometryAttribute(n, "y"), 0,
		viewportHeight, originY, fontSize, rootFontSize, xHeight)
	placement := matrix{a: 1, d: 1, e: x, f: y}
	if !placement.finite() { return matrix{}, fmt.Errorf("%w: non-finite use x/y translation", ErrUnsupportedTransform) }
	return placement, nil
}

// svgUseSupplementalTransform resolves the SVG 2 x/y geometry translation
// for a <use> host. It is composed after the host's transform list and is
// shared by host graphical effects that use the referencing element's
// user-space coordinate system.
func svgUseSupplementalTransform(n *svgNode, viewportWidth, viewportHeight float64,
	fontSize, rootFontSize, xHeight float64) (matrix, error) {
	if n == nil || n.name != "use" {
		return identity(), nil
	}
	// Keep host-effect coordinate resolution identical to ordinary <use>
	// placement: SVG 2 x/y geometry accepts the same length-percentage and
	// CSS math forms, including calc()/min()/max()/clamp().
	x := svgViewportCoordinate(svgUseGeometryAttribute(n, "x"), 0,
			viewportWidth, 0, fontSize, rootFontSize, xHeight)
	y := svgViewportCoordinate(svgUseGeometryAttribute(n, "y"), 0,
		viewportHeight, 0, fontSize, rootFontSize, xHeight)
	translation := matrix{a: 1, d: 1, e: x, f: y}
	if !translation.finite() {
		return matrix{}, fmt.Errorf("%w: non-finite use x/y translation", ErrUnsupportedTransform)
	}
	return translation, nil
}

func validUseViewportDimensionOverride(raw string, viewportReference, fontSize, rootFontSize float64, xHeight ...float64) bool {
	// Use the shared SVG viewport length resolver so use-level width/height
	// overrides accept the same CSS math grammar as other geometry lengths.
	// The containing viewport remains the percentage basis; invalid-at-
	// computed-value and negative results leave the referenced viewport intact.
	value := svgViewportLength(raw, math.NaN(), viewportReference, fontSize, rootFontSize,xHeight...)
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
	if n == nil { return "" }
	// A symbol promoted to an SVG viewport by <use> is a shadow-tree
	// viewport, not an independently styled outermost <svg>. Its width and
	// height come from the symbol's XML attributes (or the dimensions copied
	// from the referencing <use>), never from CSS declarations matching the
	// source symbol's id/class. Keep this invariant at the viewport resolver
	// as well as in the general CSS geometry applicability table.
	if n.useInstanceStyleRoot != nil && n.useInstanceStyleRoot.name == "symbol" && (key == "width" || key == "height") {
		value, ok := n.attrs[key]
		if !ok || !validSVGGeometryLengthValue(key, value, true) { return "" }
		return strings.TrimSpace(value)
	}
	// Nested viewport geometry uses the same CSS cascade and computed-value
	// resolution as SVG geometry properties on other hosts. In particular,
	// CSS width/height override presentation attributes and their percentages
	// remain relative to the containing viewport when converted to used values.
	return svgGeometryProperty(n, key)
}

func nestedSVGViewportSizeInParent(n *svgNode, parentWidth, parentHeight, fontSize, rootFontSize float64, xHeight ...float64) (float64, float64) {
	rawWidth, rawHeight := nestedSVGViewportProperty(n, "width"), nestedSVGViewportProperty(n, "height")
	width := svgViewportLength(rawWidth, parentWidth, parentWidth, fontSize, rootFontSize,xHeight...)
	height := svgViewportLength(rawHeight, parentHeight, parentHeight, fontSize, rootFontSize,xHeight...)
	// SVG width/height negative values compute to auto; SVG viewport auto
	// resolves to 100% of the containing viewport.
	if svgDimensionIsNegative(rawWidth, parentWidth, fontSize, rootFontSize) { width = parentWidth }
	if svgDimensionIsNegative(rawHeight, parentHeight, fontSize, rootFontSize) { height = parentHeight }
	// SVG viewport dimensions are geometry properties; resolve min/max against
	// the containing viewport just like other SVG geometry dimensions.
	width = svgConstrainGeometrySize(n, "width", width, parentWidth, fontSize, rootFontSize)
	height = svgConstrainGeometrySize(n, "height", height, parentHeight, fontSize, rootFontSize)
	return width, height
}

// SVG x/y percentages on a nested viewport are measured from the active
// user-space viewport origin. Absolute lengths are already expressed in that
// user coordinate system and must not be shifted a second time. Keep this
// distinction shared by raster and analytical-bounds traversal.
func nestedSVGViewportOriginWithParentOrigin(n *svgNode, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize, originX, originY float64, xHeight ...float64) (float64, float64) {
	return svgViewportCoordinate(nestedSVGViewportProperty(n, "x"), 0, parentViewportWidth, originX, fontSize, rootFontSize, xHeight...),
		svgViewportCoordinate(nestedSVGViewportProperty(n, "y"), 0, parentViewportHeight, originY, fontSize, rootFontSize, xHeight...)
}

func nestedSVGViewportOrigin(n *svgNode, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize float64, xHeight ...float64) (float64, float64) {
	return nestedSVGViewportOriginWithParentOrigin(n, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize, 0, 0, xHeight...)
}

// nestedSVGViewportClipsOverflow applies the nested SVG viewport's
// default clipping while respecting CSS-wide keywords that reset overflow
// to its initial value. The initial value of overflow is visible.
// nestedSVGChildrenClipWithinViewport reports whether every directly painted
// child is a simple geometry node whose own ClipPath already confines its
// complete contribution to the nested SVG viewport. In that case the
// post-render viewport compositor would apply the same edge coverage twice.
// Keep this optimization deliberately conservative: unsupported structures
// continue through the ordinary viewport clipping path.
// nestedSVGOverflowDeclarationIsInherit reports an effective author or
// presentation declaration of inherit before styleProperty resolves it.
// The distinction matters because an inherited visible value is different
// from an omitted nested-SVG overflow declaration (whose SVG viewport UA
// default clips).
func nestedSVGOverflowDeclarationIsInherit(n *svgNode) bool {
	if n == nil {
		return false
	}
	// Use the canonical candidate stream, including the inline declaration.
	// Reconstructing an inline candidate here used to duplicate cascade-layer
	// ordering and drift from styleProperty when the cascade rules changed.
	candidates := cssCascadeCandidates(n, "overflow")
	winner, ok := resolveCSSCascadeCandidates(candidates, func(value string) (string, bool) {
		return value, true
	})
	if ok {
		return strings.EqualFold(strings.TrimSpace(winner.value), "inherit")
	}
	return strings.EqualFold(strings.TrimSpace(n.attrs["overflow"]), "inherit")
}

func nestedSVGViewportClipsOverflow(n *svgNode) bool {
	if n == nil {
		return false
	}
	raw := strings.TrimSpace(nodeProperty(n, "overflow"))
	if nestedSVGOverflowDeclarationIsInherit(n) {
		if n.parent == nil {
			return false
		}
		// CSS overflow's computed initial value on a non-viewport parent
		// (for example <g>) is visible. Do not reinterpret the empty result
		// after styleProperty resolves inherit as the nested SVG's UA default.
		parentRaw := strings.TrimSpace(nodeProperty(n.parent, "overflow"))
		if parentRaw == "" && n.parent.name != "svg" && n.parent.name != "symbol" &&
			n.parent.name != "image" && n.parent.name != "foreignObject" &&
			n.parent.name != "pattern" && n.parent.name != "marker" {
			return false
		}
		return nestedSVGViewportClipsOverflow(n.parent)
	}
	if raw == "" {
		// SVG viewports and Marker viewports have a clipping UA default.
		// Marker overflow is hidden by default even though CSS overflow's
		// general initial value is visible; an explicit declaration below
		// overrides this default.
		return n.name == "svg" || n.name == "marker"
	}
	// Presentation attributes and CSS declarations may contain var().
	// Resolve it in the declaring element's custom-property environment
	// before interpreting the computed overflow value.
	resolved, err := resolveCSSVariables(n, raw)
	if err != nil {
		// overflow is not inherited. An invalid-at-computed-value-time
		// declaration therefore behaves as unset and uses the initial value
		// (visible), rather than inheriting the parent's overflow.
		return false
	}
	raw = strings.ToLower(strings.TrimSpace(resolved))
	switch raw {
	case "visible", "initial", "unset":
		return false
	case "inherit":
		if n.parent == nil {
			return false
		}
		return nestedSVGViewportClipsOverflow(n.parent)
	case "hidden", "scroll", "clip":
		return true
	case "auto":
		// This renderer does not expose a scrolling mechanism. SVG 2 therefore
		// requires auto to behave as visible rather than clipping descendants.
		return false
	case "":
		return n.name == "svg"
	default:
		// Invalid values compute to the property's initial value.
		return false
	}
}

func nestedSVGViewportMatrix(n *svgNode, parent matrix, viewportWidth, viewportHeight, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize float64, xHeight ...float64) (matrix, bool, error) {
	return nestedSVGViewportMatrixWithParentOrigin(n, parent, viewportWidth, viewportHeight, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize, 0, 0, xHeight...)
}

func nestedSVGViewportMatrixWithParentOrigin(n *svgNode, parent matrix, viewportWidth, viewportHeight, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize, originX, originY float64, xHeight ...float64) (matrix, bool, error) {
	x, y := nestedSVGViewportOriginWithParentOrigin(n, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize, originX, originY, xHeight...)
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
			tx, ty = math.FMA(-viewX, scale, offsetX), math.FMA(-viewY, scale, offsetY)
		} else { tx, ty = math.FMA(-viewX, scaleX, 0), math.FMA(-viewY, scaleY, 0) }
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
			// A preferred language matches an equal systemLanguage tag or
			// a hyphen-delimited prefix of that tag (for example, "en" matches
			// "en-US", but "en-US" does not match "en").
			if language == tag || strings.HasPrefix(tag, language+"-") { return true }
		}
	}
	return false
}

func isSVGWhitespace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r'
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

// SVG 1.1 Appendix O defines Shape as support for rect, circle, line,
// polyline, polygon, ellipse, and path. The renderer implements all seven
// shape elements, so this is the only feature string currently advertised.
// Do not add aggregate feature strings such as SVG-static until every member
// feature in their normative expansion is implemented and verified.
var supportedSVG11FeatureStrings = map[string]struct{}{
	"http://www.w3.org/TR/SVG11/feature#Shape": {},
}

// requiredFeaturesSupported applies the SVG feature-string all-of test.
// Unknown, unsupported, and empty feature lists fail closed.
func requiredFeaturesSupported(value string, supported map[string]struct{}) bool {
	tokens := strings.FieldsFunc(value, isSVGWhitespace)
	if len(tokens) == 0 { return false }
	for _, token := range tokens {
		if _, ok := supported[token]; !ok { return false }
	}
	return true
}

// conditionalProcessingMatches evaluates the three SVG 1.1 conditional
// processing tests. It is used unconditionally for direct children selected
// by <switch>; ordinary rendering must additionally check the element's
// applicability via conditionalProcessingAppliesToDirectRendering.
func conditionalProcessingMatches(n *svgNode, preferred []string) bool {
	if n == nil { return false }
	if value, present := n.attrs["requiredFeatures"]; present && !requiredFeaturesSupported(value, supportedSVG11FeatureStrings) { return false }
	if value, present := n.attrs["requiredExtensions"]; present && !requiredExtensionsSupported(value, nil) { return false }
	if value, present := n.attrs["systemLanguage"]; present && !systemLanguageMatches(value, preferred) { return false }
	return true
}

// conditionalProcessingAppliesToDirectRendering reports whether the node is
// itself processed as rendered content. SVG 1.1 test attributes act as a
// simple switch on an element when used outside <switch>; never-rendered
// resource roots are the exceptions. A <switch> always evaluates its direct
// children separately, including resource-like child types if present.
func conditionalProcessingAppliesToDirectRendering(n *svgNode) bool {
	if n == nil { return false }
	switch n.name {
	case "defs", "cursor", "mask", "clipPath", "filter", "pattern", "linearGradient", "radialGradient":
		return false
	default:
		return true
	}
}

 // foreignObjectViewportGeometry resolves the element's SVG geometry in the
 // active user coordinate viewport. The returned rectangle is local to the
 // already-composed element transform; callers must apply that transform once.
 func foreignObjectViewportGeometry(n *svgNode, viewportWidth, viewportHeight, fontSize, rootFontSize float64, xHeight ...float64) (foreignLayoutClip, error) {
  originX, originY := 0.0, 0.0
  if len(xHeight) >= 3 { originX, originY = xHeight[len(xHeight)-2], xHeight[len(xHeight)-1]; xHeight = xHeight[:len(xHeight)-2] }
  if n == nil || n.name != "foreignObject" || n.namespaceURI != svgNamespaceURI {
   return foreignLayoutClip{}, fmt.Errorf("%w: foreignObject geometry requires an SVG foreignObject node", ErrUnsupportedElement)
  }
  for _, value := range []float64{viewportWidth, viewportHeight, fontSize, rootFontSize} {
   if !finiteMatrixValue(value) || value < 0 { return foreignLayoutClip{}, fmt.Errorf("%w: invalid foreignObject viewport or font context", ErrUnsupportedTransform) }
  }
  if viewportWidth == 0 || viewportHeight == 0 { return foreignLayoutClip{}, nil }
  x := svgViewportCoordinate(svgGeometryProperty(n, "x"), 0, viewportWidth, originX, fontSize, rootFontSize, xHeight...)
  y := svgViewportCoordinate(svgGeometryProperty(n, "y"), 0, viewportHeight, originY, fontSize, rootFontSize, xHeight...)
  width := svgViewportLength(svgGeometryProperty(n, "width"), 0, viewportWidth, fontSize, rootFontSize, xHeight...)
  height := svgViewportLength(svgGeometryProperty(n, "height"), 0, viewportHeight, fontSize, rootFontSize, xHeight...)
  width = svgConstrainGeometrySize(n, "width", width, viewportWidth, fontSize, rootFontSize, xHeight...)
  height = svgConstrainGeometrySize(n, "height", height, viewportHeight, fontSize, rootFontSize, xHeight...)
  // Negative SVG geometry dimensions compute to auto. For foreignObject,
  // the auto used value is zero; normalize after min/max constraints just as
  // the analytical geometry-bounds path does, rather than returning an error.
  if width < 0 { width = 0 }
  if height < 0 { height = 0 }
  geometry := foreignLayoutClip{x:x, y:y, width:width, height:height}
  if !finiteMatrixValue(x) || !finiteMatrixValue(y) || !finiteMatrixValue(width) || !finiteMatrixValue(height) ||
   math.Abs(x) > maxForeignObjectLayoutExtent || math.Abs(y) > maxForeignObjectLayoutExtent ||
   width < 0 || height < 0 || width > maxForeignObjectLayoutExtent || height > maxForeignObjectLayoutExtent {
   return foreignLayoutClip{}, fmt.Errorf("%w: invalid foreignObject geometry", ErrUnsupportedTransform)
  }
  return geometry, nil
 }


 // foreignObjectViewportDeviceClip transforms the foreignObject viewport into
// device space, intersects its SVG 1.1 clip rectangle when present, and then
// bounds the result to the destination surface. Ancestor clips remain enforced
// by the surrounding renderNode layer.
func foreignObjectViewportDeviceClip(n *svgNode, viewportWidth, viewportHeight, fontSize, rootFontSize float64, clipValue string, transform matrix, bounds image.Rectangle, xHeight ...float64) ([]foreignLayoutPoint, error) {
	geometry, err := foreignObjectViewportGeometry(n, viewportWidth, viewportHeight, fontSize, rootFontSize, xHeight...)
	if err != nil {
		return nil, err
	}
	if geometry.width == 0 || geometry.height == 0 || bounds.Empty() {
		return nil, nil
	}
	transformed, err := transformForeignLayoutClip(geometry, transform)
	if err != nil {
		return nil, err
	}
	device := append([]foreignLayoutPoint(nil), transformed[:]...)

	// The legacy clip rectangle is expressed in the foreignObject's newly
	// established viewport, whose local origin is the element's x/y position.
	// Resolve against the viewport's own width and height, then map the
	// resulting rectangle through the same element transform as its content.
	if clipBounds, applies := svg11ClipBounds(clipValue, nil, geometry.width, geometry.height, fontSize, xHeight...); applies {
		if !clipBounds.valid {
			return nil, nil
		}
		localClip := foreignLayoutClip{
			x:      geometry.x + clipBounds.minX,
			y:      geometry.y + clipBounds.minY,
			width:  clipBounds.maxX - clipBounds.minX,
			height: clipBounds.maxY - clipBounds.minY,
		}
		clipDevice, clipErr := transformForeignLayoutClip(localClip, transform)
		if clipErr != nil {
			return nil, clipErr
		}
		device, err = intersectForeignLayoutPolygons(device, clipDevice[:])
		if err != nil || len(device) == 0 {
			return device, err
		}
	}

	surface := []foreignLayoutPoint{
		{x: float64(bounds.Min.X), y: float64(bounds.Min.Y)},
		{x: float64(bounds.Max.X), y: float64(bounds.Min.Y)},
		{x: float64(bounds.Max.X), y: float64(bounds.Max.Y)},
		{x: float64(bounds.Min.X), y: float64(bounds.Max.Y)},
	}
	clipped, clipErr := intersectForeignLayoutPolygons(device, surface)
	if clipErr != nil || len(clipped) == 0 {
		return clipped, clipErr
	}
	return normalizeForeignLayoutPolygon(clipped, foreignLayoutPolygonArea2(device)), nil
}

// normalizeForeignLayoutPolygon gives equivalent clipped polygons a stable
// vertex order. Sutherland-Hodgman can choose a different cyclic starting
// vertex when subject and clip edges coincide; preserve the original viewport
// winding and rotate the result to its topmost, then leftmost, vertex.
func normalizeForeignLayoutPolygon(polygon []foreignLayoutPoint, referenceArea2 float64) []foreignLayoutPoint {
	if len(polygon) < 3 || referenceArea2 == 0 {
		return polygon
	}
	result := append([]foreignLayoutPoint(nil), polygon...)
	area2 := foreignLayoutPolygonArea2(result)
	if area2 != 0 && area2*referenceArea2 < 0 {
		for left, right := 0, len(result)-1; left < right; left, right = left+1, right-1 {
			result[left], result[right] = result[right], result[left]
		}
	}
	start := 0
	for i := 1; i < len(result); i++ {
		if result[i].y < result[start].y ||
			(result[i].y == result[start].y && result[i].x < result[start].x) {
			start = i
		}
	}
	if start == 0 {
		return result
	}
	ordered := make([]foreignLayoutPoint, 0, len(result))
	ordered = append(ordered, result[start:]...)
	ordered = append(ordered, result[:start]...)
	return ordered
}


// svgPlainUseChainExceedsReferenceLimit cheaply recognizes direct, unstyled
// use-to-use chains. It is deliberately conservative: if style, conditional
// processing, or a cycle could change whether a hop is traversed, it leaves
// the ordinary renderer in charge. The terminal clipPath reference is counted
// because clipPath remains active while the referenced target is rendered.
func svgPlainUseChainExceedsReferenceLimit(firstID string, ids map[string]*svgNode,
	useStack, clipStack map[string]bool, budget *temporarySurfaceBudget) bool {
	depth := activeSVGReferenceDepth(useStack, clipStack, budget)
	seen := make(map[string]bool)
	id := firstID
	for id != "" {
		if useStack[id] || seen[id] {
			return false
		}
		target := ids[id]
		if target == nil {
			return false
		}
		depth++
		if depth > maxSVGReferenceDepth {
			return true
		}
		seen[id] = true
		if target.name == "use" {
			for _, key := range []string{"style", "display", "visibility", "requiredFeatures", "requiredExtensions", "systemLanguage"} {
				if _, present := target.attrs[key]; present {
					return false
				}
			}
			href, ok := target.attrs["href"]
			if !ok {
				href = target.attrs["xlink:href"]
			}
			id = svgNodeLocalFragmentReference(target, href)
			continue
		}
		for _, key := range []string{"style", "display", "visibility", "requiredFeatures", "requiredExtensions", "systemLanguage"} {
			if _, present := target.attrs[key]; present {
				return false
			}
		}
		clipID := svgNodeCSSURLReference(target, strings.TrimSpace(nodeProperty(target, "clip-path")))
		if clipID != "" && !clipStack[clipID] {
			if clip := ids[clipID]; clip != nil && clip.name == "clipPath" {
				depth++
				return depth > maxSVGReferenceDepth
			}
		}
		return false
	}
	return false
}

// svgUseReferenceTargetIsNonGraphics identifies SVG resources and metadata
// nodes that cannot be instantiated as graphics by <use>. Reject these before
// building a shadow instance: resource roots have their own reference and
// evaluation scopes and must not enter the ordinary graphics-instance path.
func svgUseReferenceTargetIsNonGraphics(target *svgNode) bool {
	if target == nil || !isSVGElementNode(target) {
		return true
	}
	switch target.name {
	case "defs", "desc", "title", "metadata", "style",
		"linearGradient", "radialGradient", "pattern", "clipPath",
		"mask", "filter", "marker", "stop":
		return true
	default:
		return false
	}
}

func renderNodeContent(dst *image.RGBA,n *svgNode,parent svgStyle,m matrix,gradients map[string]*svgGradient,patterns map[string]*svgPattern,ids map[string]*svgNode,useStack map[string]bool,clipStack map[string]bool,budget *temporarySurfaceBudget) (renderErr error) {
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
	// An enable-background:new container starts with its own isolated paint
	// destination. The caller's dst may already contain pixels painted before
	// this scope; importing those pixels would leak the pre-scope backdrop into
	// BackgroundImage. Nested scopes seed their Background surface from the
	// nearest ancestor frame, while their visible contribution is committed to
	// the caller only after the complete subtree renders successfully.
	var scopeDestination *image.RGBA
	var scopeLayer *image.RGBA
	var releaseScopeLayer func()
	if backgroundFrame != nil && backgroundFrame.mode == enableBackgroundNew {
		var allocErr error
		scopeLayer, releaseScopeLayer, allocErr = budget.allocate(dst.Bounds())
		if allocErr != nil {
			return allocErr
		}
		scopeDestination = dst
		dst = scopeLayer
		defer func() {
			if renderErr == nil {
				compositeSurfaceOver(scopeDestination, scopeLayer, 1)
			}
			releaseScopeLayer()
		}()
	}
	// Resolve computed font context before geometry lengths such as em/ex/rem.
	// Resolve computed font context before geometry lengths such as em/ex/rem.
	containerStyle := styleForWithBudget(n, parent, budget)
	selectedXHeight,xHeightErr:=svgComputedFontXHeight(containerStyle,budget)
	if xHeightErr!=nil{return xHeightErr}
	containerStyle.xHeight=selectedXHeight
	rootFontSize := rootComputedFontSizeWithBudget(n, budget)
	viewportWidth, viewportHeight := 0.0, 0.0
	parentViewportWidth, parentViewportHeight := 0.0, 0.0
	if n.name == "svg" {
		parentViewportWidth, parentViewportHeight = budget.viewportWidth, budget.viewportHeight
		if parentViewportWidth <= 0 || parentViewportHeight <= 0 {			parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())		}
		viewportWidth, viewportHeight = nestedSVGViewportSizeInParent(n, parentViewportWidth, parentViewportHeight, containerStyle.fontSize, rootFontSize,containerStyle.xHeight)
	}
	viewBoxX, viewBoxY, viewBoxWidth, viewBoxHeight := 0.0, 0.0, 0.0, 0.0
	hasViewBox := false
	if n.name == "svg" {
		var viewBoxErr error
		viewBoxX, viewBoxY, viewBoxWidth, viewBoxHeight, hasViewBox, viewBoxErr = parseViewBox(n.attrs["viewBox"])
		if viewBoxErr != nil { return viewBoxErr }
	}
	transformViewportWidth, transformViewportHeight := viewportWidth, viewportHeight
	if n.name == "svg" {
		transformViewportWidth, transformViewportHeight = parentViewportWidth, parentViewportHeight
	} else if transformViewportWidth <= 0 || transformViewportHeight <= 0 {
		transformViewportWidth, transformViewportHeight = budget.viewportWidth, budget.viewportHeight
	}
	var transformViewBox floatBounds
	if hasViewBox {
		transformViewBox = floatBounds{minX: viewBoxX, minY: viewBoxY,
			maxX: viewBoxX + viewBoxWidth, maxY: viewBoxY + viewBoxHeight, valid: true}
	}
	restoreNestedViewport := func() {}
	localTransform, transformErr := nodeTransformWithContext(n, ids, useStack,
		transformViewportWidth, transformViewportHeight, containerStyle.fontSize, rootFontSize,
		budget, parent, transformViewBox, hasViewBox)
	if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
	if n.name == "svg" {
		// The nested viewport's x/y placement and viewBox mapping establish
		// the element's local coordinate frame. CSS transform is applied in
		// that frame, so transform-origin:view-box remains anchored to the
		// viewBox rather than rotating the viewport's placement translation.
		viewportTransform, visible, viewportErr := nestedSVGViewportMatrixWithParentOrigin(n, identity(),
			viewportWidth, viewportHeight, parentViewportWidth, parentViewportHeight,
			containerStyle.fontSize, rootFontSize, svgViewportOriginX(budget),
			svgViewportOriginY(budget), containerStyle.xHeight)
		if viewportErr != nil { return viewportErr }
		if !visible { return nil }
		// The SVG element transform acts on the viewport in the containing
		// user coordinate system. Compose it outside viewport placement and
		// viewBox mapping; this matches bounds traversal and the equivalent
		// <use> instance path when affine operations do not commute.
		m, transformErr = multiplyFiniteMatrices(m, localTransform)
		if transformErr == nil { m, transformErr = multiplyFiniteMatrices(m, viewportTransform) }
		if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		if parent.paintUserTransformSet {
			containerStyle.paintUserTransform, transformErr = multiplyFiniteMatrices(parent.paintUserTransform, localTransform)
			if transformErr == nil {
				containerStyle.paintUserTransform, transformErr = multiplyFiniteMatrices(containerStyle.paintUserTransform, viewportTransform)
			}
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			containerStyle.paintUserTransformSet = true
		}
	} else {
		m, transformErr = multiplyFiniteMatrices(m, localTransform)
		if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		if parent.paintUserTransformSet {
			containerStyle.paintUserTransform, transformErr = multiplyFiniteMatrices(parent.paintUserTransform, localTransform)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			containerStyle.paintUserTransformSet = true
		}
	}
	if n.name == "svg" {
		contextWidth, contextHeight := viewportWidth, viewportHeight
		contextOriginX, contextOriginY := 0.0, 0.0
		if hasViewBox {
			contextWidth, contextHeight = viewBoxWidth, viewBoxHeight
			contextOriginX, contextOriginY = viewBoxX, viewBoxY
		}
		restoreNestedViewport = budget.pushViewport(contextWidth, contextHeight, contextOriginX, contextOriginY)
		defer restoreNestedViewport()
		// Re-resolve percentage-bearing inherited dash components and the
		// inherited diagonal against the descendant viewport just established.
		containerStyle.viewportDiagonal = normalizedSVGViewportDiagonal(contextWidth, contextHeight)
		containerStyle.rootFontSize = rootFontSize
		svgReResolveInheritedDashArray(&containerStyle)
		svgReResolveInheritedDashOffset(&containerStyle)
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
	// The document ID table is authoritative when duplicate IDs shadow an
	// earlier paint server. A stale viewport-scoped paint map must never make
	// a wrong-type winning ID look like a gradient or Pattern: SVG2 requires
	// the explicit fallback paint to be used in that case.
	if target := ids[s.fillRef]; s.fillRef != "" && target != nil &&
		target.name != "linearGradient" && target.name != "radialGradient" && target.name != "pattern" {
		s.fillRef = ""
	}
	if target := ids[s.strokeRef]; s.strokeRef != "" && target != nil &&
		target.name != "linearGradient" && target.name != "radialGradient" && target.name != "pattern" {
		s.strokeRef = ""
	}
	if budget != nil {
		root := svgDocumentRoot(n, budget)
		if limited := budget.patternDepthLimitedDefinitions[root]; len(limited) > 0 {
			for _, property := range []string{"fill", "stroke"} {
				raw, present := styleProperty(n, property)
				if !present { continue }
				if resolved, valid := resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, raw, 0); valid {
					raw = resolved
				} else {
					continue
				}
				if ref := svgNodeCSSURLPaintReference(n, raw); ref != "" && limited[ref] {
					return ErrDocumentTooComplex
				}
			}
		}
	}
	// A nested container with descendant BackgroundImage/BackgroundAlpha
	// consumers needs a private, incrementally updated snapshot. The completed
	// container contribution is published to its enclosing snapshot only once,
	// after all child-level filters have observed their preceding siblings.
	backgroundSnapshotActive := false
	if backgroundFrame != nil && backgroundFrame.mode == enableBackgroundAccumulate &&
		subtreeHasBackgroundFilter(n, ids) && nearestBackgroundNewFrame(budget) != nil {
		restoreSnapshot, snapshotErr := budget.pushBackgroundSnapshot(dst.Bounds())
		if snapshotErr != nil {
			return snapshotErr
		}
		defer restoreSnapshot()
		backgroundSnapshotActive = true
	}
	drawVisible:=s.visibility!="hidden"&&s.visibility!="collapse"
	switch n.name {
	case "svg","g","a","switch":
	case "title","desc","metadata","defs","style":
		return nil
	case "rect":
		if !drawVisible { break }
		viewportWidth, viewportHeight := budget.viewportWidth, budget.viewportHeight
		if viewportWidth <= 0 || viewportHeight <= 0 {
			viewportWidth, viewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		rootFontSize := rootComputedFontSizeWithBudget(n, budget)
		x := svgViewportCoordinate(svgGeometryProperty(n, "x", s.customPropertyFallback), 0, viewportWidth, budget.viewportOriginX, s.fontSize, rootFontSize,s.xHeight)
		y := svgViewportCoordinate(svgGeometryProperty(n, "y", s.customPropertyFallback), 0, viewportHeight, budget.viewportOriginY, s.fontSize, rootFontSize,s.xHeight)
		w := svgViewportLength(svgGeometryProperty(n, "width", s.customPropertyFallback), 0, viewportWidth, s.fontSize, rootFontSize,s.xHeight)
		h := svgViewportLength(svgGeometryProperty(n, "height", s.customPropertyFallback), 0, viewportHeight, s.fontSize, rootFontSize,s.xHeight)
		w = svgConstrainGeometrySize(n, "width", w, viewportWidth, s.fontSize, rootFontSize)
		h = svgConstrainGeometrySize(n, "height", h, viewportHeight, s.fontSize, rootFontSize)
		// A negative rectangle extent is invalid geometry. Propagate the
		// failure to the enclosing render transaction instead of silently
		// treating it as an empty rectangle; Background capture relies on
		// child errors to avoid publishing incomplete sibling contributions.
		if w < 0 || h < 0 { return fmt.Errorf("negative rectangle dimensions") }
		// SVG rectangles with a zero width or height are non-rendering
		// geometry; they must not paint stroke or vertex markers.
		if w == 0 || h == 0 { break }
		radiusX, radiusY := svgRectCornerRadii(svgGeometryProperty(n, "rx", s.customPropertyFallback), svgGeometryProperty(n, "ry", s.customPropertyFallback),
			viewportWidth, viewportHeight, w, h, s.fontSize, rootFontSize,s.xHeight)
		pathTolerance := svgGeometrySamplingTolerance(n, s) / matrixMaxScale(m)
		local, pathErr := roundedRectPath(x,y,w,h,radiusX,radiusY,pathTolerance)
		if pathErr != nil { return fmt.Errorf("rounded rectangle path: %w", pathErr) }
		if err := fillShape(dst, [][]pathPoint{local}, s, m, gradients, patterns, floatBounds{minX:x, minY:y, maxX:x+w, maxY:y+h, valid:true}, budget); err != nil { return err }
		strokeStyle := svgStrokeStyleWithPathLength(n, s, []pathSubpath{{points: local, closed: true}}, m)
		renderStrokePaint(dst, local, true, strokeStyle, m, gradients, patterns)
		// Marker placement follows the rectangle's semantic path vertices,
		// not the flattened samples used to rasterize its rounded corners.
		markerPoints := roundedRectMarkerVertices(x, y, w, h, radiusX, radiusY)
		if err:=renderMarkersWithBounds(dst,n,[][]pathPoint{markerPoints},floatBounds{minX:x,minY:y,maxX:x+w,maxY:y+h,valid:true},[]bool{true},nil,nil,s,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
	case "circle","ellipse":
		if !drawVisible { break }
		viewportWidth, viewportHeight := budget.viewportWidth, budget.viewportHeight
		if viewportWidth <= 0 || viewportHeight <= 0 {
			viewportWidth, viewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		rootFontSize := rootComputedFontSizeWithBudget(n, budget)
		cx := svgViewportCoordinate(svgGeometryProperty(n, "cx", s.customPropertyFallback), 0, viewportWidth, budget.viewportOriginX, s.fontSize, rootFontSize,s.xHeight)
		cy := svgViewportCoordinate(svgGeometryProperty(n, "cy", s.customPropertyFallback), 0, viewportHeight, budget.viewportOriginY, s.fontSize, rootFontSize,s.xHeight)
		rx, ry := 0.0, 0.0
		if n.name == "circle" {
			r := svgCircleRadius(svgGeometryProperty(n, "r", s.customPropertyFallback), viewportWidth, viewportHeight, s.fontSize, rootFontSize,s.xHeight)
			rx, ry = r, r
		} else {
			rx, ry = svgEllipseRadiiForVersion(svgGeometryProperty(n, "rx", s.customPropertyFallback), svgGeometryProperty(n, "ry", s.customPropertyFallback), viewportWidth, viewportHeight, s.fontSize, rootFontSize, n.svgVersion, s.xHeight)
		}
		// A circle/ellipse with a zero used radius is disabled by SVG and
		// must not emit marker artwork at its degenerate centerline.
		if rx == 0 || ry == 0 { break }
		ellipseSegments := adaptiveEllipseSegmentsWithTolerance(rx, ry, m, svgGeometrySamplingTolerance(n, s))
		local:=ellipseFloatPolygon(cx,cy,rx,ry,identity(),ellipseSegments)
		if err := fillShape(dst, [][]pathPoint{local}, s, m, gradients, patterns, floatBounds{minX:cx-rx, minY:cy-ry, maxX:cx+rx, maxY:cy+ry, valid:true}, budget); err != nil { return err }
		strokeStyle := svgStrokeStyleWithPathLength(n, s, []pathSubpath{{points: local, closed: true}}, m)
		renderStrokePaint(dst, local, true, strokeStyle, m, gradients, patterns)
		// SVG 2 defines circle and ellipse through four quarter-arc
		// segments. Use those semantic vertices and analytic tangents for
		// markers; adaptive polygon samples are only for raster painting.
		markerPoints, markerIncoming, markerOutgoing := ellipseMarkerGeometry(cx, cy, rx, ry)
		if err:=renderMarkersWithBounds(dst,n,[][]pathPoint{markerPoints},floatBounds{minX:cx-rx,minY:cy-ry,maxX:cx+rx,maxY:cy+ry,valid:true},[]bool{true},[][]pathPoint{markerIncoming},[][]pathPoint{markerOutgoing},s,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
	case "line":
		if !drawVisible { break }
		viewportWidth, viewportHeight := budget.viewportWidth, budget.viewportHeight
		if viewportWidth <= 0 || viewportHeight <= 0 {
			viewportWidth, viewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		rootFontSize := rootComputedFontSizeWithBudget(n, budget)
		local := svgLineEndpointsWithOrigin(n, viewportWidth, viewportHeight, s.fontSize, rootFontSize, budget.viewportOriginX, budget.viewportOriginY, s.xHeight)
		strokeStyle := svgStrokeStyleWithPathLength(n, s, []pathSubpath{{points: local}}, m)
		renderStrokePaint(dst, local, false, strokeStyle, m, gradients, patterns)
		if err:=renderMarkersWithBounds(dst,n,[][]pathPoint{local},func() floatBounds { b,_:=geometryFloatBounds([][]pathPoint{local}); return b }(),[]bool{false},nil,nil,s,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
	case "polygon","polyline":
		if !drawVisible { break }
		local:=parseFloatPoints(n.attrs["points"])
		if n.name == "polygon" { if bounds, ok := geometryFloatBounds([][]pathPoint{local}); ok { if err := fillShape(dst, [][]pathPoint{local}, s, m, gradients, patterns, bounds, budget); err != nil { return err } } }
		strokeStyle := svgStrokeStyleWithPathLength(n, s, []pathSubpath{{points: local, closed: n.name == "polygon"}}, m)
		renderStrokePaint(dst, local, n.name == "polygon", strokeStyle, m, gradients, patterns)
		markerPoints:=local
		if n.name=="polygon" && len(local)>0 {
			// The equivalent path for a polygon closes back to its first vertex.
			markerPoints=append(append([]pathPoint(nil),local...),local[0])
		}
		if err:=renderMarkersWithBounds(dst,n,[][]pathPoint{markerPoints},func() floatBounds { b,_:=geometryFloatBounds([][]pathPoint{local}); return b }(),[]bool{n.name=="polygon"},nil,nil,s,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
	case "path":
		if !drawVisible { break }
		if err:=renderPathElement(dst,n,s,m,gradients,patterns);err!=nil{return err}
		pathData,err:=svgPathData(n);if err!=nil{return fmt.Errorf("invalid path data: %w",err)}
		paths,err:=parsePathWithTolerance(pathData,0.25/matrixMaxScale(m));if err!=nil{return err}
		markerPoints:=make([][]pathPoint,0,len(paths));boundsPaths:=make([][]pathPoint,0,len(paths));closed:=make([]bool,0,len(paths));incoming:=make([][]pathPoint,0,len(paths));outgoing:=make([][]pathPoint,0,len(paths))
		for _,subpath:=range paths{points:=subpath.vertices;if len(points)==0{points=subpath.points};markerPoints=append(markerPoints,points);boundsPaths=append(boundsPaths,subpath.points);closed=append(closed,subpath.closed);incoming=append(incoming,subpath.incoming);outgoing=append(outgoing,subpath.outgoing)}
		objectBounds,_:=geometryFloatBounds(boundsPaths)
		if err:=renderMarkersWithBounds(dst,n,markerPoints,objectBounds,closed,incoming,outgoing,s,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
	case "use":
		href, hasHref := n.attrs["href"]
		if !hasHref {
			href = n.attrs["xlink:href"]
		}
		id:=svgNodeLocalFragmentReference(n, href)
		target:=ids[id]
		if id != "" && !svgUseReferenceTargetIsNonGraphics(target) && !useStack[id] {
			if svgPlainUseChainExceedsReferenceLimit(id, ids, useStack, clipStack, budget) {
				return ErrDocumentTooComplex
			}
			if activeSVGReferenceDepth(useStack, clipStack, budget)>=maxSVGReferenceDepth { return ErrDocumentTooComplex }
			parentViewportWidth, parentViewportHeight := budget.viewportWidth, budget.viewportHeight
			parentViewportOriginX, parentViewportOriginY := budget.viewportOriginX, budget.viewportOriginY
			if parentViewportWidth <= 0 || parentViewportHeight <= 0 {
				parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
			}
			usePlacement, placementErr := svgUsePlacementWithViewportOrigin(n,
				parentViewportWidth, parentViewportHeight, budget.viewportOriginX, budget.viewportOriginY,
				s.fontSize, rootComputedFontSizeWithBudget(n, budget), s.xHeight)
			if placementErr != nil { return placementErr }
			useMatrix,composeErr:=multiplyFiniteMatrices(m,usePlacement);
			if composeErr != nil {
				return fmt.Errorf("%w: %v", ErrUnsupportedTransform, composeErr)
			}
			// A use instance is a reference to the target, not a direct rendering
			// of the referenced element. SVG 2 explicitly says conditional
			// processing does not prevent successful referencing via use. Remove
			// only the target root's tests; descendants still undergo their own
			// conditional-processing checks when rendered in this instance.
			clone := *target
			clone.attrs = make(map[string]string, len(target.attrs)+2)
			for key, value := range target.attrs { clone.attrs[key] = value }
			delete(clone.attrs, "requiredFeatures")
			delete(clone.attrs, "requiredExtensions")
			delete(clone.attrs, "systemLanguage")
			instance := &clone
			clone.useInstanceStyleRoot = target
			if target.name == "symbol" {
				// A symbol is a reusable template, not a directly painted
				// graphics element. When instantiated by use, it establishes
				// an SVG viewport whose dimensions come from the use element.
				clone.name = "svg"
				delete(clone.attrs, "x")
				delete(clone.attrs, "y")
			}
			// Referenced SVG elements and symbols both establish an instance
			// viewport. SVG 2 use width/height override that viewport; keeping
			// this outside the symbol-only promotion also covers href to svg.
			if target.name == "symbol" || target.name == "svg" {
				if width := svgUseViewportDimensionAttribute(n, "width"); width != "" && validUseViewportDimensionOverride(width, parentViewportWidth, s.fontSize, rootComputedFontSizeWithBudget(n, budget),s.xHeight) {
					clone.attrs["width"] = width
				}
				if height := svgUseViewportDimensionAttribute(n, "height"); height != "" && validUseViewportDimensionOverride(height, parentViewportHeight, s.fontSize, rootComputedFontSizeWithBudget(n, budget),s.xHeight) {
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
			if len(s.customPropertyFallback) > 0 {
				// The nested <use> node is reached through the original referenced
				// subtree: instance roots are shallow clones, while descendants keep
				// their original parent pointers. Use the enclosing source targetRoot
				// as the reachable boundary; the detached instanceRoot is not an
				// ancestor and would incorrectly hide declarations on this host.
				scope.hostBoundary = s.customPropertyFallback[0].targetRoot
			}
			useContext.customPropertyFallback = append([]cssCustomPropertyScope{scope}, s.customPropertyFallback...)
			// A referenced <use> establishes a context element for context-fill
			// and context-stroke. An explicitly specified paint on this <use>
			// starts a new context paint; when the property is absent, preserve
			// the incoming context paint instead of replacing it with the
			// ordinary inherited fill/stroke (often the initial black).
			fillValue, fillSpecified := resolveSVGPaintCascade(n, "fill", s, s.currentColor)
			strokeValue, strokeSpecified := resolveSVGPaintCascade(n, "stroke", s, s.currentColor)
			if fillSpecified {
				useContext.contextFill, useContext.contextFillRef = s.fill, s.fillRef
			}
			if strokeSpecified {
				useContext.contextStroke, useContext.contextStrokeRef = s.stroke, s.strokeRef
			}
			// Context paints use the complete referenced instance geometry as
			// their objectBoundingBox frame, not each descendant's local bounds.
			contextBounds := floatBounds{}
			if svgDocumentUsesContextPaint(n, budget) {
				var boundsErr error
				contextBounds, boundsErr = nodeGeometryBoundsWithViewport(instance, ids, make(map[string]bool), parentViewportWidth, parentViewportHeight, s.fontSize, rootComputedFontSizeWithBudget(n, budget), budget, svgBoundsOptions{parentStyle: useContext, omitUnpainted: true})
				if boundsErr != nil { return boundsErr }
			}
			var instanceViewBox floatBounds
			instanceHasViewBox := false
			if instance.name == "svg" || instance.name == "symbol" {
				vx, vy, vw, vh, present, viewErr := parseViewBox(instance.attrs["viewBox"])
				if viewErr != nil { return viewErr }
				if present && vw >= 0 && vh >= 0 {
					instanceViewBox = floatBounds{minX: vx, minY: vy, maxX: vx + vw, maxY: vy + vh, valid: true}
					instanceHasViewBox = true
				}
			}
			contextTransform, transformErr := nodeTransformWithContext(instance, ids, useStack,
				parentViewportWidth, parentViewportHeight, s.fontSize, rootComputedFontSizeWithBudget(n, budget),
				budget, useContext, instanceViewBox, instanceHasViewBox)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			contextFrameTransform, transformErr := multiplyFiniteMatrices(useMatrix, contextTransform)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			var instanceViewportTransform matrix
			instanceViewportVisible := true
			if target.name == "symbol" || target.name == "svg" {
				instanceWidth, instanceHeight := nestedSVGViewportSizeInParent(instance,
					parentViewportWidth, parentViewportHeight, s.fontSize, rootComputedFontSizeWithBudget(n, budget), s.xHeight)
				instanceViewportTransform, instanceViewportVisible, transformErr = nestedSVGViewportMatrixWithParentOrigin(instance, identity(),
					instanceWidth, instanceHeight, parentViewportWidth, parentViewportHeight,
					s.fontSize, rootComputedFontSizeWithBudget(n, budget), svgViewportOriginX(budget), svgViewportOriginY(budget), s.xHeight)
				if transformErr != nil { return transformErr }
				if instanceViewportVisible {
					contextFrameTransform, transformErr = multiplyFiniteMatrices(contextFrameTransform, instanceViewportTransform)
					if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
				}
			}
			// A context paint supplied by this <use> is anchored in the
			// <use> element's own user coordinate system. The referenced target's
			// root transform and any viewport it establishes transform the
			// consuming geometry, not the coordinate frame of the paint server.
			// Keep this separate from contextFrameTransform, which is still used
			// for the referenced instance's objectBoundingBox frame.
			contextUserTransform := useMatrix
			if s.paintUserTransformSet {
				// Pattern-tile geometry has a separate raster CTM. Advance its
				// captured paint frame by this <use>'s placement only; the target
				// root transform is applied to geometry after this context snapshot.
				usePaintBaseTransform, paintBaseErr := multiplyFiniteMatrices(s.paintUserTransform, usePlacement)
				if paintBaseErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, paintBaseErr) }
				useContext.paintUserTransform = usePaintBaseTransform
				useContext.paintUserTransformSet = true
				contextUserTransform = usePaintBaseTransform
			}
			// A Symbol (and a referenced nested SVG) establishes the user-space
			// coordinate system in which its descendants consume context paint.
			// userSpaceOnUse Pattern sampling inverts this matrix, so omitting the
			// viewport/viewBox mapping leaves the tile in the outer viewport units
			// instead of the instance's viewBox units. Keep the host <use> CTM
			// first, then map from the referenced viewport's user space.
			if (target.name == "symbol" || target.name == "svg") && instanceViewportVisible {
				contextUserTransform, transformErr = multiplyFiniteMatrices(contextUserTransform, contextTransform)
				if transformErr == nil {
					contextUserTransform, transformErr = multiplyFiniteMatrices(contextUserTransform, instanceViewportTransform)
				}
				if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			}
			if fillSpecified {
				if strings.EqualFold(strings.TrimSpace(fillValue), "context-fill") {
					// context-fill on a nested <use> forwards the incoming
					// context paint itself. Keep its original user-space frame;
					// the referenced target's root transform belongs to the
					// consuming geometry and must not rebase the paint server.
					useContext.contextFillBounds = s.contextFillBounds
					useContext.contextFillTransform = s.contextFillTransform
					useContext.contextFillUserTransform = s.contextFillUserTransform
				} else if s.fillPaintContext {
					// A context paint keeps the coordinate system of the element
					// that originally supplied it. A nested <use> transforms the
					// consuming geometry, but must not re-anchor a userSpaceOnUse
					// Gradient or Pattern to the Marker/use instance.
					useContext.contextFillBounds = s.fillPaintBounds
					useContext.contextFillTransform = s.fillPaintTransform
					useContext.contextFillUserTransform = s.fillPaintUserTransform
				} else {
					// A newly specified context paint is evaluated in this use
					// instance's user coordinate system.
					useContext.contextFillBounds = contextBounds
					useContext.contextFillTransform = contextFrameTransform
					useContext.contextFillUserTransform = contextUserTransform
				}
			}
			// When this nested <use> inherits the ordinary fill/stroke property,
			// it becomes the next context element for descendants. Preserve the
			// incoming paint server and objectBoundingBox frame, while advancing
			// only its user-space coordinate frame through this instance CTM.
			// Explicit context-fill/context-stroke forwarding below intentionally
			// retains the original context frame.
			if !fillSpecified && (s.contextFillRef != "" || s.contextFill != nil) {
				useContext.contextFillUserTransform = contextUserTransform
			}
			if !strokeSpecified && (s.contextStrokeRef != "" || s.contextStroke != nil) {
				useContext.contextStrokeUserTransform = contextUserTransform
			}
			if strokeSpecified {
				if strings.EqualFold(strings.TrimSpace(strokeValue), "context-stroke") {
					// context-stroke forwards the incoming context frame rather
					// than adopting the referenced target's root transform.
					useContext.contextStrokeBounds = s.contextStrokeBounds
					useContext.contextStrokeTransform = s.contextStrokeTransform
					useContext.contextStrokeUserTransform = s.contextStrokeUserTransform
				} else if s.strokePaintContext {
					// Keep the source context-stroke coordinate frame stable across
					// nested instances for the same reason as context-fill above.
					useContext.contextStrokeBounds = s.strokePaintBounds
					useContext.contextStrokeTransform = s.strokePaintTransform
					useContext.contextStrokeUserTransform = s.strokePaintUserTransform
				} else {
					useContext.contextStrokeBounds = contextBounds
					useContext.contextStrokeTransform = contextFrameTransform
					useContext.contextStrokeUserTransform = contextUserTransform
				}
			}
			// Gradient definitions inside a referenced subtree are part of this
			// Use instance's shadow tree. Recompute them against this host's
			// inherited style and custom-property scopes so two instances of the
			// same symbol cannot share host-dependent stop colors.
			gradientViewportWidth, gradientViewportHeight := parentViewportWidth, parentViewportHeight
			if target.name == "symbol" || target.name == "svg" {
				if _, _, viewWidth, viewHeight, present, viewErr := parseViewBox(target.attrs["viewBox"]); viewErr != nil {
					return viewErr
				} else if present && viewWidth > 0 && viewHeight > 0 {
					// userSpaceOnUse percentages inside a referenced viewport are
					// resolved in its viewBox user coordinate system.
					gradientViewportWidth, gradientViewportHeight = viewWidth, viewHeight
				}
			}
			instanceGradients := gradients
			// Do not gate shadow-tree Gradient resolution on the document-wide
			// paint-server usage cache. A Use instance can reference a subtree
			// whose template stops depend on this particular host's currentColor
			// or custom properties; reusing the document cache silently paints
			// those stops with the template's original (often initial black)
			// style. Resolve the referenced subtree in this instance context and
			// let the resolver return an empty map when it contains no gradients.
			if shadowGradients := parseGradientsWithViewportAndFallbackAndIDsAndStyle(
				target, gradientViewportWidth, gradientViewportHeight, gradientTemplateFallbackNodes(target, ids, useContext.customPropertyFallback), ids, target, useContext,
			); len(shadowGradients) > 0 {
				applyGradientSVGVersion(shadowGradients, budget.svgVersion)
				instanceGradients = make(map[string]*svgGradient, len(gradients)+len(shadowGradients))
				for gradientID, gradient := range gradients { instanceGradients[gradientID] = gradient }
				for gradientID, gradient := range shadowGradients { instanceGradients[gradientID] = gradient }
			}
			err := renderWithSVGReferenceStack(useStack, id, func() error {
				restoreInstanceViewport := budget.pushViewport(parentViewportWidth, parentViewportHeight,
					parentViewportOriginX, parentViewportOriginY)
				defer restoreInstanceViewport()
				return renderNode(dst, instance, useContext, useMatrix, instanceGradients, patterns, ids, useStack, clipStack, budget)
			}, budget)
			if err != nil { return err }
		}
	case "image":
		if !drawVisible { break }
		if err := drawSVGImageWithContext(dst, n, m, s.opacity, s.clip, budget, s.fontSize, rootComputedFontSizeWithBudget(n, budget), s.customPropertyFallback); err != nil { return err }
	case "foreignObject":
		if !isSVGElementNode(n) || n.namespaceURI != svgNamespaceURI {
			return fmt.Errorf("%w: foreignObject outside the SVG namespace", ErrUnsupportedElement)
		}
		if !drawVisible { return nil }
		viewportWidth, viewportHeight := budget.viewportWidth, budget.viewportHeight
		if viewportWidth <= 0 || viewportHeight <= 0 {
			viewportWidth, viewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		geometry, err := foreignObjectViewportGeometry(n,viewportWidth,viewportHeight,s.fontSize,rootFontSize,s.xHeight,budget.viewportOriginX,budget.viewportOriginY)
		if err != nil { return err }
		if geometry.width <= 0 || geometry.height <= 0 { return nil }
		tree, err := buildForeignLayoutTree(n)
		if err != nil { return err }
		inherited, err := foreignObjectInheritedTextMetrics(n,s)
		if err != nil { return err }
		layout, err := layoutForeignObjectWithMetricsAndBudget(tree,geometry.width,geometry.height,inherited,budget)
		if err != nil { return err }
		viewportClip, err := foreignObjectViewportDeviceClip(n,viewportWidth,viewportHeight,s.fontSize,rootFontSize,s.clip,m,dst.Bounds(),s.xHeight)
		if err != nil { return err }
		if len(viewportClip)==0 { return nil }
		offset, err := multiplyFiniteMatrices(m,matrix{a:1,d:1,e:geometry.x,f:geometry.y})
		if err != nil { return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err) }
		return paintForeignLayoutTreeClippedOpacityWithNestedSVG(dst,layout,offset,viewportClip,budget,s.opacity,
			func(target *image.RGBA, box *foreignLayoutBox, foreignTransform matrix, inheritedClip []foreignLayoutPoint, shared *temporarySurfaceBudget) error {
				if box.source == nil { return errors.New("nested SVG foreignObject source is missing") }
				restoreNamespaces := promoteXHTMLNestedSVGNamespace(box.source)
				defer restoreNamespaces()
				// The XHTML parser retains the nested SVG root's XML attributes,
				// but the integration-point handoff can reach this delegate before
				// the root's presentation-attribute cascade has been normalized.
				// Validate its authored SVG transform at the boundary as well, so
				// malformed root transforms cannot be silently treated as identity.
				if raw, present := box.source.attrs["transform"]; present && strings.TrimSpace(raw) != "" {
					if _, parseErr := parseSVGTransformOrCSS(strings.TrimSpace(raw)); parseErr != nil {
						return fmt.Errorf("%w: %v", ErrUnsupportedTransform, parseErr)
					}
				}
				// A nested SVG gets a local ID scope layered over the outer
				// document scope. Definitions in this subtree shadow outer IDs
				// only while this nested SVG is rendered; they cannot leak into
				// sibling nested SVG viewports.
				nestedIDs := make(map[string]*svgNode, len(ids)+16)
				for id, target := range ids { nestedIDs[id] = target }
				var collectNestedIDs func(*svgNode)
				collectNestedIDs = func(node *svgNode) {
					if node == nil { return }
					if id := node.attrs["id"]; id != "" { nestedIDs[id] = node }
					for _, child := range node.children { collectNestedIDs(child) }
				}
				collectNestedIDs(box.source)

				// Resource collection for the outer document intentionally stops
				// at foreignObject. Rebuild paint servers for this nested SVG's
				// local ID scope, then overlay them on the outer resources so
				// local definitions shadow outer IDs without leaking to siblings.
				localGradients := parseGradientsWithViewportAndFallbackAndIDsAndStyle(
					box.source, box.width, box.height,
					gradientTemplateFallbackNodes(box.source, nestedIDs, nil),
					nestedIDs, nil, svgStyle{},
				)
				applyGradientSVGVersion(localGradients, shared.svgVersion)
				nestedGradients := make(map[string]*svgGradient, len(gradients)+len(localGradients))
				for id, gradient := range gradients { nestedGradients[id] = gradient }
				for id, gradient := range localGradients { nestedGradients[id] = gradient }

				localPatterns, releaseLocalPatterns := buildPatterns(box.source, nestedGradients, nestedIDs, shared)
				defer releaseLocalPatterns()
				nestedPatterns := make(map[string]*svgPattern, len(patterns)+len(localPatterns))
				for id, pattern := range patterns { nestedPatterns[id] = pattern }
				for id, pattern := range localPatterns { nestedPatterns[id] = pattern }

				stage, release, allocErr := shared.allocate(target.Bounds())
				if allocErr != nil { return allocErr }
				defer release()
				nestedTransform, transformErr := multiplyFiniteMatrices(foreignTransform, matrix{a:1,d:1,e:box.x,f:box.y})
				if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
				// A delegated nested SVG is an independent reference traversal.
				// Preserve references already active in its ancestors (so a nested
				// use cannot recurse back through an enclosing use/clipPath), but
				// do not share the mutable stacks with sibling foreignObject
				// delegates. A cyclic use chain in one nested SVG must unwind only
				// its own scope and must never make a later sibling appear cyclic.
				nestedUseStack := make(map[string]bool, len(useStack))
				for id, active := range useStack {
					if active { nestedUseStack[id] = true }
				}
				nestedClipStack := make(map[string]bool, len(clipStack))
				for id, active := range clipStack {
					if active { nestedClipStack[id] = true }
				}
				if err := renderNode(stage, box.source, s, nestedTransform, nestedGradients, nestedPatterns, nestedIDs, nestedUseStack, nestedClipStack, shared); err != nil { return err }
				mask, releaseMask, maskErr := rasterizeForeignLayoutClipMask(target.Bounds(), inheritedClip, shared)
				if maskErr != nil { return maskErr }
				defer releaseMask()
				bounds := target.Bounds().Intersect(stage.Bounds()).Intersect(mask.Bounds())
				for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
					for x := bounds.Min.X; x < bounds.Max.X; x++ {
						alpha := mask.AlphaAt(x,y).A
						if alpha == 255 { continue }
						i := stage.PixOffset(x,y)
						stage.Pix[i] = uint8(uint16(stage.Pix[i])*uint16(alpha)/255)
						stage.Pix[i+1] = uint8(uint16(stage.Pix[i+1])*uint16(alpha)/255)
						stage.Pix[i+2] = uint8(uint16(stage.Pix[i+2])*uint16(alpha)/255)
						stage.Pix[i+3] = uint8(uint16(stage.Pix[i+3])*uint16(alpha)/255)
					}
				}
				compositeSurfaceOver(target, stage, 1)
				return nil
			})
	case "text":
		// Text is a permitted clipPath geometry child. This renderer does not
		// yet expose SVG text shaping/glyph outlines to the clip rasterizer, so
		// keep the unsupported glyph contribution empty rather than aborting
		// the entire document or painting the unclipped host geometry.
		return nil
	case "filter","mask","clipPath":
		return fmt.Errorf("%w: %s",ErrUnsupportedElement,n.name)
	default:
		return fmt.Errorf("%w: %s",ErrUnsupportedElement,n.name)
	}
	// Preserve the container's computed opacity in the inheritance context.
	// opacity is non-inherited by default, so styleForWithBudget resets it to
	// the initial value for children without a declaration; an explicit
	// opacity:inherit must still be able to read the parent's computed value.
	childStyle:=s
	previousViewportWidth, previousViewportHeight := budget.viewportWidth, budget.viewportHeight
	previousViewportOriginX, previousViewportOriginY := budget.viewportOriginX, budget.viewportOriginY
	if n.name == "svg" {
		budget.viewportWidth, budget.viewportHeight = viewportWidth, viewportHeight
		budget.viewportOriginX, budget.viewportOriginY = 0, 0
		if hasViewBox {
			budget.viewportWidth, budget.viewportHeight = viewBoxWidth, viewBoxHeight
			budget.viewportOriginX, budget.viewportOriginY = viewBoxX, viewBoxY
		}
		// A <use>-instantiated svg root has already had its paint servers
		// resolved against the original referenced root and this instance's
		// host style above. Its children still point at that original root, not
		// at the shallow clone, so parsing again with n as styleRoot would lose
		// the instance inheritance chain and overwrite host-specific stops.
		// Real nested SVG descendants have no useInstanceStyleRoot marker and
		// continue to establish their own viewport-scoped Gradient map.
		if n.useInstanceStyleRoot == nil {
			if nested := parseGradientsWithViewportAndFallbackAndIDsAndStyle(
				n, budget.viewportWidth, budget.viewportHeight, gradientTemplateFallbackNodes(n, ids, s.customPropertyFallback), ids, n, s,
			); len(nested) > 0 {
				applyGradientSVGVersion(nested, budget.svgVersion)
				scoped := make(map[string]*svgGradient, len(gradients)+len(nested))
				for id, gradient := range gradients { scoped[id] = gradient }
				for id, gradient := range nested { scoped[id] = gradient }
				gradients = scoped
			}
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
		childPass := childStyle
		if err := renderNodeWithBackgroundCapture(dst, child, childPass, m, gradients, patterns, ids, useStack, clipStack, budget); err != nil {
			return err
		}
		if backgroundSnapshotActive || backgroundFrame != nil && backgroundFrame.mode == enableBackgroundNew {
			// Keep the active Background canvas aligned at every completed
			// child boundary. An enable-background:new container may itself be
			// rendered inside an enclosing capture transaction; in that case
			// its children render directly and bypass the per-child publication
			// wrapper. Without this synchronization, a later sibling Filter
			// reads a stale snapshot that omits earlier siblings in this scope.
			// Accumulate containers need the same synchronization only when
			// their private descendant-filter snapshot is active.
			budget.synchronizeBackgroundSurface(dst)
		}
	}
	if backgroundSnapshotActive {
		budget.publishCurrentBackgroundSnapshot()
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

// subtreeHasBackgroundFilter reports whether a descendant
// filter reads the active backdrop. Such a container needs a private snapshot
// so its child filters can observe preceding siblings without publishing
// partial content to the enclosing backdrop if the container later fails.
// svgNodeFilterUsesBackgroundImageInput reports whether this element's own
// filter graph consumes captured backdrop pixels. It is intentionally distinct
// from subtreeHasBackgroundFilter, which scans descendants.
func svgNodeFilterUsesBackgroundImageInput(n *svgNode, ids map[string]*svgNode) bool {
	if n == nil || ids == nil {
		return false
	}
	ref := svgNodeCSSURLReference(n, strings.TrimSpace(nodeProperty(n, "filter")))
	filter := ids[ref]
	if ref == "" || filter == nil || filter.name != "filter" {
		return false
	}
	plan, err := svgFilterDependencyPlan(filter)
	if err != nil {
		return false
	}
	primary, err := svgFilterPrimaryPrimitiveIndices(filter)
	if err != nil {
		return false
	}
	usesBackgroundImage := false
	usesBackgroundAlpha := false
	for _, dependency := range plan {
		// BackgroundAlpha is a scalar input that shapes a foreground
		// contribution. Keep that fact even when the dependency belongs to an
		// earlier named-result branch: publishing the final result as a
		// backdrop replacement would discard the original translucent canvas.
		if dependency.InputName == "BackgroundAlpha" {
			usesBackgroundAlpha = true
		}
		if !primary[dependency.PrimitiveIndex] {
			continue
		}
		if dependency.InputName == "BackgroundImage" {
			usesBackgroundImage = true
		}
	}
	// BackgroundImage can participate in a filter result that is already a
	// complete backdrop replacement (for example, an opaque blend). A graph
	// that also consumes BackgroundAlpha, however, uses the backdrop alpha to
	// shape a foreground contribution. That result must still be composited
	// over the existing destination; replacing it discards the translucent
	// backdrop, especially when Mask and ClipPath stage the final layer.
	return usesBackgroundImage && !usesBackgroundAlpha
}

// replaceSurfacePixels publishes defined premultiplied filter pixels without
// source-over blending them against the same backdrop a second time.
func replaceSurfacePixels(dst, src *image.RGBA) {
	if dst == nil || src == nil {
		return
	}
	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			si, di := src.PixOffset(x, y), dst.PixOffset(x, y)
			if src.Pix[si+3] == 0 {
				continue
			}
			copy(dst.Pix[di:di+4], src.Pix[si:si+4])
		}
	}
}

func subtreeHasBackgroundFilter(n *svgNode, ids map[string]*svgNode) bool {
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
	maskStack := make(map[string]bool)
	visit = func(node *svgNode, useStack map[string]bool, checkSelf bool) bool {
		if node == nil {
			return false
		}
		if checkSelf {
			if ref := svgNodeCSSURLReference(node, strings.TrimSpace(nodeProperty(node, "filter"))); ref != "" &&
				filterUsesBackground(ids[ref]) {
				return true
			}
			// Mask content is a referenced rendering subtree, not a normal
			// descendant of the masked element. Include it when deciding whether
			// staging this element can consume and publish Background inputs.
			if ref := svgNodeCSSURLReference(node, strings.TrimSpace(nodeProperty(node, "mask"))); ref != "" &&
				!maskStack[ref] {
				if mask := ids[ref]; mask != nil && mask.name == "mask" {
					maskStack[ref] = true
					if visit(mask, useStack, true) {
						delete(maskStack, ref)
						return true
					}
					delete(maskStack, ref)
				}
			}
			if node.name == "use" {
				href, hasHref := node.attrs["href"]
				if !hasHref {
					href = node.attrs["xlink:href"]
				}
				id := svgNodeLocalFragmentReference(node, href)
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
						// A symbol is not traversed as an ordinary child because
						// definitions are inert until instantiated. Once reached
						// through <use>, however, its rendered children are part of
						// this subtree and their filters must participate in the
						// Background dependency decision.
						if target.name == "symbol" {
							for _, instantiatedChild := range target.children {
								if visit(instantiatedChild, useStack, true) {
									return true
								}
							}
						} else if visit(target, useStack, true) {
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
	// Include the root itself: a graphics element staged by ClipPath can own
	// a Background-reading filter even when it has no painted descendants.
	return visit(n, make(map[string]bool), true)
}

// renderNodeWithBackgroundCapture establishes the child-compositing boundary
// used by active enable-background:new scopes. A child is rendered offscreen
// and published to the visible destination and the nearest background owner
// only after successful completion. Region-bearing owners clip only their
// backdrop contribution; normal visible painting remains unaffected.
func renderNodeWithBackgroundCapture(dst *image.RGBA, n *svgNode, parent svgStyle, m matrix, gradients map[string]*svgGradient, patterns map[string]*svgPattern, ids map[string]*svgNode, useStack map[string]bool, clipStack map[string]bool, budget *temporarySurfaceBudget) error {
	owner := nearestBackgroundNewFrame(budget)
	// Containers under an active Background owner are always rendered into
	// a private layer below. This keeps the container's publication atomic,
	// while renderNodeContent maintains private incremental snapshots for
	// descendants that consume BackgroundImage or BackgroundAlpha.
	if owner == nil || budget.backgroundCaptureOwner == owner {
		return renderNode(dst, n, parent, m, gradients, patterns, ids, useStack, clipStack, budget)
	}
	ownerHadSurface := owner.surface != nil
	ownerGeneration := owner.generation
	rollbackNewOwnerSurface := func() {
		if ownerHadSurface || owner.surface == nil {
			return
		}
		if owner.release != nil {
			owner.release()
			owner.release = nil
		}
		owner.surface = nil
		owner.generation = ownerGeneration
	}
	if err := budget.ensureBackgroundSurface(dst.Bounds()); err != nil {
		return err
	}
	layer, release, err := budget.allocate(dst.Bounds())
	if err != nil {
		rollbackNewOwnerSurface()
		return err
	}
	defer release()
	committed := false
	defer func() {
		if !committed {
			rollbackNewOwnerSurface()
		}
	}()
	previousCaptureOwner := budget.backgroundCaptureOwner
	budget.backgroundCaptureOwner = owner
	defer func() { budget.backgroundCaptureOwner = previousCaptureOwner }()
	if err := renderNode(layer, n, parent, m, gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		return err
	}
	if svgNodeFilterUsesBackgroundImageInput(n, ids) {
		// This child's filter result already contains the invocation-entry
		// backdrop. Publish it as a replacement, not as another foreground
		// source-over contribution; otherwise the same backdrop is counted
		// twice. The private layer is transparent outside painted output, so
		// only pixels with a defined result are replaced.
		replaceSurfacePixels(dst, layer)
	} else {
		compositeSurfaceOver(dst, layer, 1)
	}
	// Publish the final committed destination rather than replaying the
	// child's pre-composite layer. This matters for isolated containers whose
	// completed output has already passed through opacity, Mask, and ClipPath
	// compositing; BackgroundAlpha for the next sibling must observe precisely
	// that result.
	budget.synchronizeBackgroundSurface(dst)
	committed = true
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

// computedPreserveAspectRatio resolves the referenced viewport's
// preserveAspectRatio value through the shared SVG/CSS property cascade.
func computedPreserveAspectRatio(n *svgNode) (string, error) {
	const initial = "xMidYMid meet"
	if n == nil {
		return initial, nil
	}
	// preserveAspectRatio is an SVG content attribute, not a CSS property.
	// Read only the exact XML attribute: declarations in style sheets or the
	// style attribute must not override it, and an invalid attribute falls
	// back to the SVG initial value rather than consulting CSS.
	value, found := n.attrs["preserveAspectRatio"]
	if !found || strings.TrimSpace(value) == "" {
		return initial, nil
	}
	value = strings.TrimSpace(value)
	if _, _, err := parsePreserveAspectRatio(value); err != nil {
		return initial, nil
	}
	return value, nil
}

func parsePreserveAspectRatio(raw string) (align, mode string, err error) {
	align, mode = "xMidYMid", "meet"
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return align, mode, nil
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


// applyGradientSVGVersion marks parsed radial gradients with the selected
// edition's focal-point rule. SVG 1.1 has no focal-circle radius attribute.
func applyGradientSVGVersion(gradients map[string]*svgGradient, version SVGVersion) {
	if version != SVGVersion11 { return }
	for _, gradient := range gradients {
		if gradient != nil && gradient.kind == "radialGradient" {
			gradient.svg11FocalPointRelocation = true
		}
	}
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
	if sharedBudget != nil {
		// Also cover nested/embedded SVG documents parsed during rendering, not
		// only the top-level document parsed by Render.
		assignSVGVersion(root, sharedBudget.svgVersion)
	}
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
	if align=="none" {scaleX,scaleY=sx,sy;tx=math.FMA(-vx,sx,0);ty=math.FMA(-vy,sy,0)} else {
		offsetX,offsetY:=0.0,0.0
		scale:=math.Min(sx,sy);if mode=="slice"{scale=math.Max(sx,sy)}
		extraX:=float64(dst.Bounds().Dx())-vw*scale;extraY:=float64(dst.Bounds().Dy())-vh*scale
		if strings.HasPrefix(align,"xMid"){offsetX=extraX/2}else if strings.HasPrefix(align,"xMax"){offsetX=extraX}
		if strings.HasSuffix(align,"YMid"){offsetY=extraY/2}else if strings.HasSuffix(align,"YMax"){offsetY=extraY}
		scaleX,scaleY=scale,scale;tx=math.FMA(-vx,scale,offsetX);ty=math.FMA(-vy,scale,offsetY)
	}
	m:=matrix{a:scaleX,d:scaleY,e:tx,f:ty}
	base:=svgStyle{fill:color.Black,currentColor:color.Black,visibility:"visible",strokeWidth:1,viewportDiagonal:normalizedSVGViewportDiagonal(vw,vh),rootFontSize:rootComputedFontSize(root),opacity:1,fillOpacity:1,strokeOpacity:1,lineCap:"butt",lineJoin:"miter",miterLimit:4}
	base=styleFor(root,base)
	rootOpacity:=base.opacity
	base.opacity=1
	localTransform, transformErr := nodeTransform(root)
	if transformErr != nil { return 0, 0, fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
	m, transformErr = multiplyFiniteMatrices(m, localTransform)
	if transformErr != nil { return 0, 0, fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
	ids:=make(map[string]*svgNode)
	var collectIDs func(*svgNode)
	collectIDs=func(n *svgNode) {
		if n == nil { return }
		if id:=n.attrs["id"];id!="" {ids[id]=n}
		// XHTML content hosted by foreignObject is a separate SVG integration
		// scope. Its nested SVG definitions must not replace document-level
		// IDs used by following siblings or by the outer SVG tree.
		if n.name == "foreignObject" && n.namespaceURI == svgNamespaceURI { return }
		for _,child:=range n.children {collectIDs(child)}
	}
	collectIDs(root)
	// Validate directly referenced ClipPath resources before painting starts.
	// Some render subpaths (notably geometry/bounds fallbacks) can decline to
	// apply a clip without entering renderNode's mask-construction branch;
	// malformed direct <use> children must not be silently converted into
	// an unclipped render by those fallbacks.

	budget := sharedBudget
	ownsBudget := budget == nil
	if ownsBudget {
		budget = &temporarySurfaceBudget{}
	}
	gradients:=parseGradientsWithViewportAndIDs(root, vw, vh, ids)
	applyGradientSVGVersion(gradients, budget.svgVersion)
	// A duplicate ID is resolved by the document's final ID map entry. Do not
	// retain an earlier Gradient when a later element shadows it with a
	// different element type; Pattern indexing applies the same identity rule.
	for id := range gradients {
		target := ids[id]
		if target == nil || (target.name != "linearGradient" && target.name != "radialGradient") {
			delete(gradients, id)
		}
	}
	if !conditionalProcessingMatches(root, budget.preferredLanguages) { return vw, vh, nil }
	previousViewportWidth, previousViewportHeight := budget.viewportWidth, budget.viewportHeight
	previousViewportOriginX, previousViewportOriginY := budget.viewportOriginX, budget.viewportOriginY
	previousBackground := budget.background
	previousPatternContexts := budget.patternContexts
	previousPatternFailureGeneration := budget.patternContextFailureGeneration
	previousPatternFailureErr := budget.patternContextFailureErr
	previousPatternFailureErrGeneration := budget.patternContextFailureErrGeneration
	if !ownsBudget {
		// A referenced SVG is a separate document: it gets its own background
		// and pattern-cache scope, but shares aggregate resource accounting.
		budget.background = nil
		budget.patternContexts = nil
		budget.patternContextFailureGeneration = 0
		budget.patternContextFailureErr = nil
		budget.patternContextFailureErrGeneration = 0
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
			budget.patternContextFailureErr = previousPatternFailureErr
			budget.patternContextFailureErrGeneration = previousPatternFailureErrGeneration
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

// svg11ClipLength is one component of the SVG 1.1 clip: rect() grammar.
// Values remain in their authored CSS unit until the active viewport and
// computed font context are available at render time.
type svg11ClipLength struct {
	value float64
	unit  string
	auto  bool
}

type svg11ClipRect struct {
	values [4]svg11ClipLength // top, right, bottom, left
}

// parseSVG11ClipValue parses the bounded SVG 1.1 clip property value grammar.
// It deliberately does not apply the clip: resolving units and intersecting
// the rectangle with the element's transformed viewport is a render-time step.
func parseSVG11ClipValue(raw string) (svg11ClipRect, bool, bool) {
	var result svg11ClipRect
	value := strings.TrimSpace(strings.ToLower(raw))
	if value == "auto" {
		return result, true, true
	}
	if !strings.HasPrefix(value, "rect(") || !strings.HasSuffix(value, ")") {
		return result, false, false
	}
	body := strings.TrimSpace(value[len("rect("):len(value)-1])
	parts := strings.Split(body, ",")
	if len(parts) != 4 {
		return result, false, false
	}
	for i, part := range parts {
		token := strings.TrimSpace(part)
		if token == "auto" {
			result.values[i].auto = true
			continue
		}
		match := cssGeometryLengthToken.FindStringSubmatch(token)
		if len(match) != 3 || match[2] == "%" {
			return svg11ClipRect{}, false, false
		}
		number, err := strconv.ParseFloat(match[1], 64)
		if err != nil || !finiteMatrixValue(number) {
			return svg11ClipRect{}, false, false
		}
		unit := match[2]
		switch unit {
		case "", "px", "cm", "mm", "in", "pt", "pc", "em", "ex":
		default:
			return svg11ClipRect{}, false, false
		}
		result.values[i] = svg11ClipLength{value: number, unit: unit}
	}
	return result, false, true
}


// svg11ClipBounds resolves the non-inherited SVG 1.1 clip property against
// the nested SVG's current user-space viewport. Unitless and absolute CSS
// lengths are expressed in that user coordinate system; em/ex use font size.
func svg11ClipBounds(raw string, n *svgNode, viewportWidth, viewportHeight, fontSize float64, xHeight ...float64) (floatBounds, bool) {
	parsed, auto, ok := parseSVG11ClipValue(raw)
	if !ok || auto { return floatBounds{}, false }
	x, y, width, height := 0.0, 0.0, viewportWidth, viewportHeight
	if n != nil {
		if vx, vy, vw, vh, present, err := parseViewBox(n.attrs["viewBox"]); err == nil && present {
			x, y, width, height = vx, vy, vw, vh
		}
	}
	if fontSize <= 0 || !finiteMatrixValue(fontSize) { fontSize = 16 }
	resolve := func(value svg11ClipLength, origin, fallback float64) float64 {
		if value.auto { return fallback }
		var length float64
		switch value.unit {
		case "", "px":
			length = value.value
		case "em":
			length = value.value * fontSize
		case "ex":
			length = value.value * svgExLengthScale(fontSize, xHeight)
		default:
			length = parseCSSAbsoluteLength(strconv.FormatFloat(value.value, 'g', -1, 64)+value.unit, math.NaN())
		}
		// CSS clip:rect() coordinates are offsets from the reference box.
		// A non-zero SVG viewBox origin therefore shifts explicit edges too.
		return origin + length
	}
	top := resolve(parsed.values[0], y, y)
	right := resolve(parsed.values[1], x, x+width)
	bottom := resolve(parsed.values[2], y, y+height)
	left := resolve(parsed.values[3], x, x)
	if !finiteMatrixValue(top) || !finiteMatrixValue(right) || !finiteMatrixValue(bottom) || !finiteMatrixValue(left) || right <= left || bottom <= top {
		return floatBounds{}, true
	}
	return floatBounds{minX:left, minY:top, maxX:right, maxY:bottom, valid:true}, true
}

// nestedSVGViewportDeviceBounds returns the conservative device-space AABB
// of a nested SVG viewport, clipped before integer conversion. The renderer
// uses it to avoid scanning the full filterRes surface for every nested level.
func nestedSVGViewportDeviceBounds(transform matrix, x, y, width, height float64, clip image.Rectangle) (image.Rectangle, bool) {
	if !transform.finite() || !finiteMatrixValue(x) || !finiteMatrixValue(y) ||
		!finiteMatrixValue(width) || !finiteMatrixValue(height) || width <= 0 || height <= 0 || clip.Empty() {
		return image.Rectangle{}, false
	}
	maxX, maxY := x+width, y+height
	if !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) {
		return image.Rectangle{}, false
	}
	minDeviceX, minDeviceY := math.Inf(1), math.Inf(1)
	maxDeviceX, maxDeviceY := math.Inf(-1), math.Inf(-1)
	for _, corner := range [][2]float64{{x, y}, {maxX, y}, {maxX, maxY}, {x, maxY}} {
		dx, dy := transform.point(corner[0], corner[1])
		if !finiteMatrixValue(dx) || !finiteMatrixValue(dy) {
			return image.Rectangle{}, false
		}
		minDeviceX, minDeviceY = math.Min(minDeviceX, dx), math.Min(minDeviceY, dy)
		maxDeviceX, maxDeviceY = math.Max(maxDeviceX, dx), math.Max(maxDeviceY, dy)
	}
	// Intersect in floating point first. This prevents overflow when a valid
	// but far-off-canvas SVG viewport is converted to integer pixel bounds.
	minDeviceX = math.Max(minDeviceX, float64(clip.Min.X))
	minDeviceY = math.Max(minDeviceY, float64(clip.Min.Y))
	maxDeviceX = math.Min(maxDeviceX, float64(clip.Max.X))
	maxDeviceY = math.Min(maxDeviceY, float64(clip.Max.Y))
	if maxDeviceX <= minDeviceX || maxDeviceY <= minDeviceY {
		return image.Rectangle{}, true
	}
	return image.Rect(
		int(math.Floor(minDeviceX)), int(math.Floor(minDeviceY)),
		int(math.Ceil(maxDeviceX)), int(math.Ceil(maxDeviceY)),
	), true
}

// compositeNestedSVGClip intersects an optional physical viewport clip with a
// clip:rect() in the nested SVG's mapped user coordinate system. Restrict its
// pixel walk to the transformed viewport AABB instead of the full target.
func compositeNestedSVGClip(dst, layer *image.RGBA, viewportTransform matrix, x, y, width, height float64, applyViewport bool, userTransform matrix, clip floatBounds, opacity float64) error {
	if opacity <= 0 || !clip.valid {
		return nil
	}
	var viewportInverse, userInverse affineInverse
	var ok bool
	if applyViewport {
		viewportInverse, ok = newAffineInverse(viewportTransform)
		if !ok {
			return nil
		}
	}
	userInverse, ok = newAffineInverse(userTransform)
	if !ok {
		return nil
	}
	bounds := dst.Bounds().Intersect(layer.Bounds())
	if applyViewport {
		viewportBounds, valid := nestedSVGViewportDeviceBounds(viewportTransform, x, y, width, height, bounds)
		if !valid {
			return nil
		}
		bounds = bounds.Intersect(viewportBounds)
	}
	// Clip boundaries are geometric edges, not a binary pixel-center test.
	// Supersample the intersection in device space so non-zero viewBox origins,
	// fractional user-space clip edges, and rotated viewports retain partial
	// coverage at their raster boundaries.
	const samplesPerAxis = 4
	const sampleCount = samplesPerAxis * samplesPerAxis
	for py := bounds.Min.Y; py < bounds.Max.Y; py++ {
		for px := bounds.Min.X; px < bounds.Max.X; px++ {
			coverage := 0
			for sy := 0; sy < samplesPerAxis; sy++ {
				for sx := 0; sx < samplesPerAxis; sx++ {
					pointX := float64(px) + (float64(sx)+0.5)/samplesPerAxis
					pointY := float64(py) + (float64(sy)+0.5)/samplesPerAxis
					if applyViewport {
						vx, vy, valid := viewportInverse.point(viewportTransform, pointX, pointY)
						if !valid || vx < x || vx >= x+width || vy < y || vy >= y+height {
							continue
						}
					}
					ux, uy, valid := userInverse.point(userTransform, pointX, pointY)
					if valid && ux >= clip.minX && ux < clip.maxX && uy >= clip.minY && uy < clip.maxY {
						coverage++
					}
				}
			}
			if coverage == 0 {
				continue
			}
			i := layer.PixOffset(px, py)
			a := layer.Pix[i+3]
			if a == 0 {
				continue
			}
			sourceAlpha := uint32(a) * uint32(coverage) / sampleCount
			if sourceAlpha == 0 {
				continue
			}
			c := color.NRGBA{
				R: uint8(min(255, uint32(layer.Pix[i])*255/uint32(a))),
				G: uint8(min(255, uint32(layer.Pix[i+1])*255/uint32(a))),
				B: uint8(min(255, uint32(layer.Pix[i+2])*255/uint32(a))),
				A: uint8(float64(sourceAlpha)*opacity + 0.5),
			}
			blend(dst, px, py, c)
		}
	}
	return nil
}

	if !isSVGElementNode(n) {
		return false
	}
	switch n.name {
	case "path", "text", "rect", "circle", "ellipse", "line", "polygon", "polyline":
		// SVG 1.1 §14.3.5 permits graphics elements as direct clipPath
		// children, but not container elements such as <g>. A group may
		// contain valid geometry, yet accepting it here silently broadens
		// the grammar and changes an invalid resource into a usable clip.
		return true
	case "use":
		return true
	default:
		return false
	}
}

func clipGeometryNode(n *svgNode) *svgNode {
	// Preserve XML identity and ancestry in the clip shadow tree. Presentation
	// attribute applicability, CSS selectors, and inherited resource context
	// depend on these fields just as they do during ordinary SVG rendering.
	clone:=&svgNode{
		name:n.name, namespaceURI:n.namespaceURI, foreignNamespace:n.foreignNamespace,
		effectiveBaseURI:n.effectiveBaseURI, documentBaseURI:n.documentBaseURI,
		text:n.text, hasText:n.hasText, preserveMixedContent:n.preserveMixedContent,
		parent:n.parent, attrs:make(map[string]string,len(n.attrs)),
		children:make([]*svgNode,0,len(n.children)),
	}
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
	for _,child:=range n.children {
		childClone:=clipGeometryNode(child)
		childClone.parent=clone
		clone.children=append(clone.children,childClone)
	}
	return clone
}

func nodeTransform(n *svgNode) (matrix,error) {
	m:=identity()
	// SVG 2 maps patternTransform and gradientTransform to the CSS transform
	// property; styleProperty also resolves stylesheet and inline declarations.
	if raw:=strings.TrimSpace(nodeProperty(n, "transform"));raw!="" { return parseSVGTransformOrCSS(raw) }
	return m,nil
}

// nodeTransformWithContext resolves SVG transform-origin/transform-box against
// precomputed local geometry. The same helper is used by raster traversal and
// viewport-aware geometry accumulation so their affine matrices stay aligned.
// Elements without either property retain the established transform path.
// svgActiveAncestorViewBox returns the nearest SVG viewport's user-space
// viewBox for resource nodes (such as clipPath) referenced outside normal
// descendant traversal. The resource itself is not a viewport, so its
// transform-box:view-box must use the referencing document's active viewBox.
func svgActiveAncestorViewBox(n *svgNode) (floatBounds, bool) {
	for ancestor := n; ancestor != nil; ancestor = ancestor.parent {
		if ancestor.name != "svg" || !isSVGElementNode(ancestor) {
			continue
		}
		vx, vy, vw, vh, present, err := parseViewBox(ancestor.attrs["viewBox"])
		if err != nil || !present || vw <= 0 || vh <= 0 {
			return floatBounds{}, false
		}
		return floatBounds{minX: vx, minY: vy, maxX: vx + vw, maxY: vy + vh, valid: true}, true
	}
	return floatBounds{}, false
}

func svgDefaultTransformOrigin(n *svgNode) string {
	// SVG 2's user-agent stylesheet places ordinary SVG elements at the
	// viewport origin. Root SVG viewports (and SVG children of foreignObject)
	// retain the CSS initial center origin.
	if n != nil && n.name == "svg" && (n.parent == nil || n.parent.name == "foreignObject") {
		return "50% 50%"
	}
	return "0 0"
}

func computedSVGTransformOrigin(n *svgNode, depth int) string {
	const initial = "50% 50%"
	if n == nil || depth > maxCSSNestingDepth {
		return initial
	}
	raw, ok := styleProperty(n, "transform-origin")
	if !ok || strings.TrimSpace(raw) == "" {
		return svgDefaultTransformOrigin(n)
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "initial", "unset":
		return initial
	case "revert", "revert-layer":
		return svgDefaultTransformOrigin(n)
	case "inherit":
		if n.parent != nil {
			return computedSVGTransformOrigin(n.parent, depth+1)
		}
		return initial
	}
	resolved, err := resolveCSSVariables(n, raw)
	if err != nil {
		// A declaration invalid at computed-value time behaves as unset.
		return initial
	}
	return strings.TrimSpace(resolved)
}

func computedSVGTransformBoxValue(n *svgNode, depth int) string {
	const initial = "view-box"
	if n == nil || depth > maxCSSNestingDepth {
		return initial
	}
	raw, ok := styleProperty(n, "transform-box")
	if !ok || strings.TrimSpace(raw) == "" {
		return initial
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "initial", "unset", "revert", "revert-layer":
		return initial
	case "inherit":
		if n.parent != nil {
			return computedSVGTransformBoxValue(n.parent, depth+1)
		}
		return initial
	}
	resolved, err := resolveCSSVariables(n, raw)
	if err != nil {
		return initial
	}
	resolved = strings.TrimSpace(resolved)
	if _, err := parseSVGTransformBox(resolved); err != nil {
		return initial
	}
	return resolved
}

// computedSVGTransformBox applies the SVG stroke-box/non-scaling-stroke
// interaction after resolving the non-inherited transform-box value. A
// non-scaling stroke has no transform-scaled stroke extent to contribute to
// its reference box, so stroke-box resolves to the fill box for that element.
func computedSVGTransformBox(n *svgNode, depth int, parentStyle svgStyle) string {
	raw := computedSVGTransformBoxValue(n, depth)
	kind, err := parseSVGTransformBox(raw)
	if err == nil && kind == svgTransformStrokeBox && styleFor(n, parentStyle).nonScalingStroke {
		return "fill-box"
	}
	return raw
}

// nodeTransformWithContext resolves SVG transform-origin/transform-box against
// precomputed local geometry. The same helper is used by raster traversal and
// viewport-aware geometry accumulation so their affine matrices stay aligned.
func nodeTransformWithContext(n *svgNode, ids map[string]*svgNode, useStack map[string]bool,
	viewportWidth, viewportHeight, fontSize, rootFontSize float64,
	budget *temporarySurfaceBudget, parentStyle svgStyle,
	viewBox floatBounds, hasViewBox bool) (matrix, error) {
	rawTransform := strings.TrimSpace(nodeProperty(n, "transform"))
	if rawTransform == "" {
		return identity(), nil
	}
	// SVG elements have a user-agent transform-origin default of 0 0 and
	// transform-box defaults to view-box. Resolve those defaults through the
	// same active viewport context as explicit CSS values; bypassing this path
	// would incorrectly rotate nested-viewBox content around the document
	// origin. Root SVG viewports retain the CSS initial center origin.
	rawOrigin := computedSVGTransformOrigin(n, 0)
	rawBox := computedSVGTransformBox(n, 0, parentStyle)
	// For descendants of an SVG viewport, transform-box:view-box refers to
	// the active viewport's user-space viewBox, not to the descendant
	// element's own bounds. Both traversals maintain this scope.
	if !hasViewBox && budget != nil && budget.viewportWidth > 0 && budget.viewportHeight > 0 {
		viewBox = floatBounds{
			minX: budget.viewportOriginX, minY: budget.viewportOriginY,
			maxX: budget.viewportOriginX + budget.viewportWidth,
			maxY: budget.viewportOriginY + budget.viewportHeight,
			valid: true,
		}
		hasViewBox = true
	}
	kind, err := parseSVGTransformBox(rawBox)
	if err != nil {
		rawBox = "view-box"
		kind = svgTransformViewBox
	}
	var context svgTransformContext
	if kind == svgTransformViewBox {
		context = svgTransformContext{
			viewportWidth: viewportWidth, viewportHeight: viewportHeight,
			fontSize: fontSize, rootFontSize: rootFontSize,
			viewBox: viewBox, hasViewBox: hasViewBox,
		}
		if budget != nil {
			context.viewportOriginX = budget.viewportOriginX
			context.viewportOriginY = budget.viewportOriginY
		}
	} else {
		context, err = nodeTransformContextForNode(n, ids, useStack,
			viewportWidth, viewportHeight, fontSize, rootFontSize, budget,
			parentStyle, viewBox, hasViewBox)
		if err != nil {
			return matrix{}, err
		}
	}
	box, err := svgTransformReferenceBox(kind, context)
	if err != nil {
		return matrix{}, err
	}
	if _, _, originErr := parseTransformOrigin(rawOrigin, box, fontSize, rootFontSize); originErr != nil {
		// Invalid-at-computed-value transform-origin falls back to the CSS
		// initial value rather than aborting the SVG document.
		rawOrigin = "50% 50%"
	}
	return resolveSVGTransform(rawTransform, rawOrigin, rawBox, context)
}

const (
	// maxEmbeddedSVGResourceBytes bounds the aggregate decoded source bytes
	// retained by one render, including recursively referenced SVG documents.
	maxEmbeddedSVGResourceBytes int64 = 16 << 20
	// maxEmbeddedSVGReferenceDepth bounds nested SVG image documents separately
	// from use/clip/mask/filter reference traversal.
	maxEmbeddedSVGReferenceDepth = 16
)

const maxFilterConvolutionOperations int64 = 128 << 20

type temporarySurfaceBudget struct {
	usedFilterConvolutionOperations int64
	fontProvider foreignFontProvider
	resolvedForeignFonts map[foreignFontCacheKey]foreignFontCacheEntry
	ownedFontFaces []FontFace
	fontFacesClosed bool
	// Embedded SVG subresources will share this render-scoped budget instead of
	// recursively creating independent Render operations.
	usedEmbeddedSVGBytes int64
	preferredLanguages []string
	svgVersion SVGVersion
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
	patternContextFailureErr error
	patternContextFailureErrGeneration uint64
	patternDepthLimitedDefinitions map[*svgNode]map[string]bool
	// contextPaintUsage caches whether a document contains context-fill or
	// context-stroke declarations. Nested <use> instances need aggregate
	// geometry bounds only when such a paint can consume them.
	contextPaintUsage map[*svgNode]bool
	contextPaintUsageChecked map[*svgNode]bool
	gradientResolutionUsage map[*svgNode]bool
	gradientResolutionUsageChecked map[*svgNode]bool
	// documentRootByNode memoizes parent-chain resolution for deeply nested
	// reference targets. Without this, each nested <use> climbs to the root
	// again, turning a linear reference chain into repeated quadratic work.
	documentRootByNode map[*svgNode]*svgNode
	rootFontSizeByDocument map[*svgNode]float64
	rootFontSizeChecked map[*svgNode]bool
}

// reserveFilterConvolutionOperations charges the render-scoped CPU work
// before entering the pixel-by-kernel loops. This is an implementation resource
// budget, not a protocol-level maximum kernel size.
func (b *temporarySurfaceBudget) reserveFilterConvolutionOperations(bounds image.Rectangle, coefficientCount int) error {
	if b == nil || coefficientCount < 1 {
		return fmt.Errorf("invalid SVG filter convolution work request")
	}
	if bounds.Max.X < bounds.Min.X || bounds.Max.Y < bounds.Min.Y {
		return fmt.Errorf("invalid SVG filter convolution bounds")
	}
	maxInt64 := int64(^uint64(0) >> 1)
	// Subtract in unsigned space: image.Rectangle.Dx/Dy can overflow int
	// when a valid half-open rectangle spans both signed extremes.
	width := uint64(bounds.Max.X) - uint64(bounds.Min.X)
	height := uint64(bounds.Max.Y) - uint64(bounds.Min.Y)
	if width > uint64(maxInt64) || height > uint64(maxInt64) {
		return ErrDocumentTooComplex
	}
	w, h := int64(width), int64(height)
	if h != 0 && w > maxInt64/h {
		return ErrDocumentTooComplex
	}
	pixels := w * h
	coefficients := int64(coefficientCount)
	if pixels > maxFilterConvolutionOperations/coefficients {
		return ErrDocumentTooComplex
	}
	work := pixels * coefficients
	if b.usedFilterConvolutionOperations < 0 ||
		b.usedFilterConvolutionOperations > maxFilterConvolutionOperations-work {
		return ErrDocumentTooComplex
	}
	b.usedFilterConvolutionOperations += work
	return nil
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

// svgNodeTreeContainsContextPaint conservatively detects context paint
// tokens in presentation attributes, inline styles, and embedded stylesheets.
// It scans the document tree rather than only the referenced subtree because
// stylesheet rules in <style> elements can target referenced descendants.
func svgNodeTreeContainsContextPaint(n *svgNode) bool {
	if n == nil { return false }
	contains := func(value string) bool {
		value = strings.ToLower(value)
		return strings.Contains(value, "context-fill") || strings.Contains(value, "context-stroke")
	}
	for _, value := range n.attrs {
		if contains(value) { return true }
	}
	if contains(n.text) { return true }
	for _, child := range n.children {
		if svgNodeTreeContainsContextPaint(child) { return true }
	}
	return false
}

// svgDocumentRoot resolves a node's owning SVG document root. Render-time
// memoization also records every traversed ancestor so successive nested
// <use> instances do not repeatedly walk the same parent chain.
func svgDocumentRoot(n *svgNode, budget *temporarySurfaceBudget) *svgNode {
	if n == nil { return nil }
	if budget == nil {
		for n.parent != nil { n = n.parent }
		return n
	}
	if root, ok := budget.documentRootByNode[n]; ok { return root }
	if budget.documentRootByNode == nil { budget.documentRootByNode = make(map[*svgNode]*svgNode) }
	chain := make([]*svgNode, 0, 8)
	current := n
	var root *svgNode
	for current != nil {
		if cached, ok := budget.documentRootByNode[current]; ok {
			root = cached
			break
		}
		chain = append(chain, current)
		if current.parent == nil {
			root = current
			break
		}
		current = current.parent
	}
	for _, node := range chain { budget.documentRootByNode[node] = root }
	return root
}

// svgDocumentUsesContextPaint memoizes the conservative document-wide scan
// for this render. When no context paint exists, per-use object-bounds work is
// unnecessary; skipping it prevents quadratic repeated subtree walks for deep
// chains of nested <use> elements.
func svgDocumentUsesContextPaint(n *svgNode, budget *temporarySurfaceBudget) bool {
	root := svgDocumentRoot(n, budget)
	if root == nil { return false }
	if budget == nil { return svgNodeTreeContainsContextPaint(root) }
	if budget.contextPaintUsageChecked == nil {
		budget.contextPaintUsageChecked = make(map[*svgNode]bool)
		budget.contextPaintUsage = make(map[*svgNode]bool)
	}
	if budget.contextPaintUsageChecked[root] { return budget.contextPaintUsage[root] }
	found := svgNodeTreeContainsContextPaint(root)
	budget.contextPaintUsage[root] = found
	budget.contextPaintUsageChecked[root] = true
	return found
}

// svgDocumentNeedsGradientResolution avoids repeatedly walking every nested
// <use> target to discover gradients when the document has no gradient paint
// servers. The scan is conservative: a gradient definition and any url()
// paint/resource token are enough to keep the full resolver enabled.
func svgDocumentNeedsGradientResolution(n *svgNode, budget *temporarySurfaceBudget) bool {
	root := svgDocumentRoot(n, budget)
	if root == nil { return false }
	if budget != nil && budget.gradientResolutionUsageChecked != nil && budget.gradientResolutionUsageChecked[root] {
		return budget.gradientResolutionUsage[root]
	}
	hasGradient, hasURL := false, false
	var scan func(*svgNode)
	scan = func(node *svgNode) {
		if node == nil || hasGradient && hasURL { return }
		if node.name == "linearGradient" || node.name == "radialGradient" { hasGradient = true }
		for _, value := range node.attrs {
			if strings.Contains(strings.ToLower(value), "url(") { hasURL = true; break }
		}
		if !hasURL && strings.Contains(strings.ToLower(node.text), "url(") { hasURL = true }
		for _, child := range node.children { scan(child) }
	}
	scan(root)
	needed := hasGradient && hasURL
	if budget != nil {
		if budget.gradientResolutionUsageChecked == nil {
			budget.gradientResolutionUsageChecked = make(map[*svgNode]bool)
			budget.gradientResolutionUsage = make(map[*svgNode]bool)
		}
		budget.gradientResolutionUsage[root] = needed
		budget.gradientResolutionUsageChecked[root] = true
	}
	return needed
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

// notePatternContextDepthFailure records a structural-limit failure as one
// atomic state transition. The error generation must identify the generation
// produced by this exact failure so paint sampling can propagate the cause.
func (b *temporarySurfaceBudget) notePatternContextDepthFailure() {
	if b == nil {
		return
	}
	b.patternContextFailureGeneration++
	b.patternContextFailureErr = ErrDocumentTooComplex
	b.patternContextFailureErrGeneration = b.patternContextFailureGeneration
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
const maxTemporarySurfacePixels = 16 << 20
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
	// Reject namespace-less synthetic foreignObject nodes before any computed
	// style, transform, use-bounds, or paint preflight can reach the geometry
	// helper. Parsed SVG foreignObject elements carry the SVG namespace URI.
	// Foreign-namespaced elements retain the normal SVG 1.1 ignore behavior.
	if n != nil && n.name == "foreignObject" && n.namespaceURI == "" && !n.foreignNamespace {
		return ErrUnsupportedElement
	}
	parentTransform := m
	// SVG resource/template elements define reusable content but do not
	// paint when encountered directly or through <use>. A referenced symbol
	// is promoted to an SVG viewport by the <use> branch before it reaches here.
	if n != nil && isSVGElementNode(n) {
		switch n.name {
		case "defs", "symbol", "clipPath", "filter", "linearGradient",
			"radialGradient", "pattern", "mask", "marker":
			return nil
		}
	}
	// SVG 1.1 §23.1: unknown foreign-namespaced elements are retained by
	// the XML parser but ignored by the SVG renderer. Return before applying
	// SVG styles, transforms, references, or traversing descendants. XHTML
	// under foreignObject is handled by its dedicated bounded layout path.
	if n.foreignNamespace || n.namespaceURI != "" && n.namespaceURI != svgNamespaceURI {
		return nil
	}
	// SVG 1.1 §5.8.1: conditional-processing tests affect direct rendering,
	// but do not make an element unavailable to a referencing element such as
	// <use>. renderWithSVGReferenceStack marks the referenced target ID while
	// its shadow-tree instance is rendered; bypass only the target's own test.
	// Descendants still undergo their own conditional-processing tests.
	referencedUseTarget := n.attrs["id"] != "" && useStack[n.attrs["id"]]
	if !referencedUseTarget && conditionalProcessingAppliesToDirectRendering(n) &&
		!conditionalProcessingMatches(n, budget.preferredLanguages) { return nil }
	if !m.finite() { return fmt.Errorf("%w: non-finite parent transform", ErrUnsupportedTransform) }
	if svgNodeDisplayNone(n, parent) { return nil }
	raw := ""
	if !n.suppressClipPath {
		raw, _ = styleProperty(n, "clip-path")
	}
	// CSS custom properties are substituted at computed-value time. An invalid
	// substitution makes this non-inherited property compute to its initial none.
	if resolved, valid := resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, raw, 0); valid {
		raw = resolved
	} else {
		raw = "none"
	}
	raw=strings.TrimSpace(raw)
	ref:=svgNodeCSSURLReference(n, raw)
	if ref != "" && clipStack[ref] {
		// A repeated edge inside clip geometry contributes no silhouette:
		// painting the child here would leak unclipped pixels through a
		// self-reference or mutual ClipPath cycle. Outside a clip geometry
		// traversal, retain the host element's ordinary paint; only the
		// unavailable clipping effect is ignored.
		if parent.clipGeometry {
			return nil
		}
		return renderNodeContent(dst, n, parent, m, gradients, patterns, ids, useStack, clipStack, budget)
	}
	// Mask rendering stages the target by recursively invoking renderNode
	// on a clone with only its mask removed. That clone deliberately retains
	// clip-path, so the mask transaction can compose both effects. Defer this
	// element's clip-path branch when a real mask is also present; otherwise
	// the early clip compositor would return before the mask branch is reached.
	maskRawForClip := strings.TrimSpace(nodeProperty(n, "mask"))
	maskRefForClip := svgNodeCSSURLReference(n, maskRawForClip)
	maskComposesClip := maskRawForClip != "" && !strings.EqualFold(maskRawForClip, "none") &&
		!strings.EqualFold(maskRawForClip, "initial") && !strings.EqualFold(maskRawForClip, "unset") &&
		maskRefForClip != "" && ids[maskRefForClip] != nil && ids[maskRefForClip].name == "mask"
	if ref!="" && !maskComposesClip {
		if activeSVGReferenceDepth(useStack, clipStack, budget)>=maxSVGReferenceDepth { return ErrDocumentTooComplex }
		clip:=ids[ref]
		if clip==nil||clip.name!="clipPath" { return renderNodeContent(dst,n,parent,m,gradients,patterns,ids,useStack,clipStack,budget) }
		// display does not apply to the clipPath resource itself: a referenced
		// clipPath remains available even when its own computed display is none.
		// Child geometry still evaluates display normally in clipStyle below.
		// Validate direct <use> references before geometry bounds are
		// computed. Invalid references make this clipPath unavailable, but
		// do not make the referencing graphics element or document invalid.
		// A display:none child contributes no geometry and is exempt.
		clipStyleForValidation := styleForWithBudget(clip, parent, budget)
		for _, child := range clip.children {
			if child.name == "use" && !svgNodeDisplayNone(child, clipStyleForValidation) &&
				!svgClipPathUseHasDirectGeometryReference(child, ids) {
				// SVG 1.1 treats an indirect use target as an invalid clipPath
				// resource. Ignore the resource and paint the host normally;
				// rejecting the entire document is unnecessarily destructive.
				return fmt.Errorf("%w: <use> in clipPath must reference a direct geometry element", ErrUnsupportedElement)
			}
		}
		// The resource passed the display check above. Its display value
		// does not propagate to the child geometry; each child is evaluated
		// in the clipPath's inherited style context below.
		// Keep the ClipPath reference active during target geometry preflight,
		// not only during rasterization. ObjectBoundingBox needs to traverse
		// the target's <use> chain before the clip transform can be composed;
		// that traversal must still see this ClipPath in the shared reference
		// budget so it cannot accept a chain that rasterization later expands
		// beyond the document-wide limit.
		leaveClipReference := enterSVGReferenceStackWithBudget(clipStack, ref, budget)
		defer leaveClipReference()
		if validationErr := validateSVGClipPathResourceReferenceDepth(clip, ids, activeSVGReferenceDepth(useStack, clipStack, budget)); validationErr != nil {
			return validationErr
		}
		// A repeated resource edge is ignored at the edge itself. The
		// current clipPath's own child silhouettes remain usable; the raster
		// phase below applies the same rule while intersecting nested clips.
		units:=clip.attrs["clipPathUnits"]
		clipBase:=m
		parentViewportWidth, parentViewportHeight := budget.viewportWidth, budget.viewportHeight
		parentViewportOriginX, parentViewportOriginY := budget.viewportOriginX, budget.viewportOriginY
		if parentViewportWidth <= 0 || parentViewportHeight <= 0 {
			parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		if units=="objectBoundingBox" {
			// A <use> instance inherits the active viewport of its host. Capture
			// the complete viewport frame before instance preflight (bounds,
			// transforms, and resource resolution), then explicitly restore that
			// frame while rendering the shadow-tree instance. This prevents
			// reference-side calculations from changing percentage resolution
			// for userSpaceOnUse paint servers inside the referenced subtree.
			parentViewportWidth, parentViewportHeight := budget.viewportWidth, budget.viewportHeight
			if parentViewportWidth <= 0 || parentViewportHeight <= 0 {
				parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
			}
			targetStyle := styleForWithBudget(n, parent, budget)
			targetXHeight, styleErr := svgComputedFontXHeight(targetStyle, budget)
			if styleErr != nil { return styleErr }
			targetStyle.xHeight = targetXHeight
			targetTransform, transformErr := nodeTransformWithContext(n, ids, useStack,
				parentViewportWidth, parentViewportHeight, targetStyle.fontSize, rootComputedFontSizeWithBudget(n, budget),
				budget, parent, floatBounds{}, false)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			clipBase, transformErr = multiplyFiniteMatrices(m, targetTransform)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			var bounds floatBounds
			// Resolve the referenced instance through the shared geometry
			// walker. In particular, nested <svg> descendants inside a
			// <symbol> contribute their own percentage-resolved x/y/width/
			// height and viewBox mapping to the target's objectBoundingBox.
			// The walker also applies the instance viewport's overflow
			// constraints, so overflow-visible descendants cannot expand
			// the reference box beyond the symbol instance.
			geometryBounds, boundsErr := nodeGeometryBoundsWithViewport(n, ids, make(map[string]bool),
				parentViewportWidth, parentViewportHeight, targetStyle.fontSize,
				rootComputedFontSizeWithBudget(n, budget), budget,
				svgBoundsOptions{parentStyle: targetStyle, skipUseHostTransform: true})
			if boundsErr != nil {
				return boundsErr
			}
			bounds = geometryBounds
			if !bounds.valid {
				return nil
			}
			if bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY {
				// A zero-area geometric reference box cannot define the
				// objectBoundingBox coordinate system. SVG treats this
				// clipping effect as unavailable; it must not suppress the
				// target's own paint (notably a stroked horizontal/vertical
				// line). Suppress only the host's clip-path and render it
				// normally; descendant clipping remains active.
				unclipped := *n
				unclipped.suppressClipPath = true
				return renderNodeContent(dst, &unclipped, parent, m,
					gradients, patterns, ids, useStack, clipStack, budget)
			}
			bbox:=matrix{a:bounds.maxX-bounds.minX,d:bounds.maxY-bounds.minY,e:bounds.minX,f:bounds.minY}
			composedClipBase, matrixErr := multiplyFiniteMatrices(clipBase, bbox)
			if matrixErr != nil {
				return fmt.Errorf("%w: %v", ErrUnsupportedTransform, matrixErr)
			}
			clipBase = composedClipBase
		} else if units=="" || units=="userSpaceOnUse" {
			// SVG 2 treats <use> x/y as a supplemental transform on the
			// referencing use element itself. The current user coordinate
			// system for userSpaceOnUse clip geometry therefore includes the
			// host transform list followed by the use x/y translation.
			targetStyle := styleForWithBudget(n, parent, budget)
			targetXHeight, styleErr := svgComputedFontXHeight(targetStyle, budget)
			if styleErr != nil { return styleErr }
			targetStyle.xHeight = targetXHeight
			targetTransform, transformErr := nodeTransformWithContext(n, ids, useStack,
				parentViewportWidth, parentViewportHeight, targetStyle.fontSize,
				rootComputedFontSizeWithBudget(n, budget), budget, parent, floatBounds{}, false)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			clipBase, transformErr = multiplyFiniteMatrices(m, targetTransform)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			// The <use> x/y geometry properties are a supplemental transform
			// on the referencing element. A userSpaceOnUse clipPath attached to
			// that element follows the same transformed coordinate system as its
			// geometry; omitting this translation leaves the clip at the
			// unshifted origin, clipping translated instances against the wrong
			// region (and allowing paint outside a translated host clip).
			usePlacement, placementErr := svgUsePlacementWithViewportOrigin(n,
				parentViewportWidth, parentViewportHeight, parentViewportOriginX, parentViewportOriginY,
				targetStyle.fontSize, rootComputedFontSizeWithBudget(n, budget), targetStyle.xHeight)
			if placementErr != nil { return placementErr }
			clipBase, transformErr = multiplyFiniteMatrices(clipBase, usePlacement)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		} else { return fmt.Errorf("unsupported clipPathUnits %q",units) }
		layer,releaseLayer,allocErr:=budget.allocate(dst.Bounds());if allocErr!=nil{return allocErr};defer releaseLayer()
		// Render the target without reapplying its own clip-path. Descendant
		// clip paths remain active, and a recursive reference still fails closed.
		clone:=*n
		// The target layer must contain the target's unclipped paint. Removing
		// only an authored attribute/style declaration is insufficient: the
		// winning clip-path may come from a stylesheet and would be re-applied
		// to this clone, intersecting the clip mask with itself (or another
		// lower-priority clip). Suppress only the clone root; descendants keep
		// their own computed clipping.
		clone.suppressClipPath = true
		clone.attrs=make(map[string]string,len(n.attrs))
		for key,value:=range n.attrs { if key!="clip-path" { clone.attrs[key]=value } }
		if style,ok:=clone.attrs["style"];ok {
			decls:=cssDeclarations(style)
			delete(decls,"clip-path")
			kept:=make([]string,0,len(decls))
			for key,value:=range decls { kept=append(kept,key+":"+value) }
			clone.attrs["style"]=strings.Join(kept,";")
		}
		// The target is rendered before its ClipPath mask is applied. If its
		// Mask/Filter subtree reads BackgroundImage or BackgroundAlpha, isolate
		// those intermediate contributions so unclipped pixels cannot escape
		// into the enclosing backdrop. The caller publishes the final clipped
		// target layer after this function returns.
		restoreClipBackground := func() {}
		targetReadsBackground := subtreeHasBackgroundFilter(&clone, ids)
		if !targetReadsBackground {
			// The target's own Mask is a referenced subtree and is not included
			// by the descendant scan rooted at the target node.
			if maskRef := svgNodeCSSURLReference(&clone, strings.TrimSpace(nodeProperty(&clone, "mask"))); maskRef != "" {
				if mask := ids[maskRef]; mask != nil && mask.name == "mask" {
					targetReadsBackground = subtreeHasBackgroundFilter(mask, ids)
				}
			}
		}
		if targetReadsBackground && nearestBackgroundNewFrame(budget) != nil {
			var snapshotErr error
			restoreClipBackground, snapshotErr = budget.pushBackgroundSnapshot(dst.Bounds())
			if snapshotErr != nil {
				return snapshotErr
			}
		}
		renderTargetErr := renderNode(layer,&clone,parent,m,gradients,patterns,ids,useStack,clipStack,budget)
		restoreClipBackground()
		if renderTargetErr != nil {
			return renderTargetErr
		}
		mask,releaseMask,allocErr:=budget.allocate(dst.Bounds());if allocErr!=nil{return allocErr};defer releaseMask()
		// Rendering the target layer may traverse referenced nested SVG
		// viewports. ClipPath geometry, however, is evaluated in the host
		// element's user-space viewport, not whichever viewport was most
		// recently active while painting the target. Restore the captured host
		// viewport explicitly before resolving/rasterizing the clip resource.
		restoreClipViewport := budget.pushViewport(parentViewportWidth, parentViewportHeight,
			parentViewportOriginX, parentViewportOriginY)
		defer restoreClipViewport()
		clipMatrix := clipBase
		clipStyle := inheritedSVGStyleForNode(clip)
		clipViewBox, clipHasViewBox := svgActiveAncestorViewBox(clip)
		clipTransform, transformErr := nodeTransformWithContext(clip, ids, useStack,
			parentViewportWidth, parentViewportHeight, clipStyle.fontSize, rootComputedFontSizeWithBudget(clip, budget),
			budget, clipStyle, clipViewBox, clipHasViewBox)
		if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		clipMatrix, transformErr = multiplyFiniteMatrices(clipMatrix, clipTransform)
		if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		// clipPath presentation properties (notably clip-rule) inherit into
		// its geometry children, just like properties on an ordinary group.
		// Carry clipping context through descendants so each geometry node's
		// own clip-rule declaration is honored without affecting normal paints.
		clipStyle.clipGeometry=true
		for _,child:=range clip.children {
			if !isSVGElementNode(child) {
				// Foreign-namespace children do not become SVG clip geometry.
				// Namespace-empty nodes are retained for internal/programmatic
				// SVG trees, consistent with the renderer's SVG-node predicate.
				continue
			}
			switch child.name {
			case "desc", "title", "metadata",
				"animate", "animateColor", "animateMotion", "animateTransform", "set", "script":
				// Descriptive children do not define clip geometry. This
				// renderer is static, so animation elements do not contribute
				// independently painted silhouettes.
				continue
			}
			if !svgClipPathChildIsGeometry(child) {
				return fmt.Errorf("%w: <%s> is not permitted as SVG 1.1 clipPath geometry", ErrUnsupportedElement, child.name)
			}
			if child.name == "use" && !svgClipPathUseHasDirectGeometryReference(child, ids) {
				return fmt.Errorf("%w: <use> in clipPath must reference a direct geometry element", ErrUnsupportedElement)
			}
			geometry := clipGeometryNode(child)
			if err := renderNode(mask, geometry, clipStyle, clipMatrix, gradients, patterns, ids, useStack, clipStack, budget); err != nil { return err }
		}
		// SVG 1.1 §14.3.5: clip-path on the clipPath resource itself
		// intersects the aggregate child silhouette. Re-render the resource
		// children through a synthetic group so the ordinary clip-path pipeline
		// computes the referenced clip in the resource's active coordinate
		// system (including objectBoundingBox against the aggregate bounds).
		finalMask := mask
		resourceClip, resourceClipFound := styleProperty(clip, "clip-path")
		if !resourceClipFound {
			resourceClip = clip.attrs["clip-path"]
		}
		resourceClip = strings.TrimSpace(resourceClip)
		if resourceClip != "" && !strings.EqualFold(resourceClip, "none") &&
			!strings.EqualFold(resourceClip, "initial") && !strings.EqualFold(resourceClip, "unset") {
			// Always traverse the resource-level edge, including a repeated
			// reference. renderNode's clipGeometry cycle guard turns that
			// edge into an empty silhouette; skipping it here would retain
			// this resource's own geometry and incorrectly paint cyclic clips.
			intersectionMask, releaseIntersectionMask, intersectionErr := budget.allocate(dst.Bounds())
			if intersectionErr != nil {
				return intersectionErr
			}
			defer releaseIntersectionMask()
			resourceGroup := &svgNode{
				name: "g", namespaceURI: svgNamespaceURI,
				attrs: map[string]string{"clip-path": resourceClip},
				children: clip.children,
			}
			if err := renderNode(intersectionMask, resourceGroup, clipStyle, clipMatrix,
				gradients, patterns, ids, useStack, clipStack, budget); err != nil {
				return err
			}
			finalMask = intersectionMask
		}
		compositeMasked(dst, layer, finalMask)
		return nil
	}
	if maskRaw:=nodeProperty(n,"mask"); maskRaw!="" && !strings.EqualFold(maskRaw,"none") && !strings.EqualFold(maskRaw,"initial") && !strings.EqualFold(maskRaw,"unset") {
		ref:=svgNodeCSSURLReference(n, maskRaw)
		var maskNode *svgNode
		if ref=="" {
			// A syntactically valid URL that resolves outside this SVG document
			// is an unavailable external Mask resource, not a malformed local
			// fragment. External resource loading is not implemented; ignore
			// that Mask and render the referencing element normally.
			_, rest, validURL := parseCSSURLFunction(maskRaw)
			if !validURL || strings.TrimSpace(rest) != "" {
				return fmt.Errorf("%w: mask reference", ErrUnsupportedElement)
			}
		} else {
			maskNode = ids[ref]
		}
		// Resolve mask URLs through the final document ID map. An existing
		// target of the wrong element type is not a Mask resource and must be
		// reported as an unsupported element rather than silently ignored.
		// The final ID map remains authoritative for duplicate identifiers.
		if maskNode != nil && maskNode.name != "mask" {
			return fmt.Errorf("%w: mask reference %q targets <%s>", ErrUnsupportedElement, ref, maskNode.name)
		}
		if maskNode != nil && maskNode.name == "mask" {
		if budget.maskStack==nil { budget.maskStack=make(map[string]bool) }; if budget.maskStack[ref] { return nil }; if activeSVGReferenceDepth(useStack, clipStack, budget)>=maxSVGReferenceDepth { return ErrDocumentTooComplex }
		// Keep the mask reference active from the start of resource processing,
		// including bounds and transform resolution, through nested rendering.
		// This makes cycle detection and the shared depth budget cover one scope.
		leaveMaskReference := enterSVGReferenceStackWithBudget(budget.maskStack, ref, budget)
		defer leaveMaskReference()
		parentViewportWidth, parentViewportHeight := budget.viewportWidth, budget.viewportHeight
		if parentViewportWidth <= 0 || parentViewportHeight <= 0 {
			parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		targetStyle := styleForWithBudget(n, parent, budget)
		maskUnits:=maskNode.attrs["maskUnits"]
		// A userSpaceOnUse Mask does not depend on the target's object
		// bounding box. A marker-only host can have zero-area geometry of its
		// own (for example, a line with stroke="none") while its Marker
		// instances still paint visible output. Do not reject that output
		// before rendering the complete host paint.
		bbox := matrix{a: 1, d: 1}
		if maskUnits == "" || maskUnits == "objectBoundingBox" {
			bounds, boundsErr := nodeGeometryBoundsWithViewport(n, ids, make(map[string]bool),
				parentViewportWidth, parentViewportHeight, targetStyle.fontSize, rootComputedFontSizeWithBudget(n, budget), budget,
				svgBoundsOptions{parentStyle: targetStyle, ignoreNestedViewportClip: true})
			if boundsErr != nil { return boundsErr }
			if !bounds.valid || bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY { return nil }
			bbox = matrix{a: bounds.maxX-bounds.minX, d: bounds.maxY-bounds.minY, e: bounds.minX, f: bounds.minY}
		}
		targetTransform, err := nodeTransformWithContext(n, ids, useStack,
			parentViewportWidth, parentViewportHeight, targetStyle.fontSize, rootComputedFontSizeWithBudget(n, budget),
			budget, parent, floatBounds{}, false)
		if err != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, err) }
		// User-space Mask coordinates on a nested <svg> are expressed in
		// that viewport's active user coordinate system. targetTransform only
		// resolves the element's transform property; it does not include the
		// nested viewport x/y and viewBox mapping established by
		// renderNodeContent. Compose that mapping once for userSpaceOnUse.
		targetUserMatrix, matrixErr := multiplyFiniteMatrices(m, targetTransform)
		if matrixErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, matrixErr) }
		if n.name == "svg" {
			physicalWidth, physicalHeight := nestedSVGViewportSizeInParent(n, parentViewportWidth, parentViewportHeight,
				targetStyle.fontSize, rootComputedFontSizeWithBudget(n, budget), targetStyle.xHeight)
			targetUserMatrix, _, matrixErr = nestedSVGViewportMatrixWithParentOrigin(n, targetUserMatrix,
				physicalWidth, physicalHeight, parentViewportWidth, parentViewportHeight,
				targetStyle.fontSize, rootComputedFontSizeWithBudget(n, budget),
				svgViewportOriginX(budget), svgViewportOriginY(budget), targetStyle.xHeight)
			if matrixErr != nil { return matrixErr }
		}
		regionMatrix:=m; x,y,w,h:=-0.1,-0.1,1.2,1.2
		if maskUnits=="" || maskUnits=="objectBoundingBox" {
			regionMatrix,err=multiplyFiniteMatrices(m,targetTransform);if err==nil{regionMatrix,err=multiplyFiniteMatrices(regionMatrix,bbox)};if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
		} else if maskUnits!="userSpaceOnUse" { return fmt.Errorf("unsupported maskUnits %q",maskUnits) } else {
			regionMatrix=targetUserMatrix
			usePlacement, placementErr := svgUseSupplementalTransform(n, parentViewportWidth, parentViewportHeight,
				targetStyle.fontSize, rootComputedFontSizeWithBudget(n, budget), targetStyle.xHeight)
			if placementErr != nil { return placementErr }
			regionMatrix,err=multiplyFiniteMatrices(regionMatrix,usePlacement);if err!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)}
			// The default region is expressed in the active user-space
			// viewport, not in the painted target's object bounds. Percentage
			// coordinates resolve to viewport extents in user units; the
			// viewBox transform itself handles min-x/min-y separately.
			x,y,w,h=-0.1*budget.viewportWidth,-0.1*budget.viewportHeight,1.2*budget.viewportWidth,1.2*budget.viewportHeight
		}
		coord:=func(key string, fallback float64) float64 {
			raw:=strings.TrimSpace(maskNode.attrs[key]); if raw=="" {return fallback}
			if strings.HasSuffix(raw,"%") {
				fraction:=number(strings.TrimSpace(strings.TrimSuffix(raw,"%")),math.NaN())/100
				if !finiteMatrixValue(fraction) {return fallback}
				if maskUnits=="userSpaceOnUse" {
					if key=="x" || key=="width" {return fraction*budget.viewportWidth}
					return fraction*budget.viewportHeight
				}
				return fraction
			}
			if maskUnits=="userSpaceOnUse" {
				return nestedSVGLengthWithFont(raw, fallback, 0, targetStyle.fontSize,
					rootComputedFontSizeWithBudget(n, budget), targetStyle.xHeight)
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
		rasterBounds:=dst.Bounds(); minX=math.Max(minX,float64(rasterBounds.Min.X));minY=math.Max(minY,float64(rasterBounds.Min.Y));maxX=math.Min(maxX,float64(rasterBounds.Max.X));maxY=math.Min(maxY,float64(rasterBounds.Max.Y));if maxX<=minX||maxY<=minY{return nil}
		region:=image.Rect(int(math.Floor(minX)),int(math.Floor(minY)),int(math.Ceil(maxX)),int(math.Ceil(maxY))); if region.Empty(){return nil}
		// Keep ordinary Mask intermediates bounded to the active region. A
		// Filter must see its complete SourceGraphic before the final Mask-region
		// clip: source pixels just outside the Mask can be shifted or blurred
		// into it. In that case retain the destination bounds for correctness.
		surfaceBounds := region
		if svgSubtreeHasFilter(n) || svgSubtreeHasFilter(maskNode) ||
			svgTreeHasClippedNestedViewport(n) || svgTreeHasClippedNestedViewport(maskNode) {
			// A nested viewport performs transformed, supersampled clipping in
			// device space. Preserve the full coordinate frame until that clip
			// is complete; the Mask region remains the final compositing limit.
			surfaceBounds = dst.Bounds()
		}
		layer,releaseLayer,e:=budget.allocate(surfaceBounds); if e!=nil{return e}; defer releaseLayer(); maskLayer,releaseMask,e:=budget.allocate(surfaceBounds); if e!=nil{return e}; defer releaseMask()
		clone:=*n; clone.attrs=make(map[string]string,len(n.attrs)); for key,value:=range n.attrs {if key!="mask"{clone.attrs[key]=value}}
		if style,ok:=clone.attrs["style"];ok {decls:=cssDeclarations(style);delete(decls,"mask");kept:=make([]string,0,len(decls));for key,value:=range decls {kept=append(kept,key+":"+value)};clone.attrs["style"]=strings.Join(kept,";")}
		if e := renderNode(layer, &clone, parent, m, gradients, patterns, ids, useStack, clipStack, budget); e != nil { return e }
		contentMatrix,composeErr:=multiplyFiniteMatrices(m,targetTransform);if composeErr!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}
		contentUnits:=maskNode.attrs["maskContentUnits"]; if contentUnits=="objectBoundingBox" {contentMatrix,composeErr=multiplyFiniteMatrices(contentMatrix,bbox);if composeErr!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}} else if contentUnits=="" || contentUnits=="userSpaceOnUse" {
			contentMatrix=targetUserMatrix
			usePlacement, placementErr := svgUseSupplementalTransform(n, parentViewportWidth, parentViewportHeight,
				targetStyle.fontSize, rootComputedFontSizeWithBudget(n, budget), targetStyle.xHeight)
			if placementErr != nil { return placementErr }
			contentMatrix,composeErr=multiplyFiniteMatrices(contentMatrix,usePlacement);if composeErr!=nil{return fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}
		} else {return fmt.Errorf("unsupported maskContentUnits %q",contentUnits)}
		maskStyle:=inheritedSVGStyleForNode(maskNode)
		maskTransform, transformErr := nodeTransformWithContext(maskNode, ids, useStack,
			parentViewportWidth, parentViewportHeight, maskStyle.fontSize, rootComputedFontSizeWithBudget(maskNode, budget),
			budget, maskStyle, floatBounds{}, false)
		if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		contentMatrix, transformErr = multiplyFiniteMatrices(contentMatrix, maskTransform)
		if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		// A Mask is a consumer of the current backdrop, not a new visible
		// contribution to its caller. If Mask content contains filters that read
		// BackgroundImage/BackgroundAlpha, render those children against a private
		// snapshot so their nested accumulation cannot modify the caller's
		// Background pair. The snapshot is intentionally discarded on restore:
		// only the resulting mask alpha is consumed by the masked element.
		if subtreeHasBackgroundFilter(maskNode, ids) &&
			nearestBackgroundNewFrame(budget) != nil {
			restoreMaskBackground, snapshotErr := budget.pushBackgroundSnapshot(surfaceBounds)
			if snapshotErr != nil {
				return snapshotErr
			}
			defer restoreMaskBackground()
		}
		for _,child:=range maskNode.children {if e:=renderNode(maskLayer,child,maskStyle,contentMatrix,gradients,patterns,ids,useStack,clipStack,budget);e!=nil{return e}}
		maskType:=maskStyle.maskType; if maskType!="alpha" && maskType!="luminance"{return fmt.Errorf("unsupported mask-type %q",maskType)}
		// Only pixels intersecting the transformed mask region can contribute to
		// the final composite. Restrict coverage work to this clipped rectangle;
		// mask content outside it is intentionally ignored rather than cleared.
		for yy:=region.Min.Y;yy<region.Max.Y;yy++ {for xx:=region.Min.X;xx<region.Max.X;xx++ {i:=maskLayer.PixOffset(xx,yy);if maskLayer.Pix[i+3]==0 {continue};coverage:=0.0;const samples=4;for sy:=0;sy<samples;sy++{for sx:=0;sx<samples;sx++{u,v,ok:=regionInverse.point(regionMatrix,float64(xx)+(float64(sx)+0.5)/samples,float64(yy)+(float64(sy)+0.5)/samples);// Use a stable half-open edge convention. Matrix inversion can put a
					// sample that lies mathematically on an edge a few ulps to either
					// side; normalize only that numerical noise so equivalent nested
					// viewBox and flattened transforms classify the same sample.
					const edgeEpsilon = 1e-10
					if ok && u >= -edgeEpsilon && u < 1-edgeEpsilon &&
						v >= -edgeEpsilon && v < 1-edgeEpsilon { coverage++ }}};coverage/=samples*samples;if coverage==0{maskLayer.Pix[i+3]=0;continue};a:=float64(maskLayer.Pix[i+3])/255*coverage;if maskType=="luminance" && a>0 {r:=float64(maskLayer.Pix[i])*255/float64(maskLayer.Pix[i+3])/255;g:=float64(maskLayer.Pix[i+1])*255/float64(maskLayer.Pix[i+3])/255;b:=float64(maskLayer.Pix[i+2])*255/float64(maskLayer.Pix[i+3])/255;linear:=func(v float64) float64 {if v<=0.04045{return v/12.92};return math.Pow((v+0.055)/1.055,2.4)}; a*=0.2126*linear(r)+0.7152*linear(g)+0.0722*linear(b)};maskLayer.Pix[i+3]=uint8(math.Max(0,math.Min(255,a*255+0.5)))}}
		for yy:=region.Min.Y;yy<region.Max.Y;yy++ {for xx:=region.Min.X;xx<region.Max.X;xx++ {i:=layer.PixOffset(xx,yy);mi:=maskLayer.PixOffset(xx,yy);a:=uint32(maskLayer.Pix[mi+3]);layer.Pix[i]=uint8(uint32(layer.Pix[i])*a/255);layer.Pix[i+1]=uint8(uint32(layer.Pix[i+1])*a/255);layer.Pix[i+2]=uint8(uint32(layer.Pix[i+2])*a/255);layer.Pix[i+3]=uint8(uint32(layer.Pix[i+3])*a/255);srcA:=layer.Pix[i+3];if srcA==0{continue};src:=color.NRGBA{R:uint8(min(255,uint32(layer.Pix[i])*255/uint32(srcA))),G:uint8(min(255,uint32(layer.Pix[i+1])*255/uint32(srcA))),B:uint8(min(255,uint32(layer.Pix[i+2])*255/uint32(srcA))),A:srcA};blend(dst,xx,yy,src)}}
		return nil
		}
	}
	if filterRaw:=strings.TrimSpace(nodeProperty(n,"filter")); filterRaw!="" && !strings.EqualFold(filterRaw,"none") && !strings.EqualFold(filterRaw,"initial") && !strings.EqualFold(filterRaw,"unset") {
		ref:=svgNodeCSSURLReference(n, filterRaw)
		if ref=="" { return fmt.Errorf("%w: filter reference",ErrUnsupportedElement) }
		// A URL fragment resolves through the final document ID map. A
		// missing target leaves the filter unavailable, but an existing target
		// of the wrong element type is an invalid Filter IRI and must not be
		// silently treated as though the filter property were absent.
		if target := ids[ref]; target != nil {
			if target.name != "filter" {
				return fmt.Errorf("%w: filter reference %q targets <%s>", ErrUnsupportedElement, ref, target.name)
			}
			return applySVGFilter(dst,n,parent,m,gradients,patterns,ids,useStack,clipStack,budget,ref,parentTransform)
		}
	}
	if n.name=="g" || n.name=="svg" || n.name=="use" || n.name=="a" || n.name=="switch" {
		groupStyle:=styleForWithBudget(n,parent,budget)
		selectedXHeight,xHeightErr:=svgComputedFontXHeight(groupStyle,budget)
		if xHeightErr!=nil{return xHeightErr}
		groupStyle.xHeight=selectedXHeight
		opacity:=groupStyle.opacity
		if opacity<0 {opacity=0};if opacity>1 {opacity=1}
		parentViewportWidth, parentViewportHeight := budget.viewportWidth, budget.viewportHeight
		if parentViewportWidth <= 0 || parentViewportHeight <= 0 {
			parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		// Width/height describe the nested viewport in the containing
		// coordinate system. viewBox describes its user coordinate system and
		// must not replace the viewport dimensions when width/height are omitted.
		viewportWidth, viewportHeight := nestedSVGViewportSizeInParent(n, parentViewportWidth, parentViewportHeight, groupStyle.fontSize, rootComputedFontSizeWithBudget(n, budget), groupStyle.xHeight)
		// Every nested <svg> establishes a viewport, including the default
		// 100%-by-100% viewport when width/height and viewBox are omitted.
		// The viewport clips descendants only when the computed overflow
		// requires clipping. Legacy clip:auto contributes no clip region and
		// must not override overflow:visible.
		clipViewport := n.name == "svg" && !n.deferNestedSVGViewportClip &&
			viewportWidth > 0 && viewportHeight > 0 &&
			nestedSVGViewportClipsOverflow(n)
		// Always apply the nested viewport compositor when overflow requires
		// clipping. A geometry-bounds proof that children fit inside the
		// viewport is not sufficient to elide this stage: rasterized edge
		// coverage can differ from the compositor's coverage, and ancestor
		// ClipPath/Mask/Filter effects observe that difference. Keeping one
		// clipping path makes contained and overflowing equivalents identical.
		clipRect, hasClipRect := svg11ClipBounds(groupStyle.clip, n, viewportWidth, viewportHeight, groupStyle.fontSize, groupStyle.xHeight)
		// CSS clip:auto means that the legacy clip property contributes no
		// clipping region. The nested SVG viewport is clipped independently
		// by its computed overflow value; do not let clip:auto override
		// overflow:visible.
		clipSurface := n.name == "svg" && viewportWidth > 0 && viewportHeight > 0 && (clipViewport || hasClipRect)
		if opacity<1 || clipSurface {
			layer,releaseLayer,allocErr:=budget.allocate(dst.Bounds());if allocErr!=nil{return allocErr};defer releaseLayer()
			childParent:=parent;childParent.opacity=opacity

			if err:=renderNodeContent(layer,n,childParent,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
			if clipSurface {
				// Keep the physical viewport clip in the containing coordinate
				// system, but resolve legacy clip:rect() in this SVG's user space.
				var transformViewBox floatBounds
				hasTransformViewBox := false
				if n.name == "svg" {
					viewBoxX, viewBoxY, viewBoxWidth, viewBoxHeight, hasTransformViewBox, viewBoxErr := parseViewBox(n.attrs["viewBox"])
					if viewBoxErr != nil { return viewBoxErr }
					if hasTransformViewBox {
						transformViewBox = floatBounds{minX: viewBoxX, minY: viewBoxY,
							maxX: viewBoxX + viewBoxWidth, maxY: viewBoxY + viewBoxHeight, valid: true}
					}
				}
				localTransform, transformErr := nodeTransformWithContext(n, ids, useStack,
					parentViewportWidth, parentViewportHeight, groupStyle.fontSize, rootComputedFontSizeWithBudget(n, budget),
					budget, childParent, transformViewBox, hasTransformViewBox)
				if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
				// The viewport clip lives in the same local user coordinate
				// system as its descendants. In particular, transform-box:view-box
				// resolves CSS transform-origin against the viewBox, so clipping
				// the physical x/y/width/height rectangle with only the CSS
				// transform omits the viewBox mapping and produces a different
				// affine path from renderNodeContent.
				localViewportTransform, _, mapErr := nestedSVGViewportMatrixWithParentOrigin(n, identity(),
					viewportWidth, viewportHeight, parentViewportWidth, parentViewportHeight,
					groupStyle.fontSize, rootComputedFontSizeWithBudget(n, budget),
					svgViewportOriginX(budget), svgViewportOriginY(budget), groupStyle.xHeight)
				if mapErr != nil { return mapErr }
				viewportClipTransform, transformErr := multiplyFiniteMatrices(m, localViewportTransform)
				if transformErr == nil {
					viewportClipTransform, transformErr = multiplyFiniteMatrices(viewportClipTransform, localTransform)
				}
				if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
				// Express the physical viewport rectangle in the local user
				// coordinate system by inverting the viewport/viewBox mapping.
				// This matters for preserveAspectRatio meet (letterboxing) and
				// slice (cropping): the clip is not always the viewBox bounds.
				viewportX, viewportY := nestedSVGViewportOriginWithParentOrigin(n,
					parentViewportWidth, parentViewportHeight, groupStyle.fontSize,
					rootComputedFontSizeWithBudget(n, budget), svgViewportOriginX(budget),
					svgViewportOriginY(budget), groupStyle.xHeight)
			localInverse, invertible := newAffineInverse(localViewportTransform)
			if !invertible { return nil }
			clipMinX, clipMinY := math.Inf(1), math.Inf(1)
			clipMaxX, clipMaxY := math.Inf(-1), math.Inf(-1)
			for _, corner := range [][2]float64{
				{viewportX, viewportY}, {viewportX + viewportWidth, viewportY},
				{viewportX + viewportWidth, viewportY + viewportHeight}, {viewportX, viewportY + viewportHeight},
			} {
				ux, uy, valid := localInverse.point(localViewportTransform, corner[0], corner[1])
				if !valid { return nil }
				clipMinX, clipMinY = math.Min(clipMinX, ux), math.Min(clipMinY, uy)
				clipMaxX, clipMaxY = math.Max(clipMaxX, ux), math.Max(clipMaxY, uy)
			}
			clipX, clipY := clipMinX, clipMinY
			clipWidth, clipHeight := clipMaxX-clipMinX, clipMaxY-clipMinY
				if hasClipRect {
					if err := compositeNestedSVGClip(dst, layer, viewportClipTransform,
						clipX, clipY, clipWidth, clipHeight, clipViewport,
						viewportClipTransform, clipRect, opacity); err != nil { return err }
				} else if err := compositeNestedSVGViewport(dst, layer, viewportClipTransform,
					clipX, clipY, clipWidth, clipHeight, opacity); err != nil { return err }
			} else { compositeOpacity(dst,layer,opacity) }
			return nil
		}
	}
	return renderNodeContent(dst,n,parent,m,gradients,patterns,ids,useStack,clipStack,budget)
}

// compositeNestedSVGViewport clips a nested SVG surface to a rectangular
// region in the coordinate system mapped by transform before compositing it
// onto the destination. For nested SVG elements this is the child user space
// after the viewport/viewBox mapping.
func compositeNestedSVGViewport(dst, layer *image.RGBA, transform matrix, x, y, width, height, opacity float64) error {
	if width <= 0 || height <= 0 || opacity <= 0 { return nil }
	inverse, ok := newAffineInverse(transform)
	if !ok { return nil }
	// Surfaces normally share bounds, but keep compositing safe for callers
	// that provide offset or partially overlapping image rectangles. Restrict
	// the scan to the transformed viewport AABB; the per-sample inverse test
	// below remains authoritative for rotated and fractional boundaries.
	bounds := dst.Bounds().Intersect(layer.Bounds())
	viewportBounds, valid := nestedSVGViewportDeviceBounds(transform, x, y, width, height, bounds)
	if !valid { return nil }
	bounds = bounds.Intersect(viewportBounds)
	if bounds.Empty() { return nil }
	insideViewport := func(deviceX, deviceY float64) bool {
		ux, uy, valid := inverse.point(transform, deviceX, deviceY)
		return valid && ux >= x && ux < x+width && uy >= y && uy < y+height
	}
	// Supersample the physical viewport boundary so fractional x/y/width/
	// height and transformed edges contribute partial pixel coverage instead
	// of a binary pixel-center decision.
	const samplesPerAxis = 4
	const sampleCount = samplesPerAxis * samplesPerAxis
	for py:=bounds.Min.Y; py<bounds.Max.Y; py++ {
		for px:=bounds.Min.X; px<bounds.Max.X; px++ {
			i := layer.PixOffset(px, py)
			a := layer.Pix[i+3]
			// Most pixels in a full-frame intermediate are transparent. Avoid
			// sixteen inverse-transform samples for pixels that cannot contribute.
			if a == 0 {
				continue
			}
			// Most painted pixels are wholly inside a nested viewport. Since
			// an affine transform maps the viewport to a convex parallelogram,
			// all four device-pixel corners inside the viewport prove complete
			// pixel coverage. Avoid the sixteen-point boundary supersample for
			// those interior pixels; retain the full grid for edge intersections.
			covered := 0
			if insideViewport(float64(px), float64(py)) &&
				insideViewport(float64(px+1), float64(py)) &&
				insideViewport(float64(px), float64(py+1)) &&
				insideViewport(float64(px+1), float64(py+1)) {
				covered = sampleCount
			} else {
				for sy := 0; sy < samplesPerAxis; sy++ {
					for sx := 0; sx < samplesPerAxis; sx++ {
						deviceX := float64(px) + (float64(sx)+0.5)/samplesPerAxis
						deviceY := float64(py) + (float64(sy)+0.5)/samplesPerAxis
						if insideViewport(deviceX, deviceY) {
							covered++
						}
					}
				}
			}
			if covered == 0 { continue }
			coverage := float64(covered) / float64(sampleCount)
			c:=color.NRGBA{R:uint8(min(255,uint32(layer.Pix[i])*255/uint32(a))),G:uint8(min(255,uint32(layer.Pix[i+1])*255/uint32(a))),B:uint8(min(255,uint32(layer.Pix[i+2])*255/uint32(a))),A:uint8(float64(a)*opacity*coverage+0.5)}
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

// svgSubtreeHasClippedNestedViewport reports whether rendering the subtree
// can invoke a nested SVG viewport compositor. Mask source surfaces must keep
// the complete device coordinate frame for that compositor; cropping the
// intermediate to the Mask region before the nested viewport transaction can
// change edge coverage when child paint extends beyond a non-zero viewBox.
func svgTreeHasClippedNestedViewport(n *svgNode) bool {
	if n == nil {
		return false
	}
	if n.name == "svg" && n.parent != nil && nestedSVGViewportClipsOverflow(n) {
		return true
	}
	for _, child := range n.children {
		if svgTreeHasClippedNestedViewport(child) {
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

type svgCSSMathDimension uint8

const (
	svgCSSMathNumber svgCSSMathDimension = iota
	svgCSSMathLengthDimension
	svgCSSMathPercentage
	svgCSSMathLengthPercentage
)

type svgCSSMathValue struct {
	// value stores a unitless number or the absolute-length component.
	// percentage stores the unresolved percentage component so mixed
	// <length-percentage> calculations retain their type until a basis exists.
	value float64
	percentage float64
	dimension svgCSSMathDimension
}

func svgCSSMathAddDimension(a, b svgCSSMathDimension) (svgCSSMathDimension, bool) {
	if a == svgCSSMathNumber || b == svgCSSMathNumber {
		return svgCSSMathNumber, a == svgCSSMathNumber && b == svgCSSMathNumber
	}
	if a == b { return a, true }
	return svgCSSMathLengthPercentage, true
}

func svgCSSMathCompatible(a, b svgCSSMathDimension) bool {
	if a == svgCSSMathNumber || b == svgCSSMathNumber { return a == b }
	return true
}

func (v svgCSSMathValue) resolved(reference float64) float64 {
	return v.value + v.percentage*reference/100
}

func isSVGMathWhitespace(ch byte) bool {
	return ch == ' ' || ch == '\t' || ch == '\n' || ch == '\r' || ch == '\f'
}

// CSS comments are removed before tokenization. Math expressions contain
// no strings, so removing comments before token parsing is unambiguous.
func stripSVGMathComments(raw string) (string, bool) {
	var out strings.Builder
	for i := 0; i < len(raw); {
		if i+1 < len(raw) && raw[i] == '/' && raw[i+1] == '*' {
			end := strings.Index(raw[i+2:], "*/")
			if end < 0 { return "", false }
			// CSS comments are removed before tokenization; they do not
			// themselves create whitespace between adjacent tokens.
			i += end + 4
			continue
		}
		out.WriteByte(raw[i])
		i++
	}
	return out.String(), true
}

type svgCSSMathParser struct {
	raw string
	pos int
	reference, fontSize, rootFontSize, xHeight float64
}

func (p *svgCSSMathParser) spaces() {
	for p.pos < len(p.raw) && (p.raw[p.pos] == ' ' || p.raw[p.pos] == '\t' || p.raw[p.pos] == '\n' || p.raw[p.pos] == '\r' || p.raw[p.pos] == '\f') { p.pos++ }
}

func (p *svgCSSMathParser) consume(ch byte) bool {
	p.spaces()
	if p.pos < len(p.raw) && p.raw[p.pos] == ch { p.pos++; return true }
	return false
}

func (p *svgCSSMathParser) expression() (svgCSSMathValue, bool) {
	left, ok := p.term()
	if !ok { return svgCSSMathValue{}, false }
	for {
		p.spaces()
		if p.pos >= len(p.raw) || (p.raw[p.pos] != '+' && p.raw[p.pos] != '-') { return left, true }
		// CSS calc-style sums require whitespace on both sides of binary
		// plus/minus. Without it the token stream is not a valid sum.
		if p.pos == 0 || !isSVGMathWhitespace(p.raw[p.pos-1]) || p.pos+1 >= len(p.raw) || !isSVGMathWhitespace(p.raw[p.pos+1]) {
			return svgCSSMathValue{}, false
		}
		op := p.raw[p.pos]; p.pos++
		p.spaces()
		right, valid := p.term()
		if !valid { return svgCSSMathValue{}, false }
		dimension, compatible := svgCSSMathAddDimension(left.dimension, right.dimension)
		if !compatible {
			// A unitless zero remains a <number> in calc(); it is not
			// implicitly promoted to a length or percentage.
			return svgCSSMathValue{}, false
		}
		left.dimension = dimension
		if op == '+' {
			left.value += right.value
			left.percentage += right.percentage
		} else {
			left.value -= right.value
			left.percentage -= right.percentage
		}
		if !finiteMatrixValue(left.value) || !finiteMatrixValue(left.percentage) { return svgCSSMathValue{}, false }
	}
}

func (p *svgCSSMathParser) term() (svgCSSMathValue, bool) {
	left, ok := p.unary()
	if !ok { return svgCSSMathValue{}, false }
	for {
		p.spaces()
		if p.pos >= len(p.raw) || (p.raw[p.pos] != '*' && p.raw[p.pos] != '/') { return left, true }
		op := p.raw[p.pos]; p.pos++
		right, valid := p.unary()
		if !valid { return svgCSSMathValue{}, false }
		if op == '*' {
			if left.dimension != svgCSSMathNumber && right.dimension != svgCSSMathNumber { return svgCSSMathValue{}, false }
			if left.dimension != svgCSSMathNumber {
				left.value *= right.value
				left.percentage *= right.value
			} else if right.dimension != svgCSSMathNumber {
				number := left.value
				left = svgCSSMathValue{value: right.value * number, percentage: right.percentage * number, dimension: right.dimension}
			} else {
				left.value *= right.value
			}
		} else {
			if right.dimension != svgCSSMathNumber || right.value == 0 { return svgCSSMathValue{}, false }
			left.value /= right.value
			left.percentage /= right.value
		}
		if !finiteMatrixValue(left.value) { return svgCSSMathValue{}, false }
	}
}

func (p *svgCSSMathParser) unary() (svgCSSMathValue, bool) {
	p.spaces()
	if p.pos < len(p.raw) && (p.raw[p.pos] == '+' || p.raw[p.pos] == '-') {
		// A unary sign is part of the numeric token; whitespace after it
		// would tokenize a delimiter and a separate value.
		if p.pos+1 >= len(p.raw) || isSVGMathWhitespace(p.raw[p.pos+1]) { return svgCSSMathValue{}, false }
		sign := p.raw[p.pos]; p.pos++
		v, ok := p.unary()
		if ok && sign == '-' { v.value = -v.value; v.percentage = -v.percentage }
		return v, ok
	}
	return p.primary()
}

func (p *svgCSSMathParser) primary() (svgCSSMathValue, bool) {
	p.spaces()
	if p.consume('(') {
		v, ok := p.expression()
		if !ok || !p.consume(')') { return svgCSSMathValue{}, false }
		return v, true
	}
	start := p.pos
	for p.pos < len(p.raw) && ((p.raw[p.pos] >= 'a' && p.raw[p.pos] <= 'z') || p.raw[p.pos] == '-') { p.pos++ }
	if p.pos > start {
		name := p.raw[start:p.pos]
		// CSS function tokens require the opening parenthesis to be
		// adjacent to the function name (comments count as whitespace).
		if p.pos >= len(p.raw) || p.raw[p.pos] != '(' { return svgCSSMathValue{}, false }
		p.pos++
		if name == "calc" {
			v, ok := p.expression()
			if !ok || !p.consume(')') { return svgCSSMathValue{}, false }
			return v, true
		}
		if name != "min" && name != "max" && name != "clamp" { return svgCSSMathValue{}, false }
		if name == "clamp" {
			readBound := func() (svgCSSMathValue, bool, bool) {
				p.spaces()
				if strings.HasPrefix(p.raw[p.pos:], "none") {
					end := p.pos + len("none")
					if end == len(p.raw) || isSVGMathWhitespace(p.raw[end]) || p.raw[end] == ',' || p.raw[end] == ')' {
						p.pos = end
						return svgCSSMathValue{}, false, true
					}
				}
				v, ok := p.expression()
				return v, true, ok
			}
			lower, hasLower, ok := readBound()
			if !ok || !p.consume(',') { return svgCSSMathValue{}, false }
			middle, ok := p.expression()
			if !ok || !p.consume(',') { return svgCSSMathValue{}, false }
			upper, hasUpper, ok := readBound()
			if !ok || !p.consume(')') { return svgCSSMathValue{}, false }
			if hasLower && !svgCSSMathCompatible(lower.dimension, middle.dimension) ||
				hasUpper && !svgCSSMathCompatible(upper.dimension, middle.dimension) {
				return svgCSSMathValue{}, false
			}
			// clamp(MIN, VAL, MAX) = max(MIN, min(VAL, MAX));
			// either endpoint may be the Level 4 keyword none.
			result := middle
			if hasUpper && result.resolved(p.reference) > upper.resolved(p.reference) { result = upper }
			if hasLower && result.resolved(p.reference) < lower.resolved(p.reference) { result = lower }
			return result, true
		}
		args := make([]svgCSSMathValue, 0, 3)
		for {
			v, ok := p.expression()
			if !ok { return svgCSSMathValue{}, false }
			args = append(args, v)
			p.spaces()
			if p.consume(')') { break }
			if !p.consume(',') { return svgCSSMathValue{}, false }
		}
		for _, v := range args[1:] { if !svgCSSMathCompatible(v.dimension, args[0].dimension) { return svgCSSMathValue{}, false } }
		result := args[0]
		for _, v := range args[1:] {
			if name == "min" && v.resolved(p.reference) < result.resolved(p.reference) ||
				name == "max" && v.resolved(p.reference) > result.resolved(p.reference) { result = v }
		}
		return result, true
	}
	p.pos = start
	numStart := p.pos
	if p.pos < len(p.raw) && (p.raw[p.pos] == '.' || p.raw[p.pos] >= '0' && p.raw[p.pos] <= '9') {
		for p.pos < len(p.raw) && (p.raw[p.pos] >= '0' && p.raw[p.pos] <= '9' || p.raw[p.pos] == '.') { p.pos++ }
		if p.pos < len(p.raw) && (p.raw[p.pos] == 'e' || p.raw[p.pos] == 'E') {
			p.pos++
			if p.pos < len(p.raw) && (p.raw[p.pos] == '+' || p.raw[p.pos] == '-') { p.pos++ }
			for p.pos < len(p.raw) && p.raw[p.pos] >= '0' && p.raw[p.pos] <= '9' { p.pos++ }
		}
	}
	if p.pos == numStart { return svgCSSMathValue{}, false }
	n, err := strconv.ParseFloat(p.raw[numStart:p.pos], 64)
	if err != nil || !finiteMatrixValue(n) { return svgCSSMathValue{}, false }
	unitStart := p.pos
	for p.pos < len(p.raw) && ((p.raw[p.pos] >= 'a' && p.raw[p.pos] <= 'z') || p.raw[p.pos] == '%') { p.pos++ }
	unit := p.raw[unitStart:p.pos]
	if unit == "" { return svgCSSMathValue{value:n, dimension:svgCSSMathNumber}, true }
	var scale float64
	switch unit {
	case "%":
		return svgCSSMathValue{percentage: n, dimension:svgCSSMathPercentage}, true
	case "px": scale = 1
	case "in": scale = 96
	case "cm": scale = 96 / 2.54
	case "mm": scale = 96 / 25.4
	case "q": scale = 96 / 101.6
	case "pt": scale = 96 / 72
	case "pc": scale = 16
	case "em": scale = p.fontSize
	case "rem": scale = p.rootFontSize
	case "ex": scale = p.fontSize * 0.5
		if p.xHeight > 0 && finiteMatrixValue(p.xHeight) && p.xHeight <= p.fontSize { scale = p.xHeight }
	default: return svgCSSMathValue{}, false
	}
	value := n * scale
	if !finiteMatrixValue(value) { return svgCSSMathValue{}, false }
	return svgCSSMathValue{value:value, dimension:svgCSSMathLengthDimension}, true
}

// svgCSSMathLengthPercentagePart returns the percentage-derived contribution
// from the selected CSS math branch. The parser retains the selected branch's
// absolute and percentage terms, so this remains exact even at min()/max()/clamp()
// transition points where numerical differentiation is ambiguous.
// parseSVGCSSMathValue parses a CSS length-percentage math expression once
// and returns its typed components for both resolution and pathLength splitting.
func parseSVGCSSMathValue(raw string, reference, fontSize, rootFontSize float64, xHeight ...float64) (svgCSSMathValue, bool) {
 raw = strings.ToLower(strings.TrimSpace(raw))
 var commentsOK bool
 raw, commentsOK = stripSVGMathComments(raw)
 if !commentsOK { return svgCSSMathValue{}, false }
 raw = strings.TrimSpace(raw)
 if !strings.HasPrefix(raw, "calc(") && !strings.HasPrefix(raw, "min(") && !strings.HasPrefix(raw, "max(") && !strings.HasPrefix(raw, "clamp(") { return svgCSSMathValue{}, false }
 usedXHeight := 0.0
 if len(xHeight)>0 && validateForeignFontXHeight(xHeight[0],fontSize)==nil { usedXHeight=xHeight[0] }
 p:=svgCSSMathParser{raw:raw,reference:reference,fontSize:fontSize,rootFontSize:rootFontSize,xHeight:usedXHeight}
 v,ok:=p.expression(); p.spaces()
 if !ok || p.pos!=len(p.raw) || v.dimension==svgCSSMathNumber || !finiteMatrixValue(v.value) || !finiteMatrixValue(v.percentage) { return svgCSSMathValue{},false }
 return v,true
}

// parseSVGCSSMathValue parses a CSS length-percentage math expression once
// and returns its typed components for both resolution and pathLength splitting.

func svgCSSMathLengthPercentagePart(raw string, reference, fontSize, rootFontSize float64, xHeight ...float64) (float64, bool) {
 v,ok:=parseSVGCSSMathValue(raw,reference,fontSize,rootFontSize,xHeight...)
 if !ok { return 0,false }
 part:=v.percentage*reference/100
 return part,finiteMatrixValue(part)
}

func svgCSSMathLength(raw string, reference, fontSize, rootFontSize float64, xHeight ...float64) (float64, bool) {
 v,ok:=parseSVGCSSMathValue(raw,reference,fontSize,rootFontSize,xHeight...)
 if !ok { return 0,false }
 resolved:=v.resolved(reference)
 if !finiteMatrixValue(resolved) { return 0,false }
 return resolved,true
}

// svgExLengthScale uses a selected-font x-height when supplied. If it is
// unavailable or invalid, CSS's 0.5em fallback is retained.
func svgExLengthScale(fontSize float64, xHeight []float64) float64 {
	if len(xHeight) > 0 && validateForeignFontXHeight(xHeight[0], fontSize) == nil {
		return xHeight[0]
	}
	return fontSize * 0.5
}

func nestedSVGLengthWithFont(raw string, fallback, reference, fontSize, rootFontSize float64, xHeight ...float64) float64 {
	raw = strings.TrimSpace(strings.ToLower(raw))
	if strings.HasSuffix(raw, "%") {
		value := number(strings.TrimSpace(strings.TrimSuffix(raw, "%")), math.NaN())
		if !finiteMatrixValue(value) { return fallback }
		return reference * value / 100
	}
	for _, unit := range []struct{ suffix string; scale float64 }{
		// CSS absolute lengths are defined relative to the 96dpi CSS pixel.
		{"rem", rootFontSize}, {"em", fontSize}, {"ex", svgExLengthScale(fontSize, xHeight)},
		{"in", 96}, {"cm", 96 / 2.54}, {"mm", 96 / 25.4},
		{"q", 96 / 101.6}, {"pt", 96.0 / 72.0}, {"pc", 16}, {"px", 1},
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

func svgViewportLength(raw string, fallback, reference, fontSize, rootFontSize float64, xHeight ...float64) float64 {
	trimmed := strings.TrimSpace(raw)
	lower := strings.ToLower(trimmed)
	if strings.HasPrefix(lower, "calc(") || strings.HasPrefix(lower, "min(") ||
		strings.HasPrefix(lower, "max(") || strings.HasPrefix(lower, "clamp(") {
		value, valid := svgCSSMathLength(trimmed, reference, fontSize, rootFontSize, xHeight...)
		if !valid { return fallback }
		return value
	}
	value := nestedSVGLengthWithFont(trimmed, fallback, reference, fontSize, rootFontSize, xHeight...)
	if !finiteMatrixValue(value) { return fallback }
	return value
}

// svgViewportCoordinate resolves a coordinate length-percentage from the
// active viewBox origin. Size properties continue to use svgViewportLength.
func svgViewportCoordinate(raw string, fallback, reference, _ float64, fontSize, rootFontSize float64, xHeight ...float64) float64 {
	// A percentage coordinate resolves to a length in the active user
	// coordinate system. A non-zero viewBox minX/minY changes the mapping
	// from user space to the viewport; it is not an additional offset to add
	// to x/y (or cx/cy) geometry values. Adding the viewBox origin here
	// double-counts that translation and displaces percentage-positioned
	// content, notably <use> instances inside transformed nested SVG viewports.
	return svgViewportLength(raw, fallback, reference, fontSize, rootFontSize, xHeight...)
}

func svgViewportOriginX(budget *temporarySurfaceBudget) float64 {
	if budget == nil { return 0 }
	return budget.viewportOriginX
}
func svgViewportOriginY(budget *temporarySurfaceBudget) float64 {
	if budget == nil { return 0 }
	return budget.viewportOriginY
}


// svgConstrainGeometrySize applies CSS min/max sizing constraints to the used
// width or height of SVG elements that accept the corresponding geometry
// property. Percentages resolve against the containing SVG viewport axis.
func svgGeometrySizeConstraintValues(n *svgNode, axis string, viewportSize, fontSize, rootFontSize float64, xHeight ...float64) (minimum, maximum float64, hasMinimum, hasMaximum bool) {
	if n == nil || !finiteMatrixValue(viewportSize) {
		return 0, math.Inf(1), false, false
	}
	geometryProperty := "width"
	minProperty, maxProperty := "min-width", "max-width"
	if axis == "height" {
		geometryProperty = "height"
		minProperty, maxProperty = "min-height", "max-height"
	}
	if !svgGeometryCSSPropertyApplies(n, geometryProperty) {
		return 0, math.Inf(1), false, false
	}
	var resolveConstraint func(*svgNode, string) (float64, bool)
	resolveConstraint = func(node *svgNode, property string) (float64, bool) {
		if node == nil { return 0, false }
		raw, ok := styleProperty(node, property)
		if !ok { return 0, false }
		raw = strings.TrimSpace(raw)
		if strings.EqualFold(raw, "inherit") {
			return resolveConstraint(node.parent, property)
		}
		if raw == "" || strings.EqualFold(raw, "none") || strings.EqualFold(raw, "auto") ||
			strings.EqualFold(raw, "initial") || strings.EqualFold(raw, "unset") ||
			strings.EqualFold(raw, "revert") || strings.EqualFold(raw, "revert-layer") {
			return 0, false
		}
		resolved, err := resolveCSSVariables(node, raw)
		if err != nil { return 0, false }
		resolved = strings.TrimSpace(resolved)
		lower := strings.ToLower(resolved)
		var value float64
		if strings.HasPrefix(lower, "calc(") || strings.HasPrefix(lower, "min(") ||
			strings.HasPrefix(lower, "max(") || strings.HasPrefix(lower, "clamp(") {
			var valid bool
			value, valid = svgCSSMathLength(resolved, viewportSize, fontSize, rootFontSize,xHeight...)
			if !valid { return 0, false }
		} else {
			value = nestedSVGLengthWithFont(resolved, math.NaN(), viewportSize, fontSize, rootFontSize,xHeight...)
		}
		if !finiteMatrixValue(value) || value < 0 { return 0, false }
		return value, true
	}
	minimum, hasMinimum = resolveConstraint(n, minProperty)
	maximum, hasMaximum = resolveConstraint(n, maxProperty)
	if !hasMinimum { minimum = 0 }
	if !hasMaximum { maximum = math.Inf(1) }
	// CSS 2.1's replaced-element constraint table requires max >= min.
	if maximum < minimum { maximum = minimum }
	return minimum, maximum, hasMinimum, hasMaximum
}

func svgConstrainGeometrySize(n *svgNode, axis string, used, viewportSize, fontSize, rootFontSize float64, xHeight ...float64) float64 {
	if n == nil || !finiteMatrixValue(used) { return used }
	// CSS min-width/min-height constraints must not turn an invalid negative
	// SVG geometry dimension into a valid zero-sized shape. Preserve the
	// negative used value so the geometry renderer can reject it.
	if used < 0 { return used }
	minimum, maximum, _, _ := svgGeometrySizeConstraintValues(n, axis, viewportSize, fontSize, rootFontSize,xHeight...)
	if used > maximum { used = maximum }
	if used < minimum { used = minimum }
	return used
}

// svgImageConstrainConcreteSize applies the CSS replaced-element min/max
// constraint table when both image dimensions are auto. The table transfers
// constraints through the intrinsic aspect ratio; one explicitly specified
// dimension keeps the independent-axis behavior defined by CSS 2.1.
func svgImageConstrainConcreteSize(n *svgNode, rawWidth, rawHeight string, width, height, viewportWidth, viewportHeight, fontSize, rootFontSize float64, hasIntrinsicRatio bool, xHeight ...float64) (float64, float64) {
	widthAuto := svgImageDimensionIsAuto(rawWidth) || svgDimensionIsNegative(rawWidth, viewportWidth, fontSize, rootFontSize,xHeight...)
	heightAuto := svgImageDimensionIsAuto(rawHeight) || svgDimensionIsNegative(rawHeight, viewportHeight, fontSize, rootFontSize,xHeight...)
	if !widthAuto || !heightAuto || width <= 0 || height <= 0 || !finiteMatrixValue(width) || !finiteMatrixValue(height) {
		return svgConstrainGeometrySize(n, "width", width, viewportWidth, fontSize, rootFontSize,xHeight...),
			svgConstrainGeometrySize(n, "height", height, viewportHeight, fontSize, rootFontSize,xHeight...)
	}
	minW, maxW, _, _ := svgGeometrySizeConstraintValues(n, "width", viewportWidth, fontSize, rootFontSize,xHeight...)
	minH, maxH, _, _ := svgGeometrySizeConstraintValues(n, "height", viewportHeight, fontSize, rootFontSize,xHeight...)
	if !hasIntrinsicRatio {
		// Without an intrinsic ratio, the two axes are constrained independently.
		// The ratio of a fallback/default object size is not an intrinsic ratio
		// and must not transfer a min/max constraint to the other axis.
		if width > maxW { width = maxW }
		if width < minW { width = minW }
		if height > maxH { height = maxH }
		if height < minH { height = minH }
		return width, height
	}
	ratio := width / height
	tooWide, tooNarrow := width > maxW, width < minW
	tooTall, tooShort := height > maxH, height < minH
	switch {
	case !tooWide && !tooNarrow && !tooTall && !tooShort:
		// Intrinsic size already satisfies all constraints.
	case tooWide && !tooTall && !tooShort:
		width, height = maxW, math.Max(minH, maxW/ratio)
	case tooNarrow && !tooTall && !tooShort:
		width, height = minW, math.Min(maxH, minW/ratio)
	case tooTall && !tooWide && !tooNarrow:
		width, height = math.Max(minW, maxH*ratio), maxH
	case tooShort && !tooWide && !tooNarrow:
		width, height = math.Min(maxW, minH*ratio), minH
	case tooWide && tooTall:
		if maxW/width <= maxH/height {
			width, height = maxW, math.Max(minH, maxW/ratio)
		} else {
			width, height = math.Max(minW, maxH*ratio), maxH
		}
	case tooNarrow && tooShort:
		if minW/width <= minH/height {
			width, height = math.Min(maxW, minH*ratio), minH
		} else {
			width, height = minW, math.Min(maxH, minW/ratio)
		}
	case tooNarrow && tooTall:
		width, height = minW, maxH
	case tooWide && tooShort:
		width, height = maxW, minH
	}
	return width, height
}

func svgImageDimensionIsAuto(raw string) bool {
	raw = strings.TrimSpace(raw)
	return raw == "" || strings.EqualFold(raw, "auto")
}

func svgDimensionIsNegative(raw string, reference, fontSize, rootFontSize float64, xHeight ...float64) bool {
	if svgImageDimensionIsAuto(raw) { return false }
	// Geometry dimensions accept the SVG/CSS length math functions. Resolve
	// those expressions before checking negativity; parsing only simple
	// numbers and units would incorrectly let a negative calc() bypass the
	// property's auto fallback.
	value := svgViewportLength(raw, math.NaN(), reference, fontSize, rootFontSize,xHeight...)
	return finiteMatrixValue(value) && value < 0
}

// svgGeometryCSSPropertyApplies enforces the SVG 2 geometry-property
// host matrix for CSS declarations. It is intentionally separate from XML
// presentation-attribute mapping: some viewport attributes remain meaningful
// on elements that do not accept the corresponding CSS property.
// svgComputedStyleForNode reconstructs the inherited style chain for
// geometry-only consumers that do not run through the paint traversal.
// Keep this aligned with the style context used by rendering so font-relative
// geometry lengths have identical used values in bounds and painting.
func svgComputedStyleForNode(n *svgNode) svgStyle {
	if n == nil {
		return svgStyle{fontSize: 16}
	}
	parent := svgStyle{fontSize: 16}
	if n.parent != nil {
		parent = svgComputedStyleForNode(n.parent)
	}
	return styleFor(n, parent)
}

// svgElementHasSVGViewportAncestor reports whether an SVG element is nested
// inside another SVG viewport. CSS width/height sizing properties apply to
// the outermost <svg> element, but nested <svg> elements retain XML-only
// viewport dimensions (SVG 2 §7.8).
func svgElementHasSVGViewportAncestor(n *svgNode) bool {
	for ancestor := n.parent; ancestor != nil; ancestor = ancestor.parent {
		if isSVGElementNode(ancestor) && (ancestor.name == "svg" || ancestor.name == "symbol") {
			return true
		}
	}
	return false
}

func svgGeometryCSSPropertyApplies(n *svgNode, key string) bool {
	// CSS geometry declarations participate in the modern CSS cascade even
	// when the source document retains an SVG 1.1 version marker. The marker
	// remains relevant to legacy XML attribute value handling, not CSS rules.
	if !isSVGElementNode(n) {
		return false
	}
	switch key {
	case "cx", "cy":
		return n.name == "circle" || n.name == "ellipse"
	case "r":
		return n.name == "circle"
	case "rx", "ry":
		return n.name == "rect" || n.name == "ellipse"
	case "x1", "y1", "x2", "y2":
		return n.name == "line"
	case "x", "y":
		// SVG 2 Geometry Properties §7.6–7.7: use/symbol retain XML
		// positioning attributes, but do not accept x/y as CSS properties.
		switch n.name {
		case "svg", "rect", "image", "foreignObject":
			return true
		}
	case "width", "height":
		switch n.name {
		case "rect", "image", "foreignObject":
			return true
		case "svg":
			// A symbol promoted to an SVG instance viewport keeps the symbol's
			// XML width/height attributes; CSS sizing declarations on the source
			// symbol do not become applicable merely because it is instantiated.
			if n.useInstanceStyleRoot != nil && n.useInstanceStyleRoot.name == "symbol" {
				return false
			}
			// SVG 2 §7.8 restricts CSS width/height sizing properties to the
			// outermost <svg>. Nested <svg> elements still accept the XML
			// attributes, but same-named CSS declarations are ignored.
			return !svgElementHasSVGViewportAncestor(n)
		}
	}
	return false
}

// svgGeometryProperty resolves SVG geometry properties through the CSS
// cascade and substitutes custom properties at computed-value time, so
// measurement and painting use the same winning, computed declaration.
func svgGeometryProperty(n *svgNode, key string, inherited ...[]cssCustomPropertyScope) string {
	var fallbacks []cssCustomPropertyScope
	if len(inherited) > 0 {
		fallbacks = inherited[0]
	}
	if n == nil { return "" }
	geometryProperty := false
	switch key {
	case "cx", "cy", "r", "rx", "ry", "x", "y", "x1", "y1", "x2", "y2", "width", "height":
		geometryProperty = true
	}
	var value string
	var ok bool
	if geometryProperty && !svgGeometryCSSPropertyApplies(n, key) {
		// CSS geometry-property applicability is narrower than the SVG XML
		// presentation-attribute map. In particular, <use> and <symbol> retain
		// XML width/height attributes but do not accept those names as CSS
		// properties; <use> x/y likewise remain XML-only geometry.
		if !svgGeometryPresentationAttributeApplies(n, key) {
			return ""
		}
		value, ok = n.attrs[key]
		if ok && n.svgVersion == SVGVersion11 && (key == "rx" || key == "ry") && strings.EqualFold(strings.TrimSpace(value), "auto") {
			return ""
		}
		if ok && !validSVGGeometryLengthValue(key, value, true) {
			return ""
		}
	} else {
		value, ok = styleProperty(n, key)
	}
	if !ok { return "" }
	value = strings.TrimSpace(value)
	// Geometry properties are non-inherited by default, but the CSS-wide
	// keywords still have their ordinary computed-value meanings.
	switch strings.ToLower(value) {
	case "inherit":
		return svgGeometryProperty(n.parent, key, fallbacks)
	case "initial", "unset", "revert", "revert-layer":
		// The SVG geometry property's initial value is represented by an
		// absent geometry value in this renderer (zero/auto is selected by
		// the property-specific length consumer).
		return ""
	}
	resolved, valid := resolveCSSCustomPropertiesWithFallbacks(n, fallbacks, value, 0)
	if !valid {
		// Invalid-at-computed-value geometry declarations use the property's
		// initial value rather than falling back to a lower-priority attribute.
		return ""
	}
	resolved = strings.TrimSpace(resolved)
	if !validSVGGeometryComputedLengthValue(key, resolved) {
		return ""
	}
	return resolved
}


 // svgLineEndpoints is the single used-value resolver for line geometry.
 // Painting, analytical bounds, and marker placement must share these exact
 // coordinates so CSS variables, font metrics, and viewport percentages cannot
 // drift between consumers.
 func svgLineEndpoints(n *svgNode, viewportWidth, viewportHeight, fontSize, rootFontSize float64, xHeight ...float64) []pathPoint {
	return svgLineEndpointsWithOrigin(n, viewportWidth, viewportHeight, fontSize, rootFontSize, 0, 0, xHeight...)
}

func svgLineEndpointsWithOrigin(n *svgNode, viewportWidth, viewportHeight, fontSize, rootFontSize, originX, originY float64, xHeight ...float64) []pathPoint {
	return []pathPoint{
		{svgViewportCoordinate(svgGeometryProperty(n, "x1"), 0, viewportWidth, originX, fontSize, rootFontSize,xHeight...), svgViewportCoordinate(svgGeometryProperty(n, "y1"), 0, viewportHeight, originY, fontSize, rootFontSize,xHeight...)},
		{svgViewportCoordinate(svgGeometryProperty(n, "x2"), 0, viewportWidth, originX, fontSize, rootFontSize,xHeight...), svgViewportCoordinate(svgGeometryProperty(n, "y2"), 0, viewportHeight, originY, fontSize, rootFontSize,xHeight...)},
	}
}

// svgRectCornerRadii resolves SVG 2 rx/ry geometry properties. Percentages
// use the corresponding viewport axis; auto copies the other resolved radius.
// The used radii are clamped so rounded corners cannot overlap.
func svgCornerRadii(rawRX, rawRY string, viewportWidth, viewportHeight, width, height, fontSize, rootFontSize float64, clampToBox bool, xHeight ...float64) (float64, float64) {
	resolve := func(raw string, reference float64) (float64, bool) {
		raw = strings.TrimSpace(raw)
		if raw == "" || strings.EqualFold(raw, "auto") { return 0, false }
		lower := strings.ToLower(raw)
		var value float64
		if strings.HasPrefix(lower, "calc(") || strings.HasPrefix(lower, "min(") ||
			strings.HasPrefix(lower, "max(") || strings.HasPrefix(lower, "clamp(") {
			resolved, valid := svgCSSMathLength(raw, reference, fontSize, rootFontSize,xHeight...)
			if !valid || resolved < 0 { return 0, false }
			value = resolved
		} else {
			value = nestedSVGLengthWithFont(raw, math.NaN(), reference, fontSize, rootFontSize,xHeight...)
		}
		if !finiteMatrixValue(value) || value < 0 { return 0, false }
		return value, true
	}
	rx, hasRX := resolve(rawRX, viewportWidth)
	ry, hasRY := resolve(rawRY, viewportHeight)
	// SVG 2: when one radius is auto, it copies the other used radius. The
	// copied radius is taken from the other axis' resolved value before the
	// per-axis box clamp below.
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
	// Copy the unclamped counterpart after clamping so an auto radius is not
	// silently shrunk to the other axis' box limit when its own box is larger.
	if !hasRX && hasRY { rx = ry }
	if !hasRY && hasRX { ry = rx }
	return rx, ry
}

func svgRectCornerRadii(rawRX, rawRY string, viewportWidth, viewportHeight, width, height, fontSize, rootFontSize float64, xHeight ...float64) (float64, float64) {
	return svgCornerRadii(rawRX, rawRY, viewportWidth, viewportHeight, width, height, fontSize, rootFontSize, true,xHeight...)
}

func svgEllipseRadii(rawRX, rawRY string, viewportWidth, viewportHeight, fontSize, rootFontSize float64, xHeight ...float64) (float64, float64) {
	return svgCornerRadii(rawRX, rawRY, viewportWidth, viewportHeight, 0, 0, fontSize, rootFontSize, false,xHeight...)
}

func svgEllipseRadiiForVersion(rawRX, rawRY string, viewportWidth, viewportHeight, fontSize, rootFontSize float64, version SVGVersion, xHeight ...float64) (float64, float64) {
	if version != SVGVersion11 {
		return svgEllipseRadii(rawRX, rawRY, viewportWidth, viewportHeight, fontSize, rootFontSize, xHeight...)
	}
	// SVG 1.1 gives omitted/invalid ellipse radii their zero initial value;
	// SVG 2 changes the initial value to auto, which copies the other radius.
	rx, _ := svgCornerRadii(rawRX, "", viewportWidth, viewportHeight, 0, 0, fontSize, rootFontSize, false, xHeight...)
	_, ry := svgCornerRadii("", rawRY, viewportWidth, viewportHeight, 0, 0, fontSize, rootFontSize, false, xHeight...)
	return rx, ry
}

// svgCircleRadius resolves the SVG 2 r geometry property. A negative or
// invalid radius has the initial used value zero and disables the circle.
func svgCircleRadius(raw string, viewportWidth, viewportHeight, fontSize, rootFontSize float64, xHeight ...float64) float64 {
	reference := svgViewportNormalizedDiagonal(viewportWidth, viewportHeight)
	resolved := strings.TrimSpace(raw)
	lower := strings.ToLower(resolved)
	var value float64
	if strings.HasPrefix(lower, "calc(") || strings.HasPrefix(lower, "min(") ||
		strings.HasPrefix(lower, "max(") || strings.HasPrefix(lower, "clamp(") {
		var valid bool
		value, valid = svgCSSMathLength(resolved, reference, fontSize, rootFontSize,xHeight...)
		if !valid { return 0 }
	} else {
		value = svgViewportLength(resolved, 0, reference, fontSize, rootFontSize,xHeight...)
	}
	// A negative computed r has the initial used value zero.
	if !finiteMatrixValue(value) || value < 0 { return 0 }
	return value
}


// svgImageConcreteSize applies SVG 2 image auto-sizing after intrinsic image
// dimensions are known. Explicit lengths retain the current viewport basis.
func svgImageConcreteSize(rawWidth, rawHeight string, viewportWidth, viewportHeight, fontSize, rootFontSize, intrinsicWidth, intrinsicHeight float64, hasIntrinsicWidth, hasIntrinsicHeight, hasIntrinsicRatio bool, xHeight ...float64) (float64, float64, error) {
	widthAuto := svgImageDimensionIsAuto(rawWidth) || svgDimensionIsNegative(rawWidth, viewportWidth, fontSize, rootFontSize)
	heightAuto := svgImageDimensionIsAuto(rawHeight) || svgDimensionIsNegative(rawHeight, viewportHeight, fontSize, rootFontSize)
	width := svgViewportLength(rawWidth, 0, viewportWidth, fontSize, rootFontSize,xHeight...)
	height := svgViewportLength(rawHeight, 0, viewportHeight, fontSize, rootFontSize,xHeight...)
	if widthAuto { width = 0 }
	if heightAuto { height = 0 }
	if widthAuto || heightAuto {
		if !finiteMatrixValue(intrinsicWidth) || !finiteMatrixValue(intrinsicHeight) ||
			intrinsicWidth < 0 || intrinsicHeight < 0 {
			return 0, 0, errors.New("SVG image has invalid intrinsic sizing metadata")
		}
		ratio := 0.0
		if hasIntrinsicRatio && intrinsicWidth > 0 && intrinsicHeight > 0 {
			ratio = intrinsicWidth / intrinsicHeight
		}
		switch {
		case widthAuto && heightAuto:
			// A replaced image may expose only one usable intrinsic dimension.
			// Preserve that dimension and use the default object size for the
			// unavailable axis instead of rejecting an otherwise valid source.
			// When a ratio exists, the intrinsic metadata helper has already
			// supplied the ratio-constrained default object dimensions.
			if hasIntrinsicRatio && intrinsicWidth > 0 && intrinsicHeight > 0 {
				width, height = intrinsicWidth, intrinsicHeight
			} else {
				switch {
				case hasIntrinsicWidth && intrinsicWidth > 0 && hasIntrinsicHeight && intrinsicHeight > 0:
					width, height = intrinsicWidth, intrinsicHeight
				case hasIntrinsicWidth && intrinsicWidth > 0:
					width, height = intrinsicWidth, 150
				case hasIntrinsicHeight && intrinsicHeight > 0:
					width, height = 300, intrinsicHeight
				default:
					width, height = 300, 150
				}
			}
		case widthAuto && ratio > 0:
			width = height * ratio
		case widthAuto && hasIntrinsicWidth:
			width = intrinsicWidth
		case widthAuto:
			width = 300
		case heightAuto && ratio > 0:
			height = width / ratio
		case heightAuto && hasIntrinsicHeight:
			height = intrinsicHeight
		case heightAuto:
			height = 150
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
	// Preserve the legacy helper contract: font-relative units require an
	// explicit font context and therefore fall back here. Production viewport
	// resolution uses nestedSVGLengthWithFont with the computed font sizes.
	return nestedSVGLengthWithFont(raw, fallback, reference, math.NaN(), math.NaN())
}

// validUseViewportDimensionOverride reports whether a use-level dimension is
// a valid non-negative value. SVG 2 ignores negative or malformed overrides,
// allowing the referenced svg/symbol dimension to remain the used value.
func svgUseGeometryAttribute(n *svgNode, key string) string {
	if n == nil || (key != "x" && key != "y" && key != "width" && key != "height") {
		return ""
	}
	// Keep <use> on the same SVG 2 geometry-property applicability and
	// computed-value path as other geometry-bearing SVG elements.
	return svgGeometryProperty(n, key)
}

// svgUseViewportDimensionAttribute returns the XML width/height attribute used
// to size a referenced SVG viewport. The referenced viewport override is
// established by the <use> element's width/height attributes; CSS width and
// height declarations on the <use> host must not be re-applied as a second
// viewport-sizing mechanism. x/y remain geometry properties and continue to
// use svgUseGeometryAttribute.
func svgUseViewportDimensionAttribute(n *svgNode, key string) string {
	if n == nil || n.name != "use" || (key != "width" && key != "height") {
		return ""
	}
	// <use> width/height are XML-only geometry attributes, but they still
	// participate in computed-value substitution (including var()). The
	// shared geometry resolver enforces that CSS width/height do not apply to
	// <use>, while resolving CSS-wide keywords and custom properties on the
	// XML presentation attribute consistently with the rest of SVG geometry.
	return svgGeometryProperty(n, key)
}

// svgUsePlacementWithViewportOrigin resolves the <use> x/y translation in
// the same viewport coordinate frame for normal instance rendering and
// host clip-path construction.
func svgUsePlacementWithViewportOrigin(n *svgNode, viewportWidth, viewportHeight, originX, originY,
	fontSize, rootFontSize, xHeight float64) (matrix, error) {
	if n == nil || n.name != "use" { return identity(), nil }
	x := svgViewportCoordinate(svgUseGeometryAttribute(n, "x"), 0,
		viewportWidth, originX, fontSize, rootFontSize, xHeight)
	y := svgViewportCoordinate(svgUseGeometryAttribute(n, "y"), 0,
		viewportHeight, originY, fontSize, rootFontSize, xHeight)
	placement := matrix{a: 1, d: 1, e: x, f: y}
	if !placement.finite() { return matrix{}, fmt.Errorf("%w: non-finite use x/y translation", ErrUnsupportedTransform) }
	return placement, nil
}

// svgUseSupplementalTransform resolves the SVG 2 x/y geometry translation
// for a <use> host. It is composed after the host's transform list and is
// shared by host graphical effects that use the referencing element's
// user-space coordinate system.
func svgUseSupplementalTransform(n *svgNode, viewportWidth, viewportHeight float64,
	fontSize, rootFontSize, xHeight float64) (matrix, error) {
	if n == nil || n.name != "use" {
		return identity(), nil
	}
	// Keep host-effect coordinate resolution identical to ordinary <use>
	// placement: SVG 2 x/y geometry accepts the same length-percentage and
	// CSS math forms, including calc()/min()/max()/clamp().
	x := svgViewportCoordinate(svgUseGeometryAttribute(n, "x"), 0,
			viewportWidth, 0, fontSize, rootFontSize, xHeight)
	y := svgViewportCoordinate(svgUseGeometryAttribute(n, "y"), 0,
		viewportHeight, 0, fontSize, rootFontSize, xHeight)
	translation := matrix{a: 1, d: 1, e: x, f: y}
	if !translation.finite() {
		return matrix{}, fmt.Errorf("%w: non-finite use x/y translation", ErrUnsupportedTransform)
	}
	return translation, nil
}

func validUseViewportDimensionOverride(raw string, viewportReference, fontSize, rootFontSize float64, xHeight ...float64) bool {
	// Use the shared SVG viewport length resolver so use-level width/height
	// overrides accept the same CSS math grammar as other geometry lengths.
	// The containing viewport remains the percentage basis; invalid-at-
	// computed-value and negative results leave the referenced viewport intact.
	value := svgViewportLength(raw, math.NaN(), viewportReference, fontSize, rootFontSize,xHeight...)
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
	if n == nil { return "" }
	// A symbol promoted to an SVG viewport by <use> is a shadow-tree
	// viewport, not an independently styled outermost <svg>. Its width and
	// height come from the symbol's XML attributes (or the dimensions copied
	// from the referencing <use>), never from CSS declarations matching the
	// source symbol's id/class. Keep this invariant at the viewport resolver
	// as well as in the general CSS geometry applicability table.
	if n.useInstanceStyleRoot != nil && n.useInstanceStyleRoot.name == "symbol" && (key == "width" || key == "height") {
		value, ok := n.attrs[key]
		if !ok || !validSVGGeometryLengthValue(key, value, true) { return "" }
		return strings.TrimSpace(value)
	}
	// Nested viewport geometry uses the same CSS cascade and computed-value
	// resolution as SVG geometry properties on other hosts. In particular,
	// CSS width/height override presentation attributes and their percentages
	// remain relative to the containing viewport when converted to used values.
	return svgGeometryProperty(n, key)
}

func nestedSVGViewportSizeInParent(n *svgNode, parentWidth, parentHeight, fontSize, rootFontSize float64, xHeight ...float64) (float64, float64) {
	rawWidth, rawHeight := nestedSVGViewportProperty(n, "width"), nestedSVGViewportProperty(n, "height")
	width := svgViewportLength(rawWidth, parentWidth, parentWidth, fontSize, rootFontSize,xHeight...)
	height := svgViewportLength(rawHeight, parentHeight, parentHeight, fontSize, rootFontSize,xHeight...)
	// SVG width/height negative values compute to auto; SVG viewport auto
	// resolves to 100% of the containing viewport.
	if svgDimensionIsNegative(rawWidth, parentWidth, fontSize, rootFontSize) { width = parentWidth }
	if svgDimensionIsNegative(rawHeight, parentHeight, fontSize, rootFontSize) { height = parentHeight }
	// SVG viewport dimensions are geometry properties; resolve min/max against
	// the containing viewport just like other SVG geometry dimensions.
	width = svgConstrainGeometrySize(n, "width", width, parentWidth, fontSize, rootFontSize)
	height = svgConstrainGeometrySize(n, "height", height, parentHeight, fontSize, rootFontSize)
	return width, height
}

// SVG x/y percentages on a nested viewport are measured from the active
// user-space viewport origin. Absolute lengths are already expressed in that
// user coordinate system and must not be shifted a second time. Keep this
// distinction shared by raster and analytical-bounds traversal.
func nestedSVGViewportOriginWithParentOrigin(n *svgNode, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize, originX, originY float64, xHeight ...float64) (float64, float64) {
	return svgViewportCoordinate(nestedSVGViewportProperty(n, "x"), 0, parentViewportWidth, originX, fontSize, rootFontSize, xHeight...),
		svgViewportCoordinate(nestedSVGViewportProperty(n, "y"), 0, parentViewportHeight, originY, fontSize, rootFontSize, xHeight...)
}

func nestedSVGViewportOrigin(n *svgNode, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize float64, xHeight ...float64) (float64, float64) {
	return nestedSVGViewportOriginWithParentOrigin(n, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize, 0, 0, xHeight...)
}

// nestedSVGViewportClipsOverflow applies the nested SVG viewport's
// default clipping while respecting CSS-wide keywords that reset overflow
// to its initial value. The initial value of overflow is visible.
// nestedSVGChildrenClipWithinViewport reports whether every directly painted
// child is a simple geometry node whose own ClipPath already confines its
// complete contribution to the nested SVG viewport. In that case the
// post-render viewport compositor would apply the same edge coverage twice.
// Keep this optimization deliberately conservative: unsupported structures
// continue through the ordinary viewport clipping path.
// nestedSVGOverflowDeclarationIsInherit reports an effective author or
// presentation declaration of inherit before styleProperty resolves it.
// The distinction matters because an inherited visible value is different
// from an omitted nested-SVG overflow declaration (whose SVG viewport UA
// default clips).
func nestedSVGOverflowDeclarationIsInherit(n *svgNode) bool {
	if n == nil {
		return false
	}
	// Use the canonical candidate stream, including the inline declaration.
	// Reconstructing an inline candidate here used to duplicate cascade-layer
	// ordering and drift from styleProperty when the cascade rules changed.
	candidates := cssCascadeCandidates(n, "overflow")
	winner, ok := resolveCSSCascadeCandidates(candidates, func(value string) (string, bool) {
		return value, true
	})
	if ok {
		return strings.EqualFold(strings.TrimSpace(winner.value), "inherit")
	}
	return strings.EqualFold(strings.TrimSpace(n.attrs["overflow"]), "inherit")
}

func nestedSVGViewportClipsOverflow(n *svgNode) bool {
	if n == nil {
		return false
	}
	raw := strings.TrimSpace(nodeProperty(n, "overflow"))
	if nestedSVGOverflowDeclarationIsInherit(n) {
		if n.parent == nil {
			return false
		}
		// CSS overflow's computed initial value on a non-viewport parent
		// (for example <g>) is visible. Do not reinterpret the empty result
		// after styleProperty resolves inherit as the nested SVG's UA default.
		parentRaw := strings.TrimSpace(nodeProperty(n.parent, "overflow"))
		if parentRaw == "" && n.parent.name != "svg" && n.parent.name != "symbol" &&
			n.parent.name != "image" && n.parent.name != "foreignObject" &&
			n.parent.name != "pattern" && n.parent.name != "marker" {
			return false
		}
		return nestedSVGViewportClipsOverflow(n.parent)
	}
	if raw == "" {
		// SVG viewports and Marker viewports have a clipping UA default.
		// Marker overflow is hidden by default even though CSS overflow's
		// general initial value is visible; an explicit declaration below
		// overrides this default.
		return n.name == "svg" || n.name == "marker"
	}
	// Presentation attributes and CSS declarations may contain var().
	// Resolve it in the declaring element's custom-property environment
	// before interpreting the computed overflow value.
	resolved, err := resolveCSSVariables(n, raw)
	if err != nil {
		// overflow is not inherited. An invalid-at-computed-value-time
		// declaration therefore behaves as unset and uses the initial value
		// (visible), rather than inheriting the parent's overflow.
		return false
	}
	raw = strings.ToLower(strings.TrimSpace(resolved))
	switch raw {
	case "visible", "initial", "unset":
		return false
	case "inherit":
		if n.parent == nil {
			return false
		}
		return nestedSVGViewportClipsOverflow(n.parent)
	case "hidden", "scroll", "clip":
		return true
	case "auto":
		// This renderer does not expose a scrolling mechanism. SVG 2 therefore
		// requires auto to behave as visible rather than clipping descendants.
		return false
	case "":
		return n.name == "svg"
	default:
		// Invalid values compute to the property's initial value.
		return false
	}
}

func nestedSVGViewportMatrix(n *svgNode, parent matrix, viewportWidth, viewportHeight, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize float64, xHeight ...float64) (matrix, bool, error) {
	return nestedSVGViewportMatrixWithParentOrigin(n, parent, viewportWidth, viewportHeight, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize, 0, 0, xHeight...)
}

func nestedSVGViewportMatrixWithParentOrigin(n *svgNode, parent matrix, viewportWidth, viewportHeight, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize, originX, originY float64, xHeight ...float64) (matrix, bool, error) {
	x, y := nestedSVGViewportOriginWithParentOrigin(n, parentViewportWidth, parentViewportHeight, fontSize, rootFontSize, originX, originY, xHeight...)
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
			tx, ty = math.FMA(-viewX, scale, offsetX), math.FMA(-viewY, scale, offsetY)
		} else { tx, ty = math.FMA(-viewX, scaleX, 0), math.FMA(-viewY, scaleY, 0) }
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
			// A preferred language matches an equal systemLanguage tag or
			// a hyphen-delimited prefix of that tag (for example, "en" matches
			// "en-US", but "en-US" does not match "en").
			if language == tag || strings.HasPrefix(tag, language+"-") { return true }
		}
	}
	return false
}

func isSVGWhitespace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\n' || r == '\r'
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

// SVG 1.1 Appendix O defines Shape as support for rect, circle, line,
// polyline, polygon, ellipse, and path. The renderer implements all seven
// shape elements, so this is the only feature string currently advertised.
// Do not add aggregate feature strings such as SVG-static until every member
// feature in their normative expansion is implemented and verified.
var supportedSVG11FeatureStrings = map[string]struct{}{
	"http://www.w3.org/TR/SVG11/feature#Shape": {},
}

// requiredFeaturesSupported applies the SVG feature-string all-of test.
// Unknown, unsupported, and empty feature lists fail closed.
func requiredFeaturesSupported(value string, supported map[string]struct{}) bool {
	tokens := strings.FieldsFunc(value, isSVGWhitespace)
	if len(tokens) == 0 { return false }
	for _, token := range tokens {
		if _, ok := supported[token]; !ok { return false }
	}
	return true
}

// conditionalProcessingMatches evaluates the three SVG 1.1 conditional
// processing tests. It is used unconditionally for direct children selected
// by <switch>; ordinary rendering must additionally check the element's
// applicability via conditionalProcessingAppliesToDirectRendering.
func conditionalProcessingMatches(n *svgNode, preferred []string) bool {
	if n == nil { return false }
	if value, present := n.attrs["requiredFeatures"]; present && !requiredFeaturesSupported(value, supportedSVG11FeatureStrings) { return false }
	if value, present := n.attrs["requiredExtensions"]; present && !requiredExtensionsSupported(value, nil) { return false }
	if value, present := n.attrs["systemLanguage"]; present && !systemLanguageMatches(value, preferred) { return false }
	return true
}

// conditionalProcessingAppliesToDirectRendering reports whether the node is
// itself processed as rendered content. SVG 1.1 test attributes act as a
// simple switch on an element when used outside <switch>; never-rendered
// resource roots are the exceptions. A <switch> always evaluates its direct
// children separately, including resource-like child types if present.
func conditionalProcessingAppliesToDirectRendering(n *svgNode) bool {
	if n == nil { return false }
	switch n.name {
	case "defs", "cursor", "mask", "clipPath", "filter", "pattern", "linearGradient", "radialGradient":
		return false
	default:
		return true
	}
}

 // foreignObjectViewportGeometry resolves the element's SVG geometry in the
 // active user coordinate viewport. The returned rectangle is local to the
 // already-composed element transform; callers must apply that transform once.
 func foreignObjectViewportGeometry(n *svgNode, viewportWidth, viewportHeight, fontSize, rootFontSize float64, xHeight ...float64) (foreignLayoutClip, error) {
  originX, originY := 0.0, 0.0
  if len(xHeight) >= 3 { originX, originY = xHeight[len(xHeight)-2], xHeight[len(xHeight)-1]; xHeight = xHeight[:len(xHeight)-2] }
  if n == nil || n.name != "foreignObject" || n.namespaceURI != svgNamespaceURI {
   return foreignLayoutClip{}, fmt.Errorf("%w: foreignObject geometry requires an SVG foreignObject node", ErrUnsupportedElement)
  }
  for _, value := range []float64{viewportWidth, viewportHeight, fontSize, rootFontSize} {
   if !finiteMatrixValue(value) || value < 0 { return foreignLayoutClip{}, fmt.Errorf("%w: invalid foreignObject viewport or font context", ErrUnsupportedTransform) }
  }
  if viewportWidth == 0 || viewportHeight == 0 { return foreignLayoutClip{}, nil }
  x := svgViewportCoordinate(svgGeometryProperty(n, "x"), 0, viewportWidth, originX, fontSize, rootFontSize, xHeight...)
  y := svgViewportCoordinate(svgGeometryProperty(n, "y"), 0, viewportHeight, originY, fontSize, rootFontSize, xHeight...)
  width := svgViewportLength(svgGeometryProperty(n, "width"), 0, viewportWidth, fontSize, rootFontSize, xHeight...)
  height := svgViewportLength(svgGeometryProperty(n, "height"), 0, viewportHeight, fontSize, rootFontSize, xHeight...)
  width = svgConstrainGeometrySize(n, "width", width, viewportWidth, fontSize, rootFontSize, xHeight...)
  height = svgConstrainGeometrySize(n, "height", height, viewportHeight, fontSize, rootFontSize, xHeight...)
  // Negative SVG geometry dimensions compute to auto. For foreignObject,
  // the auto used value is zero; normalize after min/max constraints just as
  // the analytical geometry-bounds path does, rather than returning an error.
  if width < 0 { width = 0 }
  if height < 0 { height = 0 }
  geometry := foreignLayoutClip{x:x, y:y, width:width, height:height}
  if !finiteMatrixValue(x) || !finiteMatrixValue(y) || !finiteMatrixValue(width) || !finiteMatrixValue(height) ||
   math.Abs(x) > maxForeignObjectLayoutExtent || math.Abs(y) > maxForeignObjectLayoutExtent ||
   width < 0 || height < 0 || width > maxForeignObjectLayoutExtent || height > maxForeignObjectLayoutExtent {
   return foreignLayoutClip{}, fmt.Errorf("%w: invalid foreignObject geometry", ErrUnsupportedTransform)
  }
  return geometry, nil
 }


 // foreignObjectViewportDeviceClip transforms the foreignObject viewport into
// device space, intersects its SVG 1.1 clip rectangle when present, and then
// bounds the result to the destination surface. Ancestor clips remain enforced
// by the surrounding renderNode layer.
func foreignObjectViewportDeviceClip(n *svgNode, viewportWidth, viewportHeight, fontSize, rootFontSize float64, clipValue string, transform matrix, bounds image.Rectangle, xHeight ...float64) ([]foreignLayoutPoint, error) {
	geometry, err := foreignObjectViewportGeometry(n, viewportWidth, viewportHeight, fontSize, rootFontSize, xHeight...)
	if err != nil {
		return nil, err
	}
	if geometry.width == 0 || geometry.height == 0 || bounds.Empty() {
		return nil, nil
	}
	transformed, err := transformForeignLayoutClip(geometry, transform)
	if err != nil {
		return nil, err
	}
	device := append([]foreignLayoutPoint(nil), transformed[:]...)

	// The legacy clip rectangle is expressed in the foreignObject's newly
	// established viewport, whose local origin is the element's x/y position.
	// Resolve against the viewport's own width and height, then map the
	// resulting rectangle through the same element transform as its content.
	if clipBounds, applies := svg11ClipBounds(clipValue, nil, geometry.width, geometry.height, fontSize, xHeight...); applies {
		if !clipBounds.valid {
			return nil, nil
		}
		localClip := foreignLayoutClip{
			x:      geometry.x + clipBounds.minX,
			y:      geometry.y + clipBounds.minY,
			width:  clipBounds.maxX - clipBounds.minX,
			height: clipBounds.maxY - clipBounds.minY,
		}
		clipDevice, clipErr := transformForeignLayoutClip(localClip, transform)
		if clipErr != nil {
			return nil, clipErr
		}
		device, err = intersectForeignLayoutPolygons(device, clipDevice[:])
		if err != nil || len(device) == 0 {
			return device, err
		}
	}

	surface := []foreignLayoutPoint{
		{x: float64(bounds.Min.X), y: float64(bounds.Min.Y)},
		{x: float64(bounds.Max.X), y: float64(bounds.Min.Y)},
		{x: float64(bounds.Max.X), y: float64(bounds.Max.Y)},
		{x: float64(bounds.Min.X), y: float64(bounds.Max.Y)},
	}
	clipped, clipErr := intersectForeignLayoutPolygons(device, surface)
	if clipErr != nil || len(clipped) == 0 {
		return clipped, clipErr
	}
	return normalizeForeignLayoutPolygon(clipped, foreignLayoutPolygonArea2(device)), nil
}

// normalizeForeignLayoutPolygon gives equivalent clipped polygons a stable
// vertex order. Sutherland-Hodgman can choose a different cyclic starting
// vertex when subject and clip edges coincide; preserve the original viewport
// winding and rotate the result to its topmost, then leftmost, vertex.
func normalizeForeignLayoutPolygon(polygon []foreignLayoutPoint, referenceArea2 float64) []foreignLayoutPoint {
	if len(polygon) < 3 || referenceArea2 == 0 {
		return polygon
	}
	result := append([]foreignLayoutPoint(nil), polygon...)
	area2 := foreignLayoutPolygonArea2(result)
	if area2 != 0 && area2*referenceArea2 < 0 {
		for left, right := 0, len(result)-1; left < right; left, right = left+1, right-1 {
			result[left], result[right] = result[right], result[left]
		}
	}
	start := 0
	for i := 1; i < len(result); i++ {
		if result[i].y < result[start].y ||
			(result[i].y == result[start].y && result[i].x < result[start].x) {
			start = i
		}
	}
	if start == 0 {
		return result
	}
	ordered := make([]foreignLayoutPoint, 0, len(result))
	ordered = append(ordered, result[start:]...)
	ordered = append(ordered, result[:start]...)
	return ordered
}


// svgPlainUseChainExceedsReferenceLimit cheaply recognizes direct, unstyled
// use-to-use chains. It is deliberately conservative: if style, conditional
// processing, or a cycle could change whether a hop is traversed, it leaves
// the ordinary renderer in charge. The terminal clipPath reference is counted
// because clipPath remains active while the referenced target is rendered.
func svgPlainUseChainExceedsReferenceLimit(firstID string, ids map[string]*svgNode,
	useStack, clipStack map[string]bool, budget *temporarySurfaceBudget) bool {
	depth := activeSVGReferenceDepth(useStack, clipStack, budget)
	seen := make(map[string]bool)
	id := firstID
	for id != "" {
		if useStack[id] || seen[id] {
			return false
		}
		target := ids[id]
		if target == nil {
			return false
		}
		depth++
		if depth > maxSVGReferenceDepth {
			return true
		}
		seen[id] = true
		if target.name == "use" {
			for _, key := range []string{"style", "display", "visibility", "requiredFeatures", "requiredExtensions", "systemLanguage"} {
				if _, present := target.attrs[key]; present {
					return false
				}
			}
			href, ok := target.attrs["href"]
			if !ok {
				href = target.attrs["xlink:href"]
			}
			id = svgNodeLocalFragmentReference(target, href)
			continue
		}
		for _, key := range []string{"style", "display", "visibility", "requiredFeatures", "requiredExtensions", "systemLanguage"} {
			if _, present := target.attrs[key]; present {
				return false
			}
		}
		clipID := svgNodeCSSURLReference(target, strings.TrimSpace(nodeProperty(target, "clip-path")))
		if clipID != "" && !clipStack[clipID] {
			if clip := ids[clipID]; clip != nil && clip.name == "clipPath" {
				depth++
				return depth > maxSVGReferenceDepth
			}
		}
		return false
	}
	return false
}

// svgUseReferenceTargetIsNonGraphics identifies SVG resources and metadata
// nodes that cannot be instantiated as graphics by <use>. Reject these before
// building a shadow instance: resource roots have their own reference and
// evaluation scopes and must not enter the ordinary graphics-instance path.
func svgUseReferenceTargetIsNonGraphics(target *svgNode) bool {
	if target == nil || !isSVGElementNode(target) {
		return true
	}
	switch target.name {
	case "defs", "desc", "title", "metadata", "style",
		"linearGradient", "radialGradient", "pattern", "clipPath",
		"mask", "filter", "marker", "stop":
		return true
	default:
		return false
	}
}

func renderNodeContent(dst *image.RGBA,n *svgNode,parent svgStyle,m matrix,gradients map[string]*svgGradient,patterns map[string]*svgPattern,ids map[string]*svgNode,useStack map[string]bool,clipStack map[string]bool,budget *temporarySurfaceBudget) (renderErr error) {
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
	// An enable-background:new container starts with its own isolated paint
	// destination. The caller's dst may already contain pixels painted before
	// this scope; importing those pixels would leak the pre-scope backdrop into
	// BackgroundImage. Nested scopes seed their Background surface from the
	// nearest ancestor frame, while their visible contribution is committed to
	// the caller only after the complete subtree renders successfully.
	var scopeDestination *image.RGBA
	var scopeLayer *image.RGBA
	var releaseScopeLayer func()
	if backgroundFrame != nil && backgroundFrame.mode == enableBackgroundNew {
		var allocErr error
		scopeLayer, releaseScopeLayer, allocErr = budget.allocate(dst.Bounds())
		if allocErr != nil {
			return allocErr
		}
		scopeDestination = dst
		dst = scopeLayer
		defer func() {
			if renderErr == nil {
				compositeSurfaceOver(scopeDestination, scopeLayer, 1)
			}
			releaseScopeLayer()
		}()
	}
	// Resolve computed font context before geometry lengths such as em/ex/rem.
	// Resolve computed font context before geometry lengths such as em/ex/rem.
	containerStyle := styleForWithBudget(n, parent, budget)
	selectedXHeight,xHeightErr:=svgComputedFontXHeight(containerStyle,budget)
	if xHeightErr!=nil{return xHeightErr}
	containerStyle.xHeight=selectedXHeight
	rootFontSize := rootComputedFontSizeWithBudget(n, budget)
	viewportWidth, viewportHeight := 0.0, 0.0
	parentViewportWidth, parentViewportHeight := 0.0, 0.0
	if n.name == "svg" {
		parentViewportWidth, parentViewportHeight = budget.viewportWidth, budget.viewportHeight
		if parentViewportWidth <= 0 || parentViewportHeight <= 0 {			parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())		}
		viewportWidth, viewportHeight = nestedSVGViewportSizeInParent(n, parentViewportWidth, parentViewportHeight, containerStyle.fontSize, rootFontSize,containerStyle.xHeight)
	}
	viewBoxX, viewBoxY, viewBoxWidth, viewBoxHeight := 0.0, 0.0, 0.0, 0.0
	hasViewBox := false
	if n.name == "svg" {
		var viewBoxErr error
		viewBoxX, viewBoxY, viewBoxWidth, viewBoxHeight, hasViewBox, viewBoxErr = parseViewBox(n.attrs["viewBox"])
		if viewBoxErr != nil { return viewBoxErr }
	}
	transformViewportWidth, transformViewportHeight := viewportWidth, viewportHeight
	if n.name == "svg" {
		transformViewportWidth, transformViewportHeight = parentViewportWidth, parentViewportHeight
	} else if transformViewportWidth <= 0 || transformViewportHeight <= 0 {
		transformViewportWidth, transformViewportHeight = budget.viewportWidth, budget.viewportHeight
	}
	var transformViewBox floatBounds
	if hasViewBox {
		transformViewBox = floatBounds{minX: viewBoxX, minY: viewBoxY,
			maxX: viewBoxX + viewBoxWidth, maxY: viewBoxY + viewBoxHeight, valid: true}
	}
	restoreNestedViewport := func() {}
	localTransform, transformErr := nodeTransformWithContext(n, ids, useStack,
		transformViewportWidth, transformViewportHeight, containerStyle.fontSize, rootFontSize,
		budget, parent, transformViewBox, hasViewBox)
	if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
	if n.name == "svg" {
		// The nested viewport's x/y placement and viewBox mapping establish
		// the element's local coordinate frame. CSS transform is applied in
		// that frame, so transform-origin:view-box remains anchored to the
		// viewBox rather than rotating the viewport's placement translation.
		viewportTransform, visible, viewportErr := nestedSVGViewportMatrixWithParentOrigin(n, identity(),
			viewportWidth, viewportHeight, parentViewportWidth, parentViewportHeight,
			containerStyle.fontSize, rootFontSize, svgViewportOriginX(budget),
			svgViewportOriginY(budget), containerStyle.xHeight)
		if viewportErr != nil { return viewportErr }
		if !visible { return nil }
		// The SVG element transform acts on the viewport in the containing
		// user coordinate system. Compose it outside viewport placement and
		// viewBox mapping; this matches bounds traversal and the equivalent
		// <use> instance path when affine operations do not commute.
		m, transformErr = multiplyFiniteMatrices(m, localTransform)
		if transformErr == nil { m, transformErr = multiplyFiniteMatrices(m, viewportTransform) }
		if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		if parent.paintUserTransformSet {
			containerStyle.paintUserTransform, transformErr = multiplyFiniteMatrices(parent.paintUserTransform, localTransform)
			if transformErr == nil {
				containerStyle.paintUserTransform, transformErr = multiplyFiniteMatrices(containerStyle.paintUserTransform, viewportTransform)
			}
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			containerStyle.paintUserTransformSet = true
		}
	} else {
		m, transformErr = multiplyFiniteMatrices(m, localTransform)
		if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		if parent.paintUserTransformSet {
			containerStyle.paintUserTransform, transformErr = multiplyFiniteMatrices(parent.paintUserTransform, localTransform)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			containerStyle.paintUserTransformSet = true
		}
	}
	if n.name == "svg" {
		contextWidth, contextHeight := viewportWidth, viewportHeight
		contextOriginX, contextOriginY := 0.0, 0.0
		if hasViewBox {
			contextWidth, contextHeight = viewBoxWidth, viewBoxHeight
			contextOriginX, contextOriginY = viewBoxX, viewBoxY
		}
		restoreNestedViewport = budget.pushViewport(contextWidth, contextHeight, contextOriginX, contextOriginY)
		defer restoreNestedViewport()
		// Re-resolve percentage-bearing inherited dash components and the
		// inherited diagonal against the descendant viewport just established.
		containerStyle.viewportDiagonal = normalizedSVGViewportDiagonal(contextWidth, contextHeight)
		containerStyle.rootFontSize = rootFontSize
		svgReResolveInheritedDashArray(&containerStyle)
		svgReResolveInheritedDashOffset(&containerStyle)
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
	// The document ID table is authoritative when duplicate IDs shadow an
	// earlier paint server. A stale viewport-scoped paint map must never make
	// a wrong-type winning ID look like a gradient or Pattern: SVG2 requires
	// the explicit fallback paint to be used in that case.
	if target := ids[s.fillRef]; s.fillRef != "" && target != nil &&
		target.name != "linearGradient" && target.name != "radialGradient" && target.name != "pattern" {
		s.fillRef = ""
	}
	if target := ids[s.strokeRef]; s.strokeRef != "" && target != nil &&
		target.name != "linearGradient" && target.name != "radialGradient" && target.name != "pattern" {
		s.strokeRef = ""
	}
	if budget != nil {
		root := svgDocumentRoot(n, budget)
		if limited := budget.patternDepthLimitedDefinitions[root]; len(limited) > 0 {
			for _, property := range []string{"fill", "stroke"} {
				raw, present := styleProperty(n, property)
				if !present { continue }
				if resolved, valid := resolveCSSCustomPropertiesWithFallbacks(n, parent.customPropertyFallback, raw, 0); valid {
					raw = resolved
				} else {
					continue
				}
				if ref := svgNodeCSSURLPaintReference(n, raw); ref != "" && limited[ref] {
					return ErrDocumentTooComplex
				}
			}
		}
	}
	// A nested container with descendant BackgroundImage/BackgroundAlpha
	// consumers needs a private, incrementally updated snapshot. The completed
	// container contribution is published to its enclosing snapshot only once,
	// after all child-level filters have observed their preceding siblings.
	backgroundSnapshotActive := false
	if backgroundFrame != nil && backgroundFrame.mode == enableBackgroundAccumulate &&
		subtreeHasBackgroundFilter(n, ids) && nearestBackgroundNewFrame(budget) != nil {
		restoreSnapshot, snapshotErr := budget.pushBackgroundSnapshot(dst.Bounds())
		if snapshotErr != nil {
			return snapshotErr
		}
		defer restoreSnapshot()
		backgroundSnapshotActive = true
	}
	drawVisible:=s.visibility!="hidden"&&s.visibility!="collapse"
	switch n.name {
	case "svg","g","a","switch":
	case "title","desc","metadata","defs","style":
		return nil
	case "rect":
		if !drawVisible { break }
		viewportWidth, viewportHeight := budget.viewportWidth, budget.viewportHeight
		if viewportWidth <= 0 || viewportHeight <= 0 {
			viewportWidth, viewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		rootFontSize := rootComputedFontSizeWithBudget(n, budget)
		x := svgViewportCoordinate(svgGeometryProperty(n, "x", s.customPropertyFallback), 0, viewportWidth, budget.viewportOriginX, s.fontSize, rootFontSize,s.xHeight)
		y := svgViewportCoordinate(svgGeometryProperty(n, "y", s.customPropertyFallback), 0, viewportHeight, budget.viewportOriginY, s.fontSize, rootFontSize,s.xHeight)
		w := svgViewportLength(svgGeometryProperty(n, "width", s.customPropertyFallback), 0, viewportWidth, s.fontSize, rootFontSize,s.xHeight)
		h := svgViewportLength(svgGeometryProperty(n, "height", s.customPropertyFallback), 0, viewportHeight, s.fontSize, rootFontSize,s.xHeight)
		w = svgConstrainGeometrySize(n, "width", w, viewportWidth, s.fontSize, rootFontSize)
		h = svgConstrainGeometrySize(n, "height", h, viewportHeight, s.fontSize, rootFontSize)
		// A negative rectangle extent is invalid geometry. Propagate the
		// failure to the enclosing render transaction instead of silently
		// treating it as an empty rectangle; Background capture relies on
		// child errors to avoid publishing incomplete sibling contributions.
		if w < 0 || h < 0 { return fmt.Errorf("negative rectangle dimensions") }
		// SVG rectangles with a zero width or height are non-rendering
		// geometry; they must not paint stroke or vertex markers.
		if w == 0 || h == 0 { break }
		radiusX, radiusY := svgRectCornerRadii(svgGeometryProperty(n, "rx", s.customPropertyFallback), svgGeometryProperty(n, "ry", s.customPropertyFallback),
			viewportWidth, viewportHeight, w, h, s.fontSize, rootFontSize,s.xHeight)
		pathTolerance := svgGeometrySamplingTolerance(n, s) / matrixMaxScale(m)
		local, pathErr := roundedRectPath(x,y,w,h,radiusX,radiusY,pathTolerance)
		if pathErr != nil { return fmt.Errorf("rounded rectangle path: %w", pathErr) }
		if err := fillShape(dst, [][]pathPoint{local}, s, m, gradients, patterns, floatBounds{minX:x, minY:y, maxX:x+w, maxY:y+h, valid:true}, budget); err != nil { return err }
		strokeStyle := svgStrokeStyleWithPathLength(n, s, []pathSubpath{{points: local, closed: true}}, m)
		renderStrokePaint(dst, local, true, strokeStyle, m, gradients, patterns)
		// Marker placement follows the rectangle's semantic path vertices,
		// not the flattened samples used to rasterize its rounded corners.
		markerPoints := roundedRectMarkerVertices(x, y, w, h, radiusX, radiusY)
		if err:=renderMarkersWithBounds(dst,n,[][]pathPoint{markerPoints},floatBounds{minX:x,minY:y,maxX:x+w,maxY:y+h,valid:true},[]bool{true},nil,nil,s,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
	case "circle","ellipse":
		if !drawVisible { break }
		viewportWidth, viewportHeight := budget.viewportWidth, budget.viewportHeight
		if viewportWidth <= 0 || viewportHeight <= 0 {
			viewportWidth, viewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		rootFontSize := rootComputedFontSizeWithBudget(n, budget)
		cx := svgViewportCoordinate(svgGeometryProperty(n, "cx", s.customPropertyFallback), 0, viewportWidth, budget.viewportOriginX, s.fontSize, rootFontSize,s.xHeight)
		cy := svgViewportCoordinate(svgGeometryProperty(n, "cy", s.customPropertyFallback), 0, viewportHeight, budget.viewportOriginY, s.fontSize, rootFontSize,s.xHeight)
		rx, ry := 0.0, 0.0
		if n.name == "circle" {
			r := svgCircleRadius(svgGeometryProperty(n, "r", s.customPropertyFallback), viewportWidth, viewportHeight, s.fontSize, rootFontSize,s.xHeight)
			rx, ry = r, r
		} else {
			rx, ry = svgEllipseRadiiForVersion(svgGeometryProperty(n, "rx", s.customPropertyFallback), svgGeometryProperty(n, "ry", s.customPropertyFallback), viewportWidth, viewportHeight, s.fontSize, rootFontSize, n.svgVersion, s.xHeight)
		}
		// A circle/ellipse with a zero used radius is disabled by SVG and
		// must not emit marker artwork at its degenerate centerline.
		if rx == 0 || ry == 0 { break }
		ellipseSegments := adaptiveEllipseSegmentsWithTolerance(rx, ry, m, svgGeometrySamplingTolerance(n, s))
		local:=ellipseFloatPolygon(cx,cy,rx,ry,identity(),ellipseSegments)
		if err := fillShape(dst, [][]pathPoint{local}, s, m, gradients, patterns, floatBounds{minX:cx-rx, minY:cy-ry, maxX:cx+rx, maxY:cy+ry, valid:true}, budget); err != nil { return err }
		strokeStyle := svgStrokeStyleWithPathLength(n, s, []pathSubpath{{points: local, closed: true}}, m)
		renderStrokePaint(dst, local, true, strokeStyle, m, gradients, patterns)
		// SVG 2 defines circle and ellipse through four quarter-arc
		// segments. Use those semantic vertices and analytic tangents for
		// markers; adaptive polygon samples are only for raster painting.
		markerPoints, markerIncoming, markerOutgoing := ellipseMarkerGeometry(cx, cy, rx, ry)
		if err:=renderMarkersWithBounds(dst,n,[][]pathPoint{markerPoints},floatBounds{minX:cx-rx,minY:cy-ry,maxX:cx+rx,maxY:cy+ry,valid:true},[]bool{true},[][]pathPoint{markerIncoming},[][]pathPoint{markerOutgoing},s,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
	case "line":
		if !drawVisible { break }
		viewportWidth, viewportHeight := budget.viewportWidth, budget.viewportHeight
		if viewportWidth <= 0 || viewportHeight <= 0 {
			viewportWidth, viewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		rootFontSize := rootComputedFontSizeWithBudget(n, budget)
		local := svgLineEndpointsWithOrigin(n, viewportWidth, viewportHeight, s.fontSize, rootFontSize, budget.viewportOriginX, budget.viewportOriginY, s.xHeight)
		strokeStyle := svgStrokeStyleWithPathLength(n, s, []pathSubpath{{points: local}}, m)
		renderStrokePaint(dst, local, false, strokeStyle, m, gradients, patterns)
		if err:=renderMarkersWithBounds(dst,n,[][]pathPoint{local},func() floatBounds { b,_:=geometryFloatBounds([][]pathPoint{local}); return b }(),[]bool{false},nil,nil,s,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
	case "polygon","polyline":
		if !drawVisible { break }
		local:=parseFloatPoints(n.attrs["points"])
		if n.name == "polygon" { if bounds, ok := geometryFloatBounds([][]pathPoint{local}); ok { if err := fillShape(dst, [][]pathPoint{local}, s, m, gradients, patterns, bounds, budget); err != nil { return err } } }
		strokeStyle := svgStrokeStyleWithPathLength(n, s, []pathSubpath{{points: local, closed: n.name == "polygon"}}, m)
		renderStrokePaint(dst, local, n.name == "polygon", strokeStyle, m, gradients, patterns)
		markerPoints:=local
		if n.name=="polygon" && len(local)>0 {
			// The equivalent path for a polygon closes back to its first vertex.
			markerPoints=append(append([]pathPoint(nil),local...),local[0])
		}
		if err:=renderMarkersWithBounds(dst,n,[][]pathPoint{markerPoints},func() floatBounds { b,_:=geometryFloatBounds([][]pathPoint{local}); return b }(),[]bool{n.name=="polygon"},nil,nil,s,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
	case "path":
		if !drawVisible { break }
		if err:=renderPathElement(dst,n,s,m,gradients,patterns);err!=nil{return err}
		pathData,err:=svgPathData(n);if err!=nil{return fmt.Errorf("invalid path data: %w",err)}
		paths,err:=parsePathWithTolerance(pathData,0.25/matrixMaxScale(m));if err!=nil{return err}
		markerPoints:=make([][]pathPoint,0,len(paths));boundsPaths:=make([][]pathPoint,0,len(paths));closed:=make([]bool,0,len(paths));incoming:=make([][]pathPoint,0,len(paths));outgoing:=make([][]pathPoint,0,len(paths))
		for _,subpath:=range paths{points:=subpath.vertices;if len(points)==0{points=subpath.points};markerPoints=append(markerPoints,points);boundsPaths=append(boundsPaths,subpath.points);closed=append(closed,subpath.closed);incoming=append(incoming,subpath.incoming);outgoing=append(outgoing,subpath.outgoing)}
		objectBounds,_:=geometryFloatBounds(boundsPaths)
		if err:=renderMarkersWithBounds(dst,n,markerPoints,objectBounds,closed,incoming,outgoing,s,m,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{return err}
	case "use":
		href, hasHref := n.attrs["href"]
		if !hasHref {
			href = n.attrs["xlink:href"]
		}
		id:=svgNodeLocalFragmentReference(n, href)
		target:=ids[id]
		if id != "" && !svgUseReferenceTargetIsNonGraphics(target) && !useStack[id] {
			if svgPlainUseChainExceedsReferenceLimit(id, ids, useStack, clipStack, budget) {
				return ErrDocumentTooComplex
			}
			if activeSVGReferenceDepth(useStack, clipStack, budget)>=maxSVGReferenceDepth { return ErrDocumentTooComplex }
			parentViewportWidth, parentViewportHeight := budget.viewportWidth, budget.viewportHeight
			parentViewportOriginX, parentViewportOriginY := budget.viewportOriginX, budget.viewportOriginY
			if parentViewportWidth <= 0 || parentViewportHeight <= 0 {
				parentViewportWidth, parentViewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
			}
			usePlacement, placementErr := svgUsePlacementWithViewportOrigin(n,
				parentViewportWidth, parentViewportHeight, budget.viewportOriginX, budget.viewportOriginY,
				s.fontSize, rootComputedFontSizeWithBudget(n, budget), s.xHeight)
			if placementErr != nil { return placementErr }
			useMatrix,composeErr:=multiplyFiniteMatrices(m,usePlacement);
			if composeErr != nil {
				return fmt.Errorf("%w: %v", ErrUnsupportedTransform, composeErr)
			}
			// A use instance is a reference to the target, not a direct rendering
			// of the referenced element. SVG 2 explicitly says conditional
			// processing does not prevent successful referencing via use. Remove
			// only the target root's tests; descendants still undergo their own
			// conditional-processing checks when rendered in this instance.
			clone := *target
			clone.attrs = make(map[string]string, len(target.attrs)+2)
			for key, value := range target.attrs { clone.attrs[key] = value }
			delete(clone.attrs, "requiredFeatures")
			delete(clone.attrs, "requiredExtensions")
			delete(clone.attrs, "systemLanguage")
			instance := &clone
			clone.useInstanceStyleRoot = target
			if target.name == "symbol" {
				// A symbol is a reusable template, not a directly painted
				// graphics element. When instantiated by use, it establishes
				// an SVG viewport whose dimensions come from the use element.
				clone.name = "svg"
				delete(clone.attrs, "x")
				delete(clone.attrs, "y")
			}
			// Referenced SVG elements and symbols both establish an instance
			// viewport. SVG 2 use width/height override that viewport; keeping
			// this outside the symbol-only promotion also covers href to svg.
			if target.name == "symbol" || target.name == "svg" {
				if width := svgUseViewportDimensionAttribute(n, "width"); width != "" && validUseViewportDimensionOverride(width, parentViewportWidth, s.fontSize, rootComputedFontSizeWithBudget(n, budget),s.xHeight) {
					clone.attrs["width"] = width
				}
				if height := svgUseViewportDimensionAttribute(n, "height"); height != "" && validUseViewportDimensionOverride(height, parentViewportHeight, s.fontSize, rootComputedFontSizeWithBudget(n, budget),s.xHeight) {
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
			if len(s.customPropertyFallback) > 0 {
				// The nested <use> node is reached through the original referenced
				// subtree: instance roots are shallow clones, while descendants keep
				// their original parent pointers. Use the enclosing source targetRoot
				// as the reachable boundary; the detached instanceRoot is not an
				// ancestor and would incorrectly hide declarations on this host.
				scope.hostBoundary = s.customPropertyFallback[0].targetRoot
			}
			useContext.customPropertyFallback = append([]cssCustomPropertyScope{scope}, s.customPropertyFallback...)
			// A referenced <use> establishes a context element for context-fill
			// and context-stroke. An explicitly specified paint on this <use>
			// starts a new context paint; when the property is absent, preserve
			// the incoming context paint instead of replacing it with the
			// ordinary inherited fill/stroke (often the initial black).
			fillValue, fillSpecified := resolveSVGPaintCascade(n, "fill", s, s.currentColor)
			strokeValue, strokeSpecified := resolveSVGPaintCascade(n, "stroke", s, s.currentColor)
			if fillSpecified {
				useContext.contextFill, useContext.contextFillRef = s.fill, s.fillRef
			}
			if strokeSpecified {
				useContext.contextStroke, useContext.contextStrokeRef = s.stroke, s.strokeRef
			}
			// Context paints use the complete referenced instance geometry as
			// their objectBoundingBox frame, not each descendant's local bounds.
			contextBounds := floatBounds{}
			if svgDocumentUsesContextPaint(n, budget) {
				var boundsErr error
				contextBounds, boundsErr = nodeGeometryBoundsWithViewport(instance, ids, make(map[string]bool), parentViewportWidth, parentViewportHeight, s.fontSize, rootComputedFontSizeWithBudget(n, budget), budget, svgBoundsOptions{parentStyle: useContext, omitUnpainted: true})
				if boundsErr != nil { return boundsErr }
			}
			var instanceViewBox floatBounds
			instanceHasViewBox := false
			if instance.name == "svg" || instance.name == "symbol" {
				vx, vy, vw, vh, present, viewErr := parseViewBox(instance.attrs["viewBox"])
				if viewErr != nil { return viewErr }
				if present && vw >= 0 && vh >= 0 {
					instanceViewBox = floatBounds{minX: vx, minY: vy, maxX: vx + vw, maxY: vy + vh, valid: true}
					instanceHasViewBox = true
				}
			}
			contextTransform, transformErr := nodeTransformWithContext(instance, ids, useStack,
				parentViewportWidth, parentViewportHeight, s.fontSize, rootComputedFontSizeWithBudget(n, budget),
				budget, useContext, instanceViewBox, instanceHasViewBox)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			contextFrameTransform, transformErr := multiplyFiniteMatrices(useMatrix, contextTransform)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			var instanceViewportTransform matrix
			instanceViewportVisible := true
			if target.name == "symbol" || target.name == "svg" {
				instanceWidth, instanceHeight := nestedSVGViewportSizeInParent(instance,
					parentViewportWidth, parentViewportHeight, s.fontSize, rootComputedFontSizeWithBudget(n, budget), s.xHeight)
				instanceViewportTransform, instanceViewportVisible, transformErr = nestedSVGViewportMatrixWithParentOrigin(instance, identity(),
					instanceWidth, instanceHeight, parentViewportWidth, parentViewportHeight,
					s.fontSize, rootComputedFontSizeWithBudget(n, budget), svgViewportOriginX(budget), svgViewportOriginY(budget), s.xHeight)
				if transformErr != nil { return transformErr }
				if instanceViewportVisible {
					contextFrameTransform, transformErr = multiplyFiniteMatrices(contextFrameTransform, instanceViewportTransform)
					if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
				}
			}
			// A context paint supplied by this <use> is anchored in the
			// <use> element's own user coordinate system. The referenced target's
			// root transform and any viewport it establishes transform the
			// consuming geometry, not the coordinate frame of the paint server.
			// Keep this separate from contextFrameTransform, which is still used
			// for the referenced instance's objectBoundingBox frame.
			contextUserTransform := useMatrix
			if s.paintUserTransformSet {
				// Pattern-tile geometry has a separate raster CTM. Advance its
				// captured paint frame by this <use>'s placement only; the target
				// root transform is applied to geometry after this context snapshot.
				usePaintBaseTransform, paintBaseErr := multiplyFiniteMatrices(s.paintUserTransform, usePlacement)
				if paintBaseErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, paintBaseErr) }
				useContext.paintUserTransform = usePaintBaseTransform
				useContext.paintUserTransformSet = true
				contextUserTransform = usePaintBaseTransform
			}
			// A Symbol (and a referenced nested SVG) establishes the user-space
			// coordinate system in which its descendants consume context paint.
			// userSpaceOnUse Pattern sampling inverts this matrix, so omitting the
			// viewport/viewBox mapping leaves the tile in the outer viewport units
			// instead of the instance's viewBox units. Keep the host <use> CTM
			// first, then map from the referenced viewport's user space.
			if (target.name == "symbol" || target.name == "svg") && instanceViewportVisible {
				contextUserTransform, transformErr = multiplyFiniteMatrices(contextUserTransform, contextTransform)
				if transformErr == nil {
					contextUserTransform, transformErr = multiplyFiniteMatrices(contextUserTransform, instanceViewportTransform)
				}
				if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			}
			if fillSpecified {
				if strings.EqualFold(strings.TrimSpace(fillValue), "context-fill") {
					// context-fill on a nested <use> forwards the incoming
					// context paint itself. Keep its original user-space frame;
					// the referenced target's root transform belongs to the
					// consuming geometry and must not rebase the paint server.
					useContext.contextFillBounds = s.contextFillBounds
					useContext.contextFillTransform = s.contextFillTransform
					useContext.contextFillUserTransform = s.contextFillUserTransform
				} else if s.fillPaintContext {
					// A context paint keeps the coordinate system of the element
					// that originally supplied it. A nested <use> transforms the
					// consuming geometry, but must not re-anchor a userSpaceOnUse
					// Gradient or Pattern to the Marker/use instance.
					useContext.contextFillBounds = s.fillPaintBounds
					useContext.contextFillTransform = s.fillPaintTransform
					useContext.contextFillUserTransform = s.fillPaintUserTransform
				} else {
					// A newly specified context paint is evaluated in this use
					// instance's user coordinate system.
					useContext.contextFillBounds = contextBounds
					useContext.contextFillTransform = contextFrameTransform
					useContext.contextFillUserTransform = contextUserTransform
				}
			}
			// When this nested <use> inherits the ordinary fill/stroke property,
			// it becomes the next context element for descendants. Preserve the
			// incoming paint server and objectBoundingBox frame, while advancing
			// only its user-space coordinate frame through this instance CTM.
			// Explicit context-fill/context-stroke forwarding below intentionally
			// retains the original context frame.
			if !fillSpecified && (s.contextFillRef != "" || s.contextFill != nil) {
				useContext.contextFillUserTransform = contextUserTransform
			}
			if !strokeSpecified && (s.contextStrokeRef != "" || s.contextStroke != nil) {
				useContext.contextStrokeUserTransform = contextUserTransform
			}
			if strokeSpecified {
				if strings.EqualFold(strings.TrimSpace(strokeValue), "context-stroke") {
					// context-stroke forwards the incoming context frame rather
					// than adopting the referenced target's root transform.
					useContext.contextStrokeBounds = s.contextStrokeBounds
					useContext.contextStrokeTransform = s.contextStrokeTransform
					useContext.contextStrokeUserTransform = s.contextStrokeUserTransform
				} else if s.strokePaintContext {
					// Keep the source context-stroke coordinate frame stable across
					// nested instances for the same reason as context-fill above.
					useContext.contextStrokeBounds = s.strokePaintBounds
					useContext.contextStrokeTransform = s.strokePaintTransform
					useContext.contextStrokeUserTransform = s.strokePaintUserTransform
				} else {
					useContext.contextStrokeBounds = contextBounds
					useContext.contextStrokeTransform = contextFrameTransform
					useContext.contextStrokeUserTransform = contextUserTransform
				}
			}
			// Gradient definitions inside a referenced subtree are part of this
			// Use instance's shadow tree. Recompute them against this host's
			// inherited style and custom-property scopes so two instances of the
			// same symbol cannot share host-dependent stop colors.
			gradientViewportWidth, gradientViewportHeight := parentViewportWidth, parentViewportHeight
			if target.name == "symbol" || target.name == "svg" {
				if _, _, viewWidth, viewHeight, present, viewErr := parseViewBox(target.attrs["viewBox"]); viewErr != nil {
					return viewErr
				} else if present && viewWidth > 0 && viewHeight > 0 {
					// userSpaceOnUse percentages inside a referenced viewport are
					// resolved in its viewBox user coordinate system.
					gradientViewportWidth, gradientViewportHeight = viewWidth, viewHeight
				}
			}
			instanceGradients := gradients
			// Do not gate shadow-tree Gradient resolution on the document-wide
			// paint-server usage cache. A Use instance can reference a subtree
			// whose template stops depend on this particular host's currentColor
			// or custom properties; reusing the document cache silently paints
			// those stops with the template's original (often initial black)
			// style. Resolve the referenced subtree in this instance context and
			// let the resolver return an empty map when it contains no gradients.
			if shadowGradients := parseGradientsWithViewportAndFallbackAndIDsAndStyle(
				target, gradientViewportWidth, gradientViewportHeight, gradientTemplateFallbackNodes(target, ids, useContext.customPropertyFallback), ids, target, useContext,
			); len(shadowGradients) > 0 {
				applyGradientSVGVersion(shadowGradients, budget.svgVersion)
				instanceGradients = make(map[string]*svgGradient, len(gradients)+len(shadowGradients))
				for gradientID, gradient := range gradients { instanceGradients[gradientID] = gradient }
				for gradientID, gradient := range shadowGradients { instanceGradients[gradientID] = gradient }
			}
			err := renderWithSVGReferenceStack(useStack, id, func() error {
				restoreInstanceViewport := budget.pushViewport(parentViewportWidth, parentViewportHeight,
					parentViewportOriginX, parentViewportOriginY)
				defer restoreInstanceViewport()
				return renderNode(dst, instance, useContext, useMatrix, instanceGradients, patterns, ids, useStack, clipStack, budget)
			}, budget)
			if err != nil { return err }
		}
	case "image":
		if !drawVisible { break }
		if err := drawSVGImageWithContext(dst, n, m, s.opacity, s.clip, budget, s.fontSize, rootComputedFontSizeWithBudget(n, budget), s.customPropertyFallback); err != nil { return err }
	case "foreignObject":
		if !isSVGElementNode(n) || n.namespaceURI != svgNamespaceURI {
			return fmt.Errorf("%w: foreignObject outside the SVG namespace", ErrUnsupportedElement)
		}
		if !drawVisible { return nil }
		viewportWidth, viewportHeight := budget.viewportWidth, budget.viewportHeight
		if viewportWidth <= 0 || viewportHeight <= 0 {
			viewportWidth, viewportHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		geometry, err := foreignObjectViewportGeometry(n,viewportWidth,viewportHeight,s.fontSize,rootFontSize,s.xHeight,budget.viewportOriginX,budget.viewportOriginY)
		if err != nil { return err }
		if geometry.width <= 0 || geometry.height <= 0 { return nil }
		tree, err := buildForeignLayoutTree(n)
		if err != nil { return err }
		inherited, err := foreignObjectInheritedTextMetrics(n,s)
		if err != nil { return err }
		layout, err := layoutForeignObjectWithMetricsAndBudget(tree,geometry.width,geometry.height,inherited,budget)
		if err != nil { return err }
		viewportClip, err := foreignObjectViewportDeviceClip(n,viewportWidth,viewportHeight,s.fontSize,rootFontSize,s.clip,m,dst.Bounds(),s.xHeight)
		if err != nil { return err }
		if len(viewportClip)==0 { return nil }
		offset, err := multiplyFiniteMatrices(m,matrix{a:1,d:1,e:geometry.x,f:geometry.y})
		if err != nil { return fmt.Errorf("%w: %v",ErrUnsupportedTransform,err) }
		return paintForeignLayoutTreeClippedOpacityWithNestedSVG(dst,layout,offset,viewportClip,budget,s.opacity,
			func(target *image.RGBA, box *foreignLayoutBox, foreignTransform matrix, inheritedClip []foreignLayoutPoint, shared *temporarySurfaceBudget) error {
				if box.source == nil { return errors.New("nested SVG foreignObject source is missing") }
				restoreNamespaces := promoteXHTMLNestedSVGNamespace(box.source)
				defer restoreNamespaces()
				// The XHTML parser retains the nested SVG root's XML attributes,
				// but the integration-point handoff can reach this delegate before
				// the root's presentation-attribute cascade has been normalized.
				// Validate its authored SVG transform at the boundary as well, so
				// malformed root transforms cannot be silently treated as identity.
				if raw, present := box.source.attrs["transform"]; present && strings.TrimSpace(raw) != "" {
					if _, parseErr := parseSVGTransformOrCSS(strings.TrimSpace(raw)); parseErr != nil {
						return fmt.Errorf("%w: %v", ErrUnsupportedTransform, parseErr)
					}
				}
				// A nested SVG gets a local ID scope layered over the outer
				// document scope. Definitions in this subtree shadow outer IDs
				// only while this nested SVG is rendered; they cannot leak into
				// sibling nested SVG viewports.
				nestedIDs := make(map[string]*svgNode, len(ids)+16)
				for id, target := range ids { nestedIDs[id] = target }
				var collectNestedIDs func(*svgNode)
				collectNestedIDs = func(node *svgNode) {
					if node == nil { return }
					if id := node.attrs["id"]; id != "" { nestedIDs[id] = node }
					for _, child := range node.children { collectNestedIDs(child) }
				}
				collectNestedIDs(box.source)

				// Resource collection for the outer document intentionally stops
				// at foreignObject. Rebuild paint servers for this nested SVG's
				// local ID scope, then overlay them on the outer resources so
				// local definitions shadow outer IDs without leaking to siblings.
				localGradients := parseGradientsWithViewportAndFallbackAndIDsAndStyle(
					box.source, box.width, box.height,
					gradientTemplateFallbackNodes(box.source, nestedIDs, nil),
					nestedIDs, nil, svgStyle{},
				)
				applyGradientSVGVersion(localGradients, shared.svgVersion)
				nestedGradients := make(map[string]*svgGradient, len(gradients)+len(localGradients))
				for id, gradient := range gradients { nestedGradients[id] = gradient }
				for id, gradient := range localGradients { nestedGradients[id] = gradient }

				localPatterns, releaseLocalPatterns := buildPatterns(box.source, nestedGradients, nestedIDs, shared)
				defer releaseLocalPatterns()
				nestedPatterns := make(map[string]*svgPattern, len(patterns)+len(localPatterns))
				for id, pattern := range patterns { nestedPatterns[id] = pattern }
				for id, pattern := range localPatterns { nestedPatterns[id] = pattern }

				stage, release, allocErr := shared.allocate(target.Bounds())
				if allocErr != nil { return allocErr }
				defer release()
				nestedTransform, transformErr := multiplyFiniteMatrices(foreignTransform, matrix{a:1,d:1,e:box.x,f:box.y})
				if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
				// A delegated nested SVG is an independent reference traversal.
				// Preserve references already active in its ancestors (so a nested
				// use cannot recurse back through an enclosing use/clipPath), but
				// do not share the mutable stacks with sibling foreignObject
				// delegates. A cyclic use chain in one nested SVG must unwind only
				// its own scope and must never make a later sibling appear cyclic.
				nestedUseStack := make(map[string]bool, len(useStack))
				for id, active := range useStack {
					if active { nestedUseStack[id] = true }
				}
				nestedClipStack := make(map[string]bool, len(clipStack))
				for id, active := range clipStack {
					if active { nestedClipStack[id] = true }
				}
				if err := renderNode(stage, box.source, s, nestedTransform, nestedGradients, nestedPatterns, nestedIDs, nestedUseStack, nestedClipStack, shared); err != nil { return err }
				mask, releaseMask, maskErr := rasterizeForeignLayoutClipMask(target.Bounds(), inheritedClip, shared)
				if maskErr != nil { return maskErr }
				defer releaseMask()
				bounds := target.Bounds().Intersect(stage.Bounds()).Intersect(mask.Bounds())
				for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
					for x := bounds.Min.X; x < bounds.Max.X; x++ {
						alpha := mask.AlphaAt(x,y).A
						if alpha == 255 { continue }
						i := stage.PixOffset(x,y)
						stage.Pix[i] = uint8(uint16(stage.Pix[i])*uint16(alpha)/255)
						stage.Pix[i+1] = uint8(uint16(stage.Pix[i+1])*uint16(alpha)/255)
						stage.Pix[i+2] = uint8(uint16(stage.Pix[i+2])*uint16(alpha)/255)
						stage.Pix[i+3] = uint8(uint16(stage.Pix[i+3])*uint16(alpha)/255)
					}
				}
				compositeSurfaceOver(target, stage, 1)
				return nil
			})
	case "text":
		// Text is a permitted clipPath geometry child. This renderer does not
		// yet expose SVG text shaping/glyph outlines to the clip rasterizer, so
		// keep the unsupported glyph contribution empty rather than aborting
		// the entire document or painting the unclipped host geometry.
		return nil
	case "filter","mask","clipPath":
		return fmt.Errorf("%w: %s",ErrUnsupportedElement,n.name)
	default:
		return fmt.Errorf("%w: %s",ErrUnsupportedElement,n.name)
	}
	// Preserve the container's computed opacity in the inheritance context.
	// opacity is non-inherited by default, so styleForWithBudget resets it to
	// the initial value for children without a declaration; an explicit
	// opacity:inherit must still be able to read the parent's computed value.
	childStyle:=s
	previousViewportWidth, previousViewportHeight := budget.viewportWidth, budget.viewportHeight
	previousViewportOriginX, previousViewportOriginY := budget.viewportOriginX, budget.viewportOriginY
	if n.name == "svg" {
		budget.viewportWidth, budget.viewportHeight = viewportWidth, viewportHeight
		budget.viewportOriginX, budget.viewportOriginY = 0, 0
		if hasViewBox {
			budget.viewportWidth, budget.viewportHeight = viewBoxWidth, viewBoxHeight
			budget.viewportOriginX, budget.viewportOriginY = viewBoxX, viewBoxY
		}
		// A <use>-instantiated svg root has already had its paint servers
		// resolved against the original referenced root and this instance's
		// host style above. Its children still point at that original root, not
		// at the shallow clone, so parsing again with n as styleRoot would lose
		// the instance inheritance chain and overwrite host-specific stops.
		// Real nested SVG descendants have no useInstanceStyleRoot marker and
		// continue to establish their own viewport-scoped Gradient map.
		if n.useInstanceStyleRoot == nil {
			if nested := parseGradientsWithViewportAndFallbackAndIDsAndStyle(
				n, budget.viewportWidth, budget.viewportHeight, gradientTemplateFallbackNodes(n, ids, s.customPropertyFallback), ids, n, s,
			); len(nested) > 0 {
				applyGradientSVGVersion(nested, budget.svgVersion)
				scoped := make(map[string]*svgGradient, len(gradients)+len(nested))
				for id, gradient := range gradients { scoped[id] = gradient }
				for id, gradient := range nested { scoped[id] = gradient }
				gradients = scoped
			}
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
		childPass := childStyle
		if err := renderNodeWithBackgroundCapture(dst, child, childPass, m, gradients, patterns, ids, useStack, clipStack, budget); err != nil {
			return err
		}
		if backgroundSnapshotActive {
			// Keep the private snapshot aligned at the child boundary. Some
			// descendants render directly into this container destination
			// because an enclosing capture already owns their transaction;
			// those paths do not necessarily pass through the per-child
			// publication wrapper. Synchronizing here guarantees that the next
			// sibling's BackgroundImage/BackgroundAlpha sees all prior siblings.
			budget.synchronizeBackgroundSurface(dst)
		}
	}
	if backgroundSnapshotActive {
		budget.publishCurrentBackgroundSnapshot()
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

// subtreeHasBackgroundFilter reports whether a descendant
// filter reads the active backdrop. Such a container needs a private snapshot
// so its child filters can observe preceding siblings without publishing
// partial content to the enclosing backdrop if the container later fails.
// svgNodeFilterUsesBackgroundImageInput reports whether this element's own
// filter graph consumes captured backdrop pixels. It is intentionally distinct
// from subtreeHasBackgroundFilter, which scans descendants.
func svgNodeFilterUsesBackgroundImageInput(n *svgNode, ids map[string]*svgNode) bool {
	if n == nil || ids == nil {
		return false
	}
	ref := svgNodeCSSURLReference(n, strings.TrimSpace(nodeProperty(n, "filter")))
	filter := ids[ref]
	if ref == "" || filter == nil || filter.name != "filter" {
		return false
	}
	plan, err := svgFilterDependencyPlan(filter)
	if err != nil {
		return false
	}
	primary, err := svgFilterPrimaryPrimitiveIndices(filter)
	if err != nil {
		return false
	}
	usesBackgroundImage := false
	usesBackgroundAlpha := false
	for _, dependency := range plan {
		// BackgroundAlpha is a scalar input that shapes a foreground
		// contribution. Keep that fact even when the dependency belongs to an
		// earlier named-result branch: publishing the final result as a
		// backdrop replacement would discard the original translucent canvas.
		if dependency.InputName == "BackgroundAlpha" {
			usesBackgroundAlpha = true
		}
		if !primary[dependency.PrimitiveIndex] {
			continue
		}
		if dependency.InputName == "BackgroundImage" {
			usesBackgroundImage = true
		}
	}
	// BackgroundImage can participate in a filter result that is already a
	// complete backdrop replacement (for example, an opaque blend). A graph
	// that also consumes BackgroundAlpha, however, uses the backdrop alpha to
	// shape a foreground contribution. That result must still be composited
	// over the existing destination; replacing it discards the translucent
	// backdrop, especially when Mask and ClipPath stage the final layer.
	return usesBackgroundImage && !usesBackgroundAlpha
}

// replaceSurfacePixels publishes defined premultiplied filter pixels without
// source-over blending them against the same backdrop a second time.
func replaceSurfacePixels(dst, src *image.RGBA) {
	if dst == nil || src == nil {
		return
	}
	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			si, di := src.PixOffset(x, y), dst.PixOffset(x, y)
			if src.Pix[si+3] == 0 {
				continue
			}
			copy(dst.Pix[di:di+4], src.Pix[si:si+4])
		}
	}
}

func subtreeHasBackgroundFilter(n *svgNode, ids map[string]*svgNode) bool {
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
	maskStack := make(map[string]bool)
	visit = func(node *svgNode, useStack map[string]bool, checkSelf bool) bool {
		if node == nil {
			return false
		}
		if checkSelf {
			if ref := svgNodeCSSURLReference(node, strings.TrimSpace(nodeProperty(node, "filter"))); ref != "" &&
				filterUsesBackground(ids[ref]) {
				return true
			}
			// Mask content is a referenced rendering subtree, not a normal
			// descendant of the masked element. Include it when deciding whether
			// staging this element can consume and publish Background inputs.
			if ref := svgNodeCSSURLReference(node, strings.TrimSpace(nodeProperty(node, "mask"))); ref != "" &&
				!maskStack[ref] {
				if mask := ids[ref]; mask != nil && mask.name == "mask" {
					maskStack[ref] = true
					if visit(mask, useStack, true) {
						delete(maskStack, ref)
						return true
					}
					delete(maskStack, ref)
				}
			}
			if node.name == "use" {
				href, hasHref := node.attrs["href"]
				if !hasHref {
					href = node.attrs["xlink:href"]
				}
				id := svgNodeLocalFragmentReference(node, href)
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
	// Include the root itself: a graphics element staged by ClipPath can own
	// a Background-reading filter even when it has no painted descendants.
	return visit(n, make(map[string]bool), true)
}

// renderNodeWithBackgroundCapture establishes the child-compositing boundary
// used by active enable-background:new scopes. A child is rendered offscreen
// and published to the visible destination and the nearest background owner
// only after successful completion. Region-bearing owners clip only their
// backdrop contribution; normal visible painting remains unaffected.
func renderNodeWithBackgroundCapture(dst *image.RGBA, n *svgNode, parent svgStyle, m matrix, gradients map[string]*svgGradient, patterns map[string]*svgPattern, ids map[string]*svgNode, useStack map[string]bool, clipStack map[string]bool, budget *temporarySurfaceBudget) error {
	owner := nearestBackgroundNewFrame(budget)
	// Containers under an active Background owner are always rendered into
	// a private layer below. This keeps the container's publication atomic,
	// while renderNodeContent maintains private incremental snapshots for
	// descendants that consume BackgroundImage or BackgroundAlpha.
	if owner == nil || budget.backgroundCaptureOwner == owner {
		return renderNode(dst, n, parent, m, gradients, patterns, ids, useStack, clipStack, budget)
	}
	ownerHadSurface := owner.surface != nil
	ownerGeneration := owner.generation
	rollbackNewOwnerSurface := func() {
		if ownerHadSurface || owner.surface == nil {
			return
		}
		if owner.release != nil {
			owner.release()
			owner.release = nil
		}
		owner.surface = nil
		owner.generation = ownerGeneration
	}
	if err := budget.ensureBackgroundSurface(dst.Bounds()); err != nil {
		return err
	}
	layer, release, err := budget.allocate(dst.Bounds())
	if err != nil {
		rollbackNewOwnerSurface()
		return err
	}
	defer release()
	committed := false
	defer func() {
		if !committed {
			rollbackNewOwnerSurface()
		}
	}()
	previousCaptureOwner := budget.backgroundCaptureOwner
	budget.backgroundCaptureOwner = owner
	defer func() { budget.backgroundCaptureOwner = previousCaptureOwner }()
	if err := renderNode(layer, n, parent, m, gradients, patterns, ids, useStack, clipStack, budget); err != nil {
		return err
	}
	if svgNodeFilterUsesBackgroundImageInput(n, ids) {
		// This child's filter result already contains the invocation-entry
		// backdrop. Publish it as a replacement, not as another foreground
		// source-over contribution; otherwise the same backdrop is counted
		// twice. The private layer is transparent outside painted output, so
		// only pixels with a defined result are replaced.
		replaceSurfacePixels(dst, layer)
	} else {
		compositeSurfaceOver(dst, layer, 1)
	}
	// Publish the final committed destination rather than replaying the
	// child's pre-composite layer. This matters for isolated containers whose
	// completed output has already passed through opacity, Mask, and ClipPath
	// compositing; BackgroundAlpha for the next sibling must observe precisely
	// that result.
	budget.synchronizeBackgroundSurface(dst)
	committed = true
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

// computedPreserveAspectRatio resolves the referenced viewport's
// preserveAspectRatio value through the shared SVG/CSS property cascade.
func computedPreserveAspectRatio(n *svgNode) (string, error) {
	const initial = "xMidYMid meet"
	if n == nil {
		return initial, nil
	}
	// preserveAspectRatio is an SVG content attribute, not a CSS property.
	// Read only the exact XML attribute: declarations in style sheets or the
	// style attribute must not override it, and an invalid attribute falls
	// back to the SVG initial value rather than consulting CSS.
	value, found := n.attrs["preserveAspectRatio"]
	if !found || strings.TrimSpace(value) == "" {
		return initial, nil
	}
	value = strings.TrimSpace(value)
	if _, _, err := parsePreserveAspectRatio(value); err != nil {
		return initial, nil
	}
	return value, nil
}

func parsePreserveAspectRatio(raw string) (align, mode string, err error) {
	align, mode = "xMidYMid", "meet"
	fields := strings.Fields(raw)
	if len(fields) == 0 {
		return align, mode, nil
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


// applyGradientSVGVersion marks parsed radial gradients with the selected
// edition's focal-point rule. SVG 1.1 has no focal-circle radius attribute.
func applyGradientSVGVersion(gradients map[string]*svgGradient, version SVGVersion) {
	if version != SVGVersion11 { return }
	for _, gradient := range gradients {
		if gradient != nil && gradient.kind == "radialGradient" {
			gradient.svg11FocalPointRelocation = true
		}
	}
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
	if sharedBudget != nil {
		// Also cover nested/embedded SVG documents parsed during rendering, not
		// only the top-level document parsed by Render.
		assignSVGVersion(root, sharedBudget.svgVersion)
	}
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
	if align=="none" {scaleX,scaleY=sx,sy;tx=math.FMA(-vx,sx,0);ty=math.FMA(-vy,sy,0)} else {
		offsetX,offsetY:=0.0,0.0
		scale:=math.Min(sx,sy);if mode=="slice"{scale=math.Max(sx,sy)}
		extraX:=float64(dst.Bounds().Dx())-vw*scale;extraY:=float64(dst.Bounds().Dy())-vh*scale
		if strings.HasPrefix(align,"xMid"){offsetX=extraX/2}else if strings.HasPrefix(align,"xMax"){offsetX=extraX}
		if strings.HasSuffix(align,"YMid"){offsetY=extraY/2}else if strings.HasSuffix(align,"YMax"){offsetY=extraY}
		scaleX,scaleY=scale,scale;tx=math.FMA(-vx,scale,offsetX);ty=math.FMA(-vy,scale,offsetY)
	}
	m:=matrix{a:scaleX,d:scaleY,e:tx,f:ty}
	base:=svgStyle{fill:color.Black,currentColor:color.Black,visibility:"visible",strokeWidth:1,viewportDiagonal:normalizedSVGViewportDiagonal(vw,vh),rootFontSize:rootComputedFontSize(root),opacity:1,fillOpacity:1,strokeOpacity:1,lineCap:"butt",lineJoin:"miter",miterLimit:4}
	base=styleFor(root,base)
	rootOpacity:=base.opacity
	base.opacity=1
	localTransform, transformErr := nodeTransform(root)
	if transformErr != nil { return 0, 0, fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
	m, transformErr = multiplyFiniteMatrices(m, localTransform)
	if transformErr != nil { return 0, 0, fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
	ids:=make(map[string]*svgNode)
	var collectIDs func(*svgNode)
	collectIDs=func(n *svgNode) {
		if n == nil { return }
		if id:=n.attrs["id"];id!="" {ids[id]=n}
		// XHTML content hosted by foreignObject is a separate SVG integration
		// scope. Its nested SVG definitions must not replace document-level
		// IDs used by following siblings or by the outer SVG tree.
		if n.name == "foreignObject" && n.namespaceURI == svgNamespaceURI { return }
		for _,child:=range n.children {collectIDs(child)}
	}
	collectIDs(root)
	// Validate directly referenced ClipPath resources before painting starts.
	// Some render subpaths (notably geometry/bounds fallbacks) can decline to
	// apply a clip without entering renderNode's mask-construction branch;
	// malformed direct <use> children must not be silently converted into
	// an unclipped render by those fallbacks.

	budget := sharedBudget
	ownsBudget := budget == nil
	if ownsBudget {
		budget = &temporarySurfaceBudget{}
	}
	gradients:=parseGradientsWithViewportAndIDs(root, vw, vh, ids)
	applyGradientSVGVersion(gradients, budget.svgVersion)
	// A duplicate ID is resolved by the document's final ID map entry. Do not
	// retain an earlier Gradient when a later element shadows it with a
	// different element type; Pattern indexing applies the same identity rule.
	for id := range gradients {
		target := ids[id]
		if target == nil || (target.name != "linearGradient" && target.name != "radialGradient") {
			delete(gradients, id)
		}
	}
	if !conditionalProcessingMatches(root, budget.preferredLanguages) { return vw, vh, nil }
	previousViewportWidth, previousViewportHeight := budget.viewportWidth, budget.viewportHeight
	previousViewportOriginX, previousViewportOriginY := budget.viewportOriginX, budget.viewportOriginY
	previousBackground := budget.background
	previousPatternContexts := budget.patternContexts
	previousPatternFailureGeneration := budget.patternContextFailureGeneration
	previousPatternFailureErr := budget.patternContextFailureErr
	previousPatternFailureErrGeneration := budget.patternContextFailureErrGeneration
	if !ownsBudget {
		// A referenced SVG is a separate document: it gets its own background
		// and pattern-cache scope, but shares aggregate resource accounting.
		budget.background = nil
		budget.patternContexts = nil
		budget.patternContextFailureGeneration = 0
		budget.patternContextFailureErr = nil
		budget.patternContextFailureErrGeneration = 0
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
			budget.patternContextFailureErr = previousPatternFailureErr
			budget.patternContextFailureErrGeneration = previousPatternFailureErrGeneration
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

// svg11ClipLength is one component of the SVG 1.1 clip: rect() grammar.
// Values remain in their authored CSS unit until the active viewport and
// computed font context are available at render time.
type svg11ClipLength struct {
	value float64
	unit  string
	auto  bool
}

type svg11ClipRect struct {
	values [4]svg11ClipLength // top, right, bottom, left
}

// parseSVG11ClipValue parses the bounded SVG 1.1 clip property value grammar.
// It deliberately does not apply the clip: resolving units and intersecting
// the rectangle with the element's transformed viewport is a render-time step.
func parseSVG11ClipValue(raw string) (svg11ClipRect, bool, bool) {
	var result svg11ClipRect
	value := strings.TrimSpace(strings.ToLower(raw))
	if value == "auto" {
		return result, true, true
	}
	if !strings.HasPrefix(value, "rect(") || !strings.HasSuffix(value, ")") {
		return result, false, false
	}
	body := strings.TrimSpace(value[len("rect("):len(value)-1])
	parts := strings.Split(body, ",")
	if len(parts) != 4 {
		return result, false, false
	}
	for i, part := range parts {
		token := strings.TrimSpace(part)
		if token == "auto" {
			result.values[i].auto = true
			continue
		}
		match := cssGeometryLengthToken.FindStringSubmatch(token)
		if len(match) != 3 || match[2] == "%" {
			return svg11ClipRect{}, false, false
		}
		number, err := strconv.ParseFloat(match[1], 64)
		if err != nil || !finiteMatrixValue(number) {
			return svg11ClipRect{}, false, false
		}
		unit := match[2]
		switch unit {
		case "", "px", "cm", "mm", "in", "pt", "pc", "em", "ex":
		default:
			return svg11ClipRect{}, false, false
		}
		result.values[i] = svg11ClipLength{value: number, unit: unit}
	}
	return result, false, true
}


// svg11ClipBounds resolves the non-inherited SVG 1.1 clip property against
// the nested SVG's current user-space viewport. Unitless and absolute CSS
// lengths are expressed in that user coordinate system; em/ex use font size.
func svg11ClipBounds(raw string, n *svgNode, viewportWidth, viewportHeight, fontSize float64, xHeight ...float64) (floatBounds, bool) {
	parsed, auto, ok := parseSVG11ClipValue(raw)
	if !ok || auto { return floatBounds{}, false }
	x, y, width, height := 0.0, 0.0, viewportWidth, viewportHeight
	if n != nil {
		if vx, vy, vw, vh, present, err := parseViewBox(n.attrs["viewBox"]); err == nil && present {
			x, y, width, height = vx, vy, vw, vh
		}
	}
	if fontSize <= 0 || !finiteMatrixValue(fontSize) { fontSize = 16 }
	resolve := func(value svg11ClipLength, origin, fallback float64) float64 {
		if value.auto { return fallback }
		var length float64
		switch value.unit {
		case "", "px":
			length = value.value
		case "em":
			length = value.value * fontSize
		case "ex":
			length = value.value * svgExLengthScale(fontSize, xHeight)
		default:
			length = parseCSSAbsoluteLength(strconv.FormatFloat(value.value, 'g', -1, 64)+value.unit, math.NaN())
		}
		// CSS clip:rect() coordinates are offsets from the reference box.
		// A non-zero SVG viewBox origin therefore shifts explicit edges too.
		return origin + length
	}
	top := resolve(parsed.values[0], y, y)
	right := resolve(parsed.values[1], x, x+width)
	bottom := resolve(parsed.values[2], y, y+height)
	left := resolve(parsed.values[3], x, x)
	if !finiteMatrixValue(top) || !finiteMatrixValue(right) || !finiteMatrixValue(bottom) || !finiteMatrixValue(left) || right <= left || bottom <= top {
		return floatBounds{}, true
	}
	return floatBounds{minX:left, minY:top, maxX:right, maxY:bottom, valid:true}, true
}

// nestedSVGViewportDeviceBounds returns the conservative device-space AABB
// of a nested SVG viewport, clipped before integer conversion. The renderer
// uses it to avoid scanning the full filterRes surface for every nested level.
func nestedSVGViewportDeviceBounds(transform matrix, x, y, width, height float64, clip image.Rectangle) (image.Rectangle, bool) {
	if !transform.finite() || !finiteMatrixValue(x) || !finiteMatrixValue(y) ||
		!finiteMatrixValue(width) || !finiteMatrixValue(height) || width <= 0 || height <= 0 || clip.Empty() {
		return image.Rectangle{}, false
	}
	maxX, maxY := x+width, y+height
	if !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) {
		return image.Rectangle{}, false
	}
	minDeviceX, minDeviceY := math.Inf(1), math.Inf(1)
	maxDeviceX, maxDeviceY := math.Inf(-1), math.Inf(-1)
	for _, corner := range [][2]float64{{x, y}, {maxX, y}, {maxX, maxY}, {x, maxY}} {
		dx, dy := transform.point(corner[0], corner[1])
		if !finiteMatrixValue(dx) || !finiteMatrixValue(dy) {
			return image.Rectangle{}, false
		}
		minDeviceX, minDeviceY = math.Min(minDeviceX, dx), math.Min(minDeviceY, dy)
		maxDeviceX, maxDeviceY = math.Max(maxDeviceX, dx), math.Max(maxDeviceY, dy)
	}
	// Intersect in floating point first. This prevents overflow when a valid
	// but far-off-canvas SVG viewport is converted to integer pixel bounds.
	minDeviceX = math.Max(minDeviceX, float64(clip.Min.X))
	minDeviceY = math.Max(minDeviceY, float64(clip.Min.Y))
	maxDeviceX = math.Min(maxDeviceX, float64(clip.Max.X))
	maxDeviceY = math.Min(maxDeviceY, float64(clip.Max.Y))
	if maxDeviceX <= minDeviceX || maxDeviceY <= minDeviceY {
		return image.Rectangle{}, true
	}
	return image.Rect(
		int(math.Floor(minDeviceX)), int(math.Floor(minDeviceY)),
		int(math.Ceil(maxDeviceX)), int(math.Ceil(maxDeviceY)),
	), true
}

// compositeNestedSVGClip intersects an optional physical viewport clip with a
// clip:rect() in the nested SVG's mapped user coordinate system. Restrict its
// pixel walk to the transformed viewport AABB instead of the full target.
func compositeNestedSVGClip(dst, layer *image.RGBA, viewportTransform matrix, x, y, width, height float64, applyViewport bool, userTransform matrix, clip floatBounds, opacity float64) error {
	if opacity <= 0 || !clip.valid {
		return nil
	}
	var viewportInverse, userInverse affineInverse
	var ok bool
	if applyViewport {
		viewportInverse, ok = newAffineInverse(viewportTransform)
		if !ok {
			return nil
		}
	}
	userInverse, ok = newAffineInverse(userTransform)
	if !ok {
		return nil
	}
	bounds := dst.Bounds().Intersect(layer.Bounds())
	if applyViewport {
		viewportBounds, valid := nestedSVGViewportDeviceBounds(viewportTransform, x, y, width, height, bounds)
		if !valid {
			return nil
		}
		bounds = bounds.Intersect(viewportBounds)
	}
	// Clip boundaries are geometric edges, not a binary pixel-center test.
	// Supersample the intersection in device space so non-zero viewBox origins,
	// fractional user-space clip edges, and rotated viewports retain partial
	// coverage at their raster boundaries.
	const samplesPerAxis = 4
	const sampleCount = samplesPerAxis * samplesPerAxis
	for py := bounds.Min.Y; py < bounds.Max.Y; py++ {
		for px := bounds.Min.X; px < bounds.Max.X; px++ {
			coverage := 0
			for sy := 0; sy < samplesPerAxis; sy++ {
				for sx := 0; sx < samplesPerAxis; sx++ {
					pointX := float64(px) + (float64(sx)+0.5)/samplesPerAxis
					pointY := float64(py) + (float64(sy)+0.5)/samplesPerAxis
					if applyViewport {
						vx, vy, valid := viewportInverse.point(viewportTransform, pointX, pointY)
						if !valid || vx < x || vx >= x+width || vy < y || vy >= y+height {
							continue
						}
					}
					ux, uy, valid := userInverse.point(userTransform, pointX, pointY)
					if valid && ux >= clip.minX && ux < clip.maxX && uy >= clip.minY && uy < clip.maxY {
						coverage++
					}
				}
			}
			if coverage == 0 {
				continue
			}
			i := layer.PixOffset(px, py)
			a := layer.Pix[i+3]
			if a == 0 {
				continue
			}
			sourceAlpha := uint32(a) * uint32(coverage) / sampleCount
			if sourceAlpha == 0 {
				continue
			}
			c := color.NRGBA{
				R: uint8(min(255, uint32(layer.Pix[i])*255/uint32(a))),
				G: uint8(min(255, uint32(layer.Pix[i+1])*255/uint32(a))),
				B: uint8(min(255, uint32(layer.Pix[i+2])*255/uint32(a))),
				A: uint8(float64(sourceAlpha)*opacity + 0.5),
			}
			blend(dst, px, py, c)
		}
	}
	return nil
}
