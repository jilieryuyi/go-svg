package svg2image

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"math"
	"mime"
	"net/url"
	"reflect"
	"strconv"
	"strings"
)

// filterImageHref applies SVG's href-over-xlink:href precedence. Attribute
// presence, not non-empty content, determines precedence: an explicitly
// empty href must not silently fall back to the deprecated XLink attribute.
func filterImageHref(attrs map[string]string) string {
	if href, ok := attrs["href"]; ok {
		return strings.TrimSpace(href)
	}
	return strings.TrimSpace(attrs["xlink:href"])
}

// isSVGDataURI reports whether href uses the case-insensitive data URI scheme.
func isSVGDataURI(href string) bool {
	return len(href) >= len("data:") && strings.EqualFold(href[:len("data:")], "data:")
}

// svgSameDocumentFragmentID decodes the fragment component of a
// fragment-only URL reference. URL fragments are percent-encoded URI data;
// matching the raw spelling against XML IDs breaks non-ASCII identifiers.
func svgSameDocumentFragmentID(href string) (string, bool) {
	if !strings.HasPrefix(href, "#") || len(href) == 1 {
		return "", false
	}
	id, err := url.PathUnescape(href[1:])
	if err != nil || id == "" {
		return "", false
	}
	return id, true
}

// isSVGFilterInertChildElement identifies filter content that a static
// renderer accepts but does not execute. Script elements are deliberately
// inert: rendering untrusted SVG must never evaluate embedded code.
func isSVGFilterInertChildElement(name string) bool {
	return isSVGDescriptiveElement(name) || name == "script"
}

// isSVGFilterAnimationChildElement accepts the animation content permitted
// inside transfer-function and merge-node elements. A static renderer keeps
// these nodes inert rather than evaluating time-dependent animation.
func isSVGFilterAnimationChildElement(name string) bool {
	return isSVGFilterInertChildElement(name) || name == "animate" || name == "set"
}

// isSVGDescriptiveElement reports the SVG descriptive elements that do not
// participate in static filter evaluation.
func isSVGDescriptiveElement(name string) bool {
	switch name {
	case "title", "desc", "metadata":
		return true
	default:
		return false
	}
}

// filterPrimitiveInputValues returns only the input slots consumed by a
// supported SVG filter primitive. Keeping this rule shared prevents backdrop
// discovery, source allocation, validation, and execution from disagreeing.
// svgFilterDependency identifies one resolved input edge in filter execution
// order. PrimitiveIndex is the consumer; SourceIndex is the earlier producer,
// or -1 for a built-in/external input such as SourceGraphic or BackgroundImage.
// InputName preserves the SVG input token for diagnostics and future bounds
// propagation.
type svgFilterDependency struct {
	PrimitiveIndex int
	SourceIndex int
	InputName string
	InputSlot string
}

// svgFilterDependencyPlan resolves filter input references using the same
// execution-order rules as applySVGFilter: only already-produced result names
// resolve; forward/unresolved names fall back to the primitive's default
// input. It deliberately does not calculate pixel bounds or alter allocation.
func svgFilterDependencyPlan(filter *svgNode) ([]svgFilterDependency, error) {
	if filter == nil || filter.name != "filter" {
		return nil, fmt.Errorf("invalid SVG filter dependency graph")
	}
	resultProducer := make(map[string]int)
	dependencies := make([]svgFilterDependency, 0, len(filter.children)*2)
	previousPrimitive := -1
	resolve := func(consumer int, raw string, defaultPrevious bool, inputSlot string) {
		name := strings.TrimSpace(raw)
		if name == "" && defaultPrevious {
			dependencies = append(dependencies, svgFilterDependency{PrimitiveIndex: consumer, SourceIndex: previousPrimitive, InputName: "CURRENT", InputSlot: inputSlot})
			return
		}
		if name == "" {
			name = "SourceGraphic"
		}
		switch name {
		case "SourceGraphic", "SourceAlpha", "BackgroundImage", "BackgroundAlpha", "FillPaint", "StrokePaint":
			dependencies = append(dependencies, svgFilterDependency{PrimitiveIndex: consumer, SourceIndex: -1, InputName: name, InputSlot: inputSlot})
		default:
			if producer, ok := resultProducer[name]; ok {
				dependencies = append(dependencies, svgFilterDependency{PrimitiveIndex: consumer, SourceIndex: producer, InputName: name, InputSlot: inputSlot})
			} else {
				// lookup() treats unresolved and forward references as the
				// immediately preceding primitive result, regardless of slot.
				dependencies = append(dependencies, svgFilterDependency{PrimitiveIndex: consumer, SourceIndex: previousPrimitive, InputName: "CURRENT", InputSlot: inputSlot})
			}
		}
	}
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" || strings.EqualFold(nodeProperty(primitive, "display"), "none") {
			continue
		}
		index := previousPrimitive + 1
		switch primitive.name {
		case "feFlood", "feImage", "feTurbulence":
			// Input-independent primitives have no input edges.
		case "feMerge":
			for _, child := range primitive.children {
				if child.name == "feMergeNode" {
					resolve(index, child.attrs["in"], true, "merge")
				}
			}
		case "feBlend", "feComposite", "feDisplacementMap":
			resolve(index, primitive.attrs["in"], true, "in")
			resolve(index, primitive.attrs["in2"], false, "in2")
		default:
			resolve(index, primitive.attrs["in"], true, "in")
		}
		if result := strings.TrimSpace(primitive.attrs["result"]); result != "" {
			resultProducer[result] = index
		}
		previousPrimitive = index
	}
	return dependencies, nil
}

// svgFilterRequiredPrimitiveDependencies walks the resolved graph backwards
// from one output primitive and returns every input edge needed to compute it.
// Built-in inputs retain SourceIndex=-1. The result is deterministic and is
// intended for future region propagation, not for controlling allocations yet.
func svgFilterRequiredPrimitiveDependencies(filter *svgNode, outputPrimitive int) ([]svgFilterDependency, error) {
	plan, err := svgFilterDependencyPlan(filter)
	if err != nil {
		return nil, err
	}
	primitiveCount := 0
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" || strings.EqualFold(nodeProperty(primitive, "display"), "none") {
			continue
		}
		primitiveCount++
	}
	if outputPrimitive < 0 || outputPrimitive >= primitiveCount {
		return nil, fmt.Errorf("invalid SVG filter output primitive index")
	}
	reachable := map[int]bool{outputPrimitive: true}
	visitedEdges := make(map[int]bool)
	selected := make([]svgFilterDependency, 0, len(plan))
	for changed := true; changed; {
		changed = false
		for edgeIndex, dependency := range plan {
			if !reachable[dependency.PrimitiveIndex] || visitedEdges[edgeIndex] {
				continue
			}
			visitedEdges[edgeIndex] = true
			selected = append(selected, dependency)
			if dependency.SourceIndex >= 0 && !reachable[dependency.SourceIndex] {
				reachable[dependency.SourceIndex] = true
				changed = true
			}
		}
	}
	return selected, nil
}

// svgFilterRequiredPrimitiveInputRegions propagates a requested output rectangle
// backwards through the resolved primitive graph. It is analysis-only: callers
// must not use the returned regions to crop allocations until primitive and
// filter subregion clipping have also been incorporated.
func svgFilterRequiredPrimitiveInputRegions(filter *svgNode, outputPrimitive int, output image.Rectangle, transform matrix) (map[int]image.Rectangle, bool, error) {
	plan, err := svgFilterDependencyPlan(filter)
	if err != nil {
		return nil, false, err
	}
	if outputPrimitive < 0 || output.Empty() {
		return nil, false, fmt.Errorf("invalid SVG filter output region")
	}
	primitives := make([]*svgNode, 0, len(filter.children))
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" || strings.EqualFold(nodeProperty(primitive, "display"), "none") {
			continue
		}
		primitives = append(primitives, primitive)
	}
	if outputPrimitive >= len(primitives) {
		return nil, false, fmt.Errorf("invalid SVG filter output primitive index")
	}
	required := map[int]image.Rectangle{outputPrimitive: output}
	for consumer := outputPrimitive; consumer >= 0; consumer-- {
		requested, needed := required[consumer]
		if !needed {
			continue
		}
		primitive := primitives[consumer]
		for _, dependency := range plan {
			if dependency.PrimitiveIndex != consumer || dependency.SourceIndex < 0 {
				continue
			}
			var input image.Rectangle
			var ok bool
			switch {
			case dependency.InputSlot == "merge":
				input, ok = requested, true
			case dependency.InputSlot == "in2":
				if primitive.name == "feDisplacementMap" {
					input, ok, err = filterPrimitiveSecondaryInputBounds(primitive, requested)
					if err != nil { return nil, false, err }
				} else if primitive.name == "feBlend" || primitive.name == "feComposite" {
					input, ok = requested, true
				}
			case primitive.name == "feBlend" || primitive.name == "feComposite":
				// These two-input operations are pointwise: each input only
				// needs pixels at the requested output coordinates.
				input, ok = requested, true
			default:
				input, ok, err = filterPrimitiveRequiredInputBounds(primitive, requested, transform)
				if err != nil { return nil, false, err }
			}
			if !ok {
				return nil, false, nil
			}
			if previous, exists := required[dependency.SourceIndex]; exists {
				required[dependency.SourceIndex] = previous.Union(input)
			} else {
				required[dependency.SourceIndex] = input
			}
		}
	}
	return required, true, nil
}

func filterPrimitiveInputValues(primitive *svgNode) []string {
	if primitive == nil {
		return nil
	}
	switch primitive.name {
	case "feFlood", "feImage", "feTurbulence":
		return nil
	case "feMerge":
		inputs := make([]string, 0, len(primitive.children))
		for _, child := range primitive.children {
			if child.name == "feMergeNode" {
				inputs = append(inputs, child.attrs["in"])
			}
		}
		return inputs
	case "feBlend", "feComposite", "feDisplacementMap":
		return []string{primitive.attrs["in"], primitive.attrs["in2"]}
	default:
		return []string{primitive.attrs["in"]}
	}
}

func filterPrimitiveUsesPrimaryInput(primitive *svgNode) bool {
	if primitive == nil {
		return false
	}
	switch primitive.name {
	case "feFlood", "feImage", "feMerge", "feTurbulence":
		return false
	default:
		return true
	}
}

func filterNeedsSourceGraphic(filter *svgNode) bool {
	first := true
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" {
			continue
		}
		inputs := filterPrimitiveInputValues(primitive)
		if first {
			first = false
			if (primitive.name == "feBlend" || primitive.name == "feComposite" || primitive.name == "feDisplacementMap") && len(inputs) > 1 {
				// An omitted or unresolved first-primitive input falls back to
				// SourceGraphic. A later result name is a forward reference and
				// has the same fallback semantics.
				input := strings.TrimSpace(inputs[1])
				if input == "" || (input != "SourceGraphic" && input != "SourceAlpha" && input != "BackgroundImage" && input != "BackgroundAlpha" && input != "FillPaint" && input != "StrokePaint") {
					return true
				}
			}
			if primitive.name == "feMerge" {
				// Each feMergeNode has its own default input. Any omitted or
				// unresolved node input on the first primitive uses SourceGraphic.
				for _, raw := range inputs {
					input := strings.TrimSpace(raw)
					if input == "" || input == "SourceGraphic" || input == "SourceAlpha" ||
						(input != "BackgroundImage" && input != "BackgroundAlpha" && input != "FillPaint" && input != "StrokePaint") {
						return true
					}
				}
			} else if len(inputs) > 0 {
				input := strings.TrimSpace(inputs[0])
				if input == "" || input == "SourceGraphic" || input == "SourceAlpha" ||
					(input != "BackgroundImage" && input != "BackgroundAlpha" && input != "FillPaint" && input != "StrokePaint") {
					return true
				}
			}
		}
		for _, raw := range inputs {
			input := strings.TrimSpace(raw)
			if input == "SourceGraphic" || input == "SourceAlpha" {
				return true
			}
		}
	}
	return first
}

func allocateFilterPrimitiveAuxiliarySurface(budget *temporarySurfaceBudget, bounds image.Rectangle, releases *[]func()) (*image.RGBA, func(), error) {
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		return nil, nil, err
	}
	*releases = append(*releases, release)
	return surface, release, nil
}

func releaseFilterPrimitiveAuxiliarySurfaces(releases []func()) {
	for i := len(releases) - 1; i >= 0; i-- {
		releases[i]()
	}
}

func applySVGFilter(dst *image.RGBA, n *svgNode, parent svgStyle, m matrix, gradients map[string]*svgGradient, patterns map[string]*svgPattern, ids map[string]*svgNode, useStack, clipStack map[string]bool, budget *temporarySurfaceBudget, ref string) error {
	filter:=ids[ref]
	if filter==nil||filter.name!="filter" {return fmt.Errorf("%w: filter reference",ErrUnsupportedElement)}
	inheritedInterpolation := inheritedSVGStyleForNode(filter.parent).colorInterpolationFilters
	if budget.filterStack==nil {budget.filterStack=make(map[string]bool)}
	if budget.filterStack[ref] {return fmt.Errorf("cyclic SVG filter reference %q",ref)}
	if activeSVGReferenceDepth(useStack, clipStack, budget)>=maxSVGReferenceDepth {return ErrDocumentTooComplex}
	budget.filterStack[ref]=true
	defer delete(budget.filterStack,ref)
	filterMatrix := m
	viewportWidth, viewportHeight := budget.viewportWidth, budget.viewportHeight
	nestedViewportClip := false
	clipTransform := identity()
	clipX, clipY, clipWidth, clipHeight := 0.0, 0.0, 0.0, 0.0
	if n.name == "svg" {
		parentWidth, parentHeight := viewportWidth, viewportHeight
		if parentWidth <= 0 || parentHeight <= 0 {
			parentWidth, parentHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		physicalWidth, physicalHeight := nestedSVGViewportSizeInParent(n, parentWidth, parentHeight)
		viewportWidth, viewportHeight = physicalWidth, physicalHeight
		clipWidth, clipHeight = physicalWidth, physicalHeight
		clipX, clipY = nestedSVGViewportOrigin(n, parentWidth, parentHeight)
		_, hasWidth := n.attrs["width"]
		_, hasHeight := n.attrs["height"]
		_, _, _, _, hasViewBox, viewBoxErr := parseViewBox(n.attrs["viewBox"])
		if viewBoxErr != nil { return viewBoxErr }
		overflow := strings.TrimSpace(nodeProperty(n, "overflow"))
		nestedViewportClip = (hasWidth && hasHeight || hasViewBox) && physicalWidth > 0 && physicalHeight > 0 && !strings.EqualFold(overflow, "visible")
		_, _, viewBoxWidth, viewBoxHeight, hasViewBox, viewBoxErr := parseViewBox(n.attrs["viewBox"])
		if viewBoxErr != nil { return viewBoxErr }
		if hasViewBox {
			viewportWidth, viewportHeight = viewBoxWidth, viewBoxHeight
		}
		if raw := strings.TrimSpace(n.attrs["transform"]); raw != "" {
			local, transformErr := parseTransformList(raw)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			filterMatrix, transformErr = multiplyFiniteMatrices(filterMatrix, local)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		}
		clipTransform = m
		if raw := strings.TrimSpace(n.attrs["transform"]); raw != "" {
			local, transformErr := parseTransformList(raw)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			clipTransform, transformErr = multiplyFiniteMatrices(clipTransform, local)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		}
		var visible bool
		var transformErr error
		filterMatrix, visible, transformErr = nestedSVGViewportMatrix(n, filterMatrix, physicalWidth, physicalHeight, parentWidth, parentHeight)
		if transformErr != nil { return transformErr }
		if !visible { return nil }
	}
	// Reject unsupported primitive elements even when the computed filter
	// region is empty; clipping must not make invalid filter content succeed.
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" {
			continue
		}
		// Filter Effects permits descriptive children on every filter primitive.
		// Only the structured containers may additionally contain their
		// primitive-specific children; metadata payloads are intentionally opaque.
		structured := primitive.name == "feMerge" || primitive.name == "feComponentTransfer" ||
			primitive.name == "feDiffuseLighting" || primitive.name == "feSpecularLighting"
		for _, child := range primitive.children {
			if isSVGFilterInertChildElement(child.name) {
				continue
			}
			// Simple filter primitives permit animate and set children. The
			// structured containers have narrower, primitive-specific models
			// validated below (for example, feMerge permits script but not set).
			if !structured && (child.name == "animate" || child.name == "set" ||
				(primitive.name == "feImage" && child.name == "animateTransform")) {
				// feImage's content model additionally permits animateTransform.
				// This static renderer accepts the node but deliberately does not
				// evaluate its timeline.
				continue
			}
			if !structured {
				return fmt.Errorf("%w: filter primitive %s child %s", ErrUnsupportedElement, primitive.name, child.name)
			}
		}
		switch primitive.name {
		case "title", "desc", "metadata", "feGaussianBlur", "feColorMatrix", "feComponentTransfer",
			"feImage", "feTile", "feDisplacementMap", "feDropShadow", "feTurbulence",
			"feConvolveMatrix", "feMorphology", "feOffset", "feFlood", "feBlend",
			"feComposite", "feMerge", "feDiffuseLighting", "feSpecularLighting":
		default:
			return fmt.Errorf("%w: filter primitive %s", ErrUnsupportedElement, primitive.name)
		}
		// Validate nested primitive structure before an empty region can skip
		// execution-time checks.
		switch primitive.name {
		case "feDiffuseLighting", "feSpecularLighting":
			if _, err := parseSVGFilterLighting(primitive); err != nil { return err }
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feGaussianBlur", "feDropShadow":
			if _, _, err := parseFilterDeviation(primitive.attrs["stdDeviation"]); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feColorMatrix":
			mode := strings.TrimSpace(primitive.attrs["type"])
			if mode == "" { mode = "matrix" }
			if _, err := parseColorMatrixValues(mode, primitive.attrs["values"]); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feDisplacementMap":
			if _, _, _, err := parseDisplacementMap(primitive, dst.Bounds()); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feConvolveMatrix":
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(primitive); err != nil {
				return err
			}
			if _, _, _, err := parseConvolveKernelUnitLength(primitive); err != nil { return err }
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feTurbulence":
			if _, err := parseTurbulence(primitive, dst.Bounds()); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feComponentTransfer":
			if _, err := parseComponentTransfer(primitive); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feFlood":
			floodColor := nodeProperty(primitive, "flood-color")
			if strings.TrimSpace(floodColor) == "" { floodColor = "black" }
			if computedSVGFilterFloodColor(primitive) == nil { return fmt.Errorf("invalid SVG feFlood flood-color") }
			if _, err := parseFilterAlphaValue(nodeProperty(primitive, "flood-opacity"), 1); err != nil { return err }
		case "feBlend":
			mode := strings.TrimSpace(primitive.attrs["mode"])
			if mode == "" { mode = "normal" }
			if mode != "normal" && mode != "multiply" && mode != "screen" && mode != "darken" && mode != "lighten" &&
				mode != "color-dodge" && mode != "color-burn" && mode != "hard-light" && mode != "soft-light" &&
				mode != "difference" && mode != "exclusion" && mode != "overlay" &&
				mode != "hue" && mode != "saturation" && mode != "color" && mode != "luminosity" {
				return fmt.Errorf("unsupported SVG feBlend mode %q", mode)
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feComposite":
			operator := strings.TrimSpace(primitive.attrs["operator"])
			if operator == "" { operator = "over" }
			if operator != "over" && operator != "in" && operator != "out" && operator != "atop" && operator != "xor" && operator != "lighter" && operator != "arithmetic" {
				return fmt.Errorf("unsupported SVG feComposite operator %q", operator)
			}
			if operator == "arithmetic" {
				for _, key := range []string{"k1", "k2", "k3", "k4"} {
					value, err := parseCompositeCoefficient(primitive.attrs[key])
					if err != nil { return err }
				}
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feMorphology":
			rx, ry, err := parseFilterDeviation(primitive.attrs["radius"])
			if err != nil { return err }
			if rx > 32 || ry > 32 { return fmt.Errorf("SVG filter morphology radius exceeds limit") }
			operator := strings.TrimSpace(primitive.attrs["operator"])
			if operator == "" { operator = "erode" }
			if operator != "erode" && operator != "dilate" { return fmt.Errorf("unsupported SVG feMorphology operator %q", operator) }
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feDropShadow":
			dx, err := parseFilterNumber(primitive.attrs["dx"], 2)
			if err != nil { return err }
			dy, err := parseFilterNumber(primitive.attrs["dy"], 2)
			if err != nil { return err }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG feDropShadow offset exceeds viewport limit")
			}
			sx, sy, err := parseFilterDeviation(primitive.attrs["stdDeviation"])
			if err != nil { return err }
			if sx > 64 || sy > 64 { return fmt.Errorf("SVG feDropShadow blur deviation exceeds limit") }
			floodColor := nodeProperty(primitive, "flood-color")
			if strings.TrimSpace(floodColor) == "" { floodColor = "black" }
			if computedSVGFilterFloodColor(primitive) == nil { return fmt.Errorf("invalid SVG feDropShadow flood-color") }
			floodOpacity, err := parseFilterAlphaValue(nodeProperty(primitive, "flood-opacity"), 1)
			if err != nil { return err }
			if floodOpacity < 0 || floodOpacity > 1 { return fmt.Errorf("SVG feDropShadow flood-opacity must be between 0 and 1") }
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feOffset":
			dx, err := parseFilterNumber(primitive.attrs["dx"], 0)
			if err != nil { return err }
			dy, err := parseFilterNumber(primitive.attrs["dy"], 0)
			if err != nil { return err }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG filter offset exceeds viewport limit")
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feImage":
			// Validate placement metadata before decoding image data or allowing an
			// empty filter region to skip primitive execution.
			if err := validatePreserveAspectRatio(primitive); err != nil {
				return err
			}
			href := filterImageHref(primitive.attrs)
			switch {
			case isSVGDataURI(href):
				if err := validateFilterImageDataURI(href); err != nil {
					return err
				}			case strings.HasPrefix(href, "#") && len(href) > 1:
				id, validFragment := svgSameDocumentFragmentID(href)
				if !validFragment {
					return fmt.Errorf("invalid SVG feImage fragment reference %q", href)
				}
				if ids[id] == nil {
					return fmt.Errorf("unresolved SVG feImage reference %q", href)
				}
			default:				return fmt.Errorf("SVG feImage requires an internal fragment or supported image data URI")
			}
		case "feMerge":
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
			mergeNodes := 0
			for _, child := range primitive.children {
				if isSVGFilterInertChildElement(child.name) {
					continue
				}
				if child.name != "feMergeNode" {
					return fmt.Errorf("%w: feMerge child %s", ErrUnsupportedElement, child.name)
				}
				for _, nested := range child.children {
					if !isSVGFilterAnimationChildElement(nested.name) {
						return fmt.Errorf("%w: feMergeNode child %s", ErrUnsupportedElement, nested.name)
					}
				}
				mergeNodes++
				if mergeNodes > 32 {
					return ErrDocumentTooComplex
				}
			}
			if mergeNodes == 0 {
				return fmt.Errorf("SVG feMerge requires at least one feMergeNode")
			}
		}
        // Any non-keyword input string is a result reference. Forward and
        // unresolved references are not fatal: Filter Effects treats them
        // as if no result were specified, so execution falls back to the
        // primitive's default input.
	}
	if err := validateFilterImageReferenceCycles(filter, ids); err != nil { return err }
	region,err:=svgFilterRegion(dst.Bounds(),n,filter,filterMatrix,ids,viewportWidth,viewportHeight);if err!=nil{return err}
	if region.Empty() {
		// Preserve strict validation for invisible filters: compressed image
		// payloads must still decode successfully even when no pixels are drawn.
		for _, primitive := range filter.children {
			if primitive.name != "feImage" {
				continue
			}
			href := filterImageHref(primitive.attrs)
			if isSVGDataURI(href) {
				_, release, decodeErr := decodeFilterImageDataURI(href, budget)
				if decodeErr != nil {
					return decodeErr
				}
				release()
			}
		}
		return nil
	}
	// Filters that begin with an input-independent primitive can avoid
	// rendering SourceGraphic unless a later primitive explicitly references it.
	needsSource := filterNeedsSourceGraphic(filter)
	var source *image.RGBA
	if needsSource {
		var releaseSource func()
		source, releaseSource, err = budget.allocate(dst.Bounds())
		if err != nil { return err }
		defer releaseSource()
	}
	// Element/group opacity is composited after the filter, not baked into
	// SourceGraphic. This matters for primitives such as feFlood that do not
	// consume SourceGraphic at all.
	opacity:=styleFor(n,parent).opacity
	opacity=math.Max(0,math.Min(1,opacity))
	clone:=*n;clone.attrs=make(map[string]string,len(n.attrs))
	for k,v:=range n.attrs {if k!="filter" && k!="opacity"{clone.attrs[k]=v}}
	if raw,ok:=clone.attrs["style"];ok {decls:=cssDeclarations(raw);delete(decls,"filter");delete(decls,"opacity");var kept []string;for k,v:=range decls{kept=append(kept,k+":"+v)};clone.attrs["style"]=strings.Join(kept,";")}
	if needsSource {
		if err := renderNode(source, &clone, parent, m, gradients, patterns, ids, useStack, clipStack, budget); err != nil {
			return err
		}
		clipFilterSurface(source, region)
	}

	surfaces:=0
	releases:=make([]func(),0,32)
	defer func(){for i:=len(releases)-1;i>=0;i--{releases[i]()}}()
	results:=map[string]*image.RGBA{}
	resultRegions:=map[string]image.Rectangle{}
	current:=source
	currentRegion:=region
	var sourceAlpha *image.RGBA
	paintInputs := make(map[string]*image.RGBA, 2)
	var emptyBackground *image.RGBA
	transparentBackground := func() (*image.RGBA, error) {
		if emptyBackground != nil {
			return emptyBackground, nil
		}
		var release func()
		var allocErr error
		emptyBackground, release, allocErr = budget.allocate(dst.Bounds())
		if allocErr != nil {
			return nil, allocErr
		}
		releases = append(releases, release)
		return emptyBackground, nil
	}
	materializePaint := func(name string) (*image.RGBA, error) {
		if img := paintInputs[name]; img != nil { return img, nil }
		paintSurface, releasePaint, allocErr := budget.allocate(dst.Bounds())
		if allocErr != nil { return nil, allocErr }
		paintNode := *n
		paintNode.attrs = make(map[string]string, len(n.attrs))
		for key, value := range n.attrs {
			if key != "filter" && key != "opacity" { paintNode.attrs[key] = value }
		}
		property := "stroke"
		if name == "StrokePaint" { property = "fill" }
		paintNode.attrs[property] = "none"
		declarations := cssDeclarations(paintNode.attrs["style"])
		delete(declarations, "filter")
		delete(declarations, "opacity")
		declarations[property] = "none"
		kept := make([]string, 0, len(declarations))
		for key, value := range declarations { kept = append(kept, key+":"+value) }
		paintNode.attrs["style"] = strings.Join(kept, ";")
		if renderErr := renderNode(paintSurface, &paintNode, parent, m, gradients, patterns, ids, useStack, clipStack, budget); renderErr != nil {
			releasePaint()
			return nil, renderErr
		}
		clipFilterSurface(paintSurface, region)
		paintInputs[name] = paintSurface
		releases = append(releases, releasePaint)
		return paintSurface, nil
	}
	// BackgroundImage and BackgroundAlpha must resolve against one scope
	// snapshot for the lifetime of this filter invocation. In particular, a
	// nested feImage render may temporarily push another background context;
	// it must not cause later primitives in the caller's filter to switch
	// backdrop frames.
	var backgroundFrameResolved bool
	var backgroundSurface *image.RGBA
	var backgroundAlphaInput *image.RGBA
	lookup:=func(name string)(*image.RGBA,error){
		name=strings.TrimSpace(name)
		if name==""||name=="SourceGraphic"{return source,nil}
		if name=="SourceAlpha" {
			if sourceAlpha!=nil{return sourceAlpha,nil}
			var release func()
			var allocErr error
			sourceAlpha,release,allocErr=budget.allocate(dst.Bounds());if allocErr!=nil{return nil,allocErr}
			for y:=dst.Bounds().Min.Y;y<dst.Bounds().Max.Y;y++{for x:=dst.Bounds().Min.X;x<dst.Bounds().Max.X;x++{si,di:=source.PixOffset(x,y),sourceAlpha.PixOffset(x,y);sourceAlpha.Pix[di+3]=source.Pix[si+3]}}
			releases=append(releases,release)
			return sourceAlpha,nil
		}
		if name == "FillPaint" || name == "StrokePaint" { return materializePaint(name) }
		if name == "BackgroundImage" || name == "BackgroundAlpha" {
			if !backgroundFrameResolved {
				if frame := activeBackgroundFrame(budget); frame != nil {
					// Pin the surface itself, not just its context: nested
					// rendering may temporarily replace fields on a context.
					backgroundSurface = frame.surface
				}
				backgroundFrameResolved = true
			}
			if backgroundSurface == nil {
				return transparentBackground()
			}
			if name == "BackgroundImage" {
				return backgroundSurface, nil
			}
			if backgroundAlphaInput != nil {
				return backgroundAlphaInput, nil
			}
			backgroundAlpha, releaseAlpha, allocErr := makeBackgroundAlphaSurface(budget, dst.Bounds(), backgroundSurface)
			if allocErr != nil { return nil, allocErr }
			backgroundAlphaInput = backgroundAlpha
			releases = append(releases, releaseAlpha)
			return backgroundAlphaInput, nil
		}
		if img:=results[name];img!=nil{return img,nil}
		// A missing result (including a forward reference) is treated as
		// though no input were specified. At this point current is the
		// preceding primitive result, or SourceGraphic for the first one.
		return current,nil
	}
	for _,p:=range filter.children {
		if p.name=="title"||p.name=="desc"||p.name=="metadata"{continue}
		// display:none removes a renderable filter primitive from the rendering tree;
		// it contributes no result and leaves the preceding filter input unchanged.
		if strings.EqualFold(nodeProperty(p,"display"),"none") { continue }
		primitiveErr := func() error {
			var pendingRelease func()
			defer func() { if pendingRelease != nil { pendingRelease() } }()
			var auxiliaryReleases []func()
			defer func() { releaseFilterPrimitiveAuxiliarySurfaces(auxiliaryReleases) }()
			allocateAuxiliarySurface := func() (*image.RGBA, func(), error) {
				return allocateFilterPrimitiveAuxiliarySurface(budget, dst.Bounds(), &auxiliaryReleases)
			}
			allocatePrimitiveSurface := func() (*image.RGBA, func(), error) {
				surface, releaseSurface, allocErr := budget.allocate(dst.Bounds())
				if allocErr == nil { pendingRelease = releaseSurface }
				return surface, releaseSurface, allocErr
			}
			if surfaces>=32{return ErrDocumentTooComplex}
			var in1 *image.RGBA
		if filterPrimitiveUsesPrimaryInput(p) {
			if strings.TrimSpace(p.attrs["in"]) == "" {
				in1 = current
			} else {
				in1, err = lookup(p.attrs["in"])
				if err != nil {
					return err
				}
			}
		}
		defaultPrimitiveRegion := filterPrimitiveInputRegion(p, currentRegion, region, resultRegions)
		primitiveRegion, regionErr := svgFilterPrimitiveRegion(dst.Bounds(), region, defaultPrimitiveRegion, n, filter, p, m, ids, viewportWidth, viewportHeight)
		if regionErr != nil { return regionErr }
		var out *image.RGBA
		var release func()
		switch p.name {
		case "feGaussianBlur":
			sx, sy, e := parseFilterDeviation(p.attrs["stdDeviation"])
			if e != nil { return e }
			if sx > 64 || sy > 64 { return fmt.Errorf("SVG filter blur deviation exceeds limit") }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			blurInput := in1
			var releaseLinearInput func()
			if colorSpace == "linearRGB" && (sx != 0 || sy != 0) {
				blurInput, releaseLinearInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(blurInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseLinearInput != nil { releaseLinearInput() }
				return err
			}
			if sx == 0 && sy == 0 {
				copyFilterSurface(out, in1)
			} else if sx == 0 || sy == 0 {
				gaussianBlurRGBAOneAxis(out, blurInput, sx, sy)
			} else {
				tmp, releaseTmp, e := allocateAuxiliarySurface()
				if e != nil {
					release()
					if releaseLinearInput != nil { releaseLinearInput() }
					return e
				}
				gaussianBlurRGBA(out, tmp, blurInput, sx, sy)
				releaseTmp()
			}
			if releaseLinearInput != nil {
				releaseLinearInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}

		case "feColorMatrix":
			mode := strings.TrimSpace(p.attrs["type"])
			if mode == "" { mode = "matrix" }
			values, e := parseColorMatrixValues(mode, p.attrs["values"])
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			matrixInput := in1
			var releaseInput func()
			if colorSpace == "linearRGB" {
				matrixInput, releaseInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(matrixInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil { if releaseInput != nil { releaseInput() }; return err }
			applyColorMatrix(out, matrixInput, mode, values)
			if releaseInput != nil {
				releaseInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feComponentTransfer":
			functions, e := parseComponentTransfer(p)
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			transferInput := in1
			var releaseInput func()
			if colorSpace == "linearRGB" {
				transferInput, releaseInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(transferInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil { if releaseInput != nil { releaseInput() }; return err }
			applyComponentTransfer(out, transferInput, functions)
			if releaseInput != nil {				releaseInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feImage":
			// opacity is a non-inherited compositing property on the feImage
			// primitive. Keep it off the referenced subtree and apply it once
			// to the completed primitive surface below.
			primitiveOpacity := 1.0
			if raw, ok := styleProperty(p, "opacity"); ok {
				primitiveOpacity = parseOpacity(raw, 1)
			}
			href := filterImageHref(p.attrs)
			if strings.HasPrefix(href, "data:") {
				decoded, releaseDecoded, decodeErr := decodeFilterImageDataURIForRegion(href, budget, primitiveRegion.Dx(), primitiveRegion.Dy())
				if decodeErr != nil { return decodeErr }
				out, release, err = allocatePrimitiveSurface()
				if err != nil { releaseDecoded(); return err }
				if err = drawFilterRaster(out, decoded, primitiveRegion, p.attrs["preserveAspectRatio"]); err != nil {
					release()
					releaseDecoded()
					return err
				}
				releaseDecoded()
			} else {
				id, validFragment := svgSameDocumentFragmentID(href)
				if !validFragment { return fmt.Errorf("SVG feImage requires a valid internal fragment or supported image data URI") }
				target := ids[id]
				if target == nil { return fmt.Errorf("unresolved SVG feImage reference %q", href) }
				if useStack == nil { useStack = make(map[string]bool) }
				stackKey := "feImage:" + id
				if useStack[stackKey] { return fmt.Errorf("cyclic SVG feImage reference %q", href) }
				if activeSVGReferenceDepth(useStack, clipStack, budget) >= maxSVGReferenceDepth { return ErrDocumentTooComplex }				out, release, err = allocatePrimitiveSurface(); if err != nil { return err }
				instance := target
				if target.name == "symbol" {
					// A symbol is a reusable template. feImage's use-like
					// reference establishes a viewport sized by the primitive.
					clone := *target
					clone.name = "svg"
					clone.attrs = make(map[string]string, len(target.attrs)+4)
					for key, value := range target.attrs { clone.attrs[key] = value }
					for _, key := range []string{"x", "y", "width", "height"} {
						if value, ok := p.attrs[key]; ok { clone.attrs[key] = value }
					}
					instance = &clone
				}
				renderErr := renderFeImageFragment(out, primitiveRegion, useStack, stackKey, release, func() error {
						// A same-document feImage reference is rendered with use-element semantics:
					// referenced content inherits presentation properties from the feImage host,
					// not from the referenced element's original DOM parent. opacity is not
					// inherited; it is composited once on the resulting feImage surface.
					fragmentStyle := styleFor(p, parent)
					fragmentStyle.opacity = 1
					return renderNode(out, instance, fragmentStyle, m, gradients, patterns, ids, useStack, clipStack, budget)
				})
				if renderErr != nil { return renderErr }
			}
			if primitiveOpacity < 1 {
				if primitiveOpacity < 0 { primitiveOpacity = 0 }
				for i := 0; i < len(out.Pix); i += 4 {
					out.Pix[i] = uint8(math.Round(float64(out.Pix[i]) * primitiveOpacity))
					out.Pix[i+1] = uint8(math.Round(float64(out.Pix[i+1]) * primitiveOpacity))
					out.Pix[i+2] = uint8(math.Round(float64(out.Pix[i+2]) * primitiveOpacity))
					out.Pix[i+3] = uint8(math.Round(float64(out.Pix[i+3]) * primitiveOpacity))
				}
			}
		case "feTile":
			out, release, err = allocatePrimitiveSurface(); if err != nil { return err }
			tileInputRegion := filterTileInputRegion(p.attrs["in"], currentRegion, region, resultRegions)
			tileFilterSurface(out, in1, tileInputRegion)
		case "feDisplacementMap":
			in2 := current
			if strings.TrimSpace(p.attrs["in2"]) != "" {
				in2, err = lookup(p.attrs["in2"])
				if err != nil { return err }
			}
			scale, xChannel, yChannel, e := parseDisplacementMap(p, dst.Bounds())
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			displacementMap := in2
			var releaseMap func()
			if colorSpace == "linearRGB" {
				// Filter Effects applies color-interpolation-filters to in2 only.
				// The displaced source image in1 remains in its existing color space.
				displacementMap, releaseMap, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(displacementMap, in2, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseMap != nil { releaseMap() }
				return err
			}
			displacementMapRGBA(out, in1, displacementMap, scale, xChannel, yChannel)
			if releaseMap != nil { releaseMap() }
		case "feDropShadow":
			dx, e := parseFilterNumber(p.attrs["dx"], 2)
			if e != nil { return e }
			dy, e := parseFilterNumber(p.attrs["dy"], 2)
			if e != nil { return e }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG feDropShadow offset exceeds viewport limit")
			}
			sx, sy, e := parseFilterDeviation(p.attrs["stdDeviation"])
			if e != nil { return e }
			if sx > 64 || sy > 64 { return fmt.Errorf("SVG feDropShadow blur deviation exceeds limit") }
			floodColor := nodeProperty(p, "flood-color")
			if strings.TrimSpace(floodColor) == "" { floodColor = "black" }
			parsedColor := computedSVGFilterFloodColor(p)
			if parsedColor == nil { return fmt.Errorf("invalid SVG feDropShadow flood-color") }
			floodOpacity, e := parseFilterAlphaValue(nodeProperty(p, "flood-opacity"), 1)
			if e != nil { return e }
			if floodOpacity < 0 || floodOpacity > 1 { return fmt.Errorf("SVG feDropShadow flood-opacity must be between 0 and 1") }
			shadowColor := color.NRGBAModel.Convert(parsedColor).(color.NRGBA)
			shadowColor.A = filterByte(float64(shadowColor.A) * floodOpacity)
			out, release, err = allocatePrimitiveSurface()
			if err != nil { return err }
			alphaReleaseIndex := len(auxiliaryReleases)
			alphaSurface, releaseAlpha, e := allocateAuxiliarySurface()
			if e != nil { release(); return e }
			for y := in1.Bounds().Min.Y; y < in1.Bounds().Max.Y; y++ {
				for x := in1.Bounds().Min.X; x < in1.Bounds().Max.X; x++ {
					si, di := in1.PixOffset(x, y), alphaSurface.PixOffset(x, y)
					alphaSurface.Pix[di+3] = in1.Pix[si+3]
				}
			}
			if sx == 0 && sy == 0 {
				copyFilterSurface(out, alphaSurface)
			} else if sx == 0 || sy == 0 {
				gaussianBlurRGBAOneAxis(out, alphaSurface, sx, sy)
			} else {
				blurTmp, releaseBlurTmp, blurErr := allocateAuxiliarySurface()
				if blurErr != nil { releaseAlpha(); release(); return blurErr }
				gaussianBlurRGBA(out, blurTmp, alphaSurface, sx, sy)
				releaseBlurTmp()
			}
			// offsetRGBAFloat writes all destination pixels, including transparent
			// samples, so clearing this full surface first is redundant.
			offsetRGBAFloat(alphaSurface, out, dx, dy)
			// The blurred surface is no longer needed after offsetting. Promote
			// the offset surface to the primitive output instead of copying every
			// pixel back into the original allocation.
			oldRelease := release
			out, release = alphaSurface, releaseAlpha
			// The auxiliary alpha surface becomes the primitive output. Remove
			// its callback from the auxiliary cleanup list and transfer ownership
			// to the primitive's pending/output release path.
			auxiliaryReleases = append(auxiliaryReleases[:alphaReleaseIndex], auxiliaryReleases[alphaReleaseIndex+1:]...)
			pendingRelease = releaseAlpha
			oldRelease()
			for y := out.Bounds().Min.Y; y < out.Bounds().Max.Y; y++ {
				for x := out.Bounds().Min.X; x < out.Bounds().Max.X; x++ {
					i := out.PixOffset(x, y)
					a := float64(out.Pix[i+3]) / 255 * float64(shadowColor.A) / 255
					out.Pix[i] = filterByte(float64(shadowColor.R) * a)
					out.Pix[i+1] = filterByte(float64(shadowColor.G) * a)
					out.Pix[i+2] = filterByte(float64(shadowColor.B) * a)
					out.Pix[i+3] = filterByte(a * 255)
				}
			}
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { release(); return e }
			if colorSpace == "linearRGB" {
				// Drop-shadow compositing is performed in the primitive's filter
				// color space, just like the other color-sensitive filter ops.
				sourceLinear, releaseSourceLinear, linearErr := allocateAuxiliarySurface()
				if linearErr != nil { release(); return linearErr }
				convertFilterSurfaceColorSpace(out, out, true)
				convertFilterSurfaceColorSpace(sourceLinear, in1, true)
				mergeFilterSurface(out, sourceLinear)
				convertFilterSurfaceColorSpace(out, out, false)
				releaseSourceLinear()
			} else {
				mergeFilterSurface(out, in1)
			}
		case "feTurbulence":
			cfg, e := parseTurbulence(p, dst.Bounds())
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			out, release, err = allocatePrimitiveSurface(); if err != nil { return err }
			cfg.stitch = strings.TrimSpace(p.attrs["stitchTiles"]) == "stitch"
			cfg.tile = primitiveRegion
			renderTurbulence(out, cfg)
			if colorSpace == "linearRGB" {
				// Turbulence channel values are generated in the primitive's
				// interpolation space; convert linearRGB output to the renderer's
				// sRGB storage representation before exposing the result.
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feConvolveMatrix":
			kernel, columns, rows, divisor, bias, targetX, targetY, edgeMode, preserveAlpha, e := parseConvolveMatrix(p)
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			convolveInput := in1
			var releaseInput func()
			if colorSpace == "linearRGB" {
				convolveInput, releaseInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(convolveInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseInput != nil { releaseInput() }
				return err
			}
			unitX, unitY, hasUnitLength, unitErr := parseConvolveKernelUnitLength(p)
			if unitErr != nil {
				release()
				if releaseInput != nil { releaseInput() }
				return unitErr
			}
			if hasUnitLength {
				unitMatrix, matrixErr := convolvePrimitiveUnitMatrix(n, filter, m, ids)
				if matrixErr != nil {
					release()
					if releaseInput != nil { releaseInput() }
					return matrixErr
				}
				stepX := matrix{a: unitMatrix.a * unitX, b: unitMatrix.b * unitX}
				stepY := matrix{a: unitMatrix.c * unitY, b: unitMatrix.d * unitY}
				if !stepX.finite() || !stepY.finite() {
					release()
					if releaseInput != nil { releaseInput() }
					return fmt.Errorf("non-finite SVG feConvolveMatrix kernelUnitLength transform")
				}
				convolveMatrixRGBAWithUnitLength(out, convolveInput, kernel, columns, rows, divisor, bias, targetX, targetY, edgeMode, preserveAlpha, stepX, stepY)
			} else {
				convolveMatrixRGBA(out, convolveInput, kernel, columns, rows, divisor, bias, targetX, targetY, edgeMode, preserveAlpha)
			}
			if releaseInput != nil {
				releaseInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feMorphology":
			radiusX, radiusY, e := parseFilterDeviation(p.attrs["radius"])
			if e != nil { return e }
			if radiusX > 32 || radiusY > 32 { return fmt.Errorf("SVG filter morphology radius exceeds limit") }
			operator := strings.TrimSpace(p.attrs["operator"])
			if operator == "" { operator = "erode" }
			if operator != "erode" && operator != "dilate" { return fmt.Errorf("unsupported SVG feMorphology operator %q", operator) }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			rx, ry := int(math.Ceil(radiusX)), int(math.Ceil(radiusY))
			morphologyInput := in1
			var releaseInput func()
			if colorSpace == "linearRGB" && (rx != 0 || ry != 0) {
				morphologyInput, releaseInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(morphologyInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseInput != nil { releaseInput() }
				return err
			}
			if rx == 0 && ry == 0 {
				copyFilterSurface(out, morphologyInput)
			} else if rx == 0 || ry == 0 {
				morphologyRGBAOneAxis(out, morphologyInput, max(rx, ry), rx != 0, operator == "dilate")
			} else {
				tmp, releaseTmp, allocErr := allocateAuxiliarySurface()
				if allocErr != nil {
					release()
					if releaseInput != nil { releaseInput() }
					return allocErr
				}
				morphologyRGBA(out, tmp, morphologyInput, rx, ry, operator == "dilate")
				releaseTmp()
			}
			if releaseInput != nil {
				releaseInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feOffset":
			dx, e := parseFilterNumber(p.attrs["dx"], 0)
			if e != nil { return e }
			dy, e := parseFilterNumber(p.attrs["dy"], 0)
			if e != nil { return e }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG filter offset exceeds viewport limit")
			}
			// color-interpolation-filters does not affect feOffset. In
			// particular, fractional sampling must not be gamma-converted:
			// offset is a geometric resampling operation, not a color operation.
			out, release, err = allocatePrimitiveSurface()
			if err != nil { return err }
			offsetRGBAFloat(out, in1, dx, dy)
		case "feFlood":
			raw:=nodeProperty(p,"flood-color");if strings.TrimSpace(raw)==""{raw="black"}
			col:=computedSVGFilterFloodColor(p);if col==nil{return fmt.Errorf("invalid SVG feFlood flood-color")}
			alpha,e:=parseFilterAlphaValue(nodeProperty(p,"flood-opacity"),1);if e!=nil{return e}
			alpha=math.Max(0,math.Min(1,alpha))
			out,release,err=allocatePrimitiveSurface();if err!=nil{return err}
			nrgba:=color.NRGBAModel.Convert(col).(color.NRGBA);nrgba.A=uint8(math.Round(float64(nrgba.A)*alpha))
			for y:=out.Bounds().Min.Y;y<out.Bounds().Max.Y;y++{for x:=out.Bounds().Min.X;x<out.Bounds().Max.X;x++{blend(out,x,y,nrgba)}}
		case "feBlend":
			in2 := current
			if strings.TrimSpace(p.attrs["in2"]) != "" {
				in2, err = lookup(p.attrs["in2"])
				if err != nil { return err }
			}
			mode := strings.TrimSpace(p.attrs["mode"])
			if mode == "" { mode = "normal" }
			if mode != "normal" && mode != "multiply" && mode != "screen" && mode != "darken" && mode != "lighten" &&
				mode != "color-dodge" && mode != "color-burn" && mode != "hard-light" && mode != "soft-light" &&
				mode != "difference" && mode != "exclusion" && mode != "overlay" && mode != "hue" && mode != "saturation" &&
				mode != "color" && mode != "luminosity" {
				return fmt.Errorf("unsupported SVG feBlend mode %q", mode)			}
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			blendA, blendB := in1, in2
			var releaseA, releaseB func()
			if colorSpace == "linearRGB" {
				blendA, releaseA, e = allocateAuxiliarySurface()
				if e != nil { return e }
				blendB, releaseB, e = allocateAuxiliarySurface()
				if e != nil { releaseA(); return e }
				convertFilterSurfaceColorSpace(blendA, in1, true)
				convertFilterSurfaceColorSpace(blendB, in2, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseA != nil { releaseA() }
				if releaseB != nil { releaseB() }
				return err
			}
			if p.attrs["no-composite"] == "no-composite" {
				blendFilterSurfacesNoComposite(out, blendA, blendB, mode)
			} else {
				blendFilterSurfaces(out, blendA, blendB, mode)
			}
			if releaseA != nil {
				releaseA()
				releaseB()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feComposite":
			in2 := current
			if strings.TrimSpace(p.attrs["in2"]) != "" {
				in2, err = lookup(p.attrs["in2"])
				if err != nil { return err }
			}
			op:=strings.TrimSpace(p.attrs["operator"]);if op==""{op="over"}
			if op!="over"&&op!="in"&&op!="out"&&op!="atop"&&op!="xor"&&op!="lighter"&&op!="arithmetic"{return fmt.Errorf("unsupported SVG feComposite operator %q",op)}
			ks:=[4]float64{}
			if op=="arithmetic"{for i,key:=range []string{"k1","k2","k3","k4"}{ks[i],e=parseCompositeCoefficient(p.attrs[key]);if e!=nil{return e}}}
			compositeA,compositeB:=in1,in2
			var releaseA,releaseB func()
			colorSpace,e:=filterColorInterpolation(p, filter, inheritedInterpolation);if e!=nil{return e}
			// Porter-Duff operators combine premultiplied color channels just
			// like arithmetic compositing. Convert both inputs to the selected
			// interpolation space before applying any feComposite operator.
			if colorSpace=="linearRGB" {
				compositeA,releaseA,e=allocateAuxiliarySurface();if e!=nil{return e}
				compositeB,releaseB,e=allocateAuxiliarySurface();if e!=nil{releaseA();return e}
				convertFilterSurfaceColorSpace(compositeA,in1,true)
				convertFilterSurfaceColorSpace(compositeB,in2,true)
			}
			out,release,err=allocatePrimitiveSurface()
			if err!=nil {if releaseA!=nil{releaseA()};if releaseB!=nil{releaseB()};return err}
			compositeFilterSurfaces(out,compositeA,compositeB,op,ks)
			if releaseA!=nil {
				releaseA();releaseB()
				convertFilterSurfaceColorSpace(out,out,false)
			}
		case "feSpecularLighting":
			parameters, parseErr := parseSVGFilterLighting(p)
			if parseErr != nil { return parseErr }
			if colorErr := resolveSVGFilterLightingColor(p, &parameters); colorErr != nil { return colorErr }
			colorSpace, colorErr := filterColorInterpolation(p, filter, inheritedInterpolation)
			if colorErr != nil { return colorErr }
			out, release, err = allocatePrimitiveSurface()
			if err != nil { return err }
			snapshot, _, snapshotErr := allocateAuxiliarySurface()
			if snapshotErr != nil {
				release()
				return snapshotErr
			}
			copyFilterSurface(snapshot, in1)
			if err = renderSVGFilterSpecularLightingInternal(out, snapshot, parameters, m, colorSpace, false); err != nil {
				release()
				return err
			}
		case "feDiffuseLighting":
			parameters, parseErr := parseSVGFilterLighting(p)
			if parseErr != nil { return parseErr }
			if colorErr := resolveSVGFilterLightingColor(p, &parameters); colorErr != nil { return colorErr }
			colorSpace, colorErr := filterColorInterpolation(p, filter, inheritedInterpolation)
			if colorErr != nil { return colorErr }
			out, release, err = allocatePrimitiveSurface()
			if err != nil { return err }
			snapshot, _, snapshotErr := allocateAuxiliarySurface()
			if snapshotErr != nil {
				release()
				return snapshotErr
			}
			copyFilterSurface(snapshot, in1)
			if err = renderSVGFilterDiffuseLightingInternal(out, snapshot, parameters, m, colorSpace, false); err != nil {
				release()
				return err
			}
		case "feMerge":
			colorSpace, colorErr := filterColorInterpolation(p, filter, inheritedInterpolation)
			if colorErr != nil { return colorErr }
			out,release,err=allocatePrimitiveSurface();if err!=nil{return err}
			var mergeInputScratch *image.RGBA
			if colorSpace == "linearRGB" {
				mergeInputScratch, _, err = allocateAuxiliarySurface()
				if err != nil {
					release()
					return err
				}
			}
			mergeNodes:=0
			for _,child:=range p.children {
				if isSVGFilterInertChildElement(child.name) { continue }
				if child.name!="feMergeNode"{release();return fmt.Errorf("%w: feMerge child %s",ErrUnsupportedElement,child.name)}
				mergeNodes++;if mergeNodes>32{release();return ErrDocumentTooComplex}
				input:=current
				if strings.TrimSpace(child.attrs["in"])!="" {input,err=lookup(child.attrs["in"]);if err!=nil{release();return err}}
				if mergeInputScratch != nil {
					convertFilterSurfaceColorSpace(mergeInputScratch, input, true)
					input = mergeInputScratch
				}
				mergeFilterSurface(out,input)
			}
			if mergeNodes==0{release();return fmt.Errorf("SVG feMerge requires at least one feMergeNode")}
			if mergeInputScratch != nil {
				convertFilterSurfaceColorSpace(out, out, false)
			}
		default:
			return fmt.Errorf("%w: filter primitive %s",ErrUnsupportedElement,p.name)
		}
 		clipFilterSurface(out, primitiveRegion)
			surfaces++;releases=append(releases,release);pendingRelease=nil;current=out
			currentRegion = primitiveRegion
			if name:=strings.TrimSpace(p.attrs["result"]);name!=""{results[name]=out;resultRegions[name]=primitiveRegion}
			return nil
		}()
		if primitiveErr != nil { return primitiveErr }
	}
	// The viewport transform is constant for the whole filter surface. Build
	// its inverse once rather than recomputing a matrix determinant per pixel.
	var clipInverse affineInverse
	clipInverseOK := !nestedViewportClip
	if nestedViewportClip {
		clipInverse, clipInverseOK = newAffineInverse(clipTransform)
	}
	for y:=region.Min.Y;y<region.Max.Y;y++{for x:=region.Min.X;x<region.Max.X;x++{
		if nestedViewportClip {
			if !clipInverseOK { continue }
			ux, uy, ok := clipInverse.point(clipTransform, float64(x)+0.5, float64(y)+0.5)
			if !ok || ux < clipX || ux >= clipX+clipWidth || uy < clipY || uy >= clipY+clipHeight { continue }
		}
		i:=current.PixOffset(x,y);a:=current.Pix[i+3];if a==0 || opacity==0{continue}
		outA:=uint8(math.Round(float64(a)*opacity))
		blend(dst,x,y,color.NRGBA{R:uint8(min(255,uint32(current.Pix[i])*255/uint32(a))),G:uint8(min(255,uint32(current.Pix[i+1])*255/uint32(a))),B:uint8(min(255,uint32(current.Pix[i+2])*255/uint32(a))),A:outA})
	}}
	return nil
}


func nestedSVGViewportContains(transform matrix, x, y, width, height, px, py float64) bool {
	inverse, ok := newAffineInverse(transform)
	if !ok { return false }
	ux, uy, ok := inverse.point(transform, px, py)
	return ok && ux >= x && ux < x+width && uy >= y && uy < y+height
}

func svgFilterRegion(viewport image.Rectangle,n,filter *svgNode,m matrix,ids map[string]*svgNode,viewportWidth,viewportHeight float64)(image.Rectangle,error){
 if n == nil { return image.Rectangle{}, fmt.Errorf("SVG filter region requires a target node") }
 if filter == nil { return image.Rectangle{}, fmt.Errorf("SVG filter region requires a filter node") }
 units:=strings.TrimSpace(filter.attrs["filterUnits"]);if units==""{units="objectBoundingBox"};if units!="objectBoundingBox"&&units!="userSpaceOnUse"{return image.Rectangle{},fmt.Errorf("unsupported filterUnits %q",units)}
 // Validate explicit values before geometry can short-circuit an empty target.
 for _, key := range []string{"x","y","width","height"} {
  raw:=strings.TrimSpace(filter.attrs[key]);if raw==""{continue}
  if strings.HasSuffix(raw,"%") { raw=strings.TrimSpace(strings.TrimSuffix(raw,"%"));if raw=="" { return image.Rectangle{},fmt.Errorf("invalid SVG filter number %q",filter.attrs[key]) } }
  if _,err:=parseFilterNumber(raw,0);err!=nil{return image.Rectangle{},err}
 }
 bounds,err:=nodeGeometryBounds(n,ids,make(map[string]bool));if err!=nil{return image.Rectangle{},err}
 if !bounds.valid||bounds.maxX<=bounds.minX||bounds.maxY<=bounds.minY{return image.Rectangle{},nil}
 target:=identity()
 if n.name != "svg" { target,err=nodeTransform(n);if err!=nil{return image.Rectangle{},fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)} }
 width,height:=bounds.maxX-bounds.minX,bounds.maxY-bounds.minY
 base,composeErr:=multiplyFiniteMatrices(m,target);if composeErr!=nil{return image.Rectangle{},fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}
 if units=="objectBoundingBox"{base,composeErr=multiplyFiniteMatrices(base,matrix{a:width,d:height,e:bounds.minX,f:bounds.minY});if composeErr!=nil{return image.Rectangle{},fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}}
 // Percentages in userSpaceOnUse are based on the active viewport's
 // viewBox extents. The viewBox transform accounts for its minimum values;
 // they must not be added to percentage-derived x/y coordinates.
 // objectBoundingBox percentages remain relative to the target geometry.
 percentWidth, percentHeight := width, height
 if units == "userSpaceOnUse" {
  percentWidth, percentHeight = viewportWidth, viewportHeight
 }
 value := func(key string, fallback, axis float64) (float64, error) {
  raw := strings.TrimSpace(filter.attrs[key])
  if raw == "" { return fallback, nil }
  if strings.HasSuffix(raw, "%") {
   v, err := parseFilterNumber(strings.TrimSpace(strings.TrimSuffix(raw, "%")), 0)
   if err != nil { return 0, err }
   return v / 100 * axis, nil
  }
  return parseFilterNumber(raw, 0)
 }
 xFallback, yFallback := -0.1*width, -0.1*height
 wFallback, hFallback := 1.2*width, 1.2*height
 if units == "userSpaceOnUse" {
  xFallback, yFallback = -0.1*viewportWidth, -0.1*viewportHeight
  wFallback, hFallback = 1.2*viewportWidth, 1.2*viewportHeight
 }
 x, err := value("x", xFallback, percentWidth)
 if err != nil { return image.Rectangle{}, err }
 y, err := value("y", yFallback, percentHeight)
 if err != nil { return image.Rectangle{}, err }
 w, err := value("width", wFallback, percentWidth)
 if err != nil { return image.Rectangle{}, err }
 h, err := value("height", hFallback, percentHeight)
 if err != nil { return image.Rectangle{}, err }
 if w<=0||h<=0{return image.Rectangle{},nil}
 b,valid:=transformedFilterBounds(base,x,y,w,h);if !valid{return image.Rectangle{},fmt.Errorf("non-finite SVG filter region")};minX:=math.Max(float64(viewport.Min.X),b.minX);minY:=math.Max(float64(viewport.Min.Y),b.minY);maxX:=math.Min(float64(viewport.Max.X),b.maxX);maxY:=math.Min(float64(viewport.Max.Y),b.maxY)
 if maxX<=minX||maxY<=minY{return image.Rectangle{},nil};return image.Rect(int(math.Floor(minX)),int(math.Floor(minY)),int(math.Ceil(maxX)),int(math.Ceil(maxY))).Intersect(viewport),nil
}
func transformedFilterBounds(base matrix, x, y, width, height float64) (floatBounds, bool) {
	var bounds floatBounds
	right, bottom := x+width, y+height
	if !base.finite() || !finiteMatrixValue(x) || !finiteMatrixValue(y) ||
		!finiteMatrixValue(width) || !finiteMatrixValue(height) ||
		!finiteMatrixValue(right) || !finiteMatrixValue(bottom) {
		return bounds, false
	}
	for _, point := range [][2]float64{{x, y}, {right, y}, {right, bottom}, {x, bottom}} {
		px, py := base.point(point[0], point[1])
		if !finiteMatrixValue(px) || !finiteMatrixValue(py) {
			return floatBounds{}, false
		}
		bounds.addPoint(px, py)
	}
	return bounds, bounds.valid
}


// filterPrimitiveInputRegion returns the default subregion for a primitive
// from the subregions of its inputs. Standard inputs and input-independent
// primitives use the complete filter region; feTile also defaults to it.
func filterPrimitiveInputRegion(primitive *svgNode, current image.Rectangle, filterRegion image.Rectangle, named map[string]image.Rectangle) image.Rectangle {
	if primitive == nil {
		return filterRegion
	}
	switch primitive.name {
	case "feFlood", "feImage", "feTurbulence", "feTile":
		return filterRegion
	}
	inputs := make([]string, 0, 3)
	addInput := func(raw string) {
		name := strings.TrimSpace(raw)
		if name == "" {
			return
		}
		inputs = append(inputs, name)
	}
	addInput(primitive.attrs["in"])
	// Only these primitives consume in2. Do not let an irrelevant in2
	// attribute on a single-input primitive widen its default subregion.
	twoInput := primitive.name == "feBlend" || primitive.name == "feComposite" || primitive.name == "feDisplacementMap"
	if twoInput {
		addInput(primitive.attrs["in2"])
		// An omitted in defaults to the current previous-primitive result.
		if strings.TrimSpace(primitive.attrs["in"]) == "" || strings.TrimSpace(primitive.attrs["in2"]) == "" {
			inputs = append(inputs, "CURRENT")
		}
	}
	if primitive.name == "feMerge" {
		inputs = inputs[:0]
		for _, child := range primitive.children {
			if child.name == "feMergeNode" {
				if strings.TrimSpace(child.attrs["in"]) == "" {
					inputs = append(inputs, "CURRENT")
				} else {
					addInput(child.attrs["in"])
				}
			}
		}
	}
	if len(inputs) == 0 {
		return current
	}
	var union image.Rectangle
	resolvedInput := false
	for _, name := range inputs {
		var subregion image.Rectangle
		switch name {
		case "CURRENT":
			subregion = current
		case "SourceGraphic", "SourceAlpha", "BackgroundImage", "BackgroundAlpha", "FillPaint", "StrokePaint":
			subregion = filterRegion
		default:
			value, ok := named[name]
			if !ok {
				// Match lookup(): unresolved and forward result references use CURRENT.
				subregion = current
			} else {
				// A defined empty result remains empty; it is not a missing result.
				subregion = value
			}
		}
		if !resolvedInput {
			union = subregion
			resolvedInput = true
		} else {
			union = union.Union(subregion)
		}
	}
	// An explicitly referenced empty named-result subregion is meaningful:
	// do not silently widen it to the previous primitive's current region.
	if !resolvedInput {
		return current
	}
	return union.Intersect(filterRegion)
}

// svgFilterPrimitiveRegion resolves an explicit primitive subregion. The
// renderer keeps full-size intermediate surfaces for predictable memory
// accounting, then clears pixels outside this bounded rectangle.
// filterPrimitiveDefaultBounds maps a device-space input subregion back into
// the primitive coordinate system. Transforming all four corners is required// because rotation and skew turn an axis-aligned device rectangle into a
// non-axis-aligned quadrilateral.
func filterPrimitiveDefaultBounds(region image.Rectangle, transform matrix) (floatBounds, error) {
	var bounds floatBounds
	if region.Empty() {
		return bounds, nil
	}
	inverse, ok := newAffineInverse(transform)
	if !ok {
		return bounds, fmt.Errorf("cannot map filter input subregion through a non-invertible primitive transform")
	}
	for _, point := range [][2]float64{
		{float64(region.Min.X), float64(region.Min.Y)},
		{float64(region.Max.X), float64(region.Min.Y)},
		{float64(region.Max.X), float64(region.Max.Y)},
		{float64(region.Min.X), float64(region.Max.Y)},
	} {
		x, y, valid := inverse.point(transform, point[0], point[1])
		if !valid {
			return floatBounds{}, fmt.Errorf("non-finite filter input subregion inverse transform")
		}
		bounds.addPoint(x, y)
	}
	if !bounds.valid {
		return floatBounds{}, fmt.Errorf("invalid filter input subregion bounds")
	}
	return bounds, nil
}

func svgFilterPrimitiveRegion(viewport, filterRegion, defaultRegion image.Rectangle, target, filter, primitive *svgNode, m matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64) (image.Rectangle, error) {
	if target == nil {
		return image.Rectangle{}, fmt.Errorf("SVG filter primitive region requires a target node")
	}
	if filter == nil {
		return image.Rectangle{}, fmt.Errorf("SVG filter primitive region requires a filter node")
	}
	if primitive == nil {
		return image.Rectangle{}, fmt.Errorf("SVG filter primitive region requires a primitive node")
	}
	// Validate filter-level units even when clipping leaves no pixels to draw.
	units := strings.TrimSpace(filter.attrs["primitiveUnits"])
	if units == "" {
		units = "userSpaceOnUse"
	}
	if units != "userSpaceOnUse" && units != "objectBoundingBox" {
		return image.Rectangle{}, fmt.Errorf("unsupported primitiveUnits %q", units)
	}
	// Validate explicit primitive-region numbers before empty clipping or
	// geometry can short-circuit the calculation. Percentages are parsed
	// here without resolving their axis-dependent values.
	for _, key := range []string{"x", "y", "width", "height"} {
		raw := strings.TrimSpace(primitive.attrs[key])
		if raw == "" {
			continue
		}
		if strings.HasSuffix(raw, "%") {
			raw = strings.TrimSpace(strings.TrimSuffix(raw, "%"))
			if raw == "" {
				return image.Rectangle{}, fmt.Errorf("invalid SVG filter number %q", primitive.attrs[key])
			}
		}
		if _, err := parseFilterNumber(raw, 0); err != nil {
			return image.Rectangle{}, err
		}
	}
	// Keep all subsequent floating-point-to-integer conversions bounded by the
	// actual destination. Callers normally pass an already-clipped filter
	// region, but intersect here as a defensive invariant for direct callers
	// and future filter-region implementations.
	filterRegion = filterRegion.Intersect(viewport)
	if filterRegion.Empty() {
		return image.Rectangle{}, nil
	}
	if strings.TrimSpace(primitive.attrs["x"]) == "" && strings.TrimSpace(primitive.attrs["y"]) == "" && strings.TrimSpace(primitive.attrs["width"]) == "" && strings.TrimSpace(primitive.attrs["height"]) == "" {
		return defaultRegion.Intersect(filterRegion).Intersect(viewport), nil
	}
	bounds, err := nodeGeometryBounds(target, ids, make(map[string]bool))
	if err != nil { return image.Rectangle{}, err }
	if !bounds.valid || bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY { return image.Rectangle{}, nil }
	targetTransform, err := nodeTransform(target)
	if err != nil { return image.Rectangle{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err) }
	base, composeErr := multiplyFiniteMatrices(m, targetTransform)
	if composeErr != nil {
		return image.Rectangle{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, composeErr)
	}
	if units == "objectBoundingBox" {
		base, composeErr = multiplyFiniteMatrices(base, matrix{a: bounds.maxX-bounds.minX, d: bounds.maxY-bounds.minY, e: bounds.minX, f: bounds.minY})
		if composeErr != nil {
			return image.Rectangle{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, composeErr)
		}
	}
	width, height := bounds.maxX-bounds.minX, bounds.maxY-bounds.minY
	percentWidth, percentHeight := width, height
	if units == "userSpaceOnUse" {
		percentWidth, percentHeight = viewportWidth, viewportHeight
	}
	value := func(key string, fallback, axis float64) (float64, error) {
		raw := strings.TrimSpace(primitive.attrs[key])
		if raw == "" { return fallback, nil }
		if strings.HasSuffix(raw, "%") {
			v, e := parseFilterNumber(strings.TrimSpace(strings.TrimSuffix(raw, "%")), 0)
			if e != nil { return 0, e }
			if units == "objectBoundingBox" { return v / 100, nil }
			// userSpaceOnUse percentages are resolved from the active
			// viewport extent. The viewBox transform handles its origin;
			// do not add the target bounds minimum to x/y.
			return v * axis / 100, nil
		}
		return parseFilterNumber(raw, 0)
	}
	// Omitted components inherit the input subregion, expressed in the
	// primitive coordinate system. The input rectangle is device-space; map
	// its four corners through the inverse target/viewport (and optional
	// objectBoundingBox) transform before applying per-component defaults.
	var defaultBounds floatBounds
	needsInputDefaults := false
	for _, key := range []string{"x", "y", "width", "height"} {
		if strings.TrimSpace(primitive.attrs[key]) == "" {
			needsInputDefaults = true
			break
		}
	}
	if needsInputDefaults {
		var inverseErr error
		defaultBounds, inverseErr = filterPrimitiveDefaultBounds(defaultRegion.Intersect(filterRegion), base)
		if inverseErr != nil {
			return image.Rectangle{}, inverseErr
		}
	}
	// base includes the target object-box mapping for objectBoundingBox, so
	// these inverse-mapped defaults are normalized coordinates in that mode.
	xFallback, yFallback := defaultBounds.minX, defaultBounds.minY
	wFallback, hFallback := defaultBounds.maxX-defaultBounds.minX, defaultBounds.maxY-defaultBounds.minY
	x, e := value("x", xFallback, percentWidth); if e != nil { return image.Rectangle{}, e }
	y, e := value("y", yFallback, percentHeight); if e != nil { return image.Rectangle{}, e }
	w, e := value("width", wFallback, percentWidth); if e != nil { return image.Rectangle{}, e }
	h, e := value("height", hFallback, percentHeight); if e != nil { return image.Rectangle{}, e }
	if w <= 0 || h <= 0 { return image.Rectangle{}, nil }
	b, valid := transformedFilterBounds(base, x, y, w, h)
	if !valid { return image.Rectangle{}, fmt.Errorf("non-finite SVG filter primitive region") }
	minX := math.Max(float64(filterRegion.Min.X), b.minX)
	minY := math.Max(float64(filterRegion.Min.Y), b.minY)
	maxX := math.Min(float64(filterRegion.Max.X), b.maxX)
	maxY := math.Min(float64(filterRegion.Max.Y), b.maxY)
	if maxX <= minX || maxY <= minY { return image.Rectangle{}, nil }
	return image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY))).Intersect(viewport), nil
}


// drawFilterRaster places an embedded raster image into the filter primitive
// subregion. The default preserveAspectRatio behavior is xMidYMid meet.
func rgbaPixelStorageOverlaps(a, b *image.RGBA) bool {
	if a == nil || b == nil || len(a.Pix) == 0 || len(b.Pix) == 0 {
		return false
	}
	aStart := reflect.ValueOf(a.Pix).Pointer()
	bStart := reflect.ValueOf(b.Pix).Pointer()
	aEnd := aStart + uintptr(len(a.Pix))
	bEnd := bStart + uintptr(len(b.Pix))
	return aStart < bEnd && bStart < aEnd
}

func drawFilterRaster(dst *image.RGBA, src image.Image, region image.Rectangle, preserveAspectRatio string) error {
	if dst == nil || src == nil { return fmt.Errorf("SVG feImage requires a raster source and destination") }
	region = region.Intersect(dst.Bounds())
	bounds := src.Bounds()

	fields := strings.Fields(strings.TrimSpace(preserveAspectRatio))
	deferred := len(fields) > 0 && fields[0] == "defer"
	if deferred {
		fields = fields[1:]
		if len(fields) == 0 {
			return fmt.Errorf("SVG feImage preserveAspectRatio defer requires an alignment value")
		}
	}
	align, mode := "xMidYMid", "meet"
	if len(fields) > 0 { align = fields[0] }
	if len(fields) > 1 { mode = fields[1] }
	if len(fields) > 2 { return fmt.Errorf("invalid SVG feImage preserveAspectRatio") }
	if align != "none" && align != "xMinYMin" && align != "xMidYMin" && align != "xMaxYMin" &&
		align != "xMinYMid" && align != "xMidYMid" && align != "xMaxYMid" &&
		align != "xMinYMax" && align != "xMidYMax" && align != "xMaxYMax" { return fmt.Errorf("invalid SVG feImage preserveAspectRatio alignment %q", align) }
	if mode != "meet" && mode != "slice" { return fmt.Errorf("invalid SVG feImage preserveAspectRatio mode %q", mode) }
	// The optional meetOrSlice token is ignored when align is none.

	// Invalid presentation attributes must be rejected even when there is
	// nothing to paint. Avoid alias-copy work and scale calculations for
	// empty inputs only after validating the attribute.
	if region.Empty() || bounds.Empty() { return nil }

	// The destination is cleared before drawing. Preserve the source when
	// the two RGBA images share any backing pixels, including distinct
	// SubImage views of the same allocation.
	if sourceRGBA, ok := src.(*image.RGBA); ok && rgbaPixelStorageOverlaps(sourceRGBA, dst) {
		copyOfSource := image.NewRGBA(bounds)
		draw.Draw(copyOfSource, bounds, sourceRGBA, bounds.Min, draw.Src)
		src = copyOfSource
		bounds = src.Bounds()
	}

	// Validate all arguments before mutating a caller-owned destination.
	// feImage replaces its primitive subregion, leaving uncovered pixels
	// transparent even when the destination surface is reused.
	for y := region.Min.Y; y < region.Max.Y; y++ {
		offset := dst.PixOffset(region.Min.X, y)
		clear(dst.Pix[offset : offset+region.Dx()*4])
	}

	regionW, regionH := float64(region.Dx()), float64(region.Dy())
	sourceW, sourceH := float64(bounds.Dx()), float64(bounds.Dy())
	scaleX, scaleY := regionW/sourceW, regionH/sourceH
	left, top := float64(region.Min.X), float64(region.Min.Y)
	if align != "none" {
		scale := math.Min(scaleX, scaleY)
		if mode == "slice" { scale = math.Max(scaleX, scaleY) }
		scaleX, scaleY = scale, scale
		contentW, contentH := sourceW*scale, sourceH*scale
		if strings.Contains(align, "xMid") { left += (regionW-contentW)/2 } else if strings.Contains(align, "xMax") { left += regionW-contentW }
		if strings.Contains(align, "YMid") { top += (regionH-contentH)/2 } else if strings.Contains(align, "YMax") { top += regionH-contentH }
	}
	contentRight := left + sourceW*scaleX
	contentBottom := top + sourceH*scaleY
	for y := region.Min.Y; y < region.Max.Y; y++ {
		cy := float64(y) + 0.5
		if cy < top || cy >= contentBottom { continue }
		sy := bounds.Min.Y + int((cy-top)/scaleY)
		if sy < bounds.Min.Y { sy = bounds.Min.Y }; if sy >= bounds.Max.Y { sy = bounds.Max.Y-1 }		for x := region.Min.X; x < region.Max.X; x++ {
			cx := float64(x) + 0.5
			if cx < left || cx >= contentRight { continue }
			sx := bounds.Min.X + int((cx-left)/scaleX)
			if sx < bounds.Min.X { sx = bounds.Min.X }; if sx >= bounds.Max.X { sx = bounds.Max.X-1 }
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return nil
}

func clipFilterSurface(surface *image.RGBA, region image.Rectangle) {
	if surface == nil {
		return
	}
	bounds := surface.Bounds()
	region = region.Intersect(bounds)
	if region == bounds {
		return
	}
	rowBytes := bounds.Dx() * 4
	if region.Empty() {
		// Pix may share a larger backing buffer when surface is a SubImage.		// Clear only the rows covered by this image view.
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			row := surface.PixOffset(bounds.Min.X, y)
			clear(surface.Pix[row : row+rowBytes])
		}
		return
	}
	leftBytes := (region.Min.X - bounds.Min.X) * 4
	rightStart := (region.Max.X - bounds.Min.X) * 4
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		row := surface.PixOffset(bounds.Min.X, y)
		if y < region.Min.Y || y >= region.Max.Y {
			clear(surface.Pix[row : row+rowBytes])
			continue
		}
		if leftBytes > 0 {
			clear(surface.Pix[row : row+leftBytes])
		}
		if rightStart < rowBytes {
			clear(surface.Pix[row+rightStart : row+rowBytes])
		}
	}
}






type turbulenceConfig struct { frequencyX,frequencyY float64; octaves int; seed int64; fractal, stitch bool; tile image.Rectangle }



const maxFilterImageDataBytes = 8 << 20
const maxFilterImagePixels = 16 << 20


func validateFilterImageReferenceCycles(filter *svgNode, ids map[string]*svgNode) error {
	visiting := make(map[string]bool)
	visited := make(map[string]bool)
	activeUse := make(map[string]bool)
	var visitID func(string) error
	var scan func(*svgNode) error
	visitID = func(id string) error {
		if visiting[id] {
			return fmt.Errorf("cyclic SVG feImage reference %q", "#"+id)
		}
		if visited[id] { return nil }
		if len(visiting)+len(activeUse) >= maxSVGReferenceDepth { return ErrDocumentTooComplex }
		target := ids[id]
		if target == nil { return fmt.Errorf("unresolved SVG feImage reference %q", "#"+id) }
		visiting[id] = true
		if err := scan(target); err != nil { return err }
		delete(visiting, id)
		visited[id] = true
		return nil
	}
	scan = func(node *svgNode) error {
		if node == nil || strings.EqualFold(strings.TrimSpace(nodeProperty(node, "display")), "none") { return nil }
		switch node.name {
		case "defs", "metadata", "title", "desc":
			return nil
		}
		if node.name == "feImage" || node.name == "use" {
			href := filterImageHref(node.attrs)
			if id, validFragment := svgSameDocumentFragmentID(href); validFragment {
				if node.name == "feImage" {
					if err := visitID(id); err != nil { return err }
				} else if target := ids[id]; target != nil && !activeUse[id] {
					if len(visiting)+len(activeUse) >= maxSVGReferenceDepth { return ErrDocumentTooComplex }
					activeUse[id] = true
					err := scan(target)
					delete(activeUse, id)
					if err != nil { return err }
				}
			}
		}
		for _, child := range node.children {
			if err := scan(child); err != nil { return err }
		}
		return nil
	}
	return scan(filter)
}

func inspectFilterImageDataURI(uri string) ([]byte, image.Config, error) {
	// Percent-encoded binary data can expand to three bytes per source byte.
	// Bound the complete URI before allocating the decoded payload.
	if len(uri) > maxFilterImageDataBytes*3+128 {
		return nil, image.Config{}, fmt.Errorf("SVG feImage data URI exceeds encoded size limit")
	}
	comma := strings.IndexByte(uri, ',')
	if comma < 0 {
		return nil, image.Config{}, fmt.Errorf("invalid SVG feImage data URI")
	}
	header := strings.ToLower(uri[:comma])
	if !strings.HasPrefix(header, "data:") {
		return nil, image.Config{}, fmt.Errorf("invalid SVG feImage data URI")
	}
	base64Encoded := strings.HasSuffix(header, ";base64")
	mediaTypeHeader := strings.TrimPrefix(strings.TrimSuffix(header, ";base64"), "data:")
	mediaType, _, mediaTypeErr := mime.ParseMediaType(mediaTypeHeader)
	if mediaTypeErr != nil {
		return nil, image.Config{}, fmt.Errorf("invalid SVG feImage data MIME type: %w", mediaTypeErr)
	}
	if mediaType != "image/png" && mediaType != "image/jpeg" && mediaType != "image/gif" {
		return nil, image.Config{}, fmt.Errorf("unsupported SVG feImage data MIME type %q", mediaType)
	}
	payload := uri[comma+1:]
	var data []byte
	var err error
	if base64Encoded {
		if len(payload) > base64.StdEncoding.EncodedLen(maxFilterImageDataBytes)+4 {
			return nil, image.Config{}, fmt.Errorf("SVG feImage data URI exceeds encoded size limit")
		}
		data, err = base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return nil, image.Config{}, fmt.Errorf("invalid SVG feImage base64 data: %w", err)
		}
	} else {
		if len(payload) > maxFilterImageDataBytes*3 {
			return nil, image.Config{}, fmt.Errorf("SVG feImage data URI exceeds encoded size limit")
		}
		decoded, decodeErr := url.PathUnescape(payload)
		if decodeErr != nil {
			return nil, image.Config{}, fmt.Errorf("invalid SVG feImage percent-encoded data: %w", decodeErr)
		}
		data = []byte(decoded)
	}
	if len(data) > maxFilterImageDataBytes {
		return nil, image.Config{}, fmt.Errorf("SVG feImage image data exceeds size limit")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, image.Config{}, fmt.Errorf("decode SVG feImage image header: %w", err)
	}
	if format != "png" && format != "jpeg" && format != "gif" {
		return nil, image.Config{}, fmt.Errorf("unsupported SVG feImage image format %q", format)
	}
	if (mediaType == "image/png" && format != "png") || (mediaType == "image/jpeg" && format != "jpeg") || (mediaType == "image/gif" && format != "gif") {
		return nil, image.Config{}, fmt.Errorf("SVG feImage MIME type %q does not match decoded format %q", mediaType, format)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width) > maxFilterImagePixels/int64(cfg.Height) {
		return nil, image.Config{}, fmt.Errorf("SVG feImage image dimensions exceed pixel limit")
	}
	return data, cfg, nil
}

func validateFilterImageDataURI(uri string) error {
	if comma := strings.IndexByte(uri, ','); comma >= 0 {
		header := strings.ToLower(uri[:comma])
		mediaTypeHeader := strings.TrimPrefix(strings.TrimSuffix(header, ";base64"), "data:")
		if mediaType, _, err := mime.ParseMediaType(mediaTypeHeader); err == nil && mediaType == "image/svg+xml" {
			img, release, decodeErr := decodeEmbeddedSVGImage(uri, &temporarySurfaceBudget{}, 1, 1)
			if release != nil { release() }
			if decodeErr != nil { return fmt.Errorf("decode SVG feImage document: %w", decodeErr) }
			if img == nil { return fmt.Errorf("decode SVG feImage document returned no image") }
			return nil
		}
	}
	_, _, err := inspectFilterImageDataURI(uri)
	return err
}

func decodeFilterImageDataURI(uri string, budget *temporarySurfaceBudget) (image.Image, func(), error) {
	return decodeFilterImageDataURIForRegion(uri, budget, 1, 1)
}

// decodeFilterImageDataURIForRegion uses the primitive subregion as the
// fallback viewport for SVG documents that do not declare intrinsic sizing.
func decodeFilterImageDataURIForRegion(uri string, budget *temporarySurfaceBudget, regionWidth, regionHeight int) (image.Image, func(), error) {
	if budget == nil {
		return nil, nil, fmt.Errorf("nil temporary surface budget for SVG feImage")
	}
	if regionWidth <= 0 { regionWidth = 1 }
	if regionHeight <= 0 { regionHeight = 1 }
	if comma := strings.IndexByte(uri, ','); comma >= 0 {
		header := strings.ToLower(uri[:comma])
		mediaTypeHeader := strings.TrimPrefix(strings.TrimSuffix(header, ";base64"), "data:")
		if mediaType, _, err := mime.ParseMediaType(mediaTypeHeader); err == nil && mediaType == "image/svg+xml" {
			img, release, decodeErr := decodeEmbeddedSVGImage(uri, budget, float64(regionWidth), float64(regionHeight))
			if decodeErr != nil { return nil, nil, fmt.Errorf("decode SVG feImage document: %w", decodeErr) }
			return img, release, nil
		}
	}
	data, cfg, err := inspectFilterImageDataURI(uri)
	if err != nil {
		return nil, nil, err
	}
	release, err := budget.reservePixels(int64(cfg.Width) * int64(cfg.Height))
	if err != nil {
		return nil, nil, fmt.Errorf("SVG feImage exceeds temporary pixel budget: %w", err)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		release()
		return nil, nil, fmt.Errorf("decode SVG feImage image: %w", err)
	}
	return img, release, nil
}
// renderFeImageFragment scopes a same-document feImage reference-stack entry
// to the nested render. The allocated surface is retained only on success;
// errors and panics both unwind the reference key and release the surface.
func enterSVGReferenceStack(stack map[string]bool, key string) func() {
	stack[key] = true
	return func() { delete(stack, key) }
}

func renderWithSVGReferenceStack(stack map[string]bool, key string, render func() error) error {
	leave := enterSVGReferenceStack(stack, key)
	defer leave()
	return render()
}

func renderFeImageFragment(out *image.RGBA, region image.Rectangle, useStack map[string]bool, stackKey string, release func(), render func() error) error {
	keepSurface := false
	defer func() {
		if !keepSurface && release != nil {
			release()
		}
	}()
	if err := renderWithSVGReferenceStack(useStack, stackKey, render); err != nil {
		return err
	}
	clipFilterSurface(out, region)
	keepSurface = true
	return nil
}

// filterTileInputRegion resolves the source tile bounds for feTile. Built-in
// filter inputs are scoped to the filter region; named results retain the
// subregion declared by the primitive that produced them.
func filterTileInputRegion(inputName string, currentRegion, filterRegion image.Rectangle, resultRegions map[string]image.Rectangle) image.Rectangle {
	inputName = strings.TrimSpace(inputName)
	if inputName == "" {
		return currentRegion
	}
	switch inputName {
	case "SourceGraphic", "SourceAlpha", "BackgroundImage", "BackgroundAlpha", "FillPaint", "StrokePaint":
		return filterRegion
	default:
		if namedRegion, ok := resultRegions[inputName]; ok {
			return namedRegion
		}
		return currentRegion
	}
}

func tileFilterSurface(dst, src *image.RGBA, sourceRegion image.Rectangle) {
 sourceRegion = sourceRegion.Intersect(src.Bounds())
 if sourceRegion.Empty() {
  for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
   offset := dst.PixOffset(dst.Bounds().Min.X, y)
   clear(dst.Pix[offset:offset+dst.Bounds().Dx()*4])
  }
  return
 }
 tileWidth, tileHeight := sourceRegion.Dx(), sourceRegion.Dy()
 destBounds := dst.Bounds()
 for y := destBounds.Min.Y; y < destBounds.Max.Y; y++ {
  sourceY := sourceRegion.Min.Y + ((y-sourceRegion.Min.Y)%tileHeight+tileHeight)%tileHeight
  x := destBounds.Min.X
  for x < destBounds.Max.X {
   phase := ((x-sourceRegion.Min.X)%tileWidth + tileWidth) % tileWidth
   count := min(tileWidth-phase, destBounds.Max.X-x)
   sourceOffset := src.PixOffset(sourceRegion.Min.X+phase, sourceY)
   destOffset := dst.PixOffset(x, y)
   copy(dst.Pix[destOffset:destOffset+count*4], src.Pix[sourceOffset:sourceOffset+count*4])
   x += count
  }
 }
}

func parseDisplacementMap(node *svgNode,bounds image.Rectangle)(float64,int,int,error){
	scale,err:=parseFilterNumber(node.attrs["scale"],0);if err!=nil{return 0,0,0,err}
	if math.Abs(scale)>float64(max(bounds.Dx(),bounds.Dy()))*4{return 0,0,0,fmt.Errorf("SVG feDisplacementMap scale exceeds viewport limit")}
	channel:=func(key string)(int,error){raw:=strings.TrimSpace(node.attrs[key]);if raw==""{raw="A"};switch raw{case "R":return 0,nil;case "G":return 1,nil;case "B":return 2,nil;case "A":return 3,nil;default:return 0,fmt.Errorf("invalid SVG feDisplacementMap %s %q",key,raw)}}
	x,err:=channel("xChannelSelector");if err!=nil{return 0,0,0,err};y,err:=channel("yChannelSelector");if err!=nil{return 0,0,0,err}
	return scale,x,y,nil
}
func displacementMapRGBA(dst, source, mapImage *image.RGBA, scale float64, xChannel, yChannel int) {
	bounds := dst.Bounds()
	mapBounds := mapImage.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			di := dst.PixOffset(x, y)
			// Filter inputs are transparent outside their image bounds. Their
			// unpremultiplied color channels are therefore zero, not a reason to
			// skip displacement or clear the destination unconditionally.
			var mapR, mapG, mapB, mapA float64
			if image.Pt(x, y).In(mapBounds) {
				mi := mapImage.PixOffset(x, y)
				mapR = float64(mapImage.Pix[mi])
				mapG = float64(mapImage.Pix[mi+1])
				mapB = float64(mapImage.Pix[mi+2])
				mapA = float64(mapImage.Pix[mi+3])
			}
			// image.RGBA stores premultiplied 8-bit channels, while SVG
			// channel selectors operate on unpremultiplied color values.
			// Keep the recovered channels in float64 so low-alpha values
			// such as 1/2 (127.5) are not rounded before displacement math.
			// Alpha itself remains the stored A value for the A selector.
			if mapA != 0 {
				mapR = mapR * 255 / mapA
				mapG = mapG * 255 / mapA
				mapB = mapB * 255 / mapA
			}
			channels := [4]float64{mapR, mapG, mapB, mapA}
			dx := scale * (channels[xChannel]/255 - 0.5)
			dy := scale * (channels[yChannel]/255 - 0.5)
			sampleFilterBilinear(dst, x, y, source, float64(x)+dx, float64(y)+dy)
		}
	}
}

func sampleFilterBilinear(dst *image.RGBA, destX, destY int, src *image.RGBA, x, y float64) {
	bounds := src.Bounds()
	di := dst.PixOffset(destX, destY)
	clear(dst.Pix[di : di+4])

	// Reject non-finite and far-outside coordinates before converting to int.
	// Keep a one-pixel fringe because bilinear interpolation can still sample
	// the edge pixel when the sample point lies just outside the image.
	maxInt := int(^uint(0) >> 1)	minInt := -maxInt - 1
	if math.IsNaN(x) || math.IsNaN(y) || math.IsInf(x, 0) || math.IsInf(y, 0) ||
		x < float64(bounds.Min.X)-1 || x >= float64(bounds.Max.X) ||
		y < float64(bounds.Min.Y)-1 || y >= float64(bounds.Max.Y) ||
		x < float64(minInt)+2048 || x > float64(maxInt)-2048 ||
		y < float64(minInt)+2048 || y > float64(maxInt)-2048 {
		return
	}

	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)
	for channel := 0; channel < 4; channel++ {
		sum := 0.0
		for oy := 0; oy <= 1; oy++ {
			for ox := 0; ox <= 1; ox++ {
				sx, sy := x0+ox, y0+oy
				if !image.Pt(sx, sy).In(bounds) {
					continue
				}
				weight := 1.0
				if ox == 0 {
					weight *= 1 - fx				} else {
					weight *= fx
				}
				if oy == 0 {
					weight *= 1 - fy
				} else {
					weight *= fy
				}
				sum += float64(src.Pix[src.PixOffset(sx, sy)+channel]) * weight
			}
		}
		dst.Pix[di+channel] = filterByte(sum)
	}
}

func parseTurbulenceBaseFrequency(raw string) (float64, float64, error) {
	invalid := func() (float64, float64, error) {
		return 0, 0, fmt.Errorf("invalid SVG feTurbulence baseFrequency")
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, 0, nil
	}
	first, offset, err := parseSVGNumberAt(raw, 0)
	if err != nil {
		return invalid()
	}
	separatorStart := offset
	for offset < len(raw) && isSVGWhitespace(raw[offset]) {
		offset++
	}
	if offset == len(raw) {
		return first, first, nil
	}
	if raw[offset] == ',' {
		offset++
		for offset < len(raw) && isSVGWhitespace(raw[offset]) {
			offset++
		}
		if offset == len(raw) || raw[offset] == ',' {
			return invalid()
		}
	} else if offset == separatorStart && raw[offset] != '+' && raw[offset] != '-' {
		return invalid()
	}
	second, end, err := parseSVGNumberAt(raw, offset)
	if err != nil {
		return invalid()
	}
	for end < len(raw) && isSVGWhitespace(raw[end]) {
		end++
	}
	if end != len(raw) {
		return invalid()
	}
	return first, second, nil
}

func parseTurbulence(node *svgNode, bounds image.Rectangle) (turbulenceConfig, error) {
	fx, fy, err := parseTurbulenceBaseFrequency(node.attrs["baseFrequency"])
	if err != nil {
		return turbulenceConfig{}, err
	}
	if math.IsNaN(fx) || math.IsInf(fx, 0) || math.IsNaN(fy) || math.IsInf(fy, 0) {
		return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence baseFrequency")
	}
	if fx < 0 || fy < 0 {
		return turbulenceConfig{}, fmt.Errorf("negative SVG feTurbulence baseFrequency")
	}
	octaves := 1
	if raw := strings.TrimSpace(node.attrs["numOctaves"]); raw != "" {
		octaves, err = strconv.Atoi(raw)
		if err != nil || octaves < 1 || octaves > 9 {
			return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence numOctaves")
		}
	}
	seed := float64(0)
	if raw := strings.TrimSpace(node.attrs["seed"]); raw != "" {
		seed, err = strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(seed) || math.IsInf(seed, 0) {
			return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence seed")
		}
	}
	typeName := strings.TrimSpace(node.attrs["type"])
	if typeName == "" {
		typeName = "turbulence"
	}
	if typeName != "turbulence" && typeName != "fractalNoise" {
		return turbulenceConfig{}, fmt.Errorf("unsupported SVG feTurbulence type %q", typeName)
	}
	stitch := strings.TrimSpace(node.attrs["stitchTiles"])
	if stitch != "" && stitch != "stitch" && stitch != "noStitch" {
		return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence stitchTiles")
	}
	if bounds.Empty() {
		return turbulenceConfig{}, fmt.Errorf("empty SVG feTurbulence bounds")
	}
	if !turbulenceFrequencyFitsCoordinates(fx, bounds, octaves) ||
		!turbulenceFrequencyFitsCoordinates(fy, bounds, octaves) {
		return turbulenceConfig{}, fmt.Errorf("SVG feTurbulence baseFrequency exceeds safe coordinate range")
	}
	return turbulenceConfig{
		frequencyX: fx,
		frequencyY: fy,
		octaves:    octaves,
		seed:       normalizeTurbulenceSeed(seed),
		fractal:    typeName == "fractalNoise",
	}, nil
}
// turbulenceFrequencyFitsCoordinates prevents float-to-int overflow in the
// lattice lookup while allowing every frequency representable for the active
// image bounds and octave count.
func turbulenceFrequencyFitsCoordinates(frequency float64, bounds image.Rectangle, octaves int) bool {
	if frequency == 0 {
		return true
	}
	maxCoordinate := math.Max(math.Max(math.Abs(float64(bounds.Min.X)), math.Abs(float64(bounds.Max.X-1))),
		math.Max(math.Abs(float64(bounds.Min.Y)), math.Abs(float64(bounds.Max.Y-1))))
	if maxCoordinate < 1 {
		maxCoordinate = 1
	}
	maxInt := float64(int(^uint(0) >> 1))
	maxSafe := (maxInt/4 - turbulencePerlinN) / (maxCoordinate * math.Ldexp(1, octaves-1))
	return frequency <= maxSafe
}

// normalizeTurbulenceSeed applies truncation toward zero and the SVG
// pseudo-random seed normalization without first converting an unbounded
// finite SVG number to int64.
func normalizeTurbulenceSeed(seed float64) int64 {
	seed = math.Trunc(seed)
	if seed <= 0 {
		remainder := math.Mod(seed, float64(turbulenceRandomModulus-1))
		return int64(-remainder + 1)
	}
	if seed > float64(turbulenceRandomModulus-1) {
		return turbulenceRandomModulus - 1
	}
	return int64(seed)
}

const (
	turbulenceRandomModulus int64 = 2147483647
	turbulenceRandomQuotient int64 = 127773
	turbulenceRandomRemainder int64 = 2836
)

// setupTurbulenceSeed applies the SVG Filter Effects seed normalization.
// The seed has already been truncated toward zero by parseTurbulence.
func setupTurbulenceSeed(seed int64) int64 {
	if seed <= 0 {
		seed = -(seed % (turbulenceRandomModulus - 1)) + 1
	}
	if seed > turbulenceRandomModulus-1 {
		seed = turbulenceRandomModulus - 1
	}
	return seed
}

// nextTurbulenceRandom implements the Park-Miller generator using Schrage's
// method, avoiding intermediate integer overflow.
func nextTurbulenceRandom(seed int64) int64 {
	result := 16807*(seed%turbulenceRandomQuotient) - turbulenceRandomRemainder*(seed/turbulenceRandomQuotient)
	if result <= 0 {
		result += turbulenceRandomModulus
	}
	return result
}

const turbulencePerlinN = 0x1000

type turbulenceGradient struct {
	x float64
	y float64
}

type turbulenceNoiseTable struct {
	lattice   [514]int
	gradients [4][514]turbulenceGradient
}

// newTurbulenceNoiseTable follows the SVG Filter Effects initialization
// sequence: four channel gradient tables consume one continuous Park-Miller
// stream, followed by a single shuffled lattice selector.
func newTurbulenceNoiseTable(seed int64) turbulenceNoiseTable {
	var table turbulenceNoiseTable
	state := setupTurbulenceSeed(seed)
	for channel := 0; channel < 4; channel++ {
		for i := 0; i < 256; i++ {
			table.lattice[i] = i
			for {
				state = nextTurbulenceRandom(state)
				gx := float64(state%512-256) / 256
				state = nextTurbulenceRandom(state)
				gy := float64(state%512-256) / 256
				if gx == 0 && gy == 0 {
					continue
				}
				length := math.Hypot(gx, gy)
				if length > 1 {
					continue
				}
				table.gradients[channel][i] = turbulenceGradient{x: gx / length, y: gy / length}
				break
			}
		}
	}
	for i := 255; i > 0; i-- {
		state = nextTurbulenceRandom(state)
		j := int(state % 256)
		table.lattice[i], table.lattice[j] = table.lattice[j], table.lattice[i]
	}
	// The reference table has BSize+2 entries mirrored after the
	// first 256 entries. The two extra source slots are zero-initialized.
	for i := 0; i < 258; i++ {
		table.lattice[256+i] = table.lattice[i]
		for channel := 0; channel < 4; channel++ {
			table.gradients[channel][256+i] = table.gradients[channel][i]
		}
	}
	return table
}

type turbulenceStitchInfo struct {
	width  int
	height int
	wrapX  int
	wrapY  int
}

// turbulenceNoise follows the SVG Filter Effects noise2 lookup. Coordinates
// are offset by PerlinN before integer lattice selection; stitch information
// wraps lattice points at the tile boundary rather than applying modulo to
// pixel coordinates.
func turbulenceNoise(x, y float64, table *turbulenceNoiseTable, channel int, stitch *turbulenceStitchInfo) float64 {
	tx, ty := x+turbulencePerlinN, y+turbulencePerlinN
	bx0, by0 := int(tx), int(ty)
	bx1, by1 := bx0+1, by0+1
	rx0, ry0 := tx-float64(bx0), ty-float64(by0)
	rx1, ry1 := rx0-1, ry0-1

	if stitch != nil {
		if bx0 >= stitch.wrapX {
			bx0 -= stitch.width
		}
		if bx1 >= stitch.wrapX {
			bx1 -= stitch.width
		}
		if by0 >= stitch.wrapY {
			by0 -= stitch.height
		}
		if by1 >= stitch.wrapY {
			by1 -= stitch.height
		}
	}
	bx0 &= 255
	bx1 &= 255
	by0 &= 255
	by1 &= 255

	i := table.lattice[bx0]
	j := table.lattice[bx1]
	b00 := table.lattice[i+by0]
	b10 := table.lattice[j+by0]
	b01 := table.lattice[i+by1]
	b11 := table.lattice[j+by1]
	gradientDot := func(index int, dx, dy float64) float64 {
		g := table.gradients[channel][index]
		return dx*g.x + dy*g.y
	}
	fade := func(t float64) float64 { return t * t * (3 - 2*t) }
	lerp := func(t, a, b float64) float64 { return a + t*(b-a) }
	u := gradientDot(b00, rx0, ry0)
	v := gradientDot(b10, rx1, ry0)
	a := lerp(fade(rx0), u, v)
	u = gradientDot(b01, rx0, ry1)
	v = gradientDot(b11, rx1, ry1)
	b := lerp(fade(rx0), u, v)
	return lerp(fade(ry0), a, b)
}
func stitchedTurbulenceFrequency(frequency float64, extent int) float64 {
	if frequency <= 0 || extent <= 0 {
		return frequency
	}
	cycles := frequency * float64(extent)
	low, high := math.Floor(cycles), math.Ceil(cycles)
	// SVG chooses the candidate requiring the smaller relative frequency
	// change, not the candidate with the smaller absolute cycle difference.
	// A zero low candidate cannot be selected for a positive frequency.
	if low > 0 && frequency/(low/float64(extent)) < (high/float64(extent))/frequency {
		cycles = low
	} else {
		cycles = high
	}
	if cycles < 1 {
		cycles = 1
	}
	return cycles / float64(extent)
}
// turbulenceColorValue applies the SVG feTurbulence output mapping after
// octave accumulation. The octave sum is intentionally not normalized by the
// sum of amplitudes; SVG maps fractal noise from its signed sum and clamps only
// when converting the final channel to an 8-bit value.
func turbulenceColorValue(sum float64, fractal bool) float64 {
	if fractal {
		return sum*0.5 + 0.5
	}
	return sum
}

func renderTurbulence(dst *image.RGBA, cfg turbulenceConfig) {
	bounds := dst.Bounds()
	tile := cfg.tile.Intersect(bounds)
	if tile.Empty() {
		tile = bounds
	}

	table := newTurbulenceNoiseTable(cfg.seed)

	// Stitch mode first adjusts each base frequency to an integer number of
	// cycles across the primitive tile. Higher octaves then double that
	// adjusted frequency, preserving exact tile periodicity.
	frequencyX, frequencyY := cfg.frequencyX, cfg.frequencyY
	if cfg.stitch {
		frequencyX = stitchedTurbulenceFrequency(frequencyX, tile.Dx())
		frequencyY = stitchedTurbulenceFrequency(frequencyY, tile.Dy())
	}

	// Frequencies, lattice periods, and octave amplitudes are constant for
	// every pixel. Calculate them once instead of repeating math in the loop.
	type octaveConfig struct {
		frequencyX float64
		frequencyY float64
		stitch      turbulenceStitchInfo
		amplitude   float64
	}
	var octaveConfigs [9]octaveConfig
	amplitude := 1.0
	stitch := turbulenceStitchInfo{}
	if cfg.stitch {
		stitch.width = int(frequencyX*float64(tile.Dx()) + 0.5)
		stitch.height = int(frequencyY*float64(tile.Dy()) + 0.5)
		stitch.wrapX = int(float64(tile.Min.X)*frequencyX + turbulencePerlinN + float64(stitch.width))
		stitch.wrapY = int(float64(tile.Min.Y)*frequencyY + turbulencePerlinN + float64(stitch.height))
	}
	for octave := 0; octave < cfg.octaves; octave++ {
		var octaveStitch *turbulenceStitchInfo
		if cfg.stitch {
			octaveStitch = &stitch
		}
		octaveConfigs[octave] = octaveConfig{
			frequencyX: frequencyX,
			frequencyY: frequencyY,
			stitch:     stitch,
			amplitude:  amplitude,
		}
		amplitude *= 0.5
		frequencyX *= 2
		frequencyY *= 2
		if octaveStitch != nil {
			stitch.width *= 2
			stitch.height *= 2
			stitch.wrapX = 2*stitch.wrapX - turbulencePerlinN
			stitch.wrapY = 2*stitch.wrapY - turbulencePerlinN
		}
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixelOffset := dst.PixOffset(x, y)
			var channels [4]uint8
			for channel := 0; channel < 4; channel++ {
				sum := 0.0
				for octave := 0; octave < cfg.octaves; octave++ {
					o := octaveConfigs[octave]
					sampleX, sampleY := float64(x), float64(y)
					var octaveStitch *turbulenceStitchInfo
					if cfg.stitch {
						octaveStitch = &o.stitch
					}
					noise := turbulenceNoise(
						sampleX*o.frequencyX,
						sampleY*o.frequencyY,
						&table,
						channel,
						octaveStitch,
					)
					if !cfg.fractal {
						noise = math.Abs(noise)
					}
					sum += noise * o.amplitude
				}
				value := turbulenceColorValue(sum, cfg.fractal)
				channels[channel] = filterByte(value * 255)
			}

			// image.RGBA stores premultiplied color components. Turbulence's
			// independently generated alpha channel must therefore premultiply RGB.
			alpha := uint16(channels[3])
			dst.Pix[pixelOffset] = uint8(uint16(channels[0]) * alpha / 255)
			dst.Pix[pixelOffset+1] = uint8(uint16(channels[1]) * alpha / 255)
			dst.Pix[pixelOffset+2] = uint8(uint16(channels[2]) * alpha / 255)
			dst.Pix[pixelOffset+3] = channels[3]
		}
	}
}

func parseConvolveMatrixNumber(raw string, fallback float64) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, nil
	}
	value, end, err := parseSVGNumberAt(raw, 0)
	if err != nil || end != len(raw) {
		return 0, fmt.Errorf("invalid SVG feConvolveMatrix number %q", raw)
	}
	return value, nil
}

func parseConvolveMatrix(node *svgNode) ([]float64, int, int, float64, float64, int, int, string, bool, error) {
	parseOrder := func() (int, int, error) {
		raw := strings.TrimSpace(node.attrs["order"])
		if raw == "" {
			return 3, 3, nil
		}
		invalid := func() (int, int, error) {
			return 0, 0, fmt.Errorf("invalid SVG feConvolveMatrix order")
		}
		// number-optional-number permits a sign to delimit the second number
		// without intervening whitespace (for example, "3+2").
		parseInteger := func(offset int) (int, int, error) {
			start := offset
			if offset < len(raw) && (raw[offset] == '+' || raw[offset] == '-') {
				offset++
			}
			digits := offset
			for offset < len(raw) && raw[offset] >= '0' && raw[offset] <= '9' {
				offset++
			}
			if offset == digits {
				return 0, start, fmt.Errorf("invalid integer")
			}
			value, err := strconv.Atoi(raw[start:offset])
			if err != nil {
				return 0, start, err
			}
			return value, offset, nil
		}
		x, offset, err := parseInteger(0)
		if err != nil || x < 1 || x > 9 {
			return invalid()
		}
		if offset == len(raw) {
			return x, x, nil
		}
		separatorStart := offset
		for offset < len(raw) && isSVGWhitespace(raw[offset]) {
			offset++
		}
		if offset < len(raw) && raw[offset] == ',' {
			offset++
			for offset < len(raw) && isSVGWhitespace(raw[offset]) {
				offset++
			}
		} else if offset == separatorStart && raw[offset] != '+' && raw[offset] != '-' {
			return invalid()
		}
		y, end, err := parseInteger(offset)
		if err != nil || y < 1 || y > 9 {
			return invalid()
		}
		for end < len(raw) && isSVGWhitespace(raw[end]) {
			end++
		}
		if end != len(raw) {
			return invalid()
		}
		return x, y, nil
	}
	columns,rows,err:=parseOrder();if err!=nil{return nil,0,0,0,0,0,0,"",false,err}
	if columns*rows>81{return nil,0,0,0,0,0,0,"",false,fmt.Errorf("SVG feConvolveMatrix kernel exceeds limit")}
	raw := strings.TrimSpace(node.attrs["kernelMatrix"])
	if raw == "" {
		return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix requires kernelMatrix")
	}
	// SVG number lists may omit comma-wsp when the next number starts with
	// a sign. Parse each number lexically instead of using Fields, so values
	// such as "1-1" and "1e-2+3" are split without confusing exponent signs.
	kernel := make([]float64, 0, columns*rows)	for offset := 0; offset < len(raw); {
		for offset < len(raw) && isSVGWhitespace(raw[offset]) {
			offset++
		}
		if offset == len(raw) || raw[offset] == ',' {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix list")
		}
		value, end, parseErr := parseSVGNumberAt(raw, offset)
		if parseErr != nil {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix number")
		}
		if math.Abs(value) > 16 {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix kernel value exceeds limit")
		}
		kernel = append(kernel, value)
		offset = end
		whitespaceStart := offset
		for offset < len(raw) && isSVGWhitespace(raw[offset]) {
			offset++
		}
		hasWhitespace := offset > whitespaceStart		if offset < len(raw) && raw[offset] == ',' {
			offset++
			for offset < len(raw) && isSVGWhitespace(raw[offset]) {
				offset++
			}
			if offset == len(raw) || raw[offset] == ',' {
				return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix list")
			}
		} else if offset < len(raw) && !hasWhitespace && raw[offset] != '+' && raw[offset] != '-' {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix separator")
		}
		if len(kernel) > columns*rows {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix kernelMatrix has too many values")
		}
	}
	if len(kernel) != columns*rows {
		return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix kernelMatrix requires %d values", columns*rows)
	}
	sum := 0.0
	for _, value := range kernel {
		sum += value
	}
	divisor,err:=parseConvolveMatrixNumber(node.attrs["divisor"],sum);if err!=nil{return nil,0,0,0,0,0,0,"",false,err};if divisor==0{divisor=1}
	bias,err:=parseConvolveMatrixNumber(node.attrs["bias"],0);if err!=nil{return nil,0,0,0,0,0,0,"",false,err}
	parseTarget:=func(key string,fallback,limit int)(int,error){raw:=strings.TrimSpace(node.attrs[key]);if raw==""{return fallback,nil};v,e:=strconv.Atoi(raw);if e!=nil||v<0||v>=limit{return 0,fmt.Errorf("invalid SVG feConvolveMatrix %s",key)};return v,nil}
	targetX,err:=parseTarget("targetX",columns/2,columns);if err!=nil{return nil,0,0,0,0,0,0,"",false,err}
	targetY,err:=parseTarget("targetY",rows/2,rows);if err!=nil{return nil,0,0,0,0,0,0,"",false,err}
	edge:=strings.TrimSpace(node.attrs["edgeMode"]);if edge==""{edge="duplicate"};if edge!="duplicate"&&edge!="wrap"&&edge!="none"{return nil,0,0,0,0,0,0,"",false,fmt.Errorf("unsupported SVG feConvolveMatrix edgeMode %q",edge)}
	preserve:=strings.TrimSpace(node.attrs["preserveAlpha"]);if preserve!=""&&preserve!="true"&&preserve!="false"{return nil,0,0,0,0,0,0,"",false,fmt.Errorf("invalid SVG feConvolveMatrix preserveAlpha")}
	return kernel,columns,rows,divisor,bias,targetX,targetY,edge,preserve=="true",nil
}


func parseConvolveKernelUnitLength(node *svgNode) (float64, float64, bool, error) {
	raw := strings.TrimSpace(node.attrs["kernelUnitLength"])
	if raw == "" {
		return 1, 1, false, nil
	}
	x, y, err := parseFilterDeviation(raw)
	if err != nil || x <= 0 || y <= 0 {
		return 0, 0, true, fmt.Errorf("invalid SVG feConvolveMatrix kernelUnitLength")
	}
	return x, y, true, nil
}

// convolveSampleRGBA samples one kernel location with the primitive's edge mode.
// Fractional kernelUnitLength offsets are interpolated in premultiplied RGBA.
func convolveSampleRGBA(src *image.RGBA, x, y float64, edgeMode string) [4]float64 {
	var result [4]float64
	bounds := src.Bounds()
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	if bounds.Empty() || !finiteMatrixValue(x) || !finiteMatrixValue(y) ||
		x < float64(minInt)+2048 || x > float64(maxInt)-2048 ||
		y < float64(minInt)+2048 || y > float64(maxInt)-2048 {
		return result
	}
	if edgeMode == "none" && (x < float64(bounds.Min.X)-1 || x >= float64(bounds.Max.X) ||
		y < float64(bounds.Min.Y)-1 || y >= float64(bounds.Max.Y)) {
		return result
	}
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)
	for oy := 0; oy <= 1; oy++ {
		for ox := 0; ox <= 1; ox++ {
			sx, sy := x0+ox, y0+oy
			switch edgeMode {
			case "wrap":
				sx = bounds.Min.X + ((sx-bounds.Min.X)%bounds.Dx()+bounds.Dx())%bounds.Dx()
				sy = bounds.Min.Y + ((sy-bounds.Min.Y)%bounds.Dy()+bounds.Dy())%bounds.Dy()
			case "duplicate":
				sx = max(bounds.Min.X, min(bounds.Max.X-1, sx))
				sy = max(bounds.Min.Y, min(bounds.Max.Y-1, sy))
			default:
				if !image.Pt(sx, sy).In(bounds) {
					continue
				}
			}
			weight := (1-fx)*(1-fy)
			if ox == 1 { weight = fx*(1-fy) }
			if oy == 1 {
				if ox == 0 { weight = (1-fx)*fy } else { weight = fx*fy }
			}
			offset := src.PixOffset(sx, sy)
			for channel := 0; channel < 4; channel++ {
				result[channel] += float64(src.Pix[offset+channel]) * weight
			}
		}
	}
	return result
}

func convolveMatrixRGBAWithUnitLength(dst, src *image.RGBA, kernel []float64, columns, rows int,
	divisor, bias float64, targetX, targetY int, edgeMode string, preserveAlpha bool,
	stepX, stepY matrix) {
	bounds := src.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var sums [4]float64
			for ky := 0; ky < rows; ky++ {
				for kx := 0; kx < columns; kx++ {
					dx := float64(kx-targetX)*stepX.a + float64(ky-targetY)*stepY.a
					dy := float64(kx-targetX)*stepX.b + float64(ky-targetY)*stepY.b
					sample := convolveSampleRGBA(src, float64(x)+dx, float64(y)+dy, edgeMode)
					weight := kernel[ky*columns+kx]
					for channel := 0; channel < 4; channel++ {
						sums[channel] += sample[channel] * weight
					}
				}
			}
			di := dst.PixOffset(x, y)
			for channel := 0; channel < 4; channel++ {
				if preserveAlpha && channel == 3 {
					dst.Pix[di+channel] = src.Pix[src.PixOffset(x, y)+3]
					continue
				}
				dst.Pix[di+channel] = filterByte(sums[channel]/divisor + bias*255)
			}
			if dst.Pix[di] > dst.Pix[di+3] { dst.Pix[di] = dst.Pix[di+3] }
			if dst.Pix[di+1] > dst.Pix[di+3] { dst.Pix[di+1] = dst.Pix[di+3] }
			if dst.Pix[di+2] > dst.Pix[di+3] { dst.Pix[di+2] = dst.Pix[di+3] }
		}
	}
}

func convolvePrimitiveUnitMatrix(target, filter *svgNode, m matrix, ids map[string]*svgNode) (matrix, error) {
	bounds, err := nodeGeometryBounds(target, ids, make(map[string]bool))
	if err != nil { return matrix{}, err }
	if !bounds.valid || bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY {
		return matrix{}, fmt.Errorf("SVG feConvolveMatrix target has empty bounds")
	}
	// applySVGFilter receives the target's current transformation matrix from
	// renderNodeContent, after the target transform has already been composed.
	// Applying nodeTransform(target) here would therefore double-transform
	// kernelUnitLength offsets.
	base := m
	units := strings.TrimSpace(filter.attrs["primitiveUnits"])
	if units == "" { units = "userSpaceOnUse" }
	if units == "objectBoundingBox" {
		base, err = multiplyFiniteMatrices(base, matrix{
			a: bounds.maxX-bounds.minX, d: bounds.maxY-bounds.minY,
			e: bounds.minX, f: bounds.minY,
		})
		if err != nil { return matrix{}, err }
	} else if units != "userSpaceOnUse" {
		return matrix{}, fmt.Errorf("unsupported primitiveUnits %q", units)
	}
	return base, nil
}

func convolveMatrixRGBA(dst,src *image.RGBA,kernel []float64,columns,rows int,divisor,bias float64,targetX,targetY int,edgeMode string,preserveAlpha bool) {
	bounds:=src.Bounds()
	for y:=bounds.Min.Y;y<bounds.Max.Y;y++ { for x:=bounds.Min.X;x<bounds.Max.X;x++ {
		di:=dst.PixOffset(x,y);var sums [4]float64
		for ky:=0;ky<rows;ky++ { for kx:=0;kx<columns;kx++ {
			sx,sy:=x+kx-targetX,y+ky-targetY
			if edgeMode=="wrap" { sx=bounds.Min.X+((sx-bounds.Min.X)%bounds.Dx()+bounds.Dx())%bounds.Dx();sy=bounds.Min.Y+((sy-bounds.Min.Y)%bounds.Dy()+bounds.Dy())%bounds.Dy() } else if edgeMode=="duplicate" { sx=max(bounds.Min.X,min(bounds.Max.X-1,sx));sy=max(bounds.Min.Y,min(bounds.Max.Y-1,sy)) } else if !image.Pt(sx,sy).In(bounds) { continue }
			si:=src.PixOffset(sx,sy);weight:=kernel[ky*columns+kx]
			for ch:=0;ch<4;ch++ { sums[ch]+=float64(src.Pix[si+ch])*weight }
		} }
		for ch:=0;ch<4;ch++ { if preserveAlpha&&ch==3 { dst.Pix[di+ch]=src.Pix[src.PixOffset(x,y)+3];continue };dst.Pix[di+ch]=filterByte(sums[ch]/divisor+bias*255) }
		// image.RGBA stores premultiplied colors. Convolution kernels and bias
		// can otherwise produce color components greater than the resulting
		// alpha, which would violate that representation's invariant.
		if dst.Pix[di] > dst.Pix[di+3] { dst.Pix[di] = dst.Pix[di+3] }
		if dst.Pix[di+1] > dst.Pix[di+3] { dst.Pix[di+1] = dst.Pix[di+3] }
		if dst.Pix[di+2] > dst.Pix[di+3] { dst.Pix[di+2] = dst.Pix[di+3] }
	} }
}

// morphologyLine applies a sliding minimum or maximum with a monotonic
// deque. Its work is linear in the line length, independent of the radius.
func morphologyLine(dst, src []uint8, radius int, dilate bool) {
	morphologyLineWithDeque(dst, src, radius, dilate, make([]int, len(src)))
}

func morphologyLineWithDeque(dst, src []uint8, radius int, dilate bool, deque []int) {
	if len(dst) == 0 {
		return
	}
	// A radius at least as large as the scanline covers every source pixel
	// for every destination position. Handle it before computing i+radius,
	// which could overflow for an extreme SVG morphology radius.
	if radius >= len(src) {
		if !dilate {
			clear(dst)
			return
		}
		maxValue := uint8(0)
		for _, value := range src {
			if value > maxValue {
				maxValue = value
			}
		}
		for i := range dst {
			dst[i] = maxValue
		}
		return
	}
	// Keep the monotonic deque in a fixed backing array. Advancing a head
	// index avoids reslicing away capacity at the front, which could force
	// repeated allocations while sliding across long monotonic scanlines.
	head, tail, next := 0, 0, 0
	for i := range dst {
		left, right := i-radius, i+radius
		if right >= len(src) {
			right = len(src) - 1
		}
		for next <= right {
			value := src[next]
			for tail > head {
				last := src[deque[tail-1]]
				if (dilate && last > value) || (!dilate && last < value) {
					break
				}
				tail--
			}
			deque[tail] = next
			tail++
			next++
		}
		for head < tail && deque[head] < left {
			head++
		}
		if !dilate && (left < 0 || right < i+radius) {
			dst[i] = 0
		} else if head == tail {
			dst[i] = 0
		} else {
			dst[i] = src[deque[head]]		}
	}
}

func morphologyRGBAOneAxis(dst, src *image.RGBA, radius int, horizontal, dilate bool) {
	bounds := src.Bounds()
	length := bounds.Dy()
	if horizontal {
		length = bounds.Dx()
	}
	lineIn, lineOut := make([]uint8, length), make([]uint8, length)
	deque := make([]int, length)
	if horizontal {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for ch := 0; ch < 4; ch++ {
				sourceRow := src.PixOffset(bounds.Min.X, y)
				destinationRow := dst.PixOffset(bounds.Min.X, y)
				for x := 0; x < length; x++ {
					lineIn[x] = src.Pix[sourceRow+x*4+ch]
				}				morphologyLineWithDeque(lineOut, lineIn, radius, dilate, deque)
				for x := 0; x < length; x++ {
					dst.Pix[destinationRow+x*4+ch] = lineOut[x]
				}
			}
		}
		return
	}
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for ch := 0; ch < 4; ch++ {
			for y := 0; y < length; y++ {
				lineIn[y] = src.Pix[src.PixOffset(x, bounds.Min.Y+y)+ch]
			}
			morphologyLineWithDeque(lineOut, lineIn, radius, dilate, deque)
			for y := 0; y < length; y++ {
				dst.Pix[dst.PixOffset(x, bounds.Min.Y+y)+ch] = lineOut[y]
			}
		}
	}
}

func morphologyRGBA(dst, tmp, src *image.RGBA, radiusX, radiusY int, dilate bool) {
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	lineIn, lineOut := make([]uint8, max(width, height)), make([]uint8, max(width, height))
	deque := make([]int, max(width, height))
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for ch := 0; ch < 4; ch++ {
			for x := 0; x < width; x++ { lineIn[x] = src.Pix[src.PixOffset(bounds.Min.X+x, y)+ch] }
			morphologyLineWithDeque(lineOut[:width], lineIn[:width], radiusX, dilate, deque)
			for x := 0; x < width; x++ { tmp.Pix[tmp.PixOffset(bounds.Min.X+x, y)+ch] = lineOut[x] }
		}
	}
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for ch := 0; ch < 4; ch++ {
			for y := 0; y < height; y++ { lineIn[y] = tmp.Pix[tmp.PixOffset(x, bounds.Min.Y+y)+ch] }
			morphologyLineWithDeque(lineOut[:height], lineIn[:height], radiusY, dilate, deque)
			for y := 0; y < height; y++ { dst.Pix[dst.PixOffset(x, bounds.Min.Y+y)+ch] = lineOut[y] }
		}
	}
}

type componentTransferFunction struct {
	kind string
	values []float64
	slope, intercept, amplitude, exponent, offset float64
}

func parseComponentTransfer(primitive *svgNode) ([4]componentTransferFunction, error) {
	var functions [4]componentTransferFunction
	indexes := map[string]int{"feFuncR":0, "feFuncG":1, "feFuncB":2, "feFuncA":3}
	for _, child := range primitive.children {
		if isSVGFilterInertChildElement(child.name) {
			continue
		}
		index, ok := indexes[child.name]
		if !ok { return functions, fmt.Errorf("%w: component transfer child %s", ErrUnsupportedElement, child.name) }
		// Filter Effects specifies that the last transfer function of a
		// given channel wins when the same feFunc* element occurs more than
		// once. Parse every occurrence in document order and overwrite the
		// prior channel function.
		fn, err := parseComponentTransferFunction(child)
		if err != nil { return functions, fmt.Errorf("%s: %w", child.name, err) }
		functions[index] = fn
	}
	return functions, nil
}

func parseComponentTransferFunction(node *svgNode) (componentTransferFunction, error) {
	for _, child := range node.children {
		if !isSVGFilterAnimationChildElement(child.name) {
			return componentTransferFunction{}, fmt.Errorf("%w: SVG %s child %s", ErrUnsupportedElement, node.name, child.name)
		}
	}
	fn := componentTransferFunction{kind: strings.TrimSpace(node.attrs["type"]), slope:1, amplitude:1, exponent:1}
	if fn.kind == "" { fn.kind = "identity" }
	switch fn.kind {
	case "identity":
	case "table", "discrete":
		values, err := parseComponentTransferTableValues(node.attrs["tableValues"])
		if err != nil {
			return fn, fmt.Errorf("%s tableValues: %w", fn.kind, err)
		}
		fn.values = values
	case "linear":
		var err error
		fn.slope, err = parseFilterNumber(node.attrs["slope"], 1); if err != nil { return fn, err }
		fn.intercept, err = parseFilterNumber(node.attrs["intercept"], 0); if err != nil { return fn, err }
	case "gamma":
		var err error
		fn.amplitude, err = parseFilterNumber(node.attrs["amplitude"], 1); if err != nil { return fn, err }
		fn.exponent, err = parseFilterNumber(node.attrs["exponent"], 1); if err != nil { return fn, err }
		fn.offset, err = parseFilterNumber(node.attrs["offset"], 0); if err != nil { return fn, err }
		if fn.exponent < 0 { return fn, fmt.Errorf("gamma exponent must not be negative") }
	default:
		return fn, fmt.Errorf("unsupported component transfer type %q", fn.kind)
	}
	for _, v := range []float64{fn.slope, fn.intercept, fn.amplitude, fn.exponent, fn.offset} {
		if math.Abs(v) > 16 { return fn, fmt.Errorf("component transfer parameter exceeds limit") }
	}
	return fn, nil
}

// parseComponentTransferTableValues parses the SVG number-list grammar used
// by tableValues. In addition to comma-wsp, SVG permits adjacent numbers when
// the following number begins with an explicit sign (for example, "0.2-0.4").
func parseComponentTransferTableValues(raw string) ([]float64, error) {
	values, err := parseSVGFilterNumberList(raw, 256)
	if err != nil {
		return nil, err
	}
	// Filter Effects defines an empty tableValues list as an identity
	// transfer function. Preserve the empty slice so apply() can distinguish
	// this case from a one-entry lookup table.
	return values, nil
}

// parseSVGFilterNumberList parses an SVG comma-wsp number list, including
// adjacent signed numbers. maxCount bounds allocations and parser work.
func parseSVGFilterNumberList(raw string, maxCount int) ([]float64, error) {
	values := make([]float64, 0, 8)
	offset := skipSVGWhitespace(raw, 0)
	if offset == len(raw) {
		return values, nil
	}
	for {
		value, next, err := parseSVGNumberAt(raw, offset)
		if err != nil {
			return nil, fmt.Errorf("invalid SVG number at byte %d", offset)
		}
		if math.Abs(value) > 16 {
			return nil, fmt.Errorf("SVG filter number exceeds limit")
		}
		values = append(values, value)
		if len(values) > maxCount {
			return nil, fmt.Errorf("SVG filter number count exceeds limit")
		}

		offset = next
		whitespaceStart := offset
		offset = skipSVGWhitespace(raw, offset)
		hasWhitespace := offset > whitespaceStart
		if offset == len(raw) {
			return values, nil
		}
		if raw[offset] == ',' {
			offset++
			offset = skipSVGWhitespace(raw, offset)
			if offset == len(raw) || raw[offset] == ',' {
				return nil, fmt.Errorf("invalid comma separator")
			}
			continue
		}
		if !hasWhitespace && raw[offset] != '+' && raw[offset] != '-' {
			return nil, fmt.Errorf("invalid number separator at byte %d", offset)
		}
	}
}

func (fn componentTransferFunction) apply(v float64) float64 {
	switch fn.kind {
	case "table":
		if len(fn.values) == 0 { return v }
		if len(fn.values) == 1 { return fn.values[0] }
		position := v * float64(len(fn.values)-1)
		index := int(math.Floor(position))
		if index >= len(fn.values)-1 { return fn.values[len(fn.values)-1] }
		fraction := position - float64(index)
		return fn.values[index]*(1-fraction) + fn.values[index+1]*fraction
	case "discrete":
		if len(fn.values) == 0 { return v }
		index := int(math.Floor(v * float64(len(fn.values))))
		if index >= len(fn.values) { index = len(fn.values)-1 }
		return fn.values[index]
	case "linear":
		return fn.slope*v + fn.intercept
	case "gamma":
		return fn.amplitude*math.Pow(v, fn.exponent) + fn.offset
	default:
		return v
	}
}

func applyComponentTransfer(dst, src *image.RGBA, functions [4]componentTransferFunction) {
	bounds := src.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			si, di := src.PixOffset(x,y), dst.PixOffset(x,y)
			alpha := float64(src.Pix[si+3]) / 255
			var channels [4]float64
			if alpha > 0 {
				for ch:=0; ch<3; ch++ { channels[ch] = math.Min(1, float64(src.Pix[si+ch])/255/alpha) }
			}
			channels[3] = alpha
			for ch:=0; ch<4; ch++ { channels[ch] = math.Max(0, math.Min(1, functions[ch].apply(channels[ch]))) }
			newAlpha := channels[3]
			for ch:=0; ch<3; ch++ { dst.Pix[di+ch] = filterByte(channels[ch]*newAlpha*255) }
			dst.Pix[di+3] = filterByte(newAlpha*255)
		}
	}
}

// parseColorMatrixValues validates the parameters for the SVG feColorMatrix
// primitive. Values are kept as floats until pixel processing to avoid
// repeated quantization.
func parseColorMatrixValues(mode, raw string) ([]float64, error) {
	values, err := parseSVGFilterNumberList(raw, 20)
	if err != nil {
		return nil, fmt.Errorf("SVG feColorMatrix values: %w", err)
	}
	switch mode {
	case "matrix":
		if len(values) == 0 {
			values = []float64{1,0,0,0,0, 0,1,0,0,0, 0,0,1,0,0, 0,0,0,1,0}
		} else if len(values) != 20 {
			return nil, fmt.Errorf("SVG feColorMatrix type=matrix requires 20 values")
		}
	case "saturate", "hueRotate":
		if len(values) == 0 { values = []float64{1}; if mode == "hueRotate" { values[0] = 0 } }
		if len(values) != 1 { return nil, fmt.Errorf("SVG feColorMatrix type=%s requires one value", mode) }
	case "luminanceToAlpha":
		if len(values) != 0 { return nil, fmt.Errorf("SVG feColorMatrix type=luminanceToAlpha does not accept values") }
	default:
		return nil, fmt.Errorf("unsupported SVG feColorMatrix type %q", mode)
	}
	return values, nil
}

func applyColorMatrix(dst, src *image.RGBA, mode string, values []float64) {
	b := src.Bounds()
	var matrix [20]float64
	switch mode {
	case "matrix":
		copy(matrix[:], values)
	case "saturate":
		s := values[0]
		matrix = [20]float64{
			0.213+0.787*s, 0.715-0.715*s, 0.072-0.072*s, 0, 0,
			0.213-0.213*s, 0.715+0.285*s, 0.072-0.072*s, 0, 0,
			0.213-0.213*s, 0.715-0.715*s, 0.072+0.928*s, 0, 0,
			0, 0, 0, 1, 0,
		}
	case "hueRotate":
		radians := math.Mod(values[0], 360) * math.Pi / 180
		cos, sin := math.Cos(radians), math.Sin(radians)
		matrix = [20]float64{
			0.213+cos*0.787-sin*0.213, 0.715-cos*0.715-sin*0.715, 0.072-cos*0.072+sin*0.928, 0, 0,
			0.213-cos*0.213+sin*0.143, 0.715+cos*0.285+sin*0.140, 0.072-cos*0.072-sin*0.283, 0, 0,
			0.213-cos*0.213-sin*0.787, 0.715-cos*0.715+sin*0.715, 0.072+cos*0.928+sin*0.072, 0, 0,
			0, 0, 0, 1, 0,
		}
	case "luminanceToAlpha":
		matrix = [20]float64{
			0,0,0,0,0, 0,0,0,0,0, 0,0,0,0,0,
			0.2125,0.7154,0.0721,0,0,
		}
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			si, di := src.PixOffset(x,y), dst.PixOffset(x,y)
			a := float64(src.Pix[si+3]) / 255
			var in [5]float64
			if a > 0 {
				in[0] = math.Min(1, float64(src.Pix[si])/255/a)
				in[1] = math.Min(1, float64(src.Pix[si+1])/255/a)
				in[2] = math.Min(1, float64(src.Pix[si+2])/255/a)
			}
			in[3], in[4] = a, 1
			var out [4]float64
			for row := 0; row < 4; row++ {
				for col := 0; col < 5; col++ { out[row] += matrix[row*5+col] * in[col] }
				out[row] = math.Max(0, math.Min(1, out[row]))
			}
			alpha := out[3]
			for ch := 0; ch < 3; ch++ { dst.Pix[di+ch] = filterByte(out[ch]*alpha*255) }
			dst.Pix[di+3] = filterByte(alpha*255)
		}	}
}

func parseCompositeCoefficient(raw string) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	value, end, err := parseSVGNumberAt(raw, 0)
	if err != nil || skipSVGWhitespace(raw, end) != len(raw) {
		return 0, fmt.Errorf("invalid SVG feComposite coefficient %q", raw)
	}
	return value, nil
}

func parseFilterNumber(raw string,fallback float64)(float64,error){
	raw=strings.TrimSpace(raw);if raw==""{return fallback,nil}
	v,err:=strconv.ParseFloat(raw,64);if err!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,fmt.Errorf("invalid SVG filter number %q",raw)}
	return v,nil
}

// parseFilterAlphaValue accepts the number-or-percentage grammar used by
// flood-opacity. Percentages are converted to their unit interval equivalent;
// the computed value is clamped by the primitive renderer.
func parseFilterAlphaValue(raw string, fallback float64) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" { return fallback, nil }
	if strings.HasSuffix(raw, "%") {
		value, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(raw, "%")), 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return 0, fmt.Errorf("invalid SVG filter alpha %q", raw)
		}
		return value / 100, nil
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("invalid SVG filter alpha %q", raw)
	}
	return value, nil
}
func isSVGWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

func skipSVGWhitespace(raw string, offset int) int {
	for offset < len(raw) && isSVGWhitespace(raw[offset]) {
		offset++
	}
	return offset
}
// parseSVGNumberAt parses the SVG decimal-number grammar at offset. Unlike
// strconv.ParseFloat alone, it deliberately rejects Go-only forms such as
// hexadecimal floats and non-ASCII whitespace.
func parseSVGNumberAt(raw string, offset int) (float64, int, error) {
	start := offset
	if offset < len(raw) && (raw[offset] == '+' || raw[offset] == '-') {
		offset++
	}
	digits := 0
	for offset < len(raw) && raw[offset] >= '0' && raw[offset] <= '9' {
		offset++
		digits++
	}
	if offset < len(raw) && raw[offset] == '.' {
		offset++
		for offset < len(raw) && raw[offset] >= '0' && raw[offset] <= '9' {
			offset++
			digits++
		}
	}
	if digits == 0 {
		return 0, start, fmt.Errorf("invalid SVG filter deviation")
	}
	if offset < len(raw) && (raw[offset] == 'e' || raw[offset] == 'E') {
		offset++
		if offset < len(raw) && (raw[offset] == '+' || raw[offset] == '-') {
			offset++
		}
		exponentStart := offset
		for offset < len(raw) && raw[offset] >= '0' && raw[offset] <= '9' {
			offset++
		}
		if offset == exponentStart {
			return 0, start, fmt.Errorf("invalid SVG filter deviation")
		}
	}
	value, err := strconv.ParseFloat(raw[start:offset], 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, start, fmt.Errorf("invalid SVG filter deviation")
	}
	return value, offset, nil
}

func parseFilterDeviation(raw string) (float64, float64, error) {
	i := skipSVGWhitespace(raw, 0)
	if i == len(raw) {
		return 0, 0, nil
	}
	x, next, err := parseSVGNumberAt(raw, i)
	if err != nil {
		return 0, 0, err
	}
	i = next
	whitespaceStart := i
	i = skipSVGWhitespace(raw, i)
	hasWhitespace := i > whitespaceStart
	if i == len(raw) {
		if x < 0 {
			return 0, 0, fmt.Errorf("negative SVG filter deviation")
		}
		return x, x, nil
	}
	if raw[i] == ',' {
		i++
		i = skipSVGWhitespace(raw, i)
	} else if !hasWhitespace {
		return 0, 0, fmt.Errorf("invalid SVG filter deviation")
	}
	y, next, err := parseSVGNumberAt(raw, i)
	if err != nil {
		return 0, 0, err
	}
	i = skipSVGWhitespace(raw, next)
	if i != len(raw) {
		return 0, 0, fmt.Errorf("invalid SVG filter deviation")
	}
	if x < 0 || y < 0 {
		return 0, 0, fmt.Errorf("negative SVG filter deviation")
	}
	return x, y, nil
}
func gaussianKernel(sigma float64)[]float64{
	if sigma<=0{return []float64{1}}
	r:=int(math.Ceil(3*sigma));k:=make([]float64,2*r+1);sum:=0.0
	for i:=-r;i<=r;i++{v:=math.Exp(-float64(i*i)/(2*sigma*sigma));k[i+r]=v;sum+=v}
	for i:=range k{k[i]/=sum};return k
}
func copyFilterSurface(dst, src *image.RGBA) {
	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		di, si := dst.PixOffset(bounds.Min.X, y), src.PixOffset(bounds.Min.X, y)
		copy(dst.Pix[di:di+bounds.Dx()*4], src.Pix[si:si+bounds.Dx()*4])
	}
}

func writeBlurPixel(pix []uint8, pixel int, sums [4]float64) {
	alpha := filterByte(sums[3])
	pix[pixel+3] = alpha
	for channel := 0; channel < 3; channel++ {
		value := filterByte(sums[channel])
		if value > alpha { value = alpha }
		pix[pixel+channel] = value
	}
}

func gaussianBlurRGBAOneAxis(dst, src *image.RGBA, sx, sy float64) {
	horizontal := sx > 0
	sigma := sy
	if horizontal {
		sigma = sx
	}
	kernel := gaussianKernel(sigma)
	radius := len(kernel) / 2
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width == 0 || height == 0 {
		return
	}

	if horizontal {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			sourceRow := src.PixOffset(bounds.Min.X, y)
			destinationRow := dst.PixOffset(bounds.Min.X, y)
			for x := 0; x < width; x++ {
				var sums [4]float64
				first := max(0, radius-x)
				last := min(len(kernel), width+radius-x)
				for k := first; k < last; k++ {
					sample := sourceRow + (x+k-radius)*4
					weight := kernel[k]
					for channel := 0; channel < 4; channel++ {
						sums[channel] += float64(src.Pix[sample+channel]) * weight
					}
				}
				writeBlurPixel(dst.Pix, destinationRow+x*4, sums)
			}
		}
		return
	}

	sourceOrigin := src.PixOffset(bounds.Min.X, bounds.Min.Y)
	for y := 0; y < height; y++ {
		destinationRow := dst.PixOffset(bounds.Min.X, bounds.Min.Y+y)
		first := max(0, radius-y)
		last := min(len(kernel), height+radius-y)
		for x := 0; x < width; x++ {
			var sums [4]float64
			for k := first; k < last; k++ {
				sample := sourceOrigin + (y+k-radius)*src.Stride + x*4
				weight := kernel[k]
				for channel := 0; channel < 4; channel++ {
					sums[channel] += float64(src.Pix[sample+channel]) * weight
				}
			}
			writeBlurPixel(dst.Pix, destinationRow+x*4, sums)
		}
	}
}

func gaussianBlurRGBA(dst, tmp, src *image.RGBA, sx, sy float64) {
	horizontal, vertical := gaussianKernel(sx), gaussianKernel(sy)
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width == 0 || height == 0 {
		return
	}
	radiusX, radiusY := len(horizontal)/2, len(vertical)/2

	// Horizontal convolution uses clipped tap ranges. Computing the range
	// once per output pixel avoids a bounds branch for every kernel tap.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		sourceRow := src.PixOffset(bounds.Min.X, y)
		tmpRow := tmp.PixOffset(bounds.Min.X, y)
		for x := 0; x < width; x++ {
			var sums [4]float64
			first := max(0, radiusX-x)
			last := min(len(horizontal), width+radiusX-x)
			for k := first; k < last; k++ {
				sample := sourceRow + (x+k-radiusX)*4
				weight := horizontal[k]
				for channel := 0; channel < 4; channel++ {
					sums[channel] += float64(src.Pix[sample+channel]) * weight
				}
			}
			writeBlurPixel(tmp.Pix, tmpRow+x*4, sums)
		}
	}

	// Vertical convolution uses row strides and one clipped tap range per
	// output row, since every pixel in a row shares the same valid Y samples.
	tmpOrigin := tmp.PixOffset(bounds.Min.X, bounds.Min.Y)
	for y := 0; y < height; y++ {
		destinationRow := dst.PixOffset(bounds.Min.X, bounds.Min.Y+y)
		first := max(0, radiusY-y)
		last := min(len(vertical), height+radiusY-y)
		for x := 0; x < width; x++ {
			var sums [4]float64
			for k := first; k < last; k++ {
				sample := tmpOrigin + (y+k-radiusY)*tmp.Stride + x*4
				weight := vertical[k]
				for channel := 0; channel < 4; channel++ {
					sums[channel] += float64(tmp.Pix[sample+channel]) * weight
				}
			}
			writeBlurPixel(dst.Pix, destinationRow+x*4, sums)
		}
	}
}

func offsetRGBA(dst, src *image.RGBA, dx, dy int) {
	// Iterate destination coordinates: the offset can move valid source pixels
	// outside the source's original coordinate rectangle. Guard subtraction
	// before calculating source coordinates so extreme offsets cannot wrap.
	dstBounds, srcBounds := dst.Bounds(), src.Bounds()
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	for y := dstBounds.Min.Y; y < dstBounds.Max.Y; y++ {
		if (dy > 0 && y < minInt+dy) || (dy < 0 && y > maxInt+dy) { continue }
		sy := y - dy
		if sy < srcBounds.Min.Y || sy >= srcBounds.Max.Y { continue }
		for x := dstBounds.Min.X; x < dstBounds.Max.X; x++ {
			if (dx > 0 && x < minInt+dx) || (dx < 0 && x > maxInt+dx) { continue }
			sx := x - dx
			if sx < srcBounds.Min.X || sx >= srcBounds.Max.X { continue }
			si, di := src.PixOffset(sx, sy), dst.PixOffset(x, y)
			copy(dst.Pix[di:di+4], src.Pix[si:si+4])
		}
	}
}
 
// offsetRGBAFloat translates a filter surface by a subpixel offset. Samples
// outside the source bounds are transparent, and interpolation is performed// on premultiplied channels to preserve image.RGBA's representation.
func offsetRGBAFloat(dst, src *image.RGBA, dx, dy float64) {
	bounds := dst.Bounds()
	sourceBounds := src.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			sx, sy := float64(x)-dx, float64(y)-dy
			// Keep the sample coordinates near the source bounds before
			// converting to int. Besides avoiding implementation-dependent
			// float-to-int overflow, this also makes x0+1/y0+1 safe.
			minInt := int(^uint(0) >> 1)
			minInt = -minInt - 1
			maxInt := int(^uint(0) >> 1)
			if math.IsNaN(sx) || math.IsNaN(sy) || math.IsInf(sx, 0) || math.IsInf(sy, 0) ||
				sx < float64(sourceBounds.Min.X)-1 || sx >= float64(sourceBounds.Max.X) ||
				sy < float64(sourceBounds.Min.Y)-1 || sy >= float64(sourceBounds.Max.Y) ||
				sx < float64(minInt)+2048 || sx > float64(maxInt)-2048 ||
				sy < float64(minInt)+2048 || sy > float64(maxInt)-2048 {				di := dst.PixOffset(x, y)
				clear(dst.Pix[di : di+4])
				continue
			}
			x0, y0 := int(math.Floor(sx)), int(math.Floor(sy))
			fx, fy := sx-float64(x0), sy-float64(y0)
			var sums [4]float64
			for oy := 0; oy <= 1; oy++ {
				for ox := 0; ox <= 1; ox++ {
					px, py := x0+ox, y0+oy
					if !image.Pt(px, py).In(sourceBounds) { continue }
					weight := (1-fx)*(1-fy)
					if ox == 1 { weight = fx*(1-fy) }
					if oy == 1 {
						if ox == 0 { weight = (1-fx)*fy } else { weight = fx*fy }
					}
					si := src.PixOffset(px, py)
					for ch := 0; ch < 4; ch++ { sums[ch] += float64(src.Pix[si+ch])*weight }
				}
			}
			di := dst.PixOffset(x, y)
			for ch := 0; ch < 4; ch++ { dst.Pix[di+ch] = filterByte(sums[ch]) }
			for ch := 0; ch < 3; ch++ { if dst.Pix[di+ch] > dst.Pix[di+3] { dst.Pix[di+ch] = dst.Pix[di+3] } }
		}
	}
}

// filterByte converts a floating-point filter channel to its byte representation.
// Treat NaN as transparent/zero and infinities as saturated endpoints so malformed
// intermediate arithmetic cannot produce architecture-dependent byte values.
func filterByte(v float64) uint8 {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if math.IsInf(v, 1) || v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}
// blendSeparableChannel implements the separable blend functions from
// Compositing and Blending Level 1. Inputs and output are unpremultiplied
// channel values normalized to [0,1].
func blendSeparableChannel(backdrop, source float64, mode string) float64 {
	var result float64
	switch mode {
	case "color-dodge":
		if backdrop == 0 { result = 0 } else if source == 1 { result = 1 } else { result = math.Min(1, backdrop/(1-source)) }
	case "color-burn":
		if backdrop == 1 { result = 1 } else if source == 0 { result = 0 } else { result = 1-math.Min(1, (1-backdrop)/source) }
	case "hard-light":
		if source <= 0.5 { result = 2*backdrop*source } else { result = 1-(1-backdrop)*(1-(2*source-1)) }
	case "overlay":
		if backdrop <= 0.5 { result = 2*backdrop*source } else { result = 1-(1-source)*(1-(2*backdrop-1)) }
	case "soft-light":
		if source <= 0.5 {
			result = backdrop-(1-2*source)*backdrop*(1-backdrop)
		} else {
			d := math.Sqrt(backdrop)
			if backdrop <= 0.25 { d = ((16*backdrop-12)*backdrop+4)*backdrop }
			result = backdrop+(2*source-1)*(d-backdrop)
		}
	case "difference":
		result = math.Abs(backdrop-source)
	case "exclusion":
		result = backdrop+source-2*backdrop*source
	default:
		result = source
	}
	return math.Max(0, math.Min(1, result))
}

// blendNonSeparableColor implements the hue, saturation, color, and
// luminosity blend modes using the W3C ClipColor/SetLum/SetSat definitions.
// All colors are unpremultiplied RGB triples normalized to [0,1].
func blendNonSeparableColor(backdrop, source [3]float64, mode string) [3]float64 {
	var result [3]float64
	switch mode {
	case "hue":
		result = setLumBlendColor(setSatBlendColor(source, satBlendColor(backdrop)), lumBlendColor(backdrop))
	case "saturation":
		result = setLumBlendColor(setSatBlendColor(backdrop, satBlendColor(source)), lumBlendColor(backdrop))
	case "color":
		result = setLumBlendColor(source, lumBlendColor(backdrop))
	case "luminosity":
		result = setLumBlendColor(backdrop, lumBlendColor(source))
	default:
		return source
	}
	for i := range result {
		result[i] = math.Max(0, math.Min(1, result[i]))
	}
	return result
}

func lumBlendColor(c [3]float64) float64 {
	return 0.3*c[0] + 0.59*c[1] + 0.11*c[2]
}

func satBlendColor(c [3]float64) float64 {
	minimum, maximum := c[0], c[0]
	for i := 1; i < 3; i++ {
		minimum = math.Min(minimum, c[i])
		maximum = math.Max(maximum, c[i])
	}
	return maximum - minimum
}

func clipBlendColor(c [3]float64) [3]float64 {
	l := lumBlendColor(c)
	minimum, maximum := c[0], c[0]
	for i := 1; i < 3; i++ {
		minimum = math.Min(minimum, c[i])
		maximum = math.Max(maximum, c[i])
	}
	if minimum < 0 && l != minimum {
		for i := range c {
			c[i] = l + (c[i]-l)*l/(l-minimum)
		}
	}
	if maximum > 1 && maximum != l {
		for i := range c {
			c[i] = l + (c[i]-l)*(1-l)/(maximum-l)
		}
	}
	return c
}

func setLumBlendColor(c [3]float64, luminosity float64) [3]float64 {
	delta := luminosity - lumBlendColor(c)
	for i := range c {
		c[i] += delta
	}
	return clipBlendColor(c)
}

func setSatBlendColor(c [3]float64, saturation float64) [3]float64 {
	// Sort channel indices by value while retaining their original positions.
	indices := [3]int{0, 1, 2}
	for i := 0; i < 2; i++ {
		for j := i + 1; j < 3; j++ {
			if c[indices[i]] > c[indices[j]] {
				indices[i], indices[j] = indices[j], indices[i]
			}
		}
	}
	minimum, middle, maximum := indices[0], indices[1], indices[2]
	var result [3]float64
	if c[maximum] > c[minimum] {
		result[middle] = (c[middle]-c[minimum])*saturation/(c[maximum]-c[minimum])
		result[maximum] = saturation
	}
	return result
}

func isNonSeparableBlendMode(mode string) bool {
	return mode == "hue" || mode == "saturation" || mode == "color" || mode == "luminosity"
}

func blendFilterSurfaces(dst, a, b *image.RGBA, mode string) {
	bounds := dst.Bounds()
	aBounds, bBounds := a.Bounds(), b.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var ap, bp [4]uint8 // Pixels outside either input are transparent.
			if image.Pt(x, y).In(aBounds) { i := a.PixOffset(x, y); copy(ap[:], a.Pix[i:i+4]) }
			if image.Pt(x, y).In(bBounds) { i := b.PixOffset(x, y); copy(bp[:], b.Pix[i:i+4]) }
			di := dst.PixOffset(x, y)
			aa, ba := float64(ap[3])/255, float64(bp[3])/255
			for ch := 0; ch < 3; ch++ {
				as, bd := float64(ap[ch])/255, float64(bp[ch])/255
				var mixed float64
				switch mode {
				case "multiply": mixed = as*bd + as*(1-ba) + bd*(1-aa)
				case "screen": mixed = as*ba + bd*aa - as*bd + as*(1-ba) + bd*(1-aa)
				case "darken": mixed = math.Min(as*ba, bd*aa) + as*(1-ba) + bd*(1-aa)
				case "lighten": mixed = math.Max(as*ba, bd*aa) + as*(1-ba) + bd*(1-aa)
				case "color-dodge", "color-burn", "hard-light", "soft-light", "difference", "exclusion", "overlay":
					cs, cb := 0.0, 0.0
					if aa > 0 { cs = as / aa }
					if ba > 0 { cb = bd / ba }
					mixed = as*(1-ba) + bd*(1-aa) + aa*ba*blendSeparableChannel(cb, cs, mode)
				case "hue", "saturation", "color", "luminosity":
					var sourceColor, backdropColor [3]float64
					for i := 0; i < 3; i++ {
						if aa > 0 { sourceColor[i] = float64(ap[i])/255/aa }
						if ba > 0 { backdropColor[i] = float64(bp[i])/255/ba }
					}
					mixedColor := blendNonSeparableColor(backdropColor, sourceColor, mode)
					mixed = as*(1-ba) + bd*(1-aa) + aa*ba*mixedColor[ch]
				default: mixed = as + bd*(1-aa)
				}
				dst.Pix[di+ch] = filterByte(mixed*255)
			}
			dst.Pix[di+3] = filterByte((aa+ba-aa*ba)*255)
			alpha := dst.Pix[di+3]
			for ch := 0; ch < 3; ch++ {
				if dst.Pix[di+ch] > alpha {
					dst.Pix[di+ch] = alpha
				}
			}
		}
	}
}

// blendFilterSurfacesNoComposite applies the blend mixing step without
// the Source Over compositing step. The source alpha is retained because the
// result is the source image with its color blended in place.
func blendFilterSurfacesNoComposite(dst, a, b *image.RGBA, mode string) {
	bounds := dst.Bounds()
	aBounds, bBounds := a.Bounds(), b.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var ap, bp [4]uint8
			if image.Pt(x, y).In(aBounds) {
				i := a.PixOffset(x, y)
				copy(ap[:], a.Pix[i:i+4])
			}
			if image.Pt(x, y).In(bBounds) {
				i := b.PixOffset(x, y)
				copy(bp[:], b.Pix[i:i+4])
			}
			di := dst.PixOffset(x, y)
			aa, ba := float64(ap[3])/255, float64(bp[3])/255
			dst.Pix[di+3] = ap[3]
			if aa == 0 {
				dst.Pix[di] = 0
				dst.Pix[di+1] = 0
				dst.Pix[di+2] = 0
				continue
			}
			for ch := 0; ch < 3; ch++ {
				cs := float64(ap[ch]) / 255 / aa
				cb := 0.0
				if ba > 0 {
					cb = float64(bp[ch]) / 255 / ba
				}
				mixed := cs
				if ba > 0 {
					var blended float64
					switch mode {
					case "multiply":
						blended = cs * cb
					case "screen":
						blended = cs + cb - cs*cb
					case "darken":
						blended = math.Min(cs, cb)
					case "lighten":
						blended = math.Max(cs, cb)
					case "color-dodge", "color-burn", "hard-light", "soft-light", "difference", "exclusion", "overlay":
						blended = blendSeparableChannel(cb, cs, mode)
					case "hue", "saturation", "color", "luminosity":
						var sourceColor, backdropColor [3]float64
						for i := 0; i < 3; i++ {
							if aa > 0 { sourceColor[i] = float64(ap[i])/255/aa }
							if ba > 0 { backdropColor[i] = float64(bp[i])/255/ba }
						}
						blended = blendNonSeparableColor(backdropColor, sourceColor, mode)[ch]
					default:
						blended = cs
					}
					mixed = (1-ba)*cs + ba*blended
				}
				dst.Pix[di+ch] = filterByte(mixed * aa * 255)
			}
		}
	}
}

func compositeFilterSurfaces(dst, a, b *image.RGBA, op string, k [4]float64) {
	bounds := dst.Bounds()
	aBounds, bBounds := a.Bounds(), b.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var ap, bp [4]uint8
			if image.Pt(x, y).In(aBounds) { i := a.PixOffset(x, y); copy(ap[:], a.Pix[i:i+4]) }
			if image.Pt(x, y).In(bBounds) { i := b.PixOffset(x, y); copy(bp[:], b.Pix[i:i+4]) }
			di := dst.PixOffset(x, y)
			sa, da := float64(ap[3])/255, float64(bp[3])/255
			fa, fb := 1.0, 1.0-sa
			switch op {
			case "in": fa, fb = da, 0
			case "out": fa, fb = 1-da, 0
			case "atop": fa, fb = da, 1-sa
			case "xor": fa, fb = 1-da, 1-sa
			case "lighter": fa, fb = 1, 1
			}
			for ch := 0; ch < 4; ch++ {
				s, d := float64(ap[ch])/255, float64(bp[ch])/255
				var value float64
				if op == "arithmetic" { value = k[0]*s*d + k[1]*s + k[2]*d + k[3] } else { value = fa*s + fb*d }
				dst.Pix[di+ch] = filterByte(value*255)
			}
			// The arithmetic operator is component-wise and clamps each
			// RGBA result channel independently. Porter-Duff operators operate
			// on premultiplied colors and retain the RGB <= alpha invariant.
			if op != "arithmetic" {
				alpha := dst.Pix[di+3]
				for ch := 0; ch < 3; ch++ {
					if dst.Pix[di+ch] > alpha {
						dst.Pix[di+ch] = alpha
					}
				}
			}
		}
	}
}

func mergeFilterSurface(dst, src *image.RGBA) {
	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			si, di := src.PixOffset(x, y), dst.PixOffset(x, y)
			sa := float64(src.Pix[si+3])/255
			inv := 1-sa
			for ch := 0; ch < 3; ch++ { dst.Pix[di+ch] = filterByte(float64(src.Pix[si+ch]) + float64(dst.Pix[di+ch])*inv) }
			dst.Pix[di+3] = filterByte(float64(src.Pix[si+3]) + float64(dst.Pix[di+3])*inv)
		}
	}
}


// filterColorInterpolation resolves the inherited color-interpolation-filters
// setting. SVG defaults filter primitives to linearRGB.
func filterColorInterpolation(primitive, filter *svgNode, inherited ...string) (string, error) {
	for _, node := range []*svgNode{primitive, filter} {
		if node == nil { continue }
		value := strings.TrimSpace(nodeProperty(node, "color-interpolation-filters"))
		if value == "" || strings.EqualFold(value, "inherit") || strings.EqualFold(value, "unset") { continue }
		switch strings.ToLower(value) {
		case "initial":
			return "linearRGB", nil
		case "linearrgb", "auto":
			// "auto" permits the user agent to choose either supported
			// interpolation space. Choose linearRGB for deterministic output.
			return "linearRGB", nil
		case "srgb":
			return "sRGB", nil
		default:
			return "", fmt.Errorf("unsupported SVG color-interpolation-filters value %q", value)
		}
	}
	if len(inherited) > 0 {
		value := strings.TrimSpace(inherited[0])
		if value != "" && !strings.EqualFold(value, "inherit") && !strings.EqualFold(value, "unset") {
			switch strings.ToLower(value) {
			case "initial", "linearrgb", "auto":
				return "linearRGB", nil
			case "srgb":
				return "sRGB", nil
			default:
				return "", fmt.Errorf("unsupported SVG color-interpolation-filters value %q", value)
			}
		}
	}
	return "linearRGB", nil
}

func srgbToLinear(value float64) float64 {
	if value <= 0.04045 { return value / 12.92 }
	return math.Pow((value+0.055)/1.055, 2.4)
}

func linearToSRGB(value float64) float64 {
	if value <= 0.0031308 { return value * 12.92 }
	return 1.055*math.Pow(value, 1.0/2.4) - 0.055
}

// convertFilterSurfaceColorSpace converts premultiplied RGBA channels between
// encoded sRGB and linear-light RGB without changing alpha.
func convertFilterSurfaceColorSpace(dst, src *image.RGBA, toLinear bool) {
	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			si, di := src.PixOffset(x, y), dst.PixOffset(x, y)
			alpha := float64(src.Pix[si+3]) / 255
			if alpha == 0 {
				// When unpremultiplying a zero-alpha sample, its stored
				// premultiplied component is retained as the unassociated
				// component. This matters for feComposite arithmetic, which
				// can produce nonzero RGB with zero alpha and feed it to a
				// later primitive.
				for channel := 0; channel < 3; channel++ {
					value := float64(src.Pix[si+channel]) / 255
					var converted float64
					if toLinear { converted = srgbToLinear(value) } else { converted = linearToSRGB(value) }
					dst.Pix[di+channel] = filterByte(converted * 255)
				}
				dst.Pix[di+3] = 0
				continue
			}
			for channel := 0; channel < 3; channel++ {
				// Arithmetic feComposite may produce a component greater than
				// alpha. Preserve that component through the transfer function:
				// clamping the unassociated value to 1 or the result to alpha
				// would silently change the component-wise arithmetic result.
				straight := math.Max(0, float64(src.Pix[si+channel])/255/alpha)
				var converted float64
				if toLinear { converted = srgbToLinear(straight) } else { converted = linearToSRGB(straight) }
				dst.Pix[di+channel] = filterByte(converted * alpha * 255)
			}
			dst.Pix[di+3] = src.Pix[si+3]
		}
	}
}


// filterPrimitiveSecondaryInputBounds returns the required secondary input
// rectangle for primitives with a second input. The displacement map is
// sampled at each output pixel without spatial filtering, so its map input
// needs exactly the requested output rectangle.
func filterPrimitiveSecondaryInputBounds(primitive *svgNode, output image.Rectangle) (image.Rectangle, bool, error) {
	if primitive == nil {
		return image.Rectangle{}, false, fmt.Errorf("nil SVG filter primitive")
	}
	if output.Empty() {
		return image.Rectangle{}, true, nil
	}
	switch primitive.name {
	case "feDisplacementMap":
		return output, true, nil
	default:
		return image.Rectangle{}, false, nil
	}
}

// filterPrimitiveRequiredInputBounds computes a conservative device-space
// rectangle for the primary input needed by a requested output rectangle.
// For feDisplacementMap the secondary map input is the output rectangle
// itself; filterPrimitiveSecondaryInputBounds reports that dependency.
// Callers must retain the full filter region when ok is false. Returned
// rectangles are not clipped to source, primitive, or filter regions.
func filterPrimitiveRequiredInputBounds(primitive *svgNode, output image.Rectangle, transform matrix) (image.Rectangle, bool, error) {
	if primitive == nil {
		return image.Rectangle{}, false, fmt.Errorf("nil SVG filter primitive")
	}
	if output.Empty() {
		return image.Rectangle{}, true, nil
	}
	expand := func(x, y float64) (image.Rectangle, bool) {
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) || x < 0 || y < 0 {
			return image.Rectangle{}, false
		}
		minX, minY := math.Floor(float64(output.Min.X)-x), math.Floor(float64(output.Min.Y)-y)
		maxX, maxY := math.Ceil(float64(output.Max.X)+x), math.Ceil(float64(output.Max.Y)+y)
		if !finiteMatrixValue(minX) || !finiteMatrixValue(minY) || !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) ||
			minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true
	}
	switch primitive.name {
	case "feOffset":
		dx, err := parseFilterNumber(primitive.attrs["dx"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		dy, err := parseFilterNumber(primitive.attrs["dy"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		if math.Abs(dx) > 1e9 || math.Abs(dy) > 1e9 { return image.Rectangle{}, false, fmt.Errorf("SVG filter offset exceeds analysis limit") }
		deviceX, deviceY := transform.a*dx+transform.c*dy, transform.b*dx+transform.d*dy
		if !finiteMatrixValue(deviceX) || !finiteMatrixValue(deviceY) { return image.Rectangle{}, false, fmt.Errorf("non-finite SVG filter offset") }
		minX, minY := math.Floor(float64(output.Min.X)-deviceX), math.Floor(float64(output.Min.Y)-deviceY)
		maxX, maxY := math.Ceil(float64(output.Max.X)-deviceX), math.Ceil(float64(output.Max.Y)-deviceY)
		if minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false, nil
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true, nil
	case "feGaussianBlur":
		sx, sy, err := parseFilterDeviation(primitive.attrs["stdDeviation"])
		if err != nil { return image.Rectangle{}, false, err }
		if sx > 64 || sy > 64 { return image.Rectangle{}, false, fmt.Errorf("SVG filter blur deviation exceeds limit") }
		// gaussianKernel uses ceil(3*sigma) taps on each side.
		rx, ry := math.Ceil(3*sx), math.Ceil(3*sy)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feMorphology":
		rx, ry, err := parseFilterDeviation(primitive.attrs["radius"])
		if err != nil { return image.Rectangle{}, false, err }
		if rx > 32 || ry > 32 { return image.Rectangle{}, false, fmt.Errorf("SVG filter morphology radius exceeds limit") }
		// The implementation rounds fractional radii upward before applying
		// its rectangular neighborhood, so ceil is the safe support radius.
		rx, ry = math.Ceil(rx), math.Ceil(ry)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feConvolveMatrix":
		_, columns, rows, _, _, targetX, targetY, edgeMode, _, err := parseConvolveMatrix(primitive)
		if err != nil { return image.Rectangle{}, false, err }
		if edgeMode != "none" {
			// wrap and duplicate can read from the opposite/far edge of the
			// entire input surface, so they have no local finite dependency.
			return image.Rectangle{}, false, nil
		}
		unitX, unitY, _, err := parseConvolveKernelUnitLength(primitive)
		if err != nil { return image.Rectangle{}, false, err }
		stepXX, stepXY := transform.a*unitX, transform.b*unitX
		stepYX, stepYY := transform.c*unitY, transform.d*unitY
		minX, maxX, minY, maxY := 0.0, 0.0, 0.0, 0.0
		for _, kx := range []int{0, columns-1} {
			for _, ky := range []int{0, rows-1} {
				dx := float64(kx-targetX)*stepXX + float64(ky-targetY)*stepYX
				dy := float64(kx-targetX)*stepXY + float64(ky-targetY)*stepYY
				if !finiteMatrixValue(dx) || !finiteMatrixValue(dy) { return image.Rectangle{}, false, nil }
				minX, maxX = math.Min(minX, dx), math.Max(maxX, dx)
				minY, maxY = math.Min(minY, dy), math.Max(maxY, dy)
			}
		}
		// Kernel samples use bilinear interpolation when kernelUnitLength
		// produces fractional positions. One extra source pixel on each
		// side safely covers that interpolation footprint.
		return expand(math.Max(math.Abs(minX), math.Abs(maxX))+1,
			math.Max(math.Abs(minY), math.Abs(maxY))+1)
	case "feDisplacementMap":
		// Geometry depends on scale only. Channel selectors are validated by
		// filter execution; parseDisplacementMap's viewport-relative safety
		// limit must not be evaluated against this possibly tiny output rect.
		scale, err := parseFilterNumber(primitive.attrs["scale"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		// Channel values are in [0,255], so displacement is bounded by
		// +/- scale/2. Bilinear source sampling needs a one-pixel fringe.
		radius := math.Ceil(math.Abs(scale)/2) + 1
		return expand(radius, radius)
	case "feDropShadow":
		dx, err := parseFilterNumber(primitive.attrs["dx"], 2)
		if err != nil { return image.Rectangle{}, false, err }
		dy, err := parseFilterNumber(primitive.attrs["dy"], 2)
		if err != nil { return image.Rectangle{}, false, err }
		sx, sy, err := parseFilterDeviation(primitive.attrs["stdDeviation"])
		if err != nil { return image.Rectangle{}, false, err }
		if sx > 64 || sy > 64 { return image.Rectangle{}, false, fmt.Errorf("SVG drop shadow blur deviation exceeds limit") }
		if math.Abs(dx) > 1e9 || math.Abs(dy) > 1e9 { return image.Rectangle{}, false, fmt.Errorf("SVG drop shadow offset exceeds analysis limit") }
		deviceX, deviceY := transform.a*dx+transform.c*dy, transform.b*dx+transform.d*dy
		if !finiteMatrixValue(deviceX) || !finiteMatrixValue(deviceY) { return image.Rectangle{}, false, nil }
		rx, ry := math.Ceil(3*sx), math.Ceil(3*sy)
		blurX := math.Abs(transform.a)*rx + math.Abs(transform.c)*ry
		blurY := math.Abs(transform.b)*rx + math.Abs(transform.d)*ry
		minX := math.Floor(float64(output.Min.X)-deviceX-blurX)
		minY := math.Floor(float64(output.Min.Y)-deviceY-blurY)
		maxX := math.Ceil(float64(output.Max.X)-deviceX+blurX)
		maxY := math.Ceil(float64(output.Max.Y)-deviceY+blurY)
		limit := float64(int(^uint(0)>>1))
		if !finiteMatrixValue(minX) || !finiteMatrixValue(minY) || !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) ||
			minX < -limit || minY < -limit || maxX > limit || maxY > limit {
			return image.Rectangle{}, false, nil
		}
		shadowInput := image.Rect(int(minX), int(minY), int(maxX), int(maxY))
		// feDropShadow composites the original input over its generated
		// shadow, so both the direct input and the blurred/offset dependency
		// are required.
		return output.Union(shadowInput), true, nil
	default:
		// Multi-input, image-generating, and sampling primitives need
		// dependency-graph-aware analysis; do not guess a finite bound.
		return image.Rectangle{}, false, nil
	}
}

// rectangle for the primary input needed by a requested output rectangle.
// For feDisplacementMap the secondary map input is the output rectangle
// itself; filterPrimitiveSecondaryInputBounds reports that dependency.
// Callers must retain the full filter region when ok is false. Returned
// rectangles are not clipped to source, primitive, or filter regions.
func filterPrimitiveRequiredInputBounds(primitive *svgNode, output image.Rectangle, transform matrix) (image.Rectangle, bool, error) {
	if primitive == nil {
		return image.Rectangle{}, false, fmt.Errorf("nil SVG filter primitive")
	}
	if output.Empty() {
		return image.Rectangle{}, true, nil
	}
	expand := func(x, y float64) (image.Rectangle, bool) {
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) || x < 0 || y < 0 {
			return image.Rectangle{}, false
		}
		minX, minY := math.Floor(float64(output.Min.X)-x), math.Floor(float64(output.Min.Y)-y)
		maxX, maxY := math.Ceil(float64(output.Max.X)+x), math.Ceil(float64(output.Max.Y)+y)
		if !finiteMatrixValue(minX) || !finiteMatrixValue(minY) || !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) ||
			minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true
	}
	switch primitive.name {
	case "feOffset":
		dx, err := parseFilterNumber(primitive.attrs["dx"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		dy, err := parseFilterNumber(primitive.attrs["dy"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		if math.Abs(dx) > 1e9 || math.Abs(dy) > 1e9 { return image.Rectangle{}, false, fmt.Errorf("SVG filter offset exceeds analysis limit") }
		deviceX, deviceY := transform.a*dx+transform.c*dy, transform.b*dx+transform.d*dy
		if !finiteMatrixValue(deviceX) || !finiteMatrixValue(deviceY) { return image.Rectangle{}, false, fmt.Errorf("non-finite SVG filter offset") }
		minX, minY := math.Floor(float64(output.Min.X)-deviceX), math.Floor(float64(output.Min.Y)-deviceY)
		maxX, maxY := math.Ceil(float64(output.Max.X)-deviceX), math.Ceil(float64(output.Max.Y)-deviceY)
		if minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false, nil
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true, nil
	case "feGaussianBlur":
		sx, sy, err := parseFilterDeviation(primitive.attrs["stdDeviation"])
		if err != nil { return image.Rectangle{}, false, err }
		if sx > 64 || sy > 64 { return image.Rectangle{}, false, fmt.Errorf("SVG filter blur deviation exceeds limit") }
		// gaussianKernel uses ceil(3*sigma) taps on each side.
		rx, ry := math.Ceil(3*sx), math.Ceil(3*sy)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feMorphology":
		rx, ry, err := parseFilterDeviation(primitive.attrs["radius"])
		if err != nil { return image.Rectangle{}, false, err }
		if rx > 32 || ry > 32 { return image.Rectangle{}, false, fmt.Errorf("SVG filter morphology radius exceeds limit") }
		// The implementation rounds fractional radii upward before applying
		// its rectangular neighborhood, so ceil is the safe support radius.
		rx, ry = math.Ceil(rx), math.Ceil(ry)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feConvolveMatrix":
		_, columns, rows, _, _, targetX, targetY, edgeMode, _, err := parseConvolveMatrix(primitive)
		if err != nil { return image.Rectangle{}, false, err }
		if edgeMode != "none" {
			// wrap and duplicate can read from the opposite/far edge of the
			// entire input surface, so they have no local finite dependency.
			return image.Rectangle{}, false, nil
		}
		unitX, unitY, _, err := parseConvolveKernelUnitLength(primitive)
		if err != nil { return image.Rectangle{}, false, err }
		stepXX, stepXY := transform.a*unitX, transform.b*unitX
		stepYX, stepYY := transform.c*unitY, transform.d*unitY
		minX, maxX, minY, maxY := 0.0, 0.0, 0.0, 0.0
		for _, kx := range []int{0, columns-1} {
			for _, ky := range []int{0, rows-1} {
				dx := float64(kx-targetX)*stepXX + float64(ky-targetY)*stepYX
				dy := float64(kx-targetX)*stepXY + float64(ky-targetY)*stepYY
				if !finiteMatrixValue(dx) || !finiteMatrixValue(dy) { return image.Rectangle{}, false, nil }
				minX, maxX = math.Min(minX, dx), math.Max(maxX, dx)
				minY, maxY = math.Min(minY, dy), math.Max(maxY, dy)
			}
		}
		// Kernel samples use bilinear interpolation when kernelUnitLength
		// produces fractional positions. One extra source pixel on each
		// side safely covers that interpolation footprint.
		return expand(math.Max(math.Abs(minX), math.Abs(maxX))+1,
			math.Max(math.Abs(minY), math.Abs(maxY))+1)
	case "feDisplacementMap":
		scale, _, _, err := parseDisplacementMap(primitive, output)
		if err != nil { return image.Rectangle{}, false, err }
		// Channel values are in [0,255], so displacement is bounded by
		// +/- scale/2. Bilinear source sampling needs a one-pixel fringe.
		radius := math.Ceil(math.Abs(scale)/2) + 1
		return expand(radius, radius)
	default:
		// Multi-input, image-generating, and sampling primitives need
		// dependency-graph-aware analysis; do not guess a finite bound.
		return image.Rectangle{}, false, nil
	}
}

	if primitive == nil {
		return nil
	}
	switch primitive.name {
	case "feFlood", "feImage", "feTurbulence":
		return nil
	case "feMerge":
		inputs := make([]string, 0, len(primitive.children))
		for _, child := range primitive.children {
			if child.name == "feMergeNode" {
				inputs = append(inputs, child.attrs["in"])
			}
		}
		return inputs
	case "feBlend", "feComposite", "feDisplacementMap":
		return []string{primitive.attrs["in"], primitive.attrs["in2"]}
	default:
		return []string{primitive.attrs["in"]}
	}
}

func filterPrimitiveUsesPrimaryInput(primitive *svgNode) bool {
	if primitive == nil {
		return false
	}
	switch primitive.name {
	case "feFlood", "feImage", "feMerge", "feTurbulence":
		return false
	default:
		return true
	}
}

func filterNeedsSourceGraphic(filter *svgNode) bool {
	first := true
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" {
			continue
		}
		inputs := filterPrimitiveInputValues(primitive)
		if first {
			first = false
			if (primitive.name == "feBlend" || primitive.name == "feComposite" || primitive.name == "feDisplacementMap") && len(inputs) > 1 {
				// An omitted or unresolved first-primitive input falls back to
				// SourceGraphic. A later result name is a forward reference and
				// has the same fallback semantics.
				input := strings.TrimSpace(inputs[1])
				if input == "" || (input != "SourceGraphic" && input != "SourceAlpha" && input != "BackgroundImage" && input != "BackgroundAlpha" && input != "FillPaint" && input != "StrokePaint") {
					return true
				}
			}
			if primitive.name == "feMerge" {
				// Each feMergeNode has its own default input. Any omitted or
				// unresolved node input on the first primitive uses SourceGraphic.
				for _, raw := range inputs {
					input := strings.TrimSpace(raw)
					if input == "" || input == "SourceGraphic" || input == "SourceAlpha" ||
						(input != "BackgroundImage" && input != "BackgroundAlpha" && input != "FillPaint" && input != "StrokePaint") {
						return true
					}
				}
			} else if len(inputs) > 0 {
				input := strings.TrimSpace(inputs[0])
				if input == "" || input == "SourceGraphic" || input == "SourceAlpha" ||
					(input != "BackgroundImage" && input != "BackgroundAlpha" && input != "FillPaint" && input != "StrokePaint") {
					return true
				}
			}
		}
		for _, raw := range inputs {
			input := strings.TrimSpace(raw)
			if input == "SourceGraphic" || input == "SourceAlpha" {
				return true
			}
		}
	}
	return first
}

func allocateFilterPrimitiveAuxiliarySurface(budget *temporarySurfaceBudget, bounds image.Rectangle, releases *[]func()) (*image.RGBA, func(), error) {
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		return nil, nil, err
	}
	*releases = append(*releases, release)
	return surface, release, nil
}

func releaseFilterPrimitiveAuxiliarySurfaces(releases []func()) {
	for i := len(releases) - 1; i >= 0; i-- {
		releases[i]()
	}
}

func applySVGFilter(dst *image.RGBA, n *svgNode, parent svgStyle, m matrix, gradients map[string]*svgGradient, patterns map[string]*svgPattern, ids map[string]*svgNode, useStack, clipStack map[string]bool, budget *temporarySurfaceBudget, ref string) error {
	filter:=ids[ref]
	if filter==nil||filter.name!="filter" {return fmt.Errorf("%w: filter reference",ErrUnsupportedElement)}
	inheritedInterpolation := inheritedSVGStyleForNode(filter.parent).colorInterpolationFilters
	if budget.filterStack==nil {budget.filterStack=make(map[string]bool)}
	if budget.filterStack[ref] {return fmt.Errorf("cyclic SVG filter reference %q",ref)}
	if activeSVGReferenceDepth(useStack, clipStack, budget)>=maxSVGReferenceDepth {return ErrDocumentTooComplex}
	budget.filterStack[ref]=true
	defer delete(budget.filterStack,ref)
	filterMatrix := m
	viewportWidth, viewportHeight := budget.viewportWidth, budget.viewportHeight
	nestedViewportClip := false
	clipTransform := identity()
	clipX, clipY, clipWidth, clipHeight := 0.0, 0.0, 0.0, 0.0
	if n.name == "svg" {
		parentWidth, parentHeight := viewportWidth, viewportHeight
		if parentWidth <= 0 || parentHeight <= 0 {
			parentWidth, parentHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		physicalWidth, physicalHeight := nestedSVGViewportSizeInParent(n, parentWidth, parentHeight)
		viewportWidth, viewportHeight = physicalWidth, physicalHeight
		clipWidth, clipHeight = physicalWidth, physicalHeight
		clipX, clipY = nestedSVGViewportOrigin(n, parentWidth, parentHeight)
		_, hasWidth := n.attrs["width"]
		_, hasHeight := n.attrs["height"]
		_, _, _, _, hasViewBox, viewBoxErr := parseViewBox(n.attrs["viewBox"])
		if viewBoxErr != nil { return viewBoxErr }
		overflow := strings.TrimSpace(nodeProperty(n, "overflow"))
		nestedViewportClip = (hasWidth && hasHeight || hasViewBox) && physicalWidth > 0 && physicalHeight > 0 && !strings.EqualFold(overflow, "visible")
		_, _, viewBoxWidth, viewBoxHeight, hasViewBox, viewBoxErr := parseViewBox(n.attrs["viewBox"])
		if viewBoxErr != nil { return viewBoxErr }
		if hasViewBox {
			viewportWidth, viewportHeight = viewBoxWidth, viewBoxHeight
		}
		if raw := strings.TrimSpace(n.attrs["transform"]); raw != "" {
			local, transformErr := parseTransformList(raw)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			filterMatrix, transformErr = multiplyFiniteMatrices(filterMatrix, local)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		}
		clipTransform = m
		if raw := strings.TrimSpace(n.attrs["transform"]); raw != "" {
			local, transformErr := parseTransformList(raw)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			clipTransform, transformErr = multiplyFiniteMatrices(clipTransform, local)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		}
		var visible bool
		var transformErr error
		filterMatrix, visible, transformErr = nestedSVGViewportMatrix(n, filterMatrix, physicalWidth, physicalHeight, parentWidth, parentHeight)
		if transformErr != nil { return transformErr }
		if !visible { return nil }
	}
	// Reject unsupported primitive elements even when the computed filter
	// region is empty; clipping must not make invalid filter content succeed.
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" {
			continue
		}
		// Filter Effects permits descriptive children on every filter primitive.
		// Only the structured containers may additionally contain their
		// primitive-specific children; metadata payloads are intentionally opaque.
		structured := primitive.name == "feMerge" || primitive.name == "feComponentTransfer" ||
			primitive.name == "feDiffuseLighting" || primitive.name == "feSpecularLighting"
		for _, child := range primitive.children {
			if isSVGFilterInertChildElement(child.name) {
				continue
			}
			// Simple filter primitives permit animate and set children. The
			// structured containers have narrower, primitive-specific models
			// validated below (for example, feMerge permits script but not set).
			if !structured && (child.name == "animate" || child.name == "set" ||
				(primitive.name == "feImage" && child.name == "animateTransform")) {
				// feImage's content model additionally permits animateTransform.
				// This static renderer accepts the node but deliberately does not
				// evaluate its timeline.
				continue
			}
			if !structured {
				return fmt.Errorf("%w: filter primitive %s child %s", ErrUnsupportedElement, primitive.name, child.name)
			}
		}
		switch primitive.name {
		case "title", "desc", "metadata", "feGaussianBlur", "feColorMatrix", "feComponentTransfer",
			"feImage", "feTile", "feDisplacementMap", "feDropShadow", "feTurbulence",
			"feConvolveMatrix", "feMorphology", "feOffset", "feFlood", "feBlend",
			"feComposite", "feMerge", "feDiffuseLighting", "feSpecularLighting":
		default:
			return fmt.Errorf("%w: filter primitive %s", ErrUnsupportedElement, primitive.name)
		}
		// Validate nested primitive structure before an empty region can skip
		// execution-time checks.
		switch primitive.name {
		case "feDiffuseLighting", "feSpecularLighting":
			if _, err := parseSVGFilterLighting(primitive); err != nil { return err }
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feGaussianBlur", "feDropShadow":
			if _, _, err := parseFilterDeviation(primitive.attrs["stdDeviation"]); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feColorMatrix":
			mode := strings.TrimSpace(primitive.attrs["type"])
			if mode == "" { mode = "matrix" }
			if _, err := parseColorMatrixValues(mode, primitive.attrs["values"]); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feDisplacementMap":
			if _, _, _, err := parseDisplacementMap(primitive, dst.Bounds()); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feConvolveMatrix":
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(primitive); err != nil {
				return err
			}
			if _, _, _, err := parseConvolveKernelUnitLength(primitive); err != nil { return err }
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feTurbulence":
			if _, err := parseTurbulence(primitive, dst.Bounds()); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feComponentTransfer":
			if _, err := parseComponentTransfer(primitive); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feFlood":
			floodColor := nodeProperty(primitive, "flood-color")
			if strings.TrimSpace(floodColor) == "" { floodColor = "black" }
			if computedSVGFilterFloodColor(primitive) == nil { return fmt.Errorf("invalid SVG feFlood flood-color") }
			if _, err := parseFilterAlphaValue(nodeProperty(primitive, "flood-opacity"), 1); err != nil { return err }
		case "feBlend":
			mode := strings.TrimSpace(primitive.attrs["mode"])
			if mode == "" { mode = "normal" }
			if mode != "normal" && mode != "multiply" && mode != "screen" && mode != "darken" && mode != "lighten" &&
				mode != "color-dodge" && mode != "color-burn" && mode != "hard-light" && mode != "soft-light" &&
				mode != "difference" && mode != "exclusion" && mode != "overlay" &&
				mode != "hue" && mode != "saturation" && mode != "color" && mode != "luminosity" {
				return fmt.Errorf("unsupported SVG feBlend mode %q", mode)
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feComposite":
			operator := strings.TrimSpace(primitive.attrs["operator"])
			if operator == "" { operator = "over" }
			if operator != "over" && operator != "in" && operator != "out" && operator != "atop" && operator != "xor" && operator != "lighter" && operator != "arithmetic" {
				return fmt.Errorf("unsupported SVG feComposite operator %q", operator)
			}
			if operator == "arithmetic" {
				for _, key := range []string{"k1", "k2", "k3", "k4"} {
					value, err := parseCompositeCoefficient(primitive.attrs[key])
					if err != nil { return err }
				}
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feMorphology":
			rx, ry, err := parseFilterDeviation(primitive.attrs["radius"])
			if err != nil { return err }
			if rx > 32 || ry > 32 { return fmt.Errorf("SVG filter morphology radius exceeds limit") }
			operator := strings.TrimSpace(primitive.attrs["operator"])
			if operator == "" { operator = "erode" }
			if operator != "erode" && operator != "dilate" { return fmt.Errorf("unsupported SVG feMorphology operator %q", operator) }
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feDropShadow":
			dx, err := parseFilterNumber(primitive.attrs["dx"], 2)
			if err != nil { return err }
			dy, err := parseFilterNumber(primitive.attrs["dy"], 2)
			if err != nil { return err }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG feDropShadow offset exceeds viewport limit")
			}
			sx, sy, err := parseFilterDeviation(primitive.attrs["stdDeviation"])
			if err != nil { return err }
			if sx > 64 || sy > 64 { return fmt.Errorf("SVG feDropShadow blur deviation exceeds limit") }
			floodColor := nodeProperty(primitive, "flood-color")
			if strings.TrimSpace(floodColor) == "" { floodColor = "black" }
			if computedSVGFilterFloodColor(primitive) == nil { return fmt.Errorf("invalid SVG feDropShadow flood-color") }
			floodOpacity, err := parseFilterAlphaValue(nodeProperty(primitive, "flood-opacity"), 1)
			if err != nil { return err }
			if floodOpacity < 0 || floodOpacity > 1 { return fmt.Errorf("SVG feDropShadow flood-opacity must be between 0 and 1") }
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feOffset":
			dx, err := parseFilterNumber(primitive.attrs["dx"], 0)
			if err != nil { return err }
			dy, err := parseFilterNumber(primitive.attrs["dy"], 0)
			if err != nil { return err }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG filter offset exceeds viewport limit")
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feImage":
			// Validate placement metadata before decoding image data or allowing an
			// empty filter region to skip primitive execution.
			if err := validatePreserveAspectRatio(primitive); err != nil {
				return err
			}
			href := filterImageHref(primitive.attrs)
			switch {
			case isSVGDataURI(href):
				if err := validateFilterImageDataURI(href); err != nil {
					return err
				}			case strings.HasPrefix(href, "#") && len(href) > 1:
				id, validFragment := svgSameDocumentFragmentID(href)
				if !validFragment {
					return fmt.Errorf("invalid SVG feImage fragment reference %q", href)
				}
				if ids[id] == nil {
					return fmt.Errorf("unresolved SVG feImage reference %q", href)
				}
			default:				return fmt.Errorf("SVG feImage requires an internal fragment or supported image data URI")
			}
		case "feMerge":
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
			mergeNodes := 0
			for _, child := range primitive.children {
				if isSVGFilterInertChildElement(child.name) {
					continue
				}
				if child.name != "feMergeNode" {
					return fmt.Errorf("%w: feMerge child %s", ErrUnsupportedElement, child.name)
				}
				for _, nested := range child.children {
					if !isSVGFilterAnimationChildElement(nested.name) {
						return fmt.Errorf("%w: feMergeNode child %s", ErrUnsupportedElement, nested.name)
					}
				}
				mergeNodes++
				if mergeNodes > 32 {
					return ErrDocumentTooComplex
				}
			}
			if mergeNodes == 0 {
				return fmt.Errorf("SVG feMerge requires at least one feMergeNode")
			}
		}
        // Any non-keyword input string is a result reference. Forward and
        // unresolved references are not fatal: Filter Effects treats them
        // as if no result were specified, so execution falls back to the
        // primitive's default input.
	}
	if err := validateFilterImageReferenceCycles(filter, ids); err != nil { return err }
	region,err:=svgFilterRegion(dst.Bounds(),n,filter,filterMatrix,ids,viewportWidth,viewportHeight);if err!=nil{return err}
	if region.Empty() {
		// Preserve strict validation for invisible filters: compressed image
		// payloads must still decode successfully even when no pixels are drawn.
		for _, primitive := range filter.children {
			if primitive.name != "feImage" {
				continue
			}
			href := filterImageHref(primitive.attrs)
			if isSVGDataURI(href) {
				_, release, decodeErr := decodeFilterImageDataURI(href, budget)
				if decodeErr != nil {
					return decodeErr
				}
				release()
			}
		}
		return nil
	}
	// Filters that begin with an input-independent primitive can avoid
	// rendering SourceGraphic unless a later primitive explicitly references it.
	needsSource := filterNeedsSourceGraphic(filter)
	var source *image.RGBA
	if needsSource {
		var releaseSource func()
		source, releaseSource, err = budget.allocate(dst.Bounds())
		if err != nil { return err }
		defer releaseSource()
	}
	// Element/group opacity is composited after the filter, not baked into
	// SourceGraphic. This matters for primitives such as feFlood that do not
	// consume SourceGraphic at all.
	opacity:=styleFor(n,parent).opacity
	opacity=math.Max(0,math.Min(1,opacity))
	clone:=*n;clone.attrs=make(map[string]string,len(n.attrs))
	for k,v:=range n.attrs {if k!="filter" && k!="opacity"{clone.attrs[k]=v}}
	if raw,ok:=clone.attrs["style"];ok {decls:=cssDeclarations(raw);delete(decls,"filter");delete(decls,"opacity");var kept []string;for k,v:=range decls{kept=append(kept,k+":"+v)};clone.attrs["style"]=strings.Join(kept,";")}
	if needsSource {
		if err := renderNode(source, &clone, parent, m, gradients, patterns, ids, useStack, clipStack, budget); err != nil {
			return err
		}
		clipFilterSurface(source, region)
	}

	surfaces:=0
	releases:=make([]func(),0,32)
	defer func(){for i:=len(releases)-1;i>=0;i--{releases[i]()}}()
	results:=map[string]*image.RGBA{}
	resultRegions:=map[string]image.Rectangle{}
	current:=source
	currentRegion:=region
	var sourceAlpha *image.RGBA
	paintInputs := make(map[string]*image.RGBA, 2)
	var emptyBackground *image.RGBA
	transparentBackground := func() (*image.RGBA, error) {
		if emptyBackground != nil {
			return emptyBackground, nil
		}
		var release func()
		var allocErr error
		emptyBackground, release, allocErr = budget.allocate(dst.Bounds())
		if allocErr != nil {
			return nil, allocErr
		}
		releases = append(releases, release)
		return emptyBackground, nil
	}
	materializePaint := func(name string) (*image.RGBA, error) {
		if img := paintInputs[name]; img != nil { return img, nil }
		paintSurface, releasePaint, allocErr := budget.allocate(dst.Bounds())
		if allocErr != nil { return nil, allocErr }
		paintNode := *n
		paintNode.attrs = make(map[string]string, len(n.attrs))
		for key, value := range n.attrs {
			if key != "filter" && key != "opacity" { paintNode.attrs[key] = value }
		}
		property := "stroke"
		if name == "StrokePaint" { property = "fill" }
		paintNode.attrs[property] = "none"
		declarations := cssDeclarations(paintNode.attrs["style"])
		delete(declarations, "filter")
		delete(declarations, "opacity")
		declarations[property] = "none"
		kept := make([]string, 0, len(declarations))
		for key, value := range declarations { kept = append(kept, key+":"+value) }
		paintNode.attrs["style"] = strings.Join(kept, ";")
		if renderErr := renderNode(paintSurface, &paintNode, parent, m, gradients, patterns, ids, useStack, clipStack, budget); renderErr != nil {
			releasePaint()
			return nil, renderErr
		}
		clipFilterSurface(paintSurface, region)
		paintInputs[name] = paintSurface
		releases = append(releases, releasePaint)
		return paintSurface, nil
	}
	// BackgroundImage and BackgroundAlpha must resolve against one scope
	// snapshot for the lifetime of this filter invocation. In particular, a
	// nested feImage render may temporarily push another background context;
	// it must not cause later primitives in the caller's filter to switch
	// backdrop frames.
	var backgroundFrameResolved bool
	var backgroundSurface *image.RGBA
	var backgroundAlphaInput *image.RGBA
	lookup:=func(name string)(*image.RGBA,error){
		name=strings.TrimSpace(name)
		if name==""||name=="SourceGraphic"{return source,nil}
		if name=="SourceAlpha" {
			if sourceAlpha!=nil{return sourceAlpha,nil}
			var release func()
			var allocErr error
			sourceAlpha,release,allocErr=budget.allocate(dst.Bounds());if allocErr!=nil{return nil,allocErr}
			for y:=dst.Bounds().Min.Y;y<dst.Bounds().Max.Y;y++{for x:=dst.Bounds().Min.X;x<dst.Bounds().Max.X;x++{si,di:=source.PixOffset(x,y),sourceAlpha.PixOffset(x,y);sourceAlpha.Pix[di+3]=source.Pix[si+3]}}
			releases=append(releases,release)
			return sourceAlpha,nil
		}
		if name == "FillPaint" || name == "StrokePaint" { return materializePaint(name) }
		if name == "BackgroundImage" || name == "BackgroundAlpha" {
			if !backgroundFrameResolved {
				if frame := activeBackgroundFrame(budget); frame != nil {
					// Pin the surface itself, not just its context: nested
					// rendering may temporarily replace fields on a context.
					backgroundSurface = frame.surface
				}
				backgroundFrameResolved = true
			}
			if backgroundSurface == nil {
				return transparentBackground()
			}
			if name == "BackgroundImage" {
				return backgroundSurface, nil
			}
			if backgroundAlphaInput != nil {
				return backgroundAlphaInput, nil
			}
			backgroundAlpha, releaseAlpha, allocErr := makeBackgroundAlphaSurface(budget, dst.Bounds(), backgroundSurface)
			if allocErr != nil { return nil, allocErr }
			backgroundAlphaInput = backgroundAlpha
			releases = append(releases, releaseAlpha)
			return backgroundAlphaInput, nil
		}
		if img:=results[name];img!=nil{return img,nil}
		// A missing result (including a forward reference) is treated as
		// though no input were specified. At this point current is the
		// preceding primitive result, or SourceGraphic for the first one.
		return current,nil
	}
	for _,p:=range filter.children {
		if p.name=="title"||p.name=="desc"||p.name=="metadata"{continue}
		// display:none removes a renderable filter primitive from the rendering tree;
		// it contributes no result and leaves the preceding filter input unchanged.
		if strings.EqualFold(nodeProperty(p,"display"),"none") { continue }
		primitiveErr := func() error {
			var pendingRelease func()
			defer func() { if pendingRelease != nil { pendingRelease() } }()
			var auxiliaryReleases []func()
			defer func() { releaseFilterPrimitiveAuxiliarySurfaces(auxiliaryReleases) }()
			allocateAuxiliarySurface := func() (*image.RGBA, func(), error) {
				return allocateFilterPrimitiveAuxiliarySurface(budget, dst.Bounds(), &auxiliaryReleases)
			}
			allocatePrimitiveSurface := func() (*image.RGBA, func(), error) {
				surface, releaseSurface, allocErr := budget.allocate(dst.Bounds())
				if allocErr == nil { pendingRelease = releaseSurface }
				return surface, releaseSurface, allocErr
			}
			if surfaces>=32{return ErrDocumentTooComplex}
			var in1 *image.RGBA
		if filterPrimitiveUsesPrimaryInput(p) {
			if strings.TrimSpace(p.attrs["in"]) == "" {
				in1 = current
			} else {
				in1, err = lookup(p.attrs["in"])
				if err != nil {
					return err
				}
			}
		}
		defaultPrimitiveRegion := filterPrimitiveInputRegion(p, currentRegion, region, resultRegions)
		primitiveRegion, regionErr := svgFilterPrimitiveRegion(dst.Bounds(), region, defaultPrimitiveRegion, n, filter, p, m, ids, viewportWidth, viewportHeight)
		if regionErr != nil { return regionErr }
		var out *image.RGBA
		var release func()
		switch p.name {
		case "feGaussianBlur":
			sx, sy, e := parseFilterDeviation(p.attrs["stdDeviation"])
			if e != nil { return e }
			if sx > 64 || sy > 64 { return fmt.Errorf("SVG filter blur deviation exceeds limit") }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			blurInput := in1
			var releaseLinearInput func()
			if colorSpace == "linearRGB" && (sx != 0 || sy != 0) {
				blurInput, releaseLinearInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(blurInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseLinearInput != nil { releaseLinearInput() }
				return err
			}
			if sx == 0 && sy == 0 {
				copyFilterSurface(out, in1)
			} else if sx == 0 || sy == 0 {
				gaussianBlurRGBAOneAxis(out, blurInput, sx, sy)
			} else {
				tmp, releaseTmp, e := allocateAuxiliarySurface()
				if e != nil {
					release()
					if releaseLinearInput != nil { releaseLinearInput() }
					return e
				}
				gaussianBlurRGBA(out, tmp, blurInput, sx, sy)
				releaseTmp()
			}
			if releaseLinearInput != nil {
				releaseLinearInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}

		case "feColorMatrix":
			mode := strings.TrimSpace(p.attrs["type"])
			if mode == "" { mode = "matrix" }
			values, e := parseColorMatrixValues(mode, p.attrs["values"])
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			matrixInput := in1
			var releaseInput func()
			if colorSpace == "linearRGB" {
				matrixInput, releaseInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(matrixInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil { if releaseInput != nil { releaseInput() }; return err }
			applyColorMatrix(out, matrixInput, mode, values)
			if releaseInput != nil {
				releaseInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feComponentTransfer":
			functions, e := parseComponentTransfer(p)
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			transferInput := in1
			var releaseInput func()
			if colorSpace == "linearRGB" {
				transferInput, releaseInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(transferInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil { if releaseInput != nil { releaseInput() }; return err }
			applyComponentTransfer(out, transferInput, functions)
			if releaseInput != nil {				releaseInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feImage":
			// opacity is a non-inherited compositing property on the feImage
			// primitive. Keep it off the referenced subtree and apply it once
			// to the completed primitive surface below.
			primitiveOpacity := 1.0
			if raw, ok := styleProperty(p, "opacity"); ok {
				primitiveOpacity = parseOpacity(raw, 1)
			}
			href := filterImageHref(p.attrs)
			if strings.HasPrefix(href, "data:") {
				decoded, releaseDecoded, decodeErr := decodeFilterImageDataURIForRegion(href, budget, primitiveRegion.Dx(), primitiveRegion.Dy())
				if decodeErr != nil { return decodeErr }
				out, release, err = allocatePrimitiveSurface()
				if err != nil { releaseDecoded(); return err }
				if err = drawFilterRaster(out, decoded, primitiveRegion, p.attrs["preserveAspectRatio"]); err != nil {
					release()
					releaseDecoded()
					return err
				}
				releaseDecoded()
			} else {
				id, validFragment := svgSameDocumentFragmentID(href)
				if !validFragment { return fmt.Errorf("SVG feImage requires a valid internal fragment or supported image data URI") }
				target := ids[id]
				if target == nil { return fmt.Errorf("unresolved SVG feImage reference %q", href) }
				if useStack == nil { useStack = make(map[string]bool) }
				stackKey := "feImage:" + id
				if useStack[stackKey] { return fmt.Errorf("cyclic SVG feImage reference %q", href) }
				if activeSVGReferenceDepth(useStack, clipStack, budget) >= maxSVGReferenceDepth { return ErrDocumentTooComplex }				out, release, err = allocatePrimitiveSurface(); if err != nil { return err }
				instance := target
				if target.name == "symbol" {
					// A symbol is a reusable template. feImage's use-like
					// reference establishes a viewport sized by the primitive.
					clone := *target
					clone.name = "svg"
					clone.attrs = make(map[string]string, len(target.attrs)+4)
					for key, value := range target.attrs { clone.attrs[key] = value }
					for _, key := range []string{"x", "y", "width", "height"} {
						if value, ok := p.attrs[key]; ok { clone.attrs[key] = value }
					}
					instance = &clone
				}
				renderErr := renderFeImageFragment(out, primitiveRegion, useStack, stackKey, release, func() error {
						// A same-document feImage reference is rendered with use-element semantics:
					// referenced content inherits presentation properties from the feImage host,
					// not from the referenced element's original DOM parent. opacity is not
					// inherited; it is composited once on the resulting feImage surface.
					fragmentStyle := styleFor(p, parent)
					fragmentStyle.opacity = 1
					return renderNode(out, instance, fragmentStyle, m, gradients, patterns, ids, useStack, clipStack, budget)
				})
				if renderErr != nil { return renderErr }
			}
			if primitiveOpacity < 1 {
				if primitiveOpacity < 0 { primitiveOpacity = 0 }
				for i := 0; i < len(out.Pix); i += 4 {
					out.Pix[i] = uint8(math.Round(float64(out.Pix[i]) * primitiveOpacity))
					out.Pix[i+1] = uint8(math.Round(float64(out.Pix[i+1]) * primitiveOpacity))
					out.Pix[i+2] = uint8(math.Round(float64(out.Pix[i+2]) * primitiveOpacity))
					out.Pix[i+3] = uint8(math.Round(float64(out.Pix[i+3]) * primitiveOpacity))
				}
			}
		case "feTile":
			out, release, err = allocatePrimitiveSurface(); if err != nil { return err }
			tileInputRegion := filterTileInputRegion(p.attrs["in"], currentRegion, region, resultRegions)
			tileFilterSurface(out, in1, tileInputRegion)
		case "feDisplacementMap":
			in2 := current
			if strings.TrimSpace(p.attrs["in2"]) != "" {
				in2, err = lookup(p.attrs["in2"])
				if err != nil { return err }
			}
			scale, xChannel, yChannel, e := parseDisplacementMap(p, dst.Bounds())
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			displacementMap := in2
			var releaseMap func()
			if colorSpace == "linearRGB" {
				// Filter Effects applies color-interpolation-filters to in2 only.
				// The displaced source image in1 remains in its existing color space.
				displacementMap, releaseMap, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(displacementMap, in2, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseMap != nil { releaseMap() }
				return err
			}
			displacementMapRGBA(out, in1, displacementMap, scale, xChannel, yChannel)
			if releaseMap != nil { releaseMap() }
		case "feDropShadow":
			dx, e := parseFilterNumber(p.attrs["dx"], 2)
			if e != nil { return e }
			dy, e := parseFilterNumber(p.attrs["dy"], 2)
			if e != nil { return e }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG feDropShadow offset exceeds viewport limit")
			}
			sx, sy, e := parseFilterDeviation(p.attrs["stdDeviation"])
			if e != nil { return e }
			if sx > 64 || sy > 64 { return fmt.Errorf("SVG feDropShadow blur deviation exceeds limit") }
			floodColor := nodeProperty(p, "flood-color")
			if strings.TrimSpace(floodColor) == "" { floodColor = "black" }
			parsedColor := computedSVGFilterFloodColor(p)
			if parsedColor == nil { return fmt.Errorf("invalid SVG feDropShadow flood-color") }
			floodOpacity, e := parseFilterAlphaValue(nodeProperty(p, "flood-opacity"), 1)
			if e != nil { return e }
			if floodOpacity < 0 || floodOpacity > 1 { return fmt.Errorf("SVG feDropShadow flood-opacity must be between 0 and 1") }
			shadowColor := color.NRGBAModel.Convert(parsedColor).(color.NRGBA)
			shadowColor.A = filterByte(float64(shadowColor.A) * floodOpacity)
			out, release, err = allocatePrimitiveSurface()
			if err != nil { return err }
			alphaReleaseIndex := len(auxiliaryReleases)
			alphaSurface, releaseAlpha, e := allocateAuxiliarySurface()
			if e != nil { release(); return e }
			for y := in1.Bounds().Min.Y; y < in1.Bounds().Max.Y; y++ {
				for x := in1.Bounds().Min.X; x < in1.Bounds().Max.X; x++ {
					si, di := in1.PixOffset(x, y), alphaSurface.PixOffset(x, y)
					alphaSurface.Pix[di+3] = in1.Pix[si+3]
				}
			}
			if sx == 0 && sy == 0 {
				copyFilterSurface(out, alphaSurface)
			} else if sx == 0 || sy == 0 {
				gaussianBlurRGBAOneAxis(out, alphaSurface, sx, sy)
			} else {
				blurTmp, releaseBlurTmp, blurErr := allocateAuxiliarySurface()
				if blurErr != nil { releaseAlpha(); release(); return blurErr }
				gaussianBlurRGBA(out, blurTmp, alphaSurface, sx, sy)
				releaseBlurTmp()
			}
			// offsetRGBAFloat writes all destination pixels, including transparent
			// samples, so clearing this full surface first is redundant.
			offsetRGBAFloat(alphaSurface, out, dx, dy)
			// The blurred surface is no longer needed after offsetting. Promote
			// the offset surface to the primitive output instead of copying every
			// pixel back into the original allocation.
			oldRelease := release
			out, release = alphaSurface, releaseAlpha
			// The auxiliary alpha surface becomes the primitive output. Remove
			// its callback from the auxiliary cleanup list and transfer ownership
			// to the primitive's pending/output release path.
			auxiliaryReleases = append(auxiliaryReleases[:alphaReleaseIndex], auxiliaryReleases[alphaReleaseIndex+1:]...)
			pendingRelease = releaseAlpha
			oldRelease()
			for y := out.Bounds().Min.Y; y < out.Bounds().Max.Y; y++ {
				for x := out.Bounds().Min.X; x < out.Bounds().Max.X; x++ {
					i := out.PixOffset(x, y)
					a := float64(out.Pix[i+3]) / 255 * float64(shadowColor.A) / 255
					out.Pix[i] = filterByte(float64(shadowColor.R) * a)
					out.Pix[i+1] = filterByte(float64(shadowColor.G) * a)
					out.Pix[i+2] = filterByte(float64(shadowColor.B) * a)
					out.Pix[i+3] = filterByte(a * 255)
				}
			}
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { release(); return e }
			if colorSpace == "linearRGB" {
				// Drop-shadow compositing is performed in the primitive's filter
				// color space, just like the other color-sensitive filter ops.
				sourceLinear, releaseSourceLinear, linearErr := allocateAuxiliarySurface()
				if linearErr != nil { release(); return linearErr }
				convertFilterSurfaceColorSpace(out, out, true)
				convertFilterSurfaceColorSpace(sourceLinear, in1, true)
				mergeFilterSurface(out, sourceLinear)
				convertFilterSurfaceColorSpace(out, out, false)
				releaseSourceLinear()
			} else {
				mergeFilterSurface(out, in1)
			}
		case "feTurbulence":
			cfg, e := parseTurbulence(p, dst.Bounds())
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			out, release, err = allocatePrimitiveSurface(); if err != nil { return err }
			cfg.stitch = strings.TrimSpace(p.attrs["stitchTiles"]) == "stitch"
			cfg.tile = primitiveRegion
			renderTurbulence(out, cfg)
			if colorSpace == "linearRGB" {
				// Turbulence channel values are generated in the primitive's
				// interpolation space; convert linearRGB output to the renderer's
				// sRGB storage representation before exposing the result.
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feConvolveMatrix":
			kernel, columns, rows, divisor, bias, targetX, targetY, edgeMode, preserveAlpha, e := parseConvolveMatrix(p)
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			convolveInput := in1
			var releaseInput func()
			if colorSpace == "linearRGB" {
				convolveInput, releaseInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(convolveInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseInput != nil { releaseInput() }
				return err
			}
			unitX, unitY, hasUnitLength, unitErr := parseConvolveKernelUnitLength(p)
			if unitErr != nil {
				release()
				if releaseInput != nil { releaseInput() }
				return unitErr
			}
			if hasUnitLength {
				unitMatrix, matrixErr := convolvePrimitiveUnitMatrix(n, filter, m, ids)
				if matrixErr != nil {
					release()
					if releaseInput != nil { releaseInput() }
					return matrixErr
				}
				stepX := matrix{a: unitMatrix.a * unitX, b: unitMatrix.b * unitX}
				stepY := matrix{a: unitMatrix.c * unitY, b: unitMatrix.d * unitY}
				if !stepX.finite() || !stepY.finite() {
					release()
					if releaseInput != nil { releaseInput() }
					return fmt.Errorf("non-finite SVG feConvolveMatrix kernelUnitLength transform")
				}
				convolveMatrixRGBAWithUnitLength(out, convolveInput, kernel, columns, rows, divisor, bias, targetX, targetY, edgeMode, preserveAlpha, stepX, stepY)
			} else {
				convolveMatrixRGBA(out, convolveInput, kernel, columns, rows, divisor, bias, targetX, targetY, edgeMode, preserveAlpha)
			}
			if releaseInput != nil {
				releaseInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feMorphology":
			radiusX, radiusY, e := parseFilterDeviation(p.attrs["radius"])
			if e != nil { return e }
			if radiusX > 32 || radiusY > 32 { return fmt.Errorf("SVG filter morphology radius exceeds limit") }
			operator := strings.TrimSpace(p.attrs["operator"])
			if operator == "" { operator = "erode" }
			if operator != "erode" && operator != "dilate" { return fmt.Errorf("unsupported SVG feMorphology operator %q", operator) }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			rx, ry := int(math.Ceil(radiusX)), int(math.Ceil(radiusY))
			morphologyInput := in1
			var releaseInput func()
			if colorSpace == "linearRGB" && (rx != 0 || ry != 0) {
				morphologyInput, releaseInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(morphologyInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseInput != nil { releaseInput() }
				return err
			}
			if rx == 0 && ry == 0 {
				copyFilterSurface(out, morphologyInput)
			} else if rx == 0 || ry == 0 {
				morphologyRGBAOneAxis(out, morphologyInput, max(rx, ry), rx != 0, operator == "dilate")
			} else {
				tmp, releaseTmp, allocErr := allocateAuxiliarySurface()
				if allocErr != nil {
					release()
					if releaseInput != nil { releaseInput() }
					return allocErr
				}
				morphologyRGBA(out, tmp, morphologyInput, rx, ry, operator == "dilate")
				releaseTmp()
			}
			if releaseInput != nil {
				releaseInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feOffset":
			dx, e := parseFilterNumber(p.attrs["dx"], 0)
			if e != nil { return e }
			dy, e := parseFilterNumber(p.attrs["dy"], 0)
			if e != nil { return e }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG filter offset exceeds viewport limit")
			}
			// color-interpolation-filters does not affect feOffset. In
			// particular, fractional sampling must not be gamma-converted:
			// offset is a geometric resampling operation, not a color operation.
			out, release, err = allocatePrimitiveSurface()
			if err != nil { return err }
			offsetRGBAFloat(out, in1, dx, dy)
		case "feFlood":
			raw:=nodeProperty(p,"flood-color");if strings.TrimSpace(raw)==""{raw="black"}
			col:=computedSVGFilterFloodColor(p);if col==nil{return fmt.Errorf("invalid SVG feFlood flood-color")}
			alpha,e:=parseFilterAlphaValue(nodeProperty(p,"flood-opacity"),1);if e!=nil{return e}
			alpha=math.Max(0,math.Min(1,alpha))
			out,release,err=allocatePrimitiveSurface();if err!=nil{return err}
			nrgba:=color.NRGBAModel.Convert(col).(color.NRGBA);nrgba.A=uint8(math.Round(float64(nrgba.A)*alpha))
			for y:=out.Bounds().Min.Y;y<out.Bounds().Max.Y;y++{for x:=out.Bounds().Min.X;x<out.Bounds().Max.X;x++{blend(out,x,y,nrgba)}}
		case "feBlend":
			in2 := current
			if strings.TrimSpace(p.attrs["in2"]) != "" {
				in2, err = lookup(p.attrs["in2"])
				if err != nil { return err }
			}
			mode := strings.TrimSpace(p.attrs["mode"])
			if mode == "" { mode = "normal" }
			if mode != "normal" && mode != "multiply" && mode != "screen" && mode != "darken" && mode != "lighten" &&
				mode != "color-dodge" && mode != "color-burn" && mode != "hard-light" && mode != "soft-light" &&
				mode != "difference" && mode != "exclusion" && mode != "overlay" && mode != "hue" && mode != "saturation" &&
				mode != "color" && mode != "luminosity" {
				return fmt.Errorf("unsupported SVG feBlend mode %q", mode)			}
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			blendA, blendB := in1, in2
			var releaseA, releaseB func()
			if colorSpace == "linearRGB" {
				blendA, releaseA, e = allocateAuxiliarySurface()
				if e != nil { return e }
				blendB, releaseB, e = allocateAuxiliarySurface()
				if e != nil { releaseA(); return e }
				convertFilterSurfaceColorSpace(blendA, in1, true)
				convertFilterSurfaceColorSpace(blendB, in2, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseA != nil { releaseA() }
				if releaseB != nil { releaseB() }
				return err
			}
			if p.attrs["no-composite"] == "no-composite" {
				blendFilterSurfacesNoComposite(out, blendA, blendB, mode)
			} else {
				blendFilterSurfaces(out, blendA, blendB, mode)
			}
			if releaseA != nil {
				releaseA()
				releaseB()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feComposite":
			in2 := current
			if strings.TrimSpace(p.attrs["in2"]) != "" {
				in2, err = lookup(p.attrs["in2"])
				if err != nil { return err }
			}
			op:=strings.TrimSpace(p.attrs["operator"]);if op==""{op="over"}
			if op!="over"&&op!="in"&&op!="out"&&op!="atop"&&op!="xor"&&op!="lighter"&&op!="arithmetic"{return fmt.Errorf("unsupported SVG feComposite operator %q",op)}
			ks:=[4]float64{}
			if op=="arithmetic"{for i,key:=range []string{"k1","k2","k3","k4"}{ks[i],e=parseCompositeCoefficient(p.attrs[key]);if e!=nil{return e}}}
			compositeA,compositeB:=in1,in2
			var releaseA,releaseB func()
			colorSpace,e:=filterColorInterpolation(p, filter, inheritedInterpolation);if e!=nil{return e}
			// Porter-Duff operators combine premultiplied color channels just
			// like arithmetic compositing. Convert both inputs to the selected
			// interpolation space before applying any feComposite operator.
			if colorSpace=="linearRGB" {
				compositeA,releaseA,e=allocateAuxiliarySurface();if e!=nil{return e}
				compositeB,releaseB,e=allocateAuxiliarySurface();if e!=nil{releaseA();return e}
				convertFilterSurfaceColorSpace(compositeA,in1,true)
				convertFilterSurfaceColorSpace(compositeB,in2,true)
			}
			out,release,err=allocatePrimitiveSurface()
			if err!=nil {if releaseA!=nil{releaseA()};if releaseB!=nil{releaseB()};return err}
			compositeFilterSurfaces(out,compositeA,compositeB,op,ks)
			if releaseA!=nil {
				releaseA();releaseB()
				convertFilterSurfaceColorSpace(out,out,false)
			}
		case "feSpecularLighting":
			parameters, parseErr := parseSVGFilterLighting(p)
			if parseErr != nil { return parseErr }
			if colorErr := resolveSVGFilterLightingColor(p, &parameters); colorErr != nil { return colorErr }
			colorSpace, colorErr := filterColorInterpolation(p, filter, inheritedInterpolation)
			if colorErr != nil { return colorErr }
			out, release, err = allocatePrimitiveSurface()
			if err != nil { return err }
			snapshot, _, snapshotErr := allocateAuxiliarySurface()
			if snapshotErr != nil {
				release()
				return snapshotErr
			}
			copyFilterSurface(snapshot, in1)
			if err = renderSVGFilterSpecularLightingInternal(out, snapshot, parameters, m, colorSpace, false); err != nil {
				release()
				return err
			}
		case "feDiffuseLighting":
			parameters, parseErr := parseSVGFilterLighting(p)
			if parseErr != nil { return parseErr }
			if colorErr := resolveSVGFilterLightingColor(p, &parameters); colorErr != nil { return colorErr }
			colorSpace, colorErr := filterColorInterpolation(p, filter, inheritedInterpolation)
			if colorErr != nil { return colorErr }
			out, release, err = allocatePrimitiveSurface()
			if err != nil { return err }
			snapshot, _, snapshotErr := allocateAuxiliarySurface()
			if snapshotErr != nil {
				release()
				return snapshotErr
			}
			copyFilterSurface(snapshot, in1)
			if err = renderSVGFilterDiffuseLightingInternal(out, snapshot, parameters, m, colorSpace, false); err != nil {
				release()
				return err
			}
		case "feMerge":
			colorSpace, colorErr := filterColorInterpolation(p, filter, inheritedInterpolation)
			if colorErr != nil { return colorErr }
			out,release,err=allocatePrimitiveSurface();if err!=nil{return err}
			var mergeInputScratch *image.RGBA
			if colorSpace == "linearRGB" {
				mergeInputScratch, _, err = allocateAuxiliarySurface()
				if err != nil {
					release()
					return err
				}
			}
			mergeNodes:=0
			for _,child:=range p.children {
				if isSVGFilterInertChildElement(child.name) { continue }
				if child.name!="feMergeNode"{release();return fmt.Errorf("%w: feMerge child %s",ErrUnsupportedElement,child.name)}
				mergeNodes++;if mergeNodes>32{release();return ErrDocumentTooComplex}
				input:=current
				if strings.TrimSpace(child.attrs["in"])!="" {input,err=lookup(child.attrs["in"]);if err!=nil{release();return err}}
				if mergeInputScratch != nil {
					convertFilterSurfaceColorSpace(mergeInputScratch, input, true)
					input = mergeInputScratch
				}
				mergeFilterSurface(out,input)
			}
			if mergeNodes==0{release();return fmt.Errorf("SVG feMerge requires at least one feMergeNode")}
			if mergeInputScratch != nil {
				convertFilterSurfaceColorSpace(out, out, false)
			}
		default:
			return fmt.Errorf("%w: filter primitive %s",ErrUnsupportedElement,p.name)
		}
 		clipFilterSurface(out, primitiveRegion)
			surfaces++;releases=append(releases,release);pendingRelease=nil;current=out
			currentRegion = primitiveRegion
			if name:=strings.TrimSpace(p.attrs["result"]);name!=""{results[name]=out;resultRegions[name]=primitiveRegion}
			return nil
		}()
		if primitiveErr != nil { return primitiveErr }
	}
	// The viewport transform is constant for the whole filter surface. Build
	// its inverse once rather than recomputing a matrix determinant per pixel.
	var clipInverse affineInverse
	clipInverseOK := !nestedViewportClip
	if nestedViewportClip {
		clipInverse, clipInverseOK = newAffineInverse(clipTransform)
	}
	for y:=region.Min.Y;y<region.Max.Y;y++{for x:=region.Min.X;x<region.Max.X;x++{
		if nestedViewportClip {
			if !clipInverseOK { continue }
			ux, uy, ok := clipInverse.point(clipTransform, float64(x)+0.5, float64(y)+0.5)
			if !ok || ux < clipX || ux >= clipX+clipWidth || uy < clipY || uy >= clipY+clipHeight { continue }
		}
		i:=current.PixOffset(x,y);a:=current.Pix[i+3];if a==0 || opacity==0{continue}
		outA:=uint8(math.Round(float64(a)*opacity))
		blend(dst,x,y,color.NRGBA{R:uint8(min(255,uint32(current.Pix[i])*255/uint32(a))),G:uint8(min(255,uint32(current.Pix[i+1])*255/uint32(a))),B:uint8(min(255,uint32(current.Pix[i+2])*255/uint32(a))),A:outA})
	}}
	return nil
}


func nestedSVGViewportContains(transform matrix, x, y, width, height, px, py float64) bool {
	inverse, ok := newAffineInverse(transform)
	if !ok { return false }
	ux, uy, ok := inverse.point(transform, px, py)
	return ok && ux >= x && ux < x+width && uy >= y && uy < y+height
}

func svgFilterRegion(viewport image.Rectangle,n,filter *svgNode,m matrix,ids map[string]*svgNode,viewportWidth,viewportHeight float64)(image.Rectangle,error){
 if n == nil { return image.Rectangle{}, fmt.Errorf("SVG filter region requires a target node") }
 if filter == nil { return image.Rectangle{}, fmt.Errorf("SVG filter region requires a filter node") }
 units:=strings.TrimSpace(filter.attrs["filterUnits"]);if units==""{units="objectBoundingBox"};if units!="objectBoundingBox"&&units!="userSpaceOnUse"{return image.Rectangle{},fmt.Errorf("unsupported filterUnits %q",units)}
 // Validate explicit values before geometry can short-circuit an empty target.
 for _, key := range []string{"x","y","width","height"} {
  raw:=strings.TrimSpace(filter.attrs[key]);if raw==""{continue}
  if strings.HasSuffix(raw,"%") { raw=strings.TrimSpace(strings.TrimSuffix(raw,"%"));if raw=="" { return image.Rectangle{},fmt.Errorf("invalid SVG filter number %q",filter.attrs[key]) } }
  if _,err:=parseFilterNumber(raw,0);err!=nil{return image.Rectangle{},err}
 }
 bounds,err:=nodeGeometryBounds(n,ids,make(map[string]bool));if err!=nil{return image.Rectangle{},err}
 if !bounds.valid||bounds.maxX<=bounds.minX||bounds.maxY<=bounds.minY{return image.Rectangle{},nil}
 target:=identity()
 if n.name != "svg" { target,err=nodeTransform(n);if err!=nil{return image.Rectangle{},fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)} }
 width,height:=bounds.maxX-bounds.minX,bounds.maxY-bounds.minY
 base,composeErr:=multiplyFiniteMatrices(m,target);if composeErr!=nil{return image.Rectangle{},fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}
 if units=="objectBoundingBox"{base,composeErr=multiplyFiniteMatrices(base,matrix{a:width,d:height,e:bounds.minX,f:bounds.minY});if composeErr!=nil{return image.Rectangle{},fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}}
 // Percentages in userSpaceOnUse are based on the active viewport's
 // viewBox extents. The viewBox transform accounts for its minimum values;
 // they must not be added to percentage-derived x/y coordinates.
 // objectBoundingBox percentages remain relative to the target geometry.
 percentWidth, percentHeight := width, height
 if units == "userSpaceOnUse" {
  percentWidth, percentHeight = viewportWidth, viewportHeight
 }
 value := func(key string, fallback, axis float64) (float64, error) {
  raw := strings.TrimSpace(filter.attrs[key])
  if raw == "" { return fallback, nil }
  if strings.HasSuffix(raw, "%") {
   v, err := parseFilterNumber(strings.TrimSpace(strings.TrimSuffix(raw, "%")), 0)
   if err != nil { return 0, err }
   return v / 100 * axis, nil
  }
  return parseFilterNumber(raw, 0)
 }
 xFallback, yFallback := -0.1*width, -0.1*height
 wFallback, hFallback := 1.2*width, 1.2*height
 if units == "userSpaceOnUse" {
  xFallback, yFallback = -0.1*viewportWidth, -0.1*viewportHeight
  wFallback, hFallback = 1.2*viewportWidth, 1.2*viewportHeight
 }
 x, err := value("x", xFallback, percentWidth)
 if err != nil { return image.Rectangle{}, err }
 y, err := value("y", yFallback, percentHeight)
 if err != nil { return image.Rectangle{}, err }
 w, err := value("width", wFallback, percentWidth)
 if err != nil { return image.Rectangle{}, err }
 h, err := value("height", hFallback, percentHeight)
 if err != nil { return image.Rectangle{}, err }
 if w<=0||h<=0{return image.Rectangle{},nil}
 b,valid:=transformedFilterBounds(base,x,y,w,h);if !valid{return image.Rectangle{},fmt.Errorf("non-finite SVG filter region")};minX:=math.Max(float64(viewport.Min.X),b.minX);minY:=math.Max(float64(viewport.Min.Y),b.minY);maxX:=math.Min(float64(viewport.Max.X),b.maxX);maxY:=math.Min(float64(viewport.Max.Y),b.maxY)
 if maxX<=minX||maxY<=minY{return image.Rectangle{},nil};return image.Rect(int(math.Floor(minX)),int(math.Floor(minY)),int(math.Ceil(maxX)),int(math.Ceil(maxY))).Intersect(viewport),nil
}
func transformedFilterBounds(base matrix, x, y, width, height float64) (floatBounds, bool) {
	var bounds floatBounds
	right, bottom := x+width, y+height
	if !base.finite() || !finiteMatrixValue(x) || !finiteMatrixValue(y) ||
		!finiteMatrixValue(width) || !finiteMatrixValue(height) ||
		!finiteMatrixValue(right) || !finiteMatrixValue(bottom) {
		return bounds, false
	}
	for _, point := range [][2]float64{{x, y}, {right, y}, {right, bottom}, {x, bottom}} {
		px, py := base.point(point[0], point[1])
		if !finiteMatrixValue(px) || !finiteMatrixValue(py) {
			return floatBounds{}, false
		}
		bounds.addPoint(px, py)
	}
	return bounds, bounds.valid
}


// filterPrimitiveInputRegion returns the default subregion for a primitive
// from the subregions of its inputs. Standard inputs and input-independent
// primitives use the complete filter region; feTile also defaults to it.
func filterPrimitiveInputRegion(primitive *svgNode, current image.Rectangle, filterRegion image.Rectangle, named map[string]image.Rectangle) image.Rectangle {
	if primitive == nil {
		return filterRegion
	}
	switch primitive.name {
	case "feFlood", "feImage", "feTurbulence", "feTile":
		return filterRegion
	}
	inputs := make([]string, 0, 3)
	addInput := func(raw string) {
		name := strings.TrimSpace(raw)
		if name == "" {
			return
		}
		inputs = append(inputs, name)
	}
	addInput(primitive.attrs["in"])
	// Only these primitives consume in2. Do not let an irrelevant in2
	// attribute on a single-input primitive widen its default subregion.
	twoInput := primitive.name == "feBlend" || primitive.name == "feComposite" || primitive.name == "feDisplacementMap"
	if twoInput {
		addInput(primitive.attrs["in2"])
		// An omitted in defaults to the current previous-primitive result.
		if strings.TrimSpace(primitive.attrs["in"]) == "" || strings.TrimSpace(primitive.attrs["in2"]) == "" {
			inputs = append(inputs, "CURRENT")
		}
	}
	if primitive.name == "feMerge" {
		inputs = inputs[:0]
		for _, child := range primitive.children {
			if child.name == "feMergeNode" {
				if strings.TrimSpace(child.attrs["in"]) == "" {
					inputs = append(inputs, "CURRENT")
				} else {
					addInput(child.attrs["in"])
				}
			}
		}
	}
	if len(inputs) == 0 {
		return current
	}
	var union image.Rectangle
	resolvedInput := false
	for _, name := range inputs {
		var subregion image.Rectangle
		switch name {
		case "CURRENT":
			subregion = current
		case "SourceGraphic", "SourceAlpha", "BackgroundImage", "BackgroundAlpha", "FillPaint", "StrokePaint":
			subregion = filterRegion
		default:
			value, ok := named[name]
			if !ok {
				// Match lookup(): unresolved and forward result references use CURRENT.
				subregion = current
			} else {
				// A defined empty result remains empty; it is not a missing result.
				subregion = value
			}
		}
		if !resolvedInput {
			union = subregion
			resolvedInput = true
		} else {
			union = union.Union(subregion)
		}
	}
	// An explicitly referenced empty named-result subregion is meaningful:
	// do not silently widen it to the previous primitive's current region.
	if !resolvedInput {
		return current
	}
	return union.Intersect(filterRegion)
}

// svgFilterPrimitiveRegion resolves an explicit primitive subregion. The
// renderer keeps full-size intermediate surfaces for predictable memory
// accounting, then clears pixels outside this bounded rectangle.
// filterPrimitiveDefaultBounds maps a device-space input subregion back into
// the primitive coordinate system. Transforming all four corners is required// because rotation and skew turn an axis-aligned device rectangle into a
// non-axis-aligned quadrilateral.
func filterPrimitiveDefaultBounds(region image.Rectangle, transform matrix) (floatBounds, error) {
	var bounds floatBounds
	if region.Empty() {
		return bounds, nil
	}
	inverse, ok := newAffineInverse(transform)
	if !ok {
		return bounds, fmt.Errorf("cannot map filter input subregion through a non-invertible primitive transform")
	}
	for _, point := range [][2]float64{
		{float64(region.Min.X), float64(region.Min.Y)},
		{float64(region.Max.X), float64(region.Min.Y)},
		{float64(region.Max.X), float64(region.Max.Y)},
		{float64(region.Min.X), float64(region.Max.Y)},
	} {
		x, y, valid := inverse.point(transform, point[0], point[1])
		if !valid {
			return floatBounds{}, fmt.Errorf("non-finite filter input subregion inverse transform")
		}
		bounds.addPoint(x, y)
	}
	if !bounds.valid {
		return floatBounds{}, fmt.Errorf("invalid filter input subregion bounds")
	}
	return bounds, nil
}

func svgFilterPrimitiveRegion(viewport, filterRegion, defaultRegion image.Rectangle, target, filter, primitive *svgNode, m matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64) (image.Rectangle, error) {
	if target == nil {
		return image.Rectangle{}, fmt.Errorf("SVG filter primitive region requires a target node")
	}
	if filter == nil {
		return image.Rectangle{}, fmt.Errorf("SVG filter primitive region requires a filter node")
	}
	if primitive == nil {
		return image.Rectangle{}, fmt.Errorf("SVG filter primitive region requires a primitive node")
	}
	// Validate filter-level units even when clipping leaves no pixels to draw.
	units := strings.TrimSpace(filter.attrs["primitiveUnits"])
	if units == "" {
		units = "userSpaceOnUse"
	}
	if units != "userSpaceOnUse" && units != "objectBoundingBox" {
		return image.Rectangle{}, fmt.Errorf("unsupported primitiveUnits %q", units)
	}
	// Validate explicit primitive-region numbers before empty clipping or
	// geometry can short-circuit the calculation. Percentages are parsed
	// here without resolving their axis-dependent values.
	for _, key := range []string{"x", "y", "width", "height"} {
		raw := strings.TrimSpace(primitive.attrs[key])
		if raw == "" {
			continue
		}
		if strings.HasSuffix(raw, "%") {
			raw = strings.TrimSpace(strings.TrimSuffix(raw, "%"))
			if raw == "" {
				return image.Rectangle{}, fmt.Errorf("invalid SVG filter number %q", primitive.attrs[key])
			}
		}
		if _, err := parseFilterNumber(raw, 0); err != nil {
			return image.Rectangle{}, err
		}
	}
	// Keep all subsequent floating-point-to-integer conversions bounded by the
	// actual destination. Callers normally pass an already-clipped filter
	// region, but intersect here as a defensive invariant for direct callers
	// and future filter-region implementations.
	filterRegion = filterRegion.Intersect(viewport)
	if filterRegion.Empty() {
		return image.Rectangle{}, nil
	}
	if strings.TrimSpace(primitive.attrs["x"]) == "" && strings.TrimSpace(primitive.attrs["y"]) == "" && strings.TrimSpace(primitive.attrs["width"]) == "" && strings.TrimSpace(primitive.attrs["height"]) == "" {
		return defaultRegion.Intersect(filterRegion).Intersect(viewport), nil
	}
	bounds, err := nodeGeometryBounds(target, ids, make(map[string]bool))
	if err != nil { return image.Rectangle{}, err }
	if !bounds.valid || bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY { return image.Rectangle{}, nil }
	targetTransform, err := nodeTransform(target)
	if err != nil { return image.Rectangle{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err) }
	base, composeErr := multiplyFiniteMatrices(m, targetTransform)
	if composeErr != nil {
		return image.Rectangle{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, composeErr)
	}
	if units == "objectBoundingBox" {
		base, composeErr = multiplyFiniteMatrices(base, matrix{a: bounds.maxX-bounds.minX, d: bounds.maxY-bounds.minY, e: bounds.minX, f: bounds.minY})
		if composeErr != nil {
			return image.Rectangle{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, composeErr)
		}
	}
	width, height := bounds.maxX-bounds.minX, bounds.maxY-bounds.minY
	percentWidth, percentHeight := width, height
	if units == "userSpaceOnUse" {
		percentWidth, percentHeight = viewportWidth, viewportHeight
	}
	value := func(key string, fallback, axis float64) (float64, error) {
		raw := strings.TrimSpace(primitive.attrs[key])
		if raw == "" { return fallback, nil }
		if strings.HasSuffix(raw, "%") {
			v, e := parseFilterNumber(strings.TrimSpace(strings.TrimSuffix(raw, "%")), 0)
			if e != nil { return 0, e }
			if units == "objectBoundingBox" { return v / 100, nil }
			// userSpaceOnUse percentages are resolved from the active
			// viewport extent. The viewBox transform handles its origin;
			// do not add the target bounds minimum to x/y.
			return v * axis / 100, nil
		}
		return parseFilterNumber(raw, 0)
	}
	// Omitted components inherit the input subregion, expressed in the
	// primitive coordinate system. The input rectangle is device-space; map
	// its four corners through the inverse target/viewport (and optional
	// objectBoundingBox) transform before applying per-component defaults.
	var defaultBounds floatBounds
	needsInputDefaults := false
	for _, key := range []string{"x", "y", "width", "height"} {
		if strings.TrimSpace(primitive.attrs[key]) == "" {
			needsInputDefaults = true
			break
		}
	}
	if needsInputDefaults {
		var inverseErr error
		defaultBounds, inverseErr = filterPrimitiveDefaultBounds(defaultRegion.Intersect(filterRegion), base)
		if inverseErr != nil {
			return image.Rectangle{}, inverseErr
		}
	}
	// base includes the target object-box mapping for objectBoundingBox, so
	// these inverse-mapped defaults are normalized coordinates in that mode.
	xFallback, yFallback := defaultBounds.minX, defaultBounds.minY
	wFallback, hFallback := defaultBounds.maxX-defaultBounds.minX, defaultBounds.maxY-defaultBounds.minY
	x, e := value("x", xFallback, percentWidth); if e != nil { return image.Rectangle{}, e }
	y, e := value("y", yFallback, percentHeight); if e != nil { return image.Rectangle{}, e }
	w, e := value("width", wFallback, percentWidth); if e != nil { return image.Rectangle{}, e }
	h, e := value("height", hFallback, percentHeight); if e != nil { return image.Rectangle{}, e }
	if w <= 0 || h <= 0 { return image.Rectangle{}, nil }
	b, valid := transformedFilterBounds(base, x, y, w, h)
	if !valid { return image.Rectangle{}, fmt.Errorf("non-finite SVG filter primitive region") }
	minX := math.Max(float64(filterRegion.Min.X), b.minX)
	minY := math.Max(float64(filterRegion.Min.Y), b.minY)
	maxX := math.Min(float64(filterRegion.Max.X), b.maxX)
	maxY := math.Min(float64(filterRegion.Max.Y), b.maxY)
	if maxX <= minX || maxY <= minY { return image.Rectangle{}, nil }
	return image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY))).Intersect(viewport), nil
}


// drawFilterRaster places an embedded raster image into the filter primitive
// subregion. The default preserveAspectRatio behavior is xMidYMid meet.
func rgbaPixelStorageOverlaps(a, b *image.RGBA) bool {
	if a == nil || b == nil || len(a.Pix) == 0 || len(b.Pix) == 0 {
		return false
	}
	aStart := reflect.ValueOf(a.Pix).Pointer()
	bStart := reflect.ValueOf(b.Pix).Pointer()
	aEnd := aStart + uintptr(len(a.Pix))
	bEnd := bStart + uintptr(len(b.Pix))
	return aStart < bEnd && bStart < aEnd
}

func drawFilterRaster(dst *image.RGBA, src image.Image, region image.Rectangle, preserveAspectRatio string) error {
	if dst == nil || src == nil { return fmt.Errorf("SVG feImage requires a raster source and destination") }
	region = region.Intersect(dst.Bounds())
	bounds := src.Bounds()

	fields := strings.Fields(strings.TrimSpace(preserveAspectRatio))
	deferred := len(fields) > 0 && fields[0] == "defer"
	if deferred {
		fields = fields[1:]
		if len(fields) == 0 {
			return fmt.Errorf("SVG feImage preserveAspectRatio defer requires an alignment value")
		}
	}
	align, mode := "xMidYMid", "meet"
	if len(fields) > 0 { align = fields[0] }
	if len(fields) > 1 { mode = fields[1] }
	if len(fields) > 2 { return fmt.Errorf("invalid SVG feImage preserveAspectRatio") }
	if align != "none" && align != "xMinYMin" && align != "xMidYMin" && align != "xMaxYMin" &&
		align != "xMinYMid" && align != "xMidYMid" && align != "xMaxYMid" &&
		align != "xMinYMax" && align != "xMidYMax" && align != "xMaxYMax" { return fmt.Errorf("invalid SVG feImage preserveAspectRatio alignment %q", align) }
	if mode != "meet" && mode != "slice" { return fmt.Errorf("invalid SVG feImage preserveAspectRatio mode %q", mode) }
	// The optional meetOrSlice token is ignored when align is none.

	// Invalid presentation attributes must be rejected even when there is
	// nothing to paint. Avoid alias-copy work and scale calculations for
	// empty inputs only after validating the attribute.
	if region.Empty() || bounds.Empty() { return nil }

	// The destination is cleared before drawing. Preserve the source when
	// the two RGBA images share any backing pixels, including distinct
	// SubImage views of the same allocation.
	if sourceRGBA, ok := src.(*image.RGBA); ok && rgbaPixelStorageOverlaps(sourceRGBA, dst) {
		copyOfSource := image.NewRGBA(bounds)
		draw.Draw(copyOfSource, bounds, sourceRGBA, bounds.Min, draw.Src)
		src = copyOfSource
		bounds = src.Bounds()
	}

	// Validate all arguments before mutating a caller-owned destination.
	// feImage replaces its primitive subregion, leaving uncovered pixels
	// transparent even when the destination surface is reused.
	for y := region.Min.Y; y < region.Max.Y; y++ {
		offset := dst.PixOffset(region.Min.X, y)
		clear(dst.Pix[offset : offset+region.Dx()*4])
	}

	regionW, regionH := float64(region.Dx()), float64(region.Dy())
	sourceW, sourceH := float64(bounds.Dx()), float64(bounds.Dy())
	scaleX, scaleY := regionW/sourceW, regionH/sourceH
	left, top := float64(region.Min.X), float64(region.Min.Y)
	if align != "none" {
		scale := math.Min(scaleX, scaleY)
		if mode == "slice" { scale = math.Max(scaleX, scaleY) }
		scaleX, scaleY = scale, scale
		contentW, contentH := sourceW*scale, sourceH*scale
		if strings.Contains(align, "xMid") { left += (regionW-contentW)/2 } else if strings.Contains(align, "xMax") { left += regionW-contentW }
		if strings.Contains(align, "YMid") { top += (regionH-contentH)/2 } else if strings.Contains(align, "YMax") { top += regionH-contentH }
	}
	contentRight := left + sourceW*scaleX
	contentBottom := top + sourceH*scaleY
	for y := region.Min.Y; y < region.Max.Y; y++ {
		cy := float64(y) + 0.5
		if cy < top || cy >= contentBottom { continue }
		sy := bounds.Min.Y + int((cy-top)/scaleY)
		if sy < bounds.Min.Y { sy = bounds.Min.Y }; if sy >= bounds.Max.Y { sy = bounds.Max.Y-1 }		for x := region.Min.X; x < region.Max.X; x++ {
			cx := float64(x) + 0.5
			if cx < left || cx >= contentRight { continue }
			sx := bounds.Min.X + int((cx-left)/scaleX)
			if sx < bounds.Min.X { sx = bounds.Min.X }; if sx >= bounds.Max.X { sx = bounds.Max.X-1 }
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return nil
}

func clipFilterSurface(surface *image.RGBA, region image.Rectangle) {
	if surface == nil {
		return
	}
	bounds := surface.Bounds()
	region = region.Intersect(bounds)
	if region == bounds {
		return
	}
	rowBytes := bounds.Dx() * 4
	if region.Empty() {
		// Pix may share a larger backing buffer when surface is a SubImage.		// Clear only the rows covered by this image view.
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			row := surface.PixOffset(bounds.Min.X, y)
			clear(surface.Pix[row : row+rowBytes])
		}
		return
	}
	leftBytes := (region.Min.X - bounds.Min.X) * 4
	rightStart := (region.Max.X - bounds.Min.X) * 4
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		row := surface.PixOffset(bounds.Min.X, y)
		if y < region.Min.Y || y >= region.Max.Y {
			clear(surface.Pix[row : row+rowBytes])
			continue
		}
		if leftBytes > 0 {
			clear(surface.Pix[row : row+leftBytes])
		}
		if rightStart < rowBytes {
			clear(surface.Pix[row+rightStart : row+rowBytes])
		}
	}
}






type turbulenceConfig struct { frequencyX,frequencyY float64; octaves int; seed int64; fractal, stitch bool; tile image.Rectangle }



const maxFilterImageDataBytes = 8 << 20
const maxFilterImagePixels = 16 << 20


func validateFilterImageReferenceCycles(filter *svgNode, ids map[string]*svgNode) error {
	visiting := make(map[string]bool)
	visited := make(map[string]bool)
	activeUse := make(map[string]bool)
	var visitID func(string) error
	var scan func(*svgNode) error
	visitID = func(id string) error {
		if visiting[id] {
			return fmt.Errorf("cyclic SVG feImage reference %q", "#"+id)
		}
		if visited[id] { return nil }
		if len(visiting)+len(activeUse) >= maxSVGReferenceDepth { return ErrDocumentTooComplex }
		target := ids[id]
		if target == nil { return fmt.Errorf("unresolved SVG feImage reference %q", "#"+id) }
		visiting[id] = true
		if err := scan(target); err != nil { return err }
		delete(visiting, id)
		visited[id] = true
		return nil
	}
	scan = func(node *svgNode) error {
		if node == nil || strings.EqualFold(strings.TrimSpace(nodeProperty(node, "display")), "none") { return nil }
		switch node.name {
		case "defs", "metadata", "title", "desc":
			return nil
		}
		if node.name == "feImage" || node.name == "use" {
			href := filterImageHref(node.attrs)
			if id, validFragment := svgSameDocumentFragmentID(href); validFragment {
				if node.name == "feImage" {
					if err := visitID(id); err != nil { return err }
				} else if target := ids[id]; target != nil && !activeUse[id] {
					if len(visiting)+len(activeUse) >= maxSVGReferenceDepth { return ErrDocumentTooComplex }
					activeUse[id] = true
					err := scan(target)
					delete(activeUse, id)
					if err != nil { return err }
				}
			}
		}
		for _, child := range node.children {
			if err := scan(child); err != nil { return err }
		}
		return nil
	}
	return scan(filter)
}

func inspectFilterImageDataURI(uri string) ([]byte, image.Config, error) {
	// Percent-encoded binary data can expand to three bytes per source byte.
	// Bound the complete URI before allocating the decoded payload.
	if len(uri) > maxFilterImageDataBytes*3+128 {
		return nil, image.Config{}, fmt.Errorf("SVG feImage data URI exceeds encoded size limit")
	}
	comma := strings.IndexByte(uri, ',')
	if comma < 0 {
		return nil, image.Config{}, fmt.Errorf("invalid SVG feImage data URI")
	}
	header := strings.ToLower(uri[:comma])
	if !strings.HasPrefix(header, "data:") {
		return nil, image.Config{}, fmt.Errorf("invalid SVG feImage data URI")
	}
	base64Encoded := strings.HasSuffix(header, ";base64")
	mediaTypeHeader := strings.TrimPrefix(strings.TrimSuffix(header, ";base64"), "data:")
	mediaType, _, mediaTypeErr := mime.ParseMediaType(mediaTypeHeader)
	if mediaTypeErr != nil {
		return nil, image.Config{}, fmt.Errorf("invalid SVG feImage data MIME type: %w", mediaTypeErr)
	}
	if mediaType != "image/png" && mediaType != "image/jpeg" && mediaType != "image/gif" {
		return nil, image.Config{}, fmt.Errorf("unsupported SVG feImage data MIME type %q", mediaType)
	}
	payload := uri[comma+1:]
	var data []byte
	var err error
	if base64Encoded {
		if len(payload) > base64.StdEncoding.EncodedLen(maxFilterImageDataBytes)+4 {
			return nil, image.Config{}, fmt.Errorf("SVG feImage data URI exceeds encoded size limit")
		}
		data, err = base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return nil, image.Config{}, fmt.Errorf("invalid SVG feImage base64 data: %w", err)
		}
	} else {
		if len(payload) > maxFilterImageDataBytes*3 {
			return nil, image.Config{}, fmt.Errorf("SVG feImage data URI exceeds encoded size limit")
		}
		decoded, decodeErr := url.PathUnescape(payload)
		if decodeErr != nil {
			return nil, image.Config{}, fmt.Errorf("invalid SVG feImage percent-encoded data: %w", decodeErr)
		}
		data = []byte(decoded)
	}
	if len(data) > maxFilterImageDataBytes {
		return nil, image.Config{}, fmt.Errorf("SVG feImage image data exceeds size limit")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, image.Config{}, fmt.Errorf("decode SVG feImage image header: %w", err)
	}
	if format != "png" && format != "jpeg" && format != "gif" {
		return nil, image.Config{}, fmt.Errorf("unsupported SVG feImage image format %q", format)
	}
	if (mediaType == "image/png" && format != "png") || (mediaType == "image/jpeg" && format != "jpeg") || (mediaType == "image/gif" && format != "gif") {
		return nil, image.Config{}, fmt.Errorf("SVG feImage MIME type %q does not match decoded format %q", mediaType, format)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width) > maxFilterImagePixels/int64(cfg.Height) {
		return nil, image.Config{}, fmt.Errorf("SVG feImage image dimensions exceed pixel limit")
	}
	return data, cfg, nil
}

func validateFilterImageDataURI(uri string) error {
	if comma := strings.IndexByte(uri, ','); comma >= 0 {
		header := strings.ToLower(uri[:comma])
		mediaTypeHeader := strings.TrimPrefix(strings.TrimSuffix(header, ";base64"), "data:")
		if mediaType, _, err := mime.ParseMediaType(mediaTypeHeader); err == nil && mediaType == "image/svg+xml" {
			img, release, decodeErr := decodeEmbeddedSVGImage(uri, &temporarySurfaceBudget{}, 1, 1)
			if release != nil { release() }
			if decodeErr != nil { return fmt.Errorf("decode SVG feImage document: %w", decodeErr) }
			if img == nil { return fmt.Errorf("decode SVG feImage document returned no image") }
			return nil
		}
	}
	_, _, err := inspectFilterImageDataURI(uri)
	return err
}

func decodeFilterImageDataURI(uri string, budget *temporarySurfaceBudget) (image.Image, func(), error) {
	return decodeFilterImageDataURIForRegion(uri, budget, 1, 1)
}

// decodeFilterImageDataURIForRegion uses the primitive subregion as the
// fallback viewport for SVG documents that do not declare intrinsic sizing.
func decodeFilterImageDataURIForRegion(uri string, budget *temporarySurfaceBudget, regionWidth, regionHeight int) (image.Image, func(), error) {
	if budget == nil {
		return nil, nil, fmt.Errorf("nil temporary surface budget for SVG feImage")
	}
	if regionWidth <= 0 { regionWidth = 1 }
	if regionHeight <= 0 { regionHeight = 1 }
	if comma := strings.IndexByte(uri, ','); comma >= 0 {
		header := strings.ToLower(uri[:comma])
		mediaTypeHeader := strings.TrimPrefix(strings.TrimSuffix(header, ";base64"), "data:")
		if mediaType, _, err := mime.ParseMediaType(mediaTypeHeader); err == nil && mediaType == "image/svg+xml" {
			img, release, decodeErr := decodeEmbeddedSVGImage(uri, budget, float64(regionWidth), float64(regionHeight))
			if decodeErr != nil { return nil, nil, fmt.Errorf("decode SVG feImage document: %w", decodeErr) }
			return img, release, nil
		}
	}
	data, cfg, err := inspectFilterImageDataURI(uri)
	if err != nil {
		return nil, nil, err
	}
	release, err := budget.reservePixels(int64(cfg.Width) * int64(cfg.Height))
	if err != nil {
		return nil, nil, fmt.Errorf("SVG feImage exceeds temporary pixel budget: %w", err)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		release()
		return nil, nil, fmt.Errorf("decode SVG feImage image: %w", err)
	}
	return img, release, nil
}
// renderFeImageFragment scopes a same-document feImage reference-stack entry
// to the nested render. The allocated surface is retained only on success;
// errors and panics both unwind the reference key and release the surface.
func enterSVGReferenceStack(stack map[string]bool, key string) func() {
	stack[key] = true
	return func() { delete(stack, key) }
}

func renderWithSVGReferenceStack(stack map[string]bool, key string, render func() error) error {
	leave := enterSVGReferenceStack(stack, key)
	defer leave()
	return render()
}

func renderFeImageFragment(out *image.RGBA, region image.Rectangle, useStack map[string]bool, stackKey string, release func(), render func() error) error {
	keepSurface := false
	defer func() {
		if !keepSurface && release != nil {
			release()
		}
	}()
	if err := renderWithSVGReferenceStack(useStack, stackKey, render); err != nil {
		return err
	}
	clipFilterSurface(out, region)
	keepSurface = true
	return nil
}

// filterTileInputRegion resolves the source tile bounds for feTile. Built-in
// filter inputs are scoped to the filter region; named results retain the
// subregion declared by the primitive that produced them.
func filterTileInputRegion(inputName string, currentRegion, filterRegion image.Rectangle, resultRegions map[string]image.Rectangle) image.Rectangle {
	inputName = strings.TrimSpace(inputName)
	if inputName == "" {
		return currentRegion
	}
	switch inputName {
	case "SourceGraphic", "SourceAlpha", "BackgroundImage", "BackgroundAlpha", "FillPaint", "StrokePaint":
		return filterRegion
	default:
		if namedRegion, ok := resultRegions[inputName]; ok {
			return namedRegion
		}
		return currentRegion
	}
}

func tileFilterSurface(dst, src *image.RGBA, sourceRegion image.Rectangle) {
 sourceRegion = sourceRegion.Intersect(src.Bounds())
 if sourceRegion.Empty() {
  for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
   offset := dst.PixOffset(dst.Bounds().Min.X, y)
   clear(dst.Pix[offset:offset+dst.Bounds().Dx()*4])
  }
  return
 }
 tileWidth, tileHeight := sourceRegion.Dx(), sourceRegion.Dy()
 destBounds := dst.Bounds()
 for y := destBounds.Min.Y; y < destBounds.Max.Y; y++ {
  sourceY := sourceRegion.Min.Y + ((y-sourceRegion.Min.Y)%tileHeight+tileHeight)%tileHeight
  x := destBounds.Min.X
  for x < destBounds.Max.X {
   phase := ((x-sourceRegion.Min.X)%tileWidth + tileWidth) % tileWidth
   count := min(tileWidth-phase, destBounds.Max.X-x)
   sourceOffset := src.PixOffset(sourceRegion.Min.X+phase, sourceY)
   destOffset := dst.PixOffset(x, y)
   copy(dst.Pix[destOffset:destOffset+count*4], src.Pix[sourceOffset:sourceOffset+count*4])
   x += count
  }
 }
}

func parseDisplacementMap(node *svgNode,bounds image.Rectangle)(float64,int,int,error){
	scale,err:=parseFilterNumber(node.attrs["scale"],0);if err!=nil{return 0,0,0,err}
	if math.Abs(scale)>float64(max(bounds.Dx(),bounds.Dy()))*4{return 0,0,0,fmt.Errorf("SVG feDisplacementMap scale exceeds viewport limit")}
	channel:=func(key string)(int,error){raw:=strings.TrimSpace(node.attrs[key]);if raw==""{raw="A"};switch raw{case "R":return 0,nil;case "G":return 1,nil;case "B":return 2,nil;case "A":return 3,nil;default:return 0,fmt.Errorf("invalid SVG feDisplacementMap %s %q",key,raw)}}
	x,err:=channel("xChannelSelector");if err!=nil{return 0,0,0,err};y,err:=channel("yChannelSelector");if err!=nil{return 0,0,0,err}
	return scale,x,y,nil
}
func displacementMapRGBA(dst, source, mapImage *image.RGBA, scale float64, xChannel, yChannel int) {
	bounds := dst.Bounds()
	mapBounds := mapImage.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			di := dst.PixOffset(x, y)
			// Filter inputs are transparent outside their image bounds. Their
			// unpremultiplied color channels are therefore zero, not a reason to
			// skip displacement or clear the destination unconditionally.
			var mapR, mapG, mapB, mapA float64
			if image.Pt(x, y).In(mapBounds) {
				mi := mapImage.PixOffset(x, y)
				mapR = float64(mapImage.Pix[mi])
				mapG = float64(mapImage.Pix[mi+1])
				mapB = float64(mapImage.Pix[mi+2])
				mapA = float64(mapImage.Pix[mi+3])
			}
			// image.RGBA stores premultiplied 8-bit channels, while SVG
			// channel selectors operate on unpremultiplied color values.
			// Keep the recovered channels in float64 so low-alpha values
			// such as 1/2 (127.5) are not rounded before displacement math.
			// Alpha itself remains the stored A value for the A selector.
			if mapA != 0 {
				mapR = mapR * 255 / mapA
				mapG = mapG * 255 / mapA
				mapB = mapB * 255 / mapA
			}
			channels := [4]float64{mapR, mapG, mapB, mapA}
			dx := scale * (channels[xChannel]/255 - 0.5)
			dy := scale * (channels[yChannel]/255 - 0.5)
			sampleFilterBilinear(dst, x, y, source, float64(x)+dx, float64(y)+dy)
		}
	}
}

func sampleFilterBilinear(dst *image.RGBA, destX, destY int, src *image.RGBA, x, y float64) {
	bounds := src.Bounds()
	di := dst.PixOffset(destX, destY)
	clear(dst.Pix[di : di+4])

	// Reject non-finite and far-outside coordinates before converting to int.
	// Keep a one-pixel fringe because bilinear interpolation can still sample
	// the edge pixel when the sample point lies just outside the image.
	maxInt := int(^uint(0) >> 1)	minInt := -maxInt - 1
	if math.IsNaN(x) || math.IsNaN(y) || math.IsInf(x, 0) || math.IsInf(y, 0) ||
		x < float64(bounds.Min.X)-1 || x >= float64(bounds.Max.X) ||
		y < float64(bounds.Min.Y)-1 || y >= float64(bounds.Max.Y) ||
		x < float64(minInt)+2048 || x > float64(maxInt)-2048 ||
		y < float64(minInt)+2048 || y > float64(maxInt)-2048 {
		return
	}

	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)
	for channel := 0; channel < 4; channel++ {
		sum := 0.0
		for oy := 0; oy <= 1; oy++ {
			for ox := 0; ox <= 1; ox++ {
				sx, sy := x0+ox, y0+oy
				if !image.Pt(sx, sy).In(bounds) {
					continue
				}
				weight := 1.0
				if ox == 0 {
					weight *= 1 - fx				} else {
					weight *= fx
				}
				if oy == 0 {
					weight *= 1 - fy
				} else {
					weight *= fy
				}
				sum += float64(src.Pix[src.PixOffset(sx, sy)+channel]) * weight
			}
		}
		dst.Pix[di+channel] = filterByte(sum)
	}
}

func parseTurbulenceBaseFrequency(raw string) (float64, float64, error) {
	invalid := func() (float64, float64, error) {
		return 0, 0, fmt.Errorf("invalid SVG feTurbulence baseFrequency")
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, 0, nil
	}
	first, offset, err := parseSVGNumberAt(raw, 0)
	if err != nil {
		return invalid()
	}
	separatorStart := offset
	for offset < len(raw) && isSVGWhitespace(raw[offset]) {
		offset++
	}
	if offset == len(raw) {
		return first, first, nil
	}
	if raw[offset] == ',' {
		offset++
		for offset < len(raw) && isSVGWhitespace(raw[offset]) {
			offset++
		}
		if offset == len(raw) || raw[offset] == ',' {
			return invalid()
		}
	} else if offset == separatorStart && raw[offset] != '+' && raw[offset] != '-' {
		return invalid()
	}
	second, end, err := parseSVGNumberAt(raw, offset)
	if err != nil {
		return invalid()
	}
	for end < len(raw) && isSVGWhitespace(raw[end]) {
		end++
	}
	if end != len(raw) {
		return invalid()
	}
	return first, second, nil
}

func parseTurbulence(node *svgNode, bounds image.Rectangle) (turbulenceConfig, error) {
	fx, fy, err := parseTurbulenceBaseFrequency(node.attrs["baseFrequency"])
	if err != nil {
		return turbulenceConfig{}, err
	}
	if math.IsNaN(fx) || math.IsInf(fx, 0) || math.IsNaN(fy) || math.IsInf(fy, 0) {
		return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence baseFrequency")
	}
	if fx < 0 || fy < 0 {
		return turbulenceConfig{}, fmt.Errorf("negative SVG feTurbulence baseFrequency")
	}
	octaves := 1
	if raw := strings.TrimSpace(node.attrs["numOctaves"]); raw != "" {
		octaves, err = strconv.Atoi(raw)
		if err != nil || octaves < 1 || octaves > 9 {
			return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence numOctaves")
		}
	}
	seed := float64(0)
	if raw := strings.TrimSpace(node.attrs["seed"]); raw != "" {
		seed, err = strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(seed) || math.IsInf(seed, 0) {
			return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence seed")
		}
	}
	typeName := strings.TrimSpace(node.attrs["type"])
	if typeName == "" {
		typeName = "turbulence"
	}
	if typeName != "turbulence" && typeName != "fractalNoise" {
		return turbulenceConfig{}, fmt.Errorf("unsupported SVG feTurbulence type %q", typeName)
	}
	stitch := strings.TrimSpace(node.attrs["stitchTiles"])
	if stitch != "" && stitch != "stitch" && stitch != "noStitch" {
		return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence stitchTiles")
	}
	if bounds.Empty() {
		return turbulenceConfig{}, fmt.Errorf("empty SVG feTurbulence bounds")
	}
	if !turbulenceFrequencyFitsCoordinates(fx, bounds, octaves) ||
		!turbulenceFrequencyFitsCoordinates(fy, bounds, octaves) {
		return turbulenceConfig{}, fmt.Errorf("SVG feTurbulence baseFrequency exceeds safe coordinate range")
	}
	return turbulenceConfig{
		frequencyX: fx,
		frequencyY: fy,
		octaves:    octaves,
		seed:       normalizeTurbulenceSeed(seed),
		fractal:    typeName == "fractalNoise",
	}, nil
}
// turbulenceFrequencyFitsCoordinates prevents float-to-int overflow in the
// lattice lookup while allowing every frequency representable for the active
// image bounds and octave count.
func turbulenceFrequencyFitsCoordinates(frequency float64, bounds image.Rectangle, octaves int) bool {
	if frequency == 0 {
		return true
	}
	maxCoordinate := math.Max(math.Max(math.Abs(float64(bounds.Min.X)), math.Abs(float64(bounds.Max.X-1))),
		math.Max(math.Abs(float64(bounds.Min.Y)), math.Abs(float64(bounds.Max.Y-1))))
	if maxCoordinate < 1 {
		maxCoordinate = 1
	}
	maxInt := float64(int(^uint(0) >> 1))
	maxSafe := (maxInt/4 - turbulencePerlinN) / (maxCoordinate * math.Ldexp(1, octaves-1))
	return frequency <= maxSafe
}

// normalizeTurbulenceSeed applies truncation toward zero and the SVG
// pseudo-random seed normalization without first converting an unbounded
// finite SVG number to int64.
func normalizeTurbulenceSeed(seed float64) int64 {
	seed = math.Trunc(seed)
	if seed <= 0 {
		remainder := math.Mod(seed, float64(turbulenceRandomModulus-1))
		return int64(-remainder + 1)
	}
	if seed > float64(turbulenceRandomModulus-1) {
		return turbulenceRandomModulus - 1
	}
	return int64(seed)
}

const (
	turbulenceRandomModulus int64 = 2147483647
	turbulenceRandomQuotient int64 = 127773
	turbulenceRandomRemainder int64 = 2836
)

// setupTurbulenceSeed applies the SVG Filter Effects seed normalization.
// The seed has already been truncated toward zero by parseTurbulence.
func setupTurbulenceSeed(seed int64) int64 {
	if seed <= 0 {
		seed = -(seed % (turbulenceRandomModulus - 1)) + 1
	}
	if seed > turbulenceRandomModulus-1 {
		seed = turbulenceRandomModulus - 1
	}
	return seed
}

// nextTurbulenceRandom implements the Park-Miller generator using Schrage's
// method, avoiding intermediate integer overflow.
func nextTurbulenceRandom(seed int64) int64 {
	result := 16807*(seed%turbulenceRandomQuotient) - turbulenceRandomRemainder*(seed/turbulenceRandomQuotient)
	if result <= 0 {
		result += turbulenceRandomModulus
	}
	return result
}

const turbulencePerlinN = 0x1000

type turbulenceGradient struct {
	x float64
	y float64
}

type turbulenceNoiseTable struct {
	lattice   [514]int
	gradients [4][514]turbulenceGradient
}

// newTurbulenceNoiseTable follows the SVG Filter Effects initialization
// sequence: four channel gradient tables consume one continuous Park-Miller
// stream, followed by a single shuffled lattice selector.
func newTurbulenceNoiseTable(seed int64) turbulenceNoiseTable {
	var table turbulenceNoiseTable
	state := setupTurbulenceSeed(seed)
	for channel := 0; channel < 4; channel++ {
		for i := 0; i < 256; i++ {
			table.lattice[i] = i
			for {
				state = nextTurbulenceRandom(state)
				gx := float64(state%512-256) / 256
				state = nextTurbulenceRandom(state)
				gy := float64(state%512-256) / 256
				if gx == 0 && gy == 0 {
					continue
				}
				length := math.Hypot(gx, gy)
				if length > 1 {
					continue
				}
				table.gradients[channel][i] = turbulenceGradient{x: gx / length, y: gy / length}
				break
			}
		}
	}
	for i := 255; i > 0; i-- {
		state = nextTurbulenceRandom(state)
		j := int(state % 256)
		table.lattice[i], table.lattice[j] = table.lattice[j], table.lattice[i]
	}
	// The reference table has BSize+2 entries mirrored after the
	// first 256 entries. The two extra source slots are zero-initialized.
	for i := 0; i < 258; i++ {
		table.lattice[256+i] = table.lattice[i]
		for channel := 0; channel < 4; channel++ {
			table.gradients[channel][256+i] = table.gradients[channel][i]
		}
	}
	return table
}

type turbulenceStitchInfo struct {
	width  int
	height int
	wrapX  int
	wrapY  int
}

// turbulenceNoise follows the SVG Filter Effects noise2 lookup. Coordinates
// are offset by PerlinN before integer lattice selection; stitch information
// wraps lattice points at the tile boundary rather than applying modulo to
// pixel coordinates.
func turbulenceNoise(x, y float64, table *turbulenceNoiseTable, channel int, stitch *turbulenceStitchInfo) float64 {
	tx, ty := x+turbulencePerlinN, y+turbulencePerlinN
	bx0, by0 := int(tx), int(ty)
	bx1, by1 := bx0+1, by0+1
	rx0, ry0 := tx-float64(bx0), ty-float64(by0)
	rx1, ry1 := rx0-1, ry0-1

	if stitch != nil {
		if bx0 >= stitch.wrapX {
			bx0 -= stitch.width
		}
		if bx1 >= stitch.wrapX {
			bx1 -= stitch.width
		}
		if by0 >= stitch.wrapY {
			by0 -= stitch.height
		}
		if by1 >= stitch.wrapY {
			by1 -= stitch.height
		}
	}
	bx0 &= 255
	bx1 &= 255
	by0 &= 255
	by1 &= 255

	i := table.lattice[bx0]
	j := table.lattice[bx1]
	b00 := table.lattice[i+by0]
	b10 := table.lattice[j+by0]
	b01 := table.lattice[i+by1]
	b11 := table.lattice[j+by1]
	gradientDot := func(index int, dx, dy float64) float64 {
		g := table.gradients[channel][index]
		return dx*g.x + dy*g.y
	}
	fade := func(t float64) float64 { return t * t * (3 - 2*t) }
	lerp := func(t, a, b float64) float64 { return a + t*(b-a) }
	u := gradientDot(b00, rx0, ry0)
	v := gradientDot(b10, rx1, ry0)
	a := lerp(fade(rx0), u, v)
	u = gradientDot(b01, rx0, ry1)
	v = gradientDot(b11, rx1, ry1)
	b := lerp(fade(rx0), u, v)
	return lerp(fade(ry0), a, b)
}
func stitchedTurbulenceFrequency(frequency float64, extent int) float64 {
	if frequency <= 0 || extent <= 0 {
		return frequency
	}
	cycles := frequency * float64(extent)
	low, high := math.Floor(cycles), math.Ceil(cycles)
	// SVG chooses the candidate requiring the smaller relative frequency
	// change, not the candidate with the smaller absolute cycle difference.
	// A zero low candidate cannot be selected for a positive frequency.
	if low > 0 && frequency/(low/float64(extent)) < (high/float64(extent))/frequency {
		cycles = low
	} else {
		cycles = high
	}
	if cycles < 1 {
		cycles = 1
	}
	return cycles / float64(extent)
}
// turbulenceColorValue applies the SVG feTurbulence output mapping after
// octave accumulation. The octave sum is intentionally not normalized by the
// sum of amplitudes; SVG maps fractal noise from its signed sum and clamps only
// when converting the final channel to an 8-bit value.
func turbulenceColorValue(sum float64, fractal bool) float64 {
	if fractal {
		return sum*0.5 + 0.5
	}
	return sum
}

func renderTurbulence(dst *image.RGBA, cfg turbulenceConfig) {
	bounds := dst.Bounds()
	tile := cfg.tile.Intersect(bounds)
	if tile.Empty() {
		tile = bounds
	}

	table := newTurbulenceNoiseTable(cfg.seed)

	// Stitch mode first adjusts each base frequency to an integer number of
	// cycles across the primitive tile. Higher octaves then double that
	// adjusted frequency, preserving exact tile periodicity.
	frequencyX, frequencyY := cfg.frequencyX, cfg.frequencyY
	if cfg.stitch {
		frequencyX = stitchedTurbulenceFrequency(frequencyX, tile.Dx())
		frequencyY = stitchedTurbulenceFrequency(frequencyY, tile.Dy())
	}

	// Frequencies, lattice periods, and octave amplitudes are constant for
	// every pixel. Calculate them once instead of repeating math in the loop.
	type octaveConfig struct {
		frequencyX float64
		frequencyY float64
		stitch      turbulenceStitchInfo
		amplitude   float64
	}
	var octaveConfigs [9]octaveConfig
	amplitude := 1.0
	stitch := turbulenceStitchInfo{}
	if cfg.stitch {
		stitch.width = int(frequencyX*float64(tile.Dx()) + 0.5)
		stitch.height = int(frequencyY*float64(tile.Dy()) + 0.5)
		stitch.wrapX = int(float64(tile.Min.X)*frequencyX + turbulencePerlinN + float64(stitch.width))
		stitch.wrapY = int(float64(tile.Min.Y)*frequencyY + turbulencePerlinN + float64(stitch.height))
	}
	for octave := 0; octave < cfg.octaves; octave++ {
		var octaveStitch *turbulenceStitchInfo
		if cfg.stitch {
			octaveStitch = &stitch
		}
		octaveConfigs[octave] = octaveConfig{
			frequencyX: frequencyX,
			frequencyY: frequencyY,
			stitch:     stitch,
			amplitude:  amplitude,
		}
		amplitude *= 0.5
		frequencyX *= 2
		frequencyY *= 2
		if octaveStitch != nil {
			stitch.width *= 2
			stitch.height *= 2
			stitch.wrapX = 2*stitch.wrapX - turbulencePerlinN
			stitch.wrapY = 2*stitch.wrapY - turbulencePerlinN
		}
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixelOffset := dst.PixOffset(x, y)
			var channels [4]uint8
			for channel := 0; channel < 4; channel++ {
				sum := 0.0
				for octave := 0; octave < cfg.octaves; octave++ {
					o := octaveConfigs[octave]
					sampleX, sampleY := float64(x), float64(y)
					var octaveStitch *turbulenceStitchInfo
					if cfg.stitch {
						octaveStitch = &o.stitch
					}
					noise := turbulenceNoise(
						sampleX*o.frequencyX,
						sampleY*o.frequencyY,
						&table,
						channel,
						octaveStitch,
					)
					if !cfg.fractal {
						noise = math.Abs(noise)
					}
					sum += noise * o.amplitude
				}
				value := turbulenceColorValue(sum, cfg.fractal)
				channels[channel] = filterByte(value * 255)
			}

			// image.RGBA stores premultiplied color components. Turbulence's
			// independently generated alpha channel must therefore premultiply RGB.
			alpha := uint16(channels[3])
			dst.Pix[pixelOffset] = uint8(uint16(channels[0]) * alpha / 255)
			dst.Pix[pixelOffset+1] = uint8(uint16(channels[1]) * alpha / 255)
			dst.Pix[pixelOffset+2] = uint8(uint16(channels[2]) * alpha / 255)
			dst.Pix[pixelOffset+3] = channels[3]
		}
	}
}

func parseConvolveMatrixNumber(raw string, fallback float64) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, nil
	}
	value, end, err := parseSVGNumberAt(raw, 0)
	if err != nil || end != len(raw) {
		return 0, fmt.Errorf("invalid SVG feConvolveMatrix number %q", raw)
	}
	return value, nil
}

func parseConvolveMatrix(node *svgNode) ([]float64, int, int, float64, float64, int, int, string, bool, error) {
	parseOrder := func() (int, int, error) {
		raw := strings.TrimSpace(node.attrs["order"])
		if raw == "" {
			return 3, 3, nil
		}
		invalid := func() (int, int, error) {
			return 0, 0, fmt.Errorf("invalid SVG feConvolveMatrix order")
		}
		// number-optional-number permits a sign to delimit the second number
		// without intervening whitespace (for example, "3+2").
		parseInteger := func(offset int) (int, int, error) {
			start := offset
			if offset < len(raw) && (raw[offset] == '+' || raw[offset] == '-') {
				offset++
			}
			digits := offset
			for offset < len(raw) && raw[offset] >= '0' && raw[offset] <= '9' {
				offset++
			}
			if offset == digits {
				return 0, start, fmt.Errorf("invalid integer")
			}
			value, err := strconv.Atoi(raw[start:offset])
			if err != nil {
				return 0, start, err
			}
			return value, offset, nil
		}
		x, offset, err := parseInteger(0)
		if err != nil || x < 1 || x > 9 {
			return invalid()
		}
		if offset == len(raw) {
			return x, x, nil
		}
		separatorStart := offset
		for offset < len(raw) && isSVGWhitespace(raw[offset]) {
			offset++
		}
		if offset < len(raw) && raw[offset] == ',' {
			offset++
			for offset < len(raw) && isSVGWhitespace(raw[offset]) {
				offset++
			}
		} else if offset == separatorStart && raw[offset] != '+' && raw[offset] != '-' {
			return invalid()
		}
		y, end, err := parseInteger(offset)
		if err != nil || y < 1 || y > 9 {
			return invalid()
		}
		for end < len(raw) && isSVGWhitespace(raw[end]) {
			end++
		}
		if end != len(raw) {
			return invalid()
		}
		return x, y, nil
	}
	columns,rows,err:=parseOrder();if err!=nil{return nil,0,0,0,0,0,0,"",false,err}
	if columns*rows>81{return nil,0,0,0,0,0,0,"",false,fmt.Errorf("SVG feConvolveMatrix kernel exceeds limit")}
	raw := strings.TrimSpace(node.attrs["kernelMatrix"])
	if raw == "" {
		return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix requires kernelMatrix")
	}
	// SVG number lists may omit comma-wsp when the next number starts with
	// a sign. Parse each number lexically instead of using Fields, so values
	// such as "1-1" and "1e-2+3" are split without confusing exponent signs.
	kernel := make([]float64, 0, columns*rows)	for offset := 0; offset < len(raw); {
		for offset < len(raw) && isSVGWhitespace(raw[offset]) {
			offset++
		}
		if offset == len(raw) || raw[offset] == ',' {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix list")
		}
		value, end, parseErr := parseSVGNumberAt(raw, offset)
		if parseErr != nil {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix number")
		}
		if math.Abs(value) > 16 {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix kernel value exceeds limit")
		}
		kernel = append(kernel, value)
		offset = end
		whitespaceStart := offset
		for offset < len(raw) && isSVGWhitespace(raw[offset]) {
			offset++
		}
		hasWhitespace := offset > whitespaceStart		if offset < len(raw) && raw[offset] == ',' {
			offset++
			for offset < len(raw) && isSVGWhitespace(raw[offset]) {
				offset++
			}
			if offset == len(raw) || raw[offset] == ',' {
				return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix list")
			}
		} else if offset < len(raw) && !hasWhitespace && raw[offset] != '+' && raw[offset] != '-' {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix separator")
		}
		if len(kernel) > columns*rows {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix kernelMatrix has too many values")
		}
	}
	if len(kernel) != columns*rows {
		return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix kernelMatrix requires %d values", columns*rows)
	}
	sum := 0.0
	for _, value := range kernel {
		sum += value
	}
	divisor,err:=parseConvolveMatrixNumber(node.attrs["divisor"],sum);if err!=nil{return nil,0,0,0,0,0,0,"",false,err};if divisor==0{divisor=1}
	bias,err:=parseConvolveMatrixNumber(node.attrs["bias"],0);if err!=nil{return nil,0,0,0,0,0,0,"",false,err}
	parseTarget:=func(key string,fallback,limit int)(int,error){raw:=strings.TrimSpace(node.attrs[key]);if raw==""{return fallback,nil};v,e:=strconv.Atoi(raw);if e!=nil||v<0||v>=limit{return 0,fmt.Errorf("invalid SVG feConvolveMatrix %s",key)};return v,nil}
	targetX,err:=parseTarget("targetX",columns/2,columns);if err!=nil{return nil,0,0,0,0,0,0,"",false,err}
	targetY,err:=parseTarget("targetY",rows/2,rows);if err!=nil{return nil,0,0,0,0,0,0,"",false,err}
	edge:=strings.TrimSpace(node.attrs["edgeMode"]);if edge==""{edge="duplicate"};if edge!="duplicate"&&edge!="wrap"&&edge!="none"{return nil,0,0,0,0,0,0,"",false,fmt.Errorf("unsupported SVG feConvolveMatrix edgeMode %q",edge)}
	preserve:=strings.TrimSpace(node.attrs["preserveAlpha"]);if preserve!=""&&preserve!="true"&&preserve!="false"{return nil,0,0,0,0,0,0,"",false,fmt.Errorf("invalid SVG feConvolveMatrix preserveAlpha")}
	return kernel,columns,rows,divisor,bias,targetX,targetY,edge,preserve=="true",nil
}


func parseConvolveKernelUnitLength(node *svgNode) (float64, float64, bool, error) {
	raw := strings.TrimSpace(node.attrs["kernelUnitLength"])
	if raw == "" {
		return 1, 1, false, nil
	}
	x, y, err := parseFilterDeviation(raw)
	if err != nil || x <= 0 || y <= 0 {
		return 0, 0, true, fmt.Errorf("invalid SVG feConvolveMatrix kernelUnitLength")
	}
	return x, y, true, nil
}

// convolveSampleRGBA samples one kernel location with the primitive's edge mode.
// Fractional kernelUnitLength offsets are interpolated in premultiplied RGBA.
func convolveSampleRGBA(src *image.RGBA, x, y float64, edgeMode string) [4]float64 {
	var result [4]float64
	bounds := src.Bounds()
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	if bounds.Empty() || !finiteMatrixValue(x) || !finiteMatrixValue(y) ||
		x < float64(minInt)+2048 || x > float64(maxInt)-2048 ||
		y < float64(minInt)+2048 || y > float64(maxInt)-2048 {
		return result
	}
	if edgeMode == "none" && (x < float64(bounds.Min.X)-1 || x >= float64(bounds.Max.X) ||
		y < float64(bounds.Min.Y)-1 || y >= float64(bounds.Max.Y)) {
		return result
	}
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)
	for oy := 0; oy <= 1; oy++ {
		for ox := 0; ox <= 1; ox++ {
			sx, sy := x0+ox, y0+oy
			switch edgeMode {
			case "wrap":
				sx = bounds.Min.X + ((sx-bounds.Min.X)%bounds.Dx()+bounds.Dx())%bounds.Dx()
				sy = bounds.Min.Y + ((sy-bounds.Min.Y)%bounds.Dy()+bounds.Dy())%bounds.Dy()
			case "duplicate":
				sx = max(bounds.Min.X, min(bounds.Max.X-1, sx))
				sy = max(bounds.Min.Y, min(bounds.Max.Y-1, sy))
			default:
				if !image.Pt(sx, sy).In(bounds) {
					continue
				}
			}
			weight := (1-fx)*(1-fy)
			if ox == 1 { weight = fx*(1-fy) }
			if oy == 1 {
				if ox == 0 { weight = (1-fx)*fy } else { weight = fx*fy }
			}
			offset := src.PixOffset(sx, sy)
			for channel := 0; channel < 4; channel++ {
				result[channel] += float64(src.Pix[offset+channel]) * weight
			}
		}
	}
	return result
}

func convolveMatrixRGBAWithUnitLength(dst, src *image.RGBA, kernel []float64, columns, rows int,
	divisor, bias float64, targetX, targetY int, edgeMode string, preserveAlpha bool,
	stepX, stepY matrix) {
	bounds := src.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var sums [4]float64
			for ky := 0; ky < rows; ky++ {
				for kx := 0; kx < columns; kx++ {
					dx := float64(kx-targetX)*stepX.a + float64(ky-targetY)*stepY.a
					dy := float64(kx-targetX)*stepX.b + float64(ky-targetY)*stepY.b
					sample := convolveSampleRGBA(src, float64(x)+dx, float64(y)+dy, edgeMode)
					weight := kernel[ky*columns+kx]
					for channel := 0; channel < 4; channel++ {
						sums[channel] += sample[channel] * weight
					}
				}
			}
			di := dst.PixOffset(x, y)
			for channel := 0; channel < 4; channel++ {
				if preserveAlpha && channel == 3 {
					dst.Pix[di+channel] = src.Pix[src.PixOffset(x, y)+3]
					continue
				}
				dst.Pix[di+channel] = filterByte(sums[channel]/divisor + bias*255)
			}
			if dst.Pix[di] > dst.Pix[di+3] { dst.Pix[di] = dst.Pix[di+3] }
			if dst.Pix[di+1] > dst.Pix[di+3] { dst.Pix[di+1] = dst.Pix[di+3] }
			if dst.Pix[di+2] > dst.Pix[di+3] { dst.Pix[di+2] = dst.Pix[di+3] }
		}
	}
}

func convolvePrimitiveUnitMatrix(target, filter *svgNode, m matrix, ids map[string]*svgNode) (matrix, error) {
	bounds, err := nodeGeometryBounds(target, ids, make(map[string]bool))
	if err != nil { return matrix{}, err }
	if !bounds.valid || bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY {
		return matrix{}, fmt.Errorf("SVG feConvolveMatrix target has empty bounds")
	}
	// applySVGFilter receives the target's current transformation matrix from
	// renderNodeContent, after the target transform has already been composed.
	// Applying nodeTransform(target) here would therefore double-transform
	// kernelUnitLength offsets.
	base := m
	units := strings.TrimSpace(filter.attrs["primitiveUnits"])
	if units == "" { units = "userSpaceOnUse" }
	if units == "objectBoundingBox" {
		base, err = multiplyFiniteMatrices(base, matrix{
			a: bounds.maxX-bounds.minX, d: bounds.maxY-bounds.minY,
			e: bounds.minX, f: bounds.minY,
		})
		if err != nil { return matrix{}, err }
	} else if units != "userSpaceOnUse" {
		return matrix{}, fmt.Errorf("unsupported primitiveUnits %q", units)
	}
	return base, nil
}

func convolveMatrixRGBA(dst,src *image.RGBA,kernel []float64,columns,rows int,divisor,bias float64,targetX,targetY int,edgeMode string,preserveAlpha bool) {
	bounds:=src.Bounds()
	for y:=bounds.Min.Y;y<bounds.Max.Y;y++ { for x:=bounds.Min.X;x<bounds.Max.X;x++ {
		di:=dst.PixOffset(x,y);var sums [4]float64
		for ky:=0;ky<rows;ky++ { for kx:=0;kx<columns;kx++ {
			sx,sy:=x+kx-targetX,y+ky-targetY
			if edgeMode=="wrap" { sx=bounds.Min.X+((sx-bounds.Min.X)%bounds.Dx()+bounds.Dx())%bounds.Dx();sy=bounds.Min.Y+((sy-bounds.Min.Y)%bounds.Dy()+bounds.Dy())%bounds.Dy() } else if edgeMode=="duplicate" { sx=max(bounds.Min.X,min(bounds.Max.X-1,sx));sy=max(bounds.Min.Y,min(bounds.Max.Y-1,sy)) } else if !image.Pt(sx,sy).In(bounds) { continue }
			si:=src.PixOffset(sx,sy);weight:=kernel[ky*columns+kx]
			for ch:=0;ch<4;ch++ { sums[ch]+=float64(src.Pix[si+ch])*weight }
		} }
		for ch:=0;ch<4;ch++ { if preserveAlpha&&ch==3 { dst.Pix[di+ch]=src.Pix[src.PixOffset(x,y)+3];continue };dst.Pix[di+ch]=filterByte(sums[ch]/divisor+bias*255) }
		// image.RGBA stores premultiplied colors. Convolution kernels and bias
		// can otherwise produce color components greater than the resulting
		// alpha, which would violate that representation's invariant.
		if dst.Pix[di] > dst.Pix[di+3] { dst.Pix[di] = dst.Pix[di+3] }
		if dst.Pix[di+1] > dst.Pix[di+3] { dst.Pix[di+1] = dst.Pix[di+3] }
		if dst.Pix[di+2] > dst.Pix[di+3] { dst.Pix[di+2] = dst.Pix[di+3] }
	} }
}

// morphologyLine applies a sliding minimum or maximum with a monotonic
// deque. Its work is linear in the line length, independent of the radius.
func morphologyLine(dst, src []uint8, radius int, dilate bool) {
	morphologyLineWithDeque(dst, src, radius, dilate, make([]int, len(src)))
}

func morphologyLineWithDeque(dst, src []uint8, radius int, dilate bool, deque []int) {
	if len(dst) == 0 {
		return
	}
	// A radius at least as large as the scanline covers every source pixel
	// for every destination position. Handle it before computing i+radius,
	// which could overflow for an extreme SVG morphology radius.
	if radius >= len(src) {
		if !dilate {
			clear(dst)
			return
		}
		maxValue := uint8(0)
		for _, value := range src {
			if value > maxValue {
				maxValue = value
			}
		}
		for i := range dst {
			dst[i] = maxValue
		}
		return
	}
	// Keep the monotonic deque in a fixed backing array. Advancing a head
	// index avoids reslicing away capacity at the front, which could force
	// repeated allocations while sliding across long monotonic scanlines.
	head, tail, next := 0, 0, 0
	for i := range dst {
		left, right := i-radius, i+radius
		if right >= len(src) {
			right = len(src) - 1
		}
		for next <= right {
			value := src[next]
			for tail > head {
				last := src[deque[tail-1]]
				if (dilate && last > value) || (!dilate && last < value) {
					break
				}
				tail--
			}
			deque[tail] = next
			tail++
			next++
		}
		for head < tail && deque[head] < left {
			head++
		}
		if !dilate && (left < 0 || right < i+radius) {
			dst[i] = 0
		} else if head == tail {
			dst[i] = 0
		} else {
			dst[i] = src[deque[head]]		}
	}
}

func morphologyRGBAOneAxis(dst, src *image.RGBA, radius int, horizontal, dilate bool) {
	bounds := src.Bounds()
	length := bounds.Dy()
	if horizontal {
		length = bounds.Dx()
	}
	lineIn, lineOut := make([]uint8, length), make([]uint8, length)
	deque := make([]int, length)
	if horizontal {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for ch := 0; ch < 4; ch++ {
				sourceRow := src.PixOffset(bounds.Min.X, y)
				destinationRow := dst.PixOffset(bounds.Min.X, y)
				for x := 0; x < length; x++ {
					lineIn[x] = src.Pix[sourceRow+x*4+ch]
				}				morphologyLineWithDeque(lineOut, lineIn, radius, dilate, deque)
				for x := 0; x < length; x++ {
					dst.Pix[destinationRow+x*4+ch] = lineOut[x]
				}
			}
		}
		return
	}
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for ch := 0; ch < 4; ch++ {
			for y := 0; y < length; y++ {
				lineIn[y] = src.Pix[src.PixOffset(x, bounds.Min.Y+y)+ch]
			}
			morphologyLineWithDeque(lineOut, lineIn, radius, dilate, deque)
			for y := 0; y < length; y++ {
				dst.Pix[dst.PixOffset(x, bounds.Min.Y+y)+ch] = lineOut[y]
			}
		}
	}
}

func morphologyRGBA(dst, tmp, src *image.RGBA, radiusX, radiusY int, dilate bool) {
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	lineIn, lineOut := make([]uint8, max(width, height)), make([]uint8, max(width, height))
	deque := make([]int, max(width, height))
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for ch := 0; ch < 4; ch++ {
			for x := 0; x < width; x++ { lineIn[x] = src.Pix[src.PixOffset(bounds.Min.X+x, y)+ch] }
			morphologyLineWithDeque(lineOut[:width], lineIn[:width], radiusX, dilate, deque)
			for x := 0; x < width; x++ { tmp.Pix[tmp.PixOffset(bounds.Min.X+x, y)+ch] = lineOut[x] }
		}
	}
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for ch := 0; ch < 4; ch++ {
			for y := 0; y < height; y++ { lineIn[y] = tmp.Pix[tmp.PixOffset(x, bounds.Min.Y+y)+ch] }
			morphologyLineWithDeque(lineOut[:height], lineIn[:height], radiusY, dilate, deque)
			for y := 0; y < height; y++ { dst.Pix[dst.PixOffset(x, bounds.Min.Y+y)+ch] = lineOut[y] }
		}
	}
}

type componentTransferFunction struct {
	kind string
	values []float64
	slope, intercept, amplitude, exponent, offset float64
}

func parseComponentTransfer(primitive *svgNode) ([4]componentTransferFunction, error) {
	var functions [4]componentTransferFunction
	indexes := map[string]int{"feFuncR":0, "feFuncG":1, "feFuncB":2, "feFuncA":3}
	for _, child := range primitive.children {
		if isSVGFilterInertChildElement(child.name) {
			continue
		}
		index, ok := indexes[child.name]
		if !ok { return functions, fmt.Errorf("%w: component transfer child %s", ErrUnsupportedElement, child.name) }
		// Filter Effects specifies that the last transfer function of a
		// given channel wins when the same feFunc* element occurs more than
		// once. Parse every occurrence in document order and overwrite the
		// prior channel function.
		fn, err := parseComponentTransferFunction(child)
		if err != nil { return functions, fmt.Errorf("%s: %w", child.name, err) }
		functions[index] = fn
	}
	return functions, nil
}

func parseComponentTransferFunction(node *svgNode) (componentTransferFunction, error) {
	for _, child := range node.children {
		if !isSVGFilterAnimationChildElement(child.name) {
			return componentTransferFunction{}, fmt.Errorf("%w: SVG %s child %s", ErrUnsupportedElement, node.name, child.name)
		}
	}
	fn := componentTransferFunction{kind: strings.TrimSpace(node.attrs["type"]), slope:1, amplitude:1, exponent:1}
	if fn.kind == "" { fn.kind = "identity" }
	switch fn.kind {
	case "identity":
	case "table", "discrete":
		values, err := parseComponentTransferTableValues(node.attrs["tableValues"])
		if err != nil {
			return fn, fmt.Errorf("%s tableValues: %w", fn.kind, err)
		}
		fn.values = values
	case "linear":
		var err error
		fn.slope, err = parseFilterNumber(node.attrs["slope"], 1); if err != nil { return fn, err }
		fn.intercept, err = parseFilterNumber(node.attrs["intercept"], 0); if err != nil { return fn, err }
	case "gamma":
		var err error
		fn.amplitude, err = parseFilterNumber(node.attrs["amplitude"], 1); if err != nil { return fn, err }
		fn.exponent, err = parseFilterNumber(node.attrs["exponent"], 1); if err != nil { return fn, err }
		fn.offset, err = parseFilterNumber(node.attrs["offset"], 0); if err != nil { return fn, err }
		if fn.exponent < 0 { return fn, fmt.Errorf("gamma exponent must not be negative") }
	default:
		return fn, fmt.Errorf("unsupported component transfer type %q", fn.kind)
	}
	for _, v := range []float64{fn.slope, fn.intercept, fn.amplitude, fn.exponent, fn.offset} {
		if math.Abs(v) > 16 { return fn, fmt.Errorf("component transfer parameter exceeds limit") }
	}
	return fn, nil
}

// parseComponentTransferTableValues parses the SVG number-list grammar used
// by tableValues. In addition to comma-wsp, SVG permits adjacent numbers when
// the following number begins with an explicit sign (for example, "0.2-0.4").
func parseComponentTransferTableValues(raw string) ([]float64, error) {
	values, err := parseSVGFilterNumberList(raw, 256)
	if err != nil {
		return nil, err
	}
	// Filter Effects defines an empty tableValues list as an identity
	// transfer function. Preserve the empty slice so apply() can distinguish
	// this case from a one-entry lookup table.
	return values, nil
}

// parseSVGFilterNumberList parses an SVG comma-wsp number list, including
// adjacent signed numbers. maxCount bounds allocations and parser work.
func parseSVGFilterNumberList(raw string, maxCount int) ([]float64, error) {
	values := make([]float64, 0, 8)
	offset := skipSVGWhitespace(raw, 0)
	if offset == len(raw) {
		return values, nil
	}
	for {
		value, next, err := parseSVGNumberAt(raw, offset)
		if err != nil {
			return nil, fmt.Errorf("invalid SVG number at byte %d", offset)
		}
		if math.Abs(value) > 16 {
			return nil, fmt.Errorf("SVG filter number exceeds limit")
		}
		values = append(values, value)
		if len(values) > maxCount {
			return nil, fmt.Errorf("SVG filter number count exceeds limit")
		}

		offset = next
		whitespaceStart := offset
		offset = skipSVGWhitespace(raw, offset)
		hasWhitespace := offset > whitespaceStart
		if offset == len(raw) {
			return values, nil
		}
		if raw[offset] == ',' {
			offset++
			offset = skipSVGWhitespace(raw, offset)
			if offset == len(raw) || raw[offset] == ',' {
				return nil, fmt.Errorf("invalid comma separator")
			}
			continue
		}
		if !hasWhitespace && raw[offset] != '+' && raw[offset] != '-' {
			return nil, fmt.Errorf("invalid number separator at byte %d", offset)
		}
	}
}

func (fn componentTransferFunction) apply(v float64) float64 {
	switch fn.kind {
	case "table":
		if len(fn.values) == 0 { return v }
		if len(fn.values) == 1 { return fn.values[0] }
		position := v * float64(len(fn.values)-1)
		index := int(math.Floor(position))
		if index >= len(fn.values)-1 { return fn.values[len(fn.values)-1] }
		fraction := position - float64(index)
		return fn.values[index]*(1-fraction) + fn.values[index+1]*fraction
	case "discrete":
		if len(fn.values) == 0 { return v }
		index := int(math.Floor(v * float64(len(fn.values))))
		if index >= len(fn.values) { index = len(fn.values)-1 }
		return fn.values[index]
	case "linear":
		return fn.slope*v + fn.intercept
	case "gamma":
		return fn.amplitude*math.Pow(v, fn.exponent) + fn.offset
	default:
		return v
	}
}

func applyComponentTransfer(dst, src *image.RGBA, functions [4]componentTransferFunction) {
	bounds := src.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			si, di := src.PixOffset(x,y), dst.PixOffset(x,y)
			alpha := float64(src.Pix[si+3]) / 255
			var channels [4]float64
			if alpha > 0 {
				for ch:=0; ch<3; ch++ { channels[ch] = math.Min(1, float64(src.Pix[si+ch])/255/alpha) }
			}
			channels[3] = alpha
			for ch:=0; ch<4; ch++ { channels[ch] = math.Max(0, math.Min(1, functions[ch].apply(channels[ch]))) }
			newAlpha := channels[3]
			for ch:=0; ch<3; ch++ { dst.Pix[di+ch] = filterByte(channels[ch]*newAlpha*255) }
			dst.Pix[di+3] = filterByte(newAlpha*255)
		}
	}
}

// parseColorMatrixValues validates the parameters for the SVG feColorMatrix
// primitive. Values are kept as floats until pixel processing to avoid
// repeated quantization.
func parseColorMatrixValues(mode, raw string) ([]float64, error) {
	values, err := parseSVGFilterNumberList(raw, 20)
	if err != nil {
		return nil, fmt.Errorf("SVG feColorMatrix values: %w", err)
	}
	switch mode {
	case "matrix":
		if len(values) == 0 {
			values = []float64{1,0,0,0,0, 0,1,0,0,0, 0,0,1,0,0, 0,0,0,1,0}
		} else if len(values) != 20 {
			return nil, fmt.Errorf("SVG feColorMatrix type=matrix requires 20 values")
		}
	case "saturate", "hueRotate":
		if len(values) == 0 { values = []float64{1}; if mode == "hueRotate" { values[0] = 0 } }
		if len(values) != 1 { return nil, fmt.Errorf("SVG feColorMatrix type=%s requires one value", mode) }
	case "luminanceToAlpha":
		if len(values) != 0 { return nil, fmt.Errorf("SVG feColorMatrix type=luminanceToAlpha does not accept values") }
	default:
		return nil, fmt.Errorf("unsupported SVG feColorMatrix type %q", mode)
	}
	return values, nil
}

func applyColorMatrix(dst, src *image.RGBA, mode string, values []float64) {
	b := src.Bounds()
	var matrix [20]float64
	switch mode {
	case "matrix":
		copy(matrix[:], values)
	case "saturate":
		s := values[0]
		matrix = [20]float64{
			0.213+0.787*s, 0.715-0.715*s, 0.072-0.072*s, 0, 0,
			0.213-0.213*s, 0.715+0.285*s, 0.072-0.072*s, 0, 0,
			0.213-0.213*s, 0.715-0.715*s, 0.072+0.928*s, 0, 0,
			0, 0, 0, 1, 0,
		}
	case "hueRotate":
		radians := math.Mod(values[0], 360) * math.Pi / 180
		cos, sin := math.Cos(radians), math.Sin(radians)
		matrix = [20]float64{
			0.213+cos*0.787-sin*0.213, 0.715-cos*0.715-sin*0.715, 0.072-cos*0.072+sin*0.928, 0, 0,
			0.213-cos*0.213+sin*0.143, 0.715+cos*0.285+sin*0.140, 0.072-cos*0.072-sin*0.283, 0, 0,
			0.213-cos*0.213-sin*0.787, 0.715-cos*0.715+sin*0.715, 0.072+cos*0.928+sin*0.072, 0, 0,
			0, 0, 0, 1, 0,
		}
	case "luminanceToAlpha":
		matrix = [20]float64{
			0,0,0,0,0, 0,0,0,0,0, 0,0,0,0,0,
			0.2125,0.7154,0.0721,0,0,
		}
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			si, di := src.PixOffset(x,y), dst.PixOffset(x,y)
			a := float64(src.Pix[si+3]) / 255
			var in [5]float64
			if a > 0 {
				in[0] = math.Min(1, float64(src.Pix[si])/255/a)
				in[1] = math.Min(1, float64(src.Pix[si+1])/255/a)
				in[2] = math.Min(1, float64(src.Pix[si+2])/255/a)
			}
			in[3], in[4] = a, 1
			var out [4]float64
			for row := 0; row < 4; row++ {
				for col := 0; col < 5; col++ { out[row] += matrix[row*5+col] * in[col] }
				out[row] = math.Max(0, math.Min(1, out[row]))
			}
			alpha := out[3]
			for ch := 0; ch < 3; ch++ { dst.Pix[di+ch] = filterByte(out[ch]*alpha*255) }
			dst.Pix[di+3] = filterByte(alpha*255)
		}	}
}

func parseCompositeCoefficient(raw string) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	value, end, err := parseSVGNumberAt(raw, 0)
	if err != nil || skipSVGWhitespace(raw, end) != len(raw) {
		return 0, fmt.Errorf("invalid SVG feComposite coefficient %q", raw)
	}
	return value, nil
}

func parseFilterNumber(raw string,fallback float64)(float64,error){
	raw=strings.TrimSpace(raw);if raw==""{return fallback,nil}
	v,err:=strconv.ParseFloat(raw,64);if err!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,fmt.Errorf("invalid SVG filter number %q",raw)}
	return v,nil
}

// parseFilterAlphaValue accepts the number-or-percentage grammar used by
// flood-opacity. Percentages are converted to their unit interval equivalent;
// the computed value is clamped by the primitive renderer.
func parseFilterAlphaValue(raw string, fallback float64) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" { return fallback, nil }
	if strings.HasSuffix(raw, "%") {
		value, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(raw, "%")), 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return 0, fmt.Errorf("invalid SVG filter alpha %q", raw)
		}
		return value / 100, nil
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("invalid SVG filter alpha %q", raw)
	}
	return value, nil
}
func isSVGWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

func skipSVGWhitespace(raw string, offset int) int {
	for offset < len(raw) && isSVGWhitespace(raw[offset]) {
		offset++
	}
	return offset
}
// parseSVGNumberAt parses the SVG decimal-number grammar at offset. Unlike
// strconv.ParseFloat alone, it deliberately rejects Go-only forms such as
// hexadecimal floats and non-ASCII whitespace.
func parseSVGNumberAt(raw string, offset int) (float64, int, error) {
	start := offset
	if offset < len(raw) && (raw[offset] == '+' || raw[offset] == '-') {
		offset++
	}
	digits := 0
	for offset < len(raw) && raw[offset] >= '0' && raw[offset] <= '9' {
		offset++
		digits++
	}
	if offset < len(raw) && raw[offset] == '.' {
		offset++
		for offset < len(raw) && raw[offset] >= '0' && raw[offset] <= '9' {
			offset++
			digits++
		}
	}
	if digits == 0 {
		return 0, start, fmt.Errorf("invalid SVG filter deviation")
	}
	if offset < len(raw) && (raw[offset] == 'e' || raw[offset] == 'E') {
		offset++
		if offset < len(raw) && (raw[offset] == '+' || raw[offset] == '-') {
			offset++
		}
		exponentStart := offset
		for offset < len(raw) && raw[offset] >= '0' && raw[offset] <= '9' {
			offset++
		}
		if offset == exponentStart {
			return 0, start, fmt.Errorf("invalid SVG filter deviation")
		}
	}
	value, err := strconv.ParseFloat(raw[start:offset], 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, start, fmt.Errorf("invalid SVG filter deviation")
	}
	return value, offset, nil
}

func parseFilterDeviation(raw string) (float64, float64, error) {
	i := skipSVGWhitespace(raw, 0)
	if i == len(raw) {
		return 0, 0, nil
	}
	x, next, err := parseSVGNumberAt(raw, i)
	if err != nil {
		return 0, 0, err
	}
	i = next
	whitespaceStart := i
	i = skipSVGWhitespace(raw, i)
	hasWhitespace := i > whitespaceStart
	if i == len(raw) {
		if x < 0 {
			return 0, 0, fmt.Errorf("negative SVG filter deviation")
		}
		return x, x, nil
	}
	if raw[i] == ',' {
		i++
		i = skipSVGWhitespace(raw, i)
	} else if !hasWhitespace {
		return 0, 0, fmt.Errorf("invalid SVG filter deviation")
	}
	y, next, err := parseSVGNumberAt(raw, i)
	if err != nil {
		return 0, 0, err
	}
	i = skipSVGWhitespace(raw, next)
	if i != len(raw) {
		return 0, 0, fmt.Errorf("invalid SVG filter deviation")
	}
	if x < 0 || y < 0 {
		return 0, 0, fmt.Errorf("negative SVG filter deviation")
	}
	return x, y, nil
}
func gaussianKernel(sigma float64)[]float64{
	if sigma<=0{return []float64{1}}
	r:=int(math.Ceil(3*sigma));k:=make([]float64,2*r+1);sum:=0.0
	for i:=-r;i<=r;i++{v:=math.Exp(-float64(i*i)/(2*sigma*sigma));k[i+r]=v;sum+=v}
	for i:=range k{k[i]/=sum};return k
}
func copyFilterSurface(dst, src *image.RGBA) {
	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		di, si := dst.PixOffset(bounds.Min.X, y), src.PixOffset(bounds.Min.X, y)
		copy(dst.Pix[di:di+bounds.Dx()*4], src.Pix[si:si+bounds.Dx()*4])
	}
}

func writeBlurPixel(pix []uint8, pixel int, sums [4]float64) {
	alpha := filterByte(sums[3])
	pix[pixel+3] = alpha
	for channel := 0; channel < 3; channel++ {
		value := filterByte(sums[channel])
		if value > alpha { value = alpha }
		pix[pixel+channel] = value
	}
}

func gaussianBlurRGBAOneAxis(dst, src *image.RGBA, sx, sy float64) {
	horizontal := sx > 0
	sigma := sy
	if horizontal {
		sigma = sx
	}
	kernel := gaussianKernel(sigma)
	radius := len(kernel) / 2
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width == 0 || height == 0 {
		return
	}

	if horizontal {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			sourceRow := src.PixOffset(bounds.Min.X, y)
			destinationRow := dst.PixOffset(bounds.Min.X, y)
			for x := 0; x < width; x++ {
				var sums [4]float64
				first := max(0, radius-x)
				last := min(len(kernel), width+radius-x)
				for k := first; k < last; k++ {
					sample := sourceRow + (x+k-radius)*4
					weight := kernel[k]
					for channel := 0; channel < 4; channel++ {
						sums[channel] += float64(src.Pix[sample+channel]) * weight
					}
				}
				writeBlurPixel(dst.Pix, destinationRow+x*4, sums)
			}
		}
		return
	}

	sourceOrigin := src.PixOffset(bounds.Min.X, bounds.Min.Y)
	for y := 0; y < height; y++ {
		destinationRow := dst.PixOffset(bounds.Min.X, bounds.Min.Y+y)
		first := max(0, radius-y)
		last := min(len(kernel), height+radius-y)
		for x := 0; x < width; x++ {
			var sums [4]float64
			for k := first; k < last; k++ {
				sample := sourceOrigin + (y+k-radius)*src.Stride + x*4
				weight := kernel[k]
				for channel := 0; channel < 4; channel++ {
					sums[channel] += float64(src.Pix[sample+channel]) * weight
				}
			}
			writeBlurPixel(dst.Pix, destinationRow+x*4, sums)
		}
	}
}

func gaussianBlurRGBA(dst, tmp, src *image.RGBA, sx, sy float64) {
	horizontal, vertical := gaussianKernel(sx), gaussianKernel(sy)
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width == 0 || height == 0 {
		return
	}
	radiusX, radiusY := len(horizontal)/2, len(vertical)/2

	// Horizontal convolution uses clipped tap ranges. Computing the range
	// once per output pixel avoids a bounds branch for every kernel tap.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		sourceRow := src.PixOffset(bounds.Min.X, y)
		tmpRow := tmp.PixOffset(bounds.Min.X, y)
		for x := 0; x < width; x++ {
			var sums [4]float64
			first := max(0, radiusX-x)
			last := min(len(horizontal), width+radiusX-x)
			for k := first; k < last; k++ {
				sample := sourceRow + (x+k-radiusX)*4
				weight := horizontal[k]
				for channel := 0; channel < 4; channel++ {
					sums[channel] += float64(src.Pix[sample+channel]) * weight
				}
			}
			writeBlurPixel(tmp.Pix, tmpRow+x*4, sums)
		}
	}

	// Vertical convolution uses row strides and one clipped tap range per
	// output row, since every pixel in a row shares the same valid Y samples.
	tmpOrigin := tmp.PixOffset(bounds.Min.X, bounds.Min.Y)
	for y := 0; y < height; y++ {
		destinationRow := dst.PixOffset(bounds.Min.X, bounds.Min.Y+y)
		first := max(0, radiusY-y)
		last := min(len(vertical), height+radiusY-y)
		for x := 0; x < width; x++ {
			var sums [4]float64
			for k := first; k < last; k++ {
				sample := tmpOrigin + (y+k-radiusY)*tmp.Stride + x*4
				weight := vertical[k]
				for channel := 0; channel < 4; channel++ {
					sums[channel] += float64(tmp.Pix[sample+channel]) * weight
				}
			}
			writeBlurPixel(dst.Pix, destinationRow+x*4, sums)
		}
	}
}

func offsetRGBA(dst, src *image.RGBA, dx, dy int) {
	// Iterate destination coordinates: the offset can move valid source pixels
	// outside the source's original coordinate rectangle. Guard subtraction
	// before calculating source coordinates so extreme offsets cannot wrap.
	dstBounds, srcBounds := dst.Bounds(), src.Bounds()
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	for y := dstBounds.Min.Y; y < dstBounds.Max.Y; y++ {
		if (dy > 0 && y < minInt+dy) || (dy < 0 && y > maxInt+dy) { continue }
		sy := y - dy
		if sy < srcBounds.Min.Y || sy >= srcBounds.Max.Y { continue }
		for x := dstBounds.Min.X; x < dstBounds.Max.X; x++ {
			if (dx > 0 && x < minInt+dx) || (dx < 0 && x > maxInt+dx) { continue }
			sx := x - dx
			if sx < srcBounds.Min.X || sx >= srcBounds.Max.X { continue }
			si, di := src.PixOffset(sx, sy), dst.PixOffset(x, y)
			copy(dst.Pix[di:di+4], src.Pix[si:si+4])
		}
	}
}
 
// offsetRGBAFloat translates a filter surface by a subpixel offset. Samples
// outside the source bounds are transparent, and interpolation is performed// on premultiplied channels to preserve image.RGBA's representation.
func offsetRGBAFloat(dst, src *image.RGBA, dx, dy float64) {
	bounds := dst.Bounds()
	sourceBounds := src.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			sx, sy := float64(x)-dx, float64(y)-dy
			// Keep the sample coordinates near the source bounds before
			// converting to int. Besides avoiding implementation-dependent
			// float-to-int overflow, this also makes x0+1/y0+1 safe.
			minInt := int(^uint(0) >> 1)
			minInt = -minInt - 1
			maxInt := int(^uint(0) >> 1)
			if math.IsNaN(sx) || math.IsNaN(sy) || math.IsInf(sx, 0) || math.IsInf(sy, 0) ||
				sx < float64(sourceBounds.Min.X)-1 || sx >= float64(sourceBounds.Max.X) ||
				sy < float64(sourceBounds.Min.Y)-1 || sy >= float64(sourceBounds.Max.Y) ||
				sx < float64(minInt)+2048 || sx > float64(maxInt)-2048 ||
				sy < float64(minInt)+2048 || sy > float64(maxInt)-2048 {				di := dst.PixOffset(x, y)
				clear(dst.Pix[di : di+4])
				continue
			}
			x0, y0 := int(math.Floor(sx)), int(math.Floor(sy))
			fx, fy := sx-float64(x0), sy-float64(y0)
			var sums [4]float64
			for oy := 0; oy <= 1; oy++ {
				for ox := 0; ox <= 1; ox++ {
					px, py := x0+ox, y0+oy
					if !image.Pt(px, py).In(sourceBounds) { continue }
					weight := (1-fx)*(1-fy)
					if ox == 1 { weight = fx*(1-fy) }
					if oy == 1 {
						if ox == 0 { weight = (1-fx)*fy } else { weight = fx*fy }
					}
					si := src.PixOffset(px, py)
					for ch := 0; ch < 4; ch++ { sums[ch] += float64(src.Pix[si+ch])*weight }
				}
			}
			di := dst.PixOffset(x, y)
			for ch := 0; ch < 4; ch++ { dst.Pix[di+ch] = filterByte(sums[ch]) }
			for ch := 0; ch < 3; ch++ { if dst.Pix[di+ch] > dst.Pix[di+3] { dst.Pix[di+ch] = dst.Pix[di+3] } }
		}
	}
}

// filterByte converts a floating-point filter channel to its byte representation.
// Treat NaN as transparent/zero and infinities as saturated endpoints so malformed
// intermediate arithmetic cannot produce architecture-dependent byte values.
func filterByte(v float64) uint8 {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if math.IsInf(v, 1) || v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}
// blendSeparableChannel implements the separable blend functions from
// Compositing and Blending Level 1. Inputs and output are unpremultiplied
// channel values normalized to [0,1].
func blendSeparableChannel(backdrop, source float64, mode string) float64 {
	var result float64
	switch mode {
	case "color-dodge":
		if backdrop == 0 { result = 0 } else if source == 1 { result = 1 } else { result = math.Min(1, backdrop/(1-source)) }
	case "color-burn":
		if backdrop == 1 { result = 1 } else if source == 0 { result = 0 } else { result = 1-math.Min(1, (1-backdrop)/source) }
	case "hard-light":
		if source <= 0.5 { result = 2*backdrop*source } else { result = 1-(1-backdrop)*(1-(2*source-1)) }
	case "overlay":
		if backdrop <= 0.5 { result = 2*backdrop*source } else { result = 1-(1-source)*(1-(2*backdrop-1)) }
	case "soft-light":
		if source <= 0.5 {
			result = backdrop-(1-2*source)*backdrop*(1-backdrop)
		} else {
			d := math.Sqrt(backdrop)
			if backdrop <= 0.25 { d = ((16*backdrop-12)*backdrop+4)*backdrop }
			result = backdrop+(2*source-1)*(d-backdrop)
		}
	case "difference":
		result = math.Abs(backdrop-source)
	case "exclusion":
		result = backdrop+source-2*backdrop*source
	default:
		result = source
	}
	return math.Max(0, math.Min(1, result))
}

// blendNonSeparableColor implements the hue, saturation, color, and
// luminosity blend modes using the W3C ClipColor/SetLum/SetSat definitions.
// All colors are unpremultiplied RGB triples normalized to [0,1].
func blendNonSeparableColor(backdrop, source [3]float64, mode string) [3]float64 {
	var result [3]float64
	switch mode {
	case "hue":
		result = setLumBlendColor(setSatBlendColor(source, satBlendColor(backdrop)), lumBlendColor(backdrop))
	case "saturation":
		result = setLumBlendColor(setSatBlendColor(backdrop, satBlendColor(source)), lumBlendColor(backdrop))
	case "color":
		result = setLumBlendColor(source, lumBlendColor(backdrop))
	case "luminosity":
		result = setLumBlendColor(backdrop, lumBlendColor(source))
	default:
		return source
	}
	for i := range result {
		result[i] = math.Max(0, math.Min(1, result[i]))
	}
	return result
}

func lumBlendColor(c [3]float64) float64 {
	return 0.3*c[0] + 0.59*c[1] + 0.11*c[2]
}

func satBlendColor(c [3]float64) float64 {
	minimum, maximum := c[0], c[0]
	for i := 1; i < 3; i++ {
		minimum = math.Min(minimum, c[i])
		maximum = math.Max(maximum, c[i])
	}
	return maximum - minimum
}

func clipBlendColor(c [3]float64) [3]float64 {
	l := lumBlendColor(c)
	minimum, maximum := c[0], c[0]
	for i := 1; i < 3; i++ {
		minimum = math.Min(minimum, c[i])
		maximum = math.Max(maximum, c[i])
	}
	if minimum < 0 && l != minimum {
		for i := range c {
			c[i] = l + (c[i]-l)*l/(l-minimum)
		}
	}
	if maximum > 1 && maximum != l {
		for i := range c {
			c[i] = l + (c[i]-l)*(1-l)/(maximum-l)
		}
	}
	return c
}

func setLumBlendColor(c [3]float64, luminosity float64) [3]float64 {
	delta := luminosity - lumBlendColor(c)
	for i := range c {
		c[i] += delta
	}
	return clipBlendColor(c)
}

func setSatBlendColor(c [3]float64, saturation float64) [3]float64 {
	// Sort channel indices by value while retaining their original positions.
	indices := [3]int{0, 1, 2}
	for i := 0; i < 2; i++ {
		for j := i + 1; j < 3; j++ {
			if c[indices[i]] > c[indices[j]] {
				indices[i], indices[j] = indices[j], indices[i]
			}
		}
	}
	minimum, middle, maximum := indices[0], indices[1], indices[2]
	var result [3]float64
	if c[maximum] > c[minimum] {
		result[middle] = (c[middle]-c[minimum])*saturation/(c[maximum]-c[minimum])
		result[maximum] = saturation
	}
	return result
}

func isNonSeparableBlendMode(mode string) bool {
	return mode == "hue" || mode == "saturation" || mode == "color" || mode == "luminosity"
}

func blendFilterSurfaces(dst, a, b *image.RGBA, mode string) {
	bounds := dst.Bounds()
	aBounds, bBounds := a.Bounds(), b.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var ap, bp [4]uint8 // Pixels outside either input are transparent.
			if image.Pt(x, y).In(aBounds) { i := a.PixOffset(x, y); copy(ap[:], a.Pix[i:i+4]) }
			if image.Pt(x, y).In(bBounds) { i := b.PixOffset(x, y); copy(bp[:], b.Pix[i:i+4]) }
			di := dst.PixOffset(x, y)
			aa, ba := float64(ap[3])/255, float64(bp[3])/255
			for ch := 0; ch < 3; ch++ {
				as, bd := float64(ap[ch])/255, float64(bp[ch])/255
				var mixed float64
				switch mode {
				case "multiply": mixed = as*bd + as*(1-ba) + bd*(1-aa)
				case "screen": mixed = as*ba + bd*aa - as*bd + as*(1-ba) + bd*(1-aa)
				case "darken": mixed = math.Min(as*ba, bd*aa) + as*(1-ba) + bd*(1-aa)
				case "lighten": mixed = math.Max(as*ba, bd*aa) + as*(1-ba) + bd*(1-aa)
				case "color-dodge", "color-burn", "hard-light", "soft-light", "difference", "exclusion", "overlay":
					cs, cb := 0.0, 0.0
					if aa > 0 { cs = as / aa }
					if ba > 0 { cb = bd / ba }
					mixed = as*(1-ba) + bd*(1-aa) + aa*ba*blendSeparableChannel(cb, cs, mode)
				case "hue", "saturation", "color", "luminosity":
					var sourceColor, backdropColor [3]float64
					for i := 0; i < 3; i++ {
						if aa > 0 { sourceColor[i] = float64(ap[i])/255/aa }
						if ba > 0 { backdropColor[i] = float64(bp[i])/255/ba }
					}
					mixedColor := blendNonSeparableColor(backdropColor, sourceColor, mode)
					mixed = as*(1-ba) + bd*(1-aa) + aa*ba*mixedColor[ch]
				default: mixed = as + bd*(1-aa)
				}
				dst.Pix[di+ch] = filterByte(mixed*255)
			}
			dst.Pix[di+3] = filterByte((aa+ba-aa*ba)*255)
			alpha := dst.Pix[di+3]
			for ch := 0; ch < 3; ch++ {
				if dst.Pix[di+ch] > alpha {
					dst.Pix[di+ch] = alpha
				}
			}
		}
	}
}

// blendFilterSurfacesNoComposite applies the blend mixing step without
// the Source Over compositing step. The source alpha is retained because the
// result is the source image with its color blended in place.
func blendFilterSurfacesNoComposite(dst, a, b *image.RGBA, mode string) {
	bounds := dst.Bounds()
	aBounds, bBounds := a.Bounds(), b.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var ap, bp [4]uint8
			if image.Pt(x, y).In(aBounds) {
				i := a.PixOffset(x, y)
				copy(ap[:], a.Pix[i:i+4])
			}
			if image.Pt(x, y).In(bBounds) {
				i := b.PixOffset(x, y)
				copy(bp[:], b.Pix[i:i+4])
			}
			di := dst.PixOffset(x, y)
			aa, ba := float64(ap[3])/255, float64(bp[3])/255
			dst.Pix[di+3] = ap[3]
			if aa == 0 {
				dst.Pix[di] = 0
				dst.Pix[di+1] = 0
				dst.Pix[di+2] = 0
				continue
			}
			for ch := 0; ch < 3; ch++ {
				cs := float64(ap[ch]) / 255 / aa
				cb := 0.0
				if ba > 0 {
					cb = float64(bp[ch]) / 255 / ba
				}
				mixed := cs
				if ba > 0 {
					var blended float64
					switch mode {
					case "multiply":
						blended = cs * cb
					case "screen":
						blended = cs + cb - cs*cb
					case "darken":
						blended = math.Min(cs, cb)
					case "lighten":
						blended = math.Max(cs, cb)
					case "color-dodge", "color-burn", "hard-light", "soft-light", "difference", "exclusion", "overlay":
						blended = blendSeparableChannel(cb, cs, mode)
					case "hue", "saturation", "color", "luminosity":
						var sourceColor, backdropColor [3]float64
						for i := 0; i < 3; i++ {
							if aa > 0 { sourceColor[i] = float64(ap[i])/255/aa }
							if ba > 0 { backdropColor[i] = float64(bp[i])/255/ba }
						}
						blended = blendNonSeparableColor(backdropColor, sourceColor, mode)[ch]
					default:
						blended = cs
					}
					mixed = (1-ba)*cs + ba*blended
				}
				dst.Pix[di+ch] = filterByte(mixed * aa * 255)
			}
		}
	}
}

func compositeFilterSurfaces(dst, a, b *image.RGBA, op string, k [4]float64) {
	bounds := dst.Bounds()
	aBounds, bBounds := a.Bounds(), b.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var ap, bp [4]uint8
			if image.Pt(x, y).In(aBounds) { i := a.PixOffset(x, y); copy(ap[:], a.Pix[i:i+4]) }
			if image.Pt(x, y).In(bBounds) { i := b.PixOffset(x, y); copy(bp[:], b.Pix[i:i+4]) }
			di := dst.PixOffset(x, y)
			sa, da := float64(ap[3])/255, float64(bp[3])/255
			fa, fb := 1.0, 1.0-sa
			switch op {
			case "in": fa, fb = da, 0
			case "out": fa, fb = 1-da, 0
			case "atop": fa, fb = da, 1-sa
			case "xor": fa, fb = 1-da, 1-sa
			case "lighter": fa, fb = 1, 1
			}
			for ch := 0; ch < 4; ch++ {
				s, d := float64(ap[ch])/255, float64(bp[ch])/255
				var value float64
				if op == "arithmetic" { value = k[0]*s*d + k[1]*s + k[2]*d + k[3] } else { value = fa*s + fb*d }
				dst.Pix[di+ch] = filterByte(value*255)
			}
			// The arithmetic operator is component-wise and clamps each
			// RGBA result channel independently. Porter-Duff operators operate
			// on premultiplied colors and retain the RGB <= alpha invariant.
			if op != "arithmetic" {
				alpha := dst.Pix[di+3]
				for ch := 0; ch < 3; ch++ {
					if dst.Pix[di+ch] > alpha {
						dst.Pix[di+ch] = alpha
					}
				}
			}
		}
	}
}

func mergeFilterSurface(dst, src *image.RGBA) {
	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			si, di := src.PixOffset(x, y), dst.PixOffset(x, y)
			sa := float64(src.Pix[si+3])/255
			inv := 1-sa
			for ch := 0; ch < 3; ch++ { dst.Pix[di+ch] = filterByte(float64(src.Pix[si+ch]) + float64(dst.Pix[di+ch])*inv) }
			dst.Pix[di+3] = filterByte(float64(src.Pix[si+3]) + float64(dst.Pix[di+3])*inv)
		}
	}
}


// filterColorInterpolation resolves the inherited color-interpolation-filters
// setting. SVG defaults filter primitives to linearRGB.
func filterColorInterpolation(primitive, filter *svgNode, inherited ...string) (string, error) {
	for _, node := range []*svgNode{primitive, filter} {
		if node == nil { continue }
		value := strings.TrimSpace(nodeProperty(node, "color-interpolation-filters"))
		if value == "" || strings.EqualFold(value, "inherit") || strings.EqualFold(value, "unset") { continue }
		switch strings.ToLower(value) {
		case "initial":
			return "linearRGB", nil
		case "linearrgb", "auto":
			// "auto" permits the user agent to choose either supported
			// interpolation space. Choose linearRGB for deterministic output.
			return "linearRGB", nil
		case "srgb":
			return "sRGB", nil
		default:
			return "", fmt.Errorf("unsupported SVG color-interpolation-filters value %q", value)
		}
	}
	if len(inherited) > 0 {
		value := strings.TrimSpace(inherited[0])
		if value != "" && !strings.EqualFold(value, "inherit") && !strings.EqualFold(value, "unset") {
			switch strings.ToLower(value) {
			case "initial", "linearrgb", "auto":
				return "linearRGB", nil
			case "srgb":
				return "sRGB", nil
			default:
				return "", fmt.Errorf("unsupported SVG color-interpolation-filters value %q", value)
			}
		}
	}
	return "linearRGB", nil
}

func srgbToLinear(value float64) float64 {
	if value <= 0.04045 { return value / 12.92 }
	return math.Pow((value+0.055)/1.055, 2.4)
}

func linearToSRGB(value float64) float64 {
	if value <= 0.0031308 { return value * 12.92 }
	return 1.055*math.Pow(value, 1.0/2.4) - 0.055
}

// convertFilterSurfaceColorSpace converts premultiplied RGBA channels between
// encoded sRGB and linear-light RGB without changing alpha.
func convertFilterSurfaceColorSpace(dst, src *image.RGBA, toLinear bool) {
	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			si, di := src.PixOffset(x, y), dst.PixOffset(x, y)
			alpha := float64(src.Pix[si+3]) / 255
			if alpha == 0 {
				// When unpremultiplying a zero-alpha sample, its stored
				// premultiplied component is retained as the unassociated
				// component. This matters for feComposite arithmetic, which
				// can produce nonzero RGB with zero alpha and feed it to a
				// later primitive.
				for channel := 0; channel < 3; channel++ {
					value := float64(src.Pix[si+channel]) / 255
					var converted float64
					if toLinear { converted = srgbToLinear(value) } else { converted = linearToSRGB(value) }
					dst.Pix[di+channel] = filterByte(converted * 255)
				}
				dst.Pix[di+3] = 0
				continue
			}
			for channel := 0; channel < 3; channel++ {
				// Arithmetic feComposite may produce a component greater than
				// alpha. Preserve that component through the transfer function:
				// clamping the unassociated value to 1 or the result to alpha
				// would silently change the component-wise arithmetic result.
				straight := math.Max(0, float64(src.Pix[si+channel])/255/alpha)
				var converted float64
				if toLinear { converted = srgbToLinear(straight) } else { converted = linearToSRGB(straight) }
				dst.Pix[di+channel] = filterByte(converted * alpha * 255)
			}
			dst.Pix[di+3] = src.Pix[si+3]
		}
	}
}


// filterPrimitiveSecondaryInputBounds returns the required secondary input
// rectangle for primitives with a second input. The displacement map is
// sampled at each output pixel without spatial filtering, so its map input
// needs exactly the requested output rectangle.
func filterPrimitiveSecondaryInputBounds(primitive *svgNode, output image.Rectangle) (image.Rectangle, bool, error) {
	if primitive == nil {
		return image.Rectangle{}, false, fmt.Errorf("nil SVG filter primitive")
	}
	if output.Empty() {
		return image.Rectangle{}, true, nil
	}
	switch primitive.name {
	case "feDisplacementMap":
		return output, true, nil
	default:
		return image.Rectangle{}, false, nil
	}
}

// filterPrimitiveRequiredInputBounds computes a conservative device-space
// rectangle for the primary input needed by a requested output rectangle.
// For feDisplacementMap the secondary map input is the output rectangle
// itself; filterPrimitiveSecondaryInputBounds reports that dependency.
// Callers must retain the full filter region when ok is false. Returned
// rectangles are not clipped to source, primitive, or filter regions.
func filterPrimitiveRequiredInputBounds(primitive *svgNode, output image.Rectangle, transform matrix) (image.Rectangle, bool, error) {
	if primitive == nil {
		return image.Rectangle{}, false, fmt.Errorf("nil SVG filter primitive")
	}
	if output.Empty() {
		return image.Rectangle{}, true, nil
	}
	expand := func(x, y float64) (image.Rectangle, bool) {
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) || x < 0 || y < 0 {
			return image.Rectangle{}, false
		}
		minX, minY := math.Floor(float64(output.Min.X)-x), math.Floor(float64(output.Min.Y)-y)
		maxX, maxY := math.Ceil(float64(output.Max.X)+x), math.Ceil(float64(output.Max.Y)+y)
		if !finiteMatrixValue(minX) || !finiteMatrixValue(minY) || !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) ||
			minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true
	}
	switch primitive.name {
	case "feOffset":
		dx, err := parseFilterNumber(primitive.attrs["dx"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		dy, err := parseFilterNumber(primitive.attrs["dy"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		if math.Abs(dx) > 1e9 || math.Abs(dy) > 1e9 { return image.Rectangle{}, false, fmt.Errorf("SVG filter offset exceeds analysis limit") }
		deviceX, deviceY := transform.a*dx+transform.c*dy, transform.b*dx+transform.d*dy
		if !finiteMatrixValue(deviceX) || !finiteMatrixValue(deviceY) { return image.Rectangle{}, false, fmt.Errorf("non-finite SVG filter offset") }
		minX, minY := math.Floor(float64(output.Min.X)-deviceX), math.Floor(float64(output.Min.Y)-deviceY)
		maxX, maxY := math.Ceil(float64(output.Max.X)-deviceX), math.Ceil(float64(output.Max.Y)-deviceY)
		if minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false, nil
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true, nil
	case "feGaussianBlur":
		sx, sy, err := parseFilterDeviation(primitive.attrs["stdDeviation"])
		if err != nil { return image.Rectangle{}, false, err }
		if sx > 64 || sy > 64 { return image.Rectangle{}, false, fmt.Errorf("SVG filter blur deviation exceeds limit") }
		// gaussianKernel uses ceil(3*sigma) taps on each side.
		rx, ry := math.Ceil(3*sx), math.Ceil(3*sy)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feMorphology":
		rx, ry, err := parseFilterDeviation(primitive.attrs["radius"])
		if err != nil { return image.Rectangle{}, false, err }
		if rx > 32 || ry > 32 { return image.Rectangle{}, false, fmt.Errorf("SVG filter morphology radius exceeds limit") }
		// The implementation rounds fractional radii upward before applying
		// its rectangular neighborhood, so ceil is the safe support radius.
		rx, ry = math.Ceil(rx), math.Ceil(ry)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feConvolveMatrix":
		_, columns, rows, _, _, targetX, targetY, edgeMode, _, err := parseConvolveMatrix(primitive)
		if err != nil { return image.Rectangle{}, false, err }
		if edgeMode != "none" {
			// wrap and duplicate can read from the opposite/far edge of the
			// entire input surface, so they have no local finite dependency.
			return image.Rectangle{}, false, nil
		}
		unitX, unitY, _, err := parseConvolveKernelUnitLength(primitive)
		if err != nil { return image.Rectangle{}, false, err }
		stepXX, stepXY := transform.a*unitX, transform.b*unitX
		stepYX, stepYY := transform.c*unitY, transform.d*unitY
		minX, maxX, minY, maxY := 0.0, 0.0, 0.0, 0.0
		for _, kx := range []int{0, columns-1} {
			for _, ky := range []int{0, rows-1} {
				dx := float64(kx-targetX)*stepXX + float64(ky-targetY)*stepYX
				dy := float64(kx-targetX)*stepXY + float64(ky-targetY)*stepYY
				if !finiteMatrixValue(dx) || !finiteMatrixValue(dy) { return image.Rectangle{}, false, nil }
				minX, maxX = math.Min(minX, dx), math.Max(maxX, dx)
				minY, maxY = math.Min(minY, dy), math.Max(maxY, dy)
			}
		}
		// Kernel samples use bilinear interpolation when kernelUnitLength
		// produces fractional positions. One extra source pixel on each
		// side safely covers that interpolation footprint.
		return expand(math.Max(math.Abs(minX), math.Abs(maxX))+1,
			math.Max(math.Abs(minY), math.Abs(maxY))+1)
	case "feDisplacementMap":
		// Geometry depends on scale only. Channel selectors are validated by
		// filter execution; parseDisplacementMap's viewport-relative safety
		// limit must not be evaluated against this possibly tiny output rect.
		scale, err := parseFilterNumber(primitive.attrs["scale"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		// Channel values are in [0,255], so displacement is bounded by
		// +/- scale/2. Bilinear source sampling needs a one-pixel fringe.
		radius := math.Ceil(math.Abs(scale)/2) + 1
		return expand(radius, radius)
	case "feDropShadow":
		dx, err := parseFilterNumber(primitive.attrs["dx"], 2)
		if err != nil { return image.Rectangle{}, false, err }
		dy, err := parseFilterNumber(primitive.attrs["dy"], 2)
		if err != nil { return image.Rectangle{}, false, err }
		sx, sy, err := parseFilterDeviation(primitive.attrs["stdDeviation"])
		if err != nil { return image.Rectangle{}, false, err }
		if sx > 64 || sy > 64 { return image.Rectangle{}, false, fmt.Errorf("SVG drop shadow blur deviation exceeds limit") }
		if math.Abs(dx) > 1e9 || math.Abs(dy) > 1e9 { return image.Rectangle{}, false, fmt.Errorf("SVG drop shadow offset exceeds analysis limit") }
		deviceX, deviceY := transform.a*dx+transform.c*dy, transform.b*dx+transform.d*dy
		if !finiteMatrixValue(deviceX) || !finiteMatrixValue(deviceY) { return image.Rectangle{}, false, nil }
		rx, ry := math.Ceil(3*sx), math.Ceil(3*sy)
		blurX := math.Abs(transform.a)*rx + math.Abs(transform.c)*ry
		blurY := math.Abs(transform.b)*rx + math.Abs(transform.d)*ry
		minX := math.Floor(float64(output.Min.X)-deviceX-blurX)
		minY := math.Floor(float64(output.Min.Y)-deviceY-blurY)
		maxX := math.Ceil(float64(output.Max.X)-deviceX+blurX)
		maxY := math.Ceil(float64(output.Max.Y)-deviceY+blurY)
		limit := float64(int(^uint(0)>>1))
		if !finiteMatrixValue(minX) || !finiteMatrixValue(minY) || !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) ||
			minX < -limit || minY < -limit || maxX > limit || maxY > limit {
			return image.Rectangle{}, false, nil
		}
		shadowInput := image.Rect(int(minX), int(minY), int(maxX), int(maxY))
		// feDropShadow composites the original input over its generated
		// shadow, so both the direct input and the blurred/offset dependency
		// are required.
		return output.Union(shadowInput), true, nil
	default:
		// Multi-input, image-generating, and sampling primitives need
		// dependency-graph-aware analysis; do not guess a finite bound.
		return image.Rectangle{}, false, nil
	}
}

// rectangle for the primary input needed by a requested output rectangle.
// For feDisplacementMap the secondary map input is the output rectangle
// itself; filterPrimitiveSecondaryInputBounds reports that dependency.
// Callers must retain the full filter region when ok is false. Returned
// rectangles are not clipped to source, primitive, or filter regions.
func filterPrimitiveRequiredInputBounds(primitive *svgNode, output image.Rectangle, transform matrix) (image.Rectangle, bool, error) {
	if primitive == nil {
		return image.Rectangle{}, false, fmt.Errorf("nil SVG filter primitive")
	}
	if output.Empty() {
		return image.Rectangle{}, true, nil
	}
	expand := func(x, y float64) (image.Rectangle, bool) {
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) || x < 0 || y < 0 {
			return image.Rectangle{}, false
		}
		minX, minY := math.Floor(float64(output.Min.X)-x), math.Floor(float64(output.Min.Y)-y)
		maxX, maxY := math.Ceil(float64(output.Max.X)+x), math.Ceil(float64(output.Max.Y)+y)
		if !finiteMatrixValue(minX) || !finiteMatrixValue(minY) || !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) ||
			minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true
	}
	switch primitive.name {
	case "feOffset":
		dx, err := parseFilterNumber(primitive.attrs["dx"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		dy, err := parseFilterNumber(primitive.attrs["dy"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		if math.Abs(dx) > 1e9 || math.Abs(dy) > 1e9 { return image.Rectangle{}, false, fmt.Errorf("SVG filter offset exceeds analysis limit") }
		deviceX, deviceY := transform.a*dx+transform.c*dy, transform.b*dx+transform.d*dy
		if !finiteMatrixValue(deviceX) || !finiteMatrixValue(deviceY) { return image.Rectangle{}, false, fmt.Errorf("non-finite SVG filter offset") }
		minX, minY := math.Floor(float64(output.Min.X)-deviceX), math.Floor(float64(output.Min.Y)-deviceY)
		maxX, maxY := math.Ceil(float64(output.Max.X)-deviceX), math.Ceil(float64(output.Max.Y)-deviceY)
		if minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false, nil
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true, nil
	case "feGaussianBlur":
		sx, sy, err := parseFilterDeviation(primitive.attrs["stdDeviation"])
		if err != nil { return image.Rectangle{}, false, err }
		if sx > 64 || sy > 64 { return image.Rectangle{}, false, fmt.Errorf("SVG filter blur deviation exceeds limit") }
		// gaussianKernel uses ceil(3*sigma) taps on each side.
		rx, ry := math.Ceil(3*sx), math.Ceil(3*sy)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feMorphology":
		rx, ry, err := parseFilterDeviation(primitive.attrs["radius"])
		if err != nil { return image.Rectangle{}, false, err }
		if rx > 32 || ry > 32 { return image.Rectangle{}, false, fmt.Errorf("SVG filter morphology radius exceeds limit") }
		// The implementation rounds fractional radii upward before applying
		// its rectangular neighborhood, so ceil is the safe support radius.
		rx, ry = math.Ceil(rx), math.Ceil(ry)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feConvolveMatrix":
		_, columns, rows, _, _, targetX, targetY, edgeMode, _, err := parseConvolveMatrix(primitive)
		if err != nil { return image.Rectangle{}, false, err }
		if edgeMode != "none" {
			// wrap and duplicate can read from the opposite/far edge of the
			// entire input surface, so they have no local finite dependency.
			return image.Rectangle{}, false, nil
		}
		unitX, unitY, _, err := parseConvolveKernelUnitLength(primitive)
		if err != nil { return image.Rectangle{}, false, err }
		stepXX, stepXY := transform.a*unitX, transform.b*unitX
		stepYX, stepYY := transform.c*unitY, transform.d*unitY
		minX, maxX, minY, maxY := 0.0, 0.0, 0.0, 0.0
		for _, kx := range []int{0, columns-1} {
			for _, ky := range []int{0, rows-1} {
				dx := float64(kx-targetX)*stepXX + float64(ky-targetY)*stepYX
				dy := float64(kx-targetX)*stepXY + float64(ky-targetY)*stepYY
				if !finiteMatrixValue(dx) || !finiteMatrixValue(dy) { return image.Rectangle{}, false, nil }
				minX, maxX = math.Min(minX, dx), math.Max(maxX, dx)
				minY, maxY = math.Min(minY, dy), math.Max(maxY, dy)
			}
		}
		// Kernel samples use bilinear interpolation when kernelUnitLength
		// produces fractional positions. One extra source pixel on each
		// side safely covers that interpolation footprint.
		return expand(math.Max(math.Abs(minX), math.Abs(maxX))+1,
			math.Max(math.Abs(minY), math.Abs(maxY))+1)
	case "feDisplacementMap":
		scale, _, _, err := parseDisplacementMap(primitive, output)
		if err != nil { return image.Rectangle{}, false, err }
		// Channel values are in [0,255], so displacement is bounded by
		// +/- scale/2. Bilinear source sampling needs a one-pixel fringe.
		radius := math.Ceil(math.Abs(scale)/2) + 1
		return expand(radius, radius)
	default:
		// Multi-input, image-generating, and sampling primitives need
		// dependency-graph-aware analysis; do not guess a finite bound.
		return image.Rectangle{}, false, nil
	}
}

	if primitive == nil {
		return nil
	}
	switch primitive.name {
	case "feFlood", "feImage", "feTurbulence":
		return nil
	case "feMerge":
		inputs := make([]string, 0, len(primitive.children))
		for _, child := range primitive.children {
			if child.name == "feMergeNode" {
				inputs = append(inputs, child.attrs["in"])
			}
		}
		return inputs
	case "feBlend", "feComposite", "feDisplacementMap":
		return []string{primitive.attrs["in"], primitive.attrs["in2"]}
	default:
		return []string{primitive.attrs["in"]}
	}
}

func filterPrimitiveUsesPrimaryInput(primitive *svgNode) bool {
	if primitive == nil {
		return false
	}
	switch primitive.name {
	case "feFlood", "feImage", "feMerge", "feTurbulence":
		return false
	default:
		return true
	}
}

func filterNeedsSourceGraphic(filter *svgNode) bool {
	first := true
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" {
			continue
		}
		inputs := filterPrimitiveInputValues(primitive)
		if first {
			first = false
			if (primitive.name == "feBlend" || primitive.name == "feComposite" || primitive.name == "feDisplacementMap") && len(inputs) > 1 {
				// An omitted or unresolved first-primitive input falls back to
				// SourceGraphic. A later result name is a forward reference and
				// has the same fallback semantics.
				input := strings.TrimSpace(inputs[1])
				if input == "" || (input != "SourceGraphic" && input != "SourceAlpha" && input != "BackgroundImage" && input != "BackgroundAlpha" && input != "FillPaint" && input != "StrokePaint") {
					return true
				}
			}
			if primitive.name == "feMerge" {
				// Each feMergeNode has its own default input. Any omitted or
				// unresolved node input on the first primitive uses SourceGraphic.
				for _, raw := range inputs {
					input := strings.TrimSpace(raw)
					if input == "" || input == "SourceGraphic" || input == "SourceAlpha" ||
						(input != "BackgroundImage" && input != "BackgroundAlpha" && input != "FillPaint" && input != "StrokePaint") {
						return true
					}
				}
			} else if len(inputs) > 0 {
				input := strings.TrimSpace(inputs[0])
				if input == "" || input == "SourceGraphic" || input == "SourceAlpha" ||
					(input != "BackgroundImage" && input != "BackgroundAlpha" && input != "FillPaint" && input != "StrokePaint") {
					return true
				}
			}
		}
		for _, raw := range inputs {
			input := strings.TrimSpace(raw)
			if input == "SourceGraphic" || input == "SourceAlpha" {
				return true
			}
		}
	}
	return first
}

func allocateFilterPrimitiveAuxiliarySurface(budget *temporarySurfaceBudget, bounds image.Rectangle, releases *[]func()) (*image.RGBA, func(), error) {
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		return nil, nil, err
	}
	*releases = append(*releases, release)
	return surface, release, nil
}

func releaseFilterPrimitiveAuxiliarySurfaces(releases []func()) {
	for i := len(releases) - 1; i >= 0; i-- {
		releases[i]()
	}
}

func applySVGFilter(dst *image.RGBA, n *svgNode, parent svgStyle, m matrix, gradients map[string]*svgGradient, patterns map[string]*svgPattern, ids map[string]*svgNode, useStack, clipStack map[string]bool, budget *temporarySurfaceBudget, ref string) error {
	filter:=ids[ref]
	if filter==nil||filter.name!="filter" {return fmt.Errorf("%w: filter reference",ErrUnsupportedElement)}
	inheritedInterpolation := inheritedSVGStyleForNode(filter.parent).colorInterpolationFilters
	if budget.filterStack==nil {budget.filterStack=make(map[string]bool)}
	if budget.filterStack[ref] {return fmt.Errorf("cyclic SVG filter reference %q",ref)}
	if activeSVGReferenceDepth(useStack, clipStack, budget)>=maxSVGReferenceDepth {return ErrDocumentTooComplex}
	budget.filterStack[ref]=true
	defer delete(budget.filterStack,ref)
	filterMatrix := m
	viewportWidth, viewportHeight := budget.viewportWidth, budget.viewportHeight
	nestedViewportClip := false
	clipTransform := identity()
	clipX, clipY, clipWidth, clipHeight := 0.0, 0.0, 0.0, 0.0
	if n.name == "svg" {
		parentWidth, parentHeight := viewportWidth, viewportHeight
		if parentWidth <= 0 || parentHeight <= 0 {
			parentWidth, parentHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		physicalWidth, physicalHeight := nestedSVGViewportSizeInParent(n, parentWidth, parentHeight)
		viewportWidth, viewportHeight = physicalWidth, physicalHeight
		clipWidth, clipHeight = physicalWidth, physicalHeight
		clipX, clipY = nestedSVGViewportOrigin(n, parentWidth, parentHeight)
		_, hasWidth := n.attrs["width"]
		_, hasHeight := n.attrs["height"]
		_, _, _, _, hasViewBox, viewBoxErr := parseViewBox(n.attrs["viewBox"])
		if viewBoxErr != nil { return viewBoxErr }
		overflow := strings.TrimSpace(nodeProperty(n, "overflow"))
		nestedViewportClip = (hasWidth && hasHeight || hasViewBox) && physicalWidth > 0 && physicalHeight > 0 && !strings.EqualFold(overflow, "visible")
		_, _, viewBoxWidth, viewBoxHeight, hasViewBox, viewBoxErr := parseViewBox(n.attrs["viewBox"])
		if viewBoxErr != nil { return viewBoxErr }
		if hasViewBox {
			viewportWidth, viewportHeight = viewBoxWidth, viewBoxHeight
		}
		if raw := strings.TrimSpace(n.attrs["transform"]); raw != "" {
			local, transformErr := parseTransformList(raw)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			filterMatrix, transformErr = multiplyFiniteMatrices(filterMatrix, local)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		}
		clipTransform = m
		if raw := strings.TrimSpace(n.attrs["transform"]); raw != "" {
			local, transformErr := parseTransformList(raw)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			clipTransform, transformErr = multiplyFiniteMatrices(clipTransform, local)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		}
		var visible bool
		var transformErr error
		filterMatrix, visible, transformErr = nestedSVGViewportMatrix(n, filterMatrix, physicalWidth, physicalHeight, parentWidth, parentHeight)
		if transformErr != nil { return transformErr }
		if !visible { return nil }
	}
	// Reject unsupported primitive elements even when the computed filter
	// region is empty; clipping must not make invalid filter content succeed.
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" {
			continue
		}
		// Filter Effects permits descriptive children on every filter primitive.
		// Only the structured containers may additionally contain their
		// primitive-specific children; metadata payloads are intentionally opaque.
		structured := primitive.name == "feMerge" || primitive.name == "feComponentTransfer" ||
			primitive.name == "feDiffuseLighting" || primitive.name == "feSpecularLighting"
		for _, child := range primitive.children {
			if isSVGFilterInertChildElement(child.name) {
				continue
			}
			// Simple filter primitives permit animate and set children. The
			// structured containers have narrower, primitive-specific models
			// validated below (for example, feMerge permits script but not set).
			if !structured && (child.name == "animate" || child.name == "set" ||
				(primitive.name == "feImage" && child.name == "animateTransform")) {
				// feImage's content model additionally permits animateTransform.
				// This static renderer accepts the node but deliberately does not
				// evaluate its timeline.
				continue
			}
			if !structured {
				return fmt.Errorf("%w: filter primitive %s child %s", ErrUnsupportedElement, primitive.name, child.name)
			}
		}
		switch primitive.name {
		case "title", "desc", "metadata", "feGaussianBlur", "feColorMatrix", "feComponentTransfer",
			"feImage", "feTile", "feDisplacementMap", "feDropShadow", "feTurbulence",
			"feConvolveMatrix", "feMorphology", "feOffset", "feFlood", "feBlend",
			"feComposite", "feMerge", "feDiffuseLighting", "feSpecularLighting":
		default:
			return fmt.Errorf("%w: filter primitive %s", ErrUnsupportedElement, primitive.name)
		}
		// Validate nested primitive structure before an empty region can skip
		// execution-time checks.
		switch primitive.name {
		case "feDiffuseLighting", "feSpecularLighting":
			if _, err := parseSVGFilterLighting(primitive); err != nil { return err }
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feGaussianBlur", "feDropShadow":
			if _, _, err := parseFilterDeviation(primitive.attrs["stdDeviation"]); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feColorMatrix":
			mode := strings.TrimSpace(primitive.attrs["type"])
			if mode == "" { mode = "matrix" }
			if _, err := parseColorMatrixValues(mode, primitive.attrs["values"]); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feDisplacementMap":
			if _, _, _, err := parseDisplacementMap(primitive, dst.Bounds()); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feConvolveMatrix":
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(primitive); err != nil {
				return err
			}
			if _, _, _, err := parseConvolveKernelUnitLength(primitive); err != nil { return err }
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feTurbulence":
			if _, err := parseTurbulence(primitive, dst.Bounds()); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feComponentTransfer":
			if _, err := parseComponentTransfer(primitive); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feFlood":
			floodColor := nodeProperty(primitive, "flood-color")
			if strings.TrimSpace(floodColor) == "" { floodColor = "black" }
			if computedSVGFilterFloodColor(primitive) == nil { return fmt.Errorf("invalid SVG feFlood flood-color") }
			if _, err := parseFilterAlphaValue(nodeProperty(primitive, "flood-opacity"), 1); err != nil { return err }
		case "feBlend":
			mode := strings.TrimSpace(primitive.attrs["mode"])
			if mode == "" { mode = "normal" }
			if mode != "normal" && mode != "multiply" && mode != "screen" && mode != "darken" && mode != "lighten" &&
				mode != "color-dodge" && mode != "color-burn" && mode != "hard-light" && mode != "soft-light" &&
				mode != "difference" && mode != "exclusion" && mode != "overlay" &&
				mode != "hue" && mode != "saturation" && mode != "color" && mode != "luminosity" {
				return fmt.Errorf("unsupported SVG feBlend mode %q", mode)
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feComposite":
			operator := strings.TrimSpace(primitive.attrs["operator"])
			if operator == "" { operator = "over" }
			if operator != "over" && operator != "in" && operator != "out" && operator != "atop" && operator != "xor" && operator != "lighter" && operator != "arithmetic" {
				return fmt.Errorf("unsupported SVG feComposite operator %q", operator)
			}
			if operator == "arithmetic" {
				for _, key := range []string{"k1", "k2", "k3", "k4"} {
					value, err := parseCompositeCoefficient(primitive.attrs[key])
					if err != nil { return err }
				}
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feMorphology":
			rx, ry, err := parseFilterDeviation(primitive.attrs["radius"])
			if err != nil { return err }
			if rx > 32 || ry > 32 { return fmt.Errorf("SVG filter morphology radius exceeds limit") }
			operator := strings.TrimSpace(primitive.attrs["operator"])
			if operator == "" { operator = "erode" }
			if operator != "erode" && operator != "dilate" { return fmt.Errorf("unsupported SVG feMorphology operator %q", operator) }
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feDropShadow":
			dx, err := parseFilterNumber(primitive.attrs["dx"], 2)
			if err != nil { return err }
			dy, err := parseFilterNumber(primitive.attrs["dy"], 2)
			if err != nil { return err }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG feDropShadow offset exceeds viewport limit")
			}
			sx, sy, err := parseFilterDeviation(primitive.attrs["stdDeviation"])
			if err != nil { return err }
			if sx > 64 || sy > 64 { return fmt.Errorf("SVG feDropShadow blur deviation exceeds limit") }
			floodColor := nodeProperty(primitive, "flood-color")
			if strings.TrimSpace(floodColor) == "" { floodColor = "black" }
			if computedSVGFilterFloodColor(primitive) == nil { return fmt.Errorf("invalid SVG feDropShadow flood-color") }
			floodOpacity, err := parseFilterAlphaValue(nodeProperty(primitive, "flood-opacity"), 1)
			if err != nil { return err }
			if floodOpacity < 0 || floodOpacity > 1 { return fmt.Errorf("SVG feDropShadow flood-opacity must be between 0 and 1") }
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feOffset":
			dx, err := parseFilterNumber(primitive.attrs["dx"], 0)
			if err != nil { return err }
			dy, err := parseFilterNumber(primitive.attrs["dy"], 0)
			if err != nil { return err }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG filter offset exceeds viewport limit")
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feImage":
			// Validate placement metadata before decoding image data or allowing an
			// empty filter region to skip primitive execution.
			if err := validatePreserveAspectRatio(primitive); err != nil {
				return err
			}
			href := filterImageHref(primitive.attrs)
			switch {
			case isSVGDataURI(href):
				if err := validateFilterImageDataURI(href); err != nil {
					return err
				}			case strings.HasPrefix(href, "#") && len(href) > 1:
				id, validFragment := svgSameDocumentFragmentID(href)
				if !validFragment {
					return fmt.Errorf("invalid SVG feImage fragment reference %q", href)
				}
				if ids[id] == nil {
					return fmt.Errorf("unresolved SVG feImage reference %q", href)
				}
			default:				return fmt.Errorf("SVG feImage requires an internal fragment or supported image data URI")
			}
		case "feMerge":
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
			mergeNodes := 0
			for _, child := range primitive.children {
				if isSVGFilterInertChildElement(child.name) {
					continue
				}
				if child.name != "feMergeNode" {
					return fmt.Errorf("%w: feMerge child %s", ErrUnsupportedElement, child.name)
				}
				for _, nested := range child.children {
					if !isSVGFilterAnimationChildElement(nested.name) {
						return fmt.Errorf("%w: feMergeNode child %s", ErrUnsupportedElement, nested.name)
					}
				}
				mergeNodes++
				if mergeNodes > 32 {
					return ErrDocumentTooComplex
				}
			}
			if mergeNodes == 0 {
				return fmt.Errorf("SVG feMerge requires at least one feMergeNode")
			}
		}
        // Any non-keyword input string is a result reference. Forward and
        // unresolved references are not fatal: Filter Effects treats them
        // as if no result were specified, so execution falls back to the
        // primitive's default input.
	}
	if err := validateFilterImageReferenceCycles(filter, ids); err != nil { return err }
	region,err:=svgFilterRegion(dst.Bounds(),n,filter,filterMatrix,ids,viewportWidth,viewportHeight);if err!=nil{return err}
	if region.Empty() {
		// Preserve strict validation for invisible filters: compressed image
		// payloads must still decode successfully even when no pixels are drawn.
		for _, primitive := range filter.children {
			if primitive.name != "feImage" {
				continue
			}
			href := filterImageHref(primitive.attrs)
			if isSVGDataURI(href) {
				_, release, decodeErr := decodeFilterImageDataURI(href, budget)
				if decodeErr != nil {
					return decodeErr
				}
				release()
			}
		}
		return nil
	}
	// Filters that begin with an input-independent primitive can avoid
	// rendering SourceGraphic unless a later primitive explicitly references it.
	needsSource := filterNeedsSourceGraphic(filter)
	var source *image.RGBA
	if needsSource {
		var releaseSource func()
		source, releaseSource, err = budget.allocate(dst.Bounds())
		if err != nil { return err }
		defer releaseSource()
	}
	// Element/group opacity is composited after the filter, not baked into
	// SourceGraphic. This matters for primitives such as feFlood that do not
	// consume SourceGraphic at all.
	opacity:=styleFor(n,parent).opacity
	opacity=math.Max(0,math.Min(1,opacity))
	clone:=*n;clone.attrs=make(map[string]string,len(n.attrs))
	for k,v:=range n.attrs {if k!="filter" && k!="opacity"{clone.attrs[k]=v}}
	if raw,ok:=clone.attrs["style"];ok {decls:=cssDeclarations(raw);delete(decls,"filter");delete(decls,"opacity");var kept []string;for k,v:=range decls{kept=append(kept,k+":"+v)};clone.attrs["style"]=strings.Join(kept,";")}
	if needsSource {
		if err := renderNode(source, &clone, parent, m, gradients, patterns, ids, useStack, clipStack, budget); err != nil {
			return err
		}
		clipFilterSurface(source, region)
	}

	surfaces:=0
	releases:=make([]func(),0,32)
	defer func(){for i:=len(releases)-1;i>=0;i--{releases[i]()}}()
	results:=map[string]*image.RGBA{}
	resultRegions:=map[string]image.Rectangle{}
	current:=source
	currentRegion:=region
	var sourceAlpha *image.RGBA
	paintInputs := make(map[string]*image.RGBA, 2)
	var emptyBackground *image.RGBA
	transparentBackground := func() (*image.RGBA, error) {
		if emptyBackground != nil {
			return emptyBackground, nil
		}
		var release func()
		var allocErr error
		emptyBackground, release, allocErr = budget.allocate(dst.Bounds())
		if allocErr != nil {
			return nil, allocErr
		}
		releases = append(releases, release)
		return emptyBackground, nil
	}
	materializePaint := func(name string) (*image.RGBA, error) {
		if img := paintInputs[name]; img != nil { return img, nil }
		paintSurface, releasePaint, allocErr := budget.allocate(dst.Bounds())
		if allocErr != nil { return nil, allocErr }
		paintNode := *n
		paintNode.attrs = make(map[string]string, len(n.attrs))
		for key, value := range n.attrs {
			if key != "filter" && key != "opacity" { paintNode.attrs[key] = value }
		}
		property := "stroke"
		if name == "StrokePaint" { property = "fill" }
		paintNode.attrs[property] = "none"
		declarations := cssDeclarations(paintNode.attrs["style"])
		delete(declarations, "filter")
		delete(declarations, "opacity")
		declarations[property] = "none"
		kept := make([]string, 0, len(declarations))
		for key, value := range declarations { kept = append(kept, key+":"+value) }
		paintNode.attrs["style"] = strings.Join(kept, ";")
		if renderErr := renderNode(paintSurface, &paintNode, parent, m, gradients, patterns, ids, useStack, clipStack, budget); renderErr != nil {
			releasePaint()
			return nil, renderErr
		}
		clipFilterSurface(paintSurface, region)
		paintInputs[name] = paintSurface
		releases = append(releases, releasePaint)
		return paintSurface, nil
	}
	// BackgroundImage and BackgroundAlpha must resolve against one scope
	// snapshot for the lifetime of this filter invocation. In particular, a
	// nested feImage render may temporarily push another background context;
	// it must not cause later primitives in the caller's filter to switch
	// backdrop frames.
	var backgroundFrameResolved bool
	var backgroundSurface *image.RGBA
	var backgroundAlphaInput *image.RGBA
	lookup:=func(name string)(*image.RGBA,error){
		name=strings.TrimSpace(name)
		if name==""||name=="SourceGraphic"{return source,nil}
		if name=="SourceAlpha" {
			if sourceAlpha!=nil{return sourceAlpha,nil}
			var release func()
			var allocErr error
			sourceAlpha,release,allocErr=budget.allocate(dst.Bounds());if allocErr!=nil{return nil,allocErr}
			for y:=dst.Bounds().Min.Y;y<dst.Bounds().Max.Y;y++{for x:=dst.Bounds().Min.X;x<dst.Bounds().Max.X;x++{si,di:=source.PixOffset(x,y),sourceAlpha.PixOffset(x,y);sourceAlpha.Pix[di+3]=source.Pix[si+3]}}
			releases=append(releases,release)
			return sourceAlpha,nil
		}
		if name == "FillPaint" || name == "StrokePaint" { return materializePaint(name) }
		if name == "BackgroundImage" || name == "BackgroundAlpha" {
			if !backgroundFrameResolved {
				if frame := activeBackgroundFrame(budget); frame != nil {
					// Pin the surface itself, not just its context: nested
					// rendering may temporarily replace fields on a context.
					backgroundSurface = frame.surface
				}
				backgroundFrameResolved = true
			}
			if backgroundSurface == nil {
				return transparentBackground()
			}
			if name == "BackgroundImage" {
				return backgroundSurface, nil
			}
			if backgroundAlphaInput != nil {
				return backgroundAlphaInput, nil
			}
			backgroundAlpha, releaseAlpha, allocErr := makeBackgroundAlphaSurface(budget, dst.Bounds(), backgroundSurface)
			if allocErr != nil { return nil, allocErr }
			backgroundAlphaInput = backgroundAlpha
			releases = append(releases, releaseAlpha)
			return backgroundAlphaInput, nil
		}
		if img:=results[name];img!=nil{return img,nil}
		// A missing result (including a forward reference) is treated as
		// though no input were specified. At this point current is the
		// preceding primitive result, or SourceGraphic for the first one.
		return current,nil
	}
	for _,p:=range filter.children {
		if p.name=="title"||p.name=="desc"||p.name=="metadata"{continue}
		// display:none removes a renderable filter primitive from the rendering tree;
		// it contributes no result and leaves the preceding filter input unchanged.
		if strings.EqualFold(nodeProperty(p,"display"),"none") { continue }
		primitiveErr := func() error {
			var pendingRelease func()
			defer func() { if pendingRelease != nil { pendingRelease() } }()
			var auxiliaryReleases []func()
			defer func() { releaseFilterPrimitiveAuxiliarySurfaces(auxiliaryReleases) }()
			allocateAuxiliarySurface := func() (*image.RGBA, func(), error) {
				return allocateFilterPrimitiveAuxiliarySurface(budget, dst.Bounds(), &auxiliaryReleases)
			}
			allocatePrimitiveSurface := func() (*image.RGBA, func(), error) {
				surface, releaseSurface, allocErr := budget.allocate(dst.Bounds())
				if allocErr == nil { pendingRelease = releaseSurface }
				return surface, releaseSurface, allocErr
			}
			if surfaces>=32{return ErrDocumentTooComplex}
			var in1 *image.RGBA
		if filterPrimitiveUsesPrimaryInput(p) {
			if strings.TrimSpace(p.attrs["in"]) == "" {
				in1 = current
			} else {
				in1, err = lookup(p.attrs["in"])
				if err != nil {
					return err
				}
			}
		}
		defaultPrimitiveRegion := filterPrimitiveInputRegion(p, currentRegion, region, resultRegions)
		primitiveRegion, regionErr := svgFilterPrimitiveRegion(dst.Bounds(), region, defaultPrimitiveRegion, n, filter, p, m, ids, viewportWidth, viewportHeight)
		if regionErr != nil { return regionErr }
		var out *image.RGBA
		var release func()
		switch p.name {
		case "feGaussianBlur":
			sx, sy, e := parseFilterDeviation(p.attrs["stdDeviation"])
			if e != nil { return e }
			if sx > 64 || sy > 64 { return fmt.Errorf("SVG filter blur deviation exceeds limit") }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			blurInput := in1
			var releaseLinearInput func()
			if colorSpace == "linearRGB" && (sx != 0 || sy != 0) {
				blurInput, releaseLinearInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(blurInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseLinearInput != nil { releaseLinearInput() }
				return err
			}
			if sx == 0 && sy == 0 {
				copyFilterSurface(out, in1)
			} else if sx == 0 || sy == 0 {
				gaussianBlurRGBAOneAxis(out, blurInput, sx, sy)
			} else {
				tmp, releaseTmp, e := allocateAuxiliarySurface()
				if e != nil {
					release()
					if releaseLinearInput != nil { releaseLinearInput() }
					return e
				}
				gaussianBlurRGBA(out, tmp, blurInput, sx, sy)
				releaseTmp()
			}
			if releaseLinearInput != nil {
				releaseLinearInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}

		case "feColorMatrix":
			mode := strings.TrimSpace(p.attrs["type"])
			if mode == "" { mode = "matrix" }
			values, e := parseColorMatrixValues(mode, p.attrs["values"])
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			matrixInput := in1
			var releaseInput func()
			if colorSpace == "linearRGB" {
				matrixInput, releaseInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(matrixInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil { if releaseInput != nil { releaseInput() }; return err }
			applyColorMatrix(out, matrixInput, mode, values)
			if releaseInput != nil {
				releaseInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feComponentTransfer":
			functions, e := parseComponentTransfer(p)
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			transferInput := in1
			var releaseInput func()
			if colorSpace == "linearRGB" {
				transferInput, releaseInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(transferInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil { if releaseInput != nil { releaseInput() }; return err }
			applyComponentTransfer(out, transferInput, functions)
			if releaseInput != nil {				releaseInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feImage":
			// opacity is a non-inherited compositing property on the feImage
			// primitive. Keep it off the referenced subtree and apply it once
			// to the completed primitive surface below.
			primitiveOpacity := 1.0
			if raw, ok := styleProperty(p, "opacity"); ok {
				primitiveOpacity = parseOpacity(raw, 1)
			}
			href := filterImageHref(p.attrs)
			if strings.HasPrefix(href, "data:") {
				decoded, releaseDecoded, decodeErr := decodeFilterImageDataURIForRegion(href, budget, primitiveRegion.Dx(), primitiveRegion.Dy())
				if decodeErr != nil { return decodeErr }
				out, release, err = allocatePrimitiveSurface()
				if err != nil { releaseDecoded(); return err }
				if err = drawFilterRaster(out, decoded, primitiveRegion, p.attrs["preserveAspectRatio"]); err != nil {
					release()
					releaseDecoded()
					return err
				}
				releaseDecoded()
			} else {
				id, validFragment := svgSameDocumentFragmentID(href)
				if !validFragment { return fmt.Errorf("SVG feImage requires a valid internal fragment or supported image data URI") }
				target := ids[id]
				if target == nil { return fmt.Errorf("unresolved SVG feImage reference %q", href) }
				if useStack == nil { useStack = make(map[string]bool) }
				stackKey := "feImage:" + id
				if useStack[stackKey] { return fmt.Errorf("cyclic SVG feImage reference %q", href) }
				if activeSVGReferenceDepth(useStack, clipStack, budget) >= maxSVGReferenceDepth { return ErrDocumentTooComplex }				out, release, err = allocatePrimitiveSurface(); if err != nil { return err }
				instance := target
				if target.name == "symbol" {
					// A symbol is a reusable template. feImage's use-like
					// reference establishes a viewport sized by the primitive.
					clone := *target
					clone.name = "svg"
					clone.attrs = make(map[string]string, len(target.attrs)+4)
					for key, value := range target.attrs { clone.attrs[key] = value }
					for _, key := range []string{"x", "y", "width", "height"} {
						if value, ok := p.attrs[key]; ok { clone.attrs[key] = value }
					}
					instance = &clone
				}
				renderErr := renderFeImageFragment(out, primitiveRegion, useStack, stackKey, release, func() error {
						// A same-document feImage reference is rendered with use-element semantics:
					// referenced content inherits presentation properties from the feImage host,
					// not from the referenced element's original DOM parent. opacity is not
					// inherited; it is composited once on the resulting feImage surface.
					fragmentStyle := styleFor(p, parent)
					fragmentStyle.opacity = 1
					return renderNode(out, instance, fragmentStyle, m, gradients, patterns, ids, useStack, clipStack, budget)
				})
				if renderErr != nil { return renderErr }
			}
			if primitiveOpacity < 1 {
				if primitiveOpacity < 0 { primitiveOpacity = 0 }
				for i := 0; i < len(out.Pix); i += 4 {
					out.Pix[i] = uint8(math.Round(float64(out.Pix[i]) * primitiveOpacity))
					out.Pix[i+1] = uint8(math.Round(float64(out.Pix[i+1]) * primitiveOpacity))
					out.Pix[i+2] = uint8(math.Round(float64(out.Pix[i+2]) * primitiveOpacity))
					out.Pix[i+3] = uint8(math.Round(float64(out.Pix[i+3]) * primitiveOpacity))
				}
			}
		case "feTile":
			out, release, err = allocatePrimitiveSurface(); if err != nil { return err }
			tileInputRegion := filterTileInputRegion(p.attrs["in"], currentRegion, region, resultRegions)
			tileFilterSurface(out, in1, tileInputRegion)
		case "feDisplacementMap":
			in2 := current
			if strings.TrimSpace(p.attrs["in2"]) != "" {
				in2, err = lookup(p.attrs["in2"])
				if err != nil { return err }
			}
			scale, xChannel, yChannel, e := parseDisplacementMap(p, dst.Bounds())
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			displacementMap := in2
			var releaseMap func()
			if colorSpace == "linearRGB" {
				// Filter Effects applies color-interpolation-filters to in2 only.
				// The displaced source image in1 remains in its existing color space.
				displacementMap, releaseMap, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(displacementMap, in2, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseMap != nil { releaseMap() }
				return err
			}
			displacementMapRGBA(out, in1, displacementMap, scale, xChannel, yChannel)
			if releaseMap != nil { releaseMap() }
		case "feDropShadow":
			dx, e := parseFilterNumber(p.attrs["dx"], 2)
			if e != nil { return e }
			dy, e := parseFilterNumber(p.attrs["dy"], 2)
			if e != nil { return e }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG feDropShadow offset exceeds viewport limit")
			}
			sx, sy, e := parseFilterDeviation(p.attrs["stdDeviation"])
			if e != nil { return e }
			if sx > 64 || sy > 64 { return fmt.Errorf("SVG feDropShadow blur deviation exceeds limit") }
			floodColor := nodeProperty(p, "flood-color")
			if strings.TrimSpace(floodColor) == "" { floodColor = "black" }
			parsedColor := computedSVGFilterFloodColor(p)
			if parsedColor == nil { return fmt.Errorf("invalid SVG feDropShadow flood-color") }
			floodOpacity, e := parseFilterAlphaValue(nodeProperty(p, "flood-opacity"), 1)
			if e != nil { return e }
			if floodOpacity < 0 || floodOpacity > 1 { return fmt.Errorf("SVG feDropShadow flood-opacity must be between 0 and 1") }
			shadowColor := color.NRGBAModel.Convert(parsedColor).(color.NRGBA)
			shadowColor.A = filterByte(float64(shadowColor.A) * floodOpacity)
			out, release, err = allocatePrimitiveSurface()
			if err != nil { return err }
			alphaReleaseIndex := len(auxiliaryReleases)
			alphaSurface, releaseAlpha, e := allocateAuxiliarySurface()
			if e != nil { release(); return e }
			for y := in1.Bounds().Min.Y; y < in1.Bounds().Max.Y; y++ {
				for x := in1.Bounds().Min.X; x < in1.Bounds().Max.X; x++ {
					si, di := in1.PixOffset(x, y), alphaSurface.PixOffset(x, y)
					alphaSurface.Pix[di+3] = in1.Pix[si+3]
				}
			}
			if sx == 0 && sy == 0 {
				copyFilterSurface(out, alphaSurface)
			} else if sx == 0 || sy == 0 {
				gaussianBlurRGBAOneAxis(out, alphaSurface, sx, sy)
			} else {
				blurTmp, releaseBlurTmp, blurErr := allocateAuxiliarySurface()
				if blurErr != nil { releaseAlpha(); release(); return blurErr }
				gaussianBlurRGBA(out, blurTmp, alphaSurface, sx, sy)
				releaseBlurTmp()
			}
			// offsetRGBAFloat writes all destination pixels, including transparent
			// samples, so clearing this full surface first is redundant.
			offsetRGBAFloat(alphaSurface, out, dx, dy)
			// The blurred surface is no longer needed after offsetting. Promote
			// the offset surface to the primitive output instead of copying every
			// pixel back into the original allocation.
			oldRelease := release
			out, release = alphaSurface, releaseAlpha
			// The auxiliary alpha surface becomes the primitive output. Remove
			// its callback from the auxiliary cleanup list and transfer ownership
			// to the primitive's pending/output release path.
			auxiliaryReleases = append(auxiliaryReleases[:alphaReleaseIndex], auxiliaryReleases[alphaReleaseIndex+1:]...)
			pendingRelease = releaseAlpha
			oldRelease()
			for y := out.Bounds().Min.Y; y < out.Bounds().Max.Y; y++ {
				for x := out.Bounds().Min.X; x < out.Bounds().Max.X; x++ {
					i := out.PixOffset(x, y)
					a := float64(out.Pix[i+3]) / 255 * float64(shadowColor.A) / 255
					out.Pix[i] = filterByte(float64(shadowColor.R) * a)
					out.Pix[i+1] = filterByte(float64(shadowColor.G) * a)
					out.Pix[i+2] = filterByte(float64(shadowColor.B) * a)
					out.Pix[i+3] = filterByte(a * 255)
				}
			}
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { release(); return e }
			if colorSpace == "linearRGB" {
				// Drop-shadow compositing is performed in the primitive's filter
				// color space, just like the other color-sensitive filter ops.
				sourceLinear, releaseSourceLinear, linearErr := allocateAuxiliarySurface()
				if linearErr != nil { release(); return linearErr }
				convertFilterSurfaceColorSpace(out, out, true)
				convertFilterSurfaceColorSpace(sourceLinear, in1, true)
				mergeFilterSurface(out, sourceLinear)
				convertFilterSurfaceColorSpace(out, out, false)
				releaseSourceLinear()
			} else {
				mergeFilterSurface(out, in1)
			}
		case "feTurbulence":
			cfg, e := parseTurbulence(p, dst.Bounds())
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			out, release, err = allocatePrimitiveSurface(); if err != nil { return err }
			cfg.stitch = strings.TrimSpace(p.attrs["stitchTiles"]) == "stitch"
			cfg.tile = primitiveRegion
			renderTurbulence(out, cfg)
			if colorSpace == "linearRGB" {
				// Turbulence channel values are generated in the primitive's
				// interpolation space; convert linearRGB output to the renderer's
				// sRGB storage representation before exposing the result.
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feConvolveMatrix":
			kernel, columns, rows, divisor, bias, targetX, targetY, edgeMode, preserveAlpha, e := parseConvolveMatrix(p)
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			convolveInput := in1
			var releaseInput func()
			if colorSpace == "linearRGB" {
				convolveInput, releaseInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(convolveInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseInput != nil { releaseInput() }
				return err
			}
			unitX, unitY, hasUnitLength, unitErr := parseConvolveKernelUnitLength(p)
			if unitErr != nil {
				release()
				if releaseInput != nil { releaseInput() }
				return unitErr
			}
			if hasUnitLength {
				unitMatrix, matrixErr := convolvePrimitiveUnitMatrix(n, filter, m, ids)
				if matrixErr != nil {
					release()
					if releaseInput != nil { releaseInput() }
					return matrixErr
				}
				stepX := matrix{a: unitMatrix.a * unitX, b: unitMatrix.b * unitX}
				stepY := matrix{a: unitMatrix.c * unitY, b: unitMatrix.d * unitY}
				if !stepX.finite() || !stepY.finite() {
					release()
					if releaseInput != nil { releaseInput() }
					return fmt.Errorf("non-finite SVG feConvolveMatrix kernelUnitLength transform")
				}
				convolveMatrixRGBAWithUnitLength(out, convolveInput, kernel, columns, rows, divisor, bias, targetX, targetY, edgeMode, preserveAlpha, stepX, stepY)
			} else {
				convolveMatrixRGBA(out, convolveInput, kernel, columns, rows, divisor, bias, targetX, targetY, edgeMode, preserveAlpha)
			}
			if releaseInput != nil {
				releaseInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feMorphology":
			radiusX, radiusY, e := parseFilterDeviation(p.attrs["radius"])
			if e != nil { return e }
			if radiusX > 32 || radiusY > 32 { return fmt.Errorf("SVG filter morphology radius exceeds limit") }
			operator := strings.TrimSpace(p.attrs["operator"])
			if operator == "" { operator = "erode" }
			if operator != "erode" && operator != "dilate" { return fmt.Errorf("unsupported SVG feMorphology operator %q", operator) }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			rx, ry := int(math.Ceil(radiusX)), int(math.Ceil(radiusY))
			morphologyInput := in1
			var releaseInput func()
			if colorSpace == "linearRGB" && (rx != 0 || ry != 0) {
				morphologyInput, releaseInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(morphologyInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseInput != nil { releaseInput() }
				return err
			}
			if rx == 0 && ry == 0 {
				copyFilterSurface(out, morphologyInput)
			} else if rx == 0 || ry == 0 {
				morphologyRGBAOneAxis(out, morphologyInput, max(rx, ry), rx != 0, operator == "dilate")
			} else {
				tmp, releaseTmp, allocErr := allocateAuxiliarySurface()
				if allocErr != nil {
					release()
					if releaseInput != nil { releaseInput() }
					return allocErr
				}
				morphologyRGBA(out, tmp, morphologyInput, rx, ry, operator == "dilate")
				releaseTmp()
			}
			if releaseInput != nil {
				releaseInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feOffset":
			dx, e := parseFilterNumber(p.attrs["dx"], 0)
			if e != nil { return e }
			dy, e := parseFilterNumber(p.attrs["dy"], 0)
			if e != nil { return e }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG filter offset exceeds viewport limit")
			}
			// color-interpolation-filters does not affect feOffset. In
			// particular, fractional sampling must not be gamma-converted:
			// offset is a geometric resampling operation, not a color operation.
			out, release, err = allocatePrimitiveSurface()
			if err != nil { return err }
			offsetRGBAFloat(out, in1, dx, dy)
		case "feFlood":
			raw:=nodeProperty(p,"flood-color");if strings.TrimSpace(raw)==""{raw="black"}
			col:=computedSVGFilterFloodColor(p);if col==nil{return fmt.Errorf("invalid SVG feFlood flood-color")}
			alpha,e:=parseFilterAlphaValue(nodeProperty(p,"flood-opacity"),1);if e!=nil{return e}
			alpha=math.Max(0,math.Min(1,alpha))
			out,release,err=allocatePrimitiveSurface();if err!=nil{return err}
			nrgba:=color.NRGBAModel.Convert(col).(color.NRGBA);nrgba.A=uint8(math.Round(float64(nrgba.A)*alpha))
			for y:=out.Bounds().Min.Y;y<out.Bounds().Max.Y;y++{for x:=out.Bounds().Min.X;x<out.Bounds().Max.X;x++{blend(out,x,y,nrgba)}}
		case "feBlend":
			in2 := current
			if strings.TrimSpace(p.attrs["in2"]) != "" {
				in2, err = lookup(p.attrs["in2"])
				if err != nil { return err }
			}
			mode := strings.TrimSpace(p.attrs["mode"])
			if mode == "" { mode = "normal" }
			if mode != "normal" && mode != "multiply" && mode != "screen" && mode != "darken" && mode != "lighten" &&
				mode != "color-dodge" && mode != "color-burn" && mode != "hard-light" && mode != "soft-light" &&
				mode != "difference" && mode != "exclusion" && mode != "overlay" && mode != "hue" && mode != "saturation" &&
				mode != "color" && mode != "luminosity" {
				return fmt.Errorf("unsupported SVG feBlend mode %q", mode)			}
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			blendA, blendB := in1, in2
			var releaseA, releaseB func()
			if colorSpace == "linearRGB" {
				blendA, releaseA, e = allocateAuxiliarySurface()
				if e != nil { return e }
				blendB, releaseB, e = allocateAuxiliarySurface()
				if e != nil { releaseA(); return e }
				convertFilterSurfaceColorSpace(blendA, in1, true)
				convertFilterSurfaceColorSpace(blendB, in2, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseA != nil { releaseA() }
				if releaseB != nil { releaseB() }
				return err
			}
			if p.attrs["no-composite"] == "no-composite" {
				blendFilterSurfacesNoComposite(out, blendA, blendB, mode)
			} else {
				blendFilterSurfaces(out, blendA, blendB, mode)
			}
			if releaseA != nil {
				releaseA()
				releaseB()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feComposite":
			in2 := current
			if strings.TrimSpace(p.attrs["in2"]) != "" {
				in2, err = lookup(p.attrs["in2"])
				if err != nil { return err }
			}
			op:=strings.TrimSpace(p.attrs["operator"]);if op==""{op="over"}
			if op!="over"&&op!="in"&&op!="out"&&op!="atop"&&op!="xor"&&op!="lighter"&&op!="arithmetic"{return fmt.Errorf("unsupported SVG feComposite operator %q",op)}
			ks:=[4]float64{}
			if op=="arithmetic"{for i,key:=range []string{"k1","k2","k3","k4"}{ks[i],e=parseCompositeCoefficient(p.attrs[key]);if e!=nil{return e}}}
			compositeA,compositeB:=in1,in2
			var releaseA,releaseB func()
			colorSpace,e:=filterColorInterpolation(p, filter, inheritedInterpolation);if e!=nil{return e}
			// Porter-Duff operators combine premultiplied color channels just
			// like arithmetic compositing. Convert both inputs to the selected
			// interpolation space before applying any feComposite operator.
			if colorSpace=="linearRGB" {
				compositeA,releaseA,e=allocateAuxiliarySurface();if e!=nil{return e}
				compositeB,releaseB,e=allocateAuxiliarySurface();if e!=nil{releaseA();return e}
				convertFilterSurfaceColorSpace(compositeA,in1,true)
				convertFilterSurfaceColorSpace(compositeB,in2,true)
			}
			out,release,err=allocatePrimitiveSurface()
			if err!=nil {if releaseA!=nil{releaseA()};if releaseB!=nil{releaseB()};return err}
			compositeFilterSurfaces(out,compositeA,compositeB,op,ks)
			if releaseA!=nil {
				releaseA();releaseB()
				convertFilterSurfaceColorSpace(out,out,false)
			}
		case "feSpecularLighting":
			parameters, parseErr := parseSVGFilterLighting(p)
			if parseErr != nil { return parseErr }
			if colorErr := resolveSVGFilterLightingColor(p, &parameters); colorErr != nil { return colorErr }
			colorSpace, colorErr := filterColorInterpolation(p, filter, inheritedInterpolation)
			if colorErr != nil { return colorErr }
			out, release, err = allocatePrimitiveSurface()
			if err != nil { return err }
			snapshot, _, snapshotErr := allocateAuxiliarySurface()
			if snapshotErr != nil {
				release()
				return snapshotErr
			}
			copyFilterSurface(snapshot, in1)
			if err = renderSVGFilterSpecularLightingInternal(out, snapshot, parameters, m, colorSpace, false); err != nil {
				release()
				return err
			}
		case "feDiffuseLighting":
			parameters, parseErr := parseSVGFilterLighting(p)
			if parseErr != nil { return parseErr }
			if colorErr := resolveSVGFilterLightingColor(p, &parameters); colorErr != nil { return colorErr }
			colorSpace, colorErr := filterColorInterpolation(p, filter, inheritedInterpolation)
			if colorErr != nil { return colorErr }
			out, release, err = allocatePrimitiveSurface()
			if err != nil { return err }
			snapshot, _, snapshotErr := allocateAuxiliarySurface()
			if snapshotErr != nil {
				release()
				return snapshotErr
			}
			copyFilterSurface(snapshot, in1)
			if err = renderSVGFilterDiffuseLightingInternal(out, snapshot, parameters, m, colorSpace, false); err != nil {
				release()
				return err
			}
		case "feMerge":
			colorSpace, colorErr := filterColorInterpolation(p, filter, inheritedInterpolation)
			if colorErr != nil { return colorErr }
			out,release,err=allocatePrimitiveSurface();if err!=nil{return err}
			var mergeInputScratch *image.RGBA
			if colorSpace == "linearRGB" {
				mergeInputScratch, _, err = allocateAuxiliarySurface()
				if err != nil {
					release()
					return err
				}
			}
			mergeNodes:=0
			for _,child:=range p.children {
				if isSVGFilterInertChildElement(child.name) { continue }
				if child.name!="feMergeNode"{release();return fmt.Errorf("%w: feMerge child %s",ErrUnsupportedElement,child.name)}
				mergeNodes++;if mergeNodes>32{release();return ErrDocumentTooComplex}
				input:=current
				if strings.TrimSpace(child.attrs["in"])!="" {input,err=lookup(child.attrs["in"]);if err!=nil{release();return err}}
				if mergeInputScratch != nil {
					convertFilterSurfaceColorSpace(mergeInputScratch, input, true)
					input = mergeInputScratch
				}
				mergeFilterSurface(out,input)
			}
			if mergeNodes==0{release();return fmt.Errorf("SVG feMerge requires at least one feMergeNode")}
			if mergeInputScratch != nil {
				convertFilterSurfaceColorSpace(out, out, false)
			}
		default:
			return fmt.Errorf("%w: filter primitive %s",ErrUnsupportedElement,p.name)
		}
 		clipFilterSurface(out, primitiveRegion)
			surfaces++;releases=append(releases,release);pendingRelease=nil;current=out
			currentRegion = primitiveRegion
			if name:=strings.TrimSpace(p.attrs["result"]);name!=""{results[name]=out;resultRegions[name]=primitiveRegion}
			return nil
		}()
		if primitiveErr != nil { return primitiveErr }
	}
	// The viewport transform is constant for the whole filter surface. Build
	// its inverse once rather than recomputing a matrix determinant per pixel.
	var clipInverse affineInverse
	clipInverseOK := !nestedViewportClip
	if nestedViewportClip {
		clipInverse, clipInverseOK = newAffineInverse(clipTransform)
	}
	for y:=region.Min.Y;y<region.Max.Y;y++{for x:=region.Min.X;x<region.Max.X;x++{
		if nestedViewportClip {
			if !clipInverseOK { continue }
			ux, uy, ok := clipInverse.point(clipTransform, float64(x)+0.5, float64(y)+0.5)
			if !ok || ux < clipX || ux >= clipX+clipWidth || uy < clipY || uy >= clipY+clipHeight { continue }
		}
		i:=current.PixOffset(x,y);a:=current.Pix[i+3];if a==0 || opacity==0{continue}
		outA:=uint8(math.Round(float64(a)*opacity))
		blend(dst,x,y,color.NRGBA{R:uint8(min(255,uint32(current.Pix[i])*255/uint32(a))),G:uint8(min(255,uint32(current.Pix[i+1])*255/uint32(a))),B:uint8(min(255,uint32(current.Pix[i+2])*255/uint32(a))),A:outA})
	}}
	return nil
}


func nestedSVGViewportContains(transform matrix, x, y, width, height, px, py float64) bool {
	inverse, ok := newAffineInverse(transform)
	if !ok { return false }
	ux, uy, ok := inverse.point(transform, px, py)
	return ok && ux >= x && ux < x+width && uy >= y && uy < y+height
}

func svgFilterRegion(viewport image.Rectangle,n,filter *svgNode,m matrix,ids map[string]*svgNode,viewportWidth,viewportHeight float64)(image.Rectangle,error){
 if n == nil { return image.Rectangle{}, fmt.Errorf("SVG filter region requires a target node") }
 if filter == nil { return image.Rectangle{}, fmt.Errorf("SVG filter region requires a filter node") }
 units:=strings.TrimSpace(filter.attrs["filterUnits"]);if units==""{units="objectBoundingBox"};if units!="objectBoundingBox"&&units!="userSpaceOnUse"{return image.Rectangle{},fmt.Errorf("unsupported filterUnits %q",units)}
 // Validate explicit values before geometry can short-circuit an empty target.
 for _, key := range []string{"x","y","width","height"} {
  raw:=strings.TrimSpace(filter.attrs[key]);if raw==""{continue}
  if strings.HasSuffix(raw,"%") { raw=strings.TrimSpace(strings.TrimSuffix(raw,"%"));if raw=="" { return image.Rectangle{},fmt.Errorf("invalid SVG filter number %q",filter.attrs[key]) } }
  if _,err:=parseFilterNumber(raw,0);err!=nil{return image.Rectangle{},err}
 }
 bounds,err:=nodeGeometryBounds(n,ids,make(map[string]bool));if err!=nil{return image.Rectangle{},err}
 if !bounds.valid||bounds.maxX<=bounds.minX||bounds.maxY<=bounds.minY{return image.Rectangle{},nil}
 target:=identity()
 if n.name != "svg" { target,err=nodeTransform(n);if err!=nil{return image.Rectangle{},fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)} }
 width,height:=bounds.maxX-bounds.minX,bounds.maxY-bounds.minY
 base,composeErr:=multiplyFiniteMatrices(m,target);if composeErr!=nil{return image.Rectangle{},fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}
 if units=="objectBoundingBox"{base,composeErr=multiplyFiniteMatrices(base,matrix{a:width,d:height,e:bounds.minX,f:bounds.minY});if composeErr!=nil{return image.Rectangle{},fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}}
 // Percentages in userSpaceOnUse are based on the active viewport's
 // viewBox extents. The viewBox transform accounts for its minimum values;
 // they must not be added to percentage-derived x/y coordinates.
 // objectBoundingBox percentages remain relative to the target geometry.
 percentWidth, percentHeight := width, height
 if units == "userSpaceOnUse" {
  percentWidth, percentHeight = viewportWidth, viewportHeight
 }
 value := func(key string, fallback, axis float64) (float64, error) {
  raw := strings.TrimSpace(filter.attrs[key])
  if raw == "" { return fallback, nil }
  if strings.HasSuffix(raw, "%") {
   v, err := parseFilterNumber(strings.TrimSpace(strings.TrimSuffix(raw, "%")), 0)
   if err != nil { return 0, err }
   return v / 100 * axis, nil
  }
  return parseFilterNumber(raw, 0)
 }
 xFallback, yFallback := -0.1*width, -0.1*height
 wFallback, hFallback := 1.2*width, 1.2*height
 if units == "userSpaceOnUse" {
  xFallback, yFallback = -0.1*viewportWidth, -0.1*viewportHeight
  wFallback, hFallback = 1.2*viewportWidth, 1.2*viewportHeight
 }
 x, err := value("x", xFallback, percentWidth)
 if err != nil { return image.Rectangle{}, err }
 y, err := value("y", yFallback, percentHeight)
 if err != nil { return image.Rectangle{}, err }
 w, err := value("width", wFallback, percentWidth)
 if err != nil { return image.Rectangle{}, err }
 h, err := value("height", hFallback, percentHeight)
 if err != nil { return image.Rectangle{}, err }
 if w<=0||h<=0{return image.Rectangle{},nil}
 b,valid:=transformedFilterBounds(base,x,y,w,h);if !valid{return image.Rectangle{},fmt.Errorf("non-finite SVG filter region")};minX:=math.Max(float64(viewport.Min.X),b.minX);minY:=math.Max(float64(viewport.Min.Y),b.minY);maxX:=math.Min(float64(viewport.Max.X),b.maxX);maxY:=math.Min(float64(viewport.Max.Y),b.maxY)
 if maxX<=minX||maxY<=minY{return image.Rectangle{},nil};return image.Rect(int(math.Floor(minX)),int(math.Floor(minY)),int(math.Ceil(maxX)),int(math.Ceil(maxY))).Intersect(viewport),nil
}
func transformedFilterBounds(base matrix, x, y, width, height float64) (floatBounds, bool) {
	var bounds floatBounds
	right, bottom := x+width, y+height
	if !base.finite() || !finiteMatrixValue(x) || !finiteMatrixValue(y) ||
		!finiteMatrixValue(width) || !finiteMatrixValue(height) ||
		!finiteMatrixValue(right) || !finiteMatrixValue(bottom) {
		return bounds, false
	}
	for _, point := range [][2]float64{{x, y}, {right, y}, {right, bottom}, {x, bottom}} {
		px, py := base.point(point[0], point[1])
		if !finiteMatrixValue(px) || !finiteMatrixValue(py) {
			return floatBounds{}, false
		}
		bounds.addPoint(px, py)
	}
	return bounds, bounds.valid
}


// filterPrimitiveInputRegion returns the default subregion for a primitive
// from the subregions of its inputs. Standard inputs and input-independent
// primitives use the complete filter region; feTile also defaults to it.
func filterPrimitiveInputRegion(primitive *svgNode, current image.Rectangle, filterRegion image.Rectangle, named map[string]image.Rectangle) image.Rectangle {
	if primitive == nil {
		return filterRegion
	}
	switch primitive.name {
	case "feFlood", "feImage", "feTurbulence", "feTile":
		return filterRegion
	}
	inputs := make([]string, 0, 3)
	addInput := func(raw string) {
		name := strings.TrimSpace(raw)
		if name == "" {
			return
		}
		inputs = append(inputs, name)
	}
	addInput(primitive.attrs["in"])
	// Only these primitives consume in2. Do not let an irrelevant in2
	// attribute on a single-input primitive widen its default subregion.
	twoInput := primitive.name == "feBlend" || primitive.name == "feComposite" || primitive.name == "feDisplacementMap"
	if twoInput {
		addInput(primitive.attrs["in2"])
		// An omitted in defaults to the current previous-primitive result.
		if strings.TrimSpace(primitive.attrs["in"]) == "" || strings.TrimSpace(primitive.attrs["in2"]) == "" {
			inputs = append(inputs, "CURRENT")
		}
	}
	if primitive.name == "feMerge" {
		inputs = inputs[:0]
		for _, child := range primitive.children {
			if child.name == "feMergeNode" {
				if strings.TrimSpace(child.attrs["in"]) == "" {
					inputs = append(inputs, "CURRENT")
				} else {
					addInput(child.attrs["in"])
				}
			}
		}
	}
	if len(inputs) == 0 {
		return current
	}
	var union image.Rectangle
	resolvedInput := false
	for _, name := range inputs {
		var subregion image.Rectangle
		switch name {
		case "CURRENT":
			subregion = current
		case "SourceGraphic", "SourceAlpha", "BackgroundImage", "BackgroundAlpha", "FillPaint", "StrokePaint":
			subregion = filterRegion
		default:
			value, ok := named[name]
			if !ok {
				// Match lookup(): unresolved and forward result references use CURRENT.
				subregion = current
			} else {
				// A defined empty result remains empty; it is not a missing result.
				subregion = value
			}
		}
		if !resolvedInput {
			union = subregion
			resolvedInput = true
		} else {
			union = union.Union(subregion)
		}
	}
	// An explicitly referenced empty named-result subregion is meaningful:
	// do not silently widen it to the previous primitive's current region.
	if !resolvedInput {
		return current
	}
	return union.Intersect(filterRegion)
}

// svgFilterPrimitiveRegion resolves an explicit primitive subregion. The
// renderer keeps full-size intermediate surfaces for predictable memory
// accounting, then clears pixels outside this bounded rectangle.
// filterPrimitiveDefaultBounds maps a device-space input subregion back into
// the primitive coordinate system. Transforming all four corners is required// because rotation and skew turn an axis-aligned device rectangle into a
// non-axis-aligned quadrilateral.
func filterPrimitiveDefaultBounds(region image.Rectangle, transform matrix) (floatBounds, error) {
	var bounds floatBounds
	if region.Empty() {
		return bounds, nil
	}
	inverse, ok := newAffineInverse(transform)
	if !ok {
		return bounds, fmt.Errorf("cannot map filter input subregion through a non-invertible primitive transform")
	}
	for _, point := range [][2]float64{
		{float64(region.Min.X), float64(region.Min.Y)},
		{float64(region.Max.X), float64(region.Min.Y)},
		{float64(region.Max.X), float64(region.Max.Y)},
		{float64(region.Min.X), float64(region.Max.Y)},
	} {
		x, y, valid := inverse.point(transform, point[0], point[1])
		if !valid {
			return floatBounds{}, fmt.Errorf("non-finite filter input subregion inverse transform")
		}
		bounds.addPoint(x, y)
	}
	if !bounds.valid {
		return floatBounds{}, fmt.Errorf("invalid filter input subregion bounds")
	}
	return bounds, nil
}

func svgFilterPrimitiveRegion(viewport, filterRegion, defaultRegion image.Rectangle, target, filter, primitive *svgNode, m matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64) (image.Rectangle, error) {
	if target == nil {
		return image.Rectangle{}, fmt.Errorf("SVG filter primitive region requires a target node")
	}
	if filter == nil {
		return image.Rectangle{}, fmt.Errorf("SVG filter primitive region requires a filter node")
	}
	if primitive == nil {
		return image.Rectangle{}, fmt.Errorf("SVG filter primitive region requires a primitive node")
	}
	// Validate filter-level units even when clipping leaves no pixels to draw.
	units := strings.TrimSpace(filter.attrs["primitiveUnits"])
	if units == "" {
		units = "userSpaceOnUse"
	}
	if units != "userSpaceOnUse" && units != "objectBoundingBox" {
		return image.Rectangle{}, fmt.Errorf("unsupported primitiveUnits %q", units)
	}
	// Validate explicit primitive-region numbers before empty clipping or
	// geometry can short-circuit the calculation. Percentages are parsed
	// here without resolving their axis-dependent values.
	for _, key := range []string{"x", "y", "width", "height"} {
		raw := strings.TrimSpace(primitive.attrs[key])
		if raw == "" {
			continue
		}
		if strings.HasSuffix(raw, "%") {
			raw = strings.TrimSpace(strings.TrimSuffix(raw, "%"))
			if raw == "" {
				return image.Rectangle{}, fmt.Errorf("invalid SVG filter number %q", primitive.attrs[key])
			}
		}
		if _, err := parseFilterNumber(raw, 0); err != nil {
			return image.Rectangle{}, err
		}
	}
	// Keep all subsequent floating-point-to-integer conversions bounded by the
	// actual destination. Callers normally pass an already-clipped filter
	// region, but intersect here as a defensive invariant for direct callers
	// and future filter-region implementations.
	filterRegion = filterRegion.Intersect(viewport)
	if filterRegion.Empty() {
		return image.Rectangle{}, nil
	}
	if strings.TrimSpace(primitive.attrs["x"]) == "" && strings.TrimSpace(primitive.attrs["y"]) == "" && strings.TrimSpace(primitive.attrs["width"]) == "" && strings.TrimSpace(primitive.attrs["height"]) == "" {
		return defaultRegion.Intersect(filterRegion).Intersect(viewport), nil
	}
	bounds, err := nodeGeometryBounds(target, ids, make(map[string]bool))
	if err != nil { return image.Rectangle{}, err }
	if !bounds.valid || bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY { return image.Rectangle{}, nil }
	targetTransform, err := nodeTransform(target)
	if err != nil { return image.Rectangle{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err) }
	base, composeErr := multiplyFiniteMatrices(m, targetTransform)
	if composeErr != nil {
		return image.Rectangle{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, composeErr)
	}
	if units == "objectBoundingBox" {
		base, composeErr = multiplyFiniteMatrices(base, matrix{a: bounds.maxX-bounds.minX, d: bounds.maxY-bounds.minY, e: bounds.minX, f: bounds.minY})
		if composeErr != nil {
			return image.Rectangle{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, composeErr)
		}
	}
	width, height := bounds.maxX-bounds.minX, bounds.maxY-bounds.minY
	percentWidth, percentHeight := width, height
	if units == "userSpaceOnUse" {
		percentWidth, percentHeight = viewportWidth, viewportHeight
	}
	value := func(key string, fallback, axis float64) (float64, error) {
		raw := strings.TrimSpace(primitive.attrs[key])
		if raw == "" { return fallback, nil }
		if strings.HasSuffix(raw, "%") {
			v, e := parseFilterNumber(strings.TrimSpace(strings.TrimSuffix(raw, "%")), 0)
			if e != nil { return 0, e }
			if units == "objectBoundingBox" { return v / 100, nil }
			// userSpaceOnUse percentages are resolved from the active
			// viewport extent. The viewBox transform handles its origin;
			// do not add the target bounds minimum to x/y.
			return v * axis / 100, nil
		}
		return parseFilterNumber(raw, 0)
	}
	// Omitted components inherit the input subregion, expressed in the
	// primitive coordinate system. The input rectangle is device-space; map
	// its four corners through the inverse target/viewport (and optional
	// objectBoundingBox) transform before applying per-component defaults.
	var defaultBounds floatBounds
	needsInputDefaults := false
	for _, key := range []string{"x", "y", "width", "height"} {
		if strings.TrimSpace(primitive.attrs[key]) == "" {
			needsInputDefaults = true
			break
		}
	}
	if needsInputDefaults {
		var inverseErr error
		defaultBounds, inverseErr = filterPrimitiveDefaultBounds(defaultRegion.Intersect(filterRegion), base)
		if inverseErr != nil {
			return image.Rectangle{}, inverseErr
		}
	}
	// base includes the target object-box mapping for objectBoundingBox, so
	// these inverse-mapped defaults are normalized coordinates in that mode.
	xFallback, yFallback := defaultBounds.minX, defaultBounds.minY
	wFallback, hFallback := defaultBounds.maxX-defaultBounds.minX, defaultBounds.maxY-defaultBounds.minY
	x, e := value("x", xFallback, percentWidth); if e != nil { return image.Rectangle{}, e }
	y, e := value("y", yFallback, percentHeight); if e != nil { return image.Rectangle{}, e }
	w, e := value("width", wFallback, percentWidth); if e != nil { return image.Rectangle{}, e }
	h, e := value("height", hFallback, percentHeight); if e != nil { return image.Rectangle{}, e }
	if w <= 0 || h <= 0 { return image.Rectangle{}, nil }
	b, valid := transformedFilterBounds(base, x, y, w, h)
	if !valid { return image.Rectangle{}, fmt.Errorf("non-finite SVG filter primitive region") }
	minX := math.Max(float64(filterRegion.Min.X), b.minX)
	minY := math.Max(float64(filterRegion.Min.Y), b.minY)
	maxX := math.Min(float64(filterRegion.Max.X), b.maxX)
	maxY := math.Min(float64(filterRegion.Max.Y), b.maxY)
	if maxX <= minX || maxY <= minY { return image.Rectangle{}, nil }
	return image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY))).Intersect(viewport), nil
}


// drawFilterRaster places an embedded raster image into the filter primitive
// subregion. The default preserveAspectRatio behavior is xMidYMid meet.
func rgbaPixelStorageOverlaps(a, b *image.RGBA) bool {
	if a == nil || b == nil || len(a.Pix) == 0 || len(b.Pix) == 0 {
		return false
	}
	aStart := reflect.ValueOf(a.Pix).Pointer()
	bStart := reflect.ValueOf(b.Pix).Pointer()
	aEnd := aStart + uintptr(len(a.Pix))
	bEnd := bStart + uintptr(len(b.Pix))
	return aStart < bEnd && bStart < aEnd
}

func drawFilterRaster(dst *image.RGBA, src image.Image, region image.Rectangle, preserveAspectRatio string) error {
	if dst == nil || src == nil { return fmt.Errorf("SVG feImage requires a raster source and destination") }
	region = region.Intersect(dst.Bounds())
	bounds := src.Bounds()

	fields := strings.Fields(strings.TrimSpace(preserveAspectRatio))
	deferred := len(fields) > 0 && fields[0] == "defer"
	if deferred {
		fields = fields[1:]
		if len(fields) == 0 {
			return fmt.Errorf("SVG feImage preserveAspectRatio defer requires an alignment value")
		}
	}
	align, mode := "xMidYMid", "meet"
	if len(fields) > 0 { align = fields[0] }
	if len(fields) > 1 { mode = fields[1] }
	if len(fields) > 2 { return fmt.Errorf("invalid SVG feImage preserveAspectRatio") }
	if align != "none" && align != "xMinYMin" && align != "xMidYMin" && align != "xMaxYMin" &&
		align != "xMinYMid" && align != "xMidYMid" && align != "xMaxYMid" &&
		align != "xMinYMax" && align != "xMidYMax" && align != "xMaxYMax" { return fmt.Errorf("invalid SVG feImage preserveAspectRatio alignment %q", align) }
	if mode != "meet" && mode != "slice" { return fmt.Errorf("invalid SVG feImage preserveAspectRatio mode %q", mode) }
	// The optional meetOrSlice token is ignored when align is none.

	// Invalid presentation attributes must be rejected even when there is
	// nothing to paint. Avoid alias-copy work and scale calculations for
	// empty inputs only after validating the attribute.
	if region.Empty() || bounds.Empty() { return nil }

	// The destination is cleared before drawing. Preserve the source when
	// the two RGBA images share any backing pixels, including distinct
	// SubImage views of the same allocation.
	if sourceRGBA, ok := src.(*image.RGBA); ok && rgbaPixelStorageOverlaps(sourceRGBA, dst) {
		copyOfSource := image.NewRGBA(bounds)
		draw.Draw(copyOfSource, bounds, sourceRGBA, bounds.Min, draw.Src)
		src = copyOfSource
		bounds = src.Bounds()
	}

	// Validate all arguments before mutating a caller-owned destination.
	// feImage replaces its primitive subregion, leaving uncovered pixels
	// transparent even when the destination surface is reused.
	for y := region.Min.Y; y < region.Max.Y; y++ {
		offset := dst.PixOffset(region.Min.X, y)
		clear(dst.Pix[offset : offset+region.Dx()*4])
	}

	regionW, regionH := float64(region.Dx()), float64(region.Dy())
	sourceW, sourceH := float64(bounds.Dx()), float64(bounds.Dy())
	scaleX, scaleY := regionW/sourceW, regionH/sourceH
	left, top := float64(region.Min.X), float64(region.Min.Y)
	if align != "none" {
		scale := math.Min(scaleX, scaleY)
		if mode == "slice" { scale = math.Max(scaleX, scaleY) }
		scaleX, scaleY = scale, scale
		contentW, contentH := sourceW*scale, sourceH*scale
		if strings.Contains(align, "xMid") { left += (regionW-contentW)/2 } else if strings.Contains(align, "xMax") { left += regionW-contentW }
		if strings.Contains(align, "YMid") { top += (regionH-contentH)/2 } else if strings.Contains(align, "YMax") { top += regionH-contentH }
	}
	contentRight := left + sourceW*scaleX
	contentBottom := top + sourceH*scaleY
	for y := region.Min.Y; y < region.Max.Y; y++ {
		cy := float64(y) + 0.5
		if cy < top || cy >= contentBottom { continue }
		sy := bounds.Min.Y + int((cy-top)/scaleY)
		if sy < bounds.Min.Y { sy = bounds.Min.Y }; if sy >= bounds.Max.Y { sy = bounds.Max.Y-1 }		for x := region.Min.X; x < region.Max.X; x++ {
			cx := float64(x) + 0.5
			if cx < left || cx >= contentRight { continue }
			sx := bounds.Min.X + int((cx-left)/scaleX)
			if sx < bounds.Min.X { sx = bounds.Min.X }; if sx >= bounds.Max.X { sx = bounds.Max.X-1 }
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return nil
}

func clipFilterSurface(surface *image.RGBA, region image.Rectangle) {
	if surface == nil {
		return
	}
	bounds := surface.Bounds()
	region = region.Intersect(bounds)
	if region == bounds {
		return
	}
	rowBytes := bounds.Dx() * 4
	if region.Empty() {
		// Pix may share a larger backing buffer when surface is a SubImage.		// Clear only the rows covered by this image view.
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			row := surface.PixOffset(bounds.Min.X, y)
			clear(surface.Pix[row : row+rowBytes])
		}
		return
	}
	leftBytes := (region.Min.X - bounds.Min.X) * 4
	rightStart := (region.Max.X - bounds.Min.X) * 4
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		row := surface.PixOffset(bounds.Min.X, y)
		if y < region.Min.Y || y >= region.Max.Y {
			clear(surface.Pix[row : row+rowBytes])
			continue
		}
		if leftBytes > 0 {
			clear(surface.Pix[row : row+leftBytes])
		}
		if rightStart < rowBytes {
			clear(surface.Pix[row+rightStart : row+rowBytes])
		}
	}
}






type turbulenceConfig struct { frequencyX,frequencyY float64; octaves int; seed int64; fractal, stitch bool; tile image.Rectangle }



const maxFilterImageDataBytes = 8 << 20
const maxFilterImagePixels = 16 << 20


func validateFilterImageReferenceCycles(filter *svgNode, ids map[string]*svgNode) error {
	visiting := make(map[string]bool)
	visited := make(map[string]bool)
	activeUse := make(map[string]bool)
	var visitID func(string) error
	var scan func(*svgNode) error
	visitID = func(id string) error {
		if visiting[id] {
			return fmt.Errorf("cyclic SVG feImage reference %q", "#"+id)
		}
		if visited[id] { return nil }
		if len(visiting)+len(activeUse) >= maxSVGReferenceDepth { return ErrDocumentTooComplex }
		target := ids[id]
		if target == nil { return fmt.Errorf("unresolved SVG feImage reference %q", "#"+id) }
		visiting[id] = true
		if err := scan(target); err != nil { return err }
		delete(visiting, id)
		visited[id] = true
		return nil
	}
	scan = func(node *svgNode) error {
		if node == nil || strings.EqualFold(strings.TrimSpace(nodeProperty(node, "display")), "none") { return nil }
		switch node.name {
		case "defs", "metadata", "title", "desc":
			return nil
		}
		if node.name == "feImage" || node.name == "use" {
			href := filterImageHref(node.attrs)
			if id, validFragment := svgSameDocumentFragmentID(href); validFragment {
				if node.name == "feImage" {
					if err := visitID(id); err != nil { return err }
				} else if target := ids[id]; target != nil && !activeUse[id] {
					if len(visiting)+len(activeUse) >= maxSVGReferenceDepth { return ErrDocumentTooComplex }
					activeUse[id] = true
					err := scan(target)
					delete(activeUse, id)
					if err != nil { return err }
				}
			}
		}
		for _, child := range node.children {
			if err := scan(child); err != nil { return err }
		}
		return nil
	}
	return scan(filter)
}

func inspectFilterImageDataURI(uri string) ([]byte, image.Config, error) {
	// Percent-encoded binary data can expand to three bytes per source byte.
	// Bound the complete URI before allocating the decoded payload.
	if len(uri) > maxFilterImageDataBytes*3+128 {
		return nil, image.Config{}, fmt.Errorf("SVG feImage data URI exceeds encoded size limit")
	}
	comma := strings.IndexByte(uri, ',')
	if comma < 0 {
		return nil, image.Config{}, fmt.Errorf("invalid SVG feImage data URI")
	}
	header := strings.ToLower(uri[:comma])
	if !strings.HasPrefix(header, "data:") {
		return nil, image.Config{}, fmt.Errorf("invalid SVG feImage data URI")
	}
	base64Encoded := strings.HasSuffix(header, ";base64")
	mediaTypeHeader := strings.TrimPrefix(strings.TrimSuffix(header, ";base64"), "data:")
	mediaType, _, mediaTypeErr := mime.ParseMediaType(mediaTypeHeader)
	if mediaTypeErr != nil {
		return nil, image.Config{}, fmt.Errorf("invalid SVG feImage data MIME type: %w", mediaTypeErr)
	}
	if mediaType != "image/png" && mediaType != "image/jpeg" && mediaType != "image/gif" {
		return nil, image.Config{}, fmt.Errorf("unsupported SVG feImage data MIME type %q", mediaType)
	}
	payload := uri[comma+1:]
	var data []byte
	var err error
	if base64Encoded {
		if len(payload) > base64.StdEncoding.EncodedLen(maxFilterImageDataBytes)+4 {
			return nil, image.Config{}, fmt.Errorf("SVG feImage data URI exceeds encoded size limit")
		}
		data, err = base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return nil, image.Config{}, fmt.Errorf("invalid SVG feImage base64 data: %w", err)
		}
	} else {
		if len(payload) > maxFilterImageDataBytes*3 {
			return nil, image.Config{}, fmt.Errorf("SVG feImage data URI exceeds encoded size limit")
		}
		decoded, decodeErr := url.PathUnescape(payload)
		if decodeErr != nil {
			return nil, image.Config{}, fmt.Errorf("invalid SVG feImage percent-encoded data: %w", decodeErr)
		}
		data = []byte(decoded)
	}
	if len(data) > maxFilterImageDataBytes {
		return nil, image.Config{}, fmt.Errorf("SVG feImage image data exceeds size limit")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, image.Config{}, fmt.Errorf("decode SVG feImage image header: %w", err)
	}
	if format != "png" && format != "jpeg" && format != "gif" {
		return nil, image.Config{}, fmt.Errorf("unsupported SVG feImage image format %q", format)
	}
	if (mediaType == "image/png" && format != "png") || (mediaType == "image/jpeg" && format != "jpeg") || (mediaType == "image/gif" && format != "gif") {
		return nil, image.Config{}, fmt.Errorf("SVG feImage MIME type %q does not match decoded format %q", mediaType, format)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width) > maxFilterImagePixels/int64(cfg.Height) {
		return nil, image.Config{}, fmt.Errorf("SVG feImage image dimensions exceed pixel limit")
	}
	return data, cfg, nil
}

func validateFilterImageDataURI(uri string) error {
	if comma := strings.IndexByte(uri, ','); comma >= 0 {
		header := strings.ToLower(uri[:comma])
		mediaTypeHeader := strings.TrimPrefix(strings.TrimSuffix(header, ";base64"), "data:")
		if mediaType, _, err := mime.ParseMediaType(mediaTypeHeader); err == nil && mediaType == "image/svg+xml" {
			img, release, decodeErr := decodeEmbeddedSVGImage(uri, &temporarySurfaceBudget{}, 1, 1)
			if release != nil { release() }
			if decodeErr != nil { return fmt.Errorf("decode SVG feImage document: %w", decodeErr) }
			if img == nil { return fmt.Errorf("decode SVG feImage document returned no image") }
			return nil
		}
	}
	_, _, err := inspectFilterImageDataURI(uri)
	return err
}

func decodeFilterImageDataURI(uri string, budget *temporarySurfaceBudget) (image.Image, func(), error) {
	return decodeFilterImageDataURIForRegion(uri, budget, 1, 1)
}

// decodeFilterImageDataURIForRegion uses the primitive subregion as the
// fallback viewport for SVG documents that do not declare intrinsic sizing.
func decodeFilterImageDataURIForRegion(uri string, budget *temporarySurfaceBudget, regionWidth, regionHeight int) (image.Image, func(), error) {
	if budget == nil {
		return nil, nil, fmt.Errorf("nil temporary surface budget for SVG feImage")
	}
	if regionWidth <= 0 { regionWidth = 1 }
	if regionHeight <= 0 { regionHeight = 1 }
	if comma := strings.IndexByte(uri, ','); comma >= 0 {
		header := strings.ToLower(uri[:comma])
		mediaTypeHeader := strings.TrimPrefix(strings.TrimSuffix(header, ";base64"), "data:")
		if mediaType, _, err := mime.ParseMediaType(mediaTypeHeader); err == nil && mediaType == "image/svg+xml" {
			img, release, decodeErr := decodeEmbeddedSVGImage(uri, budget, float64(regionWidth), float64(regionHeight))
			if decodeErr != nil { return nil, nil, fmt.Errorf("decode SVG feImage document: %w", decodeErr) }
			return img, release, nil
		}
	}
	data, cfg, err := inspectFilterImageDataURI(uri)
	if err != nil {
		return nil, nil, err
	}
	release, err := budget.reservePixels(int64(cfg.Width) * int64(cfg.Height))
	if err != nil {
		return nil, nil, fmt.Errorf("SVG feImage exceeds temporary pixel budget: %w", err)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		release()
		return nil, nil, fmt.Errorf("decode SVG feImage image: %w", err)
	}
	return img, release, nil
}
// renderFeImageFragment scopes a same-document feImage reference-stack entry
// to the nested render. The allocated surface is retained only on success;
// errors and panics both unwind the reference key and release the surface.
func enterSVGReferenceStack(stack map[string]bool, key string) func() {
	stack[key] = true
	return func() { delete(stack, key) }
}

func renderWithSVGReferenceStack(stack map[string]bool, key string, render func() error) error {
	leave := enterSVGReferenceStack(stack, key)
	defer leave()
	return render()
}

func renderFeImageFragment(out *image.RGBA, region image.Rectangle, useStack map[string]bool, stackKey string, release func(), render func() error) error {
	keepSurface := false
	defer func() {
		if !keepSurface && release != nil {
			release()
		}
	}()
	if err := renderWithSVGReferenceStack(useStack, stackKey, render); err != nil {
		return err
	}
	clipFilterSurface(out, region)
	keepSurface = true
	return nil
}

// filterTileInputRegion resolves the source tile bounds for feTile. Built-in
// filter inputs are scoped to the filter region; named results retain the
// subregion declared by the primitive that produced them.
func filterTileInputRegion(inputName string, currentRegion, filterRegion image.Rectangle, resultRegions map[string]image.Rectangle) image.Rectangle {
	inputName = strings.TrimSpace(inputName)
	if inputName == "" {
		return currentRegion
	}
	switch inputName {
	case "SourceGraphic", "SourceAlpha", "BackgroundImage", "BackgroundAlpha", "FillPaint", "StrokePaint":
		return filterRegion
	default:
		if namedRegion, ok := resultRegions[inputName]; ok {
			return namedRegion
		}
		return currentRegion
	}
}

func tileFilterSurface(dst, src *image.RGBA, sourceRegion image.Rectangle) {
 sourceRegion = sourceRegion.Intersect(src.Bounds())
 if sourceRegion.Empty() {
  for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
   offset := dst.PixOffset(dst.Bounds().Min.X, y)
   clear(dst.Pix[offset:offset+dst.Bounds().Dx()*4])
  }
  return
 }
 tileWidth, tileHeight := sourceRegion.Dx(), sourceRegion.Dy()
 destBounds := dst.Bounds()
 for y := destBounds.Min.Y; y < destBounds.Max.Y; y++ {
  sourceY := sourceRegion.Min.Y + ((y-sourceRegion.Min.Y)%tileHeight+tileHeight)%tileHeight
  x := destBounds.Min.X
  for x < destBounds.Max.X {
   phase := ((x-sourceRegion.Min.X)%tileWidth + tileWidth) % tileWidth
   count := min(tileWidth-phase, destBounds.Max.X-x)
   sourceOffset := src.PixOffset(sourceRegion.Min.X+phase, sourceY)
   destOffset := dst.PixOffset(x, y)
   copy(dst.Pix[destOffset:destOffset+count*4], src.Pix[sourceOffset:sourceOffset+count*4])
   x += count
  }
 }
}

func parseDisplacementMap(node *svgNode,bounds image.Rectangle)(float64,int,int,error){
	scale,err:=parseFilterNumber(node.attrs["scale"],0);if err!=nil{return 0,0,0,err}
	if math.Abs(scale)>float64(max(bounds.Dx(),bounds.Dy()))*4{return 0,0,0,fmt.Errorf("SVG feDisplacementMap scale exceeds viewport limit")}
	channel:=func(key string)(int,error){raw:=strings.TrimSpace(node.attrs[key]);if raw==""{raw="A"};switch raw{case "R":return 0,nil;case "G":return 1,nil;case "B":return 2,nil;case "A":return 3,nil;default:return 0,fmt.Errorf("invalid SVG feDisplacementMap %s %q",key,raw)}}
	x,err:=channel("xChannelSelector");if err!=nil{return 0,0,0,err};y,err:=channel("yChannelSelector");if err!=nil{return 0,0,0,err}
	return scale,x,y,nil
}
func displacementMapRGBA(dst, source, mapImage *image.RGBA, scale float64, xChannel, yChannel int) {
	bounds := dst.Bounds()
	mapBounds := mapImage.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			di := dst.PixOffset(x, y)
			// Filter inputs are transparent outside their image bounds. Their
			// unpremultiplied color channels are therefore zero, not a reason to
			// skip displacement or clear the destination unconditionally.
			var mapR, mapG, mapB, mapA float64
			if image.Pt(x, y).In(mapBounds) {
				mi := mapImage.PixOffset(x, y)
				mapR = float64(mapImage.Pix[mi])
				mapG = float64(mapImage.Pix[mi+1])
				mapB = float64(mapImage.Pix[mi+2])
				mapA = float64(mapImage.Pix[mi+3])
			}
			// image.RGBA stores premultiplied 8-bit channels, while SVG
			// channel selectors operate on unpremultiplied color values.
			// Keep the recovered channels in float64 so low-alpha values
			// such as 1/2 (127.5) are not rounded before displacement math.
			// Alpha itself remains the stored A value for the A selector.
			if mapA != 0 {
				mapR = mapR * 255 / mapA
				mapG = mapG * 255 / mapA
				mapB = mapB * 255 / mapA
			}
			channels := [4]float64{mapR, mapG, mapB, mapA}
			dx := scale * (channels[xChannel]/255 - 0.5)
			dy := scale * (channels[yChannel]/255 - 0.5)
			sampleFilterBilinear(dst, x, y, source, float64(x)+dx, float64(y)+dy)
		}
	}
}

func sampleFilterBilinear(dst *image.RGBA, destX, destY int, src *image.RGBA, x, y float64) {
	bounds := src.Bounds()
	di := dst.PixOffset(destX, destY)
	clear(dst.Pix[di : di+4])

	// Reject non-finite and far-outside coordinates before converting to int.
	// Keep a one-pixel fringe because bilinear interpolation can still sample
	// the edge pixel when the sample point lies just outside the image.
	maxInt := int(^uint(0) >> 1)	minInt := -maxInt - 1
	if math.IsNaN(x) || math.IsNaN(y) || math.IsInf(x, 0) || math.IsInf(y, 0) ||
		x < float64(bounds.Min.X)-1 || x >= float64(bounds.Max.X) ||
		y < float64(bounds.Min.Y)-1 || y >= float64(bounds.Max.Y) ||
		x < float64(minInt)+2048 || x > float64(maxInt)-2048 ||
		y < float64(minInt)+2048 || y > float64(maxInt)-2048 {
		return
	}

	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)
	for channel := 0; channel < 4; channel++ {
		sum := 0.0
		for oy := 0; oy <= 1; oy++ {
			for ox := 0; ox <= 1; ox++ {
				sx, sy := x0+ox, y0+oy
				if !image.Pt(sx, sy).In(bounds) {
					continue
				}
				weight := 1.0
				if ox == 0 {
					weight *= 1 - fx				} else {
					weight *= fx
				}
				if oy == 0 {
					weight *= 1 - fy
				} else {
					weight *= fy
				}
				sum += float64(src.Pix[src.PixOffset(sx, sy)+channel]) * weight
			}
		}
		dst.Pix[di+channel] = filterByte(sum)
	}
}

func parseTurbulenceBaseFrequency(raw string) (float64, float64, error) {
	invalid := func() (float64, float64, error) {
		return 0, 0, fmt.Errorf("invalid SVG feTurbulence baseFrequency")
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, 0, nil
	}
	first, offset, err := parseSVGNumberAt(raw, 0)
	if err != nil {
		return invalid()
	}
	separatorStart := offset
	for offset < len(raw) && isSVGWhitespace(raw[offset]) {
		offset++
	}
	if offset == len(raw) {
		return first, first, nil
	}
	if raw[offset] == ',' {
		offset++
		for offset < len(raw) && isSVGWhitespace(raw[offset]) {
			offset++
		}
		if offset == len(raw) || raw[offset] == ',' {
			return invalid()
		}
	} else if offset == separatorStart && raw[offset] != '+' && raw[offset] != '-' {
		return invalid()
	}
	second, end, err := parseSVGNumberAt(raw, offset)
	if err != nil {
		return invalid()
	}
	for end < len(raw) && isSVGWhitespace(raw[end]) {
		end++
	}
	if end != len(raw) {
		return invalid()
	}
	return first, second, nil
}

func parseTurbulence(node *svgNode, bounds image.Rectangle) (turbulenceConfig, error) {
	fx, fy, err := parseTurbulenceBaseFrequency(node.attrs["baseFrequency"])
	if err != nil {
		return turbulenceConfig{}, err
	}
	if math.IsNaN(fx) || math.IsInf(fx, 0) || math.IsNaN(fy) || math.IsInf(fy, 0) {
		return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence baseFrequency")
	}
	if fx < 0 || fy < 0 {
		return turbulenceConfig{}, fmt.Errorf("negative SVG feTurbulence baseFrequency")
	}
	octaves := 1
	if raw := strings.TrimSpace(node.attrs["numOctaves"]); raw != "" {
		octaves, err = strconv.Atoi(raw)
		if err != nil || octaves < 1 || octaves > 9 {
			return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence numOctaves")
		}
	}
	seed := float64(0)
	if raw := strings.TrimSpace(node.attrs["seed"]); raw != "" {
		seed, err = strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(seed) || math.IsInf(seed, 0) {
			return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence seed")
		}
	}
	typeName := strings.TrimSpace(node.attrs["type"])
	if typeName == "" {
		typeName = "turbulence"
	}
	if typeName != "turbulence" && typeName != "fractalNoise" {
		return turbulenceConfig{}, fmt.Errorf("unsupported SVG feTurbulence type %q", typeName)
	}
	stitch := strings.TrimSpace(node.attrs["stitchTiles"])
	if stitch != "" && stitch != "stitch" && stitch != "noStitch" {
		return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence stitchTiles")
	}
	if bounds.Empty() {
		return turbulenceConfig{}, fmt.Errorf("empty SVG feTurbulence bounds")
	}
	if !turbulenceFrequencyFitsCoordinates(fx, bounds, octaves) ||
		!turbulenceFrequencyFitsCoordinates(fy, bounds, octaves) {
		return turbulenceConfig{}, fmt.Errorf("SVG feTurbulence baseFrequency exceeds safe coordinate range")
	}
	return turbulenceConfig{
		frequencyX: fx,
		frequencyY: fy,
		octaves:    octaves,
		seed:       normalizeTurbulenceSeed(seed),
		fractal:    typeName == "fractalNoise",
	}, nil
}
// turbulenceFrequencyFitsCoordinates prevents float-to-int overflow in the
// lattice lookup while allowing every frequency representable for the active
// image bounds and octave count.
func turbulenceFrequencyFitsCoordinates(frequency float64, bounds image.Rectangle, octaves int) bool {
	if frequency == 0 {
		return true
	}
	maxCoordinate := math.Max(math.Max(math.Abs(float64(bounds.Min.X)), math.Abs(float64(bounds.Max.X-1))),
		math.Max(math.Abs(float64(bounds.Min.Y)), math.Abs(float64(bounds.Max.Y-1))))
	if maxCoordinate < 1 {
		maxCoordinate = 1
	}
	maxInt := float64(int(^uint(0) >> 1))
	maxSafe := (maxInt/4 - turbulencePerlinN) / (maxCoordinate * math.Ldexp(1, octaves-1))
	return frequency <= maxSafe
}

// normalizeTurbulenceSeed applies truncation toward zero and the SVG
// pseudo-random seed normalization without first converting an unbounded
// finite SVG number to int64.
func normalizeTurbulenceSeed(seed float64) int64 {
	seed = math.Trunc(seed)
	if seed <= 0 {
		remainder := math.Mod(seed, float64(turbulenceRandomModulus-1))
		return int64(-remainder + 1)
	}
	if seed > float64(turbulenceRandomModulus-1) {
		return turbulenceRandomModulus - 1
	}
	return int64(seed)
}

const (
	turbulenceRandomModulus int64 = 2147483647
	turbulenceRandomQuotient int64 = 127773
	turbulenceRandomRemainder int64 = 2836
)

// setupTurbulenceSeed applies the SVG Filter Effects seed normalization.
// The seed has already been truncated toward zero by parseTurbulence.
func setupTurbulenceSeed(seed int64) int64 {
	if seed <= 0 {
		seed = -(seed % (turbulenceRandomModulus - 1)) + 1
	}
	if seed > turbulenceRandomModulus-1 {
		seed = turbulenceRandomModulus - 1
	}
	return seed
}

// nextTurbulenceRandom implements the Park-Miller generator using Schrage's
// method, avoiding intermediate integer overflow.
func nextTurbulenceRandom(seed int64) int64 {
	result := 16807*(seed%turbulenceRandomQuotient) - turbulenceRandomRemainder*(seed/turbulenceRandomQuotient)
	if result <= 0 {
		result += turbulenceRandomModulus
	}
	return result
}

const turbulencePerlinN = 0x1000

type turbulenceGradient struct {
	x float64
	y float64
}

type turbulenceNoiseTable struct {
	lattice   [514]int
	gradients [4][514]turbulenceGradient
}

// newTurbulenceNoiseTable follows the SVG Filter Effects initialization
// sequence: four channel gradient tables consume one continuous Park-Miller
// stream, followed by a single shuffled lattice selector.
func newTurbulenceNoiseTable(seed int64) turbulenceNoiseTable {
	var table turbulenceNoiseTable
	state := setupTurbulenceSeed(seed)
	for channel := 0; channel < 4; channel++ {
		for i := 0; i < 256; i++ {
			table.lattice[i] = i
			for {
				state = nextTurbulenceRandom(state)
				gx := float64(state%512-256) / 256
				state = nextTurbulenceRandom(state)
				gy := float64(state%512-256) / 256
				if gx == 0 && gy == 0 {
					continue
				}
				length := math.Hypot(gx, gy)
				if length > 1 {
					continue
				}
				table.gradients[channel][i] = turbulenceGradient{x: gx / length, y: gy / length}
				break
			}
		}
	}
	for i := 255; i > 0; i-- {
		state = nextTurbulenceRandom(state)
		j := int(state % 256)
		table.lattice[i], table.lattice[j] = table.lattice[j], table.lattice[i]
	}
	// The reference table has BSize+2 entries mirrored after the
	// first 256 entries. The two extra source slots are zero-initialized.
	for i := 0; i < 258; i++ {
		table.lattice[256+i] = table.lattice[i]
		for channel := 0; channel < 4; channel++ {
			table.gradients[channel][256+i] = table.gradients[channel][i]
		}
	}
	return table
}

type turbulenceStitchInfo struct {
	width  int
	height int
	wrapX  int
	wrapY  int
}

// turbulenceNoise follows the SVG Filter Effects noise2 lookup. Coordinates
// are offset by PerlinN before integer lattice selection; stitch information
// wraps lattice points at the tile boundary rather than applying modulo to
// pixel coordinates.
func turbulenceNoise(x, y float64, table *turbulenceNoiseTable, channel int, stitch *turbulenceStitchInfo) float64 {
	tx, ty := x+turbulencePerlinN, y+turbulencePerlinN
	bx0, by0 := int(tx), int(ty)
	bx1, by1 := bx0+1, by0+1
	rx0, ry0 := tx-float64(bx0), ty-float64(by0)
	rx1, ry1 := rx0-1, ry0-1

	if stitch != nil {
		if bx0 >= stitch.wrapX {
			bx0 -= stitch.width
		}
		if bx1 >= stitch.wrapX {
			bx1 -= stitch.width
		}
		if by0 >= stitch.wrapY {
			by0 -= stitch.height
		}
		if by1 >= stitch.wrapY {
			by1 -= stitch.height
		}
	}
	bx0 &= 255
	bx1 &= 255
	by0 &= 255
	by1 &= 255

	i := table.lattice[bx0]
	j := table.lattice[bx1]
	b00 := table.lattice[i+by0]
	b10 := table.lattice[j+by0]
	b01 := table.lattice[i+by1]
	b11 := table.lattice[j+by1]
	gradientDot := func(index int, dx, dy float64) float64 {
		g := table.gradients[channel][index]
		return dx*g.x + dy*g.y
	}
	fade := func(t float64) float64 { return t * t * (3 - 2*t) }
	lerp := func(t, a, b float64) float64 { return a + t*(b-a) }
	u := gradientDot(b00, rx0, ry0)
	v := gradientDot(b10, rx1, ry0)
	a := lerp(fade(rx0), u, v)
	u = gradientDot(b01, rx0, ry1)
	v = gradientDot(b11, rx1, ry1)
	b := lerp(fade(rx0), u, v)
	return lerp(fade(ry0), a, b)
}
func stitchedTurbulenceFrequency(frequency float64, extent int) float64 {
	if frequency <= 0 || extent <= 0 {
		return frequency
	}
	cycles := frequency * float64(extent)
	low, high := math.Floor(cycles), math.Ceil(cycles)
	// SVG chooses the candidate requiring the smaller relative frequency
	// change, not the candidate with the smaller absolute cycle difference.
	// A zero low candidate cannot be selected for a positive frequency.
	if low > 0 && frequency/(low/float64(extent)) < (high/float64(extent))/frequency {
		cycles = low
	} else {
		cycles = high
	}
	if cycles < 1 {
		cycles = 1
	}
	return cycles / float64(extent)
}
// turbulenceColorValue applies the SVG feTurbulence output mapping after
// octave accumulation. The octave sum is intentionally not normalized by the
// sum of amplitudes; SVG maps fractal noise from its signed sum and clamps only
// when converting the final channel to an 8-bit value.
func turbulenceColorValue(sum float64, fractal bool) float64 {
	if fractal {
		return sum*0.5 + 0.5
	}
	return sum
}

func renderTurbulence(dst *image.RGBA, cfg turbulenceConfig) {
	bounds := dst.Bounds()
	tile := cfg.tile.Intersect(bounds)
	if tile.Empty() {
		tile = bounds
	}

	table := newTurbulenceNoiseTable(cfg.seed)

	// Stitch mode first adjusts each base frequency to an integer number of
	// cycles across the primitive tile. Higher octaves then double that
	// adjusted frequency, preserving exact tile periodicity.
	frequencyX, frequencyY := cfg.frequencyX, cfg.frequencyY
	if cfg.stitch {
		frequencyX = stitchedTurbulenceFrequency(frequencyX, tile.Dx())
		frequencyY = stitchedTurbulenceFrequency(frequencyY, tile.Dy())
	}

	// Frequencies, lattice periods, and octave amplitudes are constant for
	// every pixel. Calculate them once instead of repeating math in the loop.
	type octaveConfig struct {
		frequencyX float64
		frequencyY float64
		stitch      turbulenceStitchInfo
		amplitude   float64
	}
	var octaveConfigs [9]octaveConfig
	amplitude := 1.0
	stitch := turbulenceStitchInfo{}
	if cfg.stitch {
		stitch.width = int(frequencyX*float64(tile.Dx()) + 0.5)
		stitch.height = int(frequencyY*float64(tile.Dy()) + 0.5)
		stitch.wrapX = int(float64(tile.Min.X)*frequencyX + turbulencePerlinN + float64(stitch.width))
		stitch.wrapY = int(float64(tile.Min.Y)*frequencyY + turbulencePerlinN + float64(stitch.height))
	}
	for octave := 0; octave < cfg.octaves; octave++ {
		var octaveStitch *turbulenceStitchInfo
		if cfg.stitch {
			octaveStitch = &stitch
		}
		octaveConfigs[octave] = octaveConfig{
			frequencyX: frequencyX,
			frequencyY: frequencyY,
			stitch:     stitch,
			amplitude:  amplitude,
		}
		amplitude *= 0.5
		frequencyX *= 2
		frequencyY *= 2
		if octaveStitch != nil {
			stitch.width *= 2
			stitch.height *= 2
			stitch.wrapX = 2*stitch.wrapX - turbulencePerlinN
			stitch.wrapY = 2*stitch.wrapY - turbulencePerlinN
		}
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixelOffset := dst.PixOffset(x, y)
			var channels [4]uint8
			for channel := 0; channel < 4; channel++ {
				sum := 0.0
				for octave := 0; octave < cfg.octaves; octave++ {
					o := octaveConfigs[octave]
					sampleX, sampleY := float64(x), float64(y)
					var octaveStitch *turbulenceStitchInfo
					if cfg.stitch {
						octaveStitch = &o.stitch
					}
					noise := turbulenceNoise(
						sampleX*o.frequencyX,
						sampleY*o.frequencyY,
						&table,
						channel,
						octaveStitch,
					)
					if !cfg.fractal {
						noise = math.Abs(noise)
					}
					sum += noise * o.amplitude
				}
				value := turbulenceColorValue(sum, cfg.fractal)
				channels[channel] = filterByte(value * 255)
			}

			// image.RGBA stores premultiplied color components. Turbulence's
			// independently generated alpha channel must therefore premultiply RGB.
			alpha := uint16(channels[3])
			dst.Pix[pixelOffset] = uint8(uint16(channels[0]) * alpha / 255)
			dst.Pix[pixelOffset+1] = uint8(uint16(channels[1]) * alpha / 255)
			dst.Pix[pixelOffset+2] = uint8(uint16(channels[2]) * alpha / 255)
			dst.Pix[pixelOffset+3] = channels[3]
		}
	}
}

func parseConvolveMatrixNumber(raw string, fallback float64) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, nil
	}
	value, end, err := parseSVGNumberAt(raw, 0)
	if err != nil || end != len(raw) {
		return 0, fmt.Errorf("invalid SVG feConvolveMatrix number %q", raw)
	}
	return value, nil
}

func parseConvolveMatrix(node *svgNode) ([]float64, int, int, float64, float64, int, int, string, bool, error) {
	parseOrder := func() (int, int, error) {
		raw := strings.TrimSpace(node.attrs["order"])
		if raw == "" {
			return 3, 3, nil
		}
		invalid := func() (int, int, error) {
			return 0, 0, fmt.Errorf("invalid SVG feConvolveMatrix order")
		}
		// number-optional-number permits a sign to delimit the second number
		// without intervening whitespace (for example, "3+2").
		parseInteger := func(offset int) (int, int, error) {
			start := offset
			if offset < len(raw) && (raw[offset] == '+' || raw[offset] == '-') {
				offset++
			}
			digits := offset
			for offset < len(raw) && raw[offset] >= '0' && raw[offset] <= '9' {
				offset++
			}
			if offset == digits {
				return 0, start, fmt.Errorf("invalid integer")
			}
			value, err := strconv.Atoi(raw[start:offset])
			if err != nil {
				return 0, start, err
			}
			return value, offset, nil
		}
		x, offset, err := parseInteger(0)
		if err != nil || x < 1 || x > 9 {
			return invalid()
		}
		if offset == len(raw) {
			return x, x, nil
		}
		separatorStart := offset
		for offset < len(raw) && isSVGWhitespace(raw[offset]) {
			offset++
		}
		if offset < len(raw) && raw[offset] == ',' {
			offset++
			for offset < len(raw) && isSVGWhitespace(raw[offset]) {
				offset++
			}
		} else if offset == separatorStart && raw[offset] != '+' && raw[offset] != '-' {
			return invalid()
		}
		y, end, err := parseInteger(offset)
		if err != nil || y < 1 || y > 9 {
			return invalid()
		}
		for end < len(raw) && isSVGWhitespace(raw[end]) {
			end++
		}
		if end != len(raw) {
			return invalid()
		}
		return x, y, nil
	}
	columns,rows,err:=parseOrder();if err!=nil{return nil,0,0,0,0,0,0,"",false,err}
	if columns*rows>81{return nil,0,0,0,0,0,0,"",false,fmt.Errorf("SVG feConvolveMatrix kernel exceeds limit")}
	raw := strings.TrimSpace(node.attrs["kernelMatrix"])
	if raw == "" {
		return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix requires kernelMatrix")
	}
	// SVG number lists may omit comma-wsp when the next number starts with
	// a sign. Parse each number lexically instead of using Fields, so values
	// such as "1-1" and "1e-2+3" are split without confusing exponent signs.
	kernel := make([]float64, 0, columns*rows)	for offset := 0; offset < len(raw); {
		for offset < len(raw) && isSVGWhitespace(raw[offset]) {
			offset++
		}
		if offset == len(raw) || raw[offset] == ',' {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix list")
		}
		value, end, parseErr := parseSVGNumberAt(raw, offset)
		if parseErr != nil {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix number")
		}
		if math.Abs(value) > 16 {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix kernel value exceeds limit")
		}
		kernel = append(kernel, value)
		offset = end
		whitespaceStart := offset
		for offset < len(raw) && isSVGWhitespace(raw[offset]) {
			offset++
		}
		hasWhitespace := offset > whitespaceStart		if offset < len(raw) && raw[offset] == ',' {
			offset++
			for offset < len(raw) && isSVGWhitespace(raw[offset]) {
				offset++
			}
			if offset == len(raw) || raw[offset] == ',' {
				return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix list")
			}
		} else if offset < len(raw) && !hasWhitespace && raw[offset] != '+' && raw[offset] != '-' {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix separator")
		}
		if len(kernel) > columns*rows {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix kernelMatrix has too many values")
		}
	}
	if len(kernel) != columns*rows {
		return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix kernelMatrix requires %d values", columns*rows)
	}
	sum := 0.0
	for _, value := range kernel {
		sum += value
	}
	divisor,err:=parseConvolveMatrixNumber(node.attrs["divisor"],sum);if err!=nil{return nil,0,0,0,0,0,0,"",false,err};if divisor==0{divisor=1}
	bias,err:=parseConvolveMatrixNumber(node.attrs["bias"],0);if err!=nil{return nil,0,0,0,0,0,0,"",false,err}
	parseTarget:=func(key string,fallback,limit int)(int,error){raw:=strings.TrimSpace(node.attrs[key]);if raw==""{return fallback,nil};v,e:=strconv.Atoi(raw);if e!=nil||v<0||v>=limit{return 0,fmt.Errorf("invalid SVG feConvolveMatrix %s",key)};return v,nil}
	targetX,err:=parseTarget("targetX",columns/2,columns);if err!=nil{return nil,0,0,0,0,0,0,"",false,err}
	targetY,err:=parseTarget("targetY",rows/2,rows);if err!=nil{return nil,0,0,0,0,0,0,"",false,err}
	edge:=strings.TrimSpace(node.attrs["edgeMode"]);if edge==""{edge="duplicate"};if edge!="duplicate"&&edge!="wrap"&&edge!="none"{return nil,0,0,0,0,0,0,"",false,fmt.Errorf("unsupported SVG feConvolveMatrix edgeMode %q",edge)}
	preserve:=strings.TrimSpace(node.attrs["preserveAlpha"]);if preserve!=""&&preserve!="true"&&preserve!="false"{return nil,0,0,0,0,0,0,"",false,fmt.Errorf("invalid SVG feConvolveMatrix preserveAlpha")}
	return kernel,columns,rows,divisor,bias,targetX,targetY,edge,preserve=="true",nil
}


func parseConvolveKernelUnitLength(node *svgNode) (float64, float64, bool, error) {
	raw := strings.TrimSpace(node.attrs["kernelUnitLength"])
	if raw == "" {
		return 1, 1, false, nil
	}
	x, y, err := parseFilterDeviation(raw)
	if err != nil || x <= 0 || y <= 0 {
		return 0, 0, true, fmt.Errorf("invalid SVG feConvolveMatrix kernelUnitLength")
	}
	return x, y, true, nil
}

// convolveSampleRGBA samples one kernel location with the primitive's edge mode.
// Fractional kernelUnitLength offsets are interpolated in premultiplied RGBA.
func convolveSampleRGBA(src *image.RGBA, x, y float64, edgeMode string) [4]float64 {
	var result [4]float64
	bounds := src.Bounds()
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	if bounds.Empty() || !finiteMatrixValue(x) || !finiteMatrixValue(y) ||
		x < float64(minInt)+2048 || x > float64(maxInt)-2048 ||
		y < float64(minInt)+2048 || y > float64(maxInt)-2048 {
		return result
	}
	if edgeMode == "none" && (x < float64(bounds.Min.X)-1 || x >= float64(bounds.Max.X) ||
		y < float64(bounds.Min.Y)-1 || y >= float64(bounds.Max.Y)) {
		return result
	}
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)
	for oy := 0; oy <= 1; oy++ {
		for ox := 0; ox <= 1; ox++ {
			sx, sy := x0+ox, y0+oy
			switch edgeMode {
			case "wrap":
				sx = bounds.Min.X + ((sx-bounds.Min.X)%bounds.Dx()+bounds.Dx())%bounds.Dx()
				sy = bounds.Min.Y + ((sy-bounds.Min.Y)%bounds.Dy()+bounds.Dy())%bounds.Dy()
			case "duplicate":
				sx = max(bounds.Min.X, min(bounds.Max.X-1, sx))
				sy = max(bounds.Min.Y, min(bounds.Max.Y-1, sy))
			default:
				if !image.Pt(sx, sy).In(bounds) {
					continue
				}
			}
			weight := (1-fx)*(1-fy)
			if ox == 1 { weight = fx*(1-fy) }
			if oy == 1 {
				if ox == 0 { weight = (1-fx)*fy } else { weight = fx*fy }
			}
			offset := src.PixOffset(sx, sy)
			for channel := 0; channel < 4; channel++ {
				result[channel] += float64(src.Pix[offset+channel]) * weight
			}
		}
	}
	return result
}

func convolveMatrixRGBAWithUnitLength(dst, src *image.RGBA, kernel []float64, columns, rows int,
	divisor, bias float64, targetX, targetY int, edgeMode string, preserveAlpha bool,
	stepX, stepY matrix) {
	bounds := src.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var sums [4]float64
			for ky := 0; ky < rows; ky++ {
				for kx := 0; kx < columns; kx++ {
					dx := float64(kx-targetX)*stepX.a + float64(ky-targetY)*stepY.a
					dy := float64(kx-targetX)*stepX.b + float64(ky-targetY)*stepY.b
					sample := convolveSampleRGBA(src, float64(x)+dx, float64(y)+dy, edgeMode)
					weight := kernel[ky*columns+kx]
					for channel := 0; channel < 4; channel++ {
						sums[channel] += sample[channel] * weight
					}
				}
			}
			di := dst.PixOffset(x, y)
			for channel := 0; channel < 4; channel++ {
				if preserveAlpha && channel == 3 {
					dst.Pix[di+channel] = src.Pix[src.PixOffset(x, y)+3]
					continue
				}
				dst.Pix[di+channel] = filterByte(sums[channel]/divisor + bias*255)
			}
			if dst.Pix[di] > dst.Pix[di+3] { dst.Pix[di] = dst.Pix[di+3] }
			if dst.Pix[di+1] > dst.Pix[di+3] { dst.Pix[di+1] = dst.Pix[di+3] }
			if dst.Pix[di+2] > dst.Pix[di+3] { dst.Pix[di+2] = dst.Pix[di+3] }
		}
	}
}

func convolvePrimitiveUnitMatrix(target, filter *svgNode, m matrix, ids map[string]*svgNode) (matrix, error) {
	bounds, err := nodeGeometryBounds(target, ids, make(map[string]bool))
	if err != nil { return matrix{}, err }
	if !bounds.valid || bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY {
		return matrix{}, fmt.Errorf("SVG feConvolveMatrix target has empty bounds")
	}
	// applySVGFilter receives the target's current transformation matrix from
	// renderNodeContent, after the target transform has already been composed.
	// Applying nodeTransform(target) here would therefore double-transform
	// kernelUnitLength offsets.
	base := m
	units := strings.TrimSpace(filter.attrs["primitiveUnits"])
	if units == "" { units = "userSpaceOnUse" }
	if units == "objectBoundingBox" {
		base, err = multiplyFiniteMatrices(base, matrix{
			a: bounds.maxX-bounds.minX, d: bounds.maxY-bounds.minY,
			e: bounds.minX, f: bounds.minY,
		})
		if err != nil { return matrix{}, err }
	} else if units != "userSpaceOnUse" {
		return matrix{}, fmt.Errorf("unsupported primitiveUnits %q", units)
	}
	return base, nil
}

func convolveMatrixRGBA(dst,src *image.RGBA,kernel []float64,columns,rows int,divisor,bias float64,targetX,targetY int,edgeMode string,preserveAlpha bool) {
	bounds:=src.Bounds()
	for y:=bounds.Min.Y;y<bounds.Max.Y;y++ { for x:=bounds.Min.X;x<bounds.Max.X;x++ {
		di:=dst.PixOffset(x,y);var sums [4]float64
		for ky:=0;ky<rows;ky++ { for kx:=0;kx<columns;kx++ {
			sx,sy:=x+kx-targetX,y+ky-targetY
			if edgeMode=="wrap" { sx=bounds.Min.X+((sx-bounds.Min.X)%bounds.Dx()+bounds.Dx())%bounds.Dx();sy=bounds.Min.Y+((sy-bounds.Min.Y)%bounds.Dy()+bounds.Dy())%bounds.Dy() } else if edgeMode=="duplicate" { sx=max(bounds.Min.X,min(bounds.Max.X-1,sx));sy=max(bounds.Min.Y,min(bounds.Max.Y-1,sy)) } else if !image.Pt(sx,sy).In(bounds) { continue }
			si:=src.PixOffset(sx,sy);weight:=kernel[ky*columns+kx]
			for ch:=0;ch<4;ch++ { sums[ch]+=float64(src.Pix[si+ch])*weight }
		} }
		for ch:=0;ch<4;ch++ { if preserveAlpha&&ch==3 { dst.Pix[di+ch]=src.Pix[src.PixOffset(x,y)+3];continue };dst.Pix[di+ch]=filterByte(sums[ch]/divisor+bias*255) }
		// image.RGBA stores premultiplied colors. Convolution kernels and bias
		// can otherwise produce color components greater than the resulting
		// alpha, which would violate that representation's invariant.
		if dst.Pix[di] > dst.Pix[di+3] { dst.Pix[di] = dst.Pix[di+3] }
		if dst.Pix[di+1] > dst.Pix[di+3] { dst.Pix[di+1] = dst.Pix[di+3] }
		if dst.Pix[di+2] > dst.Pix[di+3] { dst.Pix[di+2] = dst.Pix[di+3] }
	} }
}

// morphologyLine applies a sliding minimum or maximum with a monotonic
// deque. Its work is linear in the line length, independent of the radius.
func morphologyLine(dst, src []uint8, radius int, dilate bool) {
	morphologyLineWithDeque(dst, src, radius, dilate, make([]int, len(src)))
}

func morphologyLineWithDeque(dst, src []uint8, radius int, dilate bool, deque []int) {
	if len(dst) == 0 {
		return
	}
	// A radius at least as large as the scanline covers every source pixel
	// for every destination position. Handle it before computing i+radius,
	// which could overflow for an extreme SVG morphology radius.
	if radius >= len(src) {
		if !dilate {
			clear(dst)
			return
		}
		maxValue := uint8(0)
		for _, value := range src {
			if value > maxValue {
				maxValue = value
			}
		}
		for i := range dst {
			dst[i] = maxValue
		}
		return
	}
	// Keep the monotonic deque in a fixed backing array. Advancing a head
	// index avoids reslicing away capacity at the front, which could force
	// repeated allocations while sliding across long monotonic scanlines.
	head, tail, next := 0, 0, 0
	for i := range dst {
		left, right := i-radius, i+radius
		if right >= len(src) {
			right = len(src) - 1
		}
		for next <= right {
			value := src[next]
			for tail > head {
				last := src[deque[tail-1]]
				if (dilate && last > value) || (!dilate && last < value) {
					break
				}
				tail--
			}
			deque[tail] = next
			tail++
			next++
		}
		for head < tail && deque[head] < left {
			head++
		}
		if !dilate && (left < 0 || right < i+radius) {
			dst[i] = 0
		} else if head == tail {
			dst[i] = 0
		} else {
			dst[i] = src[deque[head]]		}
	}
}

func morphologyRGBAOneAxis(dst, src *image.RGBA, radius int, horizontal, dilate bool) {
	bounds := src.Bounds()
	length := bounds.Dy()
	if horizontal {
		length = bounds.Dx()
	}
	lineIn, lineOut := make([]uint8, length), make([]uint8, length)
	deque := make([]int, length)
	if horizontal {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for ch := 0; ch < 4; ch++ {
				sourceRow := src.PixOffset(bounds.Min.X, y)
				destinationRow := dst.PixOffset(bounds.Min.X, y)
				for x := 0; x < length; x++ {
					lineIn[x] = src.Pix[sourceRow+x*4+ch]
				}				morphologyLineWithDeque(lineOut, lineIn, radius, dilate, deque)
				for x := 0; x < length; x++ {
					dst.Pix[destinationRow+x*4+ch] = lineOut[x]
				}
			}
		}
		return
	}
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for ch := 0; ch < 4; ch++ {
			for y := 0; y < length; y++ {
				lineIn[y] = src.Pix[src.PixOffset(x, bounds.Min.Y+y)+ch]
			}
			morphologyLineWithDeque(lineOut, lineIn, radius, dilate, deque)
			for y := 0; y < length; y++ {
				dst.Pix[dst.PixOffset(x, bounds.Min.Y+y)+ch] = lineOut[y]
			}
		}
	}
}

func morphologyRGBA(dst, tmp, src *image.RGBA, radiusX, radiusY int, dilate bool) {
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	lineIn, lineOut := make([]uint8, max(width, height)), make([]uint8, max(width, height))
	deque := make([]int, max(width, height))
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for ch := 0; ch < 4; ch++ {
			for x := 0; x < width; x++ { lineIn[x] = src.Pix[src.PixOffset(bounds.Min.X+x, y)+ch] }
			morphologyLineWithDeque(lineOut[:width], lineIn[:width], radiusX, dilate, deque)
			for x := 0; x < width; x++ { tmp.Pix[tmp.PixOffset(bounds.Min.X+x, y)+ch] = lineOut[x] }
		}
	}
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for ch := 0; ch < 4; ch++ {
			for y := 0; y < height; y++ { lineIn[y] = tmp.Pix[tmp.PixOffset(x, bounds.Min.Y+y)+ch] }
			morphologyLineWithDeque(lineOut[:height], lineIn[:height], radiusY, dilate, deque)
			for y := 0; y < height; y++ { dst.Pix[dst.PixOffset(x, bounds.Min.Y+y)+ch] = lineOut[y] }
		}
	}
}

type componentTransferFunction struct {
	kind string
	values []float64
	slope, intercept, amplitude, exponent, offset float64
}

func parseComponentTransfer(primitive *svgNode) ([4]componentTransferFunction, error) {
	var functions [4]componentTransferFunction
	indexes := map[string]int{"feFuncR":0, "feFuncG":1, "feFuncB":2, "feFuncA":3}
	for _, child := range primitive.children {
		if isSVGFilterInertChildElement(child.name) {
			continue
		}
		index, ok := indexes[child.name]
		if !ok { return functions, fmt.Errorf("%w: component transfer child %s", ErrUnsupportedElement, child.name) }
		// Filter Effects specifies that the last transfer function of a
		// given channel wins when the same feFunc* element occurs more than
		// once. Parse every occurrence in document order and overwrite the
		// prior channel function.
		fn, err := parseComponentTransferFunction(child)
		if err != nil { return functions, fmt.Errorf("%s: %w", child.name, err) }
		functions[index] = fn
	}
	return functions, nil
}

func parseComponentTransferFunction(node *svgNode) (componentTransferFunction, error) {
	for _, child := range node.children {
		if !isSVGFilterAnimationChildElement(child.name) {
			return componentTransferFunction{}, fmt.Errorf("%w: SVG %s child %s", ErrUnsupportedElement, node.name, child.name)
		}
	}
	fn := componentTransferFunction{kind: strings.TrimSpace(node.attrs["type"]), slope:1, amplitude:1, exponent:1}
	if fn.kind == "" { fn.kind = "identity" }
	switch fn.kind {
	case "identity":
	case "table", "discrete":
		values, err := parseComponentTransferTableValues(node.attrs["tableValues"])
		if err != nil {
			return fn, fmt.Errorf("%s tableValues: %w", fn.kind, err)
		}
		fn.values = values
	case "linear":
		var err error
		fn.slope, err = parseFilterNumber(node.attrs["slope"], 1); if err != nil { return fn, err }
		fn.intercept, err = parseFilterNumber(node.attrs["intercept"], 0); if err != nil { return fn, err }
	case "gamma":
		var err error
		fn.amplitude, err = parseFilterNumber(node.attrs["amplitude"], 1); if err != nil { return fn, err }
		fn.exponent, err = parseFilterNumber(node.attrs["exponent"], 1); if err != nil { return fn, err }
		fn.offset, err = parseFilterNumber(node.attrs["offset"], 0); if err != nil { return fn, err }
		if fn.exponent < 0 { return fn, fmt.Errorf("gamma exponent must not be negative") }
	default:
		return fn, fmt.Errorf("unsupported component transfer type %q", fn.kind)
	}
	for _, v := range []float64{fn.slope, fn.intercept, fn.amplitude, fn.exponent, fn.offset} {
		if math.Abs(v) > 16 { return fn, fmt.Errorf("component transfer parameter exceeds limit") }
	}
	return fn, nil
}

// parseComponentTransferTableValues parses the SVG number-list grammar used
// by tableValues. In addition to comma-wsp, SVG permits adjacent numbers when
// the following number begins with an explicit sign (for example, "0.2-0.4").
func parseComponentTransferTableValues(raw string) ([]float64, error) {
	values, err := parseSVGFilterNumberList(raw, 256)
	if err != nil {
		return nil, err
	}
	// Filter Effects defines an empty tableValues list as an identity
	// transfer function. Preserve the empty slice so apply() can distinguish
	// this case from a one-entry lookup table.
	return values, nil
}

// parseSVGFilterNumberList parses an SVG comma-wsp number list, including
// adjacent signed numbers. maxCount bounds allocations and parser work.
func parseSVGFilterNumberList(raw string, maxCount int) ([]float64, error) {
	values := make([]float64, 0, 8)
	offset := skipSVGWhitespace(raw, 0)
	if offset == len(raw) {
		return values, nil
	}
	for {
		value, next, err := parseSVGNumberAt(raw, offset)
		if err != nil {
			return nil, fmt.Errorf("invalid SVG number at byte %d", offset)
		}
		if math.Abs(value) > 16 {
			return nil, fmt.Errorf("SVG filter number exceeds limit")
		}
		values = append(values, value)
		if len(values) > maxCount {
			return nil, fmt.Errorf("SVG filter number count exceeds limit")
		}

		offset = next
		whitespaceStart := offset
		offset = skipSVGWhitespace(raw, offset)
		hasWhitespace := offset > whitespaceStart
		if offset == len(raw) {
			return values, nil
		}
		if raw[offset] == ',' {
			offset++
			offset = skipSVGWhitespace(raw, offset)
			if offset == len(raw) || raw[offset] == ',' {
				return nil, fmt.Errorf("invalid comma separator")
			}
			continue
		}
		if !hasWhitespace && raw[offset] != '+' && raw[offset] != '-' {
			return nil, fmt.Errorf("invalid number separator at byte %d", offset)
		}
	}
}

func (fn componentTransferFunction) apply(v float64) float64 {
	switch fn.kind {
	case "table":
		if len(fn.values) == 0 { return v }
		if len(fn.values) == 1 { return fn.values[0] }
		position := v * float64(len(fn.values)-1)
		index := int(math.Floor(position))
		if index >= len(fn.values)-1 { return fn.values[len(fn.values)-1] }
		fraction := position - float64(index)
		return fn.values[index]*(1-fraction) + fn.values[index+1]*fraction
	case "discrete":
		if len(fn.values) == 0 { return v }
		index := int(math.Floor(v * float64(len(fn.values))))
		if index >= len(fn.values) { index = len(fn.values)-1 }
		return fn.values[index]
	case "linear":
		return fn.slope*v + fn.intercept
	case "gamma":
		return fn.amplitude*math.Pow(v, fn.exponent) + fn.offset
	default:
		return v
	}
}

func applyComponentTransfer(dst, src *image.RGBA, functions [4]componentTransferFunction) {
	bounds := src.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			si, di := src.PixOffset(x,y), dst.PixOffset(x,y)
			alpha := float64(src.Pix[si+3]) / 255
			var channels [4]float64
			if alpha > 0 {
				for ch:=0; ch<3; ch++ { channels[ch] = math.Min(1, float64(src.Pix[si+ch])/255/alpha) }
			}
			channels[3] = alpha
			for ch:=0; ch<4; ch++ { channels[ch] = math.Max(0, math.Min(1, functions[ch].apply(channels[ch]))) }
			newAlpha := channels[3]
			for ch:=0; ch<3; ch++ { dst.Pix[di+ch] = filterByte(channels[ch]*newAlpha*255) }
			dst.Pix[di+3] = filterByte(newAlpha*255)
		}
	}
}

// parseColorMatrixValues validates the parameters for the SVG feColorMatrix
// primitive. Values are kept as floats until pixel processing to avoid
// repeated quantization.
func parseColorMatrixValues(mode, raw string) ([]float64, error) {
	values, err := parseSVGFilterNumberList(raw, 20)
	if err != nil {
		return nil, fmt.Errorf("SVG feColorMatrix values: %w", err)
	}
	switch mode {
	case "matrix":
		if len(values) == 0 {
			values = []float64{1,0,0,0,0, 0,1,0,0,0, 0,0,1,0,0, 0,0,0,1,0}
		} else if len(values) != 20 {
			return nil, fmt.Errorf("SVG feColorMatrix type=matrix requires 20 values")
		}
	case "saturate", "hueRotate":
		if len(values) == 0 { values = []float64{1}; if mode == "hueRotate" { values[0] = 0 } }
		if len(values) != 1 { return nil, fmt.Errorf("SVG feColorMatrix type=%s requires one value", mode) }
	case "luminanceToAlpha":
		if len(values) != 0 { return nil, fmt.Errorf("SVG feColorMatrix type=luminanceToAlpha does not accept values") }
	default:
		return nil, fmt.Errorf("unsupported SVG feColorMatrix type %q", mode)
	}
	return values, nil
}

func applyColorMatrix(dst, src *image.RGBA, mode string, values []float64) {
	b := src.Bounds()
	var matrix [20]float64
	switch mode {
	case "matrix":
		copy(matrix[:], values)
	case "saturate":
		s := values[0]
		matrix = [20]float64{
			0.213+0.787*s, 0.715-0.715*s, 0.072-0.072*s, 0, 0,
			0.213-0.213*s, 0.715+0.285*s, 0.072-0.072*s, 0, 0,
			0.213-0.213*s, 0.715-0.715*s, 0.072+0.928*s, 0, 0,
			0, 0, 0, 1, 0,
		}
	case "hueRotate":
		radians := math.Mod(values[0], 360) * math.Pi / 180
		cos, sin := math.Cos(radians), math.Sin(radians)
		matrix = [20]float64{
			0.213+cos*0.787-sin*0.213, 0.715-cos*0.715-sin*0.715, 0.072-cos*0.072+sin*0.928, 0, 0,
			0.213-cos*0.213+sin*0.143, 0.715+cos*0.285+sin*0.140, 0.072-cos*0.072-sin*0.283, 0, 0,
			0.213-cos*0.213-sin*0.787, 0.715-cos*0.715+sin*0.715, 0.072+cos*0.928+sin*0.072, 0, 0,
			0, 0, 0, 1, 0,
		}
	case "luminanceToAlpha":
		matrix = [20]float64{
			0,0,0,0,0, 0,0,0,0,0, 0,0,0,0,0,
			0.2125,0.7154,0.0721,0,0,
		}
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			si, di := src.PixOffset(x,y), dst.PixOffset(x,y)
			a := float64(src.Pix[si+3]) / 255
			var in [5]float64
			if a > 0 {
				in[0] = math.Min(1, float64(src.Pix[si])/255/a)
				in[1] = math.Min(1, float64(src.Pix[si+1])/255/a)
				in[2] = math.Min(1, float64(src.Pix[si+2])/255/a)
			}
			in[3], in[4] = a, 1
			var out [4]float64
			for row := 0; row < 4; row++ {
				for col := 0; col < 5; col++ { out[row] += matrix[row*5+col] * in[col] }
				out[row] = math.Max(0, math.Min(1, out[row]))
			}
			alpha := out[3]
			for ch := 0; ch < 3; ch++ { dst.Pix[di+ch] = filterByte(out[ch]*alpha*255) }
			dst.Pix[di+3] = filterByte(alpha*255)
		}	}
}

func parseCompositeCoefficient(raw string) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	value, end, err := parseSVGNumberAt(raw, 0)
	if err != nil || skipSVGWhitespace(raw, end) != len(raw) {
		return 0, fmt.Errorf("invalid SVG feComposite coefficient %q", raw)
	}
	return value, nil
}

func parseFilterNumber(raw string,fallback float64)(float64,error){
	raw=strings.TrimSpace(raw);if raw==""{return fallback,nil}
	v,err:=strconv.ParseFloat(raw,64);if err!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,fmt.Errorf("invalid SVG filter number %q",raw)}
	return v,nil
}

// parseFilterAlphaValue accepts the number-or-percentage grammar used by
// flood-opacity. Percentages are converted to their unit interval equivalent;
// the computed value is clamped by the primitive renderer.
func parseFilterAlphaValue(raw string, fallback float64) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" { return fallback, nil }
	if strings.HasSuffix(raw, "%") {
		value, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(raw, "%")), 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return 0, fmt.Errorf("invalid SVG filter alpha %q", raw)
		}
		return value / 100, nil
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("invalid SVG filter alpha %q", raw)
	}
	return value, nil
}
func isSVGWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

func skipSVGWhitespace(raw string, offset int) int {
	for offset < len(raw) && isSVGWhitespace(raw[offset]) {
		offset++
	}
	return offset
}
// parseSVGNumberAt parses the SVG decimal-number grammar at offset. Unlike
// strconv.ParseFloat alone, it deliberately rejects Go-only forms such as
// hexadecimal floats and non-ASCII whitespace.
func parseSVGNumberAt(raw string, offset int) (float64, int, error) {
	start := offset
	if offset < len(raw) && (raw[offset] == '+' || raw[offset] == '-') {
		offset++
	}
	digits := 0
	for offset < len(raw) && raw[offset] >= '0' && raw[offset] <= '9' {
		offset++
		digits++
	}
	if offset < len(raw) && raw[offset] == '.' {
		offset++
		for offset < len(raw) && raw[offset] >= '0' && raw[offset] <= '9' {
			offset++
			digits++
		}
	}
	if digits == 0 {
		return 0, start, fmt.Errorf("invalid SVG filter deviation")
	}
	if offset < len(raw) && (raw[offset] == 'e' || raw[offset] == 'E') {
		offset++
		if offset < len(raw) && (raw[offset] == '+' || raw[offset] == '-') {
			offset++
		}
		exponentStart := offset
		for offset < len(raw) && raw[offset] >= '0' && raw[offset] <= '9' {
			offset++
		}
		if offset == exponentStart {
			return 0, start, fmt.Errorf("invalid SVG filter deviation")
		}
	}
	value, err := strconv.ParseFloat(raw[start:offset], 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, start, fmt.Errorf("invalid SVG filter deviation")
	}
	return value, offset, nil
}

func parseFilterDeviation(raw string) (float64, float64, error) {
	i := skipSVGWhitespace(raw, 0)
	if i == len(raw) {
		return 0, 0, nil
	}
	x, next, err := parseSVGNumberAt(raw, i)
	if err != nil {
		return 0, 0, err
	}
	i = next
	whitespaceStart := i
	i = skipSVGWhitespace(raw, i)
	hasWhitespace := i > whitespaceStart
	if i == len(raw) {
		if x < 0 {
			return 0, 0, fmt.Errorf("negative SVG filter deviation")
		}
		return x, x, nil
	}
	if raw[i] == ',' {
		i++
		i = skipSVGWhitespace(raw, i)
	} else if !hasWhitespace {
		return 0, 0, fmt.Errorf("invalid SVG filter deviation")
	}
	y, next, err := parseSVGNumberAt(raw, i)
	if err != nil {
		return 0, 0, err
	}
	i = skipSVGWhitespace(raw, next)
	if i != len(raw) {
		return 0, 0, fmt.Errorf("invalid SVG filter deviation")
	}
	if x < 0 || y < 0 {
		return 0, 0, fmt.Errorf("negative SVG filter deviation")
	}
	return x, y, nil
}
func gaussianKernel(sigma float64)[]float64{
	if sigma<=0{return []float64{1}}
	r:=int(math.Ceil(3*sigma));k:=make([]float64,2*r+1);sum:=0.0
	for i:=-r;i<=r;i++{v:=math.Exp(-float64(i*i)/(2*sigma*sigma));k[i+r]=v;sum+=v}
	for i:=range k{k[i]/=sum};return k
}
func copyFilterSurface(dst, src *image.RGBA) {
	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		di, si := dst.PixOffset(bounds.Min.X, y), src.PixOffset(bounds.Min.X, y)
		copy(dst.Pix[di:di+bounds.Dx()*4], src.Pix[si:si+bounds.Dx()*4])
	}
}

func writeBlurPixel(pix []uint8, pixel int, sums [4]float64) {
	alpha := filterByte(sums[3])
	pix[pixel+3] = alpha
	for channel := 0; channel < 3; channel++ {
		value := filterByte(sums[channel])
		if value > alpha { value = alpha }
		pix[pixel+channel] = value
	}
}

func gaussianBlurRGBAOneAxis(dst, src *image.RGBA, sx, sy float64) {
	horizontal := sx > 0
	sigma := sy
	if horizontal {
		sigma = sx
	}
	kernel := gaussianKernel(sigma)
	radius := len(kernel) / 2
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width == 0 || height == 0 {
		return
	}

	if horizontal {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			sourceRow := src.PixOffset(bounds.Min.X, y)
			destinationRow := dst.PixOffset(bounds.Min.X, y)
			for x := 0; x < width; x++ {
				var sums [4]float64
				first := max(0, radius-x)
				last := min(len(kernel), width+radius-x)
				for k := first; k < last; k++ {
					sample := sourceRow + (x+k-radius)*4
					weight := kernel[k]
					for channel := 0; channel < 4; channel++ {
						sums[channel] += float64(src.Pix[sample+channel]) * weight
					}
				}
				writeBlurPixel(dst.Pix, destinationRow+x*4, sums)
			}
		}
		return
	}

	sourceOrigin := src.PixOffset(bounds.Min.X, bounds.Min.Y)
	for y := 0; y < height; y++ {
		destinationRow := dst.PixOffset(bounds.Min.X, bounds.Min.Y+y)
		first := max(0, radius-y)
		last := min(len(kernel), height+radius-y)
		for x := 0; x < width; x++ {
			var sums [4]float64
			for k := first; k < last; k++ {
				sample := sourceOrigin + (y+k-radius)*src.Stride + x*4
				weight := kernel[k]
				for channel := 0; channel < 4; channel++ {
					sums[channel] += float64(src.Pix[sample+channel]) * weight
				}
			}
			writeBlurPixel(dst.Pix, destinationRow+x*4, sums)
		}
	}
}

func gaussianBlurRGBA(dst, tmp, src *image.RGBA, sx, sy float64) {
	horizontal, vertical := gaussianKernel(sx), gaussianKernel(sy)
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width == 0 || height == 0 {
		return
	}
	radiusX, radiusY := len(horizontal)/2, len(vertical)/2

	// Horizontal convolution uses clipped tap ranges. Computing the range
	// once per output pixel avoids a bounds branch for every kernel tap.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		sourceRow := src.PixOffset(bounds.Min.X, y)
		tmpRow := tmp.PixOffset(bounds.Min.X, y)
		for x := 0; x < width; x++ {
			var sums [4]float64
			first := max(0, radiusX-x)
			last := min(len(horizontal), width+radiusX-x)
			for k := first; k < last; k++ {
				sample := sourceRow + (x+k-radiusX)*4
				weight := horizontal[k]
				for channel := 0; channel < 4; channel++ {
					sums[channel] += float64(src.Pix[sample+channel]) * weight
				}
			}
			writeBlurPixel(tmp.Pix, tmpRow+x*4, sums)
		}
	}

	// Vertical convolution uses row strides and one clipped tap range per
	// output row, since every pixel in a row shares the same valid Y samples.
	tmpOrigin := tmp.PixOffset(bounds.Min.X, bounds.Min.Y)
	for y := 0; y < height; y++ {
		destinationRow := dst.PixOffset(bounds.Min.X, bounds.Min.Y+y)
		first := max(0, radiusY-y)
		last := min(len(vertical), height+radiusY-y)
		for x := 0; x < width; x++ {
			var sums [4]float64
			for k := first; k < last; k++ {
				sample := tmpOrigin + (y+k-radiusY)*tmp.Stride + x*4
				weight := vertical[k]
				for channel := 0; channel < 4; channel++ {
					sums[channel] += float64(tmp.Pix[sample+channel]) * weight
				}
			}
			writeBlurPixel(dst.Pix, destinationRow+x*4, sums)
		}
	}
}

func offsetRGBA(dst, src *image.RGBA, dx, dy int) {
	// Iterate destination coordinates: the offset can move valid source pixels
	// outside the source's original coordinate rectangle. Guard subtraction
	// before calculating source coordinates so extreme offsets cannot wrap.
	dstBounds, srcBounds := dst.Bounds(), src.Bounds()
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	for y := dstBounds.Min.Y; y < dstBounds.Max.Y; y++ {
		if (dy > 0 && y < minInt+dy) || (dy < 0 && y > maxInt+dy) { continue }
		sy := y - dy
		if sy < srcBounds.Min.Y || sy >= srcBounds.Max.Y { continue }
		for x := dstBounds.Min.X; x < dstBounds.Max.X; x++ {
			if (dx > 0 && x < minInt+dx) || (dx < 0 && x > maxInt+dx) { continue }
			sx := x - dx
			if sx < srcBounds.Min.X || sx >= srcBounds.Max.X { continue }
			si, di := src.PixOffset(sx, sy), dst.PixOffset(x, y)
			copy(dst.Pix[di:di+4], src.Pix[si:si+4])
		}
	}
}
 
// offsetRGBAFloat translates a filter surface by a subpixel offset. Samples
// outside the source bounds are transparent, and interpolation is performed// on premultiplied channels to preserve image.RGBA's representation.
func offsetRGBAFloat(dst, src *image.RGBA, dx, dy float64) {
	bounds := dst.Bounds()
	sourceBounds := src.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			sx, sy := float64(x)-dx, float64(y)-dy
			// Keep the sample coordinates near the source bounds before
			// converting to int. Besides avoiding implementation-dependent
			// float-to-int overflow, this also makes x0+1/y0+1 safe.
			minInt := int(^uint(0) >> 1)
			minInt = -minInt - 1
			maxInt := int(^uint(0) >> 1)
			if math.IsNaN(sx) || math.IsNaN(sy) || math.IsInf(sx, 0) || math.IsInf(sy, 0) ||
				sx < float64(sourceBounds.Min.X)-1 || sx >= float64(sourceBounds.Max.X) ||
				sy < float64(sourceBounds.Min.Y)-1 || sy >= float64(sourceBounds.Max.Y) ||
				sx < float64(minInt)+2048 || sx > float64(maxInt)-2048 ||
				sy < float64(minInt)+2048 || sy > float64(maxInt)-2048 {				di := dst.PixOffset(x, y)
				clear(dst.Pix[di : di+4])
				continue
			}
			x0, y0 := int(math.Floor(sx)), int(math.Floor(sy))
			fx, fy := sx-float64(x0), sy-float64(y0)
			var sums [4]float64
			for oy := 0; oy <= 1; oy++ {
				for ox := 0; ox <= 1; ox++ {
					px, py := x0+ox, y0+oy
					if !image.Pt(px, py).In(sourceBounds) { continue }
					weight := (1-fx)*(1-fy)
					if ox == 1 { weight = fx*(1-fy) }
					if oy == 1 {
						if ox == 0 { weight = (1-fx)*fy } else { weight = fx*fy }
					}
					si := src.PixOffset(px, py)
					for ch := 0; ch < 4; ch++ { sums[ch] += float64(src.Pix[si+ch])*weight }
				}
			}
			di := dst.PixOffset(x, y)
			for ch := 0; ch < 4; ch++ { dst.Pix[di+ch] = filterByte(sums[ch]) }
			for ch := 0; ch < 3; ch++ { if dst.Pix[di+ch] > dst.Pix[di+3] { dst.Pix[di+ch] = dst.Pix[di+3] } }
		}
	}
}

// filterByte converts a floating-point filter channel to its byte representation.
// Treat NaN as transparent/zero and infinities as saturated endpoints so malformed
// intermediate arithmetic cannot produce architecture-dependent byte values.
func filterByte(v float64) uint8 {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if math.IsInf(v, 1) || v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}
// blendSeparableChannel implements the separable blend functions from
// Compositing and Blending Level 1. Inputs and output are unpremultiplied
// channel values normalized to [0,1].
func blendSeparableChannel(backdrop, source float64, mode string) float64 {
	var result float64
	switch mode {
	case "color-dodge":
		if backdrop == 0 { result = 0 } else if source == 1 { result = 1 } else { result = math.Min(1, backdrop/(1-source)) }
	case "color-burn":
		if backdrop == 1 { result = 1 } else if source == 0 { result = 0 } else { result = 1-math.Min(1, (1-backdrop)/source) }
	case "hard-light":
		if source <= 0.5 { result = 2*backdrop*source } else { result = 1-(1-backdrop)*(1-(2*source-1)) }
	case "overlay":
		if backdrop <= 0.5 { result = 2*backdrop*source } else { result = 1-(1-source)*(1-(2*backdrop-1)) }
	case "soft-light":
		if source <= 0.5 {
			result = backdrop-(1-2*source)*backdrop*(1-backdrop)
		} else {
			d := math.Sqrt(backdrop)
			if backdrop <= 0.25 { d = ((16*backdrop-12)*backdrop+4)*backdrop }
			result = backdrop+(2*source-1)*(d-backdrop)
		}
	case "difference":
		result = math.Abs(backdrop-source)
	case "exclusion":
		result = backdrop+source-2*backdrop*source
	default:
		result = source
	}
	return math.Max(0, math.Min(1, result))
}

// blendNonSeparableColor implements the hue, saturation, color, and
// luminosity blend modes using the W3C ClipColor/SetLum/SetSat definitions.
// All colors are unpremultiplied RGB triples normalized to [0,1].
func blendNonSeparableColor(backdrop, source [3]float64, mode string) [3]float64 {
	var result [3]float64
	switch mode {
	case "hue":
		result = setLumBlendColor(setSatBlendColor(source, satBlendColor(backdrop)), lumBlendColor(backdrop))
	case "saturation":
		result = setLumBlendColor(setSatBlendColor(backdrop, satBlendColor(source)), lumBlendColor(backdrop))
	case "color":
		result = setLumBlendColor(source, lumBlendColor(backdrop))
	case "luminosity":
		result = setLumBlendColor(backdrop, lumBlendColor(source))
	default:
		return source
	}
	for i := range result {
		result[i] = math.Max(0, math.Min(1, result[i]))
	}
	return result
}

func lumBlendColor(c [3]float64) float64 {
	return 0.3*c[0] + 0.59*c[1] + 0.11*c[2]
}

func satBlendColor(c [3]float64) float64 {
	minimum, maximum := c[0], c[0]
	for i := 1; i < 3; i++ {
		minimum = math.Min(minimum, c[i])
		maximum = math.Max(maximum, c[i])
	}
	return maximum - minimum
}

func clipBlendColor(c [3]float64) [3]float64 {
	l := lumBlendColor(c)
	minimum, maximum := c[0], c[0]
	for i := 1; i < 3; i++ {
		minimum = math.Min(minimum, c[i])
		maximum = math.Max(maximum, c[i])
	}
	if minimum < 0 && l != minimum {
		for i := range c {
			c[i] = l + (c[i]-l)*l/(l-minimum)
		}
	}
	if maximum > 1 && maximum != l {
		for i := range c {
			c[i] = l + (c[i]-l)*(1-l)/(maximum-l)
		}
	}
	return c
}

func setLumBlendColor(c [3]float64, luminosity float64) [3]float64 {
	delta := luminosity - lumBlendColor(c)
	for i := range c {
		c[i] += delta
	}
	return clipBlendColor(c)
}

func setSatBlendColor(c [3]float64, saturation float64) [3]float64 {
	// Sort channel indices by value while retaining their original positions.
	indices := [3]int{0, 1, 2}
	for i := 0; i < 2; i++ {
		for j := i + 1; j < 3; j++ {
			if c[indices[i]] > c[indices[j]] {
				indices[i], indices[j] = indices[j], indices[i]
			}
		}
	}
	minimum, middle, maximum := indices[0], indices[1], indices[2]
	var result [3]float64
	if c[maximum] > c[minimum] {
		result[middle] = (c[middle]-c[minimum])*saturation/(c[maximum]-c[minimum])
		result[maximum] = saturation
	}
	return result
}

func isNonSeparableBlendMode(mode string) bool {
	return mode == "hue" || mode == "saturation" || mode == "color" || mode == "luminosity"
}

func blendFilterSurfaces(dst, a, b *image.RGBA, mode string) {
	bounds := dst.Bounds()
	aBounds, bBounds := a.Bounds(), b.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var ap, bp [4]uint8 // Pixels outside either input are transparent.
			if image.Pt(x, y).In(aBounds) { i := a.PixOffset(x, y); copy(ap[:], a.Pix[i:i+4]) }
			if image.Pt(x, y).In(bBounds) { i := b.PixOffset(x, y); copy(bp[:], b.Pix[i:i+4]) }
			di := dst.PixOffset(x, y)
			aa, ba := float64(ap[3])/255, float64(bp[3])/255
			for ch := 0; ch < 3; ch++ {
				as, bd := float64(ap[ch])/255, float64(bp[ch])/255
				var mixed float64
				switch mode {
				case "multiply": mixed = as*bd + as*(1-ba) + bd*(1-aa)
				case "screen": mixed = as*ba + bd*aa - as*bd + as*(1-ba) + bd*(1-aa)
				case "darken": mixed = math.Min(as*ba, bd*aa) + as*(1-ba) + bd*(1-aa)
				case "lighten": mixed = math.Max(as*ba, bd*aa) + as*(1-ba) + bd*(1-aa)
				case "color-dodge", "color-burn", "hard-light", "soft-light", "difference", "exclusion", "overlay":
					cs, cb := 0.0, 0.0
					if aa > 0 { cs = as / aa }
					if ba > 0 { cb = bd / ba }
					mixed = as*(1-ba) + bd*(1-aa) + aa*ba*blendSeparableChannel(cb, cs, mode)
				case "hue", "saturation", "color", "luminosity":
					var sourceColor, backdropColor [3]float64
					for i := 0; i < 3; i++ {
						if aa > 0 { sourceColor[i] = float64(ap[i])/255/aa }
						if ba > 0 { backdropColor[i] = float64(bp[i])/255/ba }
					}
					mixedColor := blendNonSeparableColor(backdropColor, sourceColor, mode)
					mixed = as*(1-ba) + bd*(1-aa) + aa*ba*mixedColor[ch]
				default: mixed = as + bd*(1-aa)
				}
				dst.Pix[di+ch] = filterByte(mixed*255)
			}
			dst.Pix[di+3] = filterByte((aa+ba-aa*ba)*255)
			alpha := dst.Pix[di+3]
			for ch := 0; ch < 3; ch++ {
				if dst.Pix[di+ch] > alpha {
					dst.Pix[di+ch] = alpha
				}
			}
		}
	}
}

// blendFilterSurfacesNoComposite applies the blend mixing step without
// the Source Over compositing step. The source alpha is retained because the
// result is the source image with its color blended in place.
func blendFilterSurfacesNoComposite(dst, a, b *image.RGBA, mode string) {
	bounds := dst.Bounds()
	aBounds, bBounds := a.Bounds(), b.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var ap, bp [4]uint8
			if image.Pt(x, y).In(aBounds) {
				i := a.PixOffset(x, y)
				copy(ap[:], a.Pix[i:i+4])
			}
			if image.Pt(x, y).In(bBounds) {
				i := b.PixOffset(x, y)
				copy(bp[:], b.Pix[i:i+4])
			}
			di := dst.PixOffset(x, y)
			aa, ba := float64(ap[3])/255, float64(bp[3])/255
			dst.Pix[di+3] = ap[3]
			if aa == 0 {
				dst.Pix[di] = 0
				dst.Pix[di+1] = 0
				dst.Pix[di+2] = 0
				continue
			}
			for ch := 0; ch < 3; ch++ {
				cs := float64(ap[ch]) / 255 / aa
				cb := 0.0
				if ba > 0 {
					cb = float64(bp[ch]) / 255 / ba
				}
				mixed := cs
				if ba > 0 {
					var blended float64
					switch mode {
					case "multiply":
						blended = cs * cb
					case "screen":
						blended = cs + cb - cs*cb
					case "darken":
						blended = math.Min(cs, cb)
					case "lighten":
						blended = math.Max(cs, cb)
					case "color-dodge", "color-burn", "hard-light", "soft-light", "difference", "exclusion", "overlay":
						blended = blendSeparableChannel(cb, cs, mode)
					case "hue", "saturation", "color", "luminosity":
						var sourceColor, backdropColor [3]float64
						for i := 0; i < 3; i++ {
							if aa > 0 { sourceColor[i] = float64(ap[i])/255/aa }
							if ba > 0 { backdropColor[i] = float64(bp[i])/255/ba }
						}
						blended = blendNonSeparableColor(backdropColor, sourceColor, mode)[ch]
					default:
						blended = cs
					}
					mixed = (1-ba)*cs + ba*blended
				}
				dst.Pix[di+ch] = filterByte(mixed * aa * 255)
			}
		}
	}
}

func compositeFilterSurfaces(dst, a, b *image.RGBA, op string, k [4]float64) {
	bounds := dst.Bounds()
	aBounds, bBounds := a.Bounds(), b.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var ap, bp [4]uint8
			if image.Pt(x, y).In(aBounds) { i := a.PixOffset(x, y); copy(ap[:], a.Pix[i:i+4]) }
			if image.Pt(x, y).In(bBounds) { i := b.PixOffset(x, y); copy(bp[:], b.Pix[i:i+4]) }
			di := dst.PixOffset(x, y)
			sa, da := float64(ap[3])/255, float64(bp[3])/255
			fa, fb := 1.0, 1.0-sa
			switch op {
			case "in": fa, fb = da, 0
			case "out": fa, fb = 1-da, 0
			case "atop": fa, fb = da, 1-sa
			case "xor": fa, fb = 1-da, 1-sa
			case "lighter": fa, fb = 1, 1
			}
			for ch := 0; ch < 4; ch++ {
				s, d := float64(ap[ch])/255, float64(bp[ch])/255
				var value float64
				if op == "arithmetic" { value = k[0]*s*d + k[1]*s + k[2]*d + k[3] } else { value = fa*s + fb*d }
				dst.Pix[di+ch] = filterByte(value*255)
			}
			// The arithmetic operator is component-wise and clamps each
			// RGBA result channel independently. Porter-Duff operators operate
			// on premultiplied colors and retain the RGB <= alpha invariant.
			if op != "arithmetic" {
				alpha := dst.Pix[di+3]
				for ch := 0; ch < 3; ch++ {
					if dst.Pix[di+ch] > alpha {
						dst.Pix[di+ch] = alpha
					}
				}
			}
		}
	}
}

func mergeFilterSurface(dst, src *image.RGBA) {
	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			si, di := src.PixOffset(x, y), dst.PixOffset(x, y)
			sa := float64(src.Pix[si+3])/255
			inv := 1-sa
			for ch := 0; ch < 3; ch++ { dst.Pix[di+ch] = filterByte(float64(src.Pix[si+ch]) + float64(dst.Pix[di+ch])*inv) }
			dst.Pix[di+3] = filterByte(float64(src.Pix[si+3]) + float64(dst.Pix[di+3])*inv)
		}
	}
}


// filterColorInterpolation resolves the inherited color-interpolation-filters
// setting. SVG defaults filter primitives to linearRGB.
func filterColorInterpolation(primitive, filter *svgNode, inherited ...string) (string, error) {
	for _, node := range []*svgNode{primitive, filter} {
		if node == nil { continue }
		value := strings.TrimSpace(nodeProperty(node, "color-interpolation-filters"))
		if value == "" || strings.EqualFold(value, "inherit") || strings.EqualFold(value, "unset") { continue }
		switch strings.ToLower(value) {
		case "initial":
			return "linearRGB", nil
		case "linearrgb", "auto":
			// "auto" permits the user agent to choose either supported
			// interpolation space. Choose linearRGB for deterministic output.
			return "linearRGB", nil
		case "srgb":
			return "sRGB", nil
		default:
			return "", fmt.Errorf("unsupported SVG color-interpolation-filters value %q", value)
		}
	}
	if len(inherited) > 0 {
		value := strings.TrimSpace(inherited[0])
		if value != "" && !strings.EqualFold(value, "inherit") && !strings.EqualFold(value, "unset") {
			switch strings.ToLower(value) {
			case "initial", "linearrgb", "auto":
				return "linearRGB", nil
			case "srgb":
				return "sRGB", nil
			default:
				return "", fmt.Errorf("unsupported SVG color-interpolation-filters value %q", value)
			}
		}
	}
	return "linearRGB", nil
}

func srgbToLinear(value float64) float64 {
	if value <= 0.04045 { return value / 12.92 }
	return math.Pow((value+0.055)/1.055, 2.4)
}

func linearToSRGB(value float64) float64 {
	if value <= 0.0031308 { return value * 12.92 }
	return 1.055*math.Pow(value, 1.0/2.4) - 0.055
}

// convertFilterSurfaceColorSpace converts premultiplied RGBA channels between
// encoded sRGB and linear-light RGB without changing alpha.
func convertFilterSurfaceColorSpace(dst, src *image.RGBA, toLinear bool) {
	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			si, di := src.PixOffset(x, y), dst.PixOffset(x, y)
			alpha := float64(src.Pix[si+3]) / 255
			if alpha == 0 {
				// When unpremultiplying a zero-alpha sample, its stored
				// premultiplied component is retained as the unassociated
				// component. This matters for feComposite arithmetic, which
				// can produce nonzero RGB with zero alpha and feed it to a
				// later primitive.
				for channel := 0; channel < 3; channel++ {
					value := float64(src.Pix[si+channel]) / 255
					var converted float64
					if toLinear { converted = srgbToLinear(value) } else { converted = linearToSRGB(value) }
					dst.Pix[di+channel] = filterByte(converted * 255)
				}
				dst.Pix[di+3] = 0
				continue
			}
			for channel := 0; channel < 3; channel++ {
				// Arithmetic feComposite may produce a component greater than
				// alpha. Preserve that component through the transfer function:
				// clamping the unassociated value to 1 or the result to alpha
				// would silently change the component-wise arithmetic result.
				straight := math.Max(0, float64(src.Pix[si+channel])/255/alpha)
				var converted float64
				if toLinear { converted = srgbToLinear(straight) } else { converted = linearToSRGB(straight) }
				dst.Pix[di+channel] = filterByte(converted * alpha * 255)
			}
			dst.Pix[di+3] = src.Pix[si+3]
		}
	}
}


// filterPrimitiveSecondaryInputBounds returns the required secondary input
// rectangle for primitives with a second input. The displacement map is
// sampled at each output pixel without spatial filtering, so its map input
// needs exactly the requested output rectangle.
func filterPrimitiveSecondaryInputBounds(primitive *svgNode, output image.Rectangle) (image.Rectangle, bool, error) {
	if primitive == nil {
		return image.Rectangle{}, false, fmt.Errorf("nil SVG filter primitive")
	}
	if output.Empty() {
		return image.Rectangle{}, true, nil
	}
	switch primitive.name {
	case "feDisplacementMap":
		return output, true, nil
	default:
		return image.Rectangle{}, false, nil
	}
}

// filterPrimitiveRequiredInputBounds computes a conservative device-space
// rectangle for the primary input needed by a requested output rectangle.
// For feDisplacementMap the secondary map input is the output rectangle
// itself; filterPrimitiveSecondaryInputBounds reports that dependency.
// Callers must retain the full filter region when ok is false. Returned
// rectangles are not clipped to source, primitive, or filter regions.
func filterPrimitiveRequiredInputBounds(primitive *svgNode, output image.Rectangle, transform matrix) (image.Rectangle, bool, error) {
	if primitive == nil {
		return image.Rectangle{}, false, fmt.Errorf("nil SVG filter primitive")
	}
	if output.Empty() {
		return image.Rectangle{}, true, nil
	}
	expand := func(x, y float64) (image.Rectangle, bool) {
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) || x < 0 || y < 0 {
			return image.Rectangle{}, false
		}
		minX, minY := math.Floor(float64(output.Min.X)-x), math.Floor(float64(output.Min.Y)-y)
		maxX, maxY := math.Ceil(float64(output.Max.X)+x), math.Ceil(float64(output.Max.Y)+y)
		if !finiteMatrixValue(minX) || !finiteMatrixValue(minY) || !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) ||
			minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true
	}
	switch primitive.name {
	case "feOffset":
		dx, err := parseFilterNumber(primitive.attrs["dx"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		dy, err := parseFilterNumber(primitive.attrs["dy"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		if math.Abs(dx) > 1e9 || math.Abs(dy) > 1e9 { return image.Rectangle{}, false, fmt.Errorf("SVG filter offset exceeds analysis limit") }
		deviceX, deviceY := transform.a*dx+transform.c*dy, transform.b*dx+transform.d*dy
		if !finiteMatrixValue(deviceX) || !finiteMatrixValue(deviceY) { return image.Rectangle{}, false, fmt.Errorf("non-finite SVG filter offset") }
		minX, minY := math.Floor(float64(output.Min.X)-deviceX), math.Floor(float64(output.Min.Y)-deviceY)
		maxX, maxY := math.Ceil(float64(output.Max.X)-deviceX), math.Ceil(float64(output.Max.Y)-deviceY)
		if minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false, nil
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true, nil
	case "feGaussianBlur":
		sx, sy, err := parseFilterDeviation(primitive.attrs["stdDeviation"])
		if err != nil { return image.Rectangle{}, false, err }
		if sx > 64 || sy > 64 { return image.Rectangle{}, false, fmt.Errorf("SVG filter blur deviation exceeds limit") }
		// gaussianKernel uses ceil(3*sigma) taps on each side.
		rx, ry := math.Ceil(3*sx), math.Ceil(3*sy)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feMorphology":
		rx, ry, err := parseFilterDeviation(primitive.attrs["radius"])
		if err != nil { return image.Rectangle{}, false, err }
		if rx > 32 || ry > 32 { return image.Rectangle{}, false, fmt.Errorf("SVG filter morphology radius exceeds limit") }
		// The implementation rounds fractional radii upward before applying
		// its rectangular neighborhood, so ceil is the safe support radius.
		rx, ry = math.Ceil(rx), math.Ceil(ry)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feConvolveMatrix":
		_, columns, rows, _, _, targetX, targetY, edgeMode, _, err := parseConvolveMatrix(primitive)
		if err != nil { return image.Rectangle{}, false, err }
		if edgeMode != "none" {
			// wrap and duplicate can read from the opposite/far edge of the
			// entire input surface, so they have no local finite dependency.
			return image.Rectangle{}, false, nil
		}
		unitX, unitY, _, err := parseConvolveKernelUnitLength(primitive)
		if err != nil { return image.Rectangle{}, false, err }
		stepXX, stepXY := transform.a*unitX, transform.b*unitX
		stepYX, stepYY := transform.c*unitY, transform.d*unitY
		minX, maxX, minY, maxY := 0.0, 0.0, 0.0, 0.0
		for _, kx := range []int{0, columns-1} {
			for _, ky := range []int{0, rows-1} {
				dx := float64(kx-targetX)*stepXX + float64(ky-targetY)*stepYX
				dy := float64(kx-targetX)*stepXY + float64(ky-targetY)*stepYY
				if !finiteMatrixValue(dx) || !finiteMatrixValue(dy) { return image.Rectangle{}, false, nil }
				minX, maxX = math.Min(minX, dx), math.Max(maxX, dx)
				minY, maxY = math.Min(minY, dy), math.Max(maxY, dy)
			}
		}
		// Kernel samples use bilinear interpolation when kernelUnitLength
		// produces fractional positions. One extra source pixel on each
		// side safely covers that interpolation footprint.
		return expand(math.Max(math.Abs(minX), math.Abs(maxX))+1,
			math.Max(math.Abs(minY), math.Abs(maxY))+1)
	case "feDisplacementMap":
		// Geometry depends on scale only. Channel selectors are validated by
		// filter execution; parseDisplacementMap's viewport-relative safety
		// limit must not be evaluated against this possibly tiny output rect.
		scale, err := parseFilterNumber(primitive.attrs["scale"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		// Channel values are in [0,255], so displacement is bounded by
		// +/- scale/2. Bilinear source sampling needs a one-pixel fringe.
		radius := math.Ceil(math.Abs(scale)/2) + 1
		return expand(radius, radius)
	case "feDropShadow":
		dx, err := parseFilterNumber(primitive.attrs["dx"], 2)
		if err != nil { return image.Rectangle{}, false, err }
		dy, err := parseFilterNumber(primitive.attrs["dy"], 2)
		if err != nil { return image.Rectangle{}, false, err }
		sx, sy, err := parseFilterDeviation(primitive.attrs["stdDeviation"])
		if err != nil { return image.Rectangle{}, false, err }
		if sx > 64 || sy > 64 { return image.Rectangle{}, false, fmt.Errorf("SVG drop shadow blur deviation exceeds limit") }
		if math.Abs(dx) > 1e9 || math.Abs(dy) > 1e9 { return image.Rectangle{}, false, fmt.Errorf("SVG drop shadow offset exceeds analysis limit") }
		deviceX, deviceY := transform.a*dx+transform.c*dy, transform.b*dx+transform.d*dy
		if !finiteMatrixValue(deviceX) || !finiteMatrixValue(deviceY) { return image.Rectangle{}, false, nil }
		rx, ry := math.Ceil(3*sx), math.Ceil(3*sy)
		blurX := math.Abs(transform.a)*rx + math.Abs(transform.c)*ry
		blurY := math.Abs(transform.b)*rx + math.Abs(transform.d)*ry
		minX := math.Floor(float64(output.Min.X)-deviceX-blurX)
		minY := math.Floor(float64(output.Min.Y)-deviceY-blurY)
		maxX := math.Ceil(float64(output.Max.X)-deviceX+blurX)
		maxY := math.Ceil(float64(output.Max.Y)-deviceY+blurY)
		limit := float64(int(^uint(0)>>1))
		if !finiteMatrixValue(minX) || !finiteMatrixValue(minY) || !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) ||
			minX < -limit || minY < -limit || maxX > limit || maxY > limit {
			return image.Rectangle{}, false, nil
		}
		shadowInput := image.Rect(int(minX), int(minY), int(maxX), int(maxY))
		// feDropShadow composites the original input over its generated
		// shadow, so both the direct input and the blurred/offset dependency
		// are required.
		return output.Union(shadowInput), true, nil
	default:
		// Multi-input, image-generating, and sampling primitives need
		// dependency-graph-aware analysis; do not guess a finite bound.
		return image.Rectangle{}, false, nil
	}
}

// rectangle for the primary input needed by a requested output rectangle.
// For feDisplacementMap the secondary map input is the output rectangle
// itself; filterPrimitiveSecondaryInputBounds reports that dependency.
// Callers must retain the full filter region when ok is false. Returned
// rectangles are not clipped to source, primitive, or filter regions.
func filterPrimitiveRequiredInputBounds(primitive *svgNode, output image.Rectangle, transform matrix) (image.Rectangle, bool, error) {
	if primitive == nil {
		return image.Rectangle{}, false, fmt.Errorf("nil SVG filter primitive")
	}
	if output.Empty() {
		return image.Rectangle{}, true, nil
	}
	expand := func(x, y float64) (image.Rectangle, bool) {
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) || x < 0 || y < 0 {
			return image.Rectangle{}, false
		}
		minX, minY := math.Floor(float64(output.Min.X)-x), math.Floor(float64(output.Min.Y)-y)
		maxX, maxY := math.Ceil(float64(output.Max.X)+x), math.Ceil(float64(output.Max.Y)+y)
		if !finiteMatrixValue(minX) || !finiteMatrixValue(minY) || !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) ||
			minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true
	}
	switch primitive.name {
	case "feOffset":
		dx, err := parseFilterNumber(primitive.attrs["dx"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		dy, err := parseFilterNumber(primitive.attrs["dy"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		if math.Abs(dx) > 1e9 || math.Abs(dy) > 1e9 { return image.Rectangle{}, false, fmt.Errorf("SVG filter offset exceeds analysis limit") }
		deviceX, deviceY := transform.a*dx+transform.c*dy, transform.b*dx+transform.d*dy
		if !finiteMatrixValue(deviceX) || !finiteMatrixValue(deviceY) { return image.Rectangle{}, false, fmt.Errorf("non-finite SVG filter offset") }
		minX, minY := math.Floor(float64(output.Min.X)-deviceX), math.Floor(float64(output.Min.Y)-deviceY)
		maxX, maxY := math.Ceil(float64(output.Max.X)-deviceX), math.Ceil(float64(output.Max.Y)-deviceY)
		if minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false, nil
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true, nil
	case "feGaussianBlur":
		sx, sy, err := parseFilterDeviation(primitive.attrs["stdDeviation"])
		if err != nil { return image.Rectangle{}, false, err }
		if sx > 64 || sy > 64 { return image.Rectangle{}, false, fmt.Errorf("SVG filter blur deviation exceeds limit") }
		// gaussianKernel uses ceil(3*sigma) taps on each side.
		rx, ry := math.Ceil(3*sx), math.Ceil(3*sy)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feMorphology":
		rx, ry, err := parseFilterDeviation(primitive.attrs["radius"])
		if err != nil { return image.Rectangle{}, false, err }
		if rx > 32 || ry > 32 { return image.Rectangle{}, false, fmt.Errorf("SVG filter morphology radius exceeds limit") }
		// The implementation rounds fractional radii upward before applying
		// its rectangular neighborhood, so ceil is the safe support radius.
		rx, ry = math.Ceil(rx), math.Ceil(ry)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feConvolveMatrix":
		_, columns, rows, _, _, targetX, targetY, edgeMode, _, err := parseConvolveMatrix(primitive)
		if err != nil { return image.Rectangle{}, false, err }
		if edgeMode != "none" {
			// wrap and duplicate can read from the opposite/far edge of the
			// entire input surface, so they have no local finite dependency.
			return image.Rectangle{}, false, nil
		}
		unitX, unitY, _, err := parseConvolveKernelUnitLength(primitive)
		if err != nil { return image.Rectangle{}, false, err }
		stepXX, stepXY := transform.a*unitX, transform.b*unitX
		stepYX, stepYY := transform.c*unitY, transform.d*unitY
		minX, maxX, minY, maxY := 0.0, 0.0, 0.0, 0.0
		for _, kx := range []int{0, columns-1} {
			for _, ky := range []int{0, rows-1} {
				dx := float64(kx-targetX)*stepXX + float64(ky-targetY)*stepYX
				dy := float64(kx-targetX)*stepXY + float64(ky-targetY)*stepYY
				if !finiteMatrixValue(dx) || !finiteMatrixValue(dy) { return image.Rectangle{}, false, nil }
				minX, maxX = math.Min(minX, dx), math.Max(maxX, dx)
				minY, maxY = math.Min(minY, dy), math.Max(maxY, dy)
			}
		}
		// Kernel samples use bilinear interpolation when kernelUnitLength
		// produces fractional positions. One extra source pixel on each
		// side safely covers that interpolation footprint.
		return expand(math.Max(math.Abs(minX), math.Abs(maxX))+1,
			math.Max(math.Abs(minY), math.Abs(maxY))+1)
	case "feDisplacementMap":
		scale, _, _, err := parseDisplacementMap(primitive, output)
		if err != nil { return image.Rectangle{}, false, err }
		// Channel values are in [0,255], so displacement is bounded by
		// +/- scale/2. Bilinear source sampling needs a one-pixel fringe.
		radius := math.Ceil(math.Abs(scale)/2) + 1
		return expand(radius, radius)
	default:
		// Multi-input, image-generating, and sampling primitives need
		// dependency-graph-aware analysis; do not guess a finite bound.
		return image.Rectangle{}, false, nil
	}
}

	if primitive == nil {
		return nil
	}
	switch primitive.name {
	case "feFlood", "feImage", "feTurbulence":
		return nil
	case "feMerge":
		inputs := make([]string, 0, len(primitive.children))
		for _, child := range primitive.children {
			if child.name == "feMergeNode" {
				inputs = append(inputs, child.attrs["in"])
			}
		}
		return inputs
	case "feBlend", "feComposite", "feDisplacementMap":
		return []string{primitive.attrs["in"], primitive.attrs["in2"]}
	default:
		return []string{primitive.attrs["in"]}
	}
}

func filterPrimitiveUsesPrimaryInput(primitive *svgNode) bool {
	if primitive == nil {
		return false
	}
	switch primitive.name {
	case "feFlood", "feImage", "feMerge", "feTurbulence":
		return false
	default:
		return true
	}
}

func filterNeedsSourceGraphic(filter *svgNode) bool {
	first := true
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" {
			continue
		}
		inputs := filterPrimitiveInputValues(primitive)
		if first {
			first = false
			if (primitive.name == "feBlend" || primitive.name == "feComposite" || primitive.name == "feDisplacementMap") && len(inputs) > 1 {
				// An omitted or unresolved first-primitive input falls back to
				// SourceGraphic. A later result name is a forward reference and
				// has the same fallback semantics.
				input := strings.TrimSpace(inputs[1])
				if input == "" || (input != "SourceGraphic" && input != "SourceAlpha" && input != "BackgroundImage" && input != "BackgroundAlpha" && input != "FillPaint" && input != "StrokePaint") {
					return true
				}
			}
			if primitive.name == "feMerge" {
				// Each feMergeNode has its own default input. Any omitted or
				// unresolved node input on the first primitive uses SourceGraphic.
				for _, raw := range inputs {
					input := strings.TrimSpace(raw)
					if input == "" || input == "SourceGraphic" || input == "SourceAlpha" ||
						(input != "BackgroundImage" && input != "BackgroundAlpha" && input != "FillPaint" && input != "StrokePaint") {
						return true
					}
				}
			} else if len(inputs) > 0 {
				input := strings.TrimSpace(inputs[0])
				if input == "" || input == "SourceGraphic" || input == "SourceAlpha" ||
					(input != "BackgroundImage" && input != "BackgroundAlpha" && input != "FillPaint" && input != "StrokePaint") {
					return true
				}
			}
		}
		for _, raw := range inputs {
			input := strings.TrimSpace(raw)
			if input == "SourceGraphic" || input == "SourceAlpha" {
				return true
			}
		}
	}
	return first
}

func allocateFilterPrimitiveAuxiliarySurface(budget *temporarySurfaceBudget, bounds image.Rectangle, releases *[]func()) (*image.RGBA, func(), error) {
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		return nil, nil, err
	}
	*releases = append(*releases, release)
	return surface, release, nil
}

func releaseFilterPrimitiveAuxiliarySurfaces(releases []func()) {
	for i := len(releases) - 1; i >= 0; i-- {
		releases[i]()
	}
}

func applySVGFilter(dst *image.RGBA, n *svgNode, parent svgStyle, m matrix, gradients map[string]*svgGradient, patterns map[string]*svgPattern, ids map[string]*svgNode, useStack, clipStack map[string]bool, budget *temporarySurfaceBudget, ref string) error {
	filter:=ids[ref]
	if filter==nil||filter.name!="filter" {return fmt.Errorf("%w: filter reference",ErrUnsupportedElement)}
	inheritedInterpolation := inheritedSVGStyleForNode(filter.parent).colorInterpolationFilters
	if budget.filterStack==nil {budget.filterStack=make(map[string]bool)}
	if budget.filterStack[ref] {return fmt.Errorf("cyclic SVG filter reference %q",ref)}
	if activeSVGReferenceDepth(useStack, clipStack, budget)>=maxSVGReferenceDepth {return ErrDocumentTooComplex}
	budget.filterStack[ref]=true
	defer delete(budget.filterStack,ref)
	filterMatrix := m
	viewportWidth, viewportHeight := budget.viewportWidth, budget.viewportHeight
	nestedViewportClip := false
	clipTransform := identity()
	clipX, clipY, clipWidth, clipHeight := 0.0, 0.0, 0.0, 0.0
	if n.name == "svg" {
		parentWidth, parentHeight := viewportWidth, viewportHeight
		if parentWidth <= 0 || parentHeight <= 0 {
			parentWidth, parentHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		physicalWidth, physicalHeight := nestedSVGViewportSizeInParent(n, parentWidth, parentHeight)
		viewportWidth, viewportHeight = physicalWidth, physicalHeight
		clipWidth, clipHeight = physicalWidth, physicalHeight
		clipX, clipY = nestedSVGViewportOrigin(n, parentWidth, parentHeight)
		_, hasWidth := n.attrs["width"]
		_, hasHeight := n.attrs["height"]
		_, _, _, _, hasViewBox, viewBoxErr := parseViewBox(n.attrs["viewBox"])
		if viewBoxErr != nil { return viewBoxErr }
		overflow := strings.TrimSpace(nodeProperty(n, "overflow"))
		nestedViewportClip = (hasWidth && hasHeight || hasViewBox) && physicalWidth > 0 && physicalHeight > 0 && !strings.EqualFold(overflow, "visible")
		_, _, viewBoxWidth, viewBoxHeight, hasViewBox, viewBoxErr := parseViewBox(n.attrs["viewBox"])
		if viewBoxErr != nil { return viewBoxErr }
		if hasViewBox {
			viewportWidth, viewportHeight = viewBoxWidth, viewBoxHeight
		}
		if raw := strings.TrimSpace(n.attrs["transform"]); raw != "" {
			local, transformErr := parseTransformList(raw)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			filterMatrix, transformErr = multiplyFiniteMatrices(filterMatrix, local)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		}
		clipTransform = m
		if raw := strings.TrimSpace(n.attrs["transform"]); raw != "" {
			local, transformErr := parseTransformList(raw)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
			clipTransform, transformErr = multiplyFiniteMatrices(clipTransform, local)
			if transformErr != nil { return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr) }
		}
		var visible bool
		var transformErr error
		filterMatrix, visible, transformErr = nestedSVGViewportMatrix(n, filterMatrix, physicalWidth, physicalHeight, parentWidth, parentHeight)
		if transformErr != nil { return transformErr }
		if !visible { return nil }
	}
	// Reject unsupported primitive elements even when the computed filter
	// region is empty; clipping must not make invalid filter content succeed.
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" {
			continue
		}
		// Filter Effects permits descriptive children on every filter primitive.
		// Only the structured containers may additionally contain their
		// primitive-specific children; metadata payloads are intentionally opaque.
		structured := primitive.name == "feMerge" || primitive.name == "feComponentTransfer" ||
			primitive.name == "feDiffuseLighting" || primitive.name == "feSpecularLighting"
		for _, child := range primitive.children {
			if isSVGFilterInertChildElement(child.name) {
				continue
			}
			// Simple filter primitives permit animate and set children. The
			// structured containers have narrower, primitive-specific models
			// validated below (for example, feMerge permits script but not set).
			if !structured && (child.name == "animate" || child.name == "set" ||
				(primitive.name == "feImage" && child.name == "animateTransform")) {
				// feImage's content model additionally permits animateTransform.
				// This static renderer accepts the node but deliberately does not
				// evaluate its timeline.
				continue
			}
			if !structured {
				return fmt.Errorf("%w: filter primitive %s child %s", ErrUnsupportedElement, primitive.name, child.name)
			}
		}
		switch primitive.name {
		case "title", "desc", "metadata", "feGaussianBlur", "feColorMatrix", "feComponentTransfer",
			"feImage", "feTile", "feDisplacementMap", "feDropShadow", "feTurbulence",
			"feConvolveMatrix", "feMorphology", "feOffset", "feFlood", "feBlend",
			"feComposite", "feMerge", "feDiffuseLighting", "feSpecularLighting":
		default:
			return fmt.Errorf("%w: filter primitive %s", ErrUnsupportedElement, primitive.name)
		}
		// Validate nested primitive structure before an empty region can skip
		// execution-time checks.
		switch primitive.name {
		case "feDiffuseLighting", "feSpecularLighting":
			if _, err := parseSVGFilterLighting(primitive); err != nil { return err }
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feGaussianBlur", "feDropShadow":
			if _, _, err := parseFilterDeviation(primitive.attrs["stdDeviation"]); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feColorMatrix":
			mode := strings.TrimSpace(primitive.attrs["type"])
			if mode == "" { mode = "matrix" }
			if _, err := parseColorMatrixValues(mode, primitive.attrs["values"]); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feDisplacementMap":
			if _, _, _, err := parseDisplacementMap(primitive, dst.Bounds()); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feConvolveMatrix":
			if _, _, _, _, _, _, _, _, _, err := parseConvolveMatrix(primitive); err != nil {
				return err
			}
			if _, _, _, err := parseConvolveKernelUnitLength(primitive); err != nil { return err }
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feTurbulence":
			if _, err := parseTurbulence(primitive, dst.Bounds()); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feComponentTransfer":
			if _, err := parseComponentTransfer(primitive); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feFlood":
			floodColor := nodeProperty(primitive, "flood-color")
			if strings.TrimSpace(floodColor) == "" { floodColor = "black" }
			if computedSVGFilterFloodColor(primitive) == nil { return fmt.Errorf("invalid SVG feFlood flood-color") }
			if _, err := parseFilterAlphaValue(nodeProperty(primitive, "flood-opacity"), 1); err != nil { return err }
		case "feBlend":
			mode := strings.TrimSpace(primitive.attrs["mode"])
			if mode == "" { mode = "normal" }
			if mode != "normal" && mode != "multiply" && mode != "screen" && mode != "darken" && mode != "lighten" &&
				mode != "color-dodge" && mode != "color-burn" && mode != "hard-light" && mode != "soft-light" &&
				mode != "difference" && mode != "exclusion" && mode != "overlay" &&
				mode != "hue" && mode != "saturation" && mode != "color" && mode != "luminosity" {
				return fmt.Errorf("unsupported SVG feBlend mode %q", mode)
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feComposite":
			operator := strings.TrimSpace(primitive.attrs["operator"])
			if operator == "" { operator = "over" }
			if operator != "over" && operator != "in" && operator != "out" && operator != "atop" && operator != "xor" && operator != "lighter" && operator != "arithmetic" {
				return fmt.Errorf("unsupported SVG feComposite operator %q", operator)
			}
			if operator == "arithmetic" {
				for _, key := range []string{"k1", "k2", "k3", "k4"} {
					value, err := parseCompositeCoefficient(primitive.attrs[key])
					if err != nil { return err }
				}
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feMorphology":
			rx, ry, err := parseFilterDeviation(primitive.attrs["radius"])
			if err != nil { return err }
			if rx > 32 || ry > 32 { return fmt.Errorf("SVG filter morphology radius exceeds limit") }
			operator := strings.TrimSpace(primitive.attrs["operator"])
			if operator == "" { operator = "erode" }
			if operator != "erode" && operator != "dilate" { return fmt.Errorf("unsupported SVG feMorphology operator %q", operator) }
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feDropShadow":
			dx, err := parseFilterNumber(primitive.attrs["dx"], 2)
			if err != nil { return err }
			dy, err := parseFilterNumber(primitive.attrs["dy"], 2)
			if err != nil { return err }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG feDropShadow offset exceeds viewport limit")
			}
			sx, sy, err := parseFilterDeviation(primitive.attrs["stdDeviation"])
			if err != nil { return err }
			if sx > 64 || sy > 64 { return fmt.Errorf("SVG feDropShadow blur deviation exceeds limit") }
			floodColor := nodeProperty(primitive, "flood-color")
			if strings.TrimSpace(floodColor) == "" { floodColor = "black" }
			if computedSVGFilterFloodColor(primitive) == nil { return fmt.Errorf("invalid SVG feDropShadow flood-color") }
			floodOpacity, err := parseFilterAlphaValue(nodeProperty(primitive, "flood-opacity"), 1)
			if err != nil { return err }
			if floodOpacity < 0 || floodOpacity > 1 { return fmt.Errorf("SVG feDropShadow flood-opacity must be between 0 and 1") }
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil { return err }
		case "feOffset":
			dx, err := parseFilterNumber(primitive.attrs["dx"], 0)
			if err != nil { return err }
			dy, err := parseFilterNumber(primitive.attrs["dy"], 0)
			if err != nil { return err }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG filter offset exceeds viewport limit")
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feImage":
			// Validate placement metadata before decoding image data or allowing an
			// empty filter region to skip primitive execution.
			if err := validatePreserveAspectRatio(primitive); err != nil {
				return err
			}
			href := filterImageHref(primitive.attrs)
			switch {
			case isSVGDataURI(href):
				if err := validateFilterImageDataURI(href); err != nil {
					return err
				}			case strings.HasPrefix(href, "#") && len(href) > 1:
				id, validFragment := svgSameDocumentFragmentID(href)
				if !validFragment {
					return fmt.Errorf("invalid SVG feImage fragment reference %q", href)
				}
				if ids[id] == nil {
					return fmt.Errorf("unresolved SVG feImage reference %q", href)
				}
			default:				return fmt.Errorf("SVG feImage requires an internal fragment or supported image data URI")
			}
		case "feMerge":
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
			mergeNodes := 0
			for _, child := range primitive.children {
				if isSVGFilterInertChildElement(child.name) {
					continue
				}
				if child.name != "feMergeNode" {
					return fmt.Errorf("%w: feMerge child %s", ErrUnsupportedElement, child.name)
				}
				for _, nested := range child.children {
					if !isSVGFilterAnimationChildElement(nested.name) {
						return fmt.Errorf("%w: feMergeNode child %s", ErrUnsupportedElement, nested.name)
					}
				}
				mergeNodes++
				if mergeNodes > 32 {
					return ErrDocumentTooComplex
				}
			}
			if mergeNodes == 0 {
				return fmt.Errorf("SVG feMerge requires at least one feMergeNode")
			}
		}
        // Any non-keyword input string is a result reference. Forward and
        // unresolved references are not fatal: Filter Effects treats them
        // as if no result were specified, so execution falls back to the
        // primitive's default input.
	}
	if err := validateFilterImageReferenceCycles(filter, ids); err != nil { return err }
	region,err:=svgFilterRegion(dst.Bounds(),n,filter,filterMatrix,ids,viewportWidth,viewportHeight);if err!=nil{return err}
	if region.Empty() {
		// Preserve strict validation for invisible filters: compressed image
		// payloads must still decode successfully even when no pixels are drawn.
		for _, primitive := range filter.children {
			if primitive.name != "feImage" {
				continue
			}
			href := filterImageHref(primitive.attrs)
			if isSVGDataURI(href) {
				_, release, decodeErr := decodeFilterImageDataURI(href, budget)
				if decodeErr != nil {
					return decodeErr
				}
				release()
			}
		}
		return nil
	}
	// Filters that begin with an input-independent primitive can avoid
	// rendering SourceGraphic unless a later primitive explicitly references it.
	needsSource := filterNeedsSourceGraphic(filter)
	var source *image.RGBA
	if needsSource {
		var releaseSource func()
		source, releaseSource, err = budget.allocate(dst.Bounds())
		if err != nil { return err }
		defer releaseSource()
	}
	// Element/group opacity is composited after the filter, not baked into
	// SourceGraphic. This matters for primitives such as feFlood that do not
	// consume SourceGraphic at all.
	opacity:=styleFor(n,parent).opacity
	opacity=math.Max(0,math.Min(1,opacity))
	clone:=*n;clone.attrs=make(map[string]string,len(n.attrs))
	for k,v:=range n.attrs {if k!="filter" && k!="opacity"{clone.attrs[k]=v}}
	if raw,ok:=clone.attrs["style"];ok {decls:=cssDeclarations(raw);delete(decls,"filter");delete(decls,"opacity");var kept []string;for k,v:=range decls{kept=append(kept,k+":"+v)};clone.attrs["style"]=strings.Join(kept,";")}
	if needsSource {
		if err := renderNode(source, &clone, parent, m, gradients, patterns, ids, useStack, clipStack, budget); err != nil {
			return err
		}
		clipFilterSurface(source, region)
	}

	surfaces:=0
	releases:=make([]func(),0,32)
	defer func(){for i:=len(releases)-1;i>=0;i--{releases[i]()}}()
	results:=map[string]*image.RGBA{}
	resultRegions:=map[string]image.Rectangle{}
	current:=source
	currentRegion:=region
	var sourceAlpha *image.RGBA
	paintInputs := make(map[string]*image.RGBA, 2)
	var emptyBackground *image.RGBA
	transparentBackground := func() (*image.RGBA, error) {
		if emptyBackground != nil {
			return emptyBackground, nil
		}
		var release func()
		var allocErr error
		emptyBackground, release, allocErr = budget.allocate(dst.Bounds())
		if allocErr != nil {
			return nil, allocErr
		}
		releases = append(releases, release)
		return emptyBackground, nil
	}
	materializePaint := func(name string) (*image.RGBA, error) {
		if img := paintInputs[name]; img != nil { return img, nil }
		paintSurface, releasePaint, allocErr := budget.allocate(dst.Bounds())
		if allocErr != nil { return nil, allocErr }
		paintNode := *n
		paintNode.attrs = make(map[string]string, len(n.attrs))
		for key, value := range n.attrs {
			if key != "filter" && key != "opacity" { paintNode.attrs[key] = value }
		}
		property := "stroke"
		if name == "StrokePaint" { property = "fill" }
		paintNode.attrs[property] = "none"
		declarations := cssDeclarations(paintNode.attrs["style"])
		delete(declarations, "filter")
		delete(declarations, "opacity")
		declarations[property] = "none"
		kept := make([]string, 0, len(declarations))
		for key, value := range declarations { kept = append(kept, key+":"+value) }
		paintNode.attrs["style"] = strings.Join(kept, ";")
		if renderErr := renderNode(paintSurface, &paintNode, parent, m, gradients, patterns, ids, useStack, clipStack, budget); renderErr != nil {
			releasePaint()
			return nil, renderErr
		}
		clipFilterSurface(paintSurface, region)
		paintInputs[name] = paintSurface
		releases = append(releases, releasePaint)
		return paintSurface, nil
	}
	// BackgroundImage and BackgroundAlpha must resolve against one scope
	// snapshot for the lifetime of this filter invocation. In particular, a
	// nested feImage render may temporarily push another background context;
	// it must not cause later primitives in the caller's filter to switch
	// backdrop frames.
	var backgroundFrameResolved bool
	var backgroundSurface *image.RGBA
	var backgroundAlphaInput *image.RGBA
	lookup:=func(name string)(*image.RGBA,error){
		name=strings.TrimSpace(name)
		if name==""||name=="SourceGraphic"{return source,nil}
		if name=="SourceAlpha" {
			if sourceAlpha!=nil{return sourceAlpha,nil}
			var release func()
			var allocErr error
			sourceAlpha,release,allocErr=budget.allocate(dst.Bounds());if allocErr!=nil{return nil,allocErr}
			for y:=dst.Bounds().Min.Y;y<dst.Bounds().Max.Y;y++{for x:=dst.Bounds().Min.X;x<dst.Bounds().Max.X;x++{si,di:=source.PixOffset(x,y),sourceAlpha.PixOffset(x,y);sourceAlpha.Pix[di+3]=source.Pix[si+3]}}
			releases=append(releases,release)
			return sourceAlpha,nil
		}
		if name == "FillPaint" || name == "StrokePaint" { return materializePaint(name) }
		if name == "BackgroundImage" || name == "BackgroundAlpha" {
			if !backgroundFrameResolved {
				if frame := activeBackgroundFrame(budget); frame != nil {
					// Pin the surface itself, not just its context: nested
					// rendering may temporarily replace fields on a context.
					backgroundSurface = frame.surface
				}
				backgroundFrameResolved = true
			}
			if backgroundSurface == nil {
				return transparentBackground()
			}
			if name == "BackgroundImage" {
				return backgroundSurface, nil
			}
			if backgroundAlphaInput != nil {
				return backgroundAlphaInput, nil
			}
			backgroundAlpha, releaseAlpha, allocErr := makeBackgroundAlphaSurface(budget, dst.Bounds(), backgroundSurface)
			if allocErr != nil { return nil, allocErr }
			backgroundAlphaInput = backgroundAlpha
			releases = append(releases, releaseAlpha)
			return backgroundAlphaInput, nil
		}
		if img:=results[name];img!=nil{return img,nil}
		// A missing result (including a forward reference) is treated as
		// though no input were specified. At this point current is the
		// preceding primitive result, or SourceGraphic for the first one.
		return current,nil
	}
	for _,p:=range filter.children {
		if p.name=="title"||p.name=="desc"||p.name=="metadata"{continue}
		// display:none removes a renderable filter primitive from the rendering tree;
		// it contributes no result and leaves the preceding filter input unchanged.
		if strings.EqualFold(nodeProperty(p,"display"),"none") { continue }
		primitiveErr := func() error {
			var pendingRelease func()
			defer func() { if pendingRelease != nil { pendingRelease() } }()
			var auxiliaryReleases []func()
			defer func() { releaseFilterPrimitiveAuxiliarySurfaces(auxiliaryReleases) }()
			allocateAuxiliarySurface := func() (*image.RGBA, func(), error) {
				return allocateFilterPrimitiveAuxiliarySurface(budget, dst.Bounds(), &auxiliaryReleases)
			}
			allocatePrimitiveSurface := func() (*image.RGBA, func(), error) {
				surface, releaseSurface, allocErr := budget.allocate(dst.Bounds())
				if allocErr == nil { pendingRelease = releaseSurface }
				return surface, releaseSurface, allocErr
			}
			if surfaces>=32{return ErrDocumentTooComplex}
			var in1 *image.RGBA
		if filterPrimitiveUsesPrimaryInput(p) {
			if strings.TrimSpace(p.attrs["in"]) == "" {
				in1 = current
			} else {
				in1, err = lookup(p.attrs["in"])
				if err != nil {
					return err
				}
			}
		}
		defaultPrimitiveRegion := filterPrimitiveInputRegion(p, currentRegion, region, resultRegions)
		primitiveRegion, regionErr := svgFilterPrimitiveRegion(dst.Bounds(), region, defaultPrimitiveRegion, n, filter, p, m, ids, viewportWidth, viewportHeight)
		if regionErr != nil { return regionErr }
		var out *image.RGBA
		var release func()
		switch p.name {
		case "feGaussianBlur":
			sx, sy, e := parseFilterDeviation(p.attrs["stdDeviation"])
			if e != nil { return e }
			if sx > 64 || sy > 64 { return fmt.Errorf("SVG filter blur deviation exceeds limit") }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			blurInput := in1
			var releaseLinearInput func()
			if colorSpace == "linearRGB" && (sx != 0 || sy != 0) {
				blurInput, releaseLinearInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(blurInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseLinearInput != nil { releaseLinearInput() }
				return err
			}
			if sx == 0 && sy == 0 {
				copyFilterSurface(out, in1)
			} else if sx == 0 || sy == 0 {
				gaussianBlurRGBAOneAxis(out, blurInput, sx, sy)
			} else {
				tmp, releaseTmp, e := allocateAuxiliarySurface()
				if e != nil {
					release()
					if releaseLinearInput != nil { releaseLinearInput() }
					return e
				}
				gaussianBlurRGBA(out, tmp, blurInput, sx, sy)
				releaseTmp()
			}
			if releaseLinearInput != nil {
				releaseLinearInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}

		case "feColorMatrix":
			mode := strings.TrimSpace(p.attrs["type"])
			if mode == "" { mode = "matrix" }
			values, e := parseColorMatrixValues(mode, p.attrs["values"])
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			matrixInput := in1
			var releaseInput func()
			if colorSpace == "linearRGB" {
				matrixInput, releaseInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(matrixInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil { if releaseInput != nil { releaseInput() }; return err }
			applyColorMatrix(out, matrixInput, mode, values)
			if releaseInput != nil {
				releaseInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feComponentTransfer":
			functions, e := parseComponentTransfer(p)
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			transferInput := in1
			var releaseInput func()
			if colorSpace == "linearRGB" {
				transferInput, releaseInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(transferInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil { if releaseInput != nil { releaseInput() }; return err }
			applyComponentTransfer(out, transferInput, functions)
			if releaseInput != nil {				releaseInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feImage":
			// opacity is a non-inherited compositing property on the feImage
			// primitive. Keep it off the referenced subtree and apply it once
			// to the completed primitive surface below.
			primitiveOpacity := 1.0
			if raw, ok := styleProperty(p, "opacity"); ok {
				primitiveOpacity = parseOpacity(raw, 1)
			}
			href := filterImageHref(p.attrs)
			if strings.HasPrefix(href, "data:") {
				decoded, releaseDecoded, decodeErr := decodeFilterImageDataURIForRegion(href, budget, primitiveRegion.Dx(), primitiveRegion.Dy())
				if decodeErr != nil { return decodeErr }
				out, release, err = allocatePrimitiveSurface()
				if err != nil { releaseDecoded(); return err }
				if err = drawFilterRaster(out, decoded, primitiveRegion, p.attrs["preserveAspectRatio"]); err != nil {
					release()
					releaseDecoded()
					return err
				}
				releaseDecoded()
			} else {
				id, validFragment := svgSameDocumentFragmentID(href)
				if !validFragment { return fmt.Errorf("SVG feImage requires a valid internal fragment or supported image data URI") }
				target := ids[id]
				if target == nil { return fmt.Errorf("unresolved SVG feImage reference %q", href) }
				if useStack == nil { useStack = make(map[string]bool) }
				stackKey := "feImage:" + id
				if useStack[stackKey] { return fmt.Errorf("cyclic SVG feImage reference %q", href) }
				if activeSVGReferenceDepth(useStack, clipStack, budget) >= maxSVGReferenceDepth { return ErrDocumentTooComplex }				out, release, err = allocatePrimitiveSurface(); if err != nil { return err }
				instance := target
				if target.name == "symbol" {
					// A symbol is a reusable template. feImage's use-like
					// reference establishes a viewport sized by the primitive.
					clone := *target
					clone.name = "svg"
					clone.attrs = make(map[string]string, len(target.attrs)+4)
					for key, value := range target.attrs { clone.attrs[key] = value }
					for _, key := range []string{"x", "y", "width", "height"} {
						if value, ok := p.attrs[key]; ok { clone.attrs[key] = value }
					}
					instance = &clone
				}
				renderErr := renderFeImageFragment(out, primitiveRegion, useStack, stackKey, release, func() error {
						// A same-document feImage reference is rendered with use-element semantics:
					// referenced content inherits presentation properties from the feImage host,
					// not from the referenced element's original DOM parent. opacity is not
					// inherited; it is composited once on the resulting feImage surface.
					fragmentStyle := styleFor(p, parent)
					fragmentStyle.opacity = 1
					return renderNode(out, instance, fragmentStyle, m, gradients, patterns, ids, useStack, clipStack, budget)
				})
				if renderErr != nil { return renderErr }
			}
			if primitiveOpacity < 1 {
				if primitiveOpacity < 0 { primitiveOpacity = 0 }
				for i := 0; i < len(out.Pix); i += 4 {
					out.Pix[i] = uint8(math.Round(float64(out.Pix[i]) * primitiveOpacity))
					out.Pix[i+1] = uint8(math.Round(float64(out.Pix[i+1]) * primitiveOpacity))
					out.Pix[i+2] = uint8(math.Round(float64(out.Pix[i+2]) * primitiveOpacity))
					out.Pix[i+3] = uint8(math.Round(float64(out.Pix[i+3]) * primitiveOpacity))
				}
			}
		case "feTile":
			out, release, err = allocatePrimitiveSurface(); if err != nil { return err }
			tileInputRegion := filterTileInputRegion(p.attrs["in"], currentRegion, region, resultRegions)
			tileFilterSurface(out, in1, tileInputRegion)
		case "feDisplacementMap":
			in2 := current
			if strings.TrimSpace(p.attrs["in2"]) != "" {
				in2, err = lookup(p.attrs["in2"])
				if err != nil { return err }
			}
			scale, xChannel, yChannel, e := parseDisplacementMap(p, dst.Bounds())
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			displacementMap := in2
			var releaseMap func()
			if colorSpace == "linearRGB" {
				// Filter Effects applies color-interpolation-filters to in2 only.
				// The displaced source image in1 remains in its existing color space.
				displacementMap, releaseMap, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(displacementMap, in2, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseMap != nil { releaseMap() }
				return err
			}
			displacementMapRGBA(out, in1, displacementMap, scale, xChannel, yChannel)
			if releaseMap != nil { releaseMap() }
		case "feDropShadow":
			dx, e := parseFilterNumber(p.attrs["dx"], 2)
			if e != nil { return e }
			dy, e := parseFilterNumber(p.attrs["dy"], 2)
			if e != nil { return e }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG feDropShadow offset exceeds viewport limit")
			}
			sx, sy, e := parseFilterDeviation(p.attrs["stdDeviation"])
			if e != nil { return e }
			if sx > 64 || sy > 64 { return fmt.Errorf("SVG feDropShadow blur deviation exceeds limit") }
			floodColor := nodeProperty(p, "flood-color")
			if strings.TrimSpace(floodColor) == "" { floodColor = "black" }
			parsedColor := computedSVGFilterFloodColor(p)
			if parsedColor == nil { return fmt.Errorf("invalid SVG feDropShadow flood-color") }
			floodOpacity, e := parseFilterAlphaValue(nodeProperty(p, "flood-opacity"), 1)
			if e != nil { return e }
			if floodOpacity < 0 || floodOpacity > 1 { return fmt.Errorf("SVG feDropShadow flood-opacity must be between 0 and 1") }
			shadowColor := color.NRGBAModel.Convert(parsedColor).(color.NRGBA)
			shadowColor.A = filterByte(float64(shadowColor.A) * floodOpacity)
			out, release, err = allocatePrimitiveSurface()
			if err != nil { return err }
			alphaReleaseIndex := len(auxiliaryReleases)
			alphaSurface, releaseAlpha, e := allocateAuxiliarySurface()
			if e != nil { release(); return e }
			for y := in1.Bounds().Min.Y; y < in1.Bounds().Max.Y; y++ {
				for x := in1.Bounds().Min.X; x < in1.Bounds().Max.X; x++ {
					si, di := in1.PixOffset(x, y), alphaSurface.PixOffset(x, y)
					alphaSurface.Pix[di+3] = in1.Pix[si+3]
				}
			}
			if sx == 0 && sy == 0 {
				copyFilterSurface(out, alphaSurface)
			} else if sx == 0 || sy == 0 {
				gaussianBlurRGBAOneAxis(out, alphaSurface, sx, sy)
			} else {
				blurTmp, releaseBlurTmp, blurErr := allocateAuxiliarySurface()
				if blurErr != nil { releaseAlpha(); release(); return blurErr }
				gaussianBlurRGBA(out, blurTmp, alphaSurface, sx, sy)
				releaseBlurTmp()
			}
			// offsetRGBAFloat writes all destination pixels, including transparent
			// samples, so clearing this full surface first is redundant.
			offsetRGBAFloat(alphaSurface, out, dx, dy)
			// The blurred surface is no longer needed after offsetting. Promote
			// the offset surface to the primitive output instead of copying every
			// pixel back into the original allocation.
			oldRelease := release
			out, release = alphaSurface, releaseAlpha
			// The auxiliary alpha surface becomes the primitive output. Remove
			// its callback from the auxiliary cleanup list and transfer ownership
			// to the primitive's pending/output release path.
			auxiliaryReleases = append(auxiliaryReleases[:alphaReleaseIndex], auxiliaryReleases[alphaReleaseIndex+1:]...)
			pendingRelease = releaseAlpha
			oldRelease()
			for y := out.Bounds().Min.Y; y < out.Bounds().Max.Y; y++ {
				for x := out.Bounds().Min.X; x < out.Bounds().Max.X; x++ {
					i := out.PixOffset(x, y)
					a := float64(out.Pix[i+3]) / 255 * float64(shadowColor.A) / 255
					out.Pix[i] = filterByte(float64(shadowColor.R) * a)
					out.Pix[i+1] = filterByte(float64(shadowColor.G) * a)
					out.Pix[i+2] = filterByte(float64(shadowColor.B) * a)
					out.Pix[i+3] = filterByte(a * 255)
				}
			}
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { release(); return e }
			if colorSpace == "linearRGB" {
				// Drop-shadow compositing is performed in the primitive's filter
				// color space, just like the other color-sensitive filter ops.
				sourceLinear, releaseSourceLinear, linearErr := allocateAuxiliarySurface()
				if linearErr != nil { release(); return linearErr }
				convertFilterSurfaceColorSpace(out, out, true)
				convertFilterSurfaceColorSpace(sourceLinear, in1, true)
				mergeFilterSurface(out, sourceLinear)
				convertFilterSurfaceColorSpace(out, out, false)
				releaseSourceLinear()
			} else {
				mergeFilterSurface(out, in1)
			}
		case "feTurbulence":
			cfg, e := parseTurbulence(p, dst.Bounds())
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			out, release, err = allocatePrimitiveSurface(); if err != nil { return err }
			cfg.stitch = strings.TrimSpace(p.attrs["stitchTiles"]) == "stitch"
			cfg.tile = primitiveRegion
			renderTurbulence(out, cfg)
			if colorSpace == "linearRGB" {
				// Turbulence channel values are generated in the primitive's
				// interpolation space; convert linearRGB output to the renderer's
				// sRGB storage representation before exposing the result.
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feConvolveMatrix":
			kernel, columns, rows, divisor, bias, targetX, targetY, edgeMode, preserveAlpha, e := parseConvolveMatrix(p)
			if e != nil { return e }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			convolveInput := in1
			var releaseInput func()
			if colorSpace == "linearRGB" {
				convolveInput, releaseInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(convolveInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseInput != nil { releaseInput() }
				return err
			}
			unitX, unitY, hasUnitLength, unitErr := parseConvolveKernelUnitLength(p)
			if unitErr != nil {
				release()
				if releaseInput != nil { releaseInput() }
				return unitErr
			}
			if hasUnitLength {
				unitMatrix, matrixErr := convolvePrimitiveUnitMatrix(n, filter, m, ids)
				if matrixErr != nil {
					release()
					if releaseInput != nil { releaseInput() }
					return matrixErr
				}
				stepX := matrix{a: unitMatrix.a * unitX, b: unitMatrix.b * unitX}
				stepY := matrix{a: unitMatrix.c * unitY, b: unitMatrix.d * unitY}
				if !stepX.finite() || !stepY.finite() {
					release()
					if releaseInput != nil { releaseInput() }
					return fmt.Errorf("non-finite SVG feConvolveMatrix kernelUnitLength transform")
				}
				convolveMatrixRGBAWithUnitLength(out, convolveInput, kernel, columns, rows, divisor, bias, targetX, targetY, edgeMode, preserveAlpha, stepX, stepY)
			} else {
				convolveMatrixRGBA(out, convolveInput, kernel, columns, rows, divisor, bias, targetX, targetY, edgeMode, preserveAlpha)
			}
			if releaseInput != nil {
				releaseInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feMorphology":
			radiusX, radiusY, e := parseFilterDeviation(p.attrs["radius"])
			if e != nil { return e }
			if radiusX > 32 || radiusY > 32 { return fmt.Errorf("SVG filter morphology radius exceeds limit") }
			operator := strings.TrimSpace(p.attrs["operator"])
			if operator == "" { operator = "erode" }
			if operator != "erode" && operator != "dilate" { return fmt.Errorf("unsupported SVG feMorphology operator %q", operator) }
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			rx, ry := int(math.Ceil(radiusX)), int(math.Ceil(radiusY))
			morphologyInput := in1
			var releaseInput func()
			if colorSpace == "linearRGB" && (rx != 0 || ry != 0) {
				morphologyInput, releaseInput, e = allocateAuxiliarySurface()
				if e != nil { return e }
				convertFilterSurfaceColorSpace(morphologyInput, in1, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseInput != nil { releaseInput() }
				return err
			}
			if rx == 0 && ry == 0 {
				copyFilterSurface(out, morphologyInput)
			} else if rx == 0 || ry == 0 {
				morphologyRGBAOneAxis(out, morphologyInput, max(rx, ry), rx != 0, operator == "dilate")
			} else {
				tmp, releaseTmp, allocErr := allocateAuxiliarySurface()
				if allocErr != nil {
					release()
					if releaseInput != nil { releaseInput() }
					return allocErr
				}
				morphologyRGBA(out, tmp, morphologyInput, rx, ry, operator == "dilate")
				releaseTmp()
			}
			if releaseInput != nil {
				releaseInput()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feOffset":
			dx, e := parseFilterNumber(p.attrs["dx"], 0)
			if e != nil { return e }
			dy, e := parseFilterNumber(p.attrs["dy"], 0)
			if e != nil { return e }
			if math.Abs(dx) > float64(dst.Bounds().Dx())*4 || math.Abs(dy) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG filter offset exceeds viewport limit")
			}
			// color-interpolation-filters does not affect feOffset. In
			// particular, fractional sampling must not be gamma-converted:
			// offset is a geometric resampling operation, not a color operation.
			out, release, err = allocatePrimitiveSurface()
			if err != nil { return err }
			offsetRGBAFloat(out, in1, dx, dy)
		case "feFlood":
			raw:=nodeProperty(p,"flood-color");if strings.TrimSpace(raw)==""{raw="black"}
			col:=computedSVGFilterFloodColor(p);if col==nil{return fmt.Errorf("invalid SVG feFlood flood-color")}
			alpha,e:=parseFilterAlphaValue(nodeProperty(p,"flood-opacity"),1);if e!=nil{return e}
			alpha=math.Max(0,math.Min(1,alpha))
			out,release,err=allocatePrimitiveSurface();if err!=nil{return err}
			nrgba:=color.NRGBAModel.Convert(col).(color.NRGBA);nrgba.A=uint8(math.Round(float64(nrgba.A)*alpha))
			for y:=out.Bounds().Min.Y;y<out.Bounds().Max.Y;y++{for x:=out.Bounds().Min.X;x<out.Bounds().Max.X;x++{blend(out,x,y,nrgba)}}
		case "feBlend":
			in2 := current
			if strings.TrimSpace(p.attrs["in2"]) != "" {
				in2, err = lookup(p.attrs["in2"])
				if err != nil { return err }
			}
			mode := strings.TrimSpace(p.attrs["mode"])
			if mode == "" { mode = "normal" }
			if mode != "normal" && mode != "multiply" && mode != "screen" && mode != "darken" && mode != "lighten" &&
				mode != "color-dodge" && mode != "color-burn" && mode != "hard-light" && mode != "soft-light" &&
				mode != "difference" && mode != "exclusion" && mode != "overlay" && mode != "hue" && mode != "saturation" &&
				mode != "color" && mode != "luminosity" {
				return fmt.Errorf("unsupported SVG feBlend mode %q", mode)			}
			colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
			if e != nil { return e }
			blendA, blendB := in1, in2
			var releaseA, releaseB func()
			if colorSpace == "linearRGB" {
				blendA, releaseA, e = allocateAuxiliarySurface()
				if e != nil { return e }
				blendB, releaseB, e = allocateAuxiliarySurface()
				if e != nil { releaseA(); return e }
				convertFilterSurfaceColorSpace(blendA, in1, true)
				convertFilterSurfaceColorSpace(blendB, in2, true)
			}
			out, release, err = allocatePrimitiveSurface()
			if err != nil {
				if releaseA != nil { releaseA() }
				if releaseB != nil { releaseB() }
				return err
			}
			if p.attrs["no-composite"] == "no-composite" {
				blendFilterSurfacesNoComposite(out, blendA, blendB, mode)
			} else {
				blendFilterSurfaces(out, blendA, blendB, mode)
			}
			if releaseA != nil {
				releaseA()
				releaseB()
				convertFilterSurfaceColorSpace(out, out, false)
			}
		case "feComposite":
			in2 := current
			if strings.TrimSpace(p.attrs["in2"]) != "" {
				in2, err = lookup(p.attrs["in2"])
				if err != nil { return err }
			}
			op:=strings.TrimSpace(p.attrs["operator"]);if op==""{op="over"}
			if op!="over"&&op!="in"&&op!="out"&&op!="atop"&&op!="xor"&&op!="lighter"&&op!="arithmetic"{return fmt.Errorf("unsupported SVG feComposite operator %q",op)}
			ks:=[4]float64{}
			if op=="arithmetic"{for i,key:=range []string{"k1","k2","k3","k4"}{ks[i],e=parseCompositeCoefficient(p.attrs[key]);if e!=nil{return e}}}
			compositeA,compositeB:=in1,in2
			var releaseA,releaseB func()
			colorSpace,e:=filterColorInterpolation(p, filter, inheritedInterpolation);if e!=nil{return e}
			// Porter-Duff operators combine premultiplied color channels just
			// like arithmetic compositing. Convert both inputs to the selected
			// interpolation space before applying any feComposite operator.
			if colorSpace=="linearRGB" {
				compositeA,releaseA,e=allocateAuxiliarySurface();if e!=nil{return e}
				compositeB,releaseB,e=allocateAuxiliarySurface();if e!=nil{releaseA();return e}
				convertFilterSurfaceColorSpace(compositeA,in1,true)
				convertFilterSurfaceColorSpace(compositeB,in2,true)
			}
			out,release,err=allocatePrimitiveSurface()
			if err!=nil {if releaseA!=nil{releaseA()};if releaseB!=nil{releaseB()};return err}
			compositeFilterSurfaces(out,compositeA,compositeB,op,ks)
			if releaseA!=nil {
				releaseA();releaseB()
				convertFilterSurfaceColorSpace(out,out,false)
			}
		case "feSpecularLighting":
			parameters, parseErr := parseSVGFilterLighting(p)
			if parseErr != nil { return parseErr }
			if colorErr := resolveSVGFilterLightingColor(p, &parameters); colorErr != nil { return colorErr }
			colorSpace, colorErr := filterColorInterpolation(p, filter, inheritedInterpolation)
			if colorErr != nil { return colorErr }
			out, release, err = allocatePrimitiveSurface()
			if err != nil { return err }
			snapshot, _, snapshotErr := allocateAuxiliarySurface()
			if snapshotErr != nil {
				release()
				return snapshotErr
			}
			copyFilterSurface(snapshot, in1)
			if err = renderSVGFilterSpecularLightingInternal(out, snapshot, parameters, m, colorSpace, false); err != nil {
				release()
				return err
			}
		case "feDiffuseLighting":
			parameters, parseErr := parseSVGFilterLighting(p)
			if parseErr != nil { return parseErr }
			if colorErr := resolveSVGFilterLightingColor(p, &parameters); colorErr != nil { return colorErr }
			colorSpace, colorErr := filterColorInterpolation(p, filter, inheritedInterpolation)
			if colorErr != nil { return colorErr }
			out, release, err = allocatePrimitiveSurface()
			if err != nil { return err }
			snapshot, _, snapshotErr := allocateAuxiliarySurface()
			if snapshotErr != nil {
				release()
				return snapshotErr
			}
			copyFilterSurface(snapshot, in1)
			if err = renderSVGFilterDiffuseLightingInternal(out, snapshot, parameters, m, colorSpace, false); err != nil {
				release()
				return err
			}
		case "feMerge":
			colorSpace, colorErr := filterColorInterpolation(p, filter, inheritedInterpolation)
			if colorErr != nil { return colorErr }
			out,release,err=allocatePrimitiveSurface();if err!=nil{return err}
			var mergeInputScratch *image.RGBA
			if colorSpace == "linearRGB" {
				mergeInputScratch, _, err = allocateAuxiliarySurface()
				if err != nil {
					release()
					return err
				}
			}
			mergeNodes:=0
			for _,child:=range p.children {
				if isSVGFilterInertChildElement(child.name) { continue }
				if child.name!="feMergeNode"{release();return fmt.Errorf("%w: feMerge child %s",ErrUnsupportedElement,child.name)}
				mergeNodes++;if mergeNodes>32{release();return ErrDocumentTooComplex}
				input:=current
				if strings.TrimSpace(child.attrs["in"])!="" {input,err=lookup(child.attrs["in"]);if err!=nil{release();return err}}
				if mergeInputScratch != nil {
					convertFilterSurfaceColorSpace(mergeInputScratch, input, true)
					input = mergeInputScratch
				}
				mergeFilterSurface(out,input)
			}
			if mergeNodes==0{release();return fmt.Errorf("SVG feMerge requires at least one feMergeNode")}
			if mergeInputScratch != nil {
				convertFilterSurfaceColorSpace(out, out, false)
			}
		default:
			return fmt.Errorf("%w: filter primitive %s",ErrUnsupportedElement,p.name)
		}
 		clipFilterSurface(out, primitiveRegion)
			surfaces++;releases=append(releases,release);pendingRelease=nil;current=out
			currentRegion = primitiveRegion
			if name:=strings.TrimSpace(p.attrs["result"]);name!=""{results[name]=out;resultRegions[name]=primitiveRegion}
			return nil
		}()
		if primitiveErr != nil { return primitiveErr }
	}
	// The viewport transform is constant for the whole filter surface. Build
	// its inverse once rather than recomputing a matrix determinant per pixel.
	var clipInverse affineInverse
	clipInverseOK := !nestedViewportClip
	if nestedViewportClip {
		clipInverse, clipInverseOK = newAffineInverse(clipTransform)
	}
	for y:=region.Min.Y;y<region.Max.Y;y++{for x:=region.Min.X;x<region.Max.X;x++{
		if nestedViewportClip {
			if !clipInverseOK { continue }
			ux, uy, ok := clipInverse.point(clipTransform, float64(x)+0.5, float64(y)+0.5)
			if !ok || ux < clipX || ux >= clipX+clipWidth || uy < clipY || uy >= clipY+clipHeight { continue }
		}
		i:=current.PixOffset(x,y);a:=current.Pix[i+3];if a==0 || opacity==0{continue}
		outA:=uint8(math.Round(float64(a)*opacity))
		blend(dst,x,y,color.NRGBA{R:uint8(min(255,uint32(current.Pix[i])*255/uint32(a))),G:uint8(min(255,uint32(current.Pix[i+1])*255/uint32(a))),B:uint8(min(255,uint32(current.Pix[i+2])*255/uint32(a))),A:outA})
	}}
	return nil
}


func nestedSVGViewportContains(transform matrix, x, y, width, height, px, py float64) bool {
	inverse, ok := newAffineInverse(transform)
	if !ok { return false }
	ux, uy, ok := inverse.point(transform, px, py)
	return ok && ux >= x && ux < x+width && uy >= y && uy < y+height
}

func svgFilterRegion(viewport image.Rectangle,n,filter *svgNode,m matrix,ids map[string]*svgNode,viewportWidth,viewportHeight float64)(image.Rectangle,error){
 if n == nil { return image.Rectangle{}, fmt.Errorf("SVG filter region requires a target node") }
 if filter == nil { return image.Rectangle{}, fmt.Errorf("SVG filter region requires a filter node") }
 units:=strings.TrimSpace(filter.attrs["filterUnits"]);if units==""{units="objectBoundingBox"};if units!="objectBoundingBox"&&units!="userSpaceOnUse"{return image.Rectangle{},fmt.Errorf("unsupported filterUnits %q",units)}
 // Validate explicit values before geometry can short-circuit an empty target.
 for _, key := range []string{"x","y","width","height"} {
  raw:=strings.TrimSpace(filter.attrs[key]);if raw==""{continue}
  if strings.HasSuffix(raw,"%") { raw=strings.TrimSpace(strings.TrimSuffix(raw,"%"));if raw=="" { return image.Rectangle{},fmt.Errorf("invalid SVG filter number %q",filter.attrs[key]) } }
  if _,err:=parseFilterNumber(raw,0);err!=nil{return image.Rectangle{},err}
 }
 bounds,err:=nodeGeometryBounds(n,ids,make(map[string]bool));if err!=nil{return image.Rectangle{},err}
 if !bounds.valid||bounds.maxX<=bounds.minX||bounds.maxY<=bounds.minY{return image.Rectangle{},nil}
 target:=identity()
 if n.name != "svg" { target,err=nodeTransform(n);if err!=nil{return image.Rectangle{},fmt.Errorf("%w: %v",ErrUnsupportedTransform,err)} }
 width,height:=bounds.maxX-bounds.minX,bounds.maxY-bounds.minY
 base,composeErr:=multiplyFiniteMatrices(m,target);if composeErr!=nil{return image.Rectangle{},fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}
 if units=="objectBoundingBox"{base,composeErr=multiplyFiniteMatrices(base,matrix{a:width,d:height,e:bounds.minX,f:bounds.minY});if composeErr!=nil{return image.Rectangle{},fmt.Errorf("%w: %v",ErrUnsupportedTransform,composeErr)}}
 // Percentages in userSpaceOnUse are based on the active viewport's
 // viewBox extents. The viewBox transform accounts for its minimum values;
 // they must not be added to percentage-derived x/y coordinates.
 // objectBoundingBox percentages remain relative to the target geometry.
 percentWidth, percentHeight := width, height
 if units == "userSpaceOnUse" {
  percentWidth, percentHeight = viewportWidth, viewportHeight
 }
 value := func(key string, fallback, axis float64) (float64, error) {
  raw := strings.TrimSpace(filter.attrs[key])
  if raw == "" { return fallback, nil }
  if strings.HasSuffix(raw, "%") {
   v, err := parseFilterNumber(strings.TrimSpace(strings.TrimSuffix(raw, "%")), 0)
   if err != nil { return 0, err }
   return v / 100 * axis, nil
  }
  return parseFilterNumber(raw, 0)
 }
 xFallback, yFallback := -0.1*width, -0.1*height
 wFallback, hFallback := 1.2*width, 1.2*height
 if units == "userSpaceOnUse" {
  xFallback, yFallback = -0.1*viewportWidth, -0.1*viewportHeight
  wFallback, hFallback = 1.2*viewportWidth, 1.2*viewportHeight
 }
 x, err := value("x", xFallback, percentWidth)
 if err != nil { return image.Rectangle{}, err }
 y, err := value("y", yFallback, percentHeight)
 if err != nil { return image.Rectangle{}, err }
 w, err := value("width", wFallback, percentWidth)
 if err != nil { return image.Rectangle{}, err }
 h, err := value("height", hFallback, percentHeight)
 if err != nil { return image.Rectangle{}, err }
 if w<=0||h<=0{return image.Rectangle{},nil}
 b,valid:=transformedFilterBounds(base,x,y,w,h);if !valid{return image.Rectangle{},fmt.Errorf("non-finite SVG filter region")};minX:=math.Max(float64(viewport.Min.X),b.minX);minY:=math.Max(float64(viewport.Min.Y),b.minY);maxX:=math.Min(float64(viewport.Max.X),b.maxX);maxY:=math.Min(float64(viewport.Max.Y),b.maxY)
 if maxX<=minX||maxY<=minY{return image.Rectangle{},nil};return image.Rect(int(math.Floor(minX)),int(math.Floor(minY)),int(math.Ceil(maxX)),int(math.Ceil(maxY))).Intersect(viewport),nil
}
func transformedFilterBounds(base matrix, x, y, width, height float64) (floatBounds, bool) {
	var bounds floatBounds
	right, bottom := x+width, y+height
	if !base.finite() || !finiteMatrixValue(x) || !finiteMatrixValue(y) ||
		!finiteMatrixValue(width) || !finiteMatrixValue(height) ||
		!finiteMatrixValue(right) || !finiteMatrixValue(bottom) {
		return bounds, false
	}
	for _, point := range [][2]float64{{x, y}, {right, y}, {right, bottom}, {x, bottom}} {
		px, py := base.point(point[0], point[1])
		if !finiteMatrixValue(px) || !finiteMatrixValue(py) {
			return floatBounds{}, false
		}
		bounds.addPoint(px, py)
	}
	return bounds, bounds.valid
}


// filterPrimitiveInputRegion returns the default subregion for a primitive
// from the subregions of its inputs. Standard inputs and input-independent
// primitives use the complete filter region; feTile also defaults to it.
func filterPrimitiveInputRegion(primitive *svgNode, current image.Rectangle, filterRegion image.Rectangle, named map[string]image.Rectangle) image.Rectangle {
	if primitive == nil {
		return filterRegion
	}
	switch primitive.name {
	case "feFlood", "feImage", "feTurbulence", "feTile":
		return filterRegion
	}
	inputs := make([]string, 0, 3)
	addInput := func(raw string) {
		name := strings.TrimSpace(raw)
		if name == "" {
			return
		}
		inputs = append(inputs, name)
	}
	addInput(primitive.attrs["in"])
	// Only these primitives consume in2. Do not let an irrelevant in2
	// attribute on a single-input primitive widen its default subregion.
	twoInput := primitive.name == "feBlend" || primitive.name == "feComposite" || primitive.name == "feDisplacementMap"
	if twoInput {
		addInput(primitive.attrs["in2"])
		// An omitted in defaults to the current previous-primitive result.
		if strings.TrimSpace(primitive.attrs["in"]) == "" || strings.TrimSpace(primitive.attrs["in2"]) == "" {
			inputs = append(inputs, "CURRENT")
		}
	}
	if primitive.name == "feMerge" {
		inputs = inputs[:0]
		for _, child := range primitive.children {
			if child.name == "feMergeNode" {
				if strings.TrimSpace(child.attrs["in"]) == "" {
					inputs = append(inputs, "CURRENT")
				} else {
					addInput(child.attrs["in"])
				}
			}
		}
	}
	if len(inputs) == 0 {
		return current
	}
	var union image.Rectangle
	resolvedInput := false
	for _, name := range inputs {
		var subregion image.Rectangle
		switch name {
		case "CURRENT":
			subregion = current
		case "SourceGraphic", "SourceAlpha", "BackgroundImage", "BackgroundAlpha", "FillPaint", "StrokePaint":
			subregion = filterRegion
		default:
			value, ok := named[name]
			if !ok {
				// Match lookup(): unresolved and forward result references use CURRENT.
				subregion = current
			} else {
				// A defined empty result remains empty; it is not a missing result.
				subregion = value
			}
		}
		if !resolvedInput {
			union = subregion
			resolvedInput = true
		} else {
			union = union.Union(subregion)
		}
	}
	// An explicitly referenced empty named-result subregion is meaningful:
	// do not silently widen it to the previous primitive's current region.
	if !resolvedInput {
		return current
	}
	return union.Intersect(filterRegion)
}

// svgFilterPrimitiveRegion resolves an explicit primitive subregion. The
// renderer keeps full-size intermediate surfaces for predictable memory
// accounting, then clears pixels outside this bounded rectangle.
// filterPrimitiveDefaultBounds maps a device-space input subregion back into
// the primitive coordinate system. Transforming all four corners is required// because rotation and skew turn an axis-aligned device rectangle into a
// non-axis-aligned quadrilateral.
func filterPrimitiveDefaultBounds(region image.Rectangle, transform matrix) (floatBounds, error) {
	var bounds floatBounds
	if region.Empty() {
		return bounds, nil
	}
	inverse, ok := newAffineInverse(transform)
	if !ok {
		return bounds, fmt.Errorf("cannot map filter input subregion through a non-invertible primitive transform")
	}
	for _, point := range [][2]float64{
		{float64(region.Min.X), float64(region.Min.Y)},
		{float64(region.Max.X), float64(region.Min.Y)},
		{float64(region.Max.X), float64(region.Max.Y)},
		{float64(region.Min.X), float64(region.Max.Y)},
	} {
		x, y, valid := inverse.point(transform, point[0], point[1])
		if !valid {
			return floatBounds{}, fmt.Errorf("non-finite filter input subregion inverse transform")
		}
		bounds.addPoint(x, y)
	}
	if !bounds.valid {
		return floatBounds{}, fmt.Errorf("invalid filter input subregion bounds")
	}
	return bounds, nil
}

func svgFilterPrimitiveRegion(viewport, filterRegion, defaultRegion image.Rectangle, target, filter, primitive *svgNode, m matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64) (image.Rectangle, error) {
	if target == nil {
		return image.Rectangle{}, fmt.Errorf("SVG filter primitive region requires a target node")
	}
	if filter == nil {
		return image.Rectangle{}, fmt.Errorf("SVG filter primitive region requires a filter node")
	}
	if primitive == nil {
		return image.Rectangle{}, fmt.Errorf("SVG filter primitive region requires a primitive node")
	}
	// Validate filter-level units even when clipping leaves no pixels to draw.
	units := strings.TrimSpace(filter.attrs["primitiveUnits"])
	if units == "" {
		units = "userSpaceOnUse"
	}
	if units != "userSpaceOnUse" && units != "objectBoundingBox" {
		return image.Rectangle{}, fmt.Errorf("unsupported primitiveUnits %q", units)
	}
	// Validate explicit primitive-region numbers before empty clipping or
	// geometry can short-circuit the calculation. Percentages are parsed
	// here without resolving their axis-dependent values.
	for _, key := range []string{"x", "y", "width", "height"} {
		raw := strings.TrimSpace(primitive.attrs[key])
		if raw == "" {
			continue
		}
		if strings.HasSuffix(raw, "%") {
			raw = strings.TrimSpace(strings.TrimSuffix(raw, "%"))
			if raw == "" {
				return image.Rectangle{}, fmt.Errorf("invalid SVG filter number %q", primitive.attrs[key])
			}
		}
		if _, err := parseFilterNumber(raw, 0); err != nil {
			return image.Rectangle{}, err
		}
	}
	// Keep all subsequent floating-point-to-integer conversions bounded by the
	// actual destination. Callers normally pass an already-clipped filter
	// region, but intersect here as a defensive invariant for direct callers
	// and future filter-region implementations.
	filterRegion = filterRegion.Intersect(viewport)
	if filterRegion.Empty() {
		return image.Rectangle{}, nil
	}
	if strings.TrimSpace(primitive.attrs["x"]) == "" && strings.TrimSpace(primitive.attrs["y"]) == "" && strings.TrimSpace(primitive.attrs["width"]) == "" && strings.TrimSpace(primitive.attrs["height"]) == "" {
		return defaultRegion.Intersect(filterRegion).Intersect(viewport), nil
	}
	bounds, err := nodeGeometryBounds(target, ids, make(map[string]bool))
	if err != nil { return image.Rectangle{}, err }
	if !bounds.valid || bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY { return image.Rectangle{}, nil }
	targetTransform, err := nodeTransform(target)
	if err != nil { return image.Rectangle{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err) }
	base, composeErr := multiplyFiniteMatrices(m, targetTransform)
	if composeErr != nil {
		return image.Rectangle{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, composeErr)
	}
	if units == "objectBoundingBox" {
		base, composeErr = multiplyFiniteMatrices(base, matrix{a: bounds.maxX-bounds.minX, d: bounds.maxY-bounds.minY, e: bounds.minX, f: bounds.minY})
		if composeErr != nil {
			return image.Rectangle{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, composeErr)
		}
	}
	width, height := bounds.maxX-bounds.minX, bounds.maxY-bounds.minY
	percentWidth, percentHeight := width, height
	if units == "userSpaceOnUse" {
		percentWidth, percentHeight = viewportWidth, viewportHeight
	}
	value := func(key string, fallback, axis float64) (float64, error) {
		raw := strings.TrimSpace(primitive.attrs[key])
		if raw == "" { return fallback, nil }
		if strings.HasSuffix(raw, "%") {
			v, e := parseFilterNumber(strings.TrimSpace(strings.TrimSuffix(raw, "%")), 0)
			if e != nil { return 0, e }
			if units == "objectBoundingBox" { return v / 100, nil }
			// userSpaceOnUse percentages are resolved from the active
			// viewport extent. The viewBox transform handles its origin;
			// do not add the target bounds minimum to x/y.
			return v * axis / 100, nil
		}
		return parseFilterNumber(raw, 0)
	}
	// Omitted components inherit the input subregion, expressed in the
	// primitive coordinate system. The input rectangle is device-space; map
	// its four corners through the inverse target/viewport (and optional
	// objectBoundingBox) transform before applying per-component defaults.
	var defaultBounds floatBounds
	needsInputDefaults := false
	for _, key := range []string{"x", "y", "width", "height"} {
		if strings.TrimSpace(primitive.attrs[key]) == "" {
			needsInputDefaults = true
			break
		}
	}
	if needsInputDefaults {
		var inverseErr error
		defaultBounds, inverseErr = filterPrimitiveDefaultBounds(defaultRegion.Intersect(filterRegion), base)
		if inverseErr != nil {
			return image.Rectangle{}, inverseErr
		}
	}
	// base includes the target object-box mapping for objectBoundingBox, so
	// these inverse-mapped defaults are normalized coordinates in that mode.
	xFallback, yFallback := defaultBounds.minX, defaultBounds.minY
	wFallback, hFallback := defaultBounds.maxX-defaultBounds.minX, defaultBounds.maxY-defaultBounds.minY
	x, e := value("x", xFallback, percentWidth); if e != nil { return image.Rectangle{}, e }
	y, e := value("y", yFallback, percentHeight); if e != nil { return image.Rectangle{}, e }
	w, e := value("width", wFallback, percentWidth); if e != nil { return image.Rectangle{}, e }
	h, e := value("height", hFallback, percentHeight); if e != nil { return image.Rectangle{}, e }
	if w <= 0 || h <= 0 { return image.Rectangle{}, nil }
	b, valid := transformedFilterBounds(base, x, y, w, h)
	if !valid { return image.Rectangle{}, fmt.Errorf("non-finite SVG filter primitive region") }
	minX := math.Max(float64(filterRegion.Min.X), b.minX)
	minY := math.Max(float64(filterRegion.Min.Y), b.minY)
	maxX := math.Min(float64(filterRegion.Max.X), b.maxX)
	maxY := math.Min(float64(filterRegion.Max.Y), b.maxY)
	if maxX <= minX || maxY <= minY { return image.Rectangle{}, nil }
	return image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY))).Intersect(viewport), nil
}


// drawFilterRaster places an embedded raster image into the filter primitive
// subregion. The default preserveAspectRatio behavior is xMidYMid meet.
func rgbaPixelStorageOverlaps(a, b *image.RGBA) bool {
	if a == nil || b == nil || len(a.Pix) == 0 || len(b.Pix) == 0 {
		return false
	}
	aStart := reflect.ValueOf(a.Pix).Pointer()
	bStart := reflect.ValueOf(b.Pix).Pointer()
	aEnd := aStart + uintptr(len(a.Pix))
	bEnd := bStart + uintptr(len(b.Pix))
	return aStart < bEnd && bStart < aEnd
}

func drawFilterRaster(dst *image.RGBA, src image.Image, region image.Rectangle, preserveAspectRatio string) error {
	if dst == nil || src == nil { return fmt.Errorf("SVG feImage requires a raster source and destination") }
	region = region.Intersect(dst.Bounds())
	bounds := src.Bounds()

	fields := strings.Fields(strings.TrimSpace(preserveAspectRatio))
	deferred := len(fields) > 0 && fields[0] == "defer"
	if deferred {
		fields = fields[1:]
		if len(fields) == 0 {
			return fmt.Errorf("SVG feImage preserveAspectRatio defer requires an alignment value")
		}
	}
	align, mode := "xMidYMid", "meet"
	if len(fields) > 0 { align = fields[0] }
	if len(fields) > 1 { mode = fields[1] }
	if len(fields) > 2 { return fmt.Errorf("invalid SVG feImage preserveAspectRatio") }
	if align != "none" && align != "xMinYMin" && align != "xMidYMin" && align != "xMaxYMin" &&
		align != "xMinYMid" && align != "xMidYMid" && align != "xMaxYMid" &&
		align != "xMinYMax" && align != "xMidYMax" && align != "xMaxYMax" { return fmt.Errorf("invalid SVG feImage preserveAspectRatio alignment %q", align) }
	if mode != "meet" && mode != "slice" { return fmt.Errorf("invalid SVG feImage preserveAspectRatio mode %q", mode) }
	// The optional meetOrSlice token is ignored when align is none.

	// Invalid presentation attributes must be rejected even when there is
	// nothing to paint. Avoid alias-copy work and scale calculations for
	// empty inputs only after validating the attribute.
	if region.Empty() || bounds.Empty() { return nil }

	// The destination is cleared before drawing. Preserve the source when
	// the two RGBA images share any backing pixels, including distinct
	// SubImage views of the same allocation.
	if sourceRGBA, ok := src.(*image.RGBA); ok && rgbaPixelStorageOverlaps(sourceRGBA, dst) {
		copyOfSource := image.NewRGBA(bounds)
		draw.Draw(copyOfSource, bounds, sourceRGBA, bounds.Min, draw.Src)
		src = copyOfSource
		bounds = src.Bounds()
	}

	// Validate all arguments before mutating a caller-owned destination.
	// feImage replaces its primitive subregion, leaving uncovered pixels
	// transparent even when the destination surface is reused.
	for y := region.Min.Y; y < region.Max.Y; y++ {
		offset := dst.PixOffset(region.Min.X, y)
		clear(dst.Pix[offset : offset+region.Dx()*4])
	}

	regionW, regionH := float64(region.Dx()), float64(region.Dy())
	sourceW, sourceH := float64(bounds.Dx()), float64(bounds.Dy())
	scaleX, scaleY := regionW/sourceW, regionH/sourceH
	left, top := float64(region.Min.X), float64(region.Min.Y)
	if align != "none" {
		scale := math.Min(scaleX, scaleY)
		if mode == "slice" { scale = math.Max(scaleX, scaleY) }
		scaleX, scaleY = scale, scale
		contentW, contentH := sourceW*scale, sourceH*scale
		if strings.Contains(align, "xMid") { left += (regionW-contentW)/2 } else if strings.Contains(align, "xMax") { left += regionW-contentW }
		if strings.Contains(align, "YMid") { top += (regionH-contentH)/2 } else if strings.Contains(align, "YMax") { top += regionH-contentH }
	}
	contentRight := left + sourceW*scaleX
	contentBottom := top + sourceH*scaleY
	for y := region.Min.Y; y < region.Max.Y; y++ {
		cy := float64(y) + 0.5
		if cy < top || cy >= contentBottom { continue }
		sy := bounds.Min.Y + int((cy-top)/scaleY)
		if sy < bounds.Min.Y { sy = bounds.Min.Y }; if sy >= bounds.Max.Y { sy = bounds.Max.Y-1 }		for x := region.Min.X; x < region.Max.X; x++ {
			cx := float64(x) + 0.5
			if cx < left || cx >= contentRight { continue }
			sx := bounds.Min.X + int((cx-left)/scaleX)
			if sx < bounds.Min.X { sx = bounds.Min.X }; if sx >= bounds.Max.X { sx = bounds.Max.X-1 }
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return nil
}

func clipFilterSurface(surface *image.RGBA, region image.Rectangle) {
	if surface == nil {
		return
	}
	bounds := surface.Bounds()
	region = region.Intersect(bounds)
	if region == bounds {
		return
	}
	rowBytes := bounds.Dx() * 4
	if region.Empty() {
		// Pix may share a larger backing buffer when surface is a SubImage.		// Clear only the rows covered by this image view.
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			row := surface.PixOffset(bounds.Min.X, y)
			clear(surface.Pix[row : row+rowBytes])
		}
		return
	}
	leftBytes := (region.Min.X - bounds.Min.X) * 4
	rightStart := (region.Max.X - bounds.Min.X) * 4
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		row := surface.PixOffset(bounds.Min.X, y)
		if y < region.Min.Y || y >= region.Max.Y {
			clear(surface.Pix[row : row+rowBytes])
			continue
		}
		if leftBytes > 0 {
			clear(surface.Pix[row : row+leftBytes])
		}
		if rightStart < rowBytes {
			clear(surface.Pix[row+rightStart : row+rowBytes])
		}
	}
}






type turbulenceConfig struct { frequencyX,frequencyY float64; octaves int; seed int64; fractal, stitch bool; tile image.Rectangle }



const maxFilterImageDataBytes = 8 << 20
const maxFilterImagePixels = 16 << 20


func validateFilterImageReferenceCycles(filter *svgNode, ids map[string]*svgNode) error {
	visiting := make(map[string]bool)
	visited := make(map[string]bool)
	activeUse := make(map[string]bool)
	var visitID func(string) error
	var scan func(*svgNode) error
	visitID = func(id string) error {
		if visiting[id] {
			return fmt.Errorf("cyclic SVG feImage reference %q", "#"+id)
		}
		if visited[id] { return nil }
		if len(visiting)+len(activeUse) >= maxSVGReferenceDepth { return ErrDocumentTooComplex }
		target := ids[id]
		if target == nil { return fmt.Errorf("unresolved SVG feImage reference %q", "#"+id) }
		visiting[id] = true
		if err := scan(target); err != nil { return err }
		delete(visiting, id)
		visited[id] = true
		return nil
	}
	scan = func(node *svgNode) error {
		if node == nil || strings.EqualFold(strings.TrimSpace(nodeProperty(node, "display")), "none") { return nil }
		switch node.name {
		case "defs", "metadata", "title", "desc":
			return nil
		}
		if node.name == "feImage" || node.name == "use" {
			href := filterImageHref(node.attrs)
			if id, validFragment := svgSameDocumentFragmentID(href); validFragment {
				if node.name == "feImage" {
					if err := visitID(id); err != nil { return err }
				} else if target := ids[id]; target != nil && !activeUse[id] {
					if len(visiting)+len(activeUse) >= maxSVGReferenceDepth { return ErrDocumentTooComplex }
					activeUse[id] = true
					err := scan(target)
					delete(activeUse, id)
					if err != nil { return err }
				}
			}
		}
		for _, child := range node.children {
			if err := scan(child); err != nil { return err }
		}
		return nil
	}
	return scan(filter)
}

func inspectFilterImageDataURI(uri string) ([]byte, image.Config, error) {
	// Percent-encoded binary data can expand to three bytes per source byte.
	// Bound the complete URI before allocating the decoded payload.
	if len(uri) > maxFilterImageDataBytes*3+128 {
		return nil, image.Config{}, fmt.Errorf("SVG feImage data URI exceeds encoded size limit")
	}
	comma := strings.IndexByte(uri, ',')
	if comma < 0 {
		return nil, image.Config{}, fmt.Errorf("invalid SVG feImage data URI")
	}
	header := strings.ToLower(uri[:comma])
	if !strings.HasPrefix(header, "data:") {
		return nil, image.Config{}, fmt.Errorf("invalid SVG feImage data URI")
	}
	base64Encoded := strings.HasSuffix(header, ";base64")
	mediaTypeHeader := strings.TrimPrefix(strings.TrimSuffix(header, ";base64"), "data:")
	mediaType, _, mediaTypeErr := mime.ParseMediaType(mediaTypeHeader)
	if mediaTypeErr != nil {
		return nil, image.Config{}, fmt.Errorf("invalid SVG feImage data MIME type: %w", mediaTypeErr)
	}
	if mediaType != "image/png" && mediaType != "image/jpeg" && mediaType != "image/gif" {
		return nil, image.Config{}, fmt.Errorf("unsupported SVG feImage data MIME type %q", mediaType)
	}
	payload := uri[comma+1:]
	var data []byte
	var err error
	if base64Encoded {
		if len(payload) > base64.StdEncoding.EncodedLen(maxFilterImageDataBytes)+4 {
			return nil, image.Config{}, fmt.Errorf("SVG feImage data URI exceeds encoded size limit")
		}
		data, err = base64.StdEncoding.DecodeString(payload)
		if err != nil {
			return nil, image.Config{}, fmt.Errorf("invalid SVG feImage base64 data: %w", err)
		}
	} else {
		if len(payload) > maxFilterImageDataBytes*3 {
			return nil, image.Config{}, fmt.Errorf("SVG feImage data URI exceeds encoded size limit")
		}
		decoded, decodeErr := url.PathUnescape(payload)
		if decodeErr != nil {
			return nil, image.Config{}, fmt.Errorf("invalid SVG feImage percent-encoded data: %w", decodeErr)
		}
		data = []byte(decoded)
	}
	if len(data) > maxFilterImageDataBytes {
		return nil, image.Config{}, fmt.Errorf("SVG feImage image data exceeds size limit")
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, image.Config{}, fmt.Errorf("decode SVG feImage image header: %w", err)
	}
	if format != "png" && format != "jpeg" && format != "gif" {
		return nil, image.Config{}, fmt.Errorf("unsupported SVG feImage image format %q", format)
	}
	if (mediaType == "image/png" && format != "png") || (mediaType == "image/jpeg" && format != "jpeg") || (mediaType == "image/gif" && format != "gif") {
		return nil, image.Config{}, fmt.Errorf("SVG feImage MIME type %q does not match decoded format %q", mediaType, format)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 || int64(cfg.Width) > maxFilterImagePixels/int64(cfg.Height) {
		return nil, image.Config{}, fmt.Errorf("SVG feImage image dimensions exceed pixel limit")
	}
	return data, cfg, nil
}

func validateFilterImageDataURI(uri string) error {
	if comma := strings.IndexByte(uri, ','); comma >= 0 {
		header := strings.ToLower(uri[:comma])
		mediaTypeHeader := strings.TrimPrefix(strings.TrimSuffix(header, ";base64"), "data:")
		if mediaType, _, err := mime.ParseMediaType(mediaTypeHeader); err == nil && mediaType == "image/svg+xml" {
			img, release, decodeErr := decodeEmbeddedSVGImage(uri, &temporarySurfaceBudget{}, 1, 1)
			if release != nil { release() }
			if decodeErr != nil { return fmt.Errorf("decode SVG feImage document: %w", decodeErr) }
			if img == nil { return fmt.Errorf("decode SVG feImage document returned no image") }
			return nil
		}
	}
	_, _, err := inspectFilterImageDataURI(uri)
	return err
}

func decodeFilterImageDataURI(uri string, budget *temporarySurfaceBudget) (image.Image, func(), error) {
	return decodeFilterImageDataURIForRegion(uri, budget, 1, 1)
}

// decodeFilterImageDataURIForRegion uses the primitive subregion as the
// fallback viewport for SVG documents that do not declare intrinsic sizing.
func decodeFilterImageDataURIForRegion(uri string, budget *temporarySurfaceBudget, regionWidth, regionHeight int) (image.Image, func(), error) {
	if budget == nil {
		return nil, nil, fmt.Errorf("nil temporary surface budget for SVG feImage")
	}
	if regionWidth <= 0 { regionWidth = 1 }
	if regionHeight <= 0 { regionHeight = 1 }
	if comma := strings.IndexByte(uri, ','); comma >= 0 {
		header := strings.ToLower(uri[:comma])
		mediaTypeHeader := strings.TrimPrefix(strings.TrimSuffix(header, ";base64"), "data:")
		if mediaType, _, err := mime.ParseMediaType(mediaTypeHeader); err == nil && mediaType == "image/svg+xml" {
			img, release, decodeErr := decodeEmbeddedSVGImage(uri, budget, float64(regionWidth), float64(regionHeight))
			if decodeErr != nil { return nil, nil, fmt.Errorf("decode SVG feImage document: %w", decodeErr) }
			return img, release, nil
		}
	}
	data, cfg, err := inspectFilterImageDataURI(uri)
	if err != nil {
		return nil, nil, err
	}
	release, err := budget.reservePixels(int64(cfg.Width) * int64(cfg.Height))
	if err != nil {
		return nil, nil, fmt.Errorf("SVG feImage exceeds temporary pixel budget: %w", err)
	}
	img, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		release()
		return nil, nil, fmt.Errorf("decode SVG feImage image: %w", err)
	}
	return img, release, nil
}
// renderFeImageFragment scopes a same-document feImage reference-stack entry
// to the nested render. The allocated surface is retained only on success;
// errors and panics both unwind the reference key and release the surface.
func enterSVGReferenceStack(stack map[string]bool, key string) func() {
	stack[key] = true
	return func() { delete(stack, key) }
}

func renderWithSVGReferenceStack(stack map[string]bool, key string, render func() error) error {
	leave := enterSVGReferenceStack(stack, key)
	defer leave()
	return render()
}

func renderFeImageFragment(out *image.RGBA, region image.Rectangle, useStack map[string]bool, stackKey string, release func(), render func() error) error {
	keepSurface := false
	defer func() {
		if !keepSurface && release != nil {
			release()
		}
	}()
	if err := renderWithSVGReferenceStack(useStack, stackKey, render); err != nil {
		return err
	}
	clipFilterSurface(out, region)
	keepSurface = true
	return nil
}

// filterTileInputRegion resolves the source tile bounds for feTile. Built-in
// filter inputs are scoped to the filter region; named results retain the
// subregion declared by the primitive that produced them.
func filterTileInputRegion(inputName string, currentRegion, filterRegion image.Rectangle, resultRegions map[string]image.Rectangle) image.Rectangle {
	inputName = strings.TrimSpace(inputName)
	if inputName == "" {
		return currentRegion
	}
	switch inputName {
	case "SourceGraphic", "SourceAlpha", "BackgroundImage", "BackgroundAlpha", "FillPaint", "StrokePaint":
		return filterRegion
	default:
		if namedRegion, ok := resultRegions[inputName]; ok {
			return namedRegion
		}
		return currentRegion
	}
}

func tileFilterSurface(dst, src *image.RGBA, sourceRegion image.Rectangle) {
 sourceRegion = sourceRegion.Intersect(src.Bounds())
 if sourceRegion.Empty() {
  for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
   offset := dst.PixOffset(dst.Bounds().Min.X, y)
   clear(dst.Pix[offset:offset+dst.Bounds().Dx()*4])
  }
  return
 }
 tileWidth, tileHeight := sourceRegion.Dx(), sourceRegion.Dy()
 destBounds := dst.Bounds()
 for y := destBounds.Min.Y; y < destBounds.Max.Y; y++ {
  sourceY := sourceRegion.Min.Y + ((y-sourceRegion.Min.Y)%tileHeight+tileHeight)%tileHeight
  x := destBounds.Min.X
  for x < destBounds.Max.X {
   phase := ((x-sourceRegion.Min.X)%tileWidth + tileWidth) % tileWidth
   count := min(tileWidth-phase, destBounds.Max.X-x)
   sourceOffset := src.PixOffset(sourceRegion.Min.X+phase, sourceY)
   destOffset := dst.PixOffset(x, y)
   copy(dst.Pix[destOffset:destOffset+count*4], src.Pix[sourceOffset:sourceOffset+count*4])
   x += count
  }
 }
}

func parseDisplacementMap(node *svgNode,bounds image.Rectangle)(float64,int,int,error){
	scale,err:=parseFilterNumber(node.attrs["scale"],0);if err!=nil{return 0,0,0,err}
	if math.Abs(scale)>float64(max(bounds.Dx(),bounds.Dy()))*4{return 0,0,0,fmt.Errorf("SVG feDisplacementMap scale exceeds viewport limit")}
	channel:=func(key string)(int,error){raw:=strings.TrimSpace(node.attrs[key]);if raw==""{raw="A"};switch raw{case "R":return 0,nil;case "G":return 1,nil;case "B":return 2,nil;case "A":return 3,nil;default:return 0,fmt.Errorf("invalid SVG feDisplacementMap %s %q",key,raw)}}
	x,err:=channel("xChannelSelector");if err!=nil{return 0,0,0,err};y,err:=channel("yChannelSelector");if err!=nil{return 0,0,0,err}
	return scale,x,y,nil
}
func displacementMapRGBA(dst, source, mapImage *image.RGBA, scale float64, xChannel, yChannel int) {
	bounds := dst.Bounds()
	mapBounds := mapImage.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			di := dst.PixOffset(x, y)
			// Filter inputs are transparent outside their image bounds. Their
			// unpremultiplied color channels are therefore zero, not a reason to
			// skip displacement or clear the destination unconditionally.
			var mapR, mapG, mapB, mapA float64
			if image.Pt(x, y).In(mapBounds) {
				mi := mapImage.PixOffset(x, y)
				mapR = float64(mapImage.Pix[mi])
				mapG = float64(mapImage.Pix[mi+1])
				mapB = float64(mapImage.Pix[mi+2])
				mapA = float64(mapImage.Pix[mi+3])
			}
			// image.RGBA stores premultiplied 8-bit channels, while SVG
			// channel selectors operate on unpremultiplied color values.
			// Keep the recovered channels in float64 so low-alpha values
			// such as 1/2 (127.5) are not rounded before displacement math.
			// Alpha itself remains the stored A value for the A selector.
			if mapA != 0 {
				mapR = mapR * 255 / mapA
				mapG = mapG * 255 / mapA
				mapB = mapB * 255 / mapA
			}
			channels := [4]float64{mapR, mapG, mapB, mapA}
			dx := scale * (channels[xChannel]/255 - 0.5)
			dy := scale * (channels[yChannel]/255 - 0.5)
			sampleFilterBilinear(dst, x, y, source, float64(x)+dx, float64(y)+dy)
		}
	}
}

func sampleFilterBilinear(dst *image.RGBA, destX, destY int, src *image.RGBA, x, y float64) {
	bounds := src.Bounds()
	di := dst.PixOffset(destX, destY)
	clear(dst.Pix[di : di+4])

	// Reject non-finite and far-outside coordinates before converting to int.
	// Keep a one-pixel fringe because bilinear interpolation can still sample
	// the edge pixel when the sample point lies just outside the image.
	maxInt := int(^uint(0) >> 1)	minInt := -maxInt - 1
	if math.IsNaN(x) || math.IsNaN(y) || math.IsInf(x, 0) || math.IsInf(y, 0) ||
		x < float64(bounds.Min.X)-1 || x >= float64(bounds.Max.X) ||
		y < float64(bounds.Min.Y)-1 || y >= float64(bounds.Max.Y) ||
		x < float64(minInt)+2048 || x > float64(maxInt)-2048 ||
		y < float64(minInt)+2048 || y > float64(maxInt)-2048 {
		return
	}

	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)
	for channel := 0; channel < 4; channel++ {
		sum := 0.0
		for oy := 0; oy <= 1; oy++ {
			for ox := 0; ox <= 1; ox++ {
				sx, sy := x0+ox, y0+oy
				if !image.Pt(sx, sy).In(bounds) {
					continue
				}
				weight := 1.0
				if ox == 0 {
					weight *= 1 - fx				} else {
					weight *= fx
				}
				if oy == 0 {
					weight *= 1 - fy
				} else {
					weight *= fy
				}
				sum += float64(src.Pix[src.PixOffset(sx, sy)+channel]) * weight
			}
		}
		dst.Pix[di+channel] = filterByte(sum)
	}
}

func parseTurbulenceBaseFrequency(raw string) (float64, float64, error) {
	invalid := func() (float64, float64, error) {
		return 0, 0, fmt.Errorf("invalid SVG feTurbulence baseFrequency")
	}
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, 0, nil
	}
	first, offset, err := parseSVGNumberAt(raw, 0)
	if err != nil {
		return invalid()
	}
	separatorStart := offset
	for offset < len(raw) && isSVGWhitespace(raw[offset]) {
		offset++
	}
	if offset == len(raw) {
		return first, first, nil
	}
	if raw[offset] == ',' {
		offset++
		for offset < len(raw) && isSVGWhitespace(raw[offset]) {
			offset++
		}
		if offset == len(raw) || raw[offset] == ',' {
			return invalid()
		}
	} else if offset == separatorStart && raw[offset] != '+' && raw[offset] != '-' {
		return invalid()
	}
	second, end, err := parseSVGNumberAt(raw, offset)
	if err != nil {
		return invalid()
	}
	for end < len(raw) && isSVGWhitespace(raw[end]) {
		end++
	}
	if end != len(raw) {
		return invalid()
	}
	return first, second, nil
}

func parseTurbulence(node *svgNode, bounds image.Rectangle) (turbulenceConfig, error) {
	fx, fy, err := parseTurbulenceBaseFrequency(node.attrs["baseFrequency"])
	if err != nil {
		return turbulenceConfig{}, err
	}
	if math.IsNaN(fx) || math.IsInf(fx, 0) || math.IsNaN(fy) || math.IsInf(fy, 0) {
		return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence baseFrequency")
	}
	if fx < 0 || fy < 0 {
		return turbulenceConfig{}, fmt.Errorf("negative SVG feTurbulence baseFrequency")
	}
	octaves := 1
	if raw := strings.TrimSpace(node.attrs["numOctaves"]); raw != "" {
		octaves, err = strconv.Atoi(raw)
		if err != nil || octaves < 1 || octaves > 9 {
			return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence numOctaves")
		}
	}
	seed := float64(0)
	if raw := strings.TrimSpace(node.attrs["seed"]); raw != "" {
		seed, err = strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(seed) || math.IsInf(seed, 0) {
			return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence seed")
		}
	}
	typeName := strings.TrimSpace(node.attrs["type"])
	if typeName == "" {
		typeName = "turbulence"
	}
	if typeName != "turbulence" && typeName != "fractalNoise" {
		return turbulenceConfig{}, fmt.Errorf("unsupported SVG feTurbulence type %q", typeName)
	}
	stitch := strings.TrimSpace(node.attrs["stitchTiles"])
	if stitch != "" && stitch != "stitch" && stitch != "noStitch" {
		return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence stitchTiles")
	}
	if bounds.Empty() {
		return turbulenceConfig{}, fmt.Errorf("empty SVG feTurbulence bounds")
	}
	if !turbulenceFrequencyFitsCoordinates(fx, bounds, octaves) ||
		!turbulenceFrequencyFitsCoordinates(fy, bounds, octaves) {
		return turbulenceConfig{}, fmt.Errorf("SVG feTurbulence baseFrequency exceeds safe coordinate range")
	}
	return turbulenceConfig{
		frequencyX: fx,
		frequencyY: fy,
		octaves:    octaves,
		seed:       normalizeTurbulenceSeed(seed),
		fractal:    typeName == "fractalNoise",
	}, nil
}
// turbulenceFrequencyFitsCoordinates prevents float-to-int overflow in the
// lattice lookup while allowing every frequency representable for the active
// image bounds and octave count.
func turbulenceFrequencyFitsCoordinates(frequency float64, bounds image.Rectangle, octaves int) bool {
	if frequency == 0 {
		return true
	}
	maxCoordinate := math.Max(math.Max(math.Abs(float64(bounds.Min.X)), math.Abs(float64(bounds.Max.X-1))),
		math.Max(math.Abs(float64(bounds.Min.Y)), math.Abs(float64(bounds.Max.Y-1))))
	if maxCoordinate < 1 {
		maxCoordinate = 1
	}
	maxInt := float64(int(^uint(0) >> 1))
	maxSafe := (maxInt/4 - turbulencePerlinN) / (maxCoordinate * math.Ldexp(1, octaves-1))
	return frequency <= maxSafe
}

// normalizeTurbulenceSeed applies truncation toward zero and the SVG
// pseudo-random seed normalization without first converting an unbounded
// finite SVG number to int64.
func normalizeTurbulenceSeed(seed float64) int64 {
	seed = math.Trunc(seed)
	if seed <= 0 {
		remainder := math.Mod(seed, float64(turbulenceRandomModulus-1))
		return int64(-remainder + 1)
	}
	if seed > float64(turbulenceRandomModulus-1) {
		return turbulenceRandomModulus - 1
	}
	return int64(seed)
}

const (
	turbulenceRandomModulus int64 = 2147483647
	turbulenceRandomQuotient int64 = 127773
	turbulenceRandomRemainder int64 = 2836
)

// setupTurbulenceSeed applies the SVG Filter Effects seed normalization.
// The seed has already been truncated toward zero by parseTurbulence.
func setupTurbulenceSeed(seed int64) int64 {
	if seed <= 0 {
		seed = -(seed % (turbulenceRandomModulus - 1)) + 1
	}
	if seed > turbulenceRandomModulus-1 {
		seed = turbulenceRandomModulus - 1
	}
	return seed
}

// nextTurbulenceRandom implements the Park-Miller generator using Schrage's
// method, avoiding intermediate integer overflow.
func nextTurbulenceRandom(seed int64) int64 {
	result := 16807*(seed%turbulenceRandomQuotient) - turbulenceRandomRemainder*(seed/turbulenceRandomQuotient)
	if result <= 0 {
		result += turbulenceRandomModulus
	}
	return result
}

const turbulencePerlinN = 0x1000

type turbulenceGradient struct {
	x float64
	y float64
}

type turbulenceNoiseTable struct {
	lattice   [514]int
	gradients [4][514]turbulenceGradient
}

// newTurbulenceNoiseTable follows the SVG Filter Effects initialization
// sequence: four channel gradient tables consume one continuous Park-Miller
// stream, followed by a single shuffled lattice selector.
func newTurbulenceNoiseTable(seed int64) turbulenceNoiseTable {
	var table turbulenceNoiseTable
	state := setupTurbulenceSeed(seed)
	for channel := 0; channel < 4; channel++ {
		for i := 0; i < 256; i++ {
			table.lattice[i] = i
			for {
				state = nextTurbulenceRandom(state)
				gx := float64(state%512-256) / 256
				state = nextTurbulenceRandom(state)
				gy := float64(state%512-256) / 256
				if gx == 0 && gy == 0 {
					continue
				}
				length := math.Hypot(gx, gy)
				if length > 1 {
					continue
				}
				table.gradients[channel][i] = turbulenceGradient{x: gx / length, y: gy / length}
				break
			}
		}
	}
	for i := 255; i > 0; i-- {
		state = nextTurbulenceRandom(state)
		j := int(state % 256)
		table.lattice[i], table.lattice[j] = table.lattice[j], table.lattice[i]
	}
	// The reference table has BSize+2 entries mirrored after the
	// first 256 entries. The two extra source slots are zero-initialized.
	for i := 0; i < 258; i++ {
		table.lattice[256+i] = table.lattice[i]
		for channel := 0; channel < 4; channel++ {
			table.gradients[channel][256+i] = table.gradients[channel][i]
		}
	}
	return table
}

type turbulenceStitchInfo struct {
	width  int
	height int
	wrapX  int
	wrapY  int
}

// turbulenceNoise follows the SVG Filter Effects noise2 lookup. Coordinates
// are offset by PerlinN before integer lattice selection; stitch information
// wraps lattice points at the tile boundary rather than applying modulo to
// pixel coordinates.
func turbulenceNoise(x, y float64, table *turbulenceNoiseTable, channel int, stitch *turbulenceStitchInfo) float64 {
	tx, ty := x+turbulencePerlinN, y+turbulencePerlinN
	bx0, by0 := int(tx), int(ty)
	bx1, by1 := bx0+1, by0+1
	rx0, ry0 := tx-float64(bx0), ty-float64(by0)
	rx1, ry1 := rx0-1, ry0-1

	if stitch != nil {
		if bx0 >= stitch.wrapX {
			bx0 -= stitch.width
		}
		if bx1 >= stitch.wrapX {
			bx1 -= stitch.width
		}
		if by0 >= stitch.wrapY {
			by0 -= stitch.height
		}
		if by1 >= stitch.wrapY {
			by1 -= stitch.height
		}
	}
	bx0 &= 255
	bx1 &= 255
	by0 &= 255
	by1 &= 255

	i := table.lattice[bx0]
	j := table.lattice[bx1]
	b00 := table.lattice[i+by0]
	b10 := table.lattice[j+by0]
	b01 := table.lattice[i+by1]
	b11 := table.lattice[j+by1]
	gradientDot := func(index int, dx, dy float64) float64 {
		g := table.gradients[channel][index]
		return dx*g.x + dy*g.y
	}
	fade := func(t float64) float64 { return t * t * (3 - 2*t) }
	lerp := func(t, a, b float64) float64 { return a + t*(b-a) }
	u := gradientDot(b00, rx0, ry0)
	v := gradientDot(b10, rx1, ry0)
	a := lerp(fade(rx0), u, v)
	u = gradientDot(b01, rx0, ry1)
	v = gradientDot(b11, rx1, ry1)
	b := lerp(fade(rx0), u, v)
	return lerp(fade(ry0), a, b)
}
func stitchedTurbulenceFrequency(frequency float64, extent int) float64 {
	if frequency <= 0 || extent <= 0 {
		return frequency
	}
	cycles := frequency * float64(extent)
	low, high := math.Floor(cycles), math.Ceil(cycles)
	// SVG chooses the candidate requiring the smaller relative frequency
	// change, not the candidate with the smaller absolute cycle difference.
	// A zero low candidate cannot be selected for a positive frequency.
	if low > 0 && frequency/(low/float64(extent)) < (high/float64(extent))/frequency {
		cycles = low
	} else {
		cycles = high
	}
	if cycles < 1 {
		cycles = 1
	}
	return cycles / float64(extent)
}
// turbulenceColorValue applies the SVG feTurbulence output mapping after
// octave accumulation. The octave sum is intentionally not normalized by the
// sum of amplitudes; SVG maps fractal noise from its signed sum and clamps only
// when converting the final channel to an 8-bit value.
func turbulenceColorValue(sum float64, fractal bool) float64 {
	if fractal {
		return sum*0.5 + 0.5
	}
	return sum
}

func renderTurbulence(dst *image.RGBA, cfg turbulenceConfig) {
	bounds := dst.Bounds()
	tile := cfg.tile.Intersect(bounds)
	if tile.Empty() {
		tile = bounds
	}

	table := newTurbulenceNoiseTable(cfg.seed)

	// Stitch mode first adjusts each base frequency to an integer number of
	// cycles across the primitive tile. Higher octaves then double that
	// adjusted frequency, preserving exact tile periodicity.
	frequencyX, frequencyY := cfg.frequencyX, cfg.frequencyY
	if cfg.stitch {
		frequencyX = stitchedTurbulenceFrequency(frequencyX, tile.Dx())
		frequencyY = stitchedTurbulenceFrequency(frequencyY, tile.Dy())
	}

	// Frequencies, lattice periods, and octave amplitudes are constant for
	// every pixel. Calculate them once instead of repeating math in the loop.
	type octaveConfig struct {
		frequencyX float64
		frequencyY float64
		stitch      turbulenceStitchInfo
		amplitude   float64
	}
	var octaveConfigs [9]octaveConfig
	amplitude := 1.0
	stitch := turbulenceStitchInfo{}
	if cfg.stitch {
		stitch.width = int(frequencyX*float64(tile.Dx()) + 0.5)
		stitch.height = int(frequencyY*float64(tile.Dy()) + 0.5)
		stitch.wrapX = int(float64(tile.Min.X)*frequencyX + turbulencePerlinN + float64(stitch.width))
		stitch.wrapY = int(float64(tile.Min.Y)*frequencyY + turbulencePerlinN + float64(stitch.height))
	}
	for octave := 0; octave < cfg.octaves; octave++ {
		var octaveStitch *turbulenceStitchInfo
		if cfg.stitch {
			octaveStitch = &stitch
		}
		octaveConfigs[octave] = octaveConfig{
			frequencyX: frequencyX,
			frequencyY: frequencyY,
			stitch:     stitch,
			amplitude:  amplitude,
		}
		amplitude *= 0.5
		frequencyX *= 2
		frequencyY *= 2
		if octaveStitch != nil {
			stitch.width *= 2
			stitch.height *= 2
			stitch.wrapX = 2*stitch.wrapX - turbulencePerlinN
			stitch.wrapY = 2*stitch.wrapY - turbulencePerlinN
		}
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixelOffset := dst.PixOffset(x, y)
			var channels [4]uint8
			for channel := 0; channel < 4; channel++ {
				sum := 0.0
				for octave := 0; octave < cfg.octaves; octave++ {
					o := octaveConfigs[octave]
					sampleX, sampleY := float64(x), float64(y)
					var octaveStitch *turbulenceStitchInfo
					if cfg.stitch {
						octaveStitch = &o.stitch
					}
					noise := turbulenceNoise(
						sampleX*o.frequencyX,
						sampleY*o.frequencyY,
						&table,
						channel,
						octaveStitch,
					)
					if !cfg.fractal {
						noise = math.Abs(noise)
					}
					sum += noise * o.amplitude
				}
				value := turbulenceColorValue(sum, cfg.fractal)
				channels[channel] = filterByte(value * 255)
			}

			// image.RGBA stores premultiplied color components. Turbulence's
			// independently generated alpha channel must therefore premultiply RGB.
			alpha := uint16(channels[3])
			dst.Pix[pixelOffset] = uint8(uint16(channels[0]) * alpha / 255)
			dst.Pix[pixelOffset+1] = uint8(uint16(channels[1]) * alpha / 255)
			dst.Pix[pixelOffset+2] = uint8(uint16(channels[2]) * alpha / 255)
			dst.Pix[pixelOffset+3] = channels[3]
		}
	}
}

func parseConvolveMatrixNumber(raw string, fallback float64) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return fallback, nil
	}
	value, end, err := parseSVGNumberAt(raw, 0)
	if err != nil || end != len(raw) {
		return 0, fmt.Errorf("invalid SVG feConvolveMatrix number %q", raw)
	}
	return value, nil
}

func parseConvolveMatrix(node *svgNode) ([]float64, int, int, float64, float64, int, int, string, bool, error) {
	parseOrder := func() (int, int, error) {
		raw := strings.TrimSpace(node.attrs["order"])
		if raw == "" {
			return 3, 3, nil
		}
		invalid := func() (int, int, error) {
			return 0, 0, fmt.Errorf("invalid SVG feConvolveMatrix order")
		}
		// number-optional-number permits a sign to delimit the second number
		// without intervening whitespace (for example, "3+2").
		parseInteger := func(offset int) (int, int, error) {
			start := offset
			if offset < len(raw) && (raw[offset] == '+' || raw[offset] == '-') {
				offset++
			}
			digits := offset
			for offset < len(raw) && raw[offset] >= '0' && raw[offset] <= '9' {
				offset++
			}
			if offset == digits {
				return 0, start, fmt.Errorf("invalid integer")
			}
			value, err := strconv.Atoi(raw[start:offset])
			if err != nil {
				return 0, start, err
			}
			return value, offset, nil
		}
		x, offset, err := parseInteger(0)
		if err != nil || x < 1 || x > 9 {
			return invalid()
		}
		if offset == len(raw) {
			return x, x, nil
		}
		separatorStart := offset
		for offset < len(raw) && isSVGWhitespace(raw[offset]) {
			offset++
		}
		if offset < len(raw) && raw[offset] == ',' {
			offset++
			for offset < len(raw) && isSVGWhitespace(raw[offset]) {
				offset++
			}
		} else if offset == separatorStart && raw[offset] != '+' && raw[offset] != '-' {
			return invalid()
		}
		y, end, err := parseInteger(offset)
		if err != nil || y < 1 || y > 9 {
			return invalid()
		}
		for end < len(raw) && isSVGWhitespace(raw[end]) {
			end++
		}
		if end != len(raw) {
			return invalid()
		}
		return x, y, nil
	}
	columns,rows,err:=parseOrder();if err!=nil{return nil,0,0,0,0,0,0,"",false,err}
	if columns*rows>81{return nil,0,0,0,0,0,0,"",false,fmt.Errorf("SVG feConvolveMatrix kernel exceeds limit")}
	raw := strings.TrimSpace(node.attrs["kernelMatrix"])
	if raw == "" {
		return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix requires kernelMatrix")
	}
	// SVG number lists may omit comma-wsp when the next number starts with
	// a sign. Parse each number lexically instead of using Fields, so values
	// such as "1-1" and "1e-2+3" are split without confusing exponent signs.
	kernel := make([]float64, 0, columns*rows)	for offset := 0; offset < len(raw); {
		for offset < len(raw) && isSVGWhitespace(raw[offset]) {
			offset++
		}
		if offset == len(raw) || raw[offset] == ',' {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix list")
		}
		value, end, parseErr := parseSVGNumberAt(raw, offset)
		if parseErr != nil {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix number")
		}
		if math.Abs(value) > 16 {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix kernel value exceeds limit")
		}
		kernel = append(kernel, value)
		offset = end
		whitespaceStart := offset
		for offset < len(raw) && isSVGWhitespace(raw[offset]) {
			offset++
		}
		hasWhitespace := offset > whitespaceStart		if offset < len(raw) && raw[offset] == ',' {
			offset++
			for offset < len(raw) && isSVGWhitespace(raw[offset]) {
				offset++
			}
			if offset == len(raw) || raw[offset] == ',' {
				return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix list")
			}
		} else if offset < len(raw) && !hasWhitespace && raw[offset] != '+' && raw[offset] != '-' {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix separator")
		}
		if len(kernel) > columns*rows {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix kernelMatrix has too many values")
		}
	}
	if len(kernel) != columns*rows {
		return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix kernelMatrix requires %d values", columns*rows)
	}
	sum := 0.0
	for _, value := range kernel {
		sum += value
	}
	divisor,err:=parseConvolveMatrixNumber(node.attrs["divisor"],sum);if err!=nil{return nil,0,0,0,0,0,0,"",false,err};if divisor==0{divisor=1}
	bias,err:=parseConvolveMatrixNumber(node.attrs["bias"],0);if err!=nil{return nil,0,0,0,0,0,0,"",false,err}
	parseTarget:=func(key string,fallback,limit int)(int,error){raw:=strings.TrimSpace(node.attrs[key]);if raw==""{return fallback,nil};v,e:=strconv.Atoi(raw);if e!=nil||v<0||v>=limit{return 0,fmt.Errorf("invalid SVG feConvolveMatrix %s",key)};return v,nil}
	targetX,err:=parseTarget("targetX",columns/2,columns);if err!=nil{return nil,0,0,0,0,0,0,"",false,err}
	targetY,err:=parseTarget("targetY",rows/2,rows);if err!=nil{return nil,0,0,0,0,0,0,"",false,err}
	edge:=strings.TrimSpace(node.attrs["edgeMode"]);if edge==""{edge="duplicate"};if edge!="duplicate"&&edge!="wrap"&&edge!="none"{return nil,0,0,0,0,0,0,"",false,fmt.Errorf("unsupported SVG feConvolveMatrix edgeMode %q",edge)}
	preserve:=strings.TrimSpace(node.attrs["preserveAlpha"]);if preserve!=""&&preserve!="true"&&preserve!="false"{return nil,0,0,0,0,0,0,"",false,fmt.Errorf("invalid SVG feConvolveMatrix preserveAlpha")}
	return kernel,columns,rows,divisor,bias,targetX,targetY,edge,preserve=="true",nil
}


func parseConvolveKernelUnitLength(node *svgNode) (float64, float64, bool, error) {
	raw := strings.TrimSpace(node.attrs["kernelUnitLength"])
	if raw == "" {
		return 1, 1, false, nil
	}
	x, y, err := parseFilterDeviation(raw)
	if err != nil || x <= 0 || y <= 0 {
		return 0, 0, true, fmt.Errorf("invalid SVG feConvolveMatrix kernelUnitLength")
	}
	return x, y, true, nil
}

// convolveSampleRGBA samples one kernel location with the primitive's edge mode.
// Fractional kernelUnitLength offsets are interpolated in premultiplied RGBA.
func convolveSampleRGBA(src *image.RGBA, x, y float64, edgeMode string) [4]float64 {
	var result [4]float64
	bounds := src.Bounds()
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	if bounds.Empty() || !finiteMatrixValue(x) || !finiteMatrixValue(y) ||
		x < float64(minInt)+2048 || x > float64(maxInt)-2048 ||
		y < float64(minInt)+2048 || y > float64(maxInt)-2048 {
		return result
	}
	if edgeMode == "none" && (x < float64(bounds.Min.X)-1 || x >= float64(bounds.Max.X) ||
		y < float64(bounds.Min.Y)-1 || y >= float64(bounds.Max.Y)) {
		return result
	}
	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)
	for oy := 0; oy <= 1; oy++ {
		for ox := 0; ox <= 1; ox++ {
			sx, sy := x0+ox, y0+oy
			switch edgeMode {
			case "wrap":
				sx = bounds.Min.X + ((sx-bounds.Min.X)%bounds.Dx()+bounds.Dx())%bounds.Dx()
				sy = bounds.Min.Y + ((sy-bounds.Min.Y)%bounds.Dy()+bounds.Dy())%bounds.Dy()
			case "duplicate":
				sx = max(bounds.Min.X, min(bounds.Max.X-1, sx))
				sy = max(bounds.Min.Y, min(bounds.Max.Y-1, sy))
			default:
				if !image.Pt(sx, sy).In(bounds) {
					continue
				}
			}
			weight := (1-fx)*(1-fy)
			if ox == 1 { weight = fx*(1-fy) }
			if oy == 1 {
				if ox == 0 { weight = (1-fx)*fy } else { weight = fx*fy }
			}
			offset := src.PixOffset(sx, sy)
			for channel := 0; channel < 4; channel++ {
				result[channel] += float64(src.Pix[offset+channel]) * weight
			}
		}
	}
	return result
}

func convolveMatrixRGBAWithUnitLength(dst, src *image.RGBA, kernel []float64, columns, rows int,
	divisor, bias float64, targetX, targetY int, edgeMode string, preserveAlpha bool,
	stepX, stepY matrix) {
	bounds := src.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var sums [4]float64
			for ky := 0; ky < rows; ky++ {
				for kx := 0; kx < columns; kx++ {
					dx := float64(kx-targetX)*stepX.a + float64(ky-targetY)*stepY.a
					dy := float64(kx-targetX)*stepX.b + float64(ky-targetY)*stepY.b
					sample := convolveSampleRGBA(src, float64(x)+dx, float64(y)+dy, edgeMode)
					weight := kernel[ky*columns+kx]
					for channel := 0; channel < 4; channel++ {
						sums[channel] += sample[channel] * weight
					}
				}
			}
			di := dst.PixOffset(x, y)
			for channel := 0; channel < 4; channel++ {
				if preserveAlpha && channel == 3 {
					dst.Pix[di+channel] = src.Pix[src.PixOffset(x, y)+3]
					continue
				}
				dst.Pix[di+channel] = filterByte(sums[channel]/divisor + bias*255)
			}
			if dst.Pix[di] > dst.Pix[di+3] { dst.Pix[di] = dst.Pix[di+3] }
			if dst.Pix[di+1] > dst.Pix[di+3] { dst.Pix[di+1] = dst.Pix[di+3] }
			if dst.Pix[di+2] > dst.Pix[di+3] { dst.Pix[di+2] = dst.Pix[di+3] }
		}
	}
}

func convolvePrimitiveUnitMatrix(target, filter *svgNode, m matrix, ids map[string]*svgNode) (matrix, error) {
	bounds, err := nodeGeometryBounds(target, ids, make(map[string]bool))
	if err != nil { return matrix{}, err }
	if !bounds.valid || bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY {
		return matrix{}, fmt.Errorf("SVG feConvolveMatrix target has empty bounds")
	}
	// applySVGFilter receives the target's current transformation matrix from
	// renderNodeContent, after the target transform has already been composed.
	// Applying nodeTransform(target) here would therefore double-transform
	// kernelUnitLength offsets.
	base := m
	units := strings.TrimSpace(filter.attrs["primitiveUnits"])
	if units == "" { units = "userSpaceOnUse" }
	if units == "objectBoundingBox" {
		base, err = multiplyFiniteMatrices(base, matrix{
			a: bounds.maxX-bounds.minX, d: bounds.maxY-bounds.minY,
			e: bounds.minX, f: bounds.minY,
		})
		if err != nil { return matrix{}, err }
	} else if units != "userSpaceOnUse" {
		return matrix{}, fmt.Errorf("unsupported primitiveUnits %q", units)
	}
	return base, nil
}

func convolveMatrixRGBA(dst,src *image.RGBA,kernel []float64,columns,rows int,divisor,bias float64,targetX,targetY int,edgeMode string,preserveAlpha bool) {
	bounds:=src.Bounds()
	for y:=bounds.Min.Y;y<bounds.Max.Y;y++ { for x:=bounds.Min.X;x<bounds.Max.X;x++ {
		di:=dst.PixOffset(x,y);var sums [4]float64
		for ky:=0;ky<rows;ky++ { for kx:=0;kx<columns;kx++ {
			sx,sy:=x+kx-targetX,y+ky-targetY
			if edgeMode=="wrap" { sx=bounds.Min.X+((sx-bounds.Min.X)%bounds.Dx()+bounds.Dx())%bounds.Dx();sy=bounds.Min.Y+((sy-bounds.Min.Y)%bounds.Dy()+bounds.Dy())%bounds.Dy() } else if edgeMode=="duplicate" { sx=max(bounds.Min.X,min(bounds.Max.X-1,sx));sy=max(bounds.Min.Y,min(bounds.Max.Y-1,sy)) } else if !image.Pt(sx,sy).In(bounds) { continue }
			si:=src.PixOffset(sx,sy);weight:=kernel[ky*columns+kx]
			for ch:=0;ch<4;ch++ { sums[ch]+=float64(src.Pix[si+ch])*weight }
		} }
		for ch:=0;ch<4;ch++ { if preserveAlpha&&ch==3 { dst.Pix[di+ch]=src.Pix[src.PixOffset(x,y)+3];continue };dst.Pix[di+ch]=filterByte(sums[ch]/divisor+bias*255) }
		// image.RGBA stores premultiplied colors. Convolution kernels and bias
		// can otherwise produce color components greater than the resulting
		// alpha, which would violate that representation's invariant.
		if dst.Pix[di] > dst.Pix[di+3] { dst.Pix[di] = dst.Pix[di+3] }
		if dst.Pix[di+1] > dst.Pix[di+3] { dst.Pix[di+1] = dst.Pix[di+3] }
		if dst.Pix[di+2] > dst.Pix[di+3] { dst.Pix[di+2] = dst.Pix[di+3] }
	} }
}

// morphologyLine applies a sliding minimum or maximum with a monotonic
// deque. Its work is linear in the line length, independent of the radius.
func morphologyLine(dst, src []uint8, radius int, dilate bool) {
	morphologyLineWithDeque(dst, src, radius, dilate, make([]int, len(src)))
}

func morphologyLineWithDeque(dst, src []uint8, radius int, dilate bool, deque []int) {
	if len(dst) == 0 {
		return
	}
	// A radius at least as large as the scanline covers every source pixel
	// for every destination position. Handle it before computing i+radius,
	// which could overflow for an extreme SVG morphology radius.
	if radius >= len(src) {
		if !dilate {
			clear(dst)
			return
		}
		maxValue := uint8(0)
		for _, value := range src {
			if value > maxValue {
				maxValue = value
			}
		}
		for i := range dst {
			dst[i] = maxValue
		}
		return
	}
	// Keep the monotonic deque in a fixed backing array. Advancing a head
	// index avoids reslicing away capacity at the front, which could force
	// repeated allocations while sliding across long monotonic scanlines.
	head, tail, next := 0, 0, 0
	for i := range dst {
		left, right := i-radius, i+radius
		if right >= len(src) {
			right = len(src) - 1
		}
		for next <= right {
			value := src[next]
			for tail > head {
				last := src[deque[tail-1]]
				if (dilate && last > value) || (!dilate && last < value) {
					break
				}
				tail--
			}
			deque[tail] = next
			tail++
			next++
		}
		for head < tail && deque[head] < left {
			head++
		}
		if !dilate && (left < 0 || right < i+radius) {
			dst[i] = 0
		} else if head == tail {
			dst[i] = 0
		} else {
			dst[i] = src[deque[head]]		}
	}
}

func morphologyRGBAOneAxis(dst, src *image.RGBA, radius int, horizontal, dilate bool) {
	bounds := src.Bounds()
	length := bounds.Dy()
	if horizontal {
		length = bounds.Dx()
	}
	lineIn, lineOut := make([]uint8, length), make([]uint8, length)
	deque := make([]int, length)
	if horizontal {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for ch := 0; ch < 4; ch++ {
				sourceRow := src.PixOffset(bounds.Min.X, y)
				destinationRow := dst.PixOffset(bounds.Min.X, y)
				for x := 0; x < length; x++ {
					lineIn[x] = src.Pix[sourceRow+x*4+ch]
				}				morphologyLineWithDeque(lineOut, lineIn, radius, dilate, deque)
				for x := 0; x < length; x++ {
					dst.Pix[destinationRow+x*4+ch] = lineOut[x]
				}
			}
		}
		return
	}
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for ch := 0; ch < 4; ch++ {
			for y := 0; y < length; y++ {
				lineIn[y] = src.Pix[src.PixOffset(x, bounds.Min.Y+y)+ch]
			}
			morphologyLineWithDeque(lineOut, lineIn, radius, dilate, deque)
			for y := 0; y < length; y++ {
				dst.Pix[dst.PixOffset(x, bounds.Min.Y+y)+ch] = lineOut[y]
			}
		}
	}
}

func morphologyRGBA(dst, tmp, src *image.RGBA, radiusX, radiusY int, dilate bool) {
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	lineIn, lineOut := make([]uint8, max(width, height)), make([]uint8, max(width, height))
	deque := make([]int, max(width, height))
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for ch := 0; ch < 4; ch++ {
			for x := 0; x < width; x++ { lineIn[x] = src.Pix[src.PixOffset(bounds.Min.X+x, y)+ch] }
			morphologyLineWithDeque(lineOut[:width], lineIn[:width], radiusX, dilate, deque)
			for x := 0; x < width; x++ { tmp.Pix[tmp.PixOffset(bounds.Min.X+x, y)+ch] = lineOut[x] }
		}
	}
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for ch := 0; ch < 4; ch++ {
			for y := 0; y < height; y++ { lineIn[y] = tmp.Pix[tmp.PixOffset(x, bounds.Min.Y+y)+ch] }
			morphologyLineWithDeque(lineOut[:height], lineIn[:height], radiusY, dilate, deque)
			for y := 0; y < height; y++ { dst.Pix[dst.PixOffset(x, bounds.Min.Y+y)+ch] = lineOut[y] }
		}
	}
}

type componentTransferFunction struct {
	kind string
	values []float64
	slope, intercept, amplitude, exponent, offset float64
}

func parseComponentTransfer(primitive *svgNode) ([4]componentTransferFunction, error) {
	var functions [4]componentTransferFunction
	indexes := map[string]int{"feFuncR":0, "feFuncG":1, "feFuncB":2, "feFuncA":3}
	for _, child := range primitive.children {
		if isSVGFilterInertChildElement(child.name) {
			continue
		}
		index, ok := indexes[child.name]
		if !ok { return functions, fmt.Errorf("%w: component transfer child %s", ErrUnsupportedElement, child.name) }
		// Filter Effects specifies that the last transfer function of a
		// given channel wins when the same feFunc* element occurs more than
		// once. Parse every occurrence in document order and overwrite the
		// prior channel function.
		fn, err := parseComponentTransferFunction(child)
		if err != nil { return functions, fmt.Errorf("%s: %w", child.name, err) }
		functions[index] = fn
	}
	return functions, nil
}

func parseComponentTransferFunction(node *svgNode) (componentTransferFunction, error) {
	for _, child := range node.children {
		if !isSVGFilterAnimationChildElement(child.name) {
			return componentTransferFunction{}, fmt.Errorf("%w: SVG %s child %s", ErrUnsupportedElement, node.name, child.name)
		}
	}
	fn := componentTransferFunction{kind: strings.TrimSpace(node.attrs["type"]), slope:1, amplitude:1, exponent:1}
	if fn.kind == "" { fn.kind = "identity" }
	switch fn.kind {
	case "identity":
	case "table", "discrete":
		values, err := parseComponentTransferTableValues(node.attrs["tableValues"])
		if err != nil {
			return fn, fmt.Errorf("%s tableValues: %w", fn.kind, err)
		}
		fn.values = values
	case "linear":
		var err error
		fn.slope, err = parseFilterNumber(node.attrs["slope"], 1); if err != nil { return fn, err }
		fn.intercept, err = parseFilterNumber(node.attrs["intercept"], 0); if err != nil { return fn, err }
	case "gamma":
		var err error
		fn.amplitude, err = parseFilterNumber(node.attrs["amplitude"], 1); if err != nil { return fn, err }
		fn.exponent, err = parseFilterNumber(node.attrs["exponent"], 1); if err != nil { return fn, err }
		fn.offset, err = parseFilterNumber(node.attrs["offset"], 0); if err != nil { return fn, err }
		if fn.exponent < 0 { return fn, fmt.Errorf("gamma exponent must not be negative") }
	default:
		return fn, fmt.Errorf("unsupported component transfer type %q", fn.kind)
	}
	for _, v := range []float64{fn.slope, fn.intercept, fn.amplitude, fn.exponent, fn.offset} {
		if math.Abs(v) > 16 { return fn, fmt.Errorf("component transfer parameter exceeds limit") }
	}
	return fn, nil
}

// parseComponentTransferTableValues parses the SVG number-list grammar used
// by tableValues. In addition to comma-wsp, SVG permits adjacent numbers when
// the following number begins with an explicit sign (for example, "0.2-0.4").
func parseComponentTransferTableValues(raw string) ([]float64, error) {
	values, err := parseSVGFilterNumberList(raw, 256)
	if err != nil {
		return nil, err
	}
	// Filter Effects defines an empty tableValues list as an identity
	// transfer function. Preserve the empty slice so apply() can distinguish
	// this case from a one-entry lookup table.
	return values, nil
}

// parseSVGFilterNumberList parses an SVG comma-wsp number list, including
// adjacent signed numbers. maxCount bounds allocations and parser work.
func parseSVGFilterNumberList(raw string, maxCount int) ([]float64, error) {
	values := make([]float64, 0, 8)
	offset := skipSVGWhitespace(raw, 0)
	if offset == len(raw) {
		return values, nil
	}
	for {
		value, next, err := parseSVGNumberAt(raw, offset)
		if err != nil {
			return nil, fmt.Errorf("invalid SVG number at byte %d", offset)
		}
		if math.Abs(value) > 16 {
			return nil, fmt.Errorf("SVG filter number exceeds limit")
		}
		values = append(values, value)
		if len(values) > maxCount {
			return nil, fmt.Errorf("SVG filter number count exceeds limit")
		}

		offset = next
		whitespaceStart := offset
		offset = skipSVGWhitespace(raw, offset)
		hasWhitespace := offset > whitespaceStart
		if offset == len(raw) {
			return values, nil
		}
		if raw[offset] == ',' {
			offset++
			offset = skipSVGWhitespace(raw, offset)
			if offset == len(raw) || raw[offset] == ',' {
				return nil, fmt.Errorf("invalid comma separator")
			}
			continue
		}
		if !hasWhitespace && raw[offset] != '+' && raw[offset] != '-' {
			return nil, fmt.Errorf("invalid number separator at byte %d", offset)
		}
	}
}

func (fn componentTransferFunction) apply(v float64) float64 {
	switch fn.kind {
	case "table":
		if len(fn.values) == 0 { return v }
		if len(fn.values) == 1 { return fn.values[0] }
		position := v * float64(len(fn.values)-1)
		index := int(math.Floor(position))
		if index >= len(fn.values)-1 { return fn.values[len(fn.values)-1] }
		fraction := position - float64(index)
		return fn.values[index]*(1-fraction) + fn.values[index+1]*fraction
	case "discrete":
		if len(fn.values) == 0 { return v }
		index := int(math.Floor(v * float64(len(fn.values))))
		if index >= len(fn.values) { index = len(fn.values)-1 }
		return fn.values[index]
	case "linear":
		return fn.slope*v + fn.intercept
	case "gamma":
		return fn.amplitude*math.Pow(v, fn.exponent) + fn.offset
	default:
		return v
	}
}

func applyComponentTransfer(dst, src *image.RGBA, functions [4]componentTransferFunction) {
	bounds := src.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			si, di := src.PixOffset(x,y), dst.PixOffset(x,y)
			alpha := float64(src.Pix[si+3]) / 255
			var channels [4]float64
			if alpha > 0 {
				for ch:=0; ch<3; ch++ { channels[ch] = math.Min(1, float64(src.Pix[si+ch])/255/alpha) }
			}
			channels[3] = alpha
			for ch:=0; ch<4; ch++ { channels[ch] = math.Max(0, math.Min(1, functions[ch].apply(channels[ch]))) }
			newAlpha := channels[3]
			for ch:=0; ch<3; ch++ { dst.Pix[di+ch] = filterByte(channels[ch]*newAlpha*255) }
			dst.Pix[di+3] = filterByte(newAlpha*255)
		}
	}
}

// parseColorMatrixValues validates the parameters for the SVG feColorMatrix
// primitive. Values are kept as floats until pixel processing to avoid
// repeated quantization.
func parseColorMatrixValues(mode, raw string) ([]float64, error) {
	values, err := parseSVGFilterNumberList(raw, 20)
	if err != nil {
		return nil, fmt.Errorf("SVG feColorMatrix values: %w", err)
	}
	switch mode {
	case "matrix":
		if len(values) == 0 {
			values = []float64{1,0,0,0,0, 0,1,0,0,0, 0,0,1,0,0, 0,0,0,1,0}
		} else if len(values) != 20 {
			return nil, fmt.Errorf("SVG feColorMatrix type=matrix requires 20 values")
		}
	case "saturate", "hueRotate":
		if len(values) == 0 { values = []float64{1}; if mode == "hueRotate" { values[0] = 0 } }
		if len(values) != 1 { return nil, fmt.Errorf("SVG feColorMatrix type=%s requires one value", mode) }
	case "luminanceToAlpha":
		if len(values) != 0 { return nil, fmt.Errorf("SVG feColorMatrix type=luminanceToAlpha does not accept values") }
	default:
		return nil, fmt.Errorf("unsupported SVG feColorMatrix type %q", mode)
	}
	return values, nil
}

func applyColorMatrix(dst, src *image.RGBA, mode string, values []float64) {
	b := src.Bounds()
	var matrix [20]float64
	switch mode {
	case "matrix":
		copy(matrix[:], values)
	case "saturate":
		s := values[0]
		matrix = [20]float64{
			0.213+0.787*s, 0.715-0.715*s, 0.072-0.072*s, 0, 0,
			0.213-0.213*s, 0.715+0.285*s, 0.072-0.072*s, 0, 0,
			0.213-0.213*s, 0.715-0.715*s, 0.072+0.928*s, 0, 0,
			0, 0, 0, 1, 0,
		}
	case "hueRotate":
		radians := math.Mod(values[0], 360) * math.Pi / 180
		cos, sin := math.Cos(radians), math.Sin(radians)
		matrix = [20]float64{
			0.213+cos*0.787-sin*0.213, 0.715-cos*0.715-sin*0.715, 0.072-cos*0.072+sin*0.928, 0, 0,
			0.213-cos*0.213+sin*0.143, 0.715+cos*0.285+sin*0.140, 0.072-cos*0.072-sin*0.283, 0, 0,
			0.213-cos*0.213-sin*0.787, 0.715-cos*0.715+sin*0.715, 0.072+cos*0.928+sin*0.072, 0, 0,
			0, 0, 0, 1, 0,
		}
	case "luminanceToAlpha":
		matrix = [20]float64{
			0,0,0,0,0, 0,0,0,0,0, 0,0,0,0,0,
			0.2125,0.7154,0.0721,0,0,
		}
	}
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			si, di := src.PixOffset(x,y), dst.PixOffset(x,y)
			a := float64(src.Pix[si+3]) / 255
			var in [5]float64
			if a > 0 {
				in[0] = math.Min(1, float64(src.Pix[si])/255/a)
				in[1] = math.Min(1, float64(src.Pix[si+1])/255/a)
				in[2] = math.Min(1, float64(src.Pix[si+2])/255/a)
			}
			in[3], in[4] = a, 1
			var out [4]float64
			for row := 0; row < 4; row++ {
				for col := 0; col < 5; col++ { out[row] += matrix[row*5+col] * in[col] }
				out[row] = math.Max(0, math.Min(1, out[row]))
			}
			alpha := out[3]
			for ch := 0; ch < 3; ch++ { dst.Pix[di+ch] = filterByte(out[ch]*alpha*255) }
			dst.Pix[di+3] = filterByte(alpha*255)
		}	}
}

func parseCompositeCoefficient(raw string) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return 0, nil
	}
	value, end, err := parseSVGNumberAt(raw, 0)
	if err != nil || skipSVGWhitespace(raw, end) != len(raw) {
		return 0, fmt.Errorf("invalid SVG feComposite coefficient %q", raw)
	}
	return value, nil
}

func parseFilterNumber(raw string,fallback float64)(float64,error){
	raw=strings.TrimSpace(raw);if raw==""{return fallback,nil}
	v,err:=strconv.ParseFloat(raw,64);if err!=nil||math.IsNaN(v)||math.IsInf(v,0){return 0,fmt.Errorf("invalid SVG filter number %q",raw)}
	return v,nil
}

// parseFilterAlphaValue accepts the number-or-percentage grammar used by
// flood-opacity. Percentages are converted to their unit interval equivalent;
// the computed value is clamped by the primitive renderer.
func parseFilterAlphaValue(raw string, fallback float64) (float64, error) {
	raw = strings.TrimSpace(raw)
	if raw == "" { return fallback, nil }
	if strings.HasSuffix(raw, "%") {
		value, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(raw, "%")), 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
			return 0, fmt.Errorf("invalid SVG filter alpha %q", raw)
		}
		return value / 100, nil
	}
	value, err := strconv.ParseFloat(raw, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("invalid SVG filter alpha %q", raw)
	}
	return value, nil
}
func isSVGWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

func skipSVGWhitespace(raw string, offset int) int {
	for offset < len(raw) && isSVGWhitespace(raw[offset]) {
		offset++
	}
	return offset
}
// parseSVGNumberAt parses the SVG decimal-number grammar at offset. Unlike
// strconv.ParseFloat alone, it deliberately rejects Go-only forms such as
// hexadecimal floats and non-ASCII whitespace.
func parseSVGNumberAt(raw string, offset int) (float64, int, error) {
	start := offset
	if offset < len(raw) && (raw[offset] == '+' || raw[offset] == '-') {
		offset++
	}
	digits := 0
	for offset < len(raw) && raw[offset] >= '0' && raw[offset] <= '9' {
		offset++
		digits++
	}
	if offset < len(raw) && raw[offset] == '.' {
		offset++
		for offset < len(raw) && raw[offset] >= '0' && raw[offset] <= '9' {
			offset++
			digits++
		}
	}
	if digits == 0 {
		return 0, start, fmt.Errorf("invalid SVG filter deviation")
	}
	if offset < len(raw) && (raw[offset] == 'e' || raw[offset] == 'E') {
		offset++
		if offset < len(raw) && (raw[offset] == '+' || raw[offset] == '-') {
			offset++
		}
		exponentStart := offset
		for offset < len(raw) && raw[offset] >= '0' && raw[offset] <= '9' {
			offset++
		}
		if offset == exponentStart {
			return 0, start, fmt.Errorf("invalid SVG filter deviation")
		}
	}
	value, err := strconv.ParseFloat(raw[start:offset], 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, start, fmt.Errorf("invalid SVG filter deviation")
	}
	return value, offset, nil
}

func parseFilterDeviation(raw string) (float64, float64, error) {
	i := skipSVGWhitespace(raw, 0)
	if i == len(raw) {
		return 0, 0, nil
	}
	x, next, err := parseSVGNumberAt(raw, i)
	if err != nil {
		return 0, 0, err
	}
	i = next
	whitespaceStart := i
	i = skipSVGWhitespace(raw, i)
	hasWhitespace := i > whitespaceStart
	if i == len(raw) {
		if x < 0 {
			return 0, 0, fmt.Errorf("negative SVG filter deviation")
		}
		return x, x, nil
	}
	if raw[i] == ',' {
		i++
		i = skipSVGWhitespace(raw, i)
	} else if !hasWhitespace {
		return 0, 0, fmt.Errorf("invalid SVG filter deviation")
	}
	y, next, err := parseSVGNumberAt(raw, i)
	if err != nil {
		return 0, 0, err
	}
	i = skipSVGWhitespace(raw, next)
	if i != len(raw) {
		return 0, 0, fmt.Errorf("invalid SVG filter deviation")
	}
	if x < 0 || y < 0 {
		return 0, 0, fmt.Errorf("negative SVG filter deviation")
	}
	return x, y, nil
}
func gaussianKernel(sigma float64)[]float64{
	if sigma<=0{return []float64{1}}
	r:=int(math.Ceil(3*sigma));k:=make([]float64,2*r+1);sum:=0.0
	for i:=-r;i<=r;i++{v:=math.Exp(-float64(i*i)/(2*sigma*sigma));k[i+r]=v;sum+=v}
	for i:=range k{k[i]/=sum};return k
}
func copyFilterSurface(dst, src *image.RGBA) {
	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		di, si := dst.PixOffset(bounds.Min.X, y), src.PixOffset(bounds.Min.X, y)
		copy(dst.Pix[di:di+bounds.Dx()*4], src.Pix[si:si+bounds.Dx()*4])
	}
}

func writeBlurPixel(pix []uint8, pixel int, sums [4]float64) {
	alpha := filterByte(sums[3])
	pix[pixel+3] = alpha
	for channel := 0; channel < 3; channel++ {
		value := filterByte(sums[channel])
		if value > alpha { value = alpha }
		pix[pixel+channel] = value
	}
}

func gaussianBlurRGBAOneAxis(dst, src *image.RGBA, sx, sy float64) {
	horizontal := sx > 0
	sigma := sy
	if horizontal {
		sigma = sx
	}
	kernel := gaussianKernel(sigma)
	radius := len(kernel) / 2
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width == 0 || height == 0 {
		return
	}

	if horizontal {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			sourceRow := src.PixOffset(bounds.Min.X, y)
			destinationRow := dst.PixOffset(bounds.Min.X, y)
			for x := 0; x < width; x++ {
				var sums [4]float64
				first := max(0, radius-x)
				last := min(len(kernel), width+radius-x)
				for k := first; k < last; k++ {
					sample := sourceRow + (x+k-radius)*4
					weight := kernel[k]
					for channel := 0; channel < 4; channel++ {
						sums[channel] += float64(src.Pix[sample+channel]) * weight
					}
				}
				writeBlurPixel(dst.Pix, destinationRow+x*4, sums)
			}
		}
		return
	}

	sourceOrigin := src.PixOffset(bounds.Min.X, bounds.Min.Y)
	for y := 0; y < height; y++ {
		destinationRow := dst.PixOffset(bounds.Min.X, bounds.Min.Y+y)
		first := max(0, radius-y)
		last := min(len(kernel), height+radius-y)
		for x := 0; x < width; x++ {
			var sums [4]float64
			for k := first; k < last; k++ {
				sample := sourceOrigin + (y+k-radius)*src.Stride + x*4
				weight := kernel[k]
				for channel := 0; channel < 4; channel++ {
					sums[channel] += float64(src.Pix[sample+channel]) * weight
				}
			}
			writeBlurPixel(dst.Pix, destinationRow+x*4, sums)
		}
	}
}

func gaussianBlurRGBA(dst, tmp, src *image.RGBA, sx, sy float64) {
	horizontal, vertical := gaussianKernel(sx), gaussianKernel(sy)
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width == 0 || height == 0 {
		return
	}
	radiusX, radiusY := len(horizontal)/2, len(vertical)/2

	// Horizontal convolution uses clipped tap ranges. Computing the range
	// once per output pixel avoids a bounds branch for every kernel tap.
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		sourceRow := src.PixOffset(bounds.Min.X, y)
		tmpRow := tmp.PixOffset(bounds.Min.X, y)
		for x := 0; x < width; x++ {
			var sums [4]float64
			first := max(0, radiusX-x)
			last := min(len(horizontal), width+radiusX-x)
			for k := first; k < last; k++ {
				sample := sourceRow + (x+k-radiusX)*4
				weight := horizontal[k]
				for channel := 0; channel < 4; channel++ {
					sums[channel] += float64(src.Pix[sample+channel]) * weight
				}
			}
			writeBlurPixel(tmp.Pix, tmpRow+x*4, sums)
		}
	}

	// Vertical convolution uses row strides and one clipped tap range per
	// output row, since every pixel in a row shares the same valid Y samples.
	tmpOrigin := tmp.PixOffset(bounds.Min.X, bounds.Min.Y)
	for y := 0; y < height; y++ {
		destinationRow := dst.PixOffset(bounds.Min.X, bounds.Min.Y+y)
		first := max(0, radiusY-y)
		last := min(len(vertical), height+radiusY-y)
		for x := 0; x < width; x++ {
			var sums [4]float64
			for k := first; k < last; k++ {
				sample := tmpOrigin + (y+k-radiusY)*tmp.Stride + x*4
				weight := vertical[k]
				for channel := 0; channel < 4; channel++ {
					sums[channel] += float64(tmp.Pix[sample+channel]) * weight
				}
			}
			writeBlurPixel(dst.Pix, destinationRow+x*4, sums)
		}
	}
}

func offsetRGBA(dst, src *image.RGBA, dx, dy int) {
	// Iterate destination coordinates: the offset can move valid source pixels
	// outside the source's original coordinate rectangle. Guard subtraction
	// before calculating source coordinates so extreme offsets cannot wrap.
	dstBounds, srcBounds := dst.Bounds(), src.Bounds()
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	for y := dstBounds.Min.Y; y < dstBounds.Max.Y; y++ {
		if (dy > 0 && y < minInt+dy) || (dy < 0 && y > maxInt+dy) { continue }
		sy := y - dy
		if sy < srcBounds.Min.Y || sy >= srcBounds.Max.Y { continue }
		for x := dstBounds.Min.X; x < dstBounds.Max.X; x++ {
			if (dx > 0 && x < minInt+dx) || (dx < 0 && x > maxInt+dx) { continue }
			sx := x - dx
			if sx < srcBounds.Min.X || sx >= srcBounds.Max.X { continue }
			si, di := src.PixOffset(sx, sy), dst.PixOffset(x, y)
			copy(dst.Pix[di:di+4], src.Pix[si:si+4])
		}
	}
}
 
// offsetRGBAFloat translates a filter surface by a subpixel offset. Samples
// outside the source bounds are transparent, and interpolation is performed// on premultiplied channels to preserve image.RGBA's representation.
func offsetRGBAFloat(dst, src *image.RGBA, dx, dy float64) {
	bounds := dst.Bounds()
	sourceBounds := src.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			sx, sy := float64(x)-dx, float64(y)-dy
			// Keep the sample coordinates near the source bounds before
			// converting to int. Besides avoiding implementation-dependent
			// float-to-int overflow, this also makes x0+1/y0+1 safe.
			minInt := int(^uint(0) >> 1)
			minInt = -minInt - 1
			maxInt := int(^uint(0) >> 1)
			if math.IsNaN(sx) || math.IsNaN(sy) || math.IsInf(sx, 0) || math.IsInf(sy, 0) ||
				sx < float64(sourceBounds.Min.X)-1 || sx >= float64(sourceBounds.Max.X) ||
				sy < float64(sourceBounds.Min.Y)-1 || sy >= float64(sourceBounds.Max.Y) ||
				sx < float64(minInt)+2048 || sx > float64(maxInt)-2048 ||
				sy < float64(minInt)+2048 || sy > float64(maxInt)-2048 {				di := dst.PixOffset(x, y)
				clear(dst.Pix[di : di+4])
				continue
			}
			x0, y0 := int(math.Floor(sx)), int(math.Floor(sy))
			fx, fy := sx-float64(x0), sy-float64(y0)
			var sums [4]float64
			for oy := 0; oy <= 1; oy++ {
				for ox := 0; ox <= 1; ox++ {
					px, py := x0+ox, y0+oy
					if !image.Pt(px, py).In(sourceBounds) { continue }
					weight := (1-fx)*(1-fy)
					if ox == 1 { weight = fx*(1-fy) }
					if oy == 1 {
						if ox == 0 { weight = (1-fx)*fy } else { weight = fx*fy }
					}
					si := src.PixOffset(px, py)
					for ch := 0; ch < 4; ch++ { sums[ch] += float64(src.Pix[si+ch])*weight }
				}
			}
			di := dst.PixOffset(x, y)
			for ch := 0; ch < 4; ch++ { dst.Pix[di+ch] = filterByte(sums[ch]) }
			for ch := 0; ch < 3; ch++ { if dst.Pix[di+ch] > dst.Pix[di+3] { dst.Pix[di+ch] = dst.Pix[di+3] } }
		}
	}
}

// filterByte converts a floating-point filter channel to its byte representation.
// Treat NaN as transparent/zero and infinities as saturated endpoints so malformed
// intermediate arithmetic cannot produce architecture-dependent byte values.
func filterByte(v float64) uint8 {
	if math.IsNaN(v) || v <= 0 {
		return 0
	}
	if math.IsInf(v, 1) || v >= 255 {
		return 255
	}
	return uint8(math.Round(v))
}
// blendSeparableChannel implements the separable blend functions from
// Compositing and Blending Level 1. Inputs and output are unpremultiplied
// channel values normalized to [0,1].
func blendSeparableChannel(backdrop, source float64, mode string) float64 {
	var result float64
	switch mode {
	case "color-dodge":
		if backdrop == 0 { result = 0 } else if source == 1 { result = 1 } else { result = math.Min(1, backdrop/(1-source)) }
	case "color-burn":
		if backdrop == 1 { result = 1 } else if source == 0 { result = 0 } else { result = 1-math.Min(1, (1-backdrop)/source) }
	case "hard-light":
		if source <= 0.5 { result = 2*backdrop*source } else { result = 1-(1-backdrop)*(1-(2*source-1)) }
	case "overlay":
		if backdrop <= 0.5 { result = 2*backdrop*source } else { result = 1-(1-source)*(1-(2*backdrop-1)) }
	case "soft-light":
		if source <= 0.5 {
			result = backdrop-(1-2*source)*backdrop*(1-backdrop)
		} else {
			d := math.Sqrt(backdrop)
			if backdrop <= 0.25 { d = ((16*backdrop-12)*backdrop+4)*backdrop }
			result = backdrop+(2*source-1)*(d-backdrop)
		}
	case "difference":
		result = math.Abs(backdrop-source)
	case "exclusion":
		result = backdrop+source-2*backdrop*source
	default:
		result = source
	}
	return math.Max(0, math.Min(1, result))
}

// blendNonSeparableColor implements the hue, saturation, color, and
// luminosity blend modes using the W3C ClipColor/SetLum/SetSat definitions.
// All colors are unpremultiplied RGB triples normalized to [0,1].
func blendNonSeparableColor(backdrop, source [3]float64, mode string) [3]float64 {
	var result [3]float64
	switch mode {
	case "hue":
		result = setLumBlendColor(setSatBlendColor(source, satBlendColor(backdrop)), lumBlendColor(backdrop))
	case "saturation":
		result = setLumBlendColor(setSatBlendColor(backdrop, satBlendColor(source)), lumBlendColor(backdrop))
	case "color":
		result = setLumBlendColor(source, lumBlendColor(backdrop))
	case "luminosity":
		result = setLumBlendColor(backdrop, lumBlendColor(source))
	default:
		return source
	}
	for i := range result {
		result[i] = math.Max(0, math.Min(1, result[i]))
	}
	return result
}

func lumBlendColor(c [3]float64) float64 {
	return 0.3*c[0] + 0.59*c[1] + 0.11*c[2]
}

func satBlendColor(c [3]float64) float64 {
	minimum, maximum := c[0], c[0]
	for i := 1; i < 3; i++ {
		minimum = math.Min(minimum, c[i])
		maximum = math.Max(maximum, c[i])
	}
	return maximum - minimum
}

func clipBlendColor(c [3]float64) [3]float64 {
	l := lumBlendColor(c)
	minimum, maximum := c[0], c[0]
	for i := 1; i < 3; i++ {
		minimum = math.Min(minimum, c[i])
		maximum = math.Max(maximum, c[i])
	}
	if minimum < 0 && l != minimum {
		for i := range c {
			c[i] = l + (c[i]-l)*l/(l-minimum)
		}
	}
	if maximum > 1 && maximum != l {
		for i := range c {
			c[i] = l + (c[i]-l)*(1-l)/(maximum-l)
		}
	}
	return c
}

func setLumBlendColor(c [3]float64, luminosity float64) [3]float64 {
	delta := luminosity - lumBlendColor(c)
	for i := range c {
		c[i] += delta
	}
	return clipBlendColor(c)
}

func setSatBlendColor(c [3]float64, saturation float64) [3]float64 {
	// Sort channel indices by value while retaining their original positions.
	indices := [3]int{0, 1, 2}
	for i := 0; i < 2; i++ {
		for j := i + 1; j < 3; j++ {
			if c[indices[i]] > c[indices[j]] {
				indices[i], indices[j] = indices[j], indices[i]
			}
		}
	}
	minimum, middle, maximum := indices[0], indices[1], indices[2]
	var result [3]float64
	if c[maximum] > c[minimum] {
		result[middle] = (c[middle]-c[minimum])*saturation/(c[maximum]-c[minimum])
		result[maximum] = saturation
	}
	return result
}

func isNonSeparableBlendMode(mode string) bool {
	return mode == "hue" || mode == "saturation" || mode == "color" || mode == "luminosity"
}

func blendFilterSurfaces(dst, a, b *image.RGBA, mode string) {
	bounds := dst.Bounds()
	aBounds, bBounds := a.Bounds(), b.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var ap, bp [4]uint8 // Pixels outside either input are transparent.
			if image.Pt(x, y).In(aBounds) { i := a.PixOffset(x, y); copy(ap[:], a.Pix[i:i+4]) }
			if image.Pt(x, y).In(bBounds) { i := b.PixOffset(x, y); copy(bp[:], b.Pix[i:i+4]) }
			di := dst.PixOffset(x, y)
			aa, ba := float64(ap[3])/255, float64(bp[3])/255
			for ch := 0; ch < 3; ch++ {
				as, bd := float64(ap[ch])/255, float64(bp[ch])/255
				var mixed float64
				switch mode {
				case "multiply": mixed = as*bd + as*(1-ba) + bd*(1-aa)
				case "screen": mixed = as*ba + bd*aa - as*bd + as*(1-ba) + bd*(1-aa)
				case "darken": mixed = math.Min(as*ba, bd*aa) + as*(1-ba) + bd*(1-aa)
				case "lighten": mixed = math.Max(as*ba, bd*aa) + as*(1-ba) + bd*(1-aa)
				case "color-dodge", "color-burn", "hard-light", "soft-light", "difference", "exclusion", "overlay":
					cs, cb := 0.0, 0.0
					if aa > 0 { cs = as / aa }
					if ba > 0 { cb = bd / ba }
					mixed = as*(1-ba) + bd*(1-aa) + aa*ba*blendSeparableChannel(cb, cs, mode)
				case "hue", "saturation", "color", "luminosity":
					var sourceColor, backdropColor [3]float64
					for i := 0; i < 3; i++ {
						if aa > 0 { sourceColor[i] = float64(ap[i])/255/aa }
						if ba > 0 { backdropColor[i] = float64(bp[i])/255/ba }
					}
					mixedColor := blendNonSeparableColor(backdropColor, sourceColor, mode)
					mixed = as*(1-ba) + bd*(1-aa) + aa*ba*mixedColor[ch]
				default: mixed = as + bd*(1-aa)
				}
				dst.Pix[di+ch] = filterByte(mixed*255)
			}
			dst.Pix[di+3] = filterByte((aa+ba-aa*ba)*255)
			alpha := dst.Pix[di+3]
			for ch := 0; ch < 3; ch++ {
				if dst.Pix[di+ch] > alpha {
					dst.Pix[di+ch] = alpha
				}
			}
		}
	}
}

// blendFilterSurfacesNoComposite applies the blend mixing step without
// the Source Over compositing step. The source alpha is retained because the
// result is the source image with its color blended in place.
func blendFilterSurfacesNoComposite(dst, a, b *image.RGBA, mode string) {
	bounds := dst.Bounds()
	aBounds, bBounds := a.Bounds(), b.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var ap, bp [4]uint8
			if image.Pt(x, y).In(aBounds) {
				i := a.PixOffset(x, y)
				copy(ap[:], a.Pix[i:i+4])
			}
			if image.Pt(x, y).In(bBounds) {
				i := b.PixOffset(x, y)
				copy(bp[:], b.Pix[i:i+4])
			}
			di := dst.PixOffset(x, y)
			aa, ba := float64(ap[3])/255, float64(bp[3])/255
			dst.Pix[di+3] = ap[3]
			if aa == 0 {
				dst.Pix[di] = 0
				dst.Pix[di+1] = 0
				dst.Pix[di+2] = 0
				continue
			}
			for ch := 0; ch < 3; ch++ {
				cs := float64(ap[ch]) / 255 / aa
				cb := 0.0
				if ba > 0 {
					cb = float64(bp[ch]) / 255 / ba
				}
				mixed := cs
				if ba > 0 {
					var blended float64
					switch mode {
					case "multiply":
						blended = cs * cb
					case "screen":
						blended = cs + cb - cs*cb
					case "darken":
						blended = math.Min(cs, cb)
					case "lighten":
						blended = math.Max(cs, cb)
					case "color-dodge", "color-burn", "hard-light", "soft-light", "difference", "exclusion", "overlay":
						blended = blendSeparableChannel(cb, cs, mode)
					case "hue", "saturation", "color", "luminosity":
						var sourceColor, backdropColor [3]float64
						for i := 0; i < 3; i++ {
							if aa > 0 { sourceColor[i] = float64(ap[i])/255/aa }
							if ba > 0 { backdropColor[i] = float64(bp[i])/255/ba }
						}
						blended = blendNonSeparableColor(backdropColor, sourceColor, mode)[ch]
					default:
						blended = cs
					}
					mixed = (1-ba)*cs + ba*blended
				}
				dst.Pix[di+ch] = filterByte(mixed * aa * 255)
			}
		}
	}
}

func compositeFilterSurfaces(dst, a, b *image.RGBA, op string, k [4]float64) {
	bounds := dst.Bounds()
	aBounds, bBounds := a.Bounds(), b.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var ap, bp [4]uint8
			if image.Pt(x, y).In(aBounds) { i := a.PixOffset(x, y); copy(ap[:], a.Pix[i:i+4]) }
			if image.Pt(x, y).In(bBounds) { i := b.PixOffset(x, y); copy(bp[:], b.Pix[i:i+4]) }
			di := dst.PixOffset(x, y)
			sa, da := float64(ap[3])/255, float64(bp[3])/255
			fa, fb := 1.0, 1.0-sa
			switch op {
			case "in": fa, fb = da, 0
			case "out": fa, fb = 1-da, 0
			case "atop": fa, fb = da, 1-sa
			case "xor": fa, fb = 1-da, 1-sa
			case "lighter": fa, fb = 1, 1
			}
			for ch := 0; ch < 4; ch++ {
				s, d := float64(ap[ch])/255, float64(bp[ch])/255
				var value float64
				if op == "arithmetic" { value = k[0]*s*d + k[1]*s + k[2]*d + k[3] } else { value = fa*s + fb*d }
				dst.Pix[di+ch] = filterByte(value*255)
			}
			// The arithmetic operator is component-wise and clamps each
			// RGBA result channel independently. Porter-Duff operators operate
			// on premultiplied colors and retain the RGB <= alpha invariant.
			if op != "arithmetic" {
				alpha := dst.Pix[di+3]
				for ch := 0; ch < 3; ch++ {
					if dst.Pix[di+ch] > alpha {
						dst.Pix[di+ch] = alpha
					}
				}
			}
		}
	}
}

func mergeFilterSurface(dst, src *image.RGBA) {
	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			si, di := src.PixOffset(x, y), dst.PixOffset(x, y)
			sa := float64(src.Pix[si+3])/255
			inv := 1-sa
			for ch := 0; ch < 3; ch++ { dst.Pix[di+ch] = filterByte(float64(src.Pix[si+ch]) + float64(dst.Pix[di+ch])*inv) }
			dst.Pix[di+3] = filterByte(float64(src.Pix[si+3]) + float64(dst.Pix[di+3])*inv)
		}
	}
}


// filterColorInterpolation resolves the inherited color-interpolation-filters
// setting. SVG defaults filter primitives to linearRGB.
func filterColorInterpolation(primitive, filter *svgNode, inherited ...string) (string, error) {
	for _, node := range []*svgNode{primitive, filter} {
		if node == nil { continue }
		value := strings.TrimSpace(nodeProperty(node, "color-interpolation-filters"))
		if value == "" || strings.EqualFold(value, "inherit") || strings.EqualFold(value, "unset") { continue }
		switch strings.ToLower(value) {
		case "initial":
			return "linearRGB", nil
		case "linearrgb", "auto":
			// "auto" permits the user agent to choose either supported
			// interpolation space. Choose linearRGB for deterministic output.
			return "linearRGB", nil
		case "srgb":
			return "sRGB", nil
		default:
			return "", fmt.Errorf("unsupported SVG color-interpolation-filters value %q", value)
		}
	}
	if len(inherited) > 0 {
		value := strings.TrimSpace(inherited[0])
		if value != "" && !strings.EqualFold(value, "inherit") && !strings.EqualFold(value, "unset") {
			switch strings.ToLower(value) {
			case "initial", "linearrgb", "auto":
				return "linearRGB", nil
			case "srgb":
				return "sRGB", nil
			default:
				return "", fmt.Errorf("unsupported SVG color-interpolation-filters value %q", value)
			}
		}
	}
	return "linearRGB", nil
}

func srgbToLinear(value float64) float64 {
	if value <= 0.04045 { return value / 12.92 }
	return math.Pow((value+0.055)/1.055, 2.4)
}

func linearToSRGB(value float64) float64 {
	if value <= 0.0031308 { return value * 12.92 }
	return 1.055*math.Pow(value, 1.0/2.4) - 0.055
}

// convertFilterSurfaceColorSpace converts premultiplied RGBA channels between
// encoded sRGB and linear-light RGB without changing alpha.
func convertFilterSurfaceColorSpace(dst, src *image.RGBA, toLinear bool) {
	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			si, di := src.PixOffset(x, y), dst.PixOffset(x, y)
			alpha := float64(src.Pix[si+3]) / 255
			if alpha == 0 {
				// When unpremultiplying a zero-alpha sample, its stored
				// premultiplied component is retained as the unassociated
				// component. This matters for feComposite arithmetic, which
				// can produce nonzero RGB with zero alpha and feed it to a
				// later primitive.
				for channel := 0; channel < 3; channel++ {
					value := float64(src.Pix[si+channel]) / 255
					var converted float64
					if toLinear { converted = srgbToLinear(value) } else { converted = linearToSRGB(value) }
					dst.Pix[di+channel] = filterByte(converted * 255)
				}
				dst.Pix[di+3] = 0
				continue
			}
			for channel := 0; channel < 3; channel++ {
				// Arithmetic feComposite may produce a component greater than
				// alpha. Preserve that component through the transfer function:
				// clamping the unassociated value to 1 or the result to alpha
				// would silently change the component-wise arithmetic result.
				straight := math.Max(0, float64(src.Pix[si+channel])/255/alpha)
				var converted float64
				if toLinear { converted = srgbToLinear(straight) } else { converted = linearToSRGB(straight) }
				dst.Pix[di+channel] = filterByte(converted * alpha * 255)
			}
			dst.Pix[di+3] = src.Pix[si+3]
		}
	}
}


// filterPrimitiveSecondaryInputBounds returns the required secondary input
// rectangle for primitives with a second input. The displacement map is
// sampled at each output pixel without spatial filtering, so its map input
// needs exactly the requested output rectangle.
func filterPrimitiveSecondaryInputBounds(primitive *svgNode, output image.Rectangle) (image.Rectangle, bool, error) {
	if primitive == nil {
		return image.Rectangle{}, false, fmt.Errorf("nil SVG filter primitive")
	}
	if output.Empty() {
		return image.Rectangle{}, true, nil
	}
	switch primitive.name {
	case "feDisplacementMap":
		return output, true, nil
	default:
		return image.Rectangle{}, false, nil
	}
}

// filterPrimitiveRequiredInputBounds computes a conservative device-space
// rectangle for the primary input needed by a requested output rectangle.
// For feDisplacementMap the secondary map input is the output rectangle
// itself; filterPrimitiveSecondaryInputBounds reports that dependency.
// Callers must retain the full filter region when ok is false. Returned
// rectangles are not clipped to source, primitive, or filter regions.
func filterPrimitiveRequiredInputBounds(primitive *svgNode, output image.Rectangle, transform matrix) (image.Rectangle, bool, error) {
	if primitive == nil {
		return image.Rectangle{}, false, fmt.Errorf("nil SVG filter primitive")
	}
	if output.Empty() {
		return image.Rectangle{}, true, nil
	}
	expand := func(x, y float64) (image.Rectangle, bool) {
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) || x < 0 || y < 0 {
			return image.Rectangle{}, false
		}
		minX, minY := math.Floor(float64(output.Min.X)-x), math.Floor(float64(output.Min.Y)-y)
		maxX, maxY := math.Ceil(float64(output.Max.X)+x), math.Ceil(float64(output.Max.Y)+y)
		if !finiteMatrixValue(minX) || !finiteMatrixValue(minY) || !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) ||
			minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true
	}
	switch primitive.name {
	case "feOffset":
		dx, err := parseFilterNumber(primitive.attrs["dx"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		dy, err := parseFilterNumber(primitive.attrs["dy"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		if math.Abs(dx) > 1e9 || math.Abs(dy) > 1e9 { return image.Rectangle{}, false, fmt.Errorf("SVG filter offset exceeds analysis limit") }
		deviceX, deviceY := transform.a*dx+transform.c*dy, transform.b*dx+transform.d*dy
		if !finiteMatrixValue(deviceX) || !finiteMatrixValue(deviceY) { return image.Rectangle{}, false, fmt.Errorf("non-finite SVG filter offset") }
		minX, minY := math.Floor(float64(output.Min.X)-deviceX), math.Floor(float64(output.Min.Y)-deviceY)
		maxX, maxY := math.Ceil(float64(output.Max.X)-deviceX), math.Ceil(float64(output.Max.Y)-deviceY)
		if minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false, nil
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true, nil
	case "feGaussianBlur":
		sx, sy, err := parseFilterDeviation(primitive.attrs["stdDeviation"])
		if err != nil { return image.Rectangle{}, false, err }
		if sx > 64 || sy > 64 { return image.Rectangle{}, false, fmt.Errorf("SVG filter blur deviation exceeds limit") }
		// gaussianKernel uses ceil(3*sigma) taps on each side.
		rx, ry := math.Ceil(3*sx), math.Ceil(3*sy)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feMorphology":
		rx, ry, err := parseFilterDeviation(primitive.attrs["radius"])
		if err != nil { return image.Rectangle{}, false, err }
		if rx > 32 || ry > 32 { return image.Rectangle{}, false, fmt.Errorf("SVG filter morphology radius exceeds limit") }
		// The implementation rounds fractional radii upward before applying
		// its rectangular neighborhood, so ceil is the safe support radius.
		rx, ry = math.Ceil(rx), math.Ceil(ry)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feConvolveMatrix":
		_, columns, rows, _, _, targetX, targetY, edgeMode, _, err := parseConvolveMatrix(primitive)
		if err != nil { return image.Rectangle{}, false, err }
		if edgeMode != "none" {
			// wrap and duplicate can read from the opposite/far edge of the
			// entire input surface, so they have no local finite dependency.
			return image.Rectangle{}, false, nil
		}
		unitX, unitY, _, err := parseConvolveKernelUnitLength(primitive)
		if err != nil { return image.Rectangle{}, false, err }
		stepXX, stepXY := transform.a*unitX, transform.b*unitX
		stepYX, stepYY := transform.c*unitY, transform.d*unitY
		minX, maxX, minY, maxY := 0.0, 0.0, 0.0, 0.0
		for _, kx := range []int{0, columns-1} {
			for _, ky := range []int{0, rows-1} {
				dx := float64(kx-targetX)*stepXX + float64(ky-targetY)*stepYX
				dy := float64(kx-targetX)*stepXY + float64(ky-targetY)*stepYY
				if !finiteMatrixValue(dx) || !finiteMatrixValue(dy) { return image.Rectangle{}, false, nil }
				minX, maxX = math.Min(minX, dx), math.Max(maxX, dx)
				minY, maxY = math.Min(minY, dy), math.Max(maxY, dy)
			}
		}
		// Kernel samples use bilinear interpolation when kernelUnitLength
		// produces fractional positions. One extra source pixel on each
		// side safely covers that interpolation footprint.
		return expand(math.Max(math.Abs(minX), math.Abs(maxX))+1,
			math.Max(math.Abs(minY), math.Abs(maxY))+1)
	case "feDisplacementMap":
		// Geometry depends on scale only. Channel selectors are validated by
		// filter execution; parseDisplacementMap's viewport-relative safety
		// limit must not be evaluated against this possibly tiny output rect.
		scale, err := parseFilterNumber(primitive.attrs["scale"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		// Channel values are in [0,255], so displacement is bounded by
		// +/- scale/2. Bilinear source sampling needs a one-pixel fringe.
		radius := math.Ceil(math.Abs(scale)/2) + 1
		return expand(radius, radius)
	case "feDropShadow":
		dx, err := parseFilterNumber(primitive.attrs["dx"], 2)
		if err != nil { return image.Rectangle{}, false, err }
		dy, err := parseFilterNumber(primitive.attrs["dy"], 2)
		if err != nil { return image.Rectangle{}, false, err }
		sx, sy, err := parseFilterDeviation(primitive.attrs["stdDeviation"])
		if err != nil { return image.Rectangle{}, false, err }
		if sx > 64 || sy > 64 { return image.Rectangle{}, false, fmt.Errorf("SVG drop shadow blur deviation exceeds limit") }
		if math.Abs(dx) > 1e9 || math.Abs(dy) > 1e9 { return image.Rectangle{}, false, fmt.Errorf("SVG drop shadow offset exceeds analysis limit") }
		deviceX, deviceY := transform.a*dx+transform.c*dy, transform.b*dx+transform.d*dy
		if !finiteMatrixValue(deviceX) || !finiteMatrixValue(deviceY) { return image.Rectangle{}, false, nil }
		rx, ry := math.Ceil(3*sx), math.Ceil(3*sy)
		blurX := math.Abs(transform.a)*rx + math.Abs(transform.c)*ry
		blurY := math.Abs(transform.b)*rx + math.Abs(transform.d)*ry
		minX := math.Floor(float64(output.Min.X)-deviceX-blurX)
		minY := math.Floor(float64(output.Min.Y)-deviceY-blurY)
		maxX := math.Ceil(float64(output.Max.X)-deviceX+blurX)
		maxY := math.Ceil(float64(output.Max.Y)-deviceY+blurY)
		limit := float64(int(^uint(0)>>1))
		if !finiteMatrixValue(minX) || !finiteMatrixValue(minY) || !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) ||
			minX < -limit || minY < -limit || maxX > limit || maxY > limit {
			return image.Rectangle{}, false, nil
		}
		shadowInput := image.Rect(int(minX), int(minY), int(maxX), int(maxY))
		// feDropShadow composites the original input over its generated
		// shadow, so both the direct input and the blurred/offset dependency
		// are required.
		return output.Union(shadowInput), true, nil
	default:
		// Multi-input, image-generating, and sampling primitives need
		// dependency-graph-aware analysis; do not guess a finite bound.
		return image.Rectangle{}, false, nil
	}
}

// rectangle for the primary input needed by a requested output rectangle.
// For feDisplacementMap the secondary map input is the output rectangle
// itself; filterPrimitiveSecondaryInputBounds reports that dependency.
// Callers must retain the full filter region when ok is false. Returned
// rectangles are not clipped to source, primitive, or filter regions.
func filterPrimitiveRequiredInputBounds(primitive *svgNode, output image.Rectangle, transform matrix) (image.Rectangle, bool, error) {
	if primitive == nil {
		return image.Rectangle{}, false, fmt.Errorf("nil SVG filter primitive")
	}
	if output.Empty() {
		return image.Rectangle{}, true, nil
	}
	expand := func(x, y float64) (image.Rectangle, bool) {
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) || x < 0 || y < 0 {
			return image.Rectangle{}, false
		}
		minX, minY := math.Floor(float64(output.Min.X)-x), math.Floor(float64(output.Min.Y)-y)
		maxX, maxY := math.Ceil(float64(output.Max.X)+x), math.Ceil(float64(output.Max.Y)+y)
		if !finiteMatrixValue(minX) || !finiteMatrixValue(minY) || !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) ||
			minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true
	}
	switch primitive.name {
	case "feOffset":
		dx, err := parseFilterNumber(primitive.attrs["dx"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		dy, err := parseFilterNumber(primitive.attrs["dy"], 0)
		if err != nil { return image.Rectangle{}, false, err }
		if math.Abs(dx) > 1e9 || math.Abs(dy) > 1e9 { return image.Rectangle{}, false, fmt.Errorf("SVG filter offset exceeds analysis limit") }
		deviceX, deviceY := transform.a*dx+transform.c*dy, transform.b*dx+transform.d*dy
		if !finiteMatrixValue(deviceX) || !finiteMatrixValue(deviceY) { return image.Rectangle{}, false, fmt.Errorf("non-finite SVG filter offset") }
		minX, minY := math.Floor(float64(output.Min.X)-deviceX), math.Floor(float64(output.Min.Y)-deviceY)
		maxX, maxY := math.Ceil(float64(output.Max.X)-deviceX), math.Ceil(float64(output.Max.Y)-deviceY)
		if minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false, nil
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true, nil
	case "feGaussianBlur":
		sx, sy, err := parseFilterDeviation(primitive.attrs["stdDeviation"])
		if err != nil { return image.Rectangle{}, false, err }
		if sx > 64 || sy > 64 { return image.Rectangle{}, false, fmt.Errorf("SVG filter blur deviation exceeds limit") }
		// gaussianKernel uses ceil(3*sigma) taps on each side.
		rx, ry := math.Ceil(3*sx), math.Ceil(3*sy)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feMorphology":
		rx, ry, err := parseFilterDeviation(primitive.attrs["radius"])
		if err != nil { return image.Rectangle{}, false, err }
		if rx > 32 || ry > 32 { return image.Rectangle{}, false, fmt.Errorf("SVG filter morphology radius exceeds limit") }
		// The implementation rounds fractional radii upward before applying
		// its rectangular neighborhood, so ceil is the safe support radius.
		rx, ry = math.Ceil(rx), math.Ceil(ry)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feConvolveMatrix":
		_, columns, rows, _, _, targetX, targetY, edgeMode, _, err := parseConvolveMatrix(primitive)
		if err != nil { return image.Rectangle{}, false, err }
		if edgeMode != "none" {
			// wrap and duplicate can read from the opposite/far edge of the
			// entire input surface, so they have no local finite dependency.
			return image.Rectangle{}, false, nil
		}
		unitX, unitY, _, err := parseConvolveKernelUnitLength(primitive)
		if err != nil { return image.Rectangle{}, false, err }
		stepXX, stepXY := transform.a*unitX, transform.b*unitX
		stepYX, stepYY := transform.c*unitY, transform.d*unitY
		minX, maxX, minY, maxY := 0.0, 0.0, 0.0, 0.0
		for _, kx := range []int{0, columns-1} {
			for _, ky := range []int{0, rows-1} {
				dx := float64(kx-targetX)*stepXX + float64(ky-targetY)*stepYX
				dy := float64(kx-targetX)*stepXY + float64(ky-targetY)*stepYY
				if !finiteMatrixValue(dx) || !finiteMatrixValue(dy) { return image.Rectangle{}, false, nil }
				minX, maxX = math.Min(minX, dx), math.Max(maxX, dx)
				minY, maxY = math.Min(minY, dy), math.Max(maxY, dy)
			}
		}
		// Kernel samples use bilinear interpolation when kernelUnitLength
		// produces fractional positions. One extra source pixel on each
		// side safely covers that interpolation footprint.
		return expand(math.Max(math.Abs(minX), math.Abs(maxX))+1,
			math.Max(math.Abs(minY), math.Abs(maxY))+1)
	case "feDisplacementMap":
		scale, _, _, err := parseDisplacementMap(primitive, output)
		if err != nil { return image.Rectangle{}, false, err }
		// Channel values are in [0,255], so displacement is bounded by
		// +/- scale/2. Bilinear source sampling needs a one-pixel fringe.
		radius := math.Ceil(math.Abs(scale)/2) + 1
		return expand(radius, radius)
	default:
		// Multi-input, image-generating, and sampling primitives need
		// dependency-graph-aware analysis; do not guess a finite bound.
		return image.Rectangle{}, false, nil
	}
}
