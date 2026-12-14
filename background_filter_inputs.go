package svg2image

import (
	"errors"
	"image"
)

// activeBackgroundFrame returns the nearest enabled SVG 1.1 new scope.
// Accumulate scopes share their ancestor's frame and never shadow it.
func activeBackgroundFrame(budget *temporarySurfaceBudget) *backgroundContext {
	if budget == nil {
		return nil
	}
	for frame := budget.background; frame != nil; frame = frame.parent {
		if frame.mode == enableBackgroundNew && frame.available {
			return frame
		}
	}
	return nil
}

// makeBackgroundAlphaSurface materializes only the backdrop alpha channel.
// Pixels outside the captured surface remain transparent; the allocation is
// charged to the same temporary-surface budget as every other filter input.
func makeBackgroundAlphaSurface(budget *temporarySurfaceBudget, bounds image.Rectangle, frame *backgroundContext) (*image.RGBA, func(), error) {
	if budget == nil || frame == nil || !frame.available || frame.surface == nil {
		return nil, nil, errors.New("SVG background alpha source is unavailable")
	}
	dst, release, err := budget.allocate(bounds)
	if err != nil {
		return nil, nil, err
	}
	copyBounds := bounds.Intersect(frame.surface.Bounds())
	for y := copyBounds.Min.Y; y < copyBounds.Max.Y; y++ {
		for x := copyBounds.Min.X; x < copyBounds.Max.X; x++ {
			si, di := frame.surface.PixOffset(x, y), dst.PixOffset(x, y)
			dst.Pix[di+3] = frame.surface.Pix[si+3]
		}
	}
	return dst, release, nil
}