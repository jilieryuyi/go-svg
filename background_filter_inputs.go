package svg2image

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