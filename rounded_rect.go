package svg2image

import "math"

// roundedRectPath returns a closed outline in SVG user coordinates. Corner
// radii follow SVG rect semantics: either omitted radius inherits the other,
// both radii are clamped to half the corresponding side, and a zero radius
// on either axis produces square corners.
func roundedRectPath(x, y, width, height, rx, ry, tolerance float64) []pathPoint {
	if width <= 0 || height <= 0 {
		return []pathPoint{{x, y}, {x + width, y}, {x + width, y + height}, {x, y + height}}
	}
	if rx <= 0 || ry <= 0 {
		return []pathPoint{{x, y}, {x + width, y}, {x + width, y + height}, {x, y + height}}
	}
	rx = math.Min(rx, width/2)
	ry = math.Min(ry, height/2)
	if tolerance <= 0 || math.IsNaN(tolerance) || math.IsInf(tolerance, 0) {
		tolerance = 0.25
	}

	const k = 0.5522847498307936
	points := []pathPoint{{x: x + rx, y: y}}
	appendCurve := func(p1, p2, p3 pathPoint) {
		p0 := points[len(points)-1]
		flattenCubic(&points, p0, p1, p2, p3, tolerance, 0)
	}

	// Top edge and top-right corner.
	points = append(points, pathPoint{x: x + width - rx, y: y})
	appendCurve(
		pathPoint{x: x + width - rx + k*rx, y: y},
		pathPoint{x: x + width, y: y + ry - k*ry},
		pathPoint{x: x + width, y: y + ry},
	)
	// Right edge and bottom-right corner.
	points = append(points, pathPoint{x: x + width, y: y + height - ry})
	appendCurve(
		pathPoint{x: x + width, y: y + height - ry + k*ry},
		pathPoint{x: x + width - rx + k*rx, y: y + height},
		pathPoint{x: x + width - rx, y: y + height},
	)
	// Bottom edge and bottom-left corner.
	points = append(points, pathPoint{x: x + rx, y: y + height})
	appendCurve(
		pathPoint{x: x + rx - k*rx, y: y + height},
		pathPoint{x: x, y: y + height - ry + k*ry},
		pathPoint{x: x, y: y + height - ry},
	)
	// Left edge and top-left corner.
	points = append(points, pathPoint{x: x, y: y + ry})
	appendCurve(
		pathPoint{x: x, y: y + ry - k*ry},
		pathPoint{x: x + rx - k*rx, y: y},
		pathPoint{x: x + rx, y: y},
	)
	return points
}


// roundedRectMarkerVertices returns the semantic path vertices used for SVG
// marker placement. The raster outline is flattened for painting, but those
// subdivision samples are not SVG path vertices and must not receive
// marker-mid instances.
func roundedRectMarkerVertices(x, y, width, height, rx, ry float64) []pathPoint {
	if width <= 0 || height <= 0 || rx <= 0 || ry <= 0 {
		return []pathPoint{
			{x: x, y: y},
			{x: x + width, y: y},
			{x: x + width, y: y + height},
			{x: x, y: y + height},
			{x: x, y: y},
		}
	}
	rx = math.Min(rx, width/2)
	ry = math.Min(ry, height/2)
	return []pathPoint{
		{x: x + rx, y: y},
		{x: x + width - rx, y: y},
		{x: x + width, y: y + ry},
		{x: x + width, y: y + height - ry},
		{x: x + width - rx, y: y + height},
		{x: x + rx, y: y + height},
		{x: x, y: y + height - ry},
		{x: x, y: y + ry},
		{x: x + rx, y: y},
	}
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
