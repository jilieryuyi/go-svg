package svg2image

import (
	"errors"
	"fmt"
	"image"
	"image/color"
	"math"
	"os"
	"strconv"
	"strings"
)


var errNestedPatternBuildFailed = errors.New("nested contextual Pattern build failed")

const (
	maxPatternContextCacheEntries = 64
	maxPatternContextCachePixels  = 4 << 20
)

// patternContextKey includes every geometric input, the active Background
// snapshot version, and the nearest new-scope identity that can change a
// target-specific Pattern content tile. Scope identity remains significant
// when that nearest scope is unavailable and its Background input is
// transparent. Float values are stored by bit pattern so fractional bounds
// and transforms never alias through integer rounding.
type patternContextKey struct {
	definitionID string
	values [16]uint64
	background *backgroundContext
	backgroundGeneration uint64
	// backgroundScope identifies the nearest new scope even when that scope
	// is unavailable and therefore contributes a transparent Background.
	backgroundScope *backgroundContext
}

func newPatternContextKey(definitionID string, bounds floatBounds, target matrix, budget *temporarySurfaceBudget, scaleX, scaleY float64) (patternContextKey, bool) {
	if definitionID == "" || !bounds.valid || !bounds.finite() ||
		bounds.maxX < bounds.minX || bounds.maxY < bounds.minY ||
		!finiteMatrixValue(bounds.width()) || !finiteMatrixValue(bounds.height()) ||
		!target.finite() || budget == nil ||
		!finiteMatrixValue(scaleX) || !finiteMatrixValue(scaleY) || scaleX <= 0 || scaleY <= 0 {
		return patternContextKey{}, false
	}
	values := [16]float64{
		bounds.minX, bounds.minY, bounds.maxX, bounds.maxY,
		target.a, target.b, target.c, target.d, target.e, target.f,
		budget.viewportOriginX, budget.viewportOriginY,
		budget.viewportWidth, budget.viewportHeight, scaleX, scaleY,
	}
	key := patternContextKey{
		definitionID: definitionID,
		backgroundScope: nearestBackgroundNewFrame(budget),
	}
	if frame := activeBackgroundFrame(budget); frame != nil {
		key.background = frame
		key.backgroundGeneration = frame.generation
	}
	for i, value := range values {
		if !finiteMatrixValue(value) {
			return patternContextKey{}, false
		}
		key.values[i] = math.Float64bits(value)
	}
	return key, true
}

type patternContextEntry struct {
	tile *image.RGBA
	bounds image.Rectangle
	pixels int
	release func()
}

// patternContextCache owns target-specific tiles for one render operation.
// Entries are immutable after insertion and released when their Background scope
// ends or when the render operation closes.
type patternContextCache struct {
	entries map[patternContextKey]patternContextEntry
	buildingDefinitions map[string]bool
	fastPatterns map[*svgPattern]struct{}
	pixels int
}

func (c *patternContextCache) getOrAllocate(key patternContextKey, bounds image.Rectangle, budget *temporarySurfaceBudget) (*image.RGBA, bool) {
	return c.getOrBuild(key, bounds, budget, nil)
}

// getOrBuild publishes a tile only after its content builder succeeds. Failed
// contextual rasterization releases its temporary-surface reservation and
// leaves no partially rendered cache entry visible to later paint samples.
func (c *patternContextCache) getOrBuild(key patternContextKey, bounds image.Rectangle, budget *temporarySurfaceBudget, build func(*image.RGBA) error) (*image.RGBA, bool) {
	if c == nil || budget == nil {
		return nil, false
	}
	// Validate the key before looking up an existing entry as well as after
	// building a new tile. The generation may advance between key creation
	// and this call, and a stale key must never turn that race into a cache hit.
	activeFrame := activeBackgroundFrame(budget)
	activeScope := nearestBackgroundNewFrame(budget)
	expectedScope := key.backgroundScope
	if expectedScope == nil && key.background != nil {
		// Preserve the compact hand-built cache-key contract used by focused
		// cache tests: an available Background frame is also its own scope.
		expectedScope = key.background
	}
	// A cache lookup made from a nested scope must not reclaim an ancestor
	// frame's entries. The ancestor may be temporarily hidden while a child
	// feImage is evaluated; its cache lifetime is still owned by that ancestor.
	// Defer generation cleanup until the corresponding frame and nearest new
	// scope are active again.
	if activeFrame != key.background || activeScope != expectedScope {
		return nil, false
	}
	if key.background != nil && key.background.generation != key.backgroundGeneration {
		c.invalidateBackgroundGeneration(key.background, key.background.generation)
		return nil, false
	}
	// A Background snapshot is immutable only for one generation. Once the
	// active frame advances, old tiles cannot be reused and should not retain
	// cache slots or temporary-surface reservations until render shutdown.
	if key.background != nil {
		c.invalidateBackgroundGeneration(key.background, key.backgroundGeneration)
	}
	if c.entries == nil {
		c.entries = make(map[patternContextKey]patternContextEntry)
	}
	if entry, ok := c.entries[key]; ok {
		if entry.bounds != bounds {
			return nil, false
		}
		return entry.tile, true
	}
	if len(c.entries) >= maxPatternContextCacheEntries ||
		bounds.Max.X <= bounds.Min.X || bounds.Max.Y <= bounds.Min.Y {
		return nil, false
	}
	width := uint64(int64(bounds.Max.X)) - uint64(int64(bounds.Min.X))
	height := uint64(int64(bounds.Max.Y)) - uint64(int64(bounds.Min.Y))
	if width == 0 || height == 0 || width > uint64(maxPatternContextCachePixels) ||
		height > uint64(maxPatternContextCachePixels) || width > uint64(maxPatternContextCachePixels)/height {
		return nil, false
	}
	pixels := int(width * height)
	if pixels > maxPatternContextCachePixels-c.pixels {
		return nil, false
	}
	tile, release, err := budget.allocate(bounds)
	if err != nil {
		// A contextual Pattern is sampled from a paint callback, whose public
		// contract is to return a color rather than an error. Preserve the
		// concrete resource failure on the render budget so the enclosing
		// rasterizeFloatPaintWithError boundary can turn the transparent sample
		// back into the original error instead of silently accepting it.
		budget.patternContextFailureErr = err
		budget.patternContextFailureErrGeneration = budget.patternContextFailureGeneration + 1
		return nil, false
	}
	published := false
	defer func() {
		if published {
			return
		}
		release()
		// A builder can panic after a nested render publishes a newer
		// Background snapshot. Keep panic unwinding consistent with ordinary
		// failure and generation-mismatch returns: reclaim every older tile
		// and fast path before the caller recovers.
		if key.background != nil &&
			activeBackgroundFrame(budget) == key.background &&
			nearestBackgroundNewFrame(budget) == expectedScope &&
			key.background.generation != key.backgroundGeneration {
			c.invalidateBackgroundGeneration(key.background, key.background.generation)
		}
	}()
	if build != nil {
		if err := build(tile); err != nil {
			// Nested Pattern sampling reports a sentinel after recording its
			// underlying failure on the shared budget. Do not overwrite that
			// actionable cause with the sentinel; otherwise preserve the exact
			// error returned by this tile's builder (including pixel-budget
			// exhaustion) for the rasterization boundary to propagate.
			if !errors.Is(err, errNestedPatternBuildFailed) || budget.patternContextFailureErr == nil {
				budget.patternContextFailureErr = err
				budget.patternContextFailureErrGeneration = budget.patternContextFailureGeneration + 1
			}
			return nil, false
		}
		// A nested render may publish an accumulate contribution while this
		// tile is being rasterized. Do not publish pixels under the snapshot
		// generation captured before the build: the result may have observed
		// more than one Background version. The deferred release rolls back
		// the unpublished tile reservation, and the caller can retry using a
		// key for the now-current frame/generation.
		if activeBackgroundFrame(budget) != key.background ||
			nearestBackgroundNewFrame(budget) != expectedScope ||
			(key.background != nil && key.background.generation != key.backgroundGeneration) {
			return nil, false
		}
	}
	c.entries[key] = patternContextEntry{tile: tile, bounds: bounds, pixels: pixels, release: release}
	c.pixels += pixels
	published = true
	return tile, true
}

// invalidateBackgroundFrame releases cache entries whose key depends on a
// Background scope that has just ended. A Pattern fast path must not retain
// that scope (or its ancestor chain) beyond the scope's lifetime.
func (c *patternContextCache) invalidateBackgroundFrame(frame *backgroundContext) {
	if c == nil || frame == nil {
		return
	}
	for key, entry := range c.entries {
		if key.background != frame && key.backgroundScope != frame {
			continue
		}
		if os.Getenv("GO_SVG_PATTERN_TRACE_ID") != "" {
			fmt.Fprintf(os.Stderr, "[pattern-trace] cache-entry-invalidated-scope id=%s frame=%p background=%p scope=%p generation=%d tile=%p pixels=%d\n",
				key.definitionID, frame, key.background, key.backgroundScope, key.backgroundGeneration, entry.tile, entry.pixels)
		}
		if entry.release != nil {
			entry.release()
		}
		c.pixels -= entry.pixels
		delete(c.entries, key)
	}
	for pattern := range c.fastPatterns {
		if pattern == nil || pattern.lastContextCache != c ||
			(pattern.lastContextBackground != frame && pattern.lastContextBackgroundScope != frame) {
			continue
		}
		if os.Getenv("GO_SVG_PATTERN_TRACE_ID") != "" {
			fmt.Fprintf(os.Stderr, "[pattern-trace] cache-fastpath-invalidated id=%s frame=%p background=%p scope=%p tile=%p\n",
				pattern.definitionID, frame, pattern.lastContextBackground, pattern.lastContextBackgroundScope, pattern.lastContextTile)
		}
		pattern.lastContextTile = nil
		pattern.lastContextValid = false
		pattern.lastContextCache = nil
		pattern.lastContextBackground = nil
		pattern.lastContextBackgroundGeneration = 0
		pattern.lastContextBackgroundScope = nil
		delete(c.fastPatterns, pattern)
	}
}

// invalidateBackgroundGeneration releases entries built from older snapshots
// of the same Background frame. Fast-path references are cleared at the same
// time so a Pattern cannot retain a tile from an obsolete snapshot generation.
func (c *patternContextCache) invalidateBackgroundGeneration(frame *backgroundContext, generation uint64) {
	if c == nil || frame == nil {
		return
	}
	for key, entry := range c.entries {
		if key.background != frame || key.backgroundGeneration == generation {
			continue
		}
		if os.Getenv("GO_SVG_PATTERN_TRACE_ID") != "" {
			fmt.Fprintf(os.Stderr, "[pattern-trace] cache-entry-invalidated-generation id=%s frame=%p keyGeneration=%d currentGeneration=%d scope=%p tile=%p pixels=%d\n",
				key.definitionID, frame, key.backgroundGeneration, generation, key.backgroundScope, entry.tile, entry.pixels)
		}
		if entry.release != nil {
			entry.release()
		}
		c.pixels -= entry.pixels
		delete(c.entries, key)
	}
	for pattern := range c.fastPatterns {
		if pattern == nil || pattern.lastContextCache != c ||
			pattern.lastContextBackground != frame ||
			pattern.lastContextBackgroundGeneration == generation {
			continue
		}
		if os.Getenv("GO_SVG_PATTERN_TRACE_ID") != "" {
			fmt.Fprintf(os.Stderr, "[pattern-trace] cache-fastpath-invalidated-generation id=%s frame=%p oldGeneration=%d currentGeneration=%d scope=%p tile=%p\n",
				pattern.definitionID, frame, pattern.lastContextBackgroundGeneration, generation,
				pattern.lastContextBackgroundScope, pattern.lastContextTile)
		}
		pattern.lastContextTile = nil
		pattern.lastContextValid = false
		pattern.lastContextCache = nil
		pattern.lastContextBackground = nil
		pattern.lastContextBackgroundGeneration = 0
		pattern.lastContextBackgroundScope = nil
		delete(c.fastPatterns, pattern)
	}
}

func (c *patternContextCache) close() {
	if c == nil {
		return
	}
	// Pattern objects keep a fast-path reference to their last completed
	// contextual tile. Clear those references before releasing the render
	// cache so a long-lived Pattern cannot retain a closed render's image.
	for pattern := range c.fastPatterns {
		if pattern != nil && pattern.lastContextCache == c {
			pattern.lastContextTile = nil
			pattern.lastContextValid = false
			pattern.lastContextCache = nil
			pattern.lastContextBackground = nil
			pattern.lastContextBackgroundGeneration = 0
			pattern.lastContextBackgroundScope = nil
		}
	}
	for _, entry := range c.entries {
		if entry.release != nil {
			entry.release()
		}
	}
	c.entries = nil
	c.buildingDefinitions = nil
	c.fastPatterns = nil
	c.pixels = 0
}

// patternContextRasterBounds returns the clipped device-space pixel region
// needed to rasterize one target's Pattern content. All four corners are
// transformed so rotation and skew produce a conservative axis-aligned box.
func patternContextRasterBounds(bounds floatBounds, target matrix, clip image.Rectangle) (image.Rectangle, bool) {
	if !bounds.usable() || !target.finite() || clip.Empty() {
		return image.Rectangle{}, false
	}
	corners := [][2]float64{
		{bounds.minX, bounds.minY},
		{bounds.maxX, bounds.minY},
		{bounds.minX, bounds.maxY},
		{bounds.maxX, bounds.maxY},
	}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, corner := range corners {
		x, y := target.point(corner[0], corner[1])
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) {
			return image.Rectangle{}, false
		}
		minX, minY = math.Min(minX, x), math.Min(minY, y)
		maxX, maxY = math.Max(maxX, x), math.Max(maxY, y)
	}
	// Clamp before integer conversion to avoid overflow from off-canvas SVG
	// coordinates, including values close to the float64 range limit.
	minX = math.Max(minX, float64(clip.Min.X))
	minY = math.Max(minY, float64(clip.Min.Y))
	maxX = math.Min(maxX, float64(clip.Max.X))
	maxY = math.Min(maxY, float64(clip.Max.Y))
	if maxX <= minX || maxY <= minY {
		return image.Rectangle{}, false
	}
	rect := image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY))).Intersect(clip)
	if rect.Empty() {
		return image.Rectangle{}, false
	}
	return rect, true
}

type svgPattern struct {
	x, y, width, height float64
	scaleX, scaleY       float64
	units                string
	contentUnits         string
	transform            matrix
	opacity              float64
	tile                 *image.RGBA

	// Mixed patternUnits / patternContentUnits require a tile whose content
	// geometry is interpreted against the painted target's object bounds.
	contextual    bool
	definitionID  string
	content       []*svgNode
	contentStyle  svgStyle
	gradients     map[string]*svgGradient
	patterns      map[string]*svgPattern
	ids           map[string]*svgNode
	budget        *temporarySurfaceBudget

	lastContextBounds    floatBounds
	lastContextTransform matrix
	lastContextTile      *image.RGBA
	lastContextValid     bool
	lastContextViewport [4]float64
	lastContextCache     *patternContextCache
	lastContextBackground *backgroundContext
	lastContextBackgroundGeneration uint64
	lastContextBackgroundScope *backgroundContext
	lastContextStyleKey string

	// Percentage coordinates are resolved against the active viewport at
	// sampling time, not the root viewport used while indexing definitions.
	dynamicViewportCoordinates bool
	rawX, rawY, rawWidth, rawHeight string
	rawViewBox, rawPreserveAspectRatio string
	transformOrigin string
}

// contentTransformForRaster maps pattern child coordinates into a
// zero-based raster surface representing the device-space rectangle raster.
func (p *svgPattern) contentTransformForRaster(bounds floatBounds, target matrix, raster image.Rectangle) (matrix, bool) {
	if raster.Empty() {
		return matrix{}, false
	}
	mapped, ok := p.contentTransformForTarget(bounds, target)
	if !ok {
		return matrix{}, false
	}
	result, err := multiplyFiniteMatrices(matrix{a: 1, d: 1, e: -float64(raster.Min.X), f: -float64(raster.Min.Y)}, mapped)
	if err != nil {
		return matrix{}, false
	}
	return result, true
}

// contentTransformForTarget maps pattern child coordinates into output space.
// Tile placement (patternUnits and patternTransform) is deliberately handled
// by sampleWithBounds and is not folded into this content-coordinate mapping.
func (p *svgPattern) contentTransformForTarget(bounds floatBounds, target matrix) (matrix, bool) {
	if p == nil || !target.finite() {
		return matrix{}, false
	}
	switch p.contentUnits {
	case "userSpaceOnUse":
		return target, true
	case "objectBoundingBox":
		if !bounds.usable() || !finiteMatrixValue(bounds.width()) || !finiteMatrixValue(bounds.height()) {
			return matrix{}, false
		}
		objectBox := matrix{
			a: bounds.width(), d: bounds.height(),
			e: bounds.minX, f: bounds.minY,
		}
		mapped, err := multiplyFiniteMatrices(target, objectBox)
		if err != nil {
			return matrix{}, false
		}
		return mapped, true
	default:
		return matrix{}, false
	}
}

// contentTransformForTile maps pattern child coordinates into the tile's
// raster coordinate system. It deliberately cancels the target CTM in local
// coordinates, avoiding an inverse of a potentially ill-conditioned device
// transform. Tile placement and patternTransform remain sampling concerns.
// contentUserTransformForTile maps Pattern content user coordinates into the
// referencing element's device coordinate system. The raster transform used
// to draw the tile is not itself a user-space CTM: it terminates in the tile's
// pixel grid. Undo that pixel mapping, restore the Pattern tile coordinate
// frame, and then compose the referencing element CTM and patternTransform.
func (p *svgPattern) contentUserTransformForTile(bounds floatBounds, target matrix, tile image.Rectangle, rasterTransform matrix) (matrix, bool) {
	if p == nil || !target.finite() || tile.Dx() <= 0 || tile.Dy() <= 0 ||
		!rasterTransform.finite() || p.scaleX <= 0 || p.scaleY <= 0 {
		return matrix{}, false
	}
	tileUnits := identity()
	if p.units == "objectBoundingBox" {
		if !bounds.usable() { return matrix{}, false }
		tileUnits = matrix{a: bounds.width(), d: bounds.height(), e: bounds.minX, f: bounds.minY}
	} else if p.units != "userSpaceOnUse" {
		return matrix{}, false
	}
	pixelInverse := matrix{a:1/p.scaleX, d:1/p.scaleY, e:p.x, f:p.y}
	contentToTile, err := multiplyFiniteMatrices(pixelInverse, rasterTransform)
	if err != nil { return matrix{}, false }
	// Without viewBox, contentTransformForTile includes the inverse tile-unit
	// conversion. A viewBox transform instead maps directly into tile units.
	if trimPatternXMLWhitespace(p.rawViewBox) == "" {
		contentToTile, err = multiplyFiniteMatrices(tileUnits, contentToTile)
		if err != nil { return matrix{}, false }
	}
	// With userSpaceOnUse tile placement, nested userSpaceOnUse paint servers
	// stay in the referencing element's user coordinate system. The
	// patternContentUnits=objectBoundingBox mapping is used to rasterize child
	// geometry, but it must not redefine the user-space coordinate frame of a
	// nested paint server. A viewBox is different: it explicitly establishes
	// the Pattern content user coordinate system, so its mapping is retained.
	if trimPatternXMLWhitespace(p.rawViewBox) == "" &&
		p.units == "userSpaceOnUse" && p.contentUnits == "objectBoundingBox" {
		contentToTile = identity()
	}
	// Keep Pattern placement transforms out of the content user-space CTM.
	// They are applied when the paint server is sampled. A descendant <use>
	// must first advance the referencing element CTM, then the nested paint
	// server applies its own patternTransform; folding this Pattern's transform
	// in here would reverse that order (target * patternTransform * useTransform).
	contentToUser := contentToTile
	if trimPatternXMLWhitespace(p.rawViewBox) != "" {
		// A viewBox transform maps directly into tile units; restore the
		// tile-unit frame once. Without a viewBox, contentToTile already
		// contains that conversion.
		contentToUser, err = multiplyFiniteMatrices(tileUnits, contentToTile)
		if err != nil { return matrix{}, false }
	}
	result, err := multiplyFiniteMatrices(target, contentToUser)
	if err != nil || !result.finite() { return matrix{}, false }
	return result, true
}

func (p *svgPattern) contentTransformForTile(bounds floatBounds, target matrix) (matrix, bool) {
	if p == nil || !target.finite() ||
		!finiteMatrixValue(p.scaleX) || !finiteMatrixValue(p.scaleY) ||
		p.scaleX <= 0 || p.scaleY <= 0 ||
		!finiteMatrixValue(p.x) || !finiteMatrixValue(p.y) {
		return matrix{}, false
	}
	// Validate the same target-space composition used by the eventual
	// contextual renderer, including overflow in transformed target bounds.
	if _, ok := p.contentTransformForTarget(bounds, target); !ok {
		return matrix{}, false
	}
	tileUnits := identity()
	switch p.units {
	case "userSpaceOnUse":
	case "objectBoundingBox":
		if !bounds.usable() || !finiteMatrixValue(bounds.width()) || !finiteMatrixValue(bounds.height()) {
			return matrix{}, false
		}
		tileUnits = matrix{a: bounds.width(), d: bounds.height(), e: bounds.minX, f: bounds.minY}
	default:
		return matrix{}, false
	}
	contentUnits := identity()
	// Keep transform composition errors local to this mapping operation.
	var transformErr error
	switch p.contentUnits {
	case "userSpaceOnUse":
		// User-space Pattern content remains in the referencing element's
		// user coordinate system even when the tile itself uses
		// objectBoundingBox units. The inverse tile-unit mapping below converts
		// those absolute user coordinates into the canonical tile frame.
		// Translating by bounds.minX/minY here would incorrectly re-anchor
		// user-space content to the target box and can move it wholly outside
		// the tile when the tile has a non-zero or negative phase.
	case "objectBoundingBox":
		if !bounds.usable() || !finiteMatrixValue(bounds.width()) || !finiteMatrixValue(bounds.height()) {
			return matrix{}, false
		}
		contentUnits = matrix{a: bounds.width(), d: bounds.height(), e: bounds.minX, f: bounds.minY}
	default:
		return matrix{}, false
	}
	// When tile placement uses user coordinates but content coordinates
	// use the target's object bounding box, rasterize the first repeated tile
	// that intersects the target bounds. If the target begins before the
	// declared tile origin, that is the next cell (Ceil); otherwise it is the
	// cell containing the target minimum (Floor). Using either operation
	// unconditionally fails for targets on the opposite side of the phase,
	// especially when the target spans multiple tile periods.
	if p.units == "userSpaceOnUse" && p.contentUnits == "objectBoundingBox" {
		// patternTransform places the completed tile when the paint server is
		// sampled; it must not be inverted into the content raster. Content
		// coordinates are first mapped through the referencing object's box,
		// then the first intersecting tile origin is selected in that
		// untransformed user-space frame.
		cellIndex := func(minimum, origin, period float64) float64 {
			q := (minimum - origin) / period
			if q < 0 {
				return math.Ceil(q)
			}
			return math.Floor(q)
		}
		cellX := p.x + cellIndex(bounds.minX, p.x, p.width)*p.width
		cellY := p.y + cellIndex(bounds.minY, p.y, p.height)*p.height
		// If the target spans a complete tile period, anchoring the
		// object-box raster at the target minimum is required: choosing a
		// period boundary based only on the minimum would crop the
		// normalized object box to an unrelated partial tile.
		if bounds.width() >= p.width {
			cellX = bounds.minX
		}
		if bounds.height() >= p.height {
			cellY = bounds.minY
		}
		if !finiteMatrixValue(cellX) || !finiteMatrixValue(cellY) {
			return matrix{}, false
		}
		cellTranslation := matrix{a: 1, d: 1, e: -cellX, f: -cellY}
		contentUnits, transformErr = multiplyFiniteMatrices(cellTranslation, contentUnits)
		if transformErr != nil {
			return matrix{}, false
		}
	}
	var contentInTile matrix
	// PatternTransform changes where the completed tile is placed; it does
	// not change the coordinates used to rasterize that tile's children.
	// Applying its inverse here and then applying it again while sampling
	// transforms the content twice. This is especially visible for
	// objectBoundingBox, where the tile-unit conversion is non-commuting with
	// scale/translate and can move all child coverage outside the tile.
	inverseTileUnits, ok := tileUnits.inverse()
	if !ok {
		return matrix{}, false
	}
	mappedContent, mapErr := multiplyFiniteMatrices(inverseTileUnits, contentUnits)
	if mapErr != nil {
		return matrix{}, false
	}
	contentInTile = mappedContent
	// An objectBoundingBox tile is sampled from a canonical phase interval
	// [mod(x, width), mod(x, width)+width). When its content uses absolute
	// user-space coordinates, move those coordinates by the whole-period
	// difference between that canonical interval and the declared tile
	// interval before rasterizing. Without this normalization, content that
	// intersects the declared tile can be shifted into an adjacent tile cell
	// and disappear from the canonical raster (notably through Marker
	// context-fill/context-stroke and href-derived Patterns).
	if p.units == "objectBoundingBox" && p.contentUnits == "userSpaceOnUse" {
		phaseX := math.Mod(p.x, p.width)
		phaseY := math.Mod(p.y, p.height)
		if phaseX < 0 {
			phaseX += p.width
		}
		if phaseY < 0 {
			phaseY += p.height
		}
		canonicalShift := matrix{a: 1, d: 1, e: phaseX - p.x, f: phaseY - p.y}
		contentInTile, transformErr = multiplyFiniteMatrices(canonicalShift, contentInTile)
		if transformErr != nil {
			return matrix{}, false
		}
	}
	// For userSpaceOnUse tile and content units, child coordinates remain
	// in the referencing element's user coordinate system. The raster surface
	// represents the tile-local interval [p.x,p.x+width) x [p.y,p.y+height),
	// so translate those absolute content coordinates into the tile raster
	// before applying the pixel scale. This normalization depends on the
	// Pattern tile origin, never on the viewport's viewBox origin: the latter
	// changes the user-to-device transform but not the tile's local interval.
	// contentUserTransformForTile restores the tile origin when mapping the
	// completed tile back to user space.
	if p.units == "userSpaceOnUse" && p.contentUnits == "userSpaceOnUse" {
		tileOrigin := matrix{a: 1, d: 1, e: -p.x, f: -p.y}
		contentInTile, transformErr = multiplyFiniteMatrices(tileOrigin, contentInTile)
		if transformErr != nil {
			return matrix{}, false
		}
	}
	// The raster surface represents one canonical tile, not the tile's
	// absolute coordinate in the referencing user space. Normalize the
	// objectBoundingBox tile origin into its period before converting it to
	// pixels; origins separated by a whole period must produce identical
	// content rasters rather than shifting the raster by one full tile.
	pixelOffsetX, pixelOffsetY := 0.0, 0.0
	if p.units == "objectBoundingBox" {
		phaseX := math.Mod(p.x, p.width)
		phaseY := math.Mod(p.y, p.height)
		if phaseX < 0 { phaseX += p.width }
		if phaseY < 0 { phaseY += p.height }
		pixelOffsetX, pixelOffsetY = -phaseX*p.scaleX, -phaseY*p.scaleY
	}
	// UserSpaceOnUse tile content is rasterized in the tile-local
	// coordinate frame. Its x/y placement is applied when the completed tile
	// is sampled, so do not subtract the tile origin a second time here.
	pixelMapping := matrix{a: p.scaleX, d: p.scaleY, e: pixelOffsetX, f: pixelOffsetY}
	mapped, transformErr := multiplyFiniteMatrices(pixelMapping, contentInTile)
	if transformErr != nil {
		return matrix{}, false
	}
	return mapped, true
}

func trimPatternXMLWhitespace(raw string) string {
	return strings.Trim(raw, " \t\r\n")
}

func parsePatternCoordinate(raw string, fallback float64, units string) float64 {
	value, ok := parsePatternCoordinateStrict(raw, units)
	if !ok {
		return fallback
	}
	return value
}

// parsePatternCoordinateStrict accepts only the coordinate grammar appropriate
// to the selected pattern coordinate system. In particular, it never turns a
// malformed value into the caller's fallback (which could silently shift a
// tile to the origin).
func parsePatternCoordinateStrict(raw, units string) (float64, bool) {
	raw = trimPatternXMLWhitespace(raw)
	if raw == "" {
		return 0, false
	}
	percent := strings.HasSuffix(raw, "%")
	numeric := raw
	if percent {
		numeric = strings.TrimSuffix(raw, "%")
	}
	end := 0
	if end < len(numeric) && (numeric[end] == '+' || numeric[end] == '-') {
		end++
	}
	digits := 0
	for end < len(numeric) && numeric[end] >= '0' && numeric[end] <= '9' {
		end++
		digits++
	}
	if end < len(numeric) && numeric[end] == '.' {
		end++
		for end < len(numeric) && numeric[end] >= '0' && numeric[end] <= '9' {
			end++
			digits++
		}
	}
	if digits == 0 {
		return 0, false
	}
	if end < len(numeric) && (numeric[end] == 'e' || numeric[end] == 'E') {
		end++
		if end < len(numeric) && (numeric[end] == '+' || numeric[end] == '-') {
			end++
		}
		exponentStart := end
		for end < len(numeric) && numeric[end] >= '0' && numeric[end] <= '9' {
			end++
		}
		if end == exponentStart {
			return 0, false
		}
	}
	value, err := strconv.ParseFloat(numeric[:end], 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, false
	}
	unit := strings.ToLower(numeric[end:])
	if percent {
		if unit != "" || units != "objectBoundingBox" {
			return 0, false
		}
		value /= 100
	} else if units == "objectBoundingBox" {
		if unit != "" {
			return 0, false
		}
	} else if units == "userSpaceOnUse" {
		switch unit {
		case "", "px":
		case "in":
			value *= 96
		case "cm":
			value *= 96 / 2.54
		case "mm":
			value *= 96 / 25.4
		case "q":
			value *= 96 / 101.6
		case "pt":
			value *= 96 / 72
		case "pc":
			value *= 16
		default:
			return 0, false
		}
	} else {
		return 0, false
	}
	if math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, false
	}
	return value, true
}


// parsePatternCoordinateInViewport resolves percentages in the coordinate
// system selected by patternUnits. objectBoundingBox percentages are normalized
// fractions of the referencing object's box; userSpaceOnUse percentages are
// resolved against the active viewport's viewBox extent. The viewBox minimum
// is applied by the viewport transform, not added to the coordinate again.
func parsePatternCoordinateInViewport(raw, units string, extent float64) (float64, bool) {
	raw = trimPatternXMLWhitespace(raw)
	if strings.HasSuffix(raw, "%") {
		fraction, ok := parsePatternCoordinateStrict(raw, "objectBoundingBox")
		if !ok {
			return 0, false
		}
		switch units {
		case "objectBoundingBox":
			return fraction, true
		case "userSpaceOnUse":
			if extent <= 0 || math.IsNaN(extent) || math.IsInf(extent, 0) {
				return 0, false
			}
			value := fraction * extent
			if math.IsNaN(value) || math.IsInf(value, 0) {
				return 0, false
			}
			return value, true
		default:
			return 0, false
		}
	}
	return parsePatternCoordinateStrict(raw, units)
}

func hasPatternContentChildren(children []*svgNode) bool {
	for _, child := range children {
		switch child.name {
		case "title", "desc", "metadata":
			continue
		default:
			return true
		}
	}
	return false
}

// resolvePatternDefinition follows local href references with a strict depth
// bound. Missing template attributes inherit independently from the nearest
// valid definition; child content inherits only when the referencing Pattern
// has no non-descriptive children. An invalid, cyclic, or over-deep optional
// reference stops inheritance without discarding the current Pattern's own
// attributes or drawable content.
var patternTemplateAttributeNames = []string{
	"x", "y", "width", "height", "viewBox", "preserveAspectRatio",
	"patternTransform", "patternUnits", "patternContentUnits",
}

// patternNeedsTemplate reports whether this Pattern must consult its href
// template for missing template attributes or drawable child content.
func patternNeedsTemplate(node *svgNode) bool {
	if node == nil || node.name != "pattern" {
		return false
	}
	if !hasPatternContentChildren(node.children) {
		return true
	}
	for _, key := range patternTemplateAttributeNames {
		if _, exists := node.attrs[key]; !exists {
			return true
		}
	}
	return false
}

// patternHrefDependencyDepth returns the number of href edges followed while
// resolving this Pattern's optional template. The count is relative to the
// Pattern's own build entry, so callers can combine it with active <use> and
// nested paint-server references. Like the resolver, it stops at invalid,
// cyclic, or over-deep optional references; the current Pattern remains usable.
func patternHrefDependencyDepth(node *svgNode, ids map[string]*svgNode) int {
	seen := map[*svgNode]bool{node: true}
	depth := 0
	for current := node; patternNeedsTemplate(current); {
		href, hasHref := current.attrs["href"]
		if !hasHref {
			href = current.attrs["xlink:href"]
		}
		ref := svgNodeLocalFragmentReference(current, trimXMLURIWhitespace(href))
		if ref == "" {
			break
		}
		target := ids[ref]
		if target == nil || target.name != "pattern" || seen[target] {
			break
		}
		depth++
		// The resolver accepts at most maxSVGReferenceDepth Pattern nodes,
		// which corresponds to at most maxSVGReferenceDepth href edges only
		// when the final target is blocked. Preserve that blocked edge in the
		// summary so a caller cannot hide it behind a cache hit.
		if depth >= maxSVGReferenceDepth {
			break
		}
		current = target
	}
	return depth
}

func resolvePatternDefinition(node *svgNode, ids map[string]*svgNode, visiting map[string]bool) (*svgNode, bool) {
	if node == nil || node.name != "pattern" {
		return nil, false
	}
	id := node.attrs["id"]
	if id != "" {
		if visiting[id] || len(visiting) >= maxSVGReferenceDepth {
			return nil, false
		}
		visiting[id] = true
		defer delete(visiting, id)
	}

	href, hasHref := node.attrs["href"]
	if !hasHref {
		// SVG 2 href is authoritative whenever the attribute is present,
		// including an empty value. Only documents without an href attribute
		// use the legacy XLink spelling.
		href = node.attrs["xlink:href"]
	}
	href = trimXMLURIWhitespace(href)
	var inherited *svgNode
	// A self-contained Pattern does not depend on href, so an invalid or
	// cyclic optional reference must not disable its own content.
	needsTemplate := patternNeedsTemplate(node)
	if href != "" && needsTemplate {
		if ref := svgNodeLocalFragmentReference(node, href); ref != "" {
			if target := ids[ref]; target != nil && target.name == "pattern" {
				var resolved bool
				inherited, resolved = resolvePatternDefinition(target, ids, visiting)
				// This Pattern needs the referenced template to supply missing
				// tile geometry or content. If that dependency is cyclic or
				// exceeds the reference-depth limit, do not silently accept a
				// partially resolved Pattern with no usable template. A
				// self-contained Pattern never enters this branch, so an
				// optional bad href still cannot disable its own content.
				if !resolved {
					return nil, false
				}
			}
		}
	}

	resolved := &svgNode{name: "pattern", namespaceURI: node.namespaceURI, svgVersion: node.svgVersion, attrs: make(map[string]string), parent: node.parent}
	if inherited != nil {
		// SVG 2 Pattern templating copies only the attributes listed for
		// pattern[href]. Presentation attributes and style are not template
		// attributes: cloned content inherits from the referencing Pattern
		// host and its ancestors instead.
		for _, key := range patternTemplateAttributeNames {
			if value, exists := inherited.attrs[key]; exists {
				resolved.attrs[key] = value
			}
		}
	}
	for key, value := range node.attrs {
		resolved.attrs[key] = value
	}
	if hasPatternContentChildren(node.children) {
		resolved.children = node.children
	} else if inherited != nil {
		resolved.children = inherited.children
	} else {
		resolved.children = node.children
	}
	return resolved, true
}

// sample maps the output pixel back into the pattern coordinate system and
// repeats the pre-rasterized tile. objectBoundingBox patterns use the target
// geometry bounds supplied by the shared paint pipeline.
func (p *svgPattern) sample(x, y float64, bounds image.Rectangle, m matrix) color.Color {
	return p.sampleWithBounds(x, y, floatBounds{minX: float64(bounds.Min.X), minY: float64(bounds.Min.Y), maxX: float64(bounds.Max.X), maxY: float64(bounds.Max.Y), valid: true}, m)
}

// patternContextTileBounds validates floating-point raster dimensions before
// converting them to ints. This prevents overflowed or oversized Pattern
// geometry from relying on implementation-specific float-to-int conversion.
func patternContextTileBounds(width, height, scaleX, scaleY float64) (image.Rectangle, bool) {
	if !finiteMatrixValue(width) || !finiteMatrixValue(height) ||
		!finiteMatrixValue(scaleX) || !finiteMatrixValue(scaleY) ||
		width <= 0 || height <= 0 || scaleX <= 0 || scaleY <= 0 {
		return image.Rectangle{}, false
	}
	rasterWidth, rasterHeight := math.Ceil(width*scaleX), math.Ceil(height*scaleY)
	maxInt := float64(int(^uint(0) >> 1))
	if !finiteMatrixValue(rasterWidth) || !finiteMatrixValue(rasterHeight) ||
		rasterWidth < 1 || rasterHeight < 1 || rasterWidth > maxInt || rasterHeight > maxInt ||
		rasterWidth > float64(maxPatternContextCachePixels) ||
		rasterHeight > float64(maxPatternContextCachePixels) ||
		rasterWidth > float64(maxPatternContextCachePixels)/rasterHeight {
		return image.Rectangle{}, false
	}
	return image.Rect(0, 0, int(rasterWidth), int(rasterHeight)), true
}

func patternTraceMatchesID(p *svgPattern) bool {
	if p == nil || p.definitionID == "" {
		return false
	}
	raw := strings.TrimSpace(os.Getenv("GO_SVG_PATTERN_TRACE_ID"))
	if raw == "" {
		return false
	}
	// Nested contextual Pattern failures require observing both the outer
	// consumer and inner paint server in one run. Preserve the original
	// single-ID form while accepting a comma-separated set of exact IDs.
	for _, id := range strings.Split(raw, ",") {
		if strings.TrimSpace(id) == p.definitionID {
			return true
		}
	}
	return false
}

func patternTraceMatchesPoint(x, y float64) bool {
	raw := strings.TrimSpace(os.Getenv("GO_SVG_PATTERN_TRACE_POINT"))
	// An omitted point filter means trace every sample for the selected
	// Pattern ID. This is useful when callers' sample coordinates are not
	// the same as the output pixel coordinates used by a failing test.
	if raw == "" {
		return true
	}
	// Accept a semicolon-separated set of output-pixel coordinates so one
	// render can compare adjacent boundaries and multiple <use> instances.
	for _, point := range strings.Split(raw, ";") {
		parts := strings.Split(strings.TrimSpace(point), ",")
		if len(parts) != 2 {
			continue
		}
		traceX, errX := strconv.Atoi(strings.TrimSpace(parts[0]))
		traceY, errY := strconv.Atoi(strings.TrimSpace(parts[1]))
		if errX == nil && errY == nil && int(math.Floor(x)) == traceX && int(math.Floor(y)) == traceY {
			return true
		}
	}
	return false
}

func patternContextStyleKey(style *svgStyle) string {
	if style == nil { return "" }
	colorKey := func(value color.Color) string {
		if value == nil { return "nil" }
		c := color.NRGBAModel.Convert(value).(color.NRGBA)
		return fmt.Sprintf("%02x%02x%02x%02x", c.R, c.G, c.B, c.A)
	}
	matrixKey := func(m matrix) string {
		return fmt.Sprintf("%016x:%016x:%016x:%016x:%016x:%016x",
			math.Float64bits(m.a), math.Float64bits(m.b), math.Float64bits(m.c),
			math.Float64bits(m.d), math.Float64bits(m.e), math.Float64bits(m.f))
	}
	return strings.Join([]string{
		style.contextFillRef, colorKey(style.contextFill), fmt.Sprint(style.contextFillBounds.valid),
		matrixKey(style.contextFillBoundsMatrix()), matrixKey(style.contextFillTransform),
		matrixKey(style.contextFillUserTransform),
		style.contextStrokeRef, colorKey(style.contextStroke), fmt.Sprint(style.contextStrokeBounds.valid),
		matrixKey(style.contextStrokeBoundsMatrix()), matrixKey(style.contextStrokeTransform),
		matrixKey(style.contextStrokeUserTransform),
	}, "|")
}

// context bounds are encoded separately from matrices so distinct object-box
// frames cannot alias even when their paint-server transforms are identical.
func (s *svgStyle) contextFillBoundsMatrix() matrix {
	if s == nil { return matrix{} }
	b := s.contextFillBounds
	return matrix{a:b.minX,b:b.minY,c:b.maxX,d:b.maxY}
}
func (s *svgStyle) contextStrokeBoundsMatrix() matrix {
	if s == nil { return matrix{} }
	b := s.contextStrokeBounds
	return matrix{a:b.minX,b:b.minY,c:b.maxX,d:b.maxY}
}

func (p *svgPattern) contextualTile(bounds floatBounds, target matrix, contextStyles ...*svgStyle) *image.RGBA {
	// A completed failed build leaves its error tagged with the generation
	// produced by that failure so the paint-sampling boundary can propagate
	// it. Once the failure generation has been observed by the caller, that
	// error is historical: a later top-level build must not mistake it for a
	// new nested failure. Do not clear it while another Pattern is building,
	// because an enclosing tile still needs to observe nested failures.
	if p != nil && p.budget != nil {
		cache := p.budget.patternContexts
		if cache == nil || len(cache.buildingDefinitions) == 0 {
			// No Pattern builder remains to consume a pending failure. Any
			// error state belongs to a completed top-level attempt, even when
			// its reserved error generation is still ahead of the published
			// generation (for example, an allocation failure recorded while
			// unwinding a nested cache build). Retire it before starting an
			// independent retry; active enclosing builders still retain it.
			p.budget.patternContextFailureErr = nil
			p.budget.patternContextFailureErrGeneration = 0
		}
	}
	// Keep the two-argument internal/test call form compatible. Rendering
	// paths that carry context paint pass the captured style explicitly.
	var contextStyle *svgStyle
	if len(contextStyles) > 0 {
		contextStyle = contextStyles[0]
	}
	contextStyleKey := patternContextStyleKey(contextStyle)
	// A userSpaceOnUse Pattern with user-space content does not consume the
	// referencing geometry's object box. Degenerate geometry (for example a
	// horizontal stroked path) must not suppress an otherwise valid tile.
	// Keep a finite, valid cache frame even when that irrelevant box is empty.
	requiresObjectBounds := p != nil && (p.units == "objectBoundingBox" ||
		(p.contentUnits == "objectBoundingBox" && trimPatternXMLWhitespace(p.rawViewBox) == ""))
	if p != nil && !requiresObjectBounds && !bounds.usable() {
		if !bounds.valid || !bounds.finite() || bounds.maxX < bounds.minX || bounds.maxY < bounds.minY {
			bounds = floatBounds{valid: true}
		} else {
			bounds.valid = true
		}
	}
	if p == nil || !p.contextual || p.definitionID == "" || p.budget == nil ||
		(requiresObjectBounds && !bounds.usable()) || !bounds.valid || !bounds.finite() || !target.finite() {
		if patternTraceMatchesID(p) {
			fmt.Fprintf(os.Stderr, "[pattern-trace] contextual-rejected reason=invalid-context id=%s contextual=%t budget=%t bounds=%+v requiresObjectBounds=%t target=%+v\n",
				func() string { if p != nil { return p.definitionID }; return "" }(), p != nil && p.contextual,
				p != nil && p.budget != nil, bounds, requiresObjectBounds, target)
		}
		if p != nil && p.budget != nil {
			// Invalid tile context must not hide a simultaneous shared-depth
			// overflow. Preserve the structural cause before recording the
			// generic contextual paint failure.
			if activeSVGReferenceDepth(nil, nil, p.budget) >= maxSVGReferenceDepth {
				p.budget.notePatternContextDepthFailure()
			} else {
				p.budget.notePatternContextFailure()
			}
		}
		return nil
	}
	// The fast tile belongs to one render-scoped cache. Resolve that cache
	// before the shortcut so a tile released at render close cannot be reused
	// if this Pattern object is sampled again in a later render operation.
	cache := p.budget.patternContextCacheForRender()
	if cache == nil {
		p.budget.notePatternContextFailure()
		return nil
	}
	viewportContext := [4]float64{p.budget.viewportOriginX, p.budget.viewportOriginY, p.budget.viewportWidth, p.budget.viewportHeight}
	backgroundFrame := activeBackgroundFrame(p.budget)
	backgroundScope := nearestBackgroundNewFrame(p.budget)
	var backgroundGeneration uint64
	if backgroundFrame != nil { backgroundGeneration = backgroundFrame.generation }
	if !p.dynamicViewportCoordinates && p.lastContextValid && p.lastContextCache == cache && p.lastContextBounds == bounds && p.lastContextTransform == target && p.lastContextViewport == viewportContext && p.lastContextBackground == backgroundFrame && p.lastContextBackgroundGeneration == backgroundGeneration && p.lastContextBackgroundScope == backgroundScope && p.lastContextStyleKey == contextStyleKey {
		return p.lastContextTile
	}
	// A definition-level guard is required in addition to cache-key lookup:
	// recursive paint-server references can change target bounds on each
	// nested render and would otherwise evade an exact-context-key cycle check.
	if cache.buildingDefinitions == nil {
		cache.buildingDefinitions = make(map[string]bool)
	}
	// Cycle detection alone does not bound an acyclic chain in which each
	// Pattern references a different nested Pattern. Apply the same document
	// reference-depth limit to the active paint-server build stack.
	if cache.buildingDefinitions[p.definitionID] {
		// During a real nested tile build, a recursive reference invalidates
		// every enclosing tile on this dependency path. Advance the failure
		// generation so those builders roll back their unpublished results.
		// A standalone guard lookup has no enclosing tile to invalidate and
		// remains a transparent sample without poisoning a later retry.
		if p.budget.activeReferenceScopes > 0 {
			p.budget.notePatternContextFailure()
		}
		return nil
	}
	if activeSVGReferenceDepth(nil, nil, p.budget) >= maxSVGReferenceDepth {
		p.budget.notePatternContextDepthFailure()
		return nil
	}
	// Raster scale is measured in pixels per Pattern coordinate unit.
	// For objectBoundingBox tile units, one Pattern unit spans the target's
	// user-space bounding-box dimension; retain the same pixel density as a
	// userSpaceOnUse tile rather than rasterizing the normalized tile at only
	// four pixels per normalized unit.
	rasterScaleX, rasterScaleY := p.scaleX, p.scaleY
	if p.units == "objectBoundingBox" {
		rasterScaleX *= bounds.width()
		rasterScaleY *= bounds.height()
	}
	if !finiteMatrixValue(rasterScaleX) || !finiteMatrixValue(rasterScaleY) ||
		rasterScaleX <= 0 || rasterScaleY <= 0 {
		p.budget.notePatternContextFailure()
		return nil
	}
	rasterPattern := *p
	rasterPattern.scaleX, rasterPattern.scaleY = rasterScaleX, rasterScaleY
	tileBounds, validTileBounds := patternContextTileBounds(p.width, p.height, rasterScaleX, rasterScaleY)
	if !validTileBounds {
		p.budget.notePatternContextFailure()
		return nil
	}
	key, ok := newPatternContextKey(p.definitionID+"|context|"+contextStyleKey, bounds, target, p.budget, rasterScaleX, rasterScaleY)
	if !ok {
		if patternTraceMatchesID(&rasterPattern) {
			fmt.Fprintf(os.Stderr, "[pattern-trace] contextual-key-failed id=%s bounds=%+v target=%+v viewport=(%.9g,%.9g origin=%.9g,%.9g) resolved=(%.9g,%.9g,%.9g,%.9g) tileBounds=%v failureGeneration=%d\n",
				rasterPattern.definitionID, bounds, target,
				p.budget.viewportWidth, p.budget.viewportHeight, p.budget.viewportOriginX, p.budget.viewportOriginY,
				rasterPattern.x, rasterPattern.y, rasterPattern.width, rasterPattern.height,
				tileBounds, p.budget.patternContextFailureGeneration)
		}
		// Failed builds are not stable cache results: the same definition and
		// target may be retried after a transient resource or child-render error.
		p.lastContextTile = nil
		p.lastContextValid = false
		p.budget.notePatternContextFailure()
		return nil
	}
	cache.buildingDefinitions[p.definitionID] = true
	p.budget.activeReferenceScopes++
	defer func() {
		delete(cache.buildingDefinitions, p.definitionID)
		p.budget.activeReferenceScopes--
	}()
	tile, ok := cache.getOrBuild(key, tileBounds, p.budget, func(dst *image.RGBA) error {
		var transform matrix
		var valid bool
		if trimPatternXMLWhitespace(p.rawViewBox) != "" {
			transform, valid = patternViewBoxTransform(p.rawViewBox, p.rawPreserveAspectRatio, dst.Bounds().Dx(), dst.Bounds().Dy())
		} else {
			transform, valid = rasterPattern.contentTransformForTile(bounds, target)
		}
		if !valid {
			return ErrTemporaryPixelLimit
		}
		if patternTraceMatchesID(&rasterPattern) {
			fmt.Fprintf(os.Stderr, "[pattern-trace] build id=%s units=%s contentUnits=%s raw=(%q,%q,%q,%q) resolved=(%.9g,%.9g,%.9g,%.9g) viewport=(%.9g,%.9g,%.9g,%.9g) bounds=%+v target=%+v rasterScale=(%.9g,%.9g) tileBounds=%v contentTransform=%+v patternTransform=%+v\n",
				rasterPattern.definitionID, rasterPattern.units, rasterPattern.contentUnits,
				rasterPattern.rawX, rasterPattern.rawY, rasterPattern.rawWidth, rasterPattern.rawHeight,
				rasterPattern.x, rasterPattern.y, rasterPattern.width, rasterPattern.height,
				rasterPattern.budget.viewportOriginX, rasterPattern.budget.viewportOriginY,
				rasterPattern.budget.viewportWidth, rasterPattern.budget.viewportHeight,
				bounds, target, rasterScaleX, rasterScaleY, tileBounds, transform, rasterPattern.transform)
		}
		base := p.contentStyle
		base.patternContentContext = true
		if contextStyle != nil {
			base.contextFill, base.contextFillRef = contextStyle.contextFill, contextStyle.contextFillRef
			base.contextFillBounds, base.contextFillTransform, base.contextFillUserTransform = contextStyle.contextFillBounds, contextStyle.contextFillTransform, contextStyle.contextFillUserTransform
			base.contextStroke, base.contextStrokeRef = contextStyle.contextStroke, contextStyle.contextStrokeRef
			base.contextStrokeBounds, base.contextStrokeTransform, base.contextStrokeUserTransform = contextStyle.contextStrokeBounds, contextStyle.contextStrokeTransform, contextStyle.contextStrokeUserTransform
		}
		// Pattern child geometry is rasterized in dst's tile-pixel space,
		// but nested userSpaceOnUse and context paints remain anchored to the
		// referencing element's document user space. Keep the two mappings
		// separate: paintUserTransform maps child user coordinates to document
		// device coordinates, while paintUserSampleTransform converts the
		// rasterizer's tile-pixel sample back to that same device space.
		paintUserTransform, paintTransformValid := rasterPattern.contentUserTransformForTile(bounds, target, dst.Bounds(), transform)
		if !paintTransformValid {
			return ErrTemporaryPixelLimit
		}
		inverseRasterTransform, invertible := transform.inverse()
		if !invertible {
			return ErrTemporaryPixelLimit
		}
		paintUserSampleTransform, sampleTransformErr := multiplyFiniteMatrices(paintUserTransform, inverseRasterTransform)
		if sampleTransformErr != nil {
			return fmt.Errorf("%w: %v", ErrUnsupportedTransform, sampleTransformErr)
		}
		// For userSpaceOnUse tile placement with objectBoundingBox content
		// units and no viewBox, the child geometry raster transform includes
		// the target-bounds scale. That scale is correct for coverage, but it
		// is not part of the coordinate system used by nested userSpaceOnUse
		// paint servers. Their sample coordinates come from the Pattern tile
		// pixel grid itself (tile origin + pixel/scale), not from inverting the
		// object-box geometry transform. Undoing inverseRasterTransform here
		// would compress device-space sample coordinates into [0,1] and make
		// a nested Pattern repeat appear solid across each outer tile.
		if trimPatternXMLWhitespace(p.rawViewBox) == "" &&
			p.units == "userSpaceOnUse" && p.contentUnits == "objectBoundingBox" {
			pixelToTile := matrix{a: 1 / rasterScaleX, d: 1 / rasterScaleY, e: p.x, f: p.y}
			paintUserSampleTransform, sampleTransformErr = multiplyFiniteMatrices(paintUserTransform, pixelToTile)
			if sampleTransformErr != nil {
				return fmt.Errorf("%w: %v", ErrUnsupportedTransform, sampleTransformErr)
			}
		}
		if patternTraceMatchesID(&rasterPattern) {
			fmt.Fprintf(os.Stderr, "[pattern-trace] content-map id=%s target=%+v bounds=%+v raster=%v contentTransform=%+v paintUserTransform=%+v inverseRaster=%+v paintUserSampleTransform=%+v\n",
				rasterPattern.definitionID, target, bounds, dst.Bounds(), transform, paintUserTransform, inverseRasterTransform, paintUserSampleTransform)
		}
		base.paintUserTransform = paintUserTransform
		base.paintUserTransformSet = true
		// A nested userSpaceOnUse paint server consumes the actual user-space
		// bounds of its referencing child. When this Pattern's content uses
		// objectBoundingBox, the child geometry is normalized for rasterization;
		// restore the referencing target's object-box mapping for paint bounds.
		paintUserBoundsTransform := paintUserTransform
		if trimPatternXMLWhitespace(p.rawViewBox) == "" && p.contentUnits == "objectBoundingBox" {
			if !bounds.usable() {
				return ErrTemporaryPixelLimit
			}
			objectBox := matrix{a: bounds.width(), d: bounds.height(), e: bounds.minX, f: bounds.minY}
			paintUserBoundsTransform, sampleTransformErr = multiplyFiniteMatrices(target, objectBox)
			if sampleTransformErr != nil {
				return fmt.Errorf("%w: %v", ErrUnsupportedTransform, sampleTransformErr)
			}
		}
		base.paintUserBoundsTransform = paintUserBoundsTransform
		base.paintUserBoundsTransformSet = true
		base.paintUserSampleTransform = paintUserSampleTransform
		base.paintUserSampleTransformSet = true
		// Pattern content has its own percentage-length viewport. A viewBox
		// establishes that viewport directly; otherwise objectBoundingBox
		// content is expressed in the normalized 1×1 target coordinate space.
		// Reusing the document/ancestor viewport here makes percentage child
		// geometry depend on how many nested SVG viewports surround the target,
		// even though contentTransformForTile already maps normalized content
		// coordinates into the target box.
		restoreContentViewport := func() {}
		if rawViewBox := trimPatternXMLWhitespace(p.rawViewBox); rawViewBox != "" {
			viewX, viewY, viewWidth, viewHeight, present, viewErr := parseViewBox(rawViewBox)
			if viewErr != nil {
				return viewErr
			}
			if present && viewWidth > 0 && viewHeight > 0 {
				restoreContentViewport = p.budget.pushViewport(viewWidth, viewHeight, viewX, viewY)
			}
		} else if p.contentUnits == "objectBoundingBox" {
			// objectBoundingBox content coordinates are normalized to the
			// complete target bounds, independently of the repeating tile size.
			restoreContentViewport = p.budget.pushViewport(1, 1, 0, 0)
		}
		defer restoreContentViewport()
		if patternTraceMatchesID(&rasterPattern) {
			fmt.Fprintf(os.Stderr, "[pattern-trace] content-viewport id=%s viewBox=%q clip=%q activeViewport=(%.9g,%.9g origin=%.9g,%.9g)\n",
				rasterPattern.definitionID, rasterPattern.rawViewBox, rasterPattern.contentStyle.clip,
				p.budget.viewportWidth, p.budget.viewportHeight, p.budget.viewportOriginX, p.budget.viewportOriginY)
		}
		useStack := make(map[string]bool)
		failureGeneration := p.budget.patternContextFailureGeneration
		for _, child := range p.content {
			if err := renderNode(dst, child, base, transform, p.gradients, p.patterns, p.ids, useStack, make(map[string]bool), p.budget); err != nil {
				return err
			}
			// Paint sampling reports a failed nested Pattern as transparent.
			// Without this generation check, renderNode would treat that as a
			// successful child and publish an incomplete outer tile.
			if p.budget.patternContextFailureGeneration != failureGeneration {
				return errNestedPatternBuildFailed
			}
		}
		applyPatternClipRect(dst, p.ids[p.definitionID], p.contentStyle.clip, transform, p.width, p.height, p.contentStyle.fontSize, p.contentStyle.xHeight)
		if patternTraceMatchesID(&rasterPattern) {
			paintedPixels := 0
			alphaBounds := image.Rectangle{}
			for py := dst.Bounds().Min.Y; py < dst.Bounds().Max.Y; py++ {
				for px := dst.Bounds().Min.X; px < dst.Bounds().Max.X; px++ {
					if dst.RGBAAt(px, py).A == 0 {
						continue
					}
					paintedPixels++
					point := image.Rect(px, py, px+1, py+1)
					if alphaBounds.Empty() {
						alphaBounds = point
					} else {
						alphaBounds = alphaBounds.Union(point)
					}
				}
			}
			fmt.Fprintf(os.Stderr, "[pattern-trace] content-complete id=%s clip=%q tile=%v paintedPixels=%d alphaBounds=%v\n",
				rasterPattern.definitionID, p.contentStyle.clip, dst.Bounds(), paintedPixels, alphaBounds)
		}
		return nil
	})
	if !ok {
		if patternTraceMatchesID(&rasterPattern) {
			fmt.Fprintf(os.Stderr, "[pattern-trace] contextual-build-failed id=%s bounds=%+v target=%+v viewport=(%.9g,%.9g origin=%.9g,%.9g) resolved=(%.9g,%.9g,%.9g,%.9g) tileBounds=%v failureGeneration=%d failure=%v\n",
				rasterPattern.definitionID, bounds, target,
				p.budget.viewportWidth, p.budget.viewportHeight, p.budget.viewportOriginX, p.budget.viewportOriginY,
				rasterPattern.x, rasterPattern.y, rasterPattern.width, rasterPattern.height,
				tileBounds, p.budget.patternContextFailureGeneration, p.budget.patternContextFailureErr)
		}
		// Failed builds are not stable cache results: the same definition and
		// target may be retried after a transient resource or child-render error.
		p.lastContextTile = nil
		p.lastContextValid = false
		p.budget.notePatternContextFailure()
		return nil
	}
	if cache.fastPatterns == nil {
		cache.fastPatterns = make(map[*svgPattern]struct{})
	}
	cache.fastPatterns[p] = struct{}{}
	if os.Getenv("GO_SVG_PATTERN_TRACE_ID") != "" && p.lastContextValid &&
		(p.lastContextBackground != backgroundFrame || p.lastContextBackgroundScope != backgroundScope) {
		fmt.Fprintf(os.Stderr, "[pattern-trace] cache-fastpath-switch id=%s oldBackground=%p oldScope=%p oldTile=%p newBackground=%p newScope=%p newTile=%p\n",
			p.definitionID, p.lastContextBackground, p.lastContextBackgroundScope, p.lastContextTile,
			backgroundFrame, backgroundScope, tile)
	}
	p.lastContextBounds = bounds
	p.lastContextTransform = target
	p.lastContextTile = tile
	p.lastContextValid = true
	p.lastContextViewport = viewportContext
	p.lastContextCache = cache
	p.lastContextBackground = backgroundFrame
	p.lastContextBackgroundGeneration = backgroundGeneration
	p.lastContextBackgroundScope = backgroundScope
	p.lastContextStyleKey = contextStyleKey
	return tile
}

func (p *svgPattern) sampleWithBounds(x, y float64, bounds floatBounds, m matrix) color.Color {
	return p.sampleWithContext(x, y, bounds, m, nil)
}

func (p *svgPattern) sampleWithContext(x, y float64, bounds floatBounds, m matrix, contextStyle *svgStyle) color.Color {
	if p == nil {
		return nil
	}
	fail := func() color.Color {
		if p.contextual && p.budget != nil {
			p.budget.notePatternContextFailure()
		}
		return nil
	}
	tracePoint := patternTraceMatchesID(p) && patternTraceMatchesPoint(x, y)
	active := p
	if p.dynamicViewportCoordinates {
		if p.budget == nil {
			if tracePoint {
				fmt.Fprintf(os.Stderr, "[pattern-trace] resolve id=%s point=(%.9g,%.9g) failed=missing-budget raw=(%q,%q,%q,%q)\n",
					p.definitionID, x, y, p.rawX, p.rawY, p.rawWidth, p.rawHeight)
			}
			return fail()
		}
		viewportWidth, viewportHeight := p.budget.viewportWidth, p.budget.viewportHeight
		// A context paint crosses the Marker boundary. Its percentage tile
		// coordinates belong to the host's viewport, even while the Marker
		// children are being rasterized in a smaller Marker viewport.
		if contextStyle != nil && contextStyle.contextPaintViewportSet {
			viewportWidth = contextStyle.contextPaintViewportWidth
			viewportHeight = contextStyle.contextPaintViewportHeight
		}
		patternX, xOK := parsePatternCoordinateInViewport(p.rawX, p.units, viewportWidth)
		patternY, yOK := parsePatternCoordinateInViewport(p.rawY, p.units, viewportHeight)
		w, wOK := parsePatternCoordinateInViewport(p.rawWidth, p.units, viewportWidth)
		h, hOK := parsePatternCoordinateInViewport(p.rawHeight, p.units, viewportHeight)
		// SVG length-percentage coordinates are resolved from the active
		// user coordinate system's zero point. A non-zero viewBox minimum is
		// applied by the viewport-to-device transform; adding it here would
		// count the viewBox translation twice. Transform-origin resolution
		// independently uses the active viewport stored in the shared budget.
		if !xOK && trimPatternXMLWhitespace(p.rawX) == "" { patternX, xOK = 0, true }
		if !yOK && trimPatternXMLWhitespace(p.rawY) == "" { patternY, yOK = 0, true }
		if tracePoint {
			fmt.Fprintf(os.Stderr, "[pattern-trace] resolve id=%s point=(%.9g,%.9g) viewport=(%.9g,%.9g origin=%.9g,%.9g) contextPaintViewport=%t raw=(%q,%q,%q,%q) parsed=(%.9g,%.9g,%.9g,%.9g) valid=(%t,%t,%t,%t)\n",
				p.definitionID, x, y, viewportWidth, viewportHeight, p.budget.viewportOriginX, p.budget.viewportOriginY,
				contextStyle != nil && contextStyle.contextPaintViewportSet,
				p.rawX, p.rawY, p.rawWidth, p.rawHeight, patternX, patternY, w, h, xOK, yOK, wOK, hOK)
		}
		if !xOK || !yOK || !wOK || !hOK || w <= 0 || h <= 0 || w > 128 || h > 128 ||
			math.Abs(patternX) > 1e6 || math.Abs(patternY) > 1e6 {
			if tracePoint {
				fmt.Fprintln(os.Stderr, "[pattern-trace] resolve rejected=invalid-coordinate-or-size")
			}
			return fail()
		}
		pw, ph := int(math.Ceil(w*4)), int(math.Ceil(h*4))
		if pw < 1 || ph < 1 || pw > 512 || ph > 512 || pw > (1<<20)/ph {
			if tracePoint {
				fmt.Fprintf(os.Stderr, "[pattern-trace] resolve rejected=raster-size pixelSize=(%d,%d)\n", pw, ph)
			}
			return fail()
		}
		resolved := *p
		resolved.x, resolved.y, resolved.width, resolved.height = patternX, patternY, w, h
		resolved.scaleX, resolved.scaleY = float64(pw)/w, float64(ph)/h
		active = &resolved
	}
	if active.width <= 0 || active.height <= 0 {
		return fail()
	}
	p = active
	if p.units != "userSpaceOnUse" && p.units != "objectBoundingBox" {
		return fail()
	}
	// CSS Transforms §6 makes the Pattern reference box depend on
	// patternUnits. For objectBoundingBox it is the referencing object's
	// bounds; for userSpaceOnUse it is the active SVG viewport (the same
	// coordinate space used for percentage Pattern coordinates). The Pattern
	// itself has no geometry box.
	originReference := bounds
	if p.units == "userSpaceOnUse" && p.budget != nil &&
		finiteMatrixValue(p.budget.viewportWidth) && p.budget.viewportWidth > 0 &&
		finiteMatrixValue(p.budget.viewportHeight) && p.budget.viewportHeight > 0 &&
		finiteMatrixValue(p.budget.viewportOriginX) && finiteMatrixValue(p.budget.viewportOriginY) {
		originReference = floatBounds{
			minX: p.budget.viewportOriginX, minY: p.budget.viewportOriginY,
			maxX: p.budget.viewportOriginX + p.budget.viewportWidth,
			maxY: p.budget.viewportOriginY + p.budget.viewportHeight, valid: true,
		}
	}
	originX, originY, originErr := parseTransformOrigin(p.transformOrigin, originReference,
		p.contentStyle.fontSize, p.contentStyle.rootFontSize)
	if originErr != nil {
		originX, originY = originReference.minX, originReference.minY
	}
	local := p.transform
	if p.units == "objectBoundingBox" {
		if !bounds.usable() { return fail() }
		// The object-box conversion maps normalized Pattern coordinates into
		// the referencing element's user space. transform-origin is resolved
		// in that user-space reference box, so convert it back to normalized
		// Pattern coordinates before wrapping patternTransform. Wrapping the
		// already object-box-mapped matrix would apply a user-space origin to
		// normalized input coordinates (and shift every tile when bounds.min
		// is non-zero).
		originX = (originX - bounds.minX) / bounds.width()
		originY = (originY - bounds.minY) / bounds.height()
		local, originErr = composeTransformOrigin(local, originX, originY)
		if originErr != nil { return fail() }
		objectBox := matrix{a: bounds.width(), d: bounds.height(), e: bounds.minX, f: bounds.minY}
		local, originErr = multiplyFiniteMatrices(objectBox, local)
	} else {
		local, originErr = composeTransformOrigin(local, originX, originY)
	}
	if originErr != nil { return fail() }
	base, originErr := multiplyFiniteMatrices(m, local)
	if originErr != nil || !base.finite() { return fail() }
	inv, ok := base.inverse()
	if !ok {
		return fail()
	}
	tile := p.tile
	if p.contextual {
		tile = p.contextualTile(bounds, m, contextStyle)
	}
	if tile == nil {
		if tracePoint {
			fmt.Fprintf(os.Stderr, "[pattern-trace] sample id=%s point=(%.9g,%.9g) tile=nil bounds=%+v target=%+v local=%+v base=%+v inverse=%+v\n",
				p.definitionID, x, y, bounds, m, local, base, inv)
		}
		return nil
	}
	lx, ly := inv.point(x, y)
	if !finiteMatrixValue(lx) || !finiteMatrixValue(ly) { return nil }
	inverseLX, inverseLY := lx, ly
	percentageX := p.dynamicViewportCoordinates && strings.HasSuffix(trimPatternXMLWhitespace(p.rawX), "%")
	percentageY := p.dynamicViewportCoordinates && strings.HasSuffix(trimPatternXMLWhitespace(p.rawY), "%")
	// Percentage lengths determine the Pattern tile origin and size from the
	// active viewport dimensions, but the resulting coordinates still belong
	// to the SVG user coordinate system. The inverse paint transform already
	// returns a point in that user coordinate system, including a non-zero
	// viewBox minimum. Subtracting viewportOrigin here would apply the
	// viewBox translation twice and move the sample into a different tile.
	// Keep the per-axis percentage flags in the trace to show which resolved
	// tile coordinates are viewport-relative lengths; they do not rebase the
	// inverse-mapped sample point.
	// Reduce the tile origin to its canonical phase before sampling. Besides
	// avoiding large-coordinate precision loss, this makes origins separated
	// by an integral number of periods follow the exact same pixel path.
	phaseX := math.Mod(p.x, p.width)
	phaseY := math.Mod(p.y, p.height)
	if phaseX < 0 { phaseX += p.width }
	if phaseY < 0 { phaseY += p.height }
	tx := math.Mod(lx-phaseX, p.width)
	ty := math.Mod(ly-phaseY, p.height)
	if tx < 0 { tx += p.width }
	if ty < 0 { ty += p.height }
	sampleScaleX, sampleScaleY := p.scaleX, p.scaleY
	if p.contextual && p.units == "objectBoundingBox" {
		if !bounds.usable() {
			return nil
		}
		sampleScaleX *= bounds.width()
		sampleScaleY *= bounds.height()
	}
	px := int(math.Floor(tx * sampleScaleX))
	py := int(math.Floor(ty * sampleScaleY))
	if tracePoint {
		var sampled color.Color
		if image.Pt(px, py).In(tile.Bounds()) {
			sampled = tile.At(px, py)
		}
		fmt.Fprintf(os.Stderr, "[pattern-trace] sample id=%s point=(%.9g,%.9g) bounds=%+v target=%+v local=%+v base=%+v inverse=%+v viewport=(%.9g,%.9g origin=%.9g,%.9g) dynamic=%t raw=(%q,%q) percentageCoordinates=(%t,%t) inversePoint=(%.9g,%.9g) localPoint=(%.9g,%.9g) phase=(%.9g,%.9g) tilePoint=(%.9g,%.9g) sampleScale=(%.9g,%.9g) pixel=(%d,%d) tileBounds=%v pixelColor=%v opacity=%.9g\n",
			p.definitionID, x, y, bounds, m, local, base, inv,
			p.budget.viewportWidth, p.budget.viewportHeight, p.budget.viewportOriginX, p.budget.viewportOriginY,
			p.dynamicViewportCoordinates, p.rawX, p.rawY, percentageX, percentageY, inverseLX, inverseLY, lx, ly, phaseX, phaseY, tx, ty,
			sampleScaleX, sampleScaleY, px, py, tile.Bounds(), sampled, p.opacity)
	}
	if !image.Pt(px, py).In(tile.Bounds()) {
		return nil
	}
	return withOpacity(tile.At(px, py), p.opacity)
}


func isPatternXMLWhitespace(r rune) bool {
	return r == ' ' || r == '\t' || r == '\r' || r == '\n'
}

func splitPatternXMLWhitespace(raw string) []string {
	return strings.FieldsFunc(raw, isPatternXMLWhitespace)
}

func parsePatternPreserveAspectRatio(raw string) (string, string) {
	const defaultAlign, defaultMode = "xMidYMid", "meet"
	fields := splitPatternXMLWhitespace(raw)
	if len(fields) == 0 || len(fields) > 2 {
		return defaultAlign, defaultMode
	}
	align := fields[0]
	switch align {
	case "none", "xMinYMin", "xMidYMin", "xMaxYMin",
		"xMinYMid", "xMidYMid", "xMaxYMid",
		"xMinYMax", "xMidYMax", "xMaxYMax":
	default:
		return defaultAlign, defaultMode
	}
	if align == "none" {
		// SVG 2 permits the optional meetOrSlice token syntactically, but
		// it has no effect when align is none. An unknown token makes the
		// whole attribute invalid and therefore uses its initial value.
		if len(fields) == 1 || fields[1] == "meet" || fields[1] == "slice" {
			return align, defaultMode
		}
		return defaultAlign, defaultMode
	}
	if len(fields) == 1 {
		return align, defaultMode
	}
	if fields[1] != "meet" && fields[1] != "slice" {
		return defaultAlign, defaultMode
	}
	return align, fields[1]
}

func parsePatternViewBoxNumbers(raw string) ([4]float64, bool) {
	var values [4]float64
	i := 0
	for n := range values {
		for i < len(raw) && isPatternXMLWhitespace(rune(raw[i])) {
			i++
		}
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
			return [4]float64{}, false
		}
		if i < len(raw) && (raw[i] == 'e' || raw[i] == 'E') {
			i++
			if i < len(raw) && (raw[i] == '+' || raw[i] == '-') {
				i++
			}
			exponentDigits := 0
			for i < len(raw) && raw[i] >= '0' && raw[i] <= '9' {
				i++
				exponentDigits++
			}
			if exponentDigits == 0 {
				return [4]float64{}, false
			}
		}
		value, err := strconv.ParseFloat(raw[start:i], 64)
		if err != nil || !finiteMatrixValue(value) {
			return [4]float64{}, false
		}
		values[n] = value
		if n == len(values)-1 {
			for i < len(raw) && isPatternXMLWhitespace(rune(raw[i])) {
				i++
			}
			return values, i == len(raw)
		}

		hadWhitespace := false
		for i < len(raw) && isPatternXMLWhitespace(rune(raw[i])) {
			i++
			hadWhitespace = true
		}
		if i < len(raw) && raw[i] == ',' {
			i++
			for i < len(raw) && isPatternXMLWhitespace(rune(raw[i])) {
				i++
			}
			if i == len(raw) || raw[i] == ',' {
				return [4]float64{}, false
			}
		} else if !hadWhitespace && i < len(raw) && raw[i] != '+' && raw[i] != '-' {
			return [4]float64{}, false
		}
	}
	return values, true
}

func patternViewBoxTransform(rawViewBox, rawPAR string, width, height int) (matrix, bool) {
	values, ok := parsePatternViewBoxNumbers(rawViewBox)
	if !ok {
		return matrix{}, false
	}
	vx, vy, vw, vh := values[0], values[1], values[2], values[3]
	if math.IsNaN(vx) || math.IsNaN(vy) || math.IsNaN(vw) || math.IsNaN(vh) ||
		math.IsInf(vx, 0) || math.IsInf(vy, 0) || math.IsInf(vw, 0) || math.IsInf(vh, 0) ||
		vw <= 0 || vh <= 0 || width <= 0 || height <= 0 {
		return matrix{}, false
	}
	align, mode := parsePatternPreserveAspectRatio(rawPAR)
	sx, sy := float64(width)/vw, float64(height)/vh
	var tx, ty float64
	if align == "none" {
		tx, ty = -vx*sx, -vy*sy
		result := matrix{a: sx, d: sy, e: tx, f: ty}
		return result, result.finite()
	}
	if mode != "meet" && mode != "slice" {
		return matrix{}, false
	}
	scale := math.Min(sx, sy)
	if mode == "slice" {
		scale = math.Max(sx, sy)
	}
	extraX := float64(width)-vw*scale
	extraY := float64(height)-vh*scale
	offsetX, offsetY := 0.0, 0.0
	switch {
	case align == "xMinYMin": 
	case align == "xMinYMid": offsetY = extraY/2
	case align == "xMinYMax": offsetY = extraY
	case align == "xMidYMin": offsetX = extraX/2
	case align == "xMidYMid": offsetX, offsetY = extraX/2, extraY/2
	case align == "xMidYMax": offsetX, offsetY = extraX/2, extraY
	case align == "xMaxYMin": offsetX = extraX
	case align == "xMaxYMid": offsetX, offsetY = extraX, extraY/2
	case align == "xMaxYMax": offsetX, offsetY = extraX, extraY
	default: return matrix{}, false
	}
	result := matrix{a: scale, d: scale, e: offsetX - vx*scale, f: offsetY - vy*scale}
	return result, result.finite()
}


 
// applyPatternClipRect masks a rasterized Pattern tile in Pattern content
// user coordinates. The supplied transform includes contentUnits or viewBox.
func applyPatternClipRect(tile *image.RGBA, node *svgNode, clipRaw string, contentTransform matrix, width, height, fontSize float64, xHeight ...float64) {
	if tile == nil || strings.EqualFold(strings.TrimSpace(clipRaw), "auto") || strings.TrimSpace(clipRaw) == "" { return }
	clip, hasClip := svg11ClipBounds(clipRaw, node, width, height, fontSize, xHeight...)
	if !hasClip { return }
	inverse, ok := newAffineInverse(contentTransform)
	if !ok {
		for y := tile.Bounds().Min.Y; y < tile.Bounds().Max.Y; y++ { for x := tile.Bounds().Min.X; x < tile.Bounds().Max.X; x++ { i:=tile.PixOffset(x,y); tile.Pix[i],tile.Pix[i+1],tile.Pix[i+2],tile.Pix[i+3]=0,0,0,0 } }
		return
	}
	for y := tile.Bounds().Min.Y; y < tile.Bounds().Max.Y; y++ {
		for x := tile.Bounds().Min.X; x < tile.Bounds().Max.X; x++ {
			ux, uy, valid := inverse.point(contentTransform, float64(x)+0.5, float64(y)+0.5)
			if !valid || !clip.valid || ux < clip.minX || ux >= clip.maxX || uy < clip.minY || uy >= clip.maxY {
				i := tile.PixOffset(x,y)
				tile.Pix[i], tile.Pix[i+1], tile.Pix[i+2], tile.Pix[i+3] = 0,0,0,0
			}
		}
	}
}

func patternContentBaseStyle(node *svgNode, inherited svgStyle) (svgStyle, float64) {
	style := styleFor(node, inherited)
	// Opacity is not inherited. Preserve the Pattern element's computed
	// opacity for paint-server composition, but do not apply it to each child.
	opacity := style.opacity
	style.opacity = 1
	return style, opacity
}

// stripCSSImportant removes a trailing CSS declaration priority annotation.
// CSS permits whitespace between the exclamation delimiter and the important
// identifier, and the identifier is ASCII case-insensitive.
func stripCSSImportant(value string) string {
	value = strings.TrimSpace(value)
	priority := strings.LastIndex(value, "!")
	if priority < 0 || !strings.EqualFold(strings.TrimSpace(value[priority+1:]), "important") {
		return value
	}
	return strings.TrimSpace(value[:priority])
}

// patternComputedTransformValue resolves the CSS transform property on a
// Pattern through the shared presentation-hint / stylesheet / inline cascade.
// CSS transform is not inherited, but an explicit inherit keyword copies the
// parent's computed transform value.
func patternComputedTransformValue(node *svgNode, depth int, fallbacks []cssCustomPropertyScope) (string, bool, bool, bool) {
	if node == nil || depth > maxSVGReferenceDepth {
		return "none", true, true, false
	}
	_, sheetOK, _, _, _, _, _, _ := stylesheetProperty(node, "transform")
	_, inlineOK, _ := cssDeclarationValue(node.attrs["style"], "transform")
	value, found := styleProperty(node, "transform")
	isCSS := sheetOK || inlineOK
	if !found {
		if isCSS {
			// A winning revert declaration exposes the property's initial value
			// in this renderer (there is no modeled lower origin).
			return "none", true, true, false
		}
		return "", isCSS, false, false
	}
	if strings.Contains(strings.ToLower(value), "var(") {
		isCSS = true
	}
	hadVariable := strings.Contains(strings.ToLower(value), "var(")
	resolved, valid := resolveCSSCustomPropertiesWithFallbacks(node, fallbacks, value, 0)
	if !valid {
		// transform is non-inherited. An invalid winning declaration at
		// computed-value time therefore behaves as unset (initial: none),
		// rather than exposing a lower-priority patternTransform hint.
		return "none", true, true, hadVariable
	}
	value = strings.TrimSpace(resolved)
	// CSS declaration parsing retains unknown property values so the cascade
	// can be evaluated generically. Transform has its own grammar: discard a
	// literal invalid declaration here, before it can mask patternTransform.
	// Values containing var() are deferred until substitution above and keep
	// computed-value invalidation semantics.
	switch strings.ToLower(value) {
	case "initial", "unset", "revert", "revert-layer", "inherit", "none":
		// CSS-wide keywords and none are valid computed transform values.
	default:
		if !hadVariable {
			if _, err := parseCSSPatternTransform(value); err != nil {
				return "", true, false, false
			}
		}
	}
	switch strings.ToLower(value) {
	case "initial", "unset", "revert", "revert-layer":
		return "none", true, true, hadVariable
	case "inherit":
		if node.parent == nil {
			return "none", true, true, hadVariable
		}
		return patternComputedTransformValue(node.parent, depth+1, fallbacks)
	default:
		return value, isCSS, true, hadVariable
	}
}

// containerHasDescendantBackgroundFilter detects Pattern content whose
// descendants invoke a Filter that reads the SVG 1.1 backdrop inputs. Such
// content must be rasterized in the active target/background context rather
// than cached as a context-free tile.
func containerHasDescendantBackgroundFilter(root *svgNode, ids map[string]*svgNode) bool {
	// Pattern contents can instantiate a Filter-reading subtree indirectly
	// through one or more <use> elements. Keep the traversal bounded by the
	// same reference-depth limit as rendering; because this predicate cannot
	// return an error, reaching that limit with a resolvable next edge must
	// conservatively classify the content as backdrop-dependent.
	useStack := make(map[string]bool)
	var visit func(*svgNode) bool
	visit = func(node *svgNode) bool {
		if node == nil {
			return false
		}
		if value, declared := styleProperty(node, "filter"); declared {
			lower := strings.ToLower(value)
			urlStart := strings.Index(lower, "url(")
			if urlStart >= 0 {
				fragment := strings.Index(value[urlStart:], "#")
				if fragment >= 0 {
					fragment += urlStart + 1
					end := strings.IndexByte(value[fragment:], ')')
					if end >= 0 {
						id := strings.Trim(strings.TrimSpace(value[fragment:fragment+end]), "'\\\"")
						if filter := ids[id]; filter != nil && filter.name == "filter" {
							if dependencies, err := svgFilterDependencyPlan(filter); err == nil {
								for _, dependency := range dependencies {
									if dependency.InputName == "BackgroundImage" || dependency.InputName == "BackgroundAlpha" {
										return true
									}
								}
							}
						}
					}
				}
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
					if len(useStack) >= maxSVGReferenceDepth {
						return true
					}
					useStack[id] = true
					defer delete(useStack, id)
					if target.name == "symbol" {
						for _, child := range target.children {
							if visit(child) {
								return true
							}
						}
					} else if visit(target) {
						return true
					}
				}
			}
		}
		for _, child := range node.children {
			// Definitions and resource subtrees are inert when they appear as
			// ordinary Pattern descendants. A symbol is inspected only through
			// the explicit <use> branch above, where its instantiated children
			// participate in the dependency decision.
			switch child.name {
			case "defs", "symbol", "clipPath", "filter", "linearGradient",
				"radialGradient", "pattern", "mask", "marker":
				continue
			}
			if visit(child) {
				return true
			}
		}
		return false
	}
	for _, child := range root.children {
		// The root's direct children enter visit without passing through a
		// parent's child loop. Apply the same inert-resource rule here so a
		// top-level, uninstantiated Symbol cannot be mistaken for live Pattern
		// content. Referenced Symbols remain visible through the explicit use
		// branch above.
		switch child.name {
		case "defs", "symbol", "clipPath", "filter", "linearGradient",
			"radialGradient", "pattern", "mask", "marker":
			continue
		}
		if visit(child) {
			return true
		}
	}
	return false
}

func patternContainsContextPaint(root *svgNode) bool {
	var visit func(*svgNode) bool
	visit = func(node *svgNode) bool {
		if node == nil { return false }
		for _, value := range node.attrs {
			lower := strings.ToLower(value)
			if strings.Contains(lower, "context-fill") || strings.Contains(lower, "context-stroke") { return true }
		}
		for _, child := range node.children {
			if visit(child) { return true }
		}
		return false
	}
	return visit(root)
}

func buildPatternTile(node *svgNode, gradients map[string]*svgGradient, patterns map[string]*svgPattern, ids map[string]*svgNode, budget *temporarySurfaceBudget, inheritedStyle svgStyle) (*svgPattern, func()) {
	if node == nil {
		return nil, nil
	}
	units := node.attrs["patternUnits"]
	if units != "userSpaceOnUse" && units != "objectBoundingBox" {
		// SVG 2 enumerated attributes use their initial value when the
		// supplied keyword is not recognized.
		units = "objectBoundingBox"
	}
	contentUnits := node.attrs["patternContentUnits"]
	if contentUnits != "userSpaceOnUse" && contentUnits != "objectBoundingBox" {
		contentUnits = "userSpaceOnUse"
	}
	// Matching coordinate modes can use one shared pre-rasterized tile. Mixed
	// modes defer content rasterization until exact target bounds are available.
	// A viewBox establishes its own content coordinate system and overrides
	// patternContentUnits as specified by SVG.
	hasViewBox := trimPatternXMLWhitespace(node.attrs["viewBox"]) != ""
	if units != "userSpaceOnUse" && units != "objectBoundingBox" {
		return nil, nil
	}
	dynamicViewportCoordinates := units == "userSpaceOnUse" &&
		(strings.HasSuffix(trimPatternXMLWhitespace(node.attrs["x"]), "%") ||
			strings.HasSuffix(trimPatternXMLWhitespace(node.attrs["y"]), "%") ||
			strings.HasSuffix(trimPatternXMLWhitespace(node.attrs["width"]), "%") ||
			strings.HasSuffix(trimPatternXMLWhitespace(node.attrs["height"]), "%"))
	// A Pattern whose content contains a Filter reading BackgroundImage or
	// BackgroundAlpha is backdrop-dependent even when its coordinate units
	// otherwise permit a shared pre-rasterized tile. Such content must be
	// rasterized against the active Background frame/generation so a later
	// sibling contribution cannot leave the Pattern's initial tile stale.
	// objectBoundingBox tile dimensions are expressed in normalized target
	// coordinates. Their device-pixel footprint therefore depends on each
	// referencing geometry's independent width and height; a shared fixed-
	// resolution tile can undersample one axis and produce invalid sample
	// indices for non-square targets. Rasterize these tiles per target.
	// Fixed userSpaceOnUse child coordinates are independent of the
	// referencing viewport and can share a pre-rasterized tile. Viewport-
	// relative Pattern tile coordinates are handled separately by
	// dynamicViewportCoordinates; object-box, mixed-unit, backdrop-dependent,
	// and context-paint content still require a per-reference tile.
	contextual := units == "objectBoundingBox" ||
		(!hasViewBox && contentUnits != units) || dynamicViewportCoordinates ||
		containerHasDescendantBackgroundFilter(node, ids) || patternContainsContextPaint(node)
	// Percentage coordinates on a userSpaceOnUse Pattern are relative to
	// the viewport of the element that references the paint server. Definitions
	// are built before that viewport is necessarily active (and the same
	// Pattern may be referenced from several nested SVG viewports), so do not
	// resolve or reject those values while indexing definitions. The actual
	// values are resolved in sampleWithContext for each referencing element.
	// Positive placeholders keep the deferred Pattern structurally valid;
	// contextualTile is only reached after sampleWithContext has replaced all
	// four coordinates with their viewport-specific values.
	x, y, w, h := 0.0, 0.0, 1.0, 1.0
	if !dynamicViewportCoordinates {
		var xOK, yOK, wOK, hOK bool
		x, xOK = parsePatternCoordinateInViewport(node.attrs["x"], units, budget.viewportWidth)
		y, yOK = parsePatternCoordinateInViewport(node.attrs["y"], units, budget.viewportHeight)
		w, wOK = parsePatternCoordinateInViewport(node.attrs["width"], units, budget.viewportWidth)
		h, hOK = parsePatternCoordinateInViewport(node.attrs["height"], units, budget.viewportHeight)
		if !xOK && trimPatternXMLWhitespace(node.attrs["x"]) == "" { x, xOK = 0, true }
		if !yOK && trimPatternXMLWhitespace(node.attrs["y"]) == "" { y, yOK = 0, true }
		if !wOK && trimPatternXMLWhitespace(node.attrs["width"]) == "" { w, wOK = 0, true }
		if !hOK && trimPatternXMLWhitespace(node.attrs["height"]) == "" { h, hOK = 0, true }
		if !xOK || !yOK || !wOK || !hOK {
			return nil, nil
		}
		if w <= 0 || h <= 0 || w > 128 || h > 128 || math.Abs(x) > 1e6 || math.Abs(y) > 1e6 || math.IsNaN(w) || math.IsNaN(h) || math.IsInf(w, 0) || math.IsInf(h, 0) {
			return nil, nil
		}
	}
	const rasterScale = 4.0
	pw, ph := int(math.Ceil(w*rasterScale)), int(math.Ceil(h*rasterScale))
	if pw < 1 || ph < 1 || pw > 512 || ph > 512 || pw > (1<<20)/ph {
		return nil, nil
	}
	var tile *image.RGBA
	var release func()
	if !contextual {
		var err error
		tile, release, err = budget.allocate(image.Rect(0, 0, pw, ph))
		if err != nil {
			return nil, nil
		}
	}
	// Keep ownership until the completed tile is returned to buildPatterns.
	// This also releases the reservation if rendering a child panics.
	transferred := false
	defer func() {
		if !transferred && release != nil {
			release()
		}
	}()
	contentStyle, patternOpacity := patternContentBaseStyle(node, inheritedStyle)
	selectedXHeight, xHeightErr := svgComputedFontXHeight(contentStyle, budget)
	if xHeightErr != nil {
		return nil, nil
	}
	contentStyle.xHeight = selectedXHeight
	p := &svgPattern{
		x: x, y: y, width: w, height: h,
		scaleX: float64(pw) / w, scaleY: float64(ph) / h,
		units: units, contentUnits: contentUnits, transform: identity(), opacity: patternOpacity, tile: tile,
		contextual: contextual, content: node.children, contentStyle: contentStyle,
		gradients: gradients, patterns: patterns, ids: ids, budget: budget,
		dynamicViewportCoordinates: dynamicViewportCoordinates,
		rawX: node.attrs["x"], rawY: node.attrs["y"],
		rawWidth: node.attrs["width"], rawHeight: node.attrs["height"],
		rawViewBox: node.attrs["viewBox"], rawPreserveAspectRatio: node.attrs["preserveAspectRatio"],
		transformOrigin: computedSVGTransformOrigin(node, 0),
	}
	// patternTransform is the SVG presentation-attribute spelling of
	// CSS transform. Resolve it through the shared cascade so stylesheet
	// rules, !important, and CSS-wide keywords behave like other SVG nodes.
	transformRaw, cssTransform, hasTransform, transformHasVariable := patternComputedTransformValue(node, 0, inheritedStyle.customPropertyFallback)
	// patternTransform is the SVG presentation attribute. CSS transform,
	// when specified by a stylesheet or style declaration, takes precedence;
	// otherwise parse the inherited/template-resolved SVG attribute itself.
	if !hasTransform {
		if raw, exists := node.attrs["patternTransform"]; exists {
			transformRaw, hasTransform = raw, true
		}
	}
	parseTransform := parseTransformList
	if cssTransform {
		parseTransform = parseCSSPatternTransform
	}
	if hasTransform && strings.TrimSpace(transformRaw) != "" && !strings.EqualFold(strings.TrimSpace(transformRaw), "none") {
		m, err := parseTransform(transformRaw)
		if err != nil && cssTransform {
			// A literal invalid CSS declaration is discarded, exposing the
			// lower-priority SVG presentation hint. A value that became invalid
			// only after var() substitution computes to unset (none).
			if !transformHasVariable {
				if raw, exists := node.attrs["patternTransform"]; exists {
					transformRaw = raw
					parseTransform = parseTransformList
					m, err = parseTransform(transformRaw)
				} else {
					m, err = identity(), nil
				}
			} else {
				m, err = identity(), nil
			}
		}
		if err != nil {
			return nil, nil
		}
		p.transform = m
	}
	if contextual {
		return p, nil
	}
	// userSpaceOnUse Pattern content remains in the referencing user
	// coordinate system. The tile origin is applied only when sampling the
	// repeated paint server; translating the content raster by -x/-y (or
	// their canonical phase) would apply the origin twice. In particular,
	// non-zero origins would move content outside the canonical tile even
	// though the corresponding user-space coordinates fall inside it.
	contentTransform := matrix{a: p.scaleX, d: p.scaleY}
	if units == "userSpaceOnUse" && contentUnits == "userSpaceOnUse" && !hasViewBox {
		// Pattern content stays in the referencing user coordinate system.
		// Map the declared Pattern origin to tile pixel zero; the sampler
		// independently reduces that origin to its canonical repetition phase.
		// Using the phase here is not equivalent when child transforms move
		// geometry across tile boundaries (for example skewX/rotate).
		contentTransform.e, contentTransform.f = -x*p.scaleX, -y*p.scaleY
	}
	if units == "objectBoundingBox" {
		// objectBoundingBox tile coordinates are normalized and need their
		// canonical phase represented in the shared raster.
		phaseX, phaseY := math.Mod(x, w), math.Mod(y, h)
		if phaseX < 0 { phaseX += w }
		if phaseY < 0 { phaseY += h }
		contentTransform.e = -phaseX * p.scaleX
		contentTransform.f = -phaseY * p.scaleY
	}
	if hasViewBox {
		viewTransform, ok := patternViewBoxTransform(node.attrs["viewBox"], node.attrs["preserveAspectRatio"], pw, ph)
		if !ok {
			return nil, nil
		}
		contentTransform = viewTransform
	}
	if patternTraceMatchesID(p) {
		phaseX, phaseY := math.Mod(p.x, p.width), math.Mod(p.y, p.height)
		if phaseX < 0 { phaseX += p.width }
		if phaseY < 0 { phaseY += p.height }
		fmt.Fprintf(os.Stderr, "[pattern-trace] static-content-map id=%s units=%s contentUnits=%s raw=(%q,%q,%q,%q) resolved=(%.9g,%.9g,%.9g,%.9g) phase=(%.9g,%.9g) viewport=(%.9g,%.9g origin=%.9g,%.9g) tile=%v contentTransform=%+v viewBox=%q\n",
			p.definitionID, p.units, p.contentUnits, p.rawX, p.rawY, p.rawWidth, p.rawHeight,
			p.x, p.y, p.width, p.height, phaseX, phaseY,
			budget.viewportWidth, budget.viewportHeight, budget.viewportOriginX, budget.viewportOriginY,
			p.tile.Bounds(), contentTransform, p.rawViewBox)
	}
	base := p.contentStyle
	base.patternContentContext = true
	// Pattern percentages are resolved in the Pattern content coordinate
	// system. A viewBox establishes that viewport explicitly; otherwise
	// objectBoundingBox content units use the normalized 1x1 target box.
	// The shared-tile path must establish the same viewport as contextualTile
	// before rendering children, rather than inheriting the document viewport.
	restoreContentViewport := func() {}
	if rawViewBox := trimPatternXMLWhitespace(node.attrs["viewBox"]); rawViewBox != "" {
		viewX, viewY, viewWidth, viewHeight, present, viewErr := parseViewBox(rawViewBox)
		if viewErr != nil {
			return nil, nil
		}
		if present && viewWidth > 0 && viewHeight > 0 {
			restoreContentViewport = budget.pushViewport(viewWidth, viewHeight, viewX, viewY)
		}
	} else if contentUnits == "objectBoundingBox" {
		// objectBoundingBox content coordinates are normalized to the
		// complete target bounds, independently of the repeating tile size.
		restoreContentViewport = budget.pushViewport(1, 1, 0, 0)
	}
	defer restoreContentViewport()
	useStack := make(map[string]bool)
	for _, child := range node.children {
		// A pattern is a paint server, not a visible element. Referenced paint
		// servers are resolved by buildPatterns before this tile is drawn.
		if err := renderNode(p.tile, child, base, contentTransform, gradients, patterns, ids, useStack, make(map[string]bool), budget); err != nil {
			return nil, nil
		}
	}
	applyPatternClipRect(p.tile, node, p.contentStyle.clip, contentTransform, p.width, p.height, p.contentStyle.fontSize, p.contentStyle.xHeight)
	if patternTraceMatchesID(p) {
		fmt.Fprintf(os.Stderr, "[pattern-trace] static-content-complete id=%s tile=%v clip=%q\n",
			p.definitionID, p.tile.Bounds(), p.contentStyle.clip)
	}
	transferred = true
	return p, release
}

type patternSVGPaint struct{ pattern *svgPattern }

func (p patternSVGPaint) colorAt(x, y float64, bounds floatBounds, transform matrix) color.Color {
	if p.pattern == nil {
		return nil
	}
	return p.pattern.sampleWithBounds(x, y, bounds, transform)
}

// buildPatterns indexes pattern definitions once, in document order. Tile
// construction is bounded per tile; mixed content coordinate modes retain
// their definitions for target-specific rasterization at paint time.

// canEnterPatternDependencyDepth applies the common document reference limit
// to an active <use> edge. A current depth equal to the limit cannot accept
// another reference frame.
func canEnterPatternDependencyDepth(currentDepth int) bool {
	return currentDepth >= 0 && currentDepth < maxSVGReferenceDepth
}

// canEnterNestedPatternDependencyDepth admits the nested Pattern frame
// when it reaches the inclusive limit. Its tile may still be built when it
// has no further references; any additional <use> or paint-server edge is
// rejected by the ordinary dependency-depth checks.
func canEnterNestedPatternDependencyDepth(currentDepth int) bool {
	return currentDepth >= 0 && currentDepth+1 <= maxSVGReferenceDepth
}

func svgSubtreeContainsPattern(n *svgNode) bool {
	if n == nil {
		return false
	}
	if n.name == "pattern" {
		return true
	}
	for _, child := range n.children {
		if svgSubtreeContainsPattern(child) {
			return true
		}
	}
	return false
}

func buildPatterns(root *svgNode, gradients map[string]*svgGradient, ids map[string]*svgNode, budget *temporarySurfaceBudget) (map[string]*svgPattern, func()) {
	patterns := make(map[string]*svgPattern)
	// Most SVG documents do not define Pattern paint servers. Avoid computing
	// the full inherited style for every DOM node in that common case: styleFor
	// performs cascade resolution, and eagerly calling it while walking a deep
	// <use> definition chain makes otherwise unrelated reference-depth checks
	// repeatedly scan the document's stylesheets.
	if !svgSubtreeContainsPattern(root) {
		return patterns, func() {}
	}
	definitions := make(map[string]*svgNode)
	inheritedStyles := make(map[string]svgStyle)
	var definitionOrder []string
	var collect func(*svgNode, svgStyle)
	collect = func(n *svgNode, inherited svgStyle) {
		if n.name == "pattern" {
			if id := n.attrs["id"]; id != "" && ids[id] == n {
				if definitions[id] == nil {
					definitionOrder = append(definitionOrder, id)
				}
				definitions[id] = n
				inheritedStyles[id] = inherited
			}
		}
		childStyle := styleFor(n, inherited)
		// Keep the parent's computed opacity in the style context. styleFor
		// resets opacity for ordinary descendants, but an explicit
		// opacity:inherit on a referenced Pattern must still see this value.
		for _, child := range n.children {
			collect(child, childStyle)
		}
	}
	baseStyle := svgStyle{
		fill: color.Black, currentColor: color.Black, visibility: "visible",
		strokeWidth: 1, opacity: 1, fillOpacity: 1, strokeOpacity: 1,
		lineCap: "butt", lineJoin: "miter", miterLimit: 4,
	}
	collect(root, baseStyle)

	// Keep the Pattern-definition cap at least as large as one maximal valid
	// acyclic reference chain plus an independent definition. The scanner
	// eagerly visits definitions in document order; a deep chain can leave its
	// valid suffix definitions cached even though its head is rejected. A
	// smaller unrelated cap would then let that failed chain consume the entire
	// allowance and suppress later independent paint servers.
	const maxPatterns = maxSVGReferenceDepth + 1
	const maxAggregatePixels = 4 << 20
	aggregatePixels := 0
	building := make(map[string]bool)
	// dependencyDepth counts actual local-reference edges traversed while
	// scanning Pattern content: nested Pattern references and local <use>
	// instances. The root Pattern is the scan entry point, not a reference
	// edge, so it starts at zero. Counting it here would reject a <use> chain
	// exactly at maxSVGReferenceDepth even though the renderer accepts it.
	dependencyDepth := 0
	depthDebug := os.Getenv("GO_SVG_PATTERN_DEPTH_DEBUG") != ""
	traceDepth := func(format string, args ...any) {
		if depthDebug {
			fmt.Printf("[pattern-depth] "+format+"\n", args...)
		}
	}
	depthLimited := make(map[string]bool)
	depthLimitedAt := make(map[string]int)
	patternDependencyDepth := make(map[string]int)
	markDepthLimited := func(id string) {
		traceDepth("MARK id=%s depth=%d previous=%v previousAt=%d summary=%d building=%v", id, dependencyDepth, depthLimited[id], depthLimitedAt[id], patternDependencyDepth[id], building)
		depthLimited[id] = true
		depthLimitedAt[id] = dependencyDepth
	}
	var activePatternDepthFrames []*int
	recordDependencyDepth := func(depth int) {
		for _, maximum := range activePatternDepthFrames {
			if depth > *maximum {
				*maximum = depth
			}
		}
	}
	// A dependency cycle invalidates every Pattern on the active build path.
	// Do not cache a tile that was rasterized while one of its paint-server
	// dependencies was still being constructed.
	cyclic := make(map[string]bool)
	var releases []func()
	completed := false
	defer func() {
		if !completed {
			for _, release := range releases {
				release()
			}
		}
	}()
	var build func(string) *svgPattern
	build = func(id string) *svgPattern {
		// Delay cached returns until the caller's active dependency depth has
		// been checked against the cached subtree summary. A tile cached while
		// building an inner Pattern is not automatically safe when that same
		// Pattern is later reached from a deeper outer Pattern.
		cachedPattern := patterns[id]
		node := definitions[id]
		if node == nil || building[id] {
			traceDepth("SKIP id=%s node=%v building=%v depth=%d", id, node != nil, building[id], dependencyDepth)
			return nil
		}
		traceDepth("BUILD id=%s depth=%d limited=%v limitedAt=%d cached=%v summary=%d building=%v", id, dependencyDepth, depthLimited[id], depthLimitedAt[id], cachedPattern != nil, patternDependencyDepth[id], building)
		// Re-evaluate a depth-limited definition only when this caller
		// starts at a strictly shallower dependency depth. A repeated attempt
		// at the same or deeper depth cannot succeed and would rescan the same
		// long dependency suffix for every definition in document order.
		if depthLimited[id] {
			traceDepth("RETRY-CHECK id=%s depth=%d limitedAt=%d", id, dependencyDepth, depthLimitedAt[id])
			if dependencyDepth >= depthLimitedAt[id] {
				return nil
			}
			delete(depthLimited, id)
			delete(depthLimitedAt, id)
		}
		// A top-level paint-server lookup is not itself a document
		// reference edge. Only a Pattern reached from another Pattern
		// consumes a frame; <use> instances beneath either root always do.
		// This matches renderSVG, where the first paint-server selection is
		// not pushed onto the local-reference stack.
		countPatternFrame := len(building) > 0
		knownPatternFrame := 0
		if countPatternFrame {
			knownPatternFrame = 1
		}
		if knownDescendantDepth, known := patternDependencyDepth[id]; known {
			traceDepth("SUMMARY id=%s depth=%d frame=%d descendant=%d total=%d limit=%d", id, dependencyDepth, knownPatternFrame, knownDescendantDepth, dependencyDepth+knownPatternFrame+knownDescendantDepth, maxSVGReferenceDepth)
		}
		if knownDescendantDepth, known := patternDependencyDepth[id]; known &&
			dependencyDepth+knownPatternFrame+knownDescendantDepth > maxSVGReferenceDepth {
			markDepthLimited(id)
			return nil
		}
		if cachedPattern != nil {
			traceDepth("CACHE-HIT id=%s depth=%d summary=%d limited=%v", id, dependencyDepth, patternDependencyDepth[id], depthLimited[id])
			return cachedPattern
		}
		if countPatternFrame {
			if !canEnterNestedPatternDependencyDepth(dependencyDepth) {
				// A nested Pattern may enter at the inclusive terminal depth;
				// any additional reference from its tile will be rejected.
				recordDependencyDepth(dependencyDepth + 1)
				markDepthLimited(id)
				return nil
			}
			dependencyDepth++
			defer func() { dependencyDepth-- }()
			recordDependencyDepth(dependencyDepth)
		}
		// Apply the aggregate-definition safety cap only after the reference
		// depth check, so an over-limit nested edge is reported as such rather
		// than being mistaken for an ordinary cache-cap miss.
		if len(patterns)+len(building) >= maxPatterns {
			return nil
		}
		// Keep the summary relative to this Pattern's entry depth. The
		// mutable dependencyDepth still includes this Pattern's frame until
		// its deferred pop runs, so subtracting it at the end would make a
		// nested Pattern's cached summary depend on its caller.
		patternEntryDepth := dependencyDepth
		maximumDepth := patternEntryDepth
		activePatternDepthFrames = append(activePatternDepthFrames, &maximumDepth)
		defer func() { activePatternDepthFrames = activePatternDepthFrames[:len(activePatternDepthFrames)-1] }()
		building[id] = true
		defer delete(building, id)

		resolved, ok := resolvePatternDefinition(node, ids, make(map[string]bool))
		if !ok {
			return nil
		}
		// Template inheritance is resolved before the content dependency
		// walk. Keep its active reference depth in that walk's budget so
		// inherited <use> and paint-server references cannot bypass the
		// combined limit merely because href recursion has already returned.
		hrefDepth := patternHrefDependencyDepth(node, ids)
		if hrefDepth > 0 {
			dependencyDepth += hrefDepth
			recordDependencyDepth(dependencyDepth)
		}
		// Resolve referenced paint servers before rasterizing this tile. This
		// allows nested patterns while making cyclic paint-server chains
		// terminate as transparent references instead of recursing indefinitely.
		cyclicDependency := false
		useStack := make(map[string]bool)
		var resolveDependencies func(*svgNode, []cssCustomPropertyScope)
		resolveDependencies = func(n *svgNode, inheritedUseStyles []cssCustomPropertyScope) {
			if n == nil || depthLimited[id] {
				return
			}
			// A use instance contributes the referenced element's subtree to
			// the effective Pattern content. Follow only the final same-document
			// ID target, using the same href/XLink precedence and depth bound as
			// the renderer's other local-reference paths.
			if n.name == "use" {
				href, hasHref := n.attrs["href"]
				if !hasHref {
					href = n.attrs["xlink:href"]
				}
				ref := svgNodeLocalFragmentReference(n, href)
				if ref != "" && !useStack[ref] {
					if target := ids[ref]; target != nil {
						traceDepth("USE id=%s ref=%s depth=%d", id, ref, dependencyDepth)
						if !canEnterPatternDependencyDepth(dependencyDepth) {
							// Check the depth after entering this <use> reference.
							// The current Pattern scan is not an additional reference edge.
							recordDependencyDepth(dependencyDepth + 1)
							markDepthLimited(id)
						} else {
							useStack[ref] = true
							dependencyDepth++
							recordDependencyDepth(dependencyDepth)
							scope := cssCustomPropertyScope{host: n, targetRoot: target}
							if len(inheritedUseStyles) > 0 { scope.hostBoundary = inheritedUseStyles[0].targetRoot }
							resolveDependencies(target, append([]cssCustomPropertyScope{scope}, inheritedUseStyles...))
							dependencyDepth--
							delete(useStack, ref)
							if depthLimited[id] {
								return
							}
						}
					}
				}
			}
			for _, property := range []string{"fill", "stroke"} {
				// Read explicit declarations before the computed-style helper.
				// The dependency walk follows detached <use> targets, which do not
				// necessarily have the same parent/cascade context as renderNode.
				// In particular, a computed default must not mask an authored URL.
				raw, exists, _ := cssDeclarationValue(n.attrs["style"], property)
				if !exists {
					raw, exists = n.attrs[property]
				}
				if !exists {
					raw, exists = styleProperty(n, property)
				}
				if exists {
					if resolved, valid := resolveCSSCustomPropertiesWithFallbacks(n, inheritedUseStyles, raw, 0); valid { raw = resolved } else { raw = "" }
					if ref := svgNodeCSSURLPaintReference(n, raw); ref != "" {
						if definitions[ref] != nil {
							traceDepth("PAINT id=%s ref=%s depth=%d cached=%v summary=%d", id, ref, dependencyDepth, patterns[ref] != nil, patternDependencyDepth[ref])
							// A previously built Pattern still consumes one reference
							// frame from this caller. Do not let definition order bypass
							// the active document-reference depth limit.
							if patterns[ref] != nil {
								// Cached definitions carry their transitive dependency
								// height; include it so prior build order cannot hide a
								// deeper reference path from this caller.
								neededDepth := dependencyDepth + 1 + patternDependencyDepth[ref]
								// Preserve the full cached path even when it exceeds the limit.
								recordDependencyDepth(neededDepth)
								if neededDepth > maxSVGReferenceDepth {
									markDepthLimited(id)
								}
							} else if dependencyDepth+1 > maxSVGReferenceDepth {
								// Count the nested Pattern reference itself; its tile scope is not
							// an additional local-reference edge.
								recordDependencyDepth(dependencyDepth + 1)
								markDepthLimited(id)
							} else if building[ref] {
								_, fallback, validPaint := parseSVGNodePaintReference(n, raw, inheritedSVGStyleForNode(n).currentColor)
								hasFallback := validPaint && fallback != nil
								if ref != id || !hasFallback {
									cyclic[ref] = true
									cyclicDependency = true
								}
							} else {
								build(ref)
								if cyclic[ref] {
									_, fallback, validPaint := parseSVGNodePaintReference(n, raw, inheritedSVGStyleForNode(n).currentColor)
									if !validPaint || fallback == nil {
										cyclicDependency = true
									}
								}
								if depthLimited[ref] {
									markDepthLimited(id)
									return
								}
							}
						}
					}
				}
			}
			for _, child := range n.children {
				if depthLimited[id] { return }
				resolveDependencies(child, inheritedUseStyles)
			}
		}
		// Pattern's computed fill/stroke can be inherited by every child.
		// Discover paint servers on the Pattern host itself before rasterizing
		// its content; scanning only child declarations misses references
		// inherited from the Pattern or its ancestors (notably defs styles).
		rootStyle := styleFor(resolved, inheritedStyles[id])
		for _, paint := range []struct {
			ref      string
			fallback color.Color
		}{{rootStyle.fillRef, rootStyle.fill}, {rootStyle.strokeRef, rootStyle.stroke}} {
			ref := paint.ref
			if ref == "" || definitions[ref] == nil {
				continue
			}
			if patterns[ref] != nil {
				neededDepth := dependencyDepth + 1 + patternDependencyDepth[ref]
				// Preserve the full cached path even when it exceeds the limit.
				recordDependencyDepth(neededDepth)
				if neededDepth > maxSVGReferenceDepth {
					markDepthLimited(id)
				}
			} else if dependencyDepth+1 > maxSVGReferenceDepth {
				recordDependencyDepth(dependencyDepth + 1)
				markDepthLimited(id)
			} else if building[ref] {
				if ref != id || paint.fallback == nil {
					cyclic[ref] = true
					cyclicDependency = true
				}
			} else {
				build(ref)
				if cyclic[ref] && paint.fallback == nil {
					cyclicDependency = true
				}
				if depthLimited[ref] {
					markDepthLimited(id)
					break
				}
			}
		}
		for _, child := range resolved.children {
			resolveDependencies(child, nil)
		}
		if hrefDepth > 0 {
			dependencyDepth -= hrefDepth
		}
		// A successfully built nested Pattern can still make this caller's
		// complete dependency path exceed the shared limit. Every active
		// Pattern frame observes recordDependencyDepth, so validate the
		// caller-relative maximum after nested builds have returned as well
		// as when consuming an already-cached subtree.
		if maximumDepth-patternEntryDepth > maxSVGReferenceDepth {
			markDepthLimited(id)
		}
		if cyclicDependency {
			cyclic[id] = true
			return nil
		}
		if depthLimited[id] {
			// Store the deepest required path relative to this Pattern's
			// fixed entry depth. maximumDepth also records a blocked next
			// frame, so a cached caller sees the same overflow as a fresh scan.
			if descendantDepth := maximumDepth - patternEntryDepth; descendantDepth > patternDependencyDepth[id] {
				patternDependencyDepth[id] = descendantDepth
			}
			return nil
		}


		units := resolved.attrs["patternUnits"]
		if units == "" {
			units = "objectBoundingBox"
		}
		w, wOK := parsePatternCoordinateInViewport(resolved.attrs["width"], units, budget.viewportWidth)
		h, hOK := parsePatternCoordinateInViewport(resolved.attrs["height"], units, budget.viewportHeight)
		if !wOK && trimPatternXMLWhitespace(resolved.attrs["width"]) == "" { w, wOK = 0, true }
		if !hOK && trimPatternXMLWhitespace(resolved.attrs["height"]) == "" { h, hOK = 0, true }
		if !wOK || !hOK {
			return nil
		}
		if (units != "userSpaceOnUse" && units != "objectBoundingBox") || w <= 0 || h <= 0 || w > 128 || h > 128 {
			return nil
		}
		pw, ph := int(math.Ceil(w*4)), int(math.Ceil(h*4))
		if pw <= 0 || ph <= 0 || pw > 512 || ph > 512 || pw > maxAggregatePixels/ph {
			return nil
		}
		pixels := pw * ph
		if pixels > maxAggregatePixels-aggregatePixels {
			return nil
		}
		traceDepth("TILE-BEGIN id=%s depth=%d max=%d limited=%v", id, dependencyDepth, maximumDepth, depthLimited[id])
		pattern, release := buildPatternTile(resolved, gradients, patterns, ids, budget, inheritedStyles[id])
		if pattern == nil {
			traceDepth("TILE-FAIL id=%s depth=%d max=%d limited=%v", id, dependencyDepth, maximumDepth, depthLimited[id])
			return nil
		}
		pattern.definitionID = id
		delete(cyclic, id)
		patternDependencyDepth[id] = maximumDepth - patternEntryDepth
		patterns[id] = pattern
		traceDepth("BUILT id=%s depth=%d entry=%d max=%d summary=%d", id, dependencyDepth, patternEntryDepth, maximumDepth, patternDependencyDepth[id])
		if release != nil {
			releases = append(releases, release)
		}
		aggregatePixels += pixels
		return pattern
	}

	for _, id := range definitionOrder {
		build(id)
	}
	if budget != nil {
		limited := make(map[string]bool)
		for id := range depthLimited { limited[id] = true }
		if budget.patternDepthLimitedDefinitions == nil {
			budget.patternDepthLimitedDefinitions = make(map[*svgNode]map[string]bool)
		}
		budget.patternDepthLimitedDefinitions[root] = limited
	}
	completed = true
	return patterns, func() {
		for _, release := range releases {
			release()
		}
	}
}
