package svg2image

import "math"

// linearGradientParameter projects a sample onto a gradient vector without
// squaring large coordinates or underflowing tiny gradient vectors.
func linearGradientParameter(x, y, x1, y1, x2, y2 float64) float64 {
	values := [...]float64{x, y, x1, y1, x2, y2}
	coordinateScale := 0.0
	for _, value := range values {
		if !finiteMatrixValue(value) {
			return 0
		}
		coordinateScale = math.Max(coordinateScale, math.Abs(value))
	}

	dx, dy := x2-x1, y2-y1
	qx, qy := x-x1, y-y1
	if !finiteMatrixValue(dx) || !finiteMatrixValue(dy) ||
		!finiteMatrixValue(qx) || !finiteMatrixValue(qy) {
		if coordinateScale == 0 {
			return 0
		}
		dx, dy = x2/coordinateScale-x1/coordinateScale, y2/coordinateScale-y1/coordinateScale
		qx, qy = x/coordinateScale-x1/coordinateScale, y/coordinateScale-y1/coordinateScale
	}
	directionScale := math.Max(math.Abs(dx), math.Abs(dy))
	queryScale := math.Max(math.Abs(qx), math.Abs(qy))
	if directionScale == 0 || queryScale == 0 {
		return 0
	}
	ux, uy := dx/directionScale, dy/directionScale
	vx, vy := qx/queryScale, qy/queryScale
	dot := math.FMA(vx, ux, vy*uy)
	if dot == 0 {
		return 0
	}
	denominator := math.FMA(ux, ux, uy*uy)
	return (dot / denominator) * (queryScale / directionScale)
}
