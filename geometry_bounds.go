package svg2image

import "math"

// floatBounds preserves the exact geometry-space extent of a painted target.
// It is deliberately separate from image.Rectangle: raster rectangles are
// integer, clipped iteration regions and must never define SVG objectBoundingBox.
type floatBounds struct {
	minX, minY float64
	maxX, maxY float64
}

// finite reports whether all four edges are finite and ordered.
func (b floatBounds) finite() bool {
	return finiteMatrixValue(b.minX) && finiteMatrixValue(b.minY) &&
		finiteMatrixValue(b.maxX) && finiteMatrixValue(b.maxY) &&
		b.maxX >= b.minX && b.maxY >= b.minY
}

// usable reports whether the bounds describe a non-degenerate object box.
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

// geometryFloatBounds returns exact, unrounded bounds for local geometry.
// It rejects non-finite vertices instead of silently changing the geometry.
func geometryFloatBounds(paths [][]pathPoint) (floatBounds, bool) {
	bounds := floatBounds{
		minX: math.Inf(1), minY: math.Inf(1),
		maxX: math.Inf(-1), maxY: math.Inf(-1),
	}
	found := false
	for _, path := range paths {
		for _, point := range path {
			if !finiteMatrixValue(point.x) || !finiteMatrixValue(point.y) {
				return floatBounds{}, false
			}
			found = true
			bounds.minX = math.Min(bounds.minX, point.x)
			bounds.minY = math.Min(bounds.minY, point.y)
			bounds.maxX = math.Max(bounds.maxX, point.x)
			bounds.maxY = math.Max(bounds.maxY, point.y)
		}
	}
	if !found || !bounds.finite() {
		return floatBounds{}, false
	}
	return bounds, true
}
