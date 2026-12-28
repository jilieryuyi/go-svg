package svg2image

import (
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"
)

func markerPointDirection(from, to pathPoint) pathPoint {
	dx, dy := to.x-from.x, to.y-from.y
	if finiteMatrixValue(dx) && finiteMatrixValue(dy) {
		return pathPoint{x: dx, y: dy}
	}
	// Scale coordinates before subtracting when opposite finite extremes
	// would overflow during direct subtraction.
	scale := math.Max(math.Max(math.Abs(from.x), math.Abs(from.y)), math.Max(math.Abs(to.x), math.Abs(to.y)))
	if scale == 0 || !finiteMatrixValue(scale) {
		return pathPoint{}
	}
	return pathPoint{x: to.x/scale - from.x/scale, y: to.y/scale - from.y/scale}
}

func markerOrientation(raw string, points []pathPoint, incoming, outgoing []pathPoint, index int, closed bool, position int) float64 {
	value := strings.TrimSpace(raw)
	if !strings.EqualFold(value, "auto") && !strings.EqualFold(value, "auto-start-reverse") {
		return parseMarkerAngle(value)
	}
	if index < 0 || index >= len(points) {
		return 0
	}
	angleOf := func(direction pathPoint) float64 {
		return math.Atan2(direction.y, direction.x) * 180 / math.Pi
	}
	// Contiguous duplicate vertices at either boundary of a closed
	// subpath belong to the same seam. They share one wrapped join
	// direction: the closing tangent and first forward tangent both
	// contribute, even when closepath itself is zero-length.
	seamVertex := false
	if closed && points[index] == points[0] {
		// A seam may be represented by repeated vertices at either end
		// of the flattened closed subpath. Treat only the contiguous
		// leading/trailing runs as seam vertices; an interior revisit to
		// the start coordinate remains an ordinary path join.
		leadingRun, trailingRun := true, true
		for i := 0; i <= index; i++ {
			if points[i] != points[0] {
				leadingRun = false
				break
			}
		}
		for i := index; i < len(points); i++ {
			if points[i] != points[0] {
				trailingRun = false
				break
			}
		}
		seamVertex = leadingRun || trailingRun
	}
	// Away from the closed seam, marker-start and marker-end use only
	// their adjacent path tangent. Resolve zero-length runs in the
	// direction of travel without turning an endpoint into a join.
	if position == 0 && !seamVertex {
		for i := index; i < len(outgoing); i++ {
			if outgoing[i] != (pathPoint{}) {
				angle := angleOf(outgoing[i])
				if strings.EqualFold(value, "auto-start-reverse") {
					angle += 180
				}
				return angle
			}
		}
		if closed {
			for i := 0; i < index && i < len(outgoing); i++ {
				if outgoing[i] != (pathPoint{}) {
					angle := angleOf(outgoing[i])
					if strings.EqualFold(value, "auto-start-reverse") {
						angle += 180
					}
					return angle
				}
			}
		}
		for i := index + 1; i < len(points); i++ {
			if points[i] != points[index] {
				angle := angleOf(markerPointDirection(points[index], points[i]))
				if strings.EqualFold(value, "auto-start-reverse") {
					angle += 180
				}
				return angle
			}
		}
		if closed {
			for i := 0; i < index; i++ {
				if points[i] != points[index] {
					angle := angleOf(markerPointDirection(points[index], points[i]))
					if strings.EqualFold(value, "auto-start-reverse") {
						angle += 180
					}
					return angle
				}
			}
		}
		// An entirely degenerate closed subpath has no geometric tangent.
		// SVG's auto orientation falls back to the positive X axis; the
		// auto-start-reverse variant still applies its required 180° reversal.
		if strings.EqualFold(value, "auto-start-reverse") {
			return 180
		}
		return 0
	}
	if position == 2 && !seamVertex {
		for i := index; i >= 0; i-- {
			if i < len(incoming) && incoming[i] != (pathPoint{}) {
				return angleOf(incoming[i])
			}
		}
		if closed {
			for i := len(incoming) - 1; i > index; i-- {
				if incoming[i] != (pathPoint{}) {
					return angleOf(incoming[i])
				}
			}
		}
		for i := index - 1; i >= 0; i-- {
			if points[i] != points[index] {
				return angleOf(markerPointDirection(points[i], points[index]))
			}
		}
		if closed {
			for i := len(points) - 1; i > index; i-- {
				if points[i] != points[index] {
					return angleOf(markerPointDirection(points[i], points[index]))
				}
			}
		}
		return 0
	}

	prev, next := -1, -1
	for i := index - 1; i >= 0; i-- {
		if points[i] != points[index] {
			prev = i
			break
		}
	}
	for i := index + 1; i < len(points); i++ {
		if points[i] != points[index] {
			next = i
			break
		}
	}
	if closed && prev < 0 {
		for i := len(points) - 1; i > index; i-- {
			if points[i] != points[index] {
				prev = i
				break
			}
		}
	}
	if closed && next < 0 {
		for i := 0; i < index; i++ {
			if points[i] != points[index] {
				next = i
				break
			}
		}
	}
	var in, out pathPoint
	hasIn, hasOut := false, false
	for i := index; i >= 0 && !hasIn; i-- {
		if i < len(incoming) && incoming[i] != (pathPoint{}) {
			in, hasIn = incoming[i], true
		}
	}
	if closed && !hasIn {
		for i := len(incoming) - 1; i > index; i-- {
			if incoming[i] != (pathPoint{}) {
				in, hasIn = incoming[i], true
				break
			}
		}
	}
	for i := index; i < len(outgoing) && !hasOut; i++ {
		if outgoing[i] != (pathPoint{}) {
			out, hasOut = outgoing[i], true
		}
	}
	if closed && !hasOut {
		for i := 0; i < index && i < len(outgoing); i++ {
			if outgoing[i] != (pathPoint{}) {
				out, hasOut = outgoing[i], true
				break
			}
		}
	}
	if !hasIn && prev >= 0 {
		in, hasIn = markerPointDirection(points[prev], points[index]), true
	}
	if !hasOut && next >= 0 {
		out, hasOut = markerPointDirection(points[index], points[next]), true
	}
	applyStartReverse := func(angle float64) float64 {
		if position == 0 && strings.EqualFold(value, "auto-start-reverse") {
			return angle + 180
		}
		return angle
	}
	if hasIn && hasOut {
		inLen, outLen := math.Hypot(in.x, in.y), math.Hypot(out.x, out.y)
		if inLen > 0 {
			in.x, in.y = in.x/inLen, in.y/inLen
		}
		if outLen > 0 {
			out.x, out.y = out.x/outLen, out.y/outLen
		}
		dx, dy := in.x+out.x, in.y+out.y
		if dx == 0 && dy == 0 {
			dx, dy = in.x, in.y
		}
		return applyStartReverse(math.Atan2(dy, dx) * 180 / math.Pi)
	}
	if hasOut {
		return applyStartReverse(angleOf(out))
	}
	if hasIn {
		return applyStartReverse(angleOf(in))
	}
	return 0
}

 
// markerOrientationForPlacement keeps the semantic marker position separate
// from the tangent mode used to resolve a closed-subpath seam. A marker-start
// at a closed seam uses join tangents, but remains a marker-start for
// auto-start-reverse and must therefore still receive the 180-degree reversal.
func markerOrientationForPlacement(raw string, points []pathPoint, incoming, outgoing []pathPoint, index int, closed bool, markerPosition, orientationPosition int) float64 {
	angle := markerOrientation(raw, points, incoming, outgoing, index, closed, orientationPosition)
	if markerPosition == 0 && orientationPosition != markerPosition && strings.EqualFold(strings.TrimSpace(raw), "auto-start-reverse") {
		return angle + 180
	}
	return angle
}

// parseMarkerAngle parses an SVG angle. Unitless values and deg values are
// degrees; grad, rad, and turn are converted to degrees for marker placement.
func parseMarkerAngle(raw string) float64 {
	value := strings.TrimSpace(raw)
	lower := strings.ToLower(value)
	unit := ""
	for _, candidate := range []string{"deg", "grad", "rad", "turn"} {
		if strings.HasSuffix(lower, candidate) {
			unit = candidate
			// CSS <angle> is a dimension token: whitespace between the
			// numeric component and its unit makes the value invalid.
			value = value[:len(value)-len(candidate)]
			break
		}
	}
	v, err := strconv.ParseFloat(value, 64)
	if err != nil || !finiteMatrixValue(v) {
		return 0
	}
	degrees := v
	switch unit {
	case "grad":
		degrees = v * 0.9
	case "rad":
		degrees = v * 180 / math.Pi
	case "turn":
		degrees = v * 360
	}
	if !finiteMatrixValue(degrees) {
		return 0
	}
	return degrees
}

func markerReferenceCoordinate(raw string, extent, fallback float64) float64 {
	return markerReferenceCoordinateWithFontMetrics(raw, extent, fallback, 16, 16)
}

func markerReferenceCoordinateWithFontSize(raw string, extent, fallback, fontSize float64) float64 {
	return markerReferenceCoordinateWithFontMetrics(raw, extent, fallback, fontSize, 16)
}

func markerReferenceCoordinateWithFontMetrics(raw string, extent, fallback, fontSize, rootFontSize float64) float64 {
	value := strings.TrimSpace(raw)
	lowerValue := strings.ToLower(value)
	switch lowerValue {
	case "left", "top":
		return 0
	case "center":
		return extent / 2
	case "right", "bottom":
		return extent
	}
	// SVG 2 refX/refY accept the CSS length-percentage value grammar.
	// Resolve CSS math with the marker viewBox extent as its percentage
	// basis, while preserving the caller's fallback for invalid expressions.
	if strings.HasPrefix(lowerValue, "calc(") || strings.HasPrefix(lowerValue, "min(") ||
		strings.HasPrefix(lowerValue, "max(") || strings.HasPrefix(lowerValue, "clamp(") {
		if parsed, ok := parseSVGCSSMathValue(value, extent, fontSize, rootFontSize); ok {
			resolved := parsed.resolved(extent)
			if finiteMatrixValue(resolved) {
				return resolved
			}
		}
		return fallback
	}
	if strings.HasSuffix(value, "%") {
		percent := number(strings.TrimSpace(strings.TrimSuffix(value, "%")), math.NaN())
		if !finiteMatrixValue(percent) || !finiteMatrixValue(extent) { return fallback }
		coordinate := extent * (percent / 100)
		if !finiteMatrixValue(coordinate) { return fallback }
		return coordinate
	}
	lower := strings.ToLower(value)
	unitScale := 1.0
	for _, unit := range []struct { suffix string; scale float64 }{
		{"px",1}, {"in",96}, {"cm",96/2.54}, {"mm",96/25.4}, {"pt",96.0/72.0}, {"pc",16},
	} {
		if strings.HasSuffix(lower,unit.suffix) {
			value=strings.TrimSpace(value[:len(value)-len(unit.suffix)])
			unitScale=unit.scale
			break
		}
	}
	switch {
	case strings.HasSuffix(lower,"rem"):
		n,err:=strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(lower,"rem")),64)
		if err!=nil || !finiteMatrixValue(n*rootFontSize) { return fallback }; unitScale=rootFontSize; value=strings.TrimSpace(strings.TrimSuffix(lower,"rem"))
	case strings.HasSuffix(lower,"em"):
		n,err:=strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(lower,"em")),64)
		if err!=nil || !finiteMatrixValue(n*fontSize) { return fallback }; unitScale=fontSize; value=strings.TrimSpace(strings.TrimSuffix(lower,"em"))
	case strings.HasSuffix(lower,"ex"):
		n,err:=strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(lower,"ex")),64)
		if err!=nil || !finiteMatrixValue(n*fontSize*0.5) { return fallback }; unitScale=fontSize*0.5; value=strings.TrimSpace(strings.TrimSuffix(lower,"ex"))
	}
	parsed,err:=strconv.ParseFloat(value,64)
	if err!=nil || !finiteMatrixValue(parsed) { return fallback }
	coordinate:=parsed*unitScale
	if !finiteMatrixValue(coordinate) { return fallback }
	return coordinate
}
func transformMarkerVectors(vectors []pathPoint, transform matrix) []pathPoint {
	out := make([]pathPoint, len(vectors))
	coefficientScale := math.Max(math.Max(math.Abs(transform.a), math.Abs(transform.b)), math.Max(math.Abs(transform.c), math.Abs(transform.d)))
	if coefficientScale == 0 || !finiteMatrixValue(coefficientScale) {
		return out
	}
	for i, vector := range vectors {
		vectorScale := math.Max(math.Abs(vector.x), math.Abs(vector.y))
		if vectorScale == 0 || !finiteMatrixValue(vectorScale) {
			continue
		}
		// Keep the ordinary finite path in the matrix's original scale. Besides
		// avoiding needless normalization, this makes the tangent-vector
		// contract explicit: affine translation is ignored and linear scale is
		// preserved exactly for representable products.
		ax, cy := transform.a*vector.x, transform.c*vector.y
		bx, dy := transform.b*vector.x, transform.d*vector.y
		if finiteMatrixValue(ax) && finiteMatrixValue(cy) &&
			finiteMatrixValue(bx) && finiteMatrixValue(dy) {
			x, y := math.FMA(transform.a, vector.x, cy), math.FMA(transform.b, vector.x, dy)
			if finiteMatrixValue(x) && finiteMatrixValue(y) {
				out[i] = pathPoint{x: x, y: y}
				continue
			}
		}
		x, y := vector.x/vectorScale, vector.y/vectorScale
		a, b := transform.a/coefficientScale, transform.b/coefficientScale
		c, d := transform.c/coefficientScale, transform.d/coefficientScale
		// Normalize operands before the multiply/add to avoid intermediate
		// overflow, then restore both scales. Tangent vectors retain their
		// magnitude as well as their direction; marker orientation must not
		// depend on magnitude, but callers and tests may rely on true vectors.
		scale := coefficientScale * vectorScale
		if !finiteMatrixValue(scale) {
			// The exact transformed vector is outside the finite float range.
			// Keep a finite direction vector rather than emitting infinities.
			out[i] = pathPoint{x: a*x + c*y, y: b*x + d*y}
			continue
		}
		out[i] = pathPoint{x: (a*x + c*y) * scale, y: (b*x + d*y) * scale}
	}
	return out
}
func computedMarkerProperty(n *svgNode, key, inherited string, fallbacks []cssCustomPropertyScope) string {
	winner, ok := resolveCSSCascadeCandidates(markerCascadeCandidates(n, key), func(value string) (string, bool) {
		return resolveCSSCustomPropertiesWithFallbacks(n, fallbacks, value, 0)
	})
	if !ok {
		return inherited
	}
	resolved := strings.TrimSpace(winner.value)
	// var() substitution can produce a token stream that was syntactically
	// accepted at specified-value time but is invalid for the Marker
	// reference grammar. Such a declaration is invalid at computed-value
	// time and therefore computes to unset; Marker references are inherited.
	if !validMarkerPropertyValue(resolved) {
		return inherited
	}
	// CSS-wide keywords may be literal or produced by var() substitution.
	// The shared resolver handles revert-layer before this property-specific
	// inherited/initial behavior is applied.
	switch strings.ToLower(resolved) {
	case "initial", "revert":
		return "none"
	case "inherit", "unset":
		return inherited
	default:
		return resolved
	}
}

func computedMarkerReferenceCoordinate(marker *svgNode, key string, extent, origin, fallback, fontSize float64, rootFontSizes ...float64) float64 {
	rootFontSize := 16.0
	if len(rootFontSizes) > 0 {
		rootFontSize = rootFontSizes[0]
	}
	if len(rootFontSizes) > 1 || marker == nil {
		return fallback
	}

	// Read the winning specified declaration before CSS-wide keyword
	// resolution. styleProperty() eagerly resolves inherit to the parent's
	// specified token stream; doing that here loses the element on which an
	// em length must be computed (for example, child inherit of parent's 2em).
	winner, ok := resolveCSSCascadeCandidates(markerReferenceCascadeCandidates(marker, key), func(value string) (string, bool) {
		return resolveCSSCustomPropertiesWithFallbacks(marker, inheritedSVGStyleForNode(marker.parent).customPropertyFallback, value, 0)
	})
	if !ok {
		return fallback
	}
	value := strings.TrimSpace(winner.value)
	switch strings.ToLower(value) {
	case "initial", "unset", "revert":
		return fallback
	case "inherit":
		if marker.parent == nil {
			return fallback
		}
		parentStyle := inheritedSVGStyleForNode(marker.parent)
		return computedMarkerReferenceCoordinate(marker.parent, key, extent, origin, fallback, parentStyle.fontSize, rootFontSize)
	}

	coordinate := markerReferenceCoordinateWithFontMetrics(value, extent, fallback, fontSize, rootFontSize)
	// Percentages and edge/center keywords are positions relative to the
	// viewBox extent. Convert them to absolute viewBox user coordinates by
	// adding its min-x/min-y origin. Explicit lengths are already coordinates.
	lower := strings.ToLower(value)
	if strings.HasSuffix(value, "%") {
		return origin + coordinate
	}
	if strings.HasPrefix(lower, "calc(") || strings.HasPrefix(lower, "min(") ||
		strings.HasPrefix(lower, "max(") || strings.HasPrefix(lower, "clamp(") {
		if parsed, valid := parseSVGCSSMathValue(value, extent, fontSize, rootFontSize); valid && parsed.percentage != 0 {
			return origin + coordinate
		}
	}
	switch lower {
	case "left", "right", "top", "bottom", "center":
		return origin + coordinate
	default:
		return coordinate
	}
}


// markerViewportLength resolves SVG markerWidth/markerHeight values.
// SVG 2 defines a default of 3, permits length-percentage values, disables
// painting for zero, and treats negative values as an error.
func markerViewportLength(raw string, reference float64) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" { return 3, nil }
	var value float64
	if strings.HasSuffix(raw, "%") {
		percent := number(strings.TrimSpace(strings.TrimSuffix(raw, "%")), math.NaN())
		if !finiteMatrixValue(percent) { return 3, nil }
		value = reference * percent / 100
	} else {
		value = parseCSSAbsoluteLength(raw, math.NaN())
	}
	if !finiteMatrixValue(value) { return 3, nil }
	if value < 0 { return 0, fmt.Errorf("negative marker viewport dimension %q", raw) }
	return value, nil
}

// markerPlacementMatrices is the single source of truth for the Marker
// placement transform. The returned viewportWorld maps Marker viewport
// coordinates into the destination's user space; non-scaling-stroke markers
// intentionally use host/device-space vertices and therefore do not prepend
// the referencing element transform.
func markerPlacementMatrices(vertex pathPoint, angleDegrees, unitScale float64, transform matrix, nonScaling bool) (matrix, matrix, error) {
	if !finiteMatrixValue(vertex.x) || !finiteMatrixValue(vertex.y) ||
		!finiteMatrixValue(angleDegrees) || !finiteMatrixValue(unitScale) || unitScale < 0 {
		return matrix{}, matrix{}, ErrUnsupportedTransform
	}
	radians := angleDegrees * math.Pi / 180
	if !finiteMatrixValue(radians) {
		return matrix{}, matrix{}, ErrUnsupportedTransform
	}
	placement := matrix{a: 1, d: 1, e: vertex.x, f: vertex.y}.
		mul(matrix{a: math.Cos(radians), b: math.Sin(radians), c: -math.Sin(radians), d: math.Cos(radians)}).
		mul(matrix{a: unitScale, d: unitScale})
	if !placement.finite() {
		return matrix{}, matrix{}, ErrUnsupportedTransform
	}
	if nonScaling {
		return placement, placement, nil
	}
	if !transform.finite() {
		return matrix{}, matrix{}, ErrUnsupportedTransform
	}
	viewportWorld, err := multiplyFiniteMatrices(transform, placement)
	if err != nil {
		return matrix{}, matrix{}, ErrUnsupportedTransform
	}
	return placement, viewportWorld, nil
}

// markerViewportContentMatrix maps Marker content coordinates through the
// shared nested-SVG viewport/viewBox algorithm, then applies refX/refY in the
// mapped Marker content coordinate system.
// markerViewportClipMatrix keeps the Marker viewport clip attached to the
// reference point. refX/refY move the viewport's origin relative to the host
// vertex just as they move Marker content; clipping against the unshifted
// viewportWorld incorrectly discards content for out-of-range reference
// coordinates.
// markerReferencePointInViewport maps refX/refY from Marker viewBox user
// coordinates into the Marker viewport. The alignment offset is significant:
// with meet/slice, subtracting only the scaled reference coordinate leaves the
// reference point displaced from the host vertex.
func markerReferencePointInViewport(markerSVG *svgNode, width, height, refX, refY float64) (float64, float64, error) {
	// Use the same viewport/viewBox implementation as Marker content painting.
	// Maintaining a second preserveAspectRatio implementation here risks
	// diverging at xMax/yMax alignment and meet/slice edge cases.
	viewWorld, visible, err := nestedSVGViewportMatrix(
		markerSVG, matrix{a: 1, d: 1}, width, height, width, height, 16, 16,
	)
	if err != nil {
		return 0, 0, err
	}
	if !visible {
		// A non-rendering viewport (for example a zero viewBox) is not an
		// error; the Marker simply paints nothing.
		return 0, 0, nil
	}
	mappedX := math.FMA(viewWorld.a, refX, math.FMA(viewWorld.c, refY, viewWorld.e))
	mappedY := math.FMA(viewWorld.b, refX, math.FMA(viewWorld.d, refY, viewWorld.f))
	if !finiteMatrixValue(mappedX) || !finiteMatrixValue(mappedY) {
		return 0, 0, ErrUnsupportedTransform
	}
	return mappedX, mappedY, nil
}

// markerViewportClipMatrix keeps the Marker viewport clip attached to the
// mapped reference point. refX/refY are expressed in viewBox user coordinates,
// so the viewBox origin and preserveAspectRatio alignment must be included.
func markerViewportClipMatrix(markerSVG *svgNode, viewportWorld matrix, width, height, refX, refY float64) (matrix, error) {
	offsetX, offsetY, err := markerReferencePointInViewport(markerSVG, width, height, refX, refY)
	if err != nil {
		return matrix{}, err
	}
	clipTransform, err := multiplyFiniteMatrices(viewportWorld, matrix{a: 1, d: 1, e: -offsetX, f: -offsetY})
	if err != nil {
		return matrix{}, fmt.Errorf("%w: invalid Marker viewport clip transform", ErrUnsupportedTransform)
	}
	return clipTransform, nil
}

func markerViewportContentMatrix(markerSVG *svgNode, viewportWorld matrix, width, height, refX, refY, fontSize, rootFontSize float64) (matrix, bool, error) {
	// First map the viewBox reference point into viewport coordinates. The
	// reference translation belongs after the viewBox mapping, not before it:
	// M * translate(-ref) leaves M's viewBox-origin offset behind, whereas
	// translate(-M(ref)) * M places the reference point exactly at viewport
	// origin for every viewBox origin and preserveAspectRatio mode.
	mappedRefX, mappedRefY, err := markerReferencePointInViewport(markerSVG, width, height, refX, refY)
	if err != nil {
		return matrix{}, false, err
	}
	viewMapping, visible, err := nestedSVGViewportMatrix(
		markerSVG, matrix{a: 1, d: 1}, width, height, width, height, fontSize, rootFontSize,
	)
	if err != nil || !visible {
		return viewMapping, visible, err
	}
	contentPlacement, err := multiplyFiniteMatrices(
		viewportWorld,
		matrix{a: 1, d: 1, e: -mappedRefX, f: -mappedRefY},
	)
	if err != nil {
		return matrix{}, false, fmt.Errorf("%w: invalid Marker reference point placement", ErrUnsupportedTransform)
	}
	contentWorld, err := multiplyFiniteMatrices(contentPlacement, viewMapping)
	if err != nil {
		return matrix{}, false, fmt.Errorf("%w: invalid Marker viewBox content transform", ErrUnsupportedTransform)
	}
	return contentWorld, true, nil
}

// markerPaintBoundsInHostSpace maps a Marker child's local paint bounds
// through the exact content matrix used by renderMarkers. When clipToViewport
// is true, the result is intersected with the Marker viewport in host space;
// overflow-visible callers must pass false.
func markerPaintBoundsWithClipInHostSpace(contentBounds floatBounds, viewWorld matrix,
	contentClip floatBounds, hasContentClip bool, viewportBounds floatBounds, clipToViewport bool) (floatBounds, bool) {
	if !contentBounds.valid {
		return floatBounds{}, true
	}
	if !contentBounds.finite() || !viewWorld.finite() {
		return floatBounds{}, false
	}
	var mapped floatBounds
	if err := mapped.addBoundsChecked(contentBounds, viewWorld); err != nil {
		return floatBounds{}, false
	}
	// clip:rect() is defined in the mapped Marker content user space. Map
	// its rectangle with the same viewBox/ref-adjusted matrix as child paint.
	if hasContentClip {
		if !contentClip.valid {
			return floatBounds{}, true
		}
		var mappedClip floatBounds
		if !contentClip.finite() || mappedClip.addBoundsChecked(contentClip, viewWorld) != nil {
			return floatBounds{}, false
		}
		mapped = intersectFloatBounds(mapped, mappedClip)
		if !mapped.valid {
			return floatBounds{}, true
		}
	}
	if clipToViewport {
		if !viewportBounds.finite() {
			return floatBounds{}, false
		}
		mapped = intersectFloatBounds(mapped, viewportBounds)
	}
	return mapped, true
}

// markerPaintBoundsInHostSpace maps Marker child paint through the shared
// content transform and optionally clips it to the independently mapped
// viewport. Content clip geometry, when present, is handled by the extended
// helper above.
func markerPaintBoundsInHostSpace(contentBounds floatBounds, viewWorld matrix, viewportBounds floatBounds, clipToViewport bool) (floatBounds, bool) {
	return markerPaintBoundsWithClipInHostSpace(contentBounds, viewWorld, floatBounds{}, false, viewportBounds, clipToViewport)
}

// markerViewportBoundsInHostSpace returns the Marker viewport rectangle
// transformed by the placement matrix into host coordinates. It is kept
// separate from content mapping because viewBox/refX/refY affect child content,
// but do not change the viewport's host-space clipping rectangle.
func markerViewportBoundsInHostSpace(viewportWorld matrix, width, height float64) (floatBounds, bool) {
	if !viewportWorld.finite() || !finiteMatrixValue(width) || !finiteMatrixValue(height) || width <= 0 || height <= 0 {
		return floatBounds{}, false
	}
	local := floatBounds{minX: 0, minY: 0, maxX: width, maxY: height, valid: true}
	var mapped floatBounds
	if err := mapped.addBoundsChecked(local, viewportWorld); err != nil {
		return floatBounds{}, false
	}
	return mapped, true
}

// markerResourcePaintBoundsInHostSpace composes the two distinct Marker
// coordinate mappings: child paint uses the viewBox/ref-adjusted content
// matrix, while viewport clipping uses placement only. Requiring both
// transforms here prevents callers from accidentally clipping content against
// a viewBox-transformed rectangle or skipping viewport validation for visible
// overflow.
func markerResourcePaintBoundsInHostSpace(contentBounds floatBounds, viewWorld, viewportWorld matrix,
	width, height float64, clipToViewport bool) (floatBounds, bool) {
	viewportBounds, ok := markerViewportBoundsInHostSpace(viewportWorld, width, height)
	if !ok {
		return floatBounds{}, false
	}
	return markerPaintBoundsInHostSpace(contentBounds, viewWorld, viewportBounds, clipToViewport)
}

 
// markerResourcePaintBoundsWithClipInHostSpace composes content mapping,
// optional content-space clip:rect(), and the placement-only viewport clip.
// A false hasContentClip means no clip:rect() was specified (including auto).
func markerResourcePaintBoundsWithClipInHostSpace(contentBounds floatBounds, viewWorld, viewportWorld matrix,
	width, height float64, contentClip floatBounds, hasContentClip, clipToViewport bool) (floatBounds, bool) {
	viewportBounds, ok := markerViewportBoundsInHostSpace(viewportWorld, width, height)
	if !ok {
		return floatBounds{}, false
	}
	return markerPaintBoundsWithClipInHostSpace(contentBounds, viewWorld, contentClip,
		hasContentClip, viewportBounds, clipToViewport)
}

// renderMarkers retains the historical helper signature for focused tests.
// The object bounds are derived from the supplied marker paths when omitted.
func renderMarkers(dst *image.RGBA, node *svgNode, paths [][]pathPoint, closed []bool, incoming, outgoing [][]pathPoint, style svgStyle, transform matrix, gradients map[string]*svgGradient, patterns map[string]*svgPattern, ids map[string]*svgNode, useStack, clipStack map[string]bool, budget *temporarySurfaceBudget) error {
	objectBounds, _ := geometryFloatBounds(paths)
	return renderMarkersWithBounds(dst, node, paths, objectBounds, closed, incoming, outgoing, style, transform, gradients, patterns, ids, useStack, clipStack, budget)
}

func renderMarkersWithBounds(dst *image.RGBA, node *svgNode, paths [][]pathPoint, objectBounds floatBounds, closed []bool, incoming,outgoing [][]pathPoint, style svgStyle, transform matrix, gradients map[string]*svgGradient, patterns map[string]*svgPattern, ids map[string]*svgNode, useStack, clipStack map[string]bool, budget *temporarySurfaceBudget) error {
	// Multiple marker roles can occupy the same path vertex. Preserve the
	// pre-marker destination at covered pixels so a later marker replaces the
	// earlier marker there instead of blending independent antialias coverage
	// masks as though they were separate translucent shapes.
	coincidentBases := make(map[pathPoint]map[int][4]uint8)
	coincidentSeen := make(map[pathPoint]bool)
	for _, spec := range []struct{attr string; position int}{ {"marker-start",0}, {"marker-mid",1}, {"marker-end",2} } {
		raw:=strings.TrimSpace([]string{style.markerStart,style.markerMid,style.markerEnd}[spec.position])
		if raw=="" || strings.EqualFold(raw,"none") { continue }
		id:=svgNodeCSSURLReference(node, raw)
		marker:=ids[id]
		if marker==nil || marker.name!="marker" { continue }
		if useStack[id] { continue }
		if activeSVGReferenceDepth(useStack, clipStack, budget)>=maxSVGReferenceDepth { return ErrDocumentTooComplex }
		leaveMarkerReference := enterSVGReferenceStackWithBudget(useStack, id, budget)
		defer leaveMarkerReference()
		units:=strings.TrimSpace(marker.attrs["markerUnits"])
		unitScale:=1.0
		// markerUnits is an enumerated SVG attribute whose invalid value
		// defaults to strokeWidth; malformed author input must not abort the
		// entire SVG render.
		if units!="userSpaceOnUse" { unitScale=style.strokeWidth }
		width,widthErr:=markerViewportLength(marker.attrs["markerWidth"],budget.viewportWidth)
		height,heightErr:=markerViewportLength(marker.attrs["markerHeight"],budget.viewportHeight)
		if widthErr!=nil || heightErr!=nil {
			leaveMarkerReference()
			if widthErr!=nil { return widthErr }
			return heightErr
		}
		if width==0 || height==0 { leaveMarkerReference();continue }
		refWidth,refHeight:=width,height
		viewBoxX,viewBoxY,viewBoxWidth,viewBoxHeight,hasViewBox,viewBoxErr:=parseViewBox(marker.attrs["viewBox"])
		if viewBoxErr!=nil { leaveMarkerReference();return viewBoxErr }
		if hasViewBox { refWidth,refHeight=viewBoxWidth,viewBoxHeight } else { viewBoxX,viewBoxY=0,0 }
		markerStyle:=styleFor(marker,style)
		rootFontSize:=rootComputedFontSize(marker)
		refX,refY:=computedMarkerReferenceCoordinate(marker,"refX",refWidth,viewBoxX,0,markerStyle.fontSize,rootFontSize),computedMarkerReferenceCoordinate(marker,"refY",refHeight,viewBoxY,0,markerStyle.fontSize,rootFontSize)
		orient:=marker.attrs["orient"]
		nonScalingMarker:=(units=="" || units=="strokeWidth") && strings.EqualFold(nodeProperty(node,"vector-effect"),"non-scaling-stroke")
markerPaths,markerIncoming,markerOutgoing:=paths,incoming,outgoing
if nonScalingMarker {
 markerPaths=make([][]pathPoint,len(paths)); markerIncoming=make([][]pathPoint,len(incoming)); markerOutgoing=make([][]pathPoint,len(outgoing))
 for i,points:=range paths { markerPaths[i]=transformFloatPoints(points,transform) }
 for i,vectors:=range incoming { markerIncoming[i]=transformMarkerVectors(vectors,transform) }
 for i,vectors:=range outgoing { markerOutgoing[i]=transformMarkerVectors(vectors,transform) }
}
		for pi,points:=range paths {
			if len(points)==0 {continue}
			indices:=[]int{}
			switch spec.position {
			case 0:
				// marker-start belongs to the first vertex of the entire shape,
				// not the first vertex of every subpath.
				if pi==0 { indices=append(indices,0) }
			case 2:
				// marker-end belongs to the final vertex of the entire shape,
				// not the final vertex of every subpath.
				if pi==len(paths)-1 { indices=append(indices,len(points)-1) }
			default:
				// marker-mid applies to every vertex except the first and last
				// vertices of the complete path data. Subpath boundaries inside
				// the path are ordinary mid vertices, including both ends of a
				// closed intermediate subpath.
				for i:=range points {
					if pi==0 && i==0 { continue }
					if pi==len(paths)-1 && i==len(points)-1 { continue }
					indices=append(indices,i)
				}
			}
			for _,index:=range indices {
                orientationPoints:=points; if nonScalingMarker { orientationPoints=markerPaths[pi] }
                var in,out []pathPoint
                if nonScalingMarker { if pi<len(markerIncoming){in=markerIncoming[pi]};if pi<len(markerOutgoing){out=markerOutgoing[pi]} } else { if pi<len(incoming){in=incoming[pi]};if pi<len(outgoing){out=outgoing[pi]} }
                // A marker-start at the seam of a closed subpath uses the
                // join direction at that vertex. This matters when a drawing
                // command continues implicitly after closepath: the closing
                // tangent and continuation tangent form the seam bisector.
                // An explicit moveto has no continuation, so the join falls
                // back to the closing tangent.
                orientationPosition := spec.position
                if spec.position == 0 && pi < len(closed) && closed[pi] {
                    orientationPosition = 1
                }
                angle := markerOrientationForPlacement(
                    orient, orientationPoints, in, out, index,
                    pi < len(closed) && closed[pi], spec.position, orientationPosition,
                )
                vertex:=points[index];if nonScalingMarker {vertex=markerPaths[pi][index]}
                _,viewportWorld,placementErr:=markerPlacementMatrices(vertex,angle,unitScale,transform,nonScalingMarker)
                if placementErr!=nil{leaveMarkerReference();return placementErr}
				// A marker establishes its own viewport. Render into an isolated
				// surface so the viewport can clip overflow before compositing.
				layer,release,allocErr:=budget.allocate(dst.Bounds());if allocErr!=nil{leaveMarkerReference();return allocErr}
				markerSVG:=*marker
				markerSVG.name="svg"
				markerSVG.attrs=make(map[string]string,len(marker.attrs)+2)
				for key,value:=range marker.attrs { markerSVG.attrs[key]=value }
				delete(markerSVG.attrs,"x");delete(markerSVG.attrs,"y")
				markerSVG.attrs["width"]=strconv.FormatFloat(width,'g',-1,64)
				markerSVG.attrs["height"]=strconv.FormatFloat(height,'g',-1,64)
				viewWorld,visible,mapErr:=markerViewportContentMatrix(&markerSVG,viewportWorld,width,height,refX,refY,markerStyle.fontSize,rootFontSize)
				if mapErr!=nil { release();leaveMarkerReference();return mapErr }
				viewportClipWorld, clipMatrixErr := markerViewportClipMatrix(&markerSVG, viewportWorld, width, height, refX, refY)
				if clipMatrixErr != nil { release(); leaveMarkerReference(); return clipMatrixErr }
				if visible {
					// Marker content inherits from the marker's own tree, not from
					// the referencing graphics element. Only context paint is
					// transferred across this boundary.
					markerContext:=inheritedSVGStyleForNode(marker.parent)
					// Capture the host viewport before Marker content installs its
					// own viewport below. Context-paint Pattern percentage x/y
					// coordinates are relative to the referencing graphics element's
					// active SVG viewport, not the Marker viewBox.
					markerContext.contextPaintViewportWidth=budget.viewportWidth
					markerContext.contextPaintViewportHeight=budget.viewportHeight
					markerContext.contextPaintViewportOriginX=budget.viewportOriginX
					markerContext.contextPaintViewportOriginY=budget.viewportOriginY
					markerContext.contextPaintViewportSet=budget.viewportWidth>0 && budget.viewportHeight>0
					markerContext.contextFill,markerContext.contextFillRef=style.fill,style.fillRef
					markerContext.contextFillBounds,markerContext.contextFillTransform,markerContext.contextFillUserTransform=style.fillPaintBounds,style.fillPaintTransform,style.fillPaintUserTransform
					if !style.fillPaintContext {
						// A host paint server using objectBoundingBox needs the
						// referencing graphics element's geometry bounds. These are
						// independent of the Marker viewport and are not stored in
						// the ordinary computed style for non-contextual paints.
						markerContext.contextFillBounds=objectBounds
						// The host paint is evaluated in the referencing graphics
						// element's user coordinate system. Marker placement and
						// viewBox mapping position the marker geometry, but must not
						// re-anchor a userSpaceOnUse context paint to the marker.
						markerContext.contextFillTransform=transform
						markerContext.contextFillUserTransform=transform
					}
					markerContext.contextStroke,markerContext.contextStrokeRef=style.stroke,style.strokeRef
					markerContext.contextStrokeBounds,markerContext.contextStrokeTransform,markerContext.contextStrokeUserTransform=style.strokePaintBounds,style.strokePaintTransform,style.strokePaintUserTransform
					if !style.strokePaintContext {
						// objectBoundingBox context-stroke uses the host geometry,
						// not the Marker child path's bounds or Marker viewport.
						markerContext.contextStrokeBounds=objectBounds
						// Keep context-stroke in the host graphics element's user
						// coordinate system; marker-local transforms affect only
						// the geometry consuming that paint.
						markerContext.contextStrokeTransform=transform
						markerContext.contextStrokeUserTransform=transform
					}
					markerStyle:=styleFor(marker,markerContext)
					markerXHeight,xHeightErr:=svgComputedFontXHeight(markerStyle,budget)
					if xHeightErr!=nil { release();leaveMarkerReference();return xHeightErr }
					markerStyle.xHeight=markerXHeight
					markerOpacity:=markerStyle.opacity
					markerStyle.opacity=1
					// Marker-level paint effects apply to the Marker as one
					// composited resource, not independently to each child. Route
					// the complete child list through the ordinary container effect
					// pipeline while retaining the original Marker-computed values
					// (including CSS custom-property inheritance) in markerStyle.
					effectAttrs := make(map[string]string, 1)
					effectDeclarations := make([]string, 0, 3)
					for _, property := range []string{"clip-path", "mask", "filter"} {
						if value, ok := styleProperty(marker, property); ok {
							// The synthetic effect group is detached from the Marker
							// DOM tree. Resolve var() while the original Marker node
							// and its computed custom-property inheritance are still
							// available; otherwise declarations such as
							// clip-path: var(--marker-clip) become invalid on the
							// detached group and the root effect is silently lost.
							if resolved, valid := resolveCSSCustomPropertiesWithFallbacks(
								marker, markerStyle.customPropertyFallback, value, 0,
							); valid {
								value = resolved
							} else {
								value = "none"
							}
							// These are already-computed Marker root values. Store
							// them as inline declarations on the detached group so
							// stylesheet selectors matching the synthetic <g> cannot
							// replace them (notably an invalid var() must stay none).
							effectDeclarations = append(effectDeclarations, property+":"+value+"!important")
						}
					}
					if len(effectDeclarations) > 0 {
						effectAttrs["style"] = strings.Join(effectDeclarations, ";")
					}
					effectGroup := &svgNode{
						name: "g", namespaceURI: marker.namespaceURI,
						attrs: effectAttrs, children: marker.children,
					}
					// Host graphics effects constrain the complete Marker paint, just
					// as they constrain the host's own geometry. Keep Marker-local
					// effects on the inner group and apply host effects outside it so
					// ClipPath and Mask intersect on the composited marker result.
					hostEffectAttrs := make(map[string]string, 3)
					for _, property := range []string{"clip-path", "mask", "filter"} {
						if value, ok := styleProperty(node, property); ok {
							hostEffectAttrs[property] = value
						}
					}
					if len(hostEffectAttrs) > 0 {
						// Host effects use host user coordinates. Keep this group at
						// the host transform and map Marker content into its child.
						hostInverse, invertible := inverseAffineMatrix(transform)
						if !invertible {
							release()
							leaveMarkerReference()
							return fmt.Errorf("%w: singular marker host transform", ErrUnsupportedTransform)
						}
						relativeMarkerMatrix, matrixErr := multiplyFiniteMatrices(hostInverse, viewWorld)
						if matrixErr != nil {
							release()
							leaveMarkerReference()
							return fmt.Errorf("%w: %v", ErrUnsupportedTransform, matrixErr)
						}
						markerContent := &svgNode{
							name: "g", namespaceURI: marker.namespaceURI,
							attrs: map[string]string{"transform": fmt.Sprintf("matrix(%s %s %s %s %s %s)",
								strconv.FormatFloat(relativeMarkerMatrix.a, 'g', -1, 64),
								strconv.FormatFloat(relativeMarkerMatrix.b, 'g', -1, 64),
								strconv.FormatFloat(relativeMarkerMatrix.c, 'g', -1, 64),
								strconv.FormatFloat(relativeMarkerMatrix.d, 'g', -1, 64),
								strconv.FormatFloat(relativeMarkerMatrix.e, 'g', -1, 64),
								strconv.FormatFloat(relativeMarkerMatrix.f, 'g', -1, 64))},
							children: []*svgNode{effectGroup},
						}
						effectGroup = &svgNode{
							name: "g", namespaceURI: node.namespaceURI,
							attrs: hostEffectAttrs, children: []*svgNode{markerContent},
						}
					}
					var renderErr error
					if len(hostEffectAttrs) == 0 {
						// Render Marker children directly in the already-computed
						// Marker content coordinate system. The final compositor
						// below applies the viewport boundary for hidden/scroll
						// overflow, while visible overflow bypasses that boundary.
						// Routing hidden content through a synthetic nested <svg>
						// applies a second viewBox/placement transform to paint-server
						// sampling, shifting userSpaceOnUse Pattern phase.
						restoreViewport := budget.pushViewport(refWidth, refHeight, viewBoxX, viewBoxY)
						renderErr = renderNode(layer, effectGroup, markerStyle, viewWorld,
							gradients, patterns, ids, useStack, clipStack, budget)
						restoreViewport()
					} else {
						// Host effects are evaluated in host user space. Preserve the
						// established host-effect transform path; Marker-local effects
						// remain inside effectGroup.
						restoreViewport := budget.pushViewport(refWidth, refHeight, viewBoxX, viewBoxY)
						renderErr = renderNode(layer, effectGroup, markerStyle, transform,
							gradients, patterns, ids, useStack, clipStack, budget)
						restoreViewport()
					}
					if renderErr != nil {
						release()
						leaveMarkerReference()
						return renderErr
					}
					clipBounds, hasClipRect := svg11ClipBounds(markerStyle.clip, &markerSVG, width, height, markerStyle.fontSize, markerStyle.xHeight)
					// The legacy SVG 1.1 clip property is distinct from the
					// Marker overflow property. An explicitly specified clip:auto
					// constrains the Marker to its viewport even when overflow is
					// visible; an omitted clip property retains the SVG overflow
					// behavior for compatibility with existing Marker content.
					_, clipSpecified := resolveSVGClipCascade(marker, markerContext)
					clipAuto := clipSpecified && strings.EqualFold(strings.TrimSpace(markerStyle.clip), "auto")
					if !hasClipRect {
						prepareCoincidentMarkerPaint(dst, layer, points[index], coincidentBases, coincidentSeen)
					}
					if hasClipRect {
						// clip:rect() is an explicit clipping region in mapped
						// Marker content user space. Intersect it with the viewport
						// when either clip:auto or Marker overflow requires it.
						applyViewport := clipAuto || !markerOverflowAllowsVisible(marker)
						if err:=compositeNestedSVGClip(dst,layer,viewportClipWorld,0,0,width,height,applyViewport,viewWorld,clipBounds,markerOpacity);err!=nil {
							release();leaveMarkerReference();return err
						}
					} else if markerOverflowAllowsVisible(marker) && !clipAuto {
						// With no explicit clip:auto, visible Marker overflow may
						// extend beyond the viewport.
						compositeOpacity(dst,layer,markerOpacity)
					} else if err:=compositeNestedSVGViewport(dst,layer,viewportClipWorld,0,0,width,height,markerOpacity);err!=nil {
						release();leaveMarkerReference();return err
					}
				}
				release()
			}
		}
		leaveMarkerReference()
	}
	return nil
}



// prepareCoincidentMarkerPaint makes later marker roles at the same path
// vertex replace earlier marker pixels while preserving the destination that
// existed before the first marker at that vertex. Pixels untouched by the
// current marker remain unchanged, so transparent parts of a later marker do
// not erase earlier paint.
func prepareCoincidentMarkerPaint(dst, layer *image.RGBA, anchor pathPoint, bases map[pathPoint]map[int][4]uint8, seen map[pathPoint]bool) {
	base := bases[anchor]
	if base == nil {
		base = make(map[int][4]uint8)
		bases[anchor] = base
	}
	bounds := dst.Bounds().Intersect(layer.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			i := layer.PixOffset(x, y)
			if layer.Pix[i+3] == 0 {
				continue
			}
			di := dst.PixOffset(x, y)
			if seen[anchor] {
				if original, ok := base[di]; ok {
					dst.Pix[di], dst.Pix[di+1], dst.Pix[di+2], dst.Pix[di+3] = original[0], original[1], original[2], original[3]
				} else {
					base[di] = [4]uint8{dst.Pix[di], dst.Pix[di+1], dst.Pix[di+2], dst.Pix[di+3]}
				}
			} else {
				base[di] = [4]uint8{dst.Pix[di], dst.Pix[di+1], dst.Pix[di+2], dst.Pix[di+3]}
			}
		}
	}
	seen[anchor] = true
}

// ellipseMarkerGeometry returns the four quarter-arc vertices of the SVG 2
// equivalent path for circle and ellipse, plus their analytic arc tangents.
// Adaptive polygon samples remain exclusively a rasterization detail.
func ellipseMarkerGeometry(cx, cy, rx, ry float64) ([]pathPoint, []pathPoint, []pathPoint) {
	points := []pathPoint{
		{x: cx + rx, y: cy},
		{x: cx, y: cy + ry},
		{x: cx - rx, y: cy},
		{x: cx, y: cy - ry},
		{x: cx + rx, y: cy},
	}
	tangents := []pathPoint{
		{x: 0, y: ry},
		{x: -rx, y: 0},
		{x: 0, y: -ry},
		{x: rx, y: 0},
		{x: 0, y: ry},
	}
	incoming := append([]pathPoint(nil), tangents...)
	outgoing := append([]pathPoint(nil), tangents...)
	return points, incoming, outgoing
}



// markerOverflowAllowsVisible resolves the CSS overflow value for a marker.
// The SVG UA stylesheet defaults marker elements to hidden, but the CSS
// initial value is auto (which SVG treats as visible when no scroll UI exists).
// Keeping those defaults distinct is important for CSS-wide keywords.
func markerOverflowAllowsVisible(marker *svgNode) bool {
	value := markerOverflowCascadeValue(marker)
	return markerOverflowValueAllowsVisible(value, marker.parent)
}

// markerOverflowCascadeValue filters invalid values before sorting the
// declarations. CSS Cascade requires invalid declarations to be removed
// before the cascade, so an invalid high-specificity declaration cannot
// mask a lower-priority valid declaration.
func markerOverflowCascadeValue(marker *svgNode) string {
	// Reuse the shared author cascade collector so Marker overflow observes
	// selector-list specificity, cross-style layer ordering, and the same
	// normal/important layer ranking as the rest of the renderer.
	candidates := cssCascadeCandidates(marker, "overflow")
	// Invalid declarations are discarded before cascade ranking. Otherwise a
	// later or more-specific invalid value (including the SVG-incompatible
	// "clip" keyword) can mask a lower-priority valid declaration.
	validCandidates := candidates[:0]
	for _, candidate := range candidates {
		if validMarkerOverflowValue(candidate.value) {
			validCandidates = append(validCandidates, candidate)
		}
	}
	candidates = validCandidates

	// Keep the presentation attribute as a lower-origin fallback rather
	// than manufacturing a CSS layer for it. In particular, an author
	// revert-layer must roll back author declarations without accidentally
	// treating the presentation hint as a named layer.
	presentationValue, hasPresentation := marker.attrs["overflow"]
	if hasPresentation && !validMarkerOverflowValue(presentationValue) {
		presentationValue = "auto"
	}

	// Re-run the cascade after each revert-layer rollback. A rollback removes
	// declarations from the winning layer identity (or the style attribute),
	// then exposes the next candidate in the ordinary cascade order.
	for len(candidates) > 0 {
		bestIndex := 0
		for i := 1; i < len(candidates); i++ {
			if cssCascadeCandidateWins(candidates[i], candidates[bestIndex]) {
				bestIndex = i
			}
		}
		best := candidates[bestIndex]
		if strings.ToLower(strings.TrimSpace(best.value)) != "revert-layer" {
			return best.value
		}

		filtered := candidates[:0]
		if best.inline {
			for _, item := range candidates {
				if !item.inline {
					filtered = append(filtered, item)
				}
			}
		} else if best.layer != "" {
			for _, item := range candidates {
				if item.layer != best.layer {
					filtered = append(filtered, item)
				}
			}
		} else {
			// An unlayered author revert-layer rolls back only the implicit
			// unlayered author layer, preserving explicitly layered rules.
			for _, item := range candidates {
				if item.layer != "" {
					filtered = append(filtered, item)
				}
			}
		}
		candidates = filtered
	}
	if hasPresentation {
		return presentationValue
	}
	return "hidden" // SVG UA stylesheet: marker { overflow: hidden }
}

func validMarkerOverflowValue(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "visible", "auto", "hidden", "scroll", "inherit", "initial", "unset", "revert", "revert-layer":
		return true
	default:
		return false
	}
}

func markerOverflowValueAllowsVisible(raw string, parent *svgNode) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "visible", "auto", "initial", "unset":
		return true
	case "inherit":
		if parent == nil {
			return true // inherited from the initial value on the document root
		}
		value, found := markerOverflowParentComputedValue(parent)
		if !found {
			return true // CSS initial value is auto
		}
		return markerOverflowValueAllowsVisible(value, parent.parent)
	case "revert":
		return false // revert exposes the SVG UA marker rule (hidden)
	default:
		return false // hidden or scroll
	}
}

// markerOverflowParentComputedValue resolves the parent's author cascade
// without applying SVG presentation-attribute applicability filtering.
// Non-rendering containers such as <defs> still participate in CSS
// inheritance: a computed overflow value on <defs> is inherited by a Marker
// that explicitly specifies overflow:inherit.
func markerOverflowParentComputedValue(parent *svgNode) (string, bool) {
	if parent == nil {
		return "", false
	}
	candidates := cssCascadeCandidates(parent, "overflow")
	valid := candidates[:0]
	for _, candidate := range candidates {
		if validMarkerOverflowValue(candidate.value) {
			valid = append(valid, candidate)
		}
	}
	candidates = valid
	for len(candidates) > 0 {
		best := 0
		for i := 1; i < len(candidates); i++ {
			if cssCascadeCandidateWins(candidates[i], candidates[best]) {
				best = i
			}
		}
		winner := candidates[best]
		value := strings.ToLower(strings.TrimSpace(winner.value))
		if value != "revert-layer" {
			if value == "revert" {
				return "auto", true
			}
			if value == "initial" || value == "unset" {
				return "auto", true
			}
			if value == "inherit" {
				return markerOverflowParentComputedValue(parent.parent)
			}
			return winner.value, true
		}
		filtered := candidates[:0]
		for _, candidate := range candidates {
			if winner.inline {
				if !candidate.inline {
					filtered = append(filtered, candidate)
				}
			} else if candidate.layer != winner.layer {
				filtered = append(filtered, candidate)
			}
		}
		candidates = filtered
	}
	if value, ok := parent.attrs["overflow"]; ok {
		if !validMarkerOverflowValue(value) {
			return "auto", true
		}
		return value, true
	}
	return "", false
}
