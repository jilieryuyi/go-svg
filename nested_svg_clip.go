package svg2image

import (
	"image"
	"image/color"
)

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
