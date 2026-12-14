package svg2image

import (
	"errors"
	"fmt"
	"math"
	"strings"
)

// floatBounds stores geometry-space bounds without rounding to raster pixels.
// The valid bit distinguishes an empty geometry from a zero-area geometry.
type floatBounds struct {
	minX, minY, maxX, maxY float64
	valid bool
}

func (b floatBounds) finite() bool {
	return b.valid && finiteMatrixValue(b.minX) && finiteMatrixValue(b.minY) &&
		finiteMatrixValue(b.maxX) && finiteMatrixValue(b.maxY) &&
		b.maxX >= b.minX && b.maxY >= b.minY
}

func (b floatBounds) usable() bool {
	return b.finite() && b.maxX > b.minX && b.maxY > b.minY
}

func (b floatBounds) width() float64 {
	if !b.finite() { return math.NaN() }
	return b.maxX - b.minX
}

func (b floatBounds) height() float64 {
	if !b.finite() { return math.NaN() }
	return b.maxY - b.minY
}

func (b *floatBounds) addPoint(x, y float64) {
	if !finiteMatrixValue(x) || !finiteMatrixValue(y) { return }
	if !b.valid {
		b.minX, b.maxX, b.minY, b.maxY = x, x, y, y
		b.valid = true
		return
	}
	b.minX = math.Min(b.minX, x)
	b.maxX = math.Max(b.maxX, x)
	b.minY = math.Min(b.minY, y)
	b.maxY = math.Max(b.maxY, y)
}

// addBoundsChecked maps the four corners of another axis-aligned bound and
// rejects transform overflow rather than silently dropping invalid corners.
func (b *floatBounds) addBoundsChecked(other floatBounds, transform matrix) error {
	if !other.valid { return nil }
	if !other.finite() || !transform.finite() {
		return fmt.Errorf("%w: non-finite geometry bounds transform", ErrUnsupportedTransform)
	}
	for _, point := range [][2]float64{
		{other.minX, other.minY}, {other.maxX, other.minY},
		{other.maxX, other.maxY}, {other.minX, other.maxY},
	} {
		x, y := transform.point(point[0], point[1])
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) {
			return fmt.Errorf("%w: geometry bounds transform overflow", ErrUnsupportedTransform)
		}
		b.addPoint(x, y)
	}
	return nil
}

func (b *floatBounds) addBounds(other floatBounds, transform matrix) {
	_ = b.addBoundsChecked(other, transform)
}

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
	return bounds, found && bounds.finite()
}

func nodeTransform(n *svgNode) (matrix, error) {
	if n == nil { return identity(), nil }
	if raw := strings.TrimSpace(n.attrs["transform"]); raw != "" {
		return parseTransformList(raw)
	}
	return identity(), nil
}

// nodeGeometryBounds computes the untransformed geometry bounds of a node.
// Group child transforms are applied while combining their bounds; the node's
// own transform is returned separately by nodeTransform.
func nodeGeometryBounds(n *svgNode, ids map[string]*svgNode, useStack map[string]bool) (floatBounds, error) {
	var bounds floatBounds
	if n == nil { return bounds, nil }
	if strings.EqualFold(nodeProperty(n, "display"), "none") { return bounds, nil }
	switch n.name {
	case "rect", "image":
		x, y := number(n.attrs["x"], 0), number(n.attrs["y"], 0)
		w, h := number(n.attrs["width"], 0), number(n.attrs["height"], 0)
		if w < 0 || h < 0 { return bounds, errors.New("negative rectangle dimensions") }
		bounds.addPoint(x, y)
		bounds.addPoint(x+w, y+h)
	case "circle", "ellipse":
		cx, cy := number(n.attrs["cx"], 0), number(n.attrs["cy"], 0)
		rx, ry := number(n.attrs["r"], 0), number(n.attrs["r"], 0)
		if n.name == "ellipse" {
			rx, ry = number(n.attrs["rx"], 0), number(n.attrs["ry"], 0)
		}
		if rx < 0 || ry < 0 { return bounds, errors.New("negative ellipse radius") }
		bounds.addPoint(cx-rx, cy-ry)
		bounds.addPoint(cx+rx, cy+ry)
	case "line":
		bounds.addPoint(number(n.attrs["x1"], 0), number(n.attrs["y1"], 0))
		bounds.addPoint(number(n.attrs["x2"], 0), number(n.attrs["y2"], 0))
	case "polygon", "polyline":
		for _, point := range parseFloatPoints(n.attrs["points"]) {
			bounds.addPoint(point.x, point.y)
		}
	case "path":
		pathBounds, err := exactPathBounds(n.attrs["d"])
		if err != nil { return bounds, fmt.Errorf("invalid path data: %w", err) }
		bounds = pathBounds
	case "use":
		href := strings.TrimSpace(n.attrs["href"])
		if href == "" { href = strings.TrimSpace(n.attrs["xlink:href"]) }
		id := strings.TrimPrefix(strings.Trim(href, "'\""), "#")
		if id != "" && id != href && !useStack[id] {
			if len(useStack) >= maxSVGReferenceDepth { return bounds, ErrDocumentTooComplex }
			target := ids[id]
			if target != nil {
				useStack[id] = true
				targetBounds, err := nodeGeometryBounds(target, ids, useStack)
				delete(useStack, id)
				if err != nil { return bounds, err }
				targetTransform, err := nodeTransform(target)
				if err != nil { return bounds, err }
				useTransform, err := multiplyFiniteMatrices(
					matrix{a: 1, d: 1, e: number(n.attrs["x"], 0), f: number(n.attrs["y"], 0)},
					targetTransform,
				)
				if err != nil { return bounds, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err) }
				if err := bounds.addBoundsChecked(targetBounds, useTransform); err != nil { return bounds, err }
			}
		}
	case "g", "svg":
		for _, child := range n.children {
			childBounds, err := nodeGeometryBounds(child, ids, useStack)
			if err != nil { return bounds, err }
			childTransform, err := nodeTransform(child)
			if err != nil { return bounds, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err) }
			if err := bounds.addBoundsChecked(childBounds, childTransform); err != nil { return bounds, err }
		}
	}
	return bounds, nil
}
