package svg2image

import (
	"errors"
	"fmt"
	"image"
	"os"
	"runtime/debug"
)

// traceBackgroundSurface emits opt-in diagnostics for Background surface
// ownership and first-allocation bounds. It is deliberately silent unless the
// existing Pattern trace switch is enabled.
func traceBackgroundSurface(event string, frame *backgroundContext, requested image.Rectangle) {
	if os.Getenv("GO_SVG_PATTERN_TRACE_ID") == "" {
		return
	}
	surfaceBounds := image.Rectangle{}
	available, generation, mode := false, uint64(0), enableBackgroundAccumulate
	if frame != nil {
		available, generation, mode = frame.available, frame.generation, frame.mode
		if frame.surface != nil {
			surfaceBounds = frame.surface.Bounds()
		}
	}
	fmt.Fprintf(os.Stderr, "[pattern-trace] background-surface event=%s frame=%p mode=%d available=%t generation=%d surface=%v requested=%v\n",
		event, frame, mode, available, generation, surfaceBounds, requested)
	// The first destination-sized allocation can accidentally inherit a Pattern's
	// oversampled tile bounds. Capture the call chain only for that event so the
	// existing opt-in trace identifies the renderer path that chose the bounds.
	if event == "ensure-allocated" || event == "seed-allocated" {
		fmt.Fprintf(os.Stderr, "[pattern-trace] background-surface allocation-stack:\n%s", debug.Stack())
	}
}

// nearestBackgroundNewFrame finds the nearest new scope without applying
// its availability flag. Callers must not skip an unavailable frame and fall
// through to a more distant ancestor.
func nearestBackgroundNewFrame(budget *temporarySurfaceBudget) *backgroundContext {
	if budget == nil {
		return nil
	}
	return nearestBackgroundNewFrameIn(budget.background)
}

// nearestBackgroundNewFrameIn walks an already captured background-context
// chain. Snapshot publication uses this form because its parent is a frame,
// not the mutable temporary-surface budget.
func nearestBackgroundNewFrameIn(frame *backgroundContext) *backgroundContext {
	for ; frame != nil; frame = frame.parent {
		if frame.mode == enableBackgroundNew {
			return frame
		}
	}
	return nil
}

// activeBackgroundFrame resolves BackgroundImage/BackgroundAlpha against the
// nearest SVG 1.1 new scope. An unavailable nearest scope disables access;
// accumulate scopes share their ancestor's frame and never shadow it.
func activeBackgroundFrame(budget *temporarySurfaceBudget) *backgroundContext {
	frame := nearestBackgroundNewFrame(budget)
	if frame == nil || !frame.available {
		return nil
	}
	return frame
}



// makeBackgroundAlphaSurface materializes only the backdrop alpha channel.
// Pixels outside the captured surface remain transparent; the allocation is
// charged to the same temporary-surface budget as every other filter input.
func makeBackgroundAlphaSurface(budget *temporarySurfaceBudget, bounds image.Rectangle, backdrop *image.RGBA) (*image.RGBA, func(), error) {
	if budget == nil || backdrop == nil {
		return nil, nil, errors.New("SVG background alpha source is unavailable")
	}
	dst, release, err := budget.allocate(bounds)
	if err != nil {
		return nil, nil, err
	}
	copyBounds := bounds.Intersect(backdrop.Bounds())
	for y := copyBounds.Min.Y; y < copyBounds.Max.Y; y++ {
		for x := copyBounds.Min.X; x < copyBounds.Max.X; x++ {
			si, di := backdrop.PixOffset(x, y), dst.PixOffset(x, y)
			dst.Pix[di+3] = backdrop.Pix[si+3]
		}
	}
	return dst, release, nil
}
// seedCurrentBackgroundScope initializes a new scope with the backdrop that
// was already painted when the scope was entered. Nested new scopes inherit
// the ancestor's captured backdrop and then overlay their current destination.
func (b *temporarySurfaceBudget) seedCurrentBackgroundScope(dst *image.RGBA) error {
	if b == nil || dst == nil || b.background == nil {
		return nil
	}
	frame := b.background
	traceBackgroundSurface("seed-enter", frame, dst.Bounds())
	if frame.mode != enableBackgroundNew || frame.surface != nil {
		return nil
	}
	surface, release, err := b.allocate(dst.Bounds())
	if err != nil {
		return err
	}
	var ancestor *backgroundContext
	for parent, depth := frame.parent, 0; parent != nil; parent, depth = parent.parent, depth+1 {
		if os.Getenv("GO_SVG_PATTERN_TRACE_ID") != "" {
			parentBounds := image.Rectangle{}
			if parent.surface != nil { parentBounds = parent.surface.Bounds() }
			fmt.Fprintf(os.Stderr, "[pattern-trace] background-seed parent depth=%d frame=%p mode=%d available=%t surface=%v generation=%d\n",
				depth, parent, parent.mode, parent.available, parentBounds, parent.generation)
		}
		// The nearest ancestor new scope is a hard backdrop boundary even
		// when it is unavailable or has not initialized its surface yet.
		// Never expose a more distant ancestor through that scope.
		if parent.mode == enableBackgroundNew {
			if parent.available && parent.surface != nil {
				ancestor = parent
			}
			break
		}
	}
	if os.Getenv("GO_SVG_PATTERN_TRACE_ID") != "" {
		fmt.Fprintf(os.Stderr, "[pattern-trace] background-seed decision frame=%p ancestor=%p dst=%v\n", frame, ancestor, dst.Bounds())
	}
	// A nested new scope starts with the nearest available ancestor
	// Background surface, then overlays its already-rendered child layer.
	// At the outermost new boundary dst is the pre-scope visible canvas, not
	// a child contribution, and must therefore remain excluded.
	if ancestor != nil && ancestor.surface != nil {
		copyBounds := surface.Bounds().Intersect(ancestor.surface.Bounds())
		if frame.hasRegion {
			copyBounds = copyBounds.Intersect(frame.regionDeviceBounds)
		}
		for y := copyBounds.Min.Y; y < copyBounds.Max.Y; y++ {
			for x := copyBounds.Min.X; x < copyBounds.Max.X; x++ {
				// Keep boundary-crossing ancestor pixels in the private
				// snapshot so filterRes interpolation can reconstruct edge
				// samples. The child region still gates destination centers.
				si, di := ancestor.surface.PixOffset(x, y), surface.PixOffset(x, y)
				copy(surface.Pix[di:di+4], ancestor.surface.Pix[si:si+4])
			}
		}
		compositeSurfaceOverBackground(surface, dst, 1, frame)
	}
	frame.surface = surface
	frame.release = release
	frame.generation++
	traceBackgroundSurface("seed-allocated", frame, dst.Bounds())
	return nil
}

// materializeBackgroundInputs pins one device-space backdrop snapshot into the
// invocation raster and derives BackgroundAlpha from that exact raster. Both
// results are invocation-owned, so nested rendering cannot replace the frame
// observed by later primitives and cleanup remains centralized.
func (invocation *svgFilterRasterInvocation) materializeBackgroundInputs(backdrop *image.RGBA) (*image.RGBA, *image.RGBA, error) {
	if invocation == nil || invocation.closed {
		return nil, nil, errors.New("SVG filter raster invocation is closed")
	}
	if backdrop == nil || backdrop.Bounds() != invocation.context.deviceBounds {
		return nil, nil, errors.New("SVG filter backdrop bounds do not match invocation")
	}
	backgroundImage, err := invocation.materializeDeviceInput(backdrop)
	if err != nil {
		return nil, nil, err
	}
	backgroundAlpha, release, err := makeBackgroundAlphaSurface(invocation.budget, invocation.context.rasterBounds(), backgroundImage)
	if err != nil {
		return nil, nil, err
	}
	if err := invocation.ownSurface(backgroundAlpha, release); err != nil {
		release()
		return nil, nil, err
	}
	return backgroundImage, backgroundAlpha, nil
}

// makeBackgroundAlphaRasterSurface resamples only the backdrop alpha channel
// into the active filterRes raster. It intentionally uses one budgeted
// allocation, so requesting BackgroundAlpha does not materialize the full
// BackgroundImage surface as a side effect.
func makeBackgroundAlphaRasterSurface(context svgFilterSurfaceContext, budget *temporarySurfaceBudget, backdrop *image.RGBA, frames ...*backgroundContext) (*image.RGBA, func(), error) {
	// Keep the pre-frame helper call form source-compatible for existing direct
	// fixtures. Production BackgroundAlpha evaluation passes its frame explicitly.
	if len(frames) > 1 {
		return nil, nil, errors.New("SVG background alpha accepts at most one background context")
	}
	var frame *backgroundContext
	if len(frames) == 1 {
		frame = frames[0]
	}
	if budget == nil || backdrop == nil || backdrop.Bounds() != context.deviceBounds {
		return nil, nil, errors.New("SVG background alpha source does not match filter device bounds")
	}
	dst, release, err := allocateSVGFilterRasterSurface(context, budget)
	if err != nil {
		return nil, nil, err
	}
	// Use the exact same device-to-filterRes sampler as BackgroundImage,
	// then discard RGB. Keeping one resampling implementation guarantees
	// BackgroundAlpha's channel cannot drift from the alpha channel of the
	// corresponding BackgroundImage snapshot at fractional filterRes scales.
	if err := resampleBackgroundFilterSurfaceToRaster(dst, backdrop, context.rasterSpace, frame); err != nil {
		release()
		return nil, nil, err
	}
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			i := dst.PixOffset(x, y)
			dst.Pix[i], dst.Pix[i+1], dst.Pix[i+2] = 0, 0, 0
		}
	}
	return dst, release, nil
}
