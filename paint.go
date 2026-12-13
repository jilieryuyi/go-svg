package svg2image

import (
	"image"
	"image/color"
	"math"
)

// svgPaint is the common sampling contract for SVG fill sources. Coordinates
// passed to colorAt are in output pixel space; bounds and transform retain the
// geometry context required by objectBoundingBox and userSpaceOnUse paints.
type svgPaint interface {
	colorAt(x, y float64, bounds image.Rectangle, transform matrix) color.Color
}

type solidSVGPaint struct{ color color.Color }

func (p solidSVGPaint) colorAt(_, _ float64, _ image.Rectangle, _ matrix) color.Color {
	return p.color
}

type gradientSVGPaint struct{ gradient *svgGradient }

func (p gradientSVGPaint) colorAt(x, y float64, bounds image.Rectangle, transform matrix) color.Color {
	if p.gradient == nil {
		return nil
	}
	return p.gradient.sample(x, y, bounds, transform)
}

func resolveSVGPaint(style svgStyle, gradients map[string]*svgGradient, patterns map[string]*svgPattern) svgPaint {
	if style.fillRef != "" {
		if gradient := gradients[style.fillRef]; gradient != nil {
			return gradientSVGPaint{gradient: gradient}
		}
		if pattern := patterns[style.fillRef]; pattern != nil {
			return patternSVGPaint{pattern: pattern}
		}
	}
	if style.fill == nil {
		return nil
	}
	return solidSVGPaint{color: style.fill}
}

// rasterizeFloatPaint shares one coverage calculation between solid colors,
// gradients, and future paint servers. Sampling is performed once per output
// pixel after the 4x4 geometry coverage estimate.
func rasterizeFloatPaint(dst *image.RGBA, paths [][]pathPoint, rule string, sample func(x, y float64) color.Color) {
	if dst == nil || sample == nil || len(paths) == 0 {
		return
	}
	minX, minY := float64(dst.Bounds().Max.X), float64(dst.Bounds().Max.Y)
	maxX, maxY := float64(dst.Bounds().Min.X), float64(dst.Bounds().Min.Y)
	for _, points := range paths {
		for _, point := range points {
			minX = math.Min(minX, point.x)
			maxX = math.Max(maxX, point.x)
			minY = math.Min(minY, point.y)
			maxY = math.Max(maxY, point.y)
		}
	}
	// Clamp in floating-point space before converting to int. Converting
	// arbitrary SVG coordinates first can overflow int on 32-bit platforms
	// (or wrap on other architectures) even though the destination is small.
	bounds := dst.Bounds()
	if math.IsNaN(minX) || math.IsNaN(minY) || math.IsNaN(maxX) || math.IsNaN(maxY) ||
		math.IsInf(minX, 0) || math.IsInf(minY, 0) || math.IsInf(maxX, 0) || math.IsInf(maxY, 0) {
		return
	}
	minXF, minYF := math.Max(minX, float64(bounds.Min.X)), math.Max(minY, float64(bounds.Min.Y))
	maxXF, maxYF := math.Min(maxX, float64(bounds.Max.X-1)), math.Min(maxY, float64(bounds.Max.Y-1))
	if minXF > maxXF || minYF > maxYF {
		return
	}
	x0 := int(math.Floor(minXF))
	x1 := int(math.Ceil(maxXF))
	y0 := int(math.Floor(minYF))
	y1 := int(math.Ceil(maxYF))
	x0 = max(bounds.Min.X, x0)
	x1 = min(bounds.Max.X-1, x1)
	y0 = max(bounds.Min.Y, y0)
	y1 = min(bounds.Max.Y-1, y1)
	const samples = 4
	const total = samples * samples
	for y := y0; y <= y1; y++ {
		for x := x0; x <= x1; x++ {
			hits := 0
			for sy := 0; sy < samples; sy++ {
				py := float64(y) + (float64(sy)+0.5)/samples
				for sx := 0; sx < samples; sx++ {
					px := float64(x) + (float64(sx)+0.5)/samples
					winding, crossings := 0, 0
					for _, points := range paths {
						if len(points) < 2 {
							continue
						}
						for i, a := range points {
							b := points[(i+1)%len(points)]
							if (a.y > py) == (b.y > py) {
								continue
							}
							intersection := a.x + (py-a.y)*(b.x-a.x)/(b.y-a.y)
							if intersection > px {
								crossings++
								if b.y > a.y {
									winding++
								} else {
									winding--
								}
							}
						}
					}
					inside := winding != 0
					if rule == "evenodd" {
						inside = crossings%2 == 1
					}
					if inside {
						hits++
					}
				}
			}
			if hits == 0 {
				continue
			}
			if c := sample(float64(x)+0.5, float64(y)+0.5); c != nil {
				blendCoverage(dst, x, y, c, float64(hits)/total)
			}
		}
	}
}

func renderStrokePaint(dst *image.RGBA, points []pathPoint, closed bool, style svgStyle, transform matrix, gradients map[string]*svgGradient, patterns map[string]*svgPattern) {
	paint := resolveStrokeSVGPaint(style, gradients, patterns)
	if paint == nil || len(points) < 2 {
		return
	}
	affineStrokePaintPolygon(dst, points, closed, paint, localBounds(points), style.opacity*style.strokeOpacity, style.strokeWidth, style, transform)
}

