package svg2image

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"math"
	"math/big"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"
)

// parseSVGFilterCustomIdent decodes one CSS <custom-ident> using the CSS
// Syntax identifier escape rules. The returned value is the decoded, exact
// code-point sequence; no case folding or Unicode normalization is applied.
func parseSVGFilterCustomIdent(raw string) (string, bool) {
	if raw == "" || !utf8.ValidString(raw) {
		return "", false
	}
	var decoded strings.Builder
	for i := 0; i < len(raw); {
		if raw[i] != '\\' {
			r, size := utf8.DecodeRuneInString(raw[i:])
			if r == utf8.RuneError && size == 1 || r == '\n' || r == '\r' || r == '\f' {
				return "", false
			}
			if r < 0x80 && !(r == '-' || r == '_' || r >= '0' && r <= '9' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z') {
				return "", false
			}
			decoded.WriteRune(r)
			i += size
			continue
		}
		i++
		if i >= len(raw) || raw[i] == '\n' || raw[i] == '\r' || raw[i] == '\f' {
			return "", false
		}
		if isCSSHexDigit(raw[i]) {
			start := i
			for i < len(raw) && i-start < 6 && isCSSHexDigit(raw[i]) {
				i++
			}
			value, _ := strconv.ParseUint(raw[start:i], 16, 32)
			if i < len(raw) && isCSSWhitespace(raw[i]) {
				i++
			}
			r := rune(value)
			if value == 0 || r > utf8.MaxRune || r >= 0xD800 && r <= 0xDFFF {
				r = utf8.RuneError
			}
			decoded.WriteRune(r)
			continue
		}
		r, size := utf8.DecodeRuneInString(raw[i:])
		if r == utf8.RuneError && size == 1 {
			return "", false
		}
		decoded.WriteRune(r)
		i += size
	}
	value := decoded.String()
	if value == "" || isCSSReservedCustomIdent(value) {
		return "", false
	}
	// CSS Syntax validates the start sequence before consuming escapes.
	// A leading escape is valid even when it decodes to a digit or punctuation.
	if !cssStartsIdent(raw) {
		return "", false
	}
	return value, true
}

func cssStartsIdent(raw string) bool {
	if raw == "" {
		return false
	}
	first, firstSize := utf8.DecodeRuneInString(raw)
	if first == '\\' {
		return len(raw) > 1 && raw[1] != '\n' && raw[1] != '\r' && raw[1] != '\f'
	}
	if first == '-' {
		if len(raw) == firstSize {
			return false
		}
		rest := raw[firstSize:]
		second, _ := utf8.DecodeRuneInString(rest)
		if second == '-' {
			return true
		}
		if second == '\\' {
			return len(rest) > 1 && rest[1] != '\n' && rest[1] != '\r' && rest[1] != '\f'
		}
		return isCSSIdentStart(second)
	}
	return isCSSIdentStart(first)
}

func trimCSSWhitespace(value string) string {
	return strings.Trim(value, " \t\n\f\r")
}

func isCSSReservedCustomIdent(value string) bool {
	for _, reserved := range []string{"initial", "inherit", "unset", "revert", "revert-layer", "default"} {
		if cssASCIIEqualFold(value, reserved) {
			return true
		}
	}
	return false
}

func cssASCIIEqualFold(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		x, y := a[i], b[i]
		if x >= 'A' && x <= 'Z' {
			x += 'a' - 'A'
		}
		if y >= 'A' && y <= 'Z' {
			y += 'a' - 'A'
		}
		if x != y {
			return false
		}
	}
	return true
}

func isCSSHexDigit(b byte) bool {
	return b >= '0' && b <= '9' || b >= 'a' && b <= 'f' || b >= 'A' && b <= 'F'
}

func isCSSWhitespace(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r' || b == '\f'
}

func isCSSIdentStart(r rune) bool {
	return r == '_' || r >= 'A' && r <= 'Z' || r >= 'a' && r <= 'z' || r >= 0x80
}

// normalizeSVGFilterIdentifierAttributes applies CSS custom-ident parsing at
// the XML boundary so dependency planning, execution, and region tracking all
// consume the same decoded names.
func normalizeSVGFilterIdentifierAttributes(node *svgNode) {
	if node == nil || node.namespaceURI != "" && node.namespaceURI != svgNamespaceURI {
		return
	}
	switch node.name {
	case "feBlend", "feColorMatrix", "feComponentTransfer", "feComposite", "feConvolveMatrix",
		"feDiffuseLighting", "feDisplacementMap", "feDropShadow", "feFlood", "feGaussianBlur",
		"feImage", "feMerge", "feMergeNode", "feMorphology", "feOffset", "feSpecularLighting", "feTile", "feTurbulence":
	default:
		return
	}
	for _, key := range []string{"result", "in", "in2"} {
		raw, ok := node.attrs[key]
		if !ok || trimCSSWhitespace(raw) == "" {
			continue
		}
		value, valid := parseSVGFilterCustomIdent(trimCSSWhitespace(raw))
		if !valid {
			delete(node.attrs, key)
			continue
		}
		node.attrs[key] = filterIdentStorageValue(value)
	}
}

// filterIdentStorageValue protects valid identifier whitespace from legacy
// strings.TrimSpace calls in the Filter graph and renderer. The NUL-prefixed
// hexadecimal key is internal-only; CSS identifiers cannot contain U+0000.
func filterIdentStorageValue(value string) string {
	if strings.TrimSpace(value) == value {
		return value
	}
	return "\x00" + fmt.Sprintf("%x", value)
}

// resolveSVGFilterInheritance builds the effective Filter resource described by
// SVG 1.1 §15. filter attributes are inherited individually (the referencing
// Filter wins), while the first Filter in the href chain that defines filter
// primitive nodes supplies the complete primitive list. Primitive lists are
// never concatenated. The returned node is a shallow resource view; source
// nodes and their child nodes remain immutable.
func resolveSVGFilterInheritance(filter *svgNode, ids map[string]*svgNode) (*svgNode, error) {
	if filter == nil || filter.name != "filter" {
		return nil, fmt.Errorf("%w: invalid SVG Filter resource", ErrUnsupportedElement)
	}
	chain := make([]*svgNode, 0, 4)
	seen := make(map[string]bool)
	current := filter
	for depth := 0; ; depth++ {
		if depth >= maxSVGReferenceDepth {
			return nil, ErrDocumentTooComplex
		}
		chain = append(chain, current)
		href := filterImageHref(current.attrs)
		if href == "" {
			break
		}
		id := svgNodeLocalFragmentReference(current, href)
		if id == "" {
			return nil, fmt.Errorf("%w: invalid SVG Filter href %q", ErrUnsupportedElement, href)
		}
		if seen[id] {
			return nil, fmt.Errorf("cyclic SVG Filter href reference %q", href)
		}
		seen[id] = true
		target := ids[id]
		if target == nil || target.name != "filter" {
			return nil, fmt.Errorf("%w: unresolved SVG Filter href %q", ErrUnsupportedElement, href)
		}
		current = target
	}

	attrs := make(map[string]string)
	var primitives []*svgNode
	for i := len(chain) - 1; i >= 0; i-- {
		for key, value := range chain[i].attrs {
			if key == "href" || key == "xlink:href" {
				continue
			}
			attrs[key] = value
		}
	}
	for _, candidate := range chain {
		hasPrimitives := false
		for _, child := range candidate.children {
			if child != nil && !isSVGFilterInertChildElement(child.name) &&
				child.name != "animate" && child.name != "set" {
				hasPrimitives = true
				break
			}
		}
		if hasPrimitives {
			primitives = candidate.children
			break
		}
	}
	effective := *filter
	effective.attrs = attrs
	effective.children = primitives
	return &effective, nil
}

// filterImageHref applies SVG's href-over-xlink:href precedence. Attribute
// presence, not non-empty content, determines precedence: an explicitly
// empty href must not silently fall back to the deprecated XLink attribute.
func filterImageHref(attrs map[string]string) string {
	if href, ok := attrs["href"]; ok {
		return strings.TrimSpace(href)
	}
	return strings.TrimSpace(attrs["xlink:href"])
}

// svgFilterFeImageTargetIsNonRenderable reports fragment targets that define
// reusable resources or metadata rather than graphics to be painted by
// feImage. SVG permits an feImage fragment to identify a non-graphics
// element; that reference contributes a transparent image, not a render error.
func svgFilterFeImageTargetIsNonRenderable(target *svgNode) bool {
	if target == nil {
		return true
	}
	switch target.name {
	case "defs", "metadata", "title", "desc", "style", "script",
		"linearGradient", "radialGradient", "stop", "pattern", "clipPath",
		"mask", "marker", "filter", "cursor", "color-profile",
		"font", "font-face", "glyph", "missing-glyph", "hkern", "vkern",
		"view", "animate", "animateMotion", "animateTransform", "set":
		return true
	default:
		return svgFilterPrimitiveElement(target.name)
	}
}

// isSVGDataURI reports whether href uses the case-insensitive data URI scheme.
func isSVGDataURI(href string) bool {
	return len(href) >= len("data:") && strings.EqualFold(href[:len("data:")], "data:")
}

// isSVGFilterInertChildElement identifies filter content that a static
// renderer accepts but does not execute. Script elements are deliberately
// inert: rendering untrusted SVG must never evaluate embedded code.
func isSVGFilterInertChildElement(name string) bool {
	return isSVGDescriptiveElement(name) || name == "script"
}

// isSVGFilterAnimationChildElement accepts the animation content permitted
// inside transfer-function, merge-node, and light-source elements. A static
// renderer keeps these nodes inert rather than evaluating time-dependent animation.
func isSVGFilterAnimationChildElement(name string) bool {
	// SVG Filter Effects defines these nested positions for animate and set,
	// plus descriptive/script children. animateMotion and animateTransform
	// are not in the content models for feMergeNode, feFunc*, or light sources.
	// Accepted animation elements remain inert in this static renderer.
	switch name {
	case "animate", "set":
		return true
	default:
		return isSVGFilterInertChildElement(name)
	}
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
	SourceIndex    int
	InputName      string
	InputSlot      string
}

// svgFilterDependencyPlan resolves filter input references using the same
// execution-order rules as applySVGFilter: only already-produced result names
// resolve; forward/unresolved names fall back to the primitive's default
// input. It deliberately does not calculate pixel bounds or alter allocation.
// filterPrimitiveDisplayNone evaluates display with the filter element's
// computed custom-property environment. display itself is non-inherited, but
// var() references on a primitive may consume custom properties inherited from
// the filter resource and its ancestors.
func filterPrimitiveDisplayNone(primitive, filter *svgNode) bool {
	if primitive == nil {
		return true
	}
	// Most filter primitives have no display declaration. Avoid rebuilding
	// the filter resource's complete inherited style in that common case:
	// doing so needlessly resolves unrelated properties (including
	// color-interpolation-filters var()/revert-layer declarations) once per
	// primitive. A missing display declaration cannot compute to none.
	if _, declared := styleProperty(primitive, "display"); !declared {
		return false
	}
	// When display is declared, custom properties may be inherited from the
	// filter resource and its ancestors, so resolve against the full context.
	parentStyle := svgComputedStyleForNode(filter)
	return svgNodeDisplayNone(primitive, parentStyle)
}

// svgFilterOutputUsesScopedBackgroundInput reports whether the final effective
// primitive directly consumes BackgroundImage or BackgroundAlpha. Its output
// is sampled relative to the affine Background scope; filterRes restoration
// must not blend taps from outside that scope into an in-scope device pixel.
func svgFilterOutputUsesScopedBackgroundInput(filter *svgNode) bool {
	if filter == nil || filter.name != "filter" {
		return false
	}
	var last *svgNode
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" ||
			filterPrimitiveDisplayNone(primitive, filter) {
			continue
		}
		last = primitive
	}
	if last == nil {
		return false
	}
	return trimSVGWhitespace(last.attrs["in"]) == "BackgroundImage" ||
		trimSVGWhitespace(last.attrs["in2"]) == "BackgroundImage" ||
		trimSVGWhitespace(last.attrs["in"]) == "BackgroundAlpha" ||
		trimSVGWhitespace(last.attrs["in2"]) == "BackgroundAlpha"
}

func svgFilterDependencyPlan(filter *svgNode) ([]svgFilterDependency, error) {
	if filter == nil || filter.name != "filter" {
		return nil, fmt.Errorf("invalid SVG filter dependency graph")
	}
	resultProducer := make(map[string]int)
	dependencies := make([]svgFilterDependency, 0, len(filter.children)*2)
	previousPrimitive := -1
	resolve := func(consumer int, raw string, defaultPrevious bool, inputSlot string) {
		name := trimSVGWhitespace(raw)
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
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" || filterPrimitiveDisplayNone(primitive, filter) {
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
		if result := trimSVGWhitespace(primitive.attrs["result"]); result != "" {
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
// svgFilterPrimaryPrimitiveIndices returns the primitives reachable from the
// last effective primitive. Filter Effects Level 1 permits disconnected
// primitive trees; only the tree containing the final primitive is primary.
func svgFilterPrimaryPrimitiveIndices(filter *svgNode) (map[int]bool, error) {
	plan, err := svgFilterDependencyPlan(filter)
	if err != nil {
		return nil, err
	}
	count := 0
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" ||
			filterPrimitiveDisplayNone(primitive, filter) {
			continue
		}
		count++
	}
	primary := make(map[int]bool)
	if count == 0 {
		return primary, nil
	}
	primary[count-1] = true
	for changed := true; changed; {
		changed = false
		for _, dependency := range plan {
			if !primary[dependency.PrimitiveIndex] || dependency.SourceIndex < 0 || primary[dependency.SourceIndex] {
				continue
			}
			primary[dependency.SourceIndex] = true
			changed = true
		}
	}
	return primary, nil
}

func svgFilterRequiredPrimitiveDependencies(filter *svgNode, outputPrimitive int) ([]svgFilterDependency, error) {
	plan, err := svgFilterDependencyPlan(filter)
	if err != nil {
		return nil, err
	}
	primitiveCount := 0
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" || filterPrimitiveDisplayNone(primitive, filter) {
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
	if filter == nil || outputPrimitive < 0 || output.Empty() {
		return nil, false, fmt.Errorf("invalid SVG filter output region")
	}
	primitives := make([]*svgNode, 0, len(filter.children))
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" || filterPrimitiveDisplayNone(primitive, filter) {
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
			if dependency.PrimitiveIndex != consumer {
				continue
			}
			var input image.Rectangle
			var ok bool
			switch {
			case primitive.name == "feTile",
				primitive.name == "feGaussianBlur" && strings.TrimSpace(primitive.attrs["edgeMode"]) == "wrap":
				// These primitives can read the complete producer/filter region;
				// this lightweight helper has no resolved region map, so request
				// the conservative caller fallback instead of underestimating it.
				return nil, false, nil
			case dependency.InputSlot == "merge", primitive.name == "feBlend", primitive.name == "feComposite":
				input, ok = requested, true
			case dependency.InputSlot == "in2" && primitive.name == "feDisplacementMap":
				input, ok, err = filterPrimitiveSecondaryInputBounds(primitive, requested)
				if err != nil {
					return nil, false, err
				}
			default:
				input, ok, err = filterPrimitiveRequiredInputBounds(primitive, requested, transform)
				if err != nil {
					return nil, false, err
				}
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

// svgFilterRequiredPrimitiveInputRegionsClipped composes filter-region and
// primitive-subregion clipping with reverse input-region propagation. The
// caller supplies defaultRegion as the already-resolved default subregion
// derived from this primitive's inputs (see filterPrimitiveInputRegion).
// This remains analysis-only; it does not allocate or crop renderer surfaces.
func svgFilterRequiredPrimitiveInputRegionsClipped(viewport, requested image.Rectangle, target, filter *svgNode, outputPrimitive int, transform matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64, budgets ...*temporarySurfaceBudget) (map[int]image.Rectangle, bool, error) {
	var budget *temporarySurfaceBudget
	if len(budgets) > 0 {
		budget = budgets[0]
	}
	if filter == nil {
		return nil, false, fmt.Errorf("SVG filter region analysis requires a filter node")
	}
	if outputPrimitive < 0 {
		return nil, false, fmt.Errorf("invalid SVG filter output primitive index")
	}
	primitives := make([]*svgNode, 0, len(filter.children))
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" || filterPrimitiveDisplayNone(primitive, filter) {
			continue
		}
		primitives = append(primitives, primitive)
	}
	if outputPrimitive >= len(primitives) {
		return nil, false, fmt.Errorf("invalid SVG filter output primitive index")
	}
	filterRegion, err := svgFilterRegion(viewport, target, filter, transform, ids, viewportWidth, viewportHeight, budget)
	if err != nil {
		return nil, false, err
	}
	// Resolve every primitive's output region in execution order. This mirrors
	// applySVGFilter's currentRegion/resultRegions bookkeeping, so named,
	// multi-input, and merge defaults are based on the actual producer regions.
	primitiveRegions := make(map[int]image.Rectangle)
	namedRegions := make(map[string]image.Rectangle)
	currentRegion := filterRegion
	index := 0
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" || filterPrimitiveDisplayNone(primitive, filter) {
			continue
		}
		defaultRegion := filterPrimitiveInputRegion(primitive, currentRegion, filterRegion, namedRegions)
		resolved, regionErr := svgFilterPrimitiveRegion(viewport, filterRegion, defaultRegion, target, filter, primitive, transform, ids, viewportWidth, viewportHeight, budget)
		if regionErr != nil {
			return nil, false, regionErr
		}
		primitiveRegions[index] = resolved
		currentRegion = resolved
		if name := trimSVGWhitespace(primitive.attrs["result"]); name != "" {
			namedRegions[name] = resolved
		}
		index++
	}
	clippedOutput := requested.Intersect(primitiveRegions[outputPrimitive]).Intersect(filterRegion).Intersect(viewport)
	if clippedOutput.Empty() {
		return map[int]image.Rectangle{outputPrimitive: image.Rectangle{}}, true, nil
	}
	// Primitive length attributes (stdDeviation, kernelUnitLength, radius,
	// dx/dy, scale, surfaceScale's kernel support) are expressed in the
	// filter's primitiveUnits coordinate system. Forward execution composes
	// that transform with the target/user-space matrix; reverse dependency
	// planning must use the same effective matrix or it will under- or
	// over-estimate the required source footprint.
	primitiveTransform := transform
	if target != nil {
		unitBudget := budget
		if unitBudget == nil && (viewportWidth > 0 || viewportHeight > 0) {
			// Primitive-unit transforms resolve transform-box:view-box against
			// the active viewport. The planner receives viewport dimensions
			// separately from the optional execution budget, so synthesize a
			// minimal viewport context when no budget was supplied.
			unitBudget = &temporarySurfaceBudget{viewportWidth: viewportWidth, viewportHeight: viewportHeight}
		}
		unitTransform, unitErr := convolvePrimitiveUnitMatrix(target, filter, transform, ids, unitBudget)
		if unitErr != nil {
			return nil, false, unitErr
		}
		primitiveTransform = unitTransform
	}
	return svgFilterRequiredPrimitiveInputRegionsWithSubregionsAndTransform(filter, outputPrimitive, clippedOutput, primitiveTransform, filterRegion, primitiveRegions)
}

// filterCompleteInputDependencyRegion returns the complete image domain
// that a non-local sampling primitive may read. Built-in inputs use the filter
// region; produced inputs use the producer's resolved primitive subregion.
func filterCompleteInputDependencyRegion(sourceIndex int, filterRegion image.Rectangle, primitiveRegions map[int]image.Rectangle) (image.Rectangle, bool) {
	if sourceIndex < 0 {
		return filterRegion, true
	}
	region, ok := primitiveRegions[sourceIndex]
	return region, ok
}

// svgFilterRequiredPrimitiveInputRegionsWithSubregions propagates requested
// regions backwards and clips each produced intermediate input to that
// producer's resolved primitive subregion. Built-in inputs remain bounded by
// the filter region. Unsupported primitive geometry still requests fallback.
func svgFilterRequiredPrimitiveInputRegionsWithSubregions(filter *svgNode, outputPrimitive int, output image.Rectangle, transform matrix, filterRegion image.Rectangle, primitiveRegions map[int]image.Rectangle) (map[int]image.Rectangle, bool, error) {
	return svgFilterRequiredPrimitiveInputRegionsWithSubregionsAndTransform(filter, outputPrimitive, output, transform, filterRegion, primitiveRegions)
}

// svgFilterRequiredPrimitiveInputRegionsWithSubregionsAndTransform is the
// implementation behind svgFilterRequiredPrimitiveInputRegionsWithSubregions.
// transform is the effective primitiveUnits-to-device matrix used to project
// primitive length attributes (kernelUnitLength, stdDeviation, dx/dy, scale,
// lighting kernel support) into device space.
func svgFilterRequiredPrimitiveInputRegionsWithSubregionsAndTransform(filter *svgNode, outputPrimitive int, output image.Rectangle, transform matrix, filterRegion image.Rectangle, primitiveRegions map[int]image.Rectangle) (map[int]image.Rectangle, bool, error) {
	plan, err := svgFilterDependencyPlan(filter)
	if err != nil {
		return nil, false, err
	}
	if outputPrimitive < 0 || output.Empty() {
		return nil, false, fmt.Errorf("invalid SVG filter output region")
	}
	primitives := make([]*svgNode, 0, len(filter.children))
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" || filterPrimitiveDisplayNone(primitive, filter) {
			continue
		}
		primitives = append(primitives, primitive)
	}
	if outputPrimitive >= len(primitives) {
		return nil, false, fmt.Errorf("invalid SVG filter output primitive index")
	}
	required := map[int]image.Rectangle{outputPrimitive: output.Intersect(primitiveRegions[outputPrimitive])}
	for consumer := outputPrimitive; consumer >= 0; consumer-- {
		requested, needed := required[consumer]
		if !needed {
			continue
		}
		primitive := primitives[consumer]
		for _, dependency := range plan {
			if dependency.PrimitiveIndex != consumer {
				continue
			}
			var input image.Rectangle
			var ok bool
			switch {
			case dependency.InputSlot == "merge":
				input, ok = requested, true
			case primitive.name == "feTile" ||
				(primitive.name == "feGaussianBlur" && strings.TrimSpace(primitive.attrs["edgeMode"]) == "wrap"):
				// These primitives can sample outside the requested output
				// footprint. Preserve the complete resolved input domain before
				// clipping it to the producer's primitive subregion below.
				input, ok = filterCompleteInputDependencyRegion(dependency.SourceIndex, filterRegion, primitiveRegions)
			case primitive.name == "feConvolveMatrix":
				_, columns, _, _, _, _, _, edgeMode, _, parseErr := parseConvolveMatrix(primitive)
				if parseErr != nil {
					return nil, false, parseErr
				}
				if columns == 0 {
					input, ok = requested, true
				} else if edgeMode == "wrap" {
					input, ok = filterCompleteInputDependencyRegion(dependency.SourceIndex, filterRegion, primitiveRegions)
				} else {
					input, ok, err = filterPrimitiveRequiredInputBounds(primitive, requested, transform)
					if err != nil {
						return nil, false, err
					}
				}
			case primitive.name == "feDisplacementMap" && dependency.InputSlot != "in2":
				input, ok, err = filterPrimitiveRequiredInputBounds(primitive, requested, transform)
				if err != nil {
					return nil, false, err
				}
			case dependency.InputSlot == "in2":
				if primitive.name == "feDisplacementMap" {
					input, ok, err = filterPrimitiveSecondaryInputBounds(primitive, requested)
					if err != nil {
						return nil, false, err
					}
				} else if primitive.name == "feBlend" || primitive.name == "feComposite" {
					input, ok = requested, true
				}
			case primitive.name == "feBlend" || primitive.name == "feComposite":
				input, ok = requested, true
			default:
				input, ok, err = filterPrimitiveRequiredInputBounds(primitive, requested, transform)
				if err != nil {
					return nil, false, err
				}
			}
			if !ok {
				return nil, false, nil
			}
			if dependency.SourceIndex >= 0 {
				producerRegion, exists := primitiveRegions[dependency.SourceIndex]
				if !exists {
					return nil, false, nil
				}
				input = input.Intersect(producerRegion)
			} else {
				input = input.Intersect(filterRegion)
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

// validateSVGFilterInitialNamedInputs rejects an explicit name that cannot
// resolve when the first reachable primitive executes. Later unknown names and
// forward references retain the renderer's established CURRENT fallback.
func validateSVGFilterInitialNamedInputs(filter *svgNode, primary map[int]bool) error {
	if filter == nil {
		return fmt.Errorf("invalid SVG filter input graph")
	}
	var active []*svgNode
	for _, primitive := range filter.children {
		if primitive == nil || primitive.name == "title" || primitive.name == "desc" ||
			primitive.name == "metadata" || filterPrimitiveDisplayNone(primitive, filter) {
			continue
		}
		active = append(active, primitive)
	}
	first := -1
	for index := range active {
		if primary[index] {
			first = index
			break
		}
	}
	if first < 0 {
		return nil
	}
	for _, raw := range filterPrimitiveInputValues(active[first]) {
		name := trimSVGWhitespace(raw)
		if name == "" {
			continue
		}
		switch name {
		case "SourceGraphic", "SourceAlpha", "BackgroundImage", "BackgroundAlpha", "FillPaint", "StrokePaint":
			continue
		}
		// A result produced later is a forward reference. Existing execution
		// semantics intentionally treat it as the current/default input.
		forward := false
		for _, later := range active[first+1:] {
			if trimSVGWhitespace(later.attrs["result"]) == name {
				forward = true
				break
			}
		}
		if !forward {
			return fmt.Errorf("unresolved SVG filter input %q", name)
		}
	}
	return nil
}

// svgFilterSourceGraphicIsBackdropStable reports whether rendering the
// target into SourceGraphic is guaranteed not to publish pixels into the
// active enable-background canvas. Simple leaf geometry with literal paints
// has no nested rendering transaction, so its BackgroundImage input can
// safely borrow the already-captured surface instead of allocating a second
// full-size snapshot. Be conservative for containers, references, and paint
// servers: those paths may render nested content that advances the backdrop.
func svgFilterSourceGraphicIsBackdropStable(n *svgNode) bool {
	if n == nil || len(n.children) != 0 {
		return false
	}
	switch n.name {
	case "rect", "circle", "ellipse", "line", "path", "polygon", "polyline":
	default:
		return false
	}
	for _, property := range []string{
		"fill", "stroke", "clip-path", "mask",
		"marker-start", "marker-mid", "marker-end",
	} {
		value := strings.TrimSpace(nodeProperty(n, property))
		if strings.Contains(strings.ToLower(value), "url(") {
			return false
		}
	}
	return true
}

func filterNeedsSourceGraphic(filter *svgNode) bool {
	primary, err := svgFilterPrimaryPrimitiveIndices(filter)
	if err != nil {
		// Preserve the conservative allocation behavior if dependency analysis
		// cannot classify a graph; structural validation will report the error.
		return true
	}
	first := true
	primitiveIndex := 0
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" ||
			filterPrimitiveDisplayNone(primitive, filter) {
			continue
		}
		if !primary[primitiveIndex] {
			primitiveIndex++
			continue
		}
		primitiveIndex++
		inputs := filterPrimitiveInputValues(primitive)
		if (primitive.name == "feBlend" || primitive.name == "feComposite" || primitive.name == "feDisplacementMap") && trimSVGWhitespace(primitive.attrs["in2"]) == "" {
			// Missing required in2 is invalid. Keep SourceGraphic allocated
			// conservatively so validation can report the malformed primitive
			// without first failing because its source surface was not materialized.
			return true
		}
		if first {
			first = false
			if (primitive.name == "feBlend" || primitive.name == "feComposite" || primitive.name == "feDisplacementMap") && len(inputs) > 1 {
				// An omitted or unresolved first-primitive input falls back to
				// SourceGraphic. A later result name is a forward reference and
				// has the same fallback semantics.
				input := trimSVGWhitespace(inputs[1])
				if input == "" || (input != "SourceGraphic" && input != "SourceAlpha" && input != "BackgroundImage" && input != "BackgroundAlpha" && input != "FillPaint" && input != "StrokePaint") {
					return true
				}
			}
			if primitive.name == "feMerge" {
				// Each feMergeNode has its own default input. Any omitted or
				// unresolved node input on the first primitive uses SourceGraphic.
				for _, raw := range inputs {
					input := trimSVGWhitespace(raw)
					if input == "" || input == "SourceGraphic" || input == "SourceAlpha" ||
						(input != "BackgroundImage" && input != "BackgroundAlpha" && input != "FillPaint" && input != "StrokePaint") {
						return true
					}
				}
			} else if len(inputs) > 0 {
				input := trimSVGWhitespace(inputs[0])
				if input == "" || input == "SourceGraphic" || input == "SourceAlpha" ||
					(input != "BackgroundImage" && input != "BackgroundAlpha" && input != "FillPaint" && input != "StrokePaint") {
					return true
				}
			}
		}
		for _, raw := range inputs {
			input := trimSVGWhitespace(raw)
			if input == "SourceGraphic" || input == "SourceAlpha" {
				return true
			}
		}
	}
	return first
}

// svgFilterLastSourceGraphicUse returns the final primary primitive that reads
// SourceGraphic or SourceAlpha. The first effective primitive is a fallback
// consumer when an omitted/forward input resolves to the initial CURRENT value.
func svgFilterLastSourceGraphicUse(filter *svgNode, primary map[int]bool, needsSource bool) int {
	plan, err := svgFilterDependencyPlan(filter)
	if err != nil {
		return -1
	}
	last := -1
	for _, dependency := range plan {
		if !primary[dependency.PrimitiveIndex] {
			continue
		}
		if dependency.InputName == "SourceGraphic" || dependency.InputName == "SourceAlpha" {
			if dependency.PrimitiveIndex > last {
				last = dependency.PrimitiveIndex
			}
		}
	}
	if last >= 0 || !needsSource {
		return last
	}
	index := 0
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" ||
			filterPrimitiveDisplayNone(primitive, filter) {
			continue
		}
		if primary[index] {
			return index
		}
		index++
	}
	return -1
}

// allocateSVGFilterInvocationAuxiliarySurface reserves scratch storage in
// the invocation's raster coordinate space and registers it with the
// primitive-local release stack. This keeps temporary color-conversion and
// multi-pass surfaces dimensionally aligned with CURRENT when raster execution
// is enabled, while retaining the shared render-wide pixel budget.
func allocateSVGFilterInvocationAuxiliarySurface(invocation *svgFilterRasterInvocation, releases *[]func()) (*image.RGBA, func(), error) {
	if invocation == nil || invocation.closed || invocation.budget == nil {
		return nil, nil, fmt.Errorf("invalid SVG filter invocation auxiliary allocation")
	}
	if releases == nil {
		return nil, nil, fmt.Errorf("nil SVG filter auxiliary release stack")
	}
	surface, release, err := invocation.allocateSurface()
	if err != nil {
		return nil, nil, err
	}
	*releases = append(*releases, release)
	return surface, release, nil
}

func allocateFilterPrimitiveAuxiliarySurface(budget *temporarySurfaceBudget, bounds image.Rectangle, releases *[]func()) (*image.RGBA, func(), error) {
	if budget == nil {
		return nil, nil, fmt.Errorf("nil SVG filter surface budget")
	}
	if releases == nil {
		return nil, nil, fmt.Errorf("nil SVG filter auxiliary release stack")
	}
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

// validateSVGFilterComponentTransferStructure validates only the nested
// content model. It deliberately does not parse transfer-function parameters,
// which are irrelevant when the primitive belongs to a disconnected tree.
func validateSVGFilterComponentTransferStructure(primitive *svgNode) error {
	allowed := map[string]bool{"feFuncR": true, "feFuncG": true, "feFuncB": true, "feFuncA": true}
	for _, child := range primitive.children {
		if isSVGFilterInertChildElement(child.name) {
			continue
		}
		if !allowed[child.name] {
			return fmt.Errorf("%w: component transfer child %s", ErrUnsupportedElement, child.name)
		}
		for _, nested := range child.children {
			if !isSVGFilterAnimationChildElement(nested.name) {
				return fmt.Errorf("%w: SVG %s child %s", ErrUnsupportedElement, child.name, nested.name)
			}
		}
	}
	return nil
}

// validateSVGFilterLightingStructure checks the light-source content model
// without parsing numeric attributes or computed lighting styles.
func validateSVGFilterLightingStructure(primitive *svgNode) error {
	lightCount := 0
	for _, child := range primitive.children {
		switch child.name {
		case "title", "desc", "metadata", "script":
			continue
		case "feDistantLight", "fePointLight", "feSpotLight":
			lightCount++
			if lightCount > 1 {
				return fmt.Errorf("SVG lighting primitive must contain exactly one light source")
			}
			for _, nested := range child.children {
				if !isSVGFilterAnimationChildElement(nested.name) {
					return fmt.Errorf("SVG light source %s must not contain child %s", child.name, nested.name)
				}
			}
		default:
			return fmt.Errorf("%w: SVG lighting child %s", ErrUnsupportedElement, child.name)
		}
	}
	if lightCount != 1 {
		return fmt.Errorf("SVG lighting primitive requires exactly one light source")
	}
	return nil
}

// compositeSVGFilterDeviceSurface composites a device-space filter result
// into the destination. The optional clip predicate receives device pixel
// centers; raster-space callers must first resample into a device-space
// surface rather than passing a raster surface here.
// compositeSVGFilterRasterSurface restores a completed filterRes raster to
// a caller-owned device-space scratch surface, then applies the ordinary
// device compositor. Keeping scratch ownership with the caller lets the
// renderer account for this surface in its temporary-pixel budget.
func compositeSVGFilterRasterSurface(dst, raster, deviceScratch *image.RGBA, context svgFilterSurfaceContext, region image.Rectangle, primitiveRegion floatBounds, opacity float64, clip func(float64, float64) bool, opaqueOutput bool, backgroundFrame *backgroundContext, replaceBackdropOptions ...bool) error {
	// Older direct callers predate explicit backdrop replacement. Their prior
	// behavior is preserved by defaulting the optional flag to false.
	if len(replaceBackdropOptions) > 1 {
		return fmt.Errorf("SVG filter raster compositor accepts at most one backdrop replacement option")
	}
	replaceBackdrop := len(replaceBackdropOptions) == 1 && replaceBackdropOptions[0]
	if dst == nil || raster == nil || deviceScratch == nil {
		return fmt.Errorf("nil SVG filter raster compositor surface")
	}
	if dst.Bounds() != context.deviceBounds || deviceScratch.Bounds() != context.deviceBounds ||
		raster.Bounds() != context.rasterBounds() {
		return fmt.Errorf("SVG filter raster compositor bounds mismatch")
	}
	// Background scope limits the captured BackgroundImage input, not the
	// filter primitive's output. Restore the completed raster using only the
	// primitive subregion; reapplying Background scope here would discard valid
	// output taps and renormalize the reconstruction at transformed boundaries.
	if err := resampleFilterSurfaceToDeviceWithinFloatRegion(deviceScratch, raster, context.rasterSpace, primitiveRegion, backgroundFrame); err != nil {
		return err
	}
	if os.Getenv("GO_SVG_BACKGROUND_TRACE") != "" {
		point := image.Pt(4, 1)
		var restored color.RGBA
		if point.In(deviceScratch.Bounds()) {
			restored = deviceScratch.RGBAAt(point.X, point.Y)
		}
		fmt.Fprintf(os.Stderr, "[background-output] device=%v restored=%#v rasterBounds=%v primitiveRegion=%+v\n",
			point, restored, raster.Bounds(), primitiveRegion)
	}
	if opaqueOutput {
		// Diffuse Lighting is defined to produce an opaque result. Restoring a
		// filterRes raster uses bilinear interpolation at the primitive edge;
		// that interpolation can dilute alpha with transparent samples outside
		// the primitive subregion. Preserve opacity for every covered sample.
		for y := deviceScratch.Bounds().Min.Y; y < deviceScratch.Bounds().Max.Y; y++ {
			for x := deviceScratch.Bounds().Min.X; x < deviceScratch.Bounds().Max.X; x++ {
				offset := deviceScratch.PixOffset(x, y)
				if alpha := deviceScratch.Pix[offset+3]; alpha != 0 {
					for channel := 0; channel < 3; channel++ {
						deviceScratch.Pix[offset+channel] = uint8(min(255, uint32(deviceScratch.Pix[offset+channel])*255/uint32(alpha)))
					}
					deviceScratch.Pix[offset+3] = 255
				}
			}
		}
	}
	compositeSVGFilterDeviceSurface(dst, deviceScratch, region.Intersect(context.deviceBounds), opacity, clip, replaceBackdrop)
	return nil
}

func compositeSVGFilterDeviceSurface(dst, current *image.RGBA, region image.Rectangle, opacity float64, clip func(float64, float64) bool, replaceBackdropOptions ...bool) {
	// Preserve the original five-argument helper form; backdrop replacement
	// is opt-in and defaults to false when omitted.
	if len(replaceBackdropOptions) > 1 {
		return
	}
	replaceBackdrop := len(replaceBackdropOptions) == 1 && replaceBackdropOptions[0]
	if dst == nil || current == nil || opacity <= 0 {
		return
	}
	opacity = math.Min(1, opacity)
	region = region.Intersect(dst.Bounds()).Intersect(current.Bounds())
	if os.Getenv("GO_SVG_PATTERN_TRACE_ID") != "" {
		for _, point := range []image.Point{{0, 0}, {1, 1}, {2, 2}, {6, 2}, {2, 6}, {6, 6}} {
			var before, output color.RGBA
			if point.In(dst.Bounds()) {
				before = dst.RGBAAt(point.X, point.Y)
			}
			if point.In(current.Bounds()) {
				output = current.RGBAAt(point.X, point.Y)
			}
			fmt.Fprintf(os.Stderr, "[pattern-trace] composite-enter point=%v dstBounds=%v currentBounds=%v dst=%#v output=%#v region=%v opacity=%g replaceBackdrop=%t\n", point, dst.Bounds(), current.Bounds(), before, output, region, opacity, replaceBackdrop)
		}
	}
	for y := region.Min.Y; y < region.Max.Y; y++ {
		for x := region.Min.X; x < region.Max.X; x++ {
			if clip != nil && !clip(float64(x)+0.5, float64(y)+0.5) {
				continue
			}
			if replaceBackdrop && opacity >= 1 {
				di := dst.PixOffset(x, y)
				dst.Pix[di], dst.Pix[di+1], dst.Pix[di+2], dst.Pix[di+3] = 0, 0, 0, 0
			}
			i := current.PixOffset(x, y)
			a := current.Pix[i+3]
			// Filter primitives may retain component-wise arithmetic values
			// outside the premultiplied RGB<=alpha range. The device surface is
			// ordinary premultiplied RGBA: transparent pixels contribute nothing,
			// and unassociated output channels are bounded to [0,1] below.
			if a == 0 {
				continue
			}
			// The filter surface already stores premultiplied channels. Avoid
			// unpremultiplying to NRGBA and premultiplying again: integer division
			// in that round trip can discard a channel unit even at opacity 1.
			// Arithmetic primitives may exceed RGB<=A, so clamp before applying
			// opacity to preserve the final device-surface normalization contract.
			blend(dst, x, y, color.RGBA{
				R: uint8(math.Round(float64(min(current.Pix[i], a)) * opacity)),
				G: uint8(math.Round(float64(min(current.Pix[i+1], a)) * opacity)),
				B: uint8(math.Round(float64(min(current.Pix[i+2], a)) * opacity)),
				A: uint8(math.Round(float64(a) * opacity)),
			})
		}
	}
	if os.Getenv("GO_SVG_PATTERN_TRACE_ID") != "" {
		for _, point := range []image.Point{{0, 0}, {1, 1}, {2, 2}, {6, 2}, {2, 6}, {6, 6}} {
			var after color.RGBA
			if point.In(dst.Bounds()) {
				after = dst.RGBAAt(point.X, point.Y)
			}
			fmt.Fprintf(os.Stderr, "[pattern-trace] composite-exit point=%v dst=%#v\n", point, after)
		}
	}
}

// validateFilterSourceSubtree checks renderable descendants before filter
// geometry can short-circuit an empty target. A malformed synthetic SVG node
// must not become silently successful merely because its geometry contributes
// no bounds. Resource definitions and unselected switch branches are not part
// of the SourceGraphic rendering tree.
func validateFilterSourceSubtree(n *svgNode, parent svgStyle, budget *temporarySurfaceBudget) error {
	if n == nil || n.foreignNamespace || (n.namespaceURI != "" && n.namespaceURI != svgNamespaceURI) {
		return nil
	}
	if svgNodeDisplayNone(n, parent) {
		return nil
	}
	if n.name == "foreignObject" {
		if n.namespaceURI != svgNamespaceURI {
			return ErrUnsupportedElement
		}
		// XHTML descendants are handled by the foreignObject layout engine;
		// they are not ordinary SVG SourceGraphic children.
		return nil
	}
	switch n.name {
	case "defs", "symbol", "clipPath", "filter", "linearGradient",
		"radialGradient", "pattern", "mask", "marker",
		"title", "desc", "metadata", "style":
		return nil
	}
	style := styleForWithBudget(n, parent, budget)
	children := n.children
	if n.name == "switch" {
		children = nil
		var preferredLanguages []string
		if budget != nil {
			preferredLanguages = budget.preferredLanguages
		}
		for _, candidate := range n.children {
			if !conditionalProcessingMatches(candidate, preferredLanguages) {
				continue
			}
			children = []*svgNode{candidate}
			break
		}
	}
	for _, child := range children {
		if err := validateFilterSourceSubtree(child, style, budget); err != nil {
			return err
		}
	}
	return nil
}

// svgPatternSubtreeHasActiveLocalUse reports whether rendered Pattern content
// enters another local-reference scope through a <use>. It mirrors the
// rendering-tree exclusions that matter to this preflight: display:none,
// conditional processing, the selected <switch> branch, and non-rendered
// resource containers must not create a false structural-depth failure.
func svgPatternSubtreeHasActiveLocalUse(pattern *svgNode, ids map[string]*svgNode, useStack map[string]bool, budget *temporarySurfaceBudget) bool {
	if pattern == nil || pattern.name != "pattern" {
		return false
	}
	var preferred []string
	if budget != nil {
		preferred = budget.preferredLanguages
	}
	var visit func(*svgNode) bool
	visit = func(node *svgNode) bool {
		if node == nil || !conditionalProcessingMatches(node, preferred) {
			return false
		}
		parentStyle := svgComputedStyleForNode(node.parent)
		if svgNodeDisplayNone(node, parentStyle) {
			return false
		}
		switch node.name {
		case "defs", "symbol", "clipPath", "filter", "linearGradient", "radialGradient",
			"pattern", "mask", "marker", "title", "desc", "metadata", "style", "script":
			return false
		}
		if node.name == "use" {
			href, ok := node.attrs["href"]
			if !ok {
				href = node.attrs["xlink:href"]
			}
			id := svgNodeLocalFragmentReference(node, href)
			if id != "" && !useStack[id] && ids[id] != nil {
				return true
			}
		}
		if node.name == "switch" {
			// SVG switch selects the first child whose conditional-processing
			// attributes match. A selected display:none child still wins; do
			// not incorrectly inspect a later, unselected alternative.
			for _, child := range node.children {
				if conditionalProcessingMatches(child, preferred) {
					return visit(child)
				}
			}
			return false
		}
		for _, child := range node.children {
			if visit(child) {
				return true
			}
		}
		return false
	}
	for _, child := range pattern.children {
		if visit(child) {
			return true
		}
	}
	return false
}

// svgFilterSourceCanRenderDirectly reports whether rendering SourceGraphic in
// the invocation raster can preserve the active Background coordinate plane.
// A live enable-background:new owner stores device-space surfaces, and a
// descendant may create another such owner while rendering the source tree;
// either case must retain the device-raster fallback until Background capture
// has an explicit raster-space implementation.
func svgFilterSourceCanRenderDirectly(n *svgNode, budget *temporarySurfaceBudget) bool {
	if budget != nil && budget.background != nil {
		return false
	}
	var visit func(*svgNode) bool
	visit = func(node *svgNode) bool {
		if node == nil {
			return true
		}
		if raw, declared := styleProperty(node, "enable-background"); declared {
			value, err := parseEnableBackground(raw)
			if err != nil || value.mode == enableBackgroundNew {
				return false
			}
		}
		// A nested filter establishes its own filterRes/device coordinate
		// context. Rendering the outer SourceGraphic directly into the outer
		// filter raster would make the nested invocation mistake those raster
		// coordinates for device pixels. Referenced graphics (<use>) and
		// embedded images can introduce such effects outside this subtree, so
		// keep them on the established device-space path as well.
		if node.name == "use" || node.name == "image" {
			return false
		}
		if raw := strings.TrimSpace(nodeProperty(node, "filter")); raw != "" &&
			!strings.EqualFold(raw, "none") &&
			!strings.EqualFold(raw, "initial") &&
			!strings.EqualFold(raw, "unset") &&
			!strings.EqualFold(raw, "revert") &&
			!strings.EqualFold(raw, "revert-layer") {
			return false
		}
		for _, child := range node.children {
			if !visit(child) {
				return false
			}
		}
		return true
	}
	return visit(n)
}

func applySVGFilter(dst *image.RGBA, n *svgNode, parent svgStyle, m matrix, gradients map[string]*svgGradient, patterns map[string]*svgPattern, ids map[string]*svgNode, useStack, clipStack map[string]bool, budget *temporarySurfaceBudget, ref string, sourceParentTransforms ...matrix) error {
	// Temporary Pattern Background diagnostic: when a Pattern ID is selected,
	// report the inherited rendering context at every Filter invocation. This
	// distinguishes lost style context from unavailable backdrop snapshots.
	if traceID := strings.TrimSpace(os.Getenv("GO_SVG_PATTERN_TRACE_ID")); traceID != "" {
		var frame *backgroundContext
		if budget != nil {
			frame = budget.background
		}
		frameAvailable, frameGeneration := false, uint64(0)
		if frame != nil {
			frameAvailable, frameGeneration = frame.available, frame.generation
		}
		fmt.Fprintf(os.Stderr, "[pattern-trace] filter-entry trace=%s node=%s nodeID=%s filter=%s patternContext=%t sampleTransformSet=%t sampleTransform=%+v frame=%p available=%t generation=%d dst=%v\n",
			traceID, n.name, n.attrs["id"], ref, parent.patternContentContext,
			parent.paintUserSampleTransformSet, parent.paintUserSampleTransform,
			frame, frameAvailable, frameGeneration, dst.Bounds())
	}
	filter := ids[ref]
	if filter == nil || filter.name != "filter" {
		return fmt.Errorf("%w: filter reference", ErrUnsupportedElement)
	}
	var inheritErr error
	filter, inheritErr = resolveSVGFilterInheritance(filter, ids)
	if inheritErr != nil {
		return inheritErr
	}
	filterResX, filterResY, hasFilterRes, filterResErr := parseSVGFilterRes(filter.attrs["filterRes"])
	if filterResErr != nil {
		return filterResErr
	}
	// SVG 1.1 defines zero filterRes dimensions as disabling the referencing
	// element. Positive dimensions select the invocation-owned intermediate
	// raster constructed after the filter region has been resolved.
	if hasFilterRes && (filterResX == 0 || filterResY == 0) {
		return nil
	}
	// A Filter is a referenced resource root, so its own conditional-processing
	// attributes do not disable the referencing graphics element. Filter
	// primitives are independently conditional; build a shallow filtered view
	// so validation, dependency analysis, and execution all see the same graph.
	activeFilter := *filter
	activeFilter.children = make([]*svgNode, 0, len(filter.children))
	for _, primitive := range filter.children {
		// Filter Effects Level 1 permits descriptive elements, filter
		// primitives, animate, script, and set at the filter resource root.
		// This renderer is static: root animation and script nodes are retained
		// as accepted source content but omitted from the primitive execution
		// graph, and scripts are never evaluated.
		if primitive != nil && (isSVGDescriptiveElement(primitive.name) ||
			primitive.name == "animate" || primitive.name == "set" || primitive.name == "script") {
			continue
		}
		if svgFilterPrimitiveElement(primitive.name) &&
			!conditionalProcessingMatches(primitive, budget.preferredLanguages) {
			continue
		}
		if primitive != nil && (primitive.name == "feMerge" || primitive.name == "feComponentTransfer" ||
			primitive.name == "feDiffuseLighting" || primitive.name == "feSpecularLighting") {
			activePrimitive := *primitive
			activePrimitive.children = make([]*svgNode, 0, len(primitive.children))
			for _, child := range primitive.children {
				conditionalChild := child != nil && (child.name == "feMergeNode" ||
					child.name == "feFuncR" || child.name == "feFuncG" ||
					child.name == "feFuncB" || child.name == "feFuncA" ||
					child.name == "feDistantLight" || child.name == "fePointLight" ||
					child.name == "feSpotLight")
				if conditionalChild && !conditionalProcessingMatches(child, budget.preferredLanguages) {
					continue
				}
				activePrimitive.children = append(activePrimitive.children, child)
			}
			activeFilter.children = append(activeFilter.children, &activePrimitive)
			continue
		}
		activeFilter.children = append(activeFilter.children, primitive)
	}
	filter = &activeFilter
	inheritedInterpolation := inheritedSVGStyleForNode(filter.parent).colorInterpolationFilters
	if budget.filterStack == nil {
		budget.filterStack = make(map[string]bool)
	}
	if budget.filterStack[ref] {
		return fmt.Errorf("cyclic SVG filter reference %q", ref)
	}
	if activeSVGReferenceDepth(useStack, clipStack, budget) >= maxSVGReferenceDepth {
		return ErrDocumentTooComplex
	}
	leaveFilterReference := enterSVGReferenceStackWithBudget(budget.filterStack, ref, budget)
	defer leaveFilterReference()
	// A filter allocates its invocation raster before it renders SourceGraphic.
	// SourceGraphic can itself enter a referenced paint server (notably a
	// contextual Pattern). At the shared-depth boundary, do not let that
	// prerequisite raster allocation fail first and mask the structural
	// ErrDocumentTooComplex that the nested Pattern edge must produce.
	activeDepth := activeSVGReferenceDepth(useStack, clipStack, budget)
	if activeDepth >= maxSVGReferenceDepth {
		return ErrDocumentTooComplex
	}
	// The filter owns one reference frame now. At max-1, a contextual Pattern
	// can still be entered, but a <use> inside that Pattern would be the
	// first forbidden frame. Detect that continuation before allocateSource()
	// reserves the filter raster and masks the structural error.
	if activeDepth == maxSVGReferenceDepth-1 {
		for _, property := range []string{"fill", "stroke"} {
			paintRef := svgNodeCSSURLReference(n, strings.TrimSpace(nodeProperty(n, property)))
			if target := ids[paintRef]; paintRef != "" && svgPatternSubtreeHasActiveLocalUse(target, ids, useStack, budget) {
				return ErrDocumentTooComplex
			}
		}
	}
	filterMatrix := m
	viewportWidth, viewportHeight := budget.viewportWidth, budget.viewportHeight
	nestedViewportClip := false
	clipTransform := identity()
	clipX, clipY, clipWidth, clipHeight := 0.0, 0.0, 0.0, 0.0
	legacyClipBounds := floatBounds{}
	legacyClipPresent := false
	legacyClipFontSize := 16.0
	legacyClipInverse := affineInverse{}
	legacyClipTransform := identity()
	legacyClipInverseOK := false
	if n.name == "svg" {
		parentWidth, parentHeight := viewportWidth, viewportHeight
		if parentWidth <= 0 || parentHeight <= 0 {
			parentWidth, parentHeight = nestedSVGParentViewportSize(m, dst.Bounds())
		}
		physicalWidth, physicalHeight := nestedSVGViewportSizeInParent(n, parentWidth, parentHeight, parent.fontSize, rootComputedFontSize(n))
		viewportWidth, viewportHeight = physicalWidth, physicalHeight
		clipWidth, clipHeight = physicalWidth, physicalHeight
		clipX, clipY = nestedSVGViewportOrigin(n, parentWidth, parentHeight, parent.fontSize, rootComputedFontSize(n))
		_, _, _, _, _, viewBoxErr := parseViewBox(n.attrs["viewBox"])
		if viewBoxErr != nil {
			return viewBoxErr
		}
		// A nested SVG establishes a viewport even when only one (or neither)
		// dimension is explicit. Keep the filter-specialized path aligned with
		// ordinary rendering's computed overflow semantics: initial, unset,
		// auto, and invalid values resolve to visible rather than clipping.
		groupStyle := styleFor(n, parent)
		legacyClipFontSize = groupStyle.fontSize
		legacyClipBounds, legacyClipPresent = svg11ClipBounds(groupStyle.clip, n, physicalWidth, physicalHeight, groupStyle.fontSize)
		// The nested SVG's legacy clip and viewport overflow are post-filter
		// clipping effects. Keep the complete SourceGraphic while evaluating
		// primitives, then apply these clips to the final filter result.
		nestedViewportClip = physicalWidth > 0 && physicalHeight > 0 && nestedSVGViewportClipsOverflow(n)
		_, _, viewBoxWidth, viewBoxHeight, hasViewBox, viewBoxErr := parseViewBox(n.attrs["viewBox"])
		if viewBoxErr != nil {
			return viewBoxErr
		}
		if hasViewBox {
			viewportWidth, viewportHeight = viewBoxWidth, viewBoxHeight
		}
		// The filter-specialized nested-SVG path must use the same CSS
		// transform cascade and transform-box/origin resolution as ordinary
		// renderNode traversal. Reading only the XML transform attribute here
		// silently drops stylesheet transforms and applies the wrong viewport
		// origin before the post-filter overflow clip.
		groupStyle = styleForWithBudget(n, parent, budget)
		groupXHeight, styleErr := svgComputedFontXHeight(groupStyle, budget)
		if styleErr != nil {
			return styleErr
		}
		groupStyle.xHeight = groupXHeight
		viewBoxX, viewBoxY, viewBoxWidth, viewBoxHeight, hasViewBox, viewBoxErr := parseViewBox(n.attrs["viewBox"])
		if viewBoxErr != nil {
			return viewBoxErr
		}
		var transformViewBox floatBounds
		if hasViewBox {
			transformViewBox = floatBounds{minX: viewBoxX, minY: viewBoxY,
				maxX: viewBoxX + viewBoxWidth, maxY: viewBoxY + viewBoxHeight, valid: true}
		}
		localTransform, transformErr := nodeTransformWithContext(n, ids, useStack,
			parentWidth, parentHeight, groupStyle.fontSize, rootComputedFontSizeWithBudget(n, budget),
			budget, groupStyle, transformViewBox, hasViewBox)
		if transformErr != nil {
			return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr)
		}
		filterMatrix, transformErr = multiplyFiniteMatrices(filterMatrix, localTransform)
		if transformErr != nil {
			return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr)
		}
		clipTransform = m
		clipTransform, transformErr = multiplyFiniteMatrices(clipTransform, localTransform)
		if transformErr != nil {
			return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr)
		}
		if legacyClipPresent && legacyClipBounds.valid {
			userTransform, _, mapErr := nestedSVGViewportMatrix(n, clipTransform, physicalWidth, physicalHeight,
				parentWidth, parentHeight, legacyClipFontSize, rootComputedFontSize(n))
			if mapErr != nil {
				return mapErr
			}
			legacyClipTransform = userTransform
			legacyClipInverse, legacyClipInverseOK = newAffineInverse(userTransform)
		}
		var visible bool
		filterMatrix, visible, transformErr = nestedSVGViewportMatrix(n, filterMatrix, physicalWidth, physicalHeight, parentWidth, parentHeight, parent.fontSize, rootComputedFontSize(n))
		if transformErr != nil {
			return transformErr
		}
		if !visible {
			return nil
		}
	}
	// Resolve the primary tree before semantic preflight. Content-model checks
	// still cover every child, but parameter parsing and resource validation
	// should not make disconnected, non-primary trees observable.
	primaryPrimitives, primaryErr := svgFilterPrimaryPrimitiveIndices(filter)
	if primaryErr != nil {
		return primaryErr
	}
	primitiveIndex := 0
	// Reject unsupported primitive elements even when the computed filter
	// region is empty; clipping must not make invalid filter content succeed.
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" {
			continue
		}
		// Structured containers validate their own child element grammar
		// below; simple primitives accept only descriptive and inert script
		// children. Animation timelines are not evaluated by this renderer.
		structured := primitive.name == "feMerge" || primitive.name == "feComponentTransfer" ||
			primitive.name == "feDiffuseLighting" || primitive.name == "feSpecularLighting"
		for _, child := range primitive.children {
			if isSVGFilterInertChildElement(child.name) || primitive.name == "feImage" && child.name == "animateTransform" {
				continue
			}
			if structured {
				continue
			}
			if isSVGFilterAnimationChildElement(child.name) {
				continue
			}
			return fmt.Errorf("%w: filter primitive %s child %s", ErrUnsupportedElement, primitive.name, child.name)
		}
		switch primitive.name {
		case "title", "desc", "metadata", "feGaussianBlur", "feColorMatrix", "feComponentTransfer",
			"feImage", "feTile", "feDisplacementMap", "feDropShadow", "feTurbulence",
			"feConvolveMatrix", "feMorphology", "feOffset", "feFlood", "feBlend",
			"feComposite", "feMerge", "feDiffuseLighting", "feSpecularLighting":
		default:
			return fmt.Errorf("%w: filter primitive %s", ErrUnsupportedElement, primitive.name)
		}
		if filterPrimitiveDisplayNone(primitive, filter) {
			continue
		}
		isPrimary := primaryPrimitives[primitiveIndex]
		primitiveIndex++
		// Keep structured-container content-model validation active for every
		// tree; skip evaluation-specific parsing for disconnected trees.
		structuredPrimitive := primitive.name == "feMerge" || primitive.name == "feComponentTransfer" ||
			primitive.name == "feDiffuseLighting" || primitive.name == "feSpecularLighting"
		if !isPrimary && !structuredPrimitive {
			continue
		}
		// Validate nested primitive structure before an empty region can skip
		// execution-time checks.
		switch primitive.name {
		case "feDiffuseLighting", "feSpecularLighting":
			if !isPrimary {
				if err := validateSVGFilterLightingStructure(primitive); err != nil {
					return err
				}
				break
			}
			if _, err := parseSVGFilterLighting(primitive); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feGaussianBlur":
			if _, _, err := parseFilterDeviationAttribute(primitive, "stdDeviation"); err != nil {
				return err
			}
			if primitive.name == "feGaussianBlur" {
				edgeMode, enumErr := parseFilterEnumAttribute(primitive, "edgeMode", "none")
				if enumErr != nil {
					return enumErr
				}
				if edgeMode != "duplicate" && edgeMode != "wrap" && edgeMode != "none" &&
					!(edgeMode == "mirror" && budget.svgVersion != SVGVersion11) {
					return fmt.Errorf("unsupported SVG feGaussianBlur edgeMode %q for SVG version", edgeMode)
				}
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feColorMatrix":
			mode, enumErr := parseFilterEnumAttribute(primitive, "type", "matrix")
			if enumErr != nil {
				return enumErr
			}
			valuesRaw, valuesSpecified := primitive.attrs["values"]
			if _, err := parseColorMatrixValuesWithPresence(mode, valuesRaw, valuesSpecified); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feDisplacementMap":
			if trimSVGWhitespace(primitive.attrs["in2"]) == "" {
				return fmt.Errorf("SVG feDisplacementMap requires in2")
			}
			if _, _, _, err := parseDisplacementMap(primitive, dst.Bounds()); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feConvolveMatrix":
			_, columns, _, _, _, _, _, _, _, err := parseConvolveMatrix(primitive, budget.svgVersion)
			if err != nil {
				return err
			}
			if columns != 0 {
				if _, _, _, err := parseConvolveKernelUnitLength(primitive); err != nil {
					return err
				}
			}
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
			if !isPrimary {
				if err := validateSVGFilterComponentTransferStructure(primitive); err != nil {
					return err
				}
				break
			}
			if _, err := parseComponentTransfer(primitive); err != nil {
				return err
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feFlood":
			// flood-color and flood-opacity are CSS properties. Their invalid
			// declarations are resolved by the CSS cascade to the applicable
			// fallback/initial value; they do not invalidate the filter graph.
			_, _ = computedSVGFilterFloodOpacity(primitive)
		case "feBlend":
			if trimSVGWhitespace(primitive.attrs["in2"]) == "" {
				return fmt.Errorf("SVG feBlend requires in2")
			}
			mode, err := parseFilterEnumAttribute(primitive, "mode", "normal")
			if err != nil {
				return err
			}
			if mode != "normal" && mode != "multiply" && mode != "screen" && mode != "darken" && mode != "lighten" &&
				mode != "color-dodge" && mode != "color-burn" && mode != "hard-light" && mode != "soft-light" &&
				mode != "difference" && mode != "exclusion" && mode != "overlay" &&
				mode != "hue" && mode != "saturation" && mode != "color" && mode != "luminosity" {
				return fmt.Errorf("unsupported SVG feBlend mode %q", mode)
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feComposite":
			if trimSVGWhitespace(primitive.attrs["in2"]) == "" {
				return fmt.Errorf("SVG feComposite requires in2")
			}
			operator, enumErr := parseFilterEnumAttribute(primitive, "operator", "over")
			if enumErr != nil {
				return enumErr
			}
			if operator != "over" && operator != "in" && operator != "out" && operator != "atop" && operator != "xor" && operator != "lighter" && operator != "arithmetic" {
				return fmt.Errorf("unsupported SVG feComposite operator %q", operator)
			}
			if operator == "arithmetic" {
				for _, key := range []string{"k1", "k2", "k3", "k4"} {
					_, err := parseCompositeCoefficientAttribute(primitive, key)
					if err != nil {
						return err
					}
				}
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feMorphology":
			rx, ry, err := parseFilterMorphologyRadiusAttribute(primitive, budget.svgVersion)
			if err != nil {
				return err
			}
			if rx > 0 && ry > 0 {
				primitiveUnitsTransform, unitErr := convolvePrimitiveUnitMatrix(n, filter, filterMatrix, ids, budget)
				if unitErr != nil {
					return unitErr
				}
				// Validate the primitive-space kernel here, but enforce the
				// raster-pixel work limit only after filterRes has been composed
				// into the execution matrix below. filterRes can either enlarge
				// or reduce the effective pixel radius.
				if _, _, extentErr := filterPrimitiveMorphologyExtents(primitiveUnitsTransform, rx, ry); extentErr != nil {
					return extentErr
				}
			}
			// Even when the radius disables the primitive, malformed operator
			// and color-interpolation values remain invalid attributes.
			operator, err := parseFilterEnumAttribute(primitive, "operator", "erode")
			if err != nil {
				return err
			}
			if operator != "erode" && operator != "dilate" {
				return fmt.Errorf("unsupported SVG feMorphology operator %q", operator)
			}
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feDropShadow":
			dx, err := parseFilterNumberAttribute(primitive, "dx", 2)
			if err != nil {
				return err
			}
			dy, err := parseFilterNumberAttribute(primitive, "dy", 2)
			if err != nil {
				return err
			}
			primitiveUnitsTransform, unitErr := convolvePrimitiveUnitMatrix(n, filter, filterMatrix, ids, budget)
			if unitErr != nil {
				return unitErr
			}
			deviceDX := primitiveUnitsTransform.a*dx + primitiveUnitsTransform.c*dy
			deviceDY := primitiveUnitsTransform.b*dx + primitiveUnitsTransform.d*dy
			if !finiteMatrixValue(deviceDX) || !finiteMatrixValue(deviceDY) ||
				math.Abs(deviceDX) > float64(dst.Bounds().Dx())*4 || math.Abs(deviceDY) > float64(dst.Bounds().Dy())*4 {
				return fmt.Errorf("SVG feDropShadow offset exceeds viewport limit")
			}
			sx, sy, err := parseFilterDeviationAttributeDefault(primitive, "stdDeviation", 2)
			if err != nil {
				return err
			}
			sx, sy, err = filterPrimitiveDeviceRadii(primitiveUnitsTransform, sx, sy, true)
			if err != nil {
				return err
			}
			if sx > 64 || sy > 64 {
				return fmt.Errorf("SVG feDropShadow blur deviation exceeds limit")
			}
			// The flood properties are CSS declarations: invalid values
			// fall back through the cascade and computed flood-opacity is
			// already clamped by computedSVGFilterFloodOpacity.
			_, _ = computedSVGFilterFloodOpacity(primitive)
			if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
				return err
			}
		case "feOffset":
			dx, err := parseFilterNumberAttribute(primitive, "dx", 0)
			if err != nil {
				return err
			}
			dy, err := parseFilterNumberAttribute(primitive, "dy", 0)
			if err != nil {
				return err
			}
			primitiveUnitsTransform, unitErr := convolvePrimitiveUnitMatrix(n, filter, filterMatrix, ids, budget)
			if unitErr != nil {
				return unitErr
			}
			deviceDX := primitiveUnitsTransform.a*dx + primitiveUnitsTransform.c*dy
			deviceDY := primitiveUnitsTransform.b*dx + primitiveUnitsTransform.d*dy
			if !finiteMatrixValue(deviceDX) || !finiteMatrixValue(deviceDY) ||
				math.Abs(deviceDX) > float64(dst.Bounds().Dx())*4 || math.Abs(deviceDY) > float64(dst.Bounds().Dy())*4 {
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
			if isSVGDataURI(href) {
				if err := validateFilterImageDataURI(href); err != nil {
					return err
				}
			} else {
				reference := classifySVGNodeURIReference(primitive, href)
				if reference.kind == uriReferenceInvalid {
					return fmt.Errorf("invalid SVG feImage fragment reference %q", href)
				}
				if reference.kind != uriReferenceLocalFragment || reference.fragment == "" {
					return fmt.Errorf("SVG feImage requires an internal fragment or supported image data URI")
				}
				id := reference.fragment
				if ids[id] == nil {
					return fmt.Errorf("unresolved SVG feImage reference %q", href)
				}
			}
		case "feMerge":
			if isPrimary {
				if _, err := filterColorInterpolation(primitive, filter, inheritedInterpolation); err != nil {
					return err
				}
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
		}
		// Any non-keyword input string is a result reference. Forward and
		// unresolved references are not fatal: Filter Effects treats them
		// as if no result were specified, so execution falls back to the
		// primitive's default input.
	}
	// feImage reference-cycle validation follows the same primary-tree
	// boundary as primitive evaluation. A disconnected tree cannot contribute
	// to the Filter result and must not introduce an otherwise unreachable cycle.
	primaryFilter := *filter
	primaryFilter.children = make([]*svgNode, 0, len(filter.children))
	primaryIndex := 0
	for _, primitive := range filter.children {
		if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" {
			continue
		}
		if filterPrimitiveDisplayNone(primitive, filter) {
			continue
		}
		if primaryPrimitives[primaryIndex] {
			primaryFilter.children = append(primaryFilter.children, primitive)
		}
		primaryIndex++
	}
	if err := validateFilterImageReferenceCycles(&primaryFilter, ids); err != nil {
		return err
	}
	// Filter Effects Level 1 §9.3: a Filter with no effective primitive tree
	// does not render its target. Perform this check after structural preflight
	// so an invalid direct child cannot be hidden by an otherwise empty graph.
	// A primitive removed by conditional processing is already absent; display
	// none likewise removes a primitive from the rendering tree.
	hasRenderablePrimitive := false
	for _, primitive := range filter.children {
		if !filterPrimitiveDisplayNone(primitive, filter) {
			hasRenderablePrimitive = true
			break
		}
	}
	if !hasRenderablePrimitive {
		return nil
	}
	// Decide whether the primary filter graph needs SourceGraphic before
	// resolving its effect region. If it does, validate the renderable source
	// subtree now: an empty geometry estimate must not hide a descendant render
	// error (for example, an unsupported synthetic foreignObject).
	needsSource := filterNeedsSourceGraphic(filter)
	if needsSource {
		if err := validateFilterSourceSubtree(n, parent, budget); err != nil {
			return err
		}
	}
	var rasterGeometry svgFilterRasterGeometry
	region, filterRegionClip, err := svgFilterRegionWithClipAndGeometry(dst.Bounds(), n, filter, filterMatrix, ids, viewportWidth, viewportHeight, &rasterGeometry, budget)
	if err != nil {
		return err
	}
	if region.Empty() {
		// Preserve strict validation for invisible filters: compressed image
		// payloads in the primary tree must still decode even when no pixels
		// are drawn. Disconnected trees remain outside the evaluation graph.
		primaryIndex := 0
		for _, primitive := range filter.children {
			if primitive.name == "title" || primitive.name == "desc" || primitive.name == "metadata" {
				continue
			}
			if filterPrimitiveDisplayNone(primitive, filter) {
				continue
			}
			isPrimary := primaryPrimitives[primaryIndex]
			primaryIndex++
			if !isPrimary || primitive.name != "feImage" {
				continue
			}
			href := filterImageHref(primitive.attrs)
			if isSVGDataURI(href) {
				// Header inspection during preflight is not sufficient for
				// raster formats: force a full decode even when the filter
				// has no drawable output, then immediately release its budget.
				_, release, decodeErr := decodeFilterImageDataURI(href, budget)
				if decodeErr != nil {
					return decodeErr
				}
				if release != nil {
					release()
				}
			}
		}
		return nil
	}
	// An explicit unknown name on the first reachable primitive has no
	// preceding result to fall back to. Validate it only after the empty-region
	// fast path, so invisible/disconnected graphs retain lazy validation.
	if inputErr := validateSVGFilterInitialNamedInputs(filter, primaryPrimitives); inputErr != nil {
		return inputErr
	}

	// A filter's SourceGraphic is evaluated before the destination viewport
	// clips the final result. When the viewport is cropped (for example by a
	// non-zero root viewBox origin), displacement and other sampling primitives
	// may need source pixels outside dst.Bounds() to produce pixels inside it.
	// Keep the full transformed filter region as the invocation surface; the
	// final device compositor still intersects dst.Bounds() and applies the
	// exact filterRegionClip predicate.
	if !hasFilterRes && rasterGeometry.valid {
		fullRegion, valid := transformedFilterBounds(
			rasterGeometry.filterToDevice,
			rasterGeometry.x, rasterGeometry.y,
			rasterGeometry.width, rasterGeometry.height,
		)
		if !valid {
			return fmt.Errorf("non-finite SVG filter invocation region")
		}
		expandedRegion := floatBoundsOutwardRectUnclipped(fullRegion)
		if expandedRegion.Empty() {
			return fmt.Errorf("empty SVG filter invocation region")
		}
		region = expandedRegion
	}
	// Only the primary primitive tree contributes to the Filter result.
	// Disconnected non-primary trees must not trigger rendering work, resource
	// allocation, or primitive-specific evaluation errors.
	// Filters that begin with an input-independent primitive can avoid
	// rendering SourceGraphic unless the primary tree explicitly references it.
	lastSourceGraphicUse := svgFilterLastSourceGraphicUse(filter, primaryPrimitives, needsSource)
	// Background inputs must be captured before SourceGraphic traversal; nested
	// SVG, Pattern, Mask, or feImage rendering must not replace the caller's
	// invocation-entry backdrop.
	dependencyPlan, dependencyErr := svgFilterDependencyPlan(filter)
	if dependencyErr != nil {
		return dependencyErr
	}
	var backgroundSurface *image.RGBA
	var backgroundFrame *backgroundContext
	var backgroundRasterInput *image.RGBA
	var backgroundAlphaInput *image.RGBA
	usesBackgroundImage, usesBackgroundAlpha := false, false
	for _, dependency := range dependencyPlan {
		// BackgroundAlpha shapes a foreground contribution even when it is
		// consumed by an earlier named-result branch. It must therefore prevent
		// backdrop replacement for the final output of this filter invocation.
		if dependency.InputName == "BackgroundAlpha" {
			usesBackgroundAlpha = true
		}
		if !primaryPrimitives[dependency.PrimitiveIndex] {
			continue
		}
		if dependency.InputName == "BackgroundImage" {
			usesBackgroundImage = true
		}
	}
	// Replacing the destination is valid only when the final primitive in
	// the primary output chain directly publishes BackgroundImage. An earlier
	// BackgroundImage input may be transformed, clipped to a primitive
	// subregion, and passed through named results; that derived result is a
	// foreground contribution and must be composited over the original
	// backdrop. BackgroundAlpha is scalar and likewise always produces a
	// foreground contribution.
	lastPrimaryPrimitive := -1
	for primitiveIndex, isPrimary := range primaryPrimitives {
		if isPrimary && primitiveIndex > lastPrimaryPrimitive {
			lastPrimaryPrimitive = primitiveIndex
		}
	}
	replaceBackdrop := false
	if !usesBackgroundAlpha {
		for _, dependency := range dependencyPlan {
			// BackgroundImage in the first input slot can be the backdrop
			// contribution that the final primitive publishes. When it is in
			// the second slot (for example feComposite SourceGraphic in
			// BackgroundImage), the output is a foreground contribution
			// constrained by the backdrop and must be composited over it.
			if dependency.PrimitiveIndex != lastPrimaryPrimitive ||
				dependency.InputName != "BackgroundImage" || dependency.InputSlot != "in" {
				continue
			}
			// feComposite always transforms or gates its first input with the
			// second input. Even when that first input is BackgroundImage, the
			// resulting pixels are the filtered element contribution and must
			// be source-over composited onto the existing backdrop. Treating
			// operator="in" as a complete backdrop replacement drops the
			// original backdrop contribution when the second input is
			// SourceGraphic.
			if dependency.PrimitiveIndex < 0 || dependency.PrimitiveIndex >= len(filter.children) ||
				filter.children[dependency.PrimitiveIndex].name == "feComposite" {
				continue
			}
			replaceBackdrop = true
			break
		}
	}
	// The default path retains identity device coordinates. An explicit
	// filterRes instead owns a region-sized intermediate raster; every input,
	// primitive surface, named result, and final sample uses this same context.
	var surfaceContext svgFilterSurfaceContext
	var contextErr error
	if hasFilterRes {
		surfaceContext, contextErr = newSVGFilterRasterExecutionContextWithGeometry(dst.Bounds(), region, filterResX, filterResY, rasterGeometry)
	} else {
		// SourceGraphic is the target before filter-region clipping. Spatial
		// primitives may sample source pixels outside the final region and move
		// them back inside. Retain the transformed target geometry in the
		// invocation raster, while keeping region as the independent output clip.
		invocationRegion := region
		if needsSource {
			targetBounds, boundsErr := nodeGeometryBounds(n, ids, make(map[string]bool), budget)
			if boundsErr != nil {
				return boundsErr
			}
			if targetBounds.valid && targetBounds.usable() {
				targetMatrix, matrixErr := svgFilterUserSpaceTargetMatrix(n, filterMatrix, viewportWidth, viewportHeight, budget)
				if matrixErr != nil {
					return matrixErr
				}
				sourceBounds, valid := transformedFilterBounds(targetMatrix,
					targetBounds.minX, targetBounds.minY,
					targetBounds.maxX-targetBounds.minX, targetBounds.maxY-targetBounds.minY)
				if !valid {
					return fmt.Errorf("non-finite SVG SourceGraphic bounds")
				}
				sourceRegion := floatBoundsOutwardRectUnclipped(sourceBounds)
				if sourceRegion.Empty() {
					return fmt.Errorf("empty SVG SourceGraphic bounds")
				}
				invocationRegion = invocationRegion.Union(sourceRegion)
			}
		}
		identitySpace := svgFilterRasterSpace{
			userBounds: invocationRegion, rasterBounds: invocationRegion,
			userToRaster: identity(), rasterToUser: identity(),
		}
		surfaceContext, contextErr = newSVGFilterSurfaceContext(invocationRegion, identitySpace)
	}
	if contextErr != nil {
		return contextErr
	}
	invocation, invocationErr := newSVGFilterRasterInvocation(surfaceContext, nil, budget)
	if invocationErr != nil {
		return invocationErr
	}
	defer invocation.Close()
	// Resolve the active frame and materialize only the required Background
	// inputs now, before SourceGraphic can traverse nested content. Reusing the
	// invocation's normal input allocations preserves the established pixel
	// budget: no additional full-frame copy is introduced.
	if usesBackgroundImage || usesBackgroundAlpha {
		if frame := activeBackgroundFrame(budget); frame != nil {
			backgroundFrame = frame
			backgroundSurface = frame.surface
			if os.Getenv("GO_SVG_PATTERN_TRACE_ID") != "" {
				pixel := color.RGBA{}
				if backgroundSurface != nil && !backgroundSurface.Bounds().Empty() {
					pixel = backgroundSurface.RGBAAt(backgroundSurface.Bounds().Min.X, backgroundSurface.Bounds().Min.Y)
				}
				fmt.Fprintf(os.Stderr, "[pattern-trace] filter-background node=%s frame=%p available=%t generation=%d surface=%v pixel00=%#v\n", n.attrs["id"], frame, frame.available, frame.generation, func() image.Rectangle {
					if backgroundSurface != nil {
						return backgroundSurface.Bounds()
					}
					return image.Rectangle{}
				}(), pixel)
			}
			if backgroundSurface != nil {
				// Pattern content is rasterized in a private tile-pixel space.
				// Its Background inputs still belong to the document/device
				// space, so map each filter-raster sample through the Pattern's
				// tile-to-device transform before reading the captured backdrop.
				// Keep this special case at the Pattern resource boundary: the
				// inherited paint sample transform is also visible to descendants
				// such as feImage transactions, which must retain their own
				// background coordinate semantics.
				if parent.patternContentContext && parent.paintUserSampleTransformSet &&
					(usesBackgroundImage || usesBackgroundAlpha) {
					patternSpace := invocation.context.rasterSpace
					patternSpace.rasterToUser, err = multiplyFiniteMatrices(
						parent.paintUserSampleTransform, patternSpace.rasterToUser,
					)
					if err != nil {
						return fmt.Errorf("%w: Pattern filter backdrop transform", ErrUnsupportedTransform)
					}
					patternBackdrop, releaseBackdrop, allocErr := budget.allocate(patternSpace.rasterBounds)
					if allocErr != nil {
						return allocErr
					}
					if sampleErr := resampleBackgroundFilterSurfaceToRaster(
						patternBackdrop, backgroundSurface, patternSpace, backgroundFrame,
					); sampleErr != nil {
						releaseBackdrop()
						return sampleErr
					}
					if ownErr := invocation.ownSurface(patternBackdrop, releaseBackdrop); ownErr != nil {
						releaseBackdrop()
						return ownErr
					}
					backgroundRasterInput = patternBackdrop
				}
				if !hasFilterRes && backgroundSurface.Bounds() != invocation.context.deviceBounds {
					// The filter invocation can extend beyond the output viewport.
					// Extend the pinned backdrop with transparent pixels so
					// BackgroundImage and BackgroundAlpha share the invocation's
					// device-space bounds.
					extended, releaseExtended, allocErr := budget.allocate(invocation.context.deviceBounds)
					if allocErr != nil {
						return allocErr
					}
					copyFilterSurface(extended, backgroundSurface)
					if ownErr := invocation.ownSurface(extended, releaseExtended); ownErr != nil {
						releaseExtended()
						return ownErr
					}
					backgroundSurface = extended
				}
				if usesBackgroundImage && backgroundRasterInput == nil {
					if hasFilterRes {
						backgroundRasterInput, err = invocation.materializeBackgroundDeviceInput(backgroundSurface, backgroundFrame)
						if err != nil {
							return err
						}
					} else if svgFilterSourceGraphicIsBackdropStable(n) {
						// A simple leaf shape cannot publish into the Background
						// canvas while SourceGraphic is rendered. Borrowing the
						// already-captured surface is therefore an immutable input
						// for this invocation and avoids a redundant full-frame copy.
						backgroundRasterInput = backgroundSurface
					} else {
						// Containers and referenced paint/geometry can traverse
						// nested rendering transactions that advance the backdrop.
						// Pin those invocation-entry pixels before SourceGraphic.
						backgroundRasterInput, err = invocation.materializeDeviceInput(backgroundSurface)
						if err != nil {
							return err
						}
					}
				}
				if usesBackgroundAlpha {
					var releaseAlpha func()
					if backgroundRasterInput != nil &&
						backgroundRasterInput.Bounds() == invocation.context.rasterBounds() {
						// A Pattern-mapped BackgroundImage is already in the
						// invocation raster's sample space. Derive alpha from that
						// exact image so the two built-in inputs cannot drift.
						backgroundAlphaInput, releaseAlpha, err = makeBackgroundAlphaSurface(
							invocation.budget, invocation.context.rasterBounds(), backgroundRasterInput,
						)
					} else if hasFilterRes {
						backgroundAlphaInput, releaseAlpha, err = makeBackgroundAlphaRasterSurface(
							invocation.context, invocation.budget, backgroundSurface, backgroundFrame,
						)
					} else {
						// The default filter raster is already in device coordinates.
						// Copy the alpha channel directly so non-zero device bounds are
						// preserved without passing through the filterRes resampler.
						backgroundAlphaInput, releaseAlpha, err = makeBackgroundAlphaSurface(
							invocation.budget, invocation.context.rasterBounds(), backgroundSurface,
						)
					}
					if err != nil {
						return err
					}
					if err = invocation.ownSurface(backgroundAlphaInput, releaseAlpha); err != nil {
						releaseAlpha()
						return err
					}
				}
			}
		}
	}
	// Element/group opacity is composited after the filter, not baked into
	// SourceGraphic. This matters for primitives such as feFlood that do not
	// consume SourceGraphic at all.
	opacity := styleFor(n, parent).opacity
	opacity = math.Max(0, math.Min(1, opacity))
	clone := *n
	clone.attrs = make(map[string]string, len(n.attrs))
	if n.name == "svg" {
		clone.deferNestedSVGViewportClip = true
	}
	for k, v := range n.attrs {
		if k != "filter" && k != "opacity" && !(n.name == "svg" && k == "clip") {
			clone.attrs[k] = v
		}
	}
	if raw, ok := clone.attrs["style"]; ok {
		decls := cssDeclarations(raw)
		delete(decls, "filter")
		delete(decls, "opacity")
		if n.name == "svg" {
			decls["clip"] = "auto"
			decls["overflow"] = "visible"
		}
		var kept []string
		for k, v := range decls {
			kept = append(kept, k+":"+v)
		}
		clone.attrs["style"] = strings.Join(kept, ";")
	} else if n.name == "svg" {
		clone.attrs["style"] = "clip:auto;overflow:visible"
	}
	sourceParentTransform := m
	if len(sourceParentTransforms) > 0 {
		sourceParentTransform = sourceParentTransforms[0]
	}
	if needsSource {
		if !hasFilterRes {
			// Without filterRes the invocation raster is the device-space
			// destination itself. Render SourceGraphic directly into its owned
			// source surface instead of allocating a device scratch and then
			// copying it into a second, identical-sized surface. Besides avoiding
			// redundant work, this keeps the temporary-pixel peak to the actual
			// live filter inputs and outputs.
			source, allocErr := invocation.allocateSource()
			if allocErr != nil {
				return allocErr
			}
			if renderErr := renderNode(source, &clone, parent, sourceParentTransform, gradients, patterns, ids, useStack, clipStack, budget); renderErr != nil {
				return renderErr
			}
			// Keep the no-filterRes path semantically identical to the
			// device-scratch path: built-in SourceGraphic is clipped to the
			// filter region before SourceAlpha is derived or any primitive
			// samples it. Otherwise displacement maps can read pixels outside
			// the filter input clip only when filterRes is omitted.
			clipFilterSurface(source, region)
		} else if svgFilterSourceCanRenderDirectly(&clone, budget) {
			// The raster transform maps device coordinates into the explicit
			// filterRes grid. Compose it with the target's parent transform:
			// renderNode applies the target node's own transform itself.
			source, allocErr := invocation.allocateSource()
			if allocErr != nil {
				return allocErr
			}
			sourceTransform, transformErr := multiplyFiniteMatrices(
				surfaceContext.rasterSpace.userToRaster, sourceParentTransform)
			if transformErr != nil {
				return fmt.Errorf("%w: %v", ErrUnsupportedTransform, transformErr)
			}
			if renderErr := renderNode(source, &clone, parent, sourceTransform, gradients, patterns, ids, useStack, clipStack, budget); renderErr != nil {
				return renderErr
			}
			clipFilterSurface(source, surfaceContext.deviceRectToRaster(region))
		} else {
			// Background owners and descendants that create new Background
			// scopes still require a device-space destination. Keep the proven
			// capture path for those trees until their snapshot surfaces can be
			// evaluated directly in filterRes coordinates.
			sourceDevice, releaseSourceDevice, allocErr := budget.allocate(surfaceContext.deviceBounds)
			if allocErr != nil {
				return allocErr
			}
			if renderErr := renderNode(sourceDevice, &clone, parent, sourceParentTransform, gradients, patterns, ids, useStack, clipStack, budget); renderErr != nil {
				releaseSourceDevice()
				return renderErr
			}
			clipFilterSurface(sourceDevice, region)
			_, err = invocation.setSourceDeviceInput(sourceDevice)
			releaseSourceDevice()
			if err != nil {
				return err
			}
		}
		invocation.currentRegion = surfaceContext.deviceRectToRaster(region)
		invocation.currentTileRegion = invocation.currentRegion
		invocation.currentTileFloatRegion = floatBoundsFromRect(invocation.currentRegion)
	}
	// The invocation now owns all persistent filter-result surfaces. Auxiliary
	// backdrop/paint surfaces are also registered here for one cleanup path.
	paintInputs := make(map[string]*image.RGBA, 2)
	solidPaintColors := make(map[string]color.Color, 2)
	var emptyBackground *image.RGBA
	transparentBackground := func() (*image.RGBA, error) {
		if emptyBackground != nil {
			return emptyBackground, nil
		}
		var release func()

		var allocErr error
		emptyBackground, release, allocErr = invocation.allocateSurface()
		if allocErr != nil {
			return nil, allocErr
		}
		if ownErr := invocation.ownSurface(emptyBackground, release); ownErr != nil {
			release()
			return nil, ownErr
		}
		return emptyBackground, nil
	}
	materializePaint := func(name string) (*image.RGBA, error) {
		if img := paintInputs[name]; img != nil {
			return img, nil
		}
		paintSurface, releasePaint, allocErr := budget.allocate(surfaceContext.deviceBounds)
		if allocErr != nil {
			return nil, allocErr
		}

		// FillPaint and StrokePaint are paint-server fields, not copies of
		// SourceGraphic coverage. Filter Effects defines these inputs as the
		// element's computed fill/stroke paint sampled over the filter region.
		// Rasterizing the target geometry here incorrectly makes every sample
		// outside that geometry transparent (and loses gradient/Pattern phase
		// information precisely where spatial primitives may read it).
		//
		// Keep the original geometry bounds and target CTM as the paint-server
		// context: objectBoundingBox paints depend on the unmodified target box,
		// while userSpaceOnUse paints depend on the target's user-to-device map.
		paintStyle := styleForWithBudget(n, parent, budget)
		paintBounds, boundsErr := nodeGeometryBounds(n, ids, make(map[string]bool), budget)
		if boundsErr != nil {
			releasePaint()
			return nil, boundsErr
		}
		// Paint servers are evaluated in the filtered element's current user
		// coordinate system. renderNode enters applySVGFilter before applying
		// the target element's own transform, so the parent matrix alone is
		// insufficient here (notably for userSpaceOnUse gradients and
		// objectBoundingBox gradients on transformed targets).
		paintMatrix := filterMatrix
		if n.name != "svg" {
			paintMatrix, boundsErr = svgFilterUserSpaceTargetMatrix(n, m, viewportWidth, viewportHeight, budget)
			if boundsErr != nil {
				releasePaint()
				return nil, boundsErr
			}
		}
		var paint svgPaint
		paintOpacity := paintStyle.fillOpacity
		if name == "FillPaint" {
			paint = resolveSVGPaint(paintStyle, gradients, patterns)
		} else {
			paint = resolveStrokeSVGPaint(paintStyle, gradients, patterns)
			paintOpacity = paintStyle.strokeOpacity
		}
		if solidColor, solid := svgPaintSolidColor(paint); solid {
			solidPaintColors[name] = withOpacity(solidColor, paintOpacity)
		}
		if paint != nil {
			failureGeneration := budget.patternContextFailureGeneration
			// Paint inputs are defined over the filter region, not the entire
			// device surface. Restrict paint-server sampling before colorAt:
			// Pattern tiles and nested paint dependencies outside this region
			// cannot contribute to any filter primitive and should not be built.
			paintRegion := paintSurface.Bounds().Intersect(region)
			for y := paintRegion.Min.Y; y < paintRegion.Max.Y; y++ {
				for x := paintRegion.Min.X; x < paintRegion.Max.X; x++ {
					c := paint.colorAt(float64(x)+0.5, float64(y)+0.5, paintBounds, paintMatrix)
					if budget.patternContextFailureGeneration != failureGeneration &&
						budget.patternContextFailureErr != nil &&
						budget.patternContextFailureErrGeneration > failureGeneration {
						releasePaint()
						return nil, budget.patternContextFailureErr
					}
					if c != nil {
						paintSurface.Set(x, y, withOpacity(c, paintOpacity))
					}
				}
			}
		}
		clipFilterSurface(paintSurface, region)
		rasterPaint, materializeErr := invocation.materializeDeviceInput(paintSurface)
		releasePaint()
		if materializeErr != nil {
			return nil, materializeErr
		}
		paintInputs[name] = rasterPaint
		return rasterPaint, nil
	}
	// BackgroundImage and BackgroundAlpha must resolve against one scope
	// snapshot for the lifetime of this filter invocation. In particular, a
	// nested feImage render may temporarily push another background context;
	// it must not cause later primitives in the caller's filter to switch
	// backdrop frames.
	lookup := func(name string) (*image.RGBA, error) {
		name = trimSVGWhitespace(name)
		if name == "" || name == "SourceGraphic" {
			return invocation.lookup(name)
		}
		if name == "SourceAlpha" {
			return invocation.lookup(name)
		}
		if name == "FillPaint" || name == "StrokePaint" {
			return materializePaint(name)
		}
		if name == "BackgroundImage" || name == "BackgroundAlpha" {
			if backgroundSurface == nil {
				return transparentBackground()
			}
			if name == "BackgroundImage" {
				if os.Getenv("GO_SVG_PATTERN_TRACE_ID") != "" {
					pixel := color.RGBA{}
					if backgroundSurface != nil && !backgroundSurface.Bounds().Empty() {
						pixel = backgroundSurface.RGBAAt(backgroundSurface.Bounds().Min.X, backgroundSurface.Bounds().Min.Y)
					}
					fmt.Fprintf(os.Stderr, "[pattern-trace] filter-lookup-background frame=%p generation=%d surface=%v pixel00=%#v\n", backgroundFrame, func() uint64 {
						if backgroundFrame != nil {
							return backgroundFrame.generation
						}
						return 0
					}(), func() image.Rectangle {
						if backgroundSurface != nil {
							return backgroundSurface.Bounds()
						}
						return image.Rectangle{}
					}(), pixel)
				}
				if backgroundRasterInput == nil {
					if hasFilterRes {
						backgroundRasterInput, err = invocation.materializeBackgroundDeviceInput(backgroundSurface, backgroundFrame)
						if err != nil {
							return nil, err
						}
					} else {
						// The default invocation uses device coordinates directly;
						// its BackgroundImage input can borrow the pinned backdrop.
						backgroundRasterInput = backgroundSurface
					}
				}
				if os.Getenv("GO_SVG_PATTERN_TRACE_ID") != "" {
					for _, point := range []image.Point{{0, 0}, {2, 2}} {
						var surfacePixel, rasterPixel color.RGBA
						if backgroundSurface != nil && point.In(backgroundSurface.Bounds()) {
							surfacePixel = backgroundSurface.RGBAAt(point.X, point.Y)
						}
						if backgroundRasterInput != nil && point.In(backgroundRasterInput.Bounds()) {
							rasterPixel = backgroundRasterInput.RGBAAt(point.X, point.Y)
						}
						fmt.Fprintf(os.Stderr, "[pattern-trace] filter-lookup-value point=%v surface=%#v raster=%#v rasterBounds=%v\n", point, surfacePixel, rasterPixel, func() image.Rectangle {
							if backgroundRasterInput != nil {
								return backgroundRasterInput.Bounds()
							}
							return image.Rectangle{}
						}())
					}
				}
				// Keep BackgroundImage independent: BackgroundAlpha is allocated
				// only if a primitive actually requests that input later.
				return backgroundRasterInput, nil
			}
			if backgroundAlphaInput == nil {
				if backgroundRasterInput != nil {
					var release func()
					backgroundAlphaInput, release, err = makeBackgroundAlphaSurface(
						invocation.budget, invocation.context.rasterBounds(), backgroundRasterInput,
					)
					if err != nil {
						return nil, err
					}
					if err = invocation.ownSurface(backgroundAlphaInput, release); err != nil {
						release()
						return nil, err
					}
				} else {
					// BackgroundAlpha is independently addressable. Do not also
					// allocate BackgroundImage unless a later primitive requests it.
					var release func()
					backgroundAlphaInput, release, err = makeBackgroundAlphaRasterSurface(
						invocation.context, invocation.budget, backgroundSurface, backgroundFrame,
					)
					if err != nil {
						return nil, err
					}
					if err = invocation.ownSurface(backgroundAlphaInput, release); err != nil {
						release()
						return nil, err
					}
				}
			}
			return backgroundAlphaInput, nil
		}
		if img, lookupErr := invocation.lookup(name); lookupErr != nil {
			return nil, lookupErr
		} else if img != nil {
			return img, nil
		}
		// A missing result (including a forward reference) is treated as
		// though no input were specified. At this point current is the
		// preceding primitive result, or SourceGraphic for the first one.
		return invocation.current, nil
	}
	// SVG 1.1 requires in2 on feBlend, feComposite and feDisplacementMap.
	// Preflight validation normally catches an absent value; keep this guard
	// here as well so direct/internal execution cannot silently invent an input.
	lookupSecondaryInput := func(raw string) (*image.RGBA, error) {
		if trimSVGWhitespace(raw) == "" {
			return nil, fmt.Errorf("SVG filter primitive requires in2")
		}
		return lookup(raw)
	}
	executionPrimitiveIndex := 0
	for _, p := range filter.children {
		if p.name == "title" || p.name == "desc" || p.name == "metadata" {
			continue
		}
		// display:none removes a renderable filter primitive from the rendering tree;
		// it contributes no result and leaves the preceding filter input unchanged.
		if filterPrimitiveDisplayNone(p, filter) {
			continue
		}
		primitiveExecutionIndex := executionPrimitiveIndex
		if !primaryPrimitives[executionPrimitiveIndex] {
			if os.Getenv("GO_SVG_TEMP_PIXEL_TRACE") == "1" {
				fmt.Fprintf(os.Stderr, "[temporary-pixel-trace] primitive-skip filter=%s index=%d name=%s in=%q in2=%q result=%q\n",
					ref, primitiveExecutionIndex, p.name, p.attrs["in"], p.attrs["in2"], p.attrs["result"])
			}
			executionPrimitiveIndex++
			continue
		}
		executionPrimitiveIndex++
		if os.Getenv("GO_SVG_TEMP_PIXEL_TRACE") == "1" {
			used := int64(-1)
			if budget != nil {
				used = budget.usedPixels
			}
			fmt.Fprintf(os.Stderr, "[temporary-pixel-trace] primitive-enter filter=%s index=%d name=%s in=%q in2=%q result=%q used=%d\n",
				ref, primitiveExecutionIndex, p.name, p.attrs["in"], p.attrs["in2"], p.attrs["result"], used)
		}
		primitiveDiffuseOpaque := false
		primitiveErr := func() error {
			var pendingRelease func()
			defer func() {
				if pendingRelease != nil {
					pendingRelease()
				}
			}()
			var auxiliaryReleases []func()
			defer func() { releaseFilterPrimitiveAuxiliarySurfaces(auxiliaryReleases) }()
			allocateAuxiliarySurface := func() (*image.RGBA, func(), error) {
				return allocateSVGFilterInvocationAuxiliarySurface(invocation, &auxiliaryReleases)
			}
			allocatePrimitiveSurface := func() (*image.RGBA, func(), error) {
				surface, releaseSurface, allocErr := invocation.allocateSurface()
				if allocErr == nil {
					pendingRelease = releaseSurface
				}
				return surface, releaseSurface, allocErr
			}

			if invocation.primitiveCount >= 32 {
				return ErrDocumentTooComplex
			}
			var in1 *image.RGBA
			if filterPrimitiveUsesPrimaryInput(p) {
				if trimSVGWhitespace(p.attrs["in"]) == "" {
					in1 = invocation.current
				} else {
					in1, err = lookup(p.attrs["in"])
					if err != nil {
						return err
					}
				}
			}
			filterFloatRegion := floatBoundsFromRect(invocation.context.deviceRectToRaster(region))
			defaultPrimitiveFloatRegion := filterPrimitiveInputFloatRegion(p, invocation.currentTileFloatRegion, filterFloatRegion, invocation.resultTileFloatRegions)
			primitiveFloatRegion, regionErr := svgFilterRasterPrimitiveFloatRegion(invocation.context, defaultPrimitiveFloatRegion, n, filter, p, m, ids, viewportWidth, viewportHeight, budget)
			if regionErr != nil {
				return regionErr
			}
			declaredPrimitiveFloatRegion, declaredRegionErr := svgFilterRasterPrimitiveDeclaredFloatRegion(invocation.context, defaultPrimitiveFloatRegion, n, filter, p, m, ids, viewportWidth, viewportHeight, budget)
			if declaredRegionErr != nil {
				return declaredRegionErr
			}
			primitiveRegion := floatBoundsOutwardRect(primitiveFloatRegion, invocation.context.rasterBounds())
			var out *image.RGBA
			var release func()
			renderLightingLattice := func(parameters svgFilterLightingParameters, transform matrix, colorSpace string, specular bool) error {
				var allocErr error
				out, release, allocErr = allocatePrimitiveSurface()
				if allocErr != nil {
					return allocErr
				}
				rasterBounds := out.Bounds()
				if rasterBounds.Empty() {
					return fmt.Errorf("empty SVG Lighting raster region")
				}
				kernelUnitX, kernelUnitY, unitErr := svgFilterLightingKernelUnits(parameters, transform)
				if unitErr != nil {
					return unitErr
				}
				lattice, latticeErr := newSVGFilterLightingSamplingLattice(rasterBounds, transform, kernelUnitX, kernelUnitY)
				if latticeErr != nil {
					return latticeErr
				}
				heightMap, _, heightErr := allocateFilterPrimitiveAuxiliarySurface(budget, lattice.bounds, &auxiliaryReleases)
				if heightErr != nil {
					return heightErr
				}
				latticeOutput, _, outputErr := allocateFilterPrimitiveAuxiliarySurface(budget, lattice.bounds, &auxiliaryReleases)
				if outputErr != nil {
					return outputErr
				}
				return renderSVGFilterLightingLatticeInternal(out, in1, parameters, transform, colorSpace, specular, lattice, heightMap, latticeOutput)
			}
			switch p.name {
			case "feGaussianBlur":
				edgeMode, enumErr := parseFilterEnumAttribute(p, "edgeMode", "none")
				if enumErr != nil {
					return enumErr
				}
				if edgeMode != "duplicate" && edgeMode != "wrap" && edgeMode != "mirror" && edgeMode != "none" {
					return fmt.Errorf("unsupported SVG feGaussianBlur edgeMode %q", edgeMode)
				}
				sx, sy, e := parseFilterDeviationAttribute(p, "stdDeviation")
				if e != nil {
					return e
				}
				primitiveUnitsTransform, unitErr := convolvePrimitiveUnitMatrix(n, filter, filterMatrix, ids, budget)
				if unitErr != nil {
					return unitErr
				}
				sx, sy, e = svgFilterRasterPrimitiveRadii(invocation.context, primitiveUnitsTransform, sx, sy, true)
				if e != nil {
					return e
				}
				if sx > 64 || sy > 64 {
					return fmt.Errorf("SVG filter blur deviation exceeds limit")
				}
				colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
				if e != nil {
					return e
				}
				blurInput := in1
				var releaseLinearInput func()
				if colorSpace == "linearRGB" && (sx != 0 || sy != 0) {
					blurInput, releaseLinearInput, e = allocateAuxiliarySurface()
					if e != nil {
						return e
					}
					convertFilterSurfaceColorSpace(blurInput, in1, true)
				}
				out, release, err = allocatePrimitiveSurface()
				if err != nil {
					if releaseLinearInput != nil {
						releaseLinearInput()
					}
					return err
				}
				if sx == 0 && sy == 0 {
					copyFilterSurface(out, in1)
				} else if sx == 0 || sy == 0 {
					gaussianBlurRGBAWithEdgeMode(out, nil, blurInput, sx, sy, edgeMode)
				} else {
					tmp, releaseTmp, e := allocateAuxiliarySurface()
					if e != nil {
						release()
						if releaseLinearInput != nil {
							releaseLinearInput()
						}
						return e
					}
					gaussianBlurRGBAWithEdgeMode(out, tmp, blurInput, sx, sy, edgeMode)
					releaseTmp()
				}
				if releaseLinearInput != nil {
					releaseLinearInput()
					convertFilterSurfaceColorSpace(out, out, false)
				}

			case "feColorMatrix":
				mode, enumErr := parseFilterEnumAttribute(p, "type", "matrix")
				if enumErr != nil {
					return enumErr
				}
				valuesRaw, valuesSpecified := p.attrs["values"]
				values, e := parseColorMatrixValuesWithPresence(mode, valuesRaw, valuesSpecified)
				if e != nil {
					return e
				}
				colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
				if e != nil {
					return e
				}
				out, release, err = allocatePrimitiveSurface()
				if err != nil {
					return err
				}
				applyColorMatrixInColorSpace(out, in1, mode, values, colorSpace == "linearRGB")
			case "feComponentTransfer":
				functions, e := parseComponentTransfer(p)
				if e != nil {
					return e
				}
				colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
				if e != nil {
					return e
				}
				out, release, err = allocatePrimitiveSurface()
				if err != nil {
					return err
				}
				applyComponentTransferInColorSpace(out, in1, functions, colorSpace == "linearRGB")
			case "feImage":
				// opacity is a non-inherited compositing property on the feImage
				// primitive. Keep it off the referenced subtree and apply it once
				// to the completed primitive surface below.
				primitiveOpacity := computedSVGFilterPrimitiveOpacity(p, filter)
				href := filterImageHref(p.attrs)
				if isSVGDataURI(href) {
					// The preflight above fully validates and renders embedded SVG
					// data URIs. An empty primitive region has no pixels to draw, so
					// avoid rasterizing the same document a second time here.
					if !primitiveRegion.Empty() {
						decoded, releaseDecoded, decodeErr := decodeFilterImageDataURIForRegion(href, budget, primitiveRegion.Dx(), primitiveRegion.Dy())
						if decodeErr != nil {
							return decodeErr
						}
						out, release, err = allocatePrimitiveSurface()
						if err != nil {
							releaseDecoded()
							return err
						}
						if err = drawFilterRaster(out, decoded, primitiveRegion, p.attrs["preserveAspectRatio"]); err != nil {
							release()
							releaseDecoded()
							return err
						}
						releaseDecoded()
					} else {
						out, release, err = allocatePrimitiveSurface()
						if err != nil {
							return err
						}
					}
				} else {
					id := svgNodeLocalFragmentReference(p, href)
					if id == "" {
						return fmt.Errorf("SVG feImage requires a valid internal fragment or supported image data URI")
					}
					target := ids[id]
					if target == nil {
						return fmt.Errorf("unresolved SVG feImage reference %q", href)
					}
					if svgFilterFeImageTargetIsNonRenderable(target) {
						// Resource-definition elements (for example gradients and
						// clipPaths) do not paint when referenced as feImage content.
						// Publish a transparent primitive result without descending
						// into their resource children.
						out, release, err = allocatePrimitiveSurface()
						if err != nil {
							return err
						}
						break
					}
					if useStack == nil {
						useStack = make(map[string]bool)
					}
					stackKey := "feImage:" + id
					if useStack[stackKey] {
						// SVG reference cycles are non-rendering at the recursive
						// edge. Publish a transparent feImage result and unwind the
						// current filter normally instead of aborting the whole render.
						out, release, err = allocatePrimitiveSurface()
						if err != nil {
							return err
						}
						break
					}
					if activeSVGReferenceDepth(useStack, clipStack, budget) >= maxSVGReferenceDepth {
						return ErrDocumentTooComplex
					}
					out, release, err = allocatePrimitiveSurface()
					if err != nil {
						return err
					}
					// feImage references content with use-element inheritance semantics.
					// Detach the referenced root from its original DOM parent: styles and
					// custom properties from that unrelated ancestry must not leak into
					// the instance. The host context is supplied explicitly below through
					// customPropertyFallback, while descendants retain their template
					// ancestry and stop at targetRoot during custom-property lookup.
					clone := cloneSVGFilterReferenceSubtree(target, nil, make(map[*svgNode]*svgNode))
					clone.selectorName = target.name
					attachSVGFilterReferenceSelectorContext(clone, target)
					if target.name == "symbol" {
						clone.name = "svg"
					}
					if clone.attrs == nil {
						clone.attrs = make(map[string]string, 4)
					}
					for _, key := range []string{"x", "y", "width", "height"} {
						if value, ok := p.attrs[key]; ok {
							clone.attrs[key] = value
						}
					}
					// An explicit feImage preserveAspectRatio overrides the referenced
					// viewport's alignment. When omitted, retain the referenced SVG
					// or symbol root's own value; deleting it here would silently
					// replace preserveAspectRatio="none" with the default meet fit.
					if value, ok := p.attrs["preserveAspectRatio"]; ok {
						clone.attrs["preserveAspectRatio"] = value
					}
					instance := clone
					if !primitiveRegion.Empty() {
						rasterImageTransform, transformErr := svgFilterRasterMatrix(invocation.context.rasterSpace, m)
						if transformErr != nil {
							return transformErr
						}
						renderErr := renderFeImageFragment(out, primitiveRegion, useStack, stackKey, release, func() error {
							// A same-document feImage reference is rendered with use-element semantics:
							// referenced content inherits presentation properties from the feImage host,
							// not from the referenced element's original DOM parent. opacity is not
							// inherited; it is composited once on the resulting feImage surface.
							// A filter primitive inherits presentation properties from
							// its filter resource ancestry, not from the filtered target.
							// In particular, currentColor on <filter> must reach <feImage>
							// and then the referenced symbol instance.
							filterParentStyle := inheritedSVGStyleForNode(filter.parent)
							filterStyle := styleForWithBudget(filter, filterParentStyle, budget)
							fragmentStyle := styleForWithBudget(p, filterStyle, budget)
							// Resolve var() in the referenced instance against the feImage
							// host chain after local declarations inside the referenced root.
							// Its unrelated original-DOM ancestors must not override the host.
							scope := cssCustomPropertyScope{host: p, targetRoot: instance, instanceRoot: instance}
							if len(fragmentStyle.customPropertyFallback) > 0 {
								scope.hostBoundary = fragmentStyle.customPropertyFallback[0].targetRoot
							}
							fragmentStyle.customPropertyFallback = append([]cssCustomPropertyScope{scope}, fragmentStyle.customPropertyFallback...)
							fragmentStyle.opacity = 1
							// A referenced <svg> or <symbol> is an image viewport, not
							// the outermost document viewport. Keep it nested under a
							// neutral container so its feImage x/y and percentage
							// width/height resolve against the active document viewport.
							// Rendering the detached instance as the root SVG instead
							// makes root-viewport handling discard its placement and
							// changes the percentage coordinate reference.
							renderRoot := instance
							if target.name == "svg" || target.name == "symbol" {
								wrapper := &svgNode{name: "g", children: []*svgNode{instance}}
								instance.parent = wrapper
								renderRoot = wrapper
							}
							// renderFeImageFragment already owns the isolated backdrop snapshot
							// for this same-document reference. Do not push a second snapshot
							// here: the extra new-scope frame changes the nearest Background
							// owner seen by nested enable-background:new instances, so two
							// identical feImage reads can observe different scope ancestry.
							return renderNode(out, renderRoot, fragmentStyle, rasterImageTransform, gradients, patterns, ids, useStack, clipStack, budget)
						}, budget)
						if renderErr != nil {
							return renderErr
						}
					}
				}
				if primitiveOpacity < 1 {
					if primitiveOpacity < 0 {
						primitiveOpacity = 0
					}
					for i := 0; i < len(out.Pix); i += 4 {
						out.Pix[i] = uint8(math.Round(float64(out.Pix[i]) * primitiveOpacity))
						out.Pix[i+1] = uint8(math.Round(float64(out.Pix[i+1]) * primitiveOpacity))
						out.Pix[i+2] = uint8(math.Round(float64(out.Pix[i+2]) * primitiveOpacity))
						out.Pix[i+3] = uint8(math.Round(float64(out.Pix[i+3]) * primitiveOpacity))
					}
				}
			case "feTile":
				out, release, err = allocatePrimitiveSurface()
				if err != nil {
					return err
				}
				tileInputRegion := svgFilterRasterTileInputRegion(invocation.context, p.attrs["in"], invocation.currentTileRegion, region, invocation.resultTileRegions)
				tileFilterSurface(out, in1, tileInputRegion)
			case "feDisplacementMap":
				in2, inputErr := lookupSecondaryInput(p.attrs["in2"])
				if inputErr != nil {
					return inputErr
				}
				scale, xChannel, yChannel, e := parseDisplacementMap(p, invocation.context.rasterBounds())
				if e != nil {
					return e
				}
				primitiveUnitsTransform, unitErr := convolvePrimitiveUnitMatrix(n, filter, filterMatrix, ids, budget)
				if unitErr != nil {
					return unitErr
				}
				rasterTransform, rasterErr := svgFilterRasterMatrix(invocation.context.rasterSpace, primitiveUnitsTransform)
				if rasterErr != nil {
					return rasterErr
				}
				maxDX := math.Abs(scale) * (math.Abs(rasterTransform.a) + math.Abs(rasterTransform.c)) / 2
				maxDY := math.Abs(scale) * (math.Abs(rasterTransform.b) + math.Abs(rasterTransform.d)) / 2
				if !rasterTransform.finite() || !finiteMatrixValue(maxDX) || !finiteMatrixValue(maxDY) ||
					maxDX > float64(invocation.context.rasterBounds().Dx())*4 || maxDY > float64(invocation.context.rasterBounds().Dy())*4 {
					return fmt.Errorf("SVG feDisplacementMap scale exceeds raster limit")
				}
				colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
				if e != nil {
					return e
				}
				displacementMap := in2
				var releaseMap func()
				if colorSpace == "linearRGB" {
					// SVG 1.1 §15.20: color-interpolation-filters applies only
					// to the displacement map (in2). The displaced source image
					// (in1) must remain in its existing color space.
					displacementMap, releaseMap, e = allocateAuxiliarySurface()
					if e != nil {
						return e
					}
					convertFilterSurfaceColorSpace(displacementMap, in2, true)
				}
				out, release, err = allocatePrimitiveSurface()
				if err != nil {
					if releaseMap != nil {
						releaseMap()
					}
					return err
				}
				displacementMapRGBAWithTransform(out, in1, displacementMap, scale, rasterTransform, xChannel, yChannel)
				if releaseMap != nil {
					releaseMap()
				}
			case "feDropShadow":
				dx, e := parseFilterNumberAttribute(p, "dx", 2)
				if e != nil {
					return e
				}
				dy, e := parseFilterNumberAttribute(p, "dy", 2)
				if e != nil {
					return e
				}
				primitiveUnitsTransform, unitErr := convolvePrimitiveUnitMatrix(n, filter, filterMatrix, ids, budget)
				if unitErr != nil {
					return unitErr
				}
				deviceDX := primitiveUnitsTransform.a*dx + primitiveUnitsTransform.c*dy
				deviceDY := primitiveUnitsTransform.b*dx + primitiveUnitsTransform.d*dy
				if !finiteMatrixValue(deviceDX) || !finiteMatrixValue(deviceDY) ||
					math.Abs(deviceDX) > float64(dst.Bounds().Dx())*4 || math.Abs(deviceDY) > float64(dst.Bounds().Dy())*4 {
					return fmt.Errorf("SVG feDropShadow offset exceeds viewport limit")
				}
				dx, dy, e = svgFilterRasterPrimitiveVector(invocation.context, primitiveUnitsTransform, dx, dy)
				if e != nil {
					return e
				}
				sx, sy, e := parseFilterDeviationAttributeDefault(p, "stdDeviation", 2)
				if e != nil {
					return e
				}
				sx, sy, e = svgFilterRasterPrimitiveRadii(invocation.context, primitiveUnitsTransform, sx, sy, true)
				if e != nil {
					return e
				}
				if sx > 64 || sy > 64 {
					return fmt.Errorf("SVG feDropShadow blur deviation exceeds limit")
				}
				parsedColor := computedSVGFilterFloodColor(p)
				floodOpacity, e := computedSVGFilterFloodOpacity(p)
				if e != nil {
					return e
				}
				shadowColor := color.NRGBAModel.Convert(parsedColor).(color.NRGBA)
				shadowColor.A = filterByte(float64(shadowColor.A) * floodOpacity)
				out, release, err = allocatePrimitiveSurface()
				if err != nil {
					return err
				}
				alphaReleaseIndex := len(auxiliaryReleases)
				alphaSurface, releaseAlpha, e := allocateAuxiliarySurface()
				if e != nil {
					release()
					return e
				}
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
					if blurErr != nil {
						releaseAlpha()
						release()
						return blurErr
					}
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
				if e != nil {
					release()
					return e
				}
				if colorSpace == "linearRGB" {
					// Drop-shadow compositing is performed in the primitive's filter
					// color space, just like the other color-sensitive filter ops.
					sourceLinear, releaseSourceLinear, linearErr := allocateAuxiliarySurface()
					if linearErr != nil {
						release()
						return linearErr
					}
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
				if e != nil {
					return e
				}
				cfg.stitch = strings.TrimSpace(p.attrs["stitchTiles"]) == "stitch"
				primitiveToDevice, transformErr := svgFilterTurbulencePrimitiveToDevice(n, filter, filterMatrix, ids, budget)
				if transformErr != nil {
					return transformErr
				}
				cfg.sampleTransform, transformErr = svgFilterTurbulenceRasterToPrimitive(
					primitiveToDevice, invocation.context.rasterSpace.rasterToUser)
				if transformErr != nil {
					return transformErr
				}
				cfg.useSampleTransform = true
				if cfg.stitch {
					var exactTile bool
					// feTurbulence has no input nodes, so omitted primitive-subregion
					// components default to the complete filter region. Keep its exact
					// pre-raster float bounds for Stitch frequency quantization.
					inheritedTile, tileErr := svgFilterTurbulenceDefaultPrimitiveTileBounds(rasterGeometry, primitiveToDevice)
					if tileErr != nil {
						return tileErr
					}
					cfg.primitiveTile, exactTile, transformErr = svgFilterTurbulenceExplicitPrimitiveTile(
						p, filter, primitiveToDevice, viewportWidth, viewportHeight, budget, inheritedTile,
					)
					if transformErr != nil {
						return transformErr
					}
					if !exactTile {
						return fmt.Errorf("SVG feTurbulence stitch tile could not be resolved")
					}
					cfg.hasPrimitiveTile = true
				}
				if !svgFilterTurbulenceSampleCoordinatesFit(cfg, invocation.context.rasterBounds()) {
					return fmt.Errorf("SVG feTurbulence baseFrequency exceeds safe transformed coordinate range")
				}
				colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
				if e != nil {
					return e
				}
				out, release, err = allocatePrimitiveSurface()
				if err != nil {
					return err
				}
				renderTurbulence(out, cfg)
				if colorSpace == "linearRGB" {
					// Turbulence channel values are generated in the primitive's
					// interpolation space; convert linearRGB output to the renderer's
					// sRGB storage representation before exposing the result.
					convertFilterSurfaceColorSpace(out, out, false)
				}
			case "feConvolveMatrix":
				kernel, columns, rows, divisor, bias, targetX, targetY, edgeMode, preserveAlpha, e := parseConvolveMatrix(p, budget.svgVersion)
				if e != nil {
					return e
				}
				if columns == 0 {
					// Materialize the pass-through result in this primitive's own
					// region so standard subregion clipping and result naming apply.
					out, release, err = allocatePrimitiveSurface()
					if err != nil {
						return err
					}
					copyFilterSurface(out, in1)
					break
				}
				// convolveMatrixRGBA applies the SVG-required 180-degree kernel
				// rotation while indexing the source-attribute-order coefficient list.
				// Charge the implicit one-pixel raster before allocating any
				// convolution intermediates. A hostile large kernel must fail before
				// color conversion or output-surface work begins.
				unitX, unitY, hasUnitLength, unitErr := parseConvolveKernelUnitLength(p)
				if unitErr != nil {
					return unitErr
				}
				if !hasUnitLength {
					if err := budget.reserveFilterConvolutionOperations(in1.Bounds(), len(kernel)); err != nil {
						return err
					}
				}
				colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
				if e != nil {
					return e
				}
				convolveInput := in1
				var releaseInput func()
				if colorSpace == "linearRGB" {
					convolveInput, releaseInput, e = allocateAuxiliarySurface()
					if e != nil {
						return e
					}
					convertFilterSurfaceColorSpace(convolveInput, in1, true)
				}
				out, release, err = allocatePrimitiveSurface()
				if err != nil {
					if releaseInput != nil {
						releaseInput()
					}
					return err
				}
				if hasUnitLength {
					// An explicit kernelUnitLength defines an independent affine
					// sampling lattice in primitiveUnits. Resample the input onto
					// that lattice, convolve there, then restore the original
					// filterRes raster as required by SVG 1.1 §15.13.
					unitMatrix, matrixErr := convolvePrimitiveUnitMatrix(n, filter, m, ids, budget)
					if matrixErr != nil {
						release()
						if releaseInput != nil {
							releaseInput()
						}
						return matrixErr
					}
					rasterUnitMatrix, rasterErr := svgFilterRasterMatrix(invocation.context.rasterSpace, unitMatrix)
					if rasterErr != nil {
						release()
						if releaseInput != nil {
							releaseInput()
						}
						return rasterErr
					}
					effectiveLattice := matrix{
						a: rasterUnitMatrix.a * unitX,
						b: rasterUnitMatrix.b * unitX,
						c: rasterUnitMatrix.c * unitY,
						d: rasterUnitMatrix.d * unitY,
					}
					const latticeIdentityEpsilon = 1e-12
					identityRasterLattice :=
						math.Abs(effectiveLattice.a-1) <= latticeIdentityEpsilon &&
							math.Abs(effectiveLattice.b) <= latticeIdentityEpsilon &&
							math.Abs(effectiveLattice.c) <= latticeIdentityEpsilon &&
							math.Abs(effectiveLattice.d-1) <= latticeIdentityEpsilon &&
							math.Abs(rasterUnitMatrix.e-math.Round(rasterUnitMatrix.e)) <= latticeIdentityEpsilon &&
							math.Abs(rasterUnitMatrix.f-math.Round(rasterUnitMatrix.f)) <= latticeIdentityEpsilon
					if identityRasterLattice {
						// This explicit KUL is exactly one filter-raster pixel
						// along both axes. It is semantically the same grid as
						// the implicit KUL path, so do not round-trip through two
						// bilinear resamplers: doing so can dilute alpha at the
						// filterRes boundary despite an identity coordinate map.
						convolveMatrixRGBA(out, convolveInput, kernel, columns, rows,
							divisor, bias, targetX, targetY, edgeMode, preserveAlpha)
					} else {
						// For a genuinely distinct KUL grid, anchor its first
						// sample at the device pixel center. This keeps affine and
						// anisotropic primitive-space steps tied to device sampling.
						anchorX, anchorY := invocation.context.rasterSpace.userToRaster.point(0.5, 0.5)
						if !finiteMatrixValue(anchorX) || !finiteMatrixValue(anchorY) {
							release()
							if releaseInput != nil {
								releaseInput()
							}
							return fmt.Errorf("non-finite SVG feConvolveMatrix lattice anchor")
						}
						lattice, latticeErr := newSVGFilterSamplingLatticeAtAnchor(
							convolveInput.Bounds(), rasterUnitMatrix, unitX, unitY, anchorX, anchorY,
						)
						if latticeErr != nil {
							release()
							if releaseInput != nil {
								releaseInput()
							}
							return latticeErr
						}
						// The lattice dimensions are now known. Reject excessive cumulative
						// work before allocating either lattice surface or resampling input.
						if err := budget.reserveFilterConvolutionOperations(lattice.bounds, len(kernel)); err != nil {
							release()
							if releaseInput != nil {
								releaseInput()
							}
							return err
						}
						latticeInput, _, allocErr := allocateFilterPrimitiveAuxiliarySurface(budget, lattice.bounds, &auxiliaryReleases)
						if allocErr != nil {
							release()
							if releaseInput != nil {
								releaseInput()
							}
							return allocErr
						}
						latticeOutput, _, allocErr := allocateFilterPrimitiveAuxiliarySurface(budget, lattice.bounds, &auxiliaryReleases)
						if allocErr != nil {
							release()
							if releaseInput != nil {
								releaseInput()
							}
							return allocErr
						}
						if err := resampleSVGFilterConvolveInput(latticeInput, convolveInput, lattice); err != nil {
							release()
							if releaseInput != nil {
								releaseInput()
							}
							return err
						}
						convolveMatrixRGBA(latticeOutput, latticeInput, kernel, columns, rows, divisor, bias, targetX, targetY, edgeMode, preserveAlpha)
						if err := resampleSVGFilterConvolveOutput(out, latticeOutput, lattice); err != nil {
							release()
							if releaseInput != nil {
								releaseInput()
							}
							return err
						}
					}
				} else {
					// Without an explicit kernelUnitLength, the implicit grid is
					// exactly one pixel in the offscreen bitmap, including when
					// filterRes is specified.
					convolveMatrixRGBA(out, convolveInput, kernel, columns, rows, divisor, bias, targetX, targetY, edgeMode, preserveAlpha)
				}
				if releaseInput != nil {
					releaseInput()
					convertFilterSurfaceColorSpace(out, out, false)
				}
			case "feMorphology":
				radiusX, radiusY, e := parseFilterMorphologyRadiusAttribute(p, budget.svgVersion)
				if e != nil {
					return e
				}
				if radiusX <= 0 || radiusY <= 0 {
					out, release, err = allocatePrimitiveSurface()
					if err != nil {
						return err
					}
					if budget.svgVersion == SVGVersion11 {
						// SVG 1.1 §15.20: zero disables the primitive to transparent black.
						clear(out.Pix)
					} else {
						// Filter Effects Level 1: non-positive radius passes the input through.
						copyFilterSurface(out, in1)
					}
					break
				}
				primitiveUnitsTransform, unitErr := convolvePrimitiveUnitMatrix(n, filter, filterMatrix, ids, budget)
				if unitErr != nil {
					return unitErr
				}
				rasterMatrix, matrixErr := svgFilterRasterMatrix(invocation.context.rasterSpace, primitiveUnitsTransform)
				if matrixErr != nil {
					return matrixErr
				}
				extentX, extentY, extentErr := filterPrimitiveMorphologyExtents(rasterMatrix, radiusX, radiusY)
				if extentErr != nil {
					return extentErr
				}
				if math.Ceil(extentX) > 32 || math.Ceil(extentY) > 32 {
					return fmt.Errorf("SVG filter morphology radius exceeds limit")
				}
				axisAligned := filterPrimitiveAxisAligned(rasterMatrix)
				var radiusDeviceX, radiusDeviceY float64
				if axisAligned {
					radiusDeviceX, radiusDeviceY, e = filterPrimitiveDeviceRadii(rasterMatrix, radiusX, radiusY, false)
					if e != nil {
						return e
					}
				}
				operator, e := parseFilterEnumAttribute(p, "operator", "erode")
				if e != nil {
					return e
				}
				if operator != "erode" && operator != "dilate" {
					return fmt.Errorf("unsupported SVG feMorphology operator %q", operator)
				}
				colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
				if e != nil {
					return e
				}
				// Axis-aligned kernels retain the linear-time separable implementation.
				// General affine kernels sample the transformed primitive-space rectangle.
				rx, ry := int(math.Round(extentX)), int(math.Round(extentY))
				morphologyInput := in1
				var releaseInput func()
				if colorSpace == "linearRGB" && (rx != 0 || ry != 0) {
					morphologyInput, releaseInput, e = allocateAuxiliarySurface()
					if e != nil {
						return e
					}
					convertFilterSurfaceColorSpace(morphologyInput, in1, true)
				}
				out, release, err = allocatePrimitiveSurface()
				if err != nil {
					if releaseInput != nil {
						releaseInput()
					}
					return err
				}
				if solidColor, solid := solidPaintColors[trimSVGWhitespace(p.attrs["in"])]; solid {
					// Solid FillPaint and StrokePaint are infinite constant fields.
					// Reconstruct the output from the computed paint value rather than
					// copying a finite raster: the latter can lose the constant field
					// at a filterRes boundary or during device-to-raster materialization.
					// Morphology of a constant field is the same constant field.
					solidPixel := image.NewRGBA(image.Rect(0, 0, 1, 1))
					solidPixel.Set(0, 0, solidColor)
					if releaseInput != nil {
						convertFilterSurfaceColorSpace(solidPixel, solidPixel, true)
					}
					for y := out.Bounds().Min.Y; y < out.Bounds().Max.Y; y++ {
						for x := out.Bounds().Min.X; x < out.Bounds().Max.X; x++ {
							offset := out.PixOffset(x, y)
							copy(out.Pix[offset:offset+4], solidPixel.Pix[:4])
						}
					}
				} else if axisAligned {
					tmp, releaseTmp, allocErr := allocateAuxiliarySurface()
					if allocErr != nil {
						release()
						if releaseInput != nil {
							releaseInput()
						}
						return allocErr
					}
					morphologyRGBA(out, tmp, morphologyInput, int(math.Round(radiusDeviceX)), int(math.Round(radiusDeviceY)), operator == "dilate")
					releaseTmp()
				} else {
					morphologyRGBAAffine(out, morphologyInput, rasterMatrix, radiusX, radiusY, operator == "dilate")
				}
				if releaseInput != nil {
					releaseInput()
					convertFilterSurfaceColorSpace(out, out, false)
				}
			case "feOffset":
				dx, e := parseFilterNumberAttribute(p, "dx", 0)
				if e != nil {
					return e
				}
				dy, e := parseFilterNumberAttribute(p, "dy", 0)
				if e != nil {
					return e
				}
				unitTransform, unitErr := convolvePrimitiveUnitMatrix(n, filter, filterMatrix, ids, budget)
				if unitErr != nil {
					return unitErr
				}
				deviceDX := unitTransform.a*dx + unitTransform.c*dy
				deviceDY := unitTransform.b*dx + unitTransform.d*dy
				if !finiteMatrixValue(deviceDX) || !finiteMatrixValue(deviceDY) ||
					math.Abs(deviceDX) > float64(dst.Bounds().Dx())*4 || math.Abs(deviceDY) > float64(dst.Bounds().Dy())*4 {
					return fmt.Errorf("SVG filter offset exceeds viewport limit")
				}
				// Filter Effects 1 §10: color-interpolation-filters has no effect on
				// feOffset. Validate the declaration but keep the input surface in
				// its existing color space while resampling it.
				if _, colorErr := filterColorInterpolation(p, filter, inheritedInterpolation); colorErr != nil {
					return colorErr
				}
				rasterDX, rasterDY, rasterErr := svgFilterDeviceVectorToRaster(invocation.context, unitTransform, deviceDX, deviceDY)
				if rasterErr != nil {
					return rasterErr
				}
				out, release, err = allocatePrimitiveSurface()
				if err != nil {
					return err
				}
				offsetRGBAFloat(out, in1, rasterDX, rasterDY)
			case "feFlood":
				col := computedSVGFilterFloodColor(p)
				alpha, e := computedSVGFilterFloodOpacity(p)
				if e != nil {
					return e
				}
				out, release, err = allocatePrimitiveSurface()
				if err != nil {
					return err
				}
				nrgba := color.NRGBAModel.Convert(col).(color.NRGBA)
				nrgba.A = uint8(math.Round(float64(nrgba.A) * alpha))
				for y := out.Bounds().Min.Y; y < out.Bounds().Max.Y; y++ {
					for x := out.Bounds().Min.X; x < out.Bounds().Max.X; x++ {
						blend(out, x, y, nrgba)
					}
				}
			case "feBlend":
				in2, inputErr := lookupSecondaryInput(p.attrs["in2"])
				if inputErr != nil {
					return inputErr
				}
				mode, e := parseFilterEnumAttribute(p, "mode", "normal")
				if e != nil {
					return e
				}
				if mode != "normal" && mode != "multiply" && mode != "screen" && mode != "darken" && mode != "lighten" &&
					mode != "color-dodge" && mode != "color-burn" && mode != "hard-light" && mode != "soft-light" &&
					mode != "difference" && mode != "exclusion" && mode != "overlay" && mode != "hue" && mode != "saturation" &&
					mode != "color" && mode != "luminosity" {
					return fmt.Errorf("unsupported SVG feBlend mode %q", mode)
				}
				colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
				if e != nil {
					return e
				}
				blendA, blendB := in1, in2
				var releaseA, releaseB func()
				if colorSpace == "linearRGB" {
					blendA, releaseA, e = allocateAuxiliarySurface()
					if e != nil {
						return e
					}
					blendB, releaseB, e = allocateAuxiliarySurface()
					if e != nil {
						releaseA()
						return e
					}
					convertFilterSurfaceColorSpace(blendA, in1, true)
					convertFilterSurfaceColorSpace(blendB, in2, true)
				}
				out, release, err = allocatePrimitiveSurface()
				if err != nil {
					if releaseA != nil {
						releaseA()
					}
					if releaseB != nil {
						releaseB()
					}
					return err
				}
				if os.Getenv("GO_SVG_PATTERN_TRACE_ID") != "" {
					for _, point := range []image.Point{{0, 0}, {1, 1}} {
						var aPixel, bPixel color.RGBA
						if point.In(blendA.Bounds()) {
							aPixel = blendA.RGBAAt(point.X, point.Y)
						}
						if point.In(blendB.Bounds()) {
							bPixel = blendB.RGBAAt(point.X, point.Y)
						}
						fmt.Fprintf(os.Stderr, "[pattern-trace] blend-input mode=%s point=%v in1=%#v in2=%#v bounds1=%v bounds2=%v noComposite=%q\n", mode, point, aPixel, bPixel, blendA.Bounds(), blendB.Bounds(), p.attrs["no-composite"])
					}
				}
				traceBackgroundBlend := os.Getenv("GO_SVG_BACKGROUND_TRACE") != ""
				if traceBackgroundBlend {
					for _, point := range []image.Point{{1, 1}, {2, 1}, {1, 2}, {2, 2}} {
						var sourcePixel, backdropPixel color.RGBA
						if point.In(blendA.Bounds()) {
							sourcePixel = blendA.RGBAAt(point.X, point.Y)
						}
						if point.In(blendB.Bounds()) {
							backdropPixel = blendB.RGBAAt(point.X, point.Y)
						}
						fmt.Fprintf(os.Stderr, "[background-blend] input mode=%s raster=%v source=%#v backdrop=%#v\n",
							mode, point, sourcePixel, backdropPixel)
					}
				}
				if p.attrs["no-composite"] == "no-composite" {
					blendFilterSurfacesNoComposite(out, blendA, blendB, mode)
				} else {
					blendFilterSurfaces(out, blendA, blendB, mode)
				}
				if traceBackgroundBlend {
					for _, point := range []image.Point{{1, 1}, {2, 1}, {1, 2}, {2, 2}} {
						var resultPixel color.RGBA
						if point.In(out.Bounds()) {
							resultPixel = out.RGBAAt(point.X, point.Y)
						}
						fmt.Fprintf(os.Stderr, "[background-blend] output mode=%s raster=%v rgba=%#v\n",
							mode, point, resultPixel)
					}
				}
				if os.Getenv("GO_SVG_PATTERN_TRACE_ID") != "" {
					for _, point := range []image.Point{{0, 0}, {1, 1}} {
						var pixel color.RGBA
						if point.In(out.Bounds()) {
							pixel = out.RGBAAt(point.X, point.Y)
						}
						fmt.Fprintf(os.Stderr, "[pattern-trace] blend-output mode=%s point=%v pixel=%#v bounds=%v\n", mode, point, pixel, out.Bounds())
					}
				}
				if releaseA != nil {
					releaseA()
					releaseB()
					convertFilterSurfaceColorSpace(out, out, false)
				}
			case "feComposite":
				in2, inputErr := lookupSecondaryInput(p.attrs["in2"])
				if inputErr != nil {
					return inputErr
				}
				op, enumErr := parseFilterEnumAttribute(p, "operator", "over")
				if enumErr != nil {
					return enumErr
				}
				if op != "over" && op != "in" && op != "out" && op != "atop" && op != "xor" && op != "lighter" && op != "arithmetic" {
					return fmt.Errorf("unsupported SVG feComposite operator %q", op)
				}
				ks := [4]float64{}
				if op == "arithmetic" {
					for i, key := range []string{"k1", "k2", "k3", "k4"} {
						coefficient, parseErr := parseCompositeCoefficientAttribute(p, key)
						if parseErr != nil {
							return parseErr
						}
						ks[i] = coefficient
					}
				}
				colorSpace, e := filterColorInterpolation(p, filter, inheritedInterpolation)
				if e != nil {
					return e
				}
				out, release, err = allocatePrimitiveSurface()
				if err != nil {
					return err
				}
				traceBackgroundComposite := os.Getenv("GO_SVG_BACKGROUND_TRACE") != ""
				if traceBackgroundComposite {
					for _, point := range []image.Point{{1, 1}, {2, 1}, {1, 2}, {2, 2}} {
						var sourcePixel, backdropPixel color.RGBA
						if point.In(in1.Bounds()) {
							sourcePixel = in1.RGBAAt(point.X, point.Y)
						}
						if point.In(in2.Bounds()) {
							backdropPixel = in2.RGBAAt(point.X, point.Y)
						}
						fmt.Fprintf(os.Stderr, "[background-composite] input operator=%s raster=%v in1=%#v in2=%#v colorSpace=%s\n",
							op, point, sourcePixel, backdropPixel, colorSpace)
					}
				}
				if colorSpace == "linearRGB" {
					compositeFilterSurfacesLinearRGB(out, in1, in2, op, ks)
				} else {
					compositeFilterSurfaces(out, in1, in2, op, ks)
				}
				if traceBackgroundComposite {
					for _, point := range []image.Point{{1, 1}, {2, 1}, {1, 2}, {2, 2}} {
						var resultPixel color.RGBA
						if point.In(out.Bounds()) {
							resultPixel = out.RGBAAt(point.X, point.Y)
						}
						fmt.Fprintf(os.Stderr, "[background-composite] output operator=%s raster=%v rgba=%#v\n", op, point, resultPixel)
					}
				}
			case "feSpecularLighting":
				parameters, parseErr := parseSVGFilterLighting(p)
				if parseErr != nil {
					return parseErr
				}
				if colorErr := resolveSVGFilterLightingColor(p, &parameters); colorErr != nil {
					return colorErr
				}
				colorSpace, colorErr := filterColorInterpolation(p, filter, inheritedInterpolation)
				if colorErr != nil {
					return colorErr
				}
				primitiveUnitsTransform, unitErr := convolvePrimitiveUnitMatrix(n, filter, filterMatrix, ids, budget)
				if unitErr != nil {
					return unitErr
				}
				rasterPrimitiveUnitsTransform, rasterErr := svgFilterRasterMatrix(invocation.context.rasterSpace, primitiveUnitsTransform)
				if rasterErr != nil {
					return rasterErr
				}
				if err = renderLightingLattice(parameters, rasterPrimitiveUnitsTransform, colorSpace, true); err != nil {
					return err
				}
			case "feDiffuseLighting":
				parameters, parseErr := parseSVGFilterLighting(p)
				if parseErr != nil {
					return parseErr
				}
				if colorErr := resolveSVGFilterLightingColor(p, &parameters); colorErr != nil {
					return colorErr
				}
				colorSpace, colorErr := filterColorInterpolation(p, filter, inheritedInterpolation)
				if colorErr != nil {
					return colorErr
				}
				primitiveUnitsTransform, unitErr := convolvePrimitiveUnitMatrix(n, filter, filterMatrix, ids, budget)
				if unitErr != nil {
					return unitErr
				}
				rasterPrimitiveUnitsTransform, rasterErr := svgFilterRasterMatrix(invocation.context.rasterSpace, primitiveUnitsTransform)
				if rasterErr != nil {
					return rasterErr
				}
				if err = renderLightingLattice(parameters, rasterPrimitiveUnitsTransform, colorSpace, false); err != nil {
					return err
				}
				primitiveDiffuseOpaque = true
			case "feMerge":
				colorSpace, colorErr := filterColorInterpolation(p, filter, inheritedInterpolation)
				if colorErr != nil {
					return colorErr
				}
				out, release, err = allocatePrimitiveSurface()
				if err != nil {
					return err
				}
				var mergeInputScratch *image.RGBA
				if colorSpace == "linearRGB" {
					mergeInputScratch, _, err = allocateAuxiliarySurface()
					if err != nil {
						release()
						return err
					}
				}
				mergeNodes := 0
				for _, child := range p.children {
					if isSVGFilterInertChildElement(child.name) {
						continue
					}
					if child.name != "feMergeNode" {
						release()
						return fmt.Errorf("%w: feMerge child %s", ErrUnsupportedElement, child.name)
					}
					mergeNodes++
					if mergeNodes > 32 {
						release()
						return ErrDocumentTooComplex
					}
					input := invocation.current
					if trimSVGWhitespace(child.attrs["in"]) != "" {
						input, err = lookup(child.attrs["in"])
						if err != nil {
							release()
							return err
						}
					}
					if mergeInputScratch != nil {
						convertFilterSurfaceColorSpace(mergeInputScratch, input, true)
						input = mergeInputScratch
					}
					mergeFilterSurface(out, input)
				}
				if mergeInputScratch != nil {
					convertFilterSurfaceColorSpace(out, out, false)
				}
			default:
				return fmt.Errorf("%w: filter primitive %s", ErrUnsupportedElement, p.name)
			}
			resultName := trimSVGWhitespace(p.attrs["result"])
			if commitErr := invocation.commitPrimitiveWithFloatDeclaredRegion(out, primitiveRegion, declaredPrimitiveFloatRegion, resultName, release); commitErr != nil {
				return commitErr
			}
			invocation.currentDiffuseOpaque = primitiveDiffuseOpaque
			pendingRelease = nil
			return nil
		}()
		if os.Getenv("GO_SVG_TEMP_PIXEL_TRACE") == "1" {
			used := int64(-1)
			if budget != nil {
				used = budget.usedPixels
			}
			fmt.Fprintf(os.Stderr, "[temporary-pixel-trace] primitive-exit filter=%s index=%d name=%s err=%v used=%d\n",
				ref, primitiveExecutionIndex, p.name, primitiveErr, used)
		}
		if primitiveErr != nil {
			return primitiveErr
		}
		if lastSourceGraphicUse == executionPrimitiveIndex-1 {
			invocation.releaseSourceGraphic()
		}
	}
	// The viewport inverses are constant for the whole filter surface.
	// Build them once and keep clipping in device coordinates.
	var clipInverse affineInverse
	clipInverseOK := !nestedViewportClip
	if nestedViewportClip {
		clipInverse, clipInverseOK = newAffineInverse(clipTransform)
	}
	deviceClip := func(x, y float64) bool {
		if filterRegionClip != nil && !filterRegionClip(x, y) {
			return false
		}
		if nestedViewportClip {
			if !clipInverseOK {
				return false
			}
			ux, uy, ok := clipInverse.point(clipTransform, x, y)
			if !ok || ux < clipX || ux >= clipX+clipWidth || uy < clipY || uy >= clipY+clipHeight {
				return false
			}
		}
		if legacyClipPresent {
			if !legacyClipBounds.valid || !legacyClipInverseOK {
				return false
			}
			ux, uy, ok := legacyClipInverse.point(legacyClipTransform, x, y)
			if !ok || ux < legacyClipBounds.minX || ux >= legacyClipBounds.maxX ||
				uy < legacyClipBounds.minY || uy >= legacyClipBounds.maxY {
				return false
			}
		}
		return true
	}
	if hasFilterRes {
		// Restore the intermediate raster into a budgeted device-space scratch
		// surface before applying the ordinary device-coordinate clip/opacity
		// compositor. The scratch is released on both success and failure.
		deviceScratch, releaseScratch, scratchErr := budget.allocate(dst.Bounds())
		if scratchErr != nil {
			return scratchErr
		}
		defer releaseScratch()
		if compositeErr := compositeSVGFilterRasterSurface(dst, invocation.current, deviceScratch, invocation.context, region, invocation.currentTileFloatRegion, opacity, deviceClip, invocation.currentDiffuseOpaque, func() *backgroundContext {
			if (usesBackgroundImage || usesBackgroundAlpha) && svgFilterOutputUsesScopedBackgroundInput(filter) {
				return backgroundFrame
			}
			return nil
		}(), replaceBackdrop); compositeErr != nil {
			return compositeErr
		}
	} else {
		compositeSVGFilterDeviceSurface(dst, invocation.current, region, opacity, deviceClip, replaceBackdrop)
	}
	return nil
}

func nestedSVGViewportContains(transform matrix, x, y, width, height, px, py float64) bool {
	inverse, ok := newAffineInverse(transform)
	if !ok {
		return false
	}
	ux, uy, ok := inverse.point(transform, px, py)
	return ok && ux >= x && ux < x+width && uy >= y && uy < y+height
}

func svgFilterRegion(viewport image.Rectangle, n, filter *svgNode, m matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64, budgets ...*temporarySurfaceBudget) (image.Rectangle, error) {
	region, _, err := svgFilterRegionWithClip(viewport, n, filter, m, ids, viewportWidth, viewportHeight, budgets...)
	return region, err
}

// svgFilterRegionWithClip returns both the conservative integer allocation
// bounds and the exact transformed filter-region predicate. The integer
// rectangle is appropriate for surface allocation, but it must not be used
// as the final paint clip: floor/ceil expansion otherwise lets edge pixels
// outside a fractional filter region receive partially sampled output.
// svgFilterUserSpaceTargetMatrix maps the referencing element's current
// user coordinate system into device space. A nested SVG has already had its
// viewport transform composed by applySVGFilter; other targets contribute
// their own transform here. SVG 2's supplemental use x/y translation is
// applied after the use transform and therefore belongs to this same matrix.
func svgFilterUserSpaceTargetMatrix(target *svgNode, parent matrix, viewportWidth, viewportHeight float64,
	budget *temporarySurfaceBudget) (matrix, error) {
	if target == nil {
		return matrix{}, fmt.Errorf("SVG filter coordinate system requires a target node")
	}
	base := parent
	if target.name != "svg" {
		// Use the same transform-origin/transform-box-aware computation as
		// renderNode. A filter is evaluated before the target transform is
		// applied to SourceGraphic, but its spatial paint servers must still
		// sample in the target's complete local-to-device coordinate system.
		parentStyle := inheritedSVGStyleForNode(target.parent)
		targetStyle := styleForWithBudget(target, parentStyle, budget)
		xHeight, err := svgComputedFontXHeight(targetStyle, budget)
		if err != nil {
			return matrix{}, err
		}
		targetStyle.xHeight = xHeight
		local, err := nodeTransformWithContext(target, nil, make(map[string]bool),
			viewportWidth, viewportHeight, targetStyle.fontSize, rootComputedFontSizeWithBudget(target, budget),
			budget, parentStyle, floatBounds{}, false)
		if err != nil {
			return matrix{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
		}
		base, err = multiplyFiniteMatrices(base, local)
		if err != nil {
			return matrix{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
		}
	}
	if target.name == "use" {
		parentStyle := inheritedSVGStyleForNode(target.parent)
		targetStyle := styleFor(target, parentStyle)
		xHeight, err := svgComputedFontXHeight(targetStyle, budget)
		if err != nil {
			return matrix{}, err
		}
		targetStyle.xHeight = xHeight
		placement, err := svgUseSupplementalTransform(target, viewportWidth, viewportHeight,
			targetStyle.fontSize, rootComputedFontSize(target), targetStyle.xHeight)
		if err != nil {
			return matrix{}, err
		}
		base, err = multiplyFiniteMatrices(base, placement)
		if err != nil {
			return matrix{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
		}
	}
	return base, nil
}

func svgFilterRegionWithClip(viewport image.Rectangle, n, filter *svgNode, m matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64, budgets ...*temporarySurfaceBudget) (image.Rectangle, func(float64, float64) bool, error) {
	return svgFilterRegionWithClipAndGeometry(viewport, n, filter, m, ids, viewportWidth, viewportHeight, nil, budgets...)
}

func svgFilterRegionWithClipAndGeometry(viewport image.Rectangle, n, filter *svgNode, m matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64, geometry *svgFilterRasterGeometry, budgets ...*temporarySurfaceBudget) (image.Rectangle, func(float64, float64) bool, error) {
	var budget *temporarySurfaceBudget
	if len(budgets) > 0 {
		budget = budgets[0]
	}
	if n == nil {
		return image.Rectangle{}, nil, fmt.Errorf("SVG filter region requires a target node")
	}
	if filter == nil {
		return image.Rectangle{}, nil, fmt.Errorf("SVG filter region requires a filter node")
	}
	effectiveFilter, err := resolveSVGFilterInheritance(filter, ids)
	if err != nil {
		return image.Rectangle{}, nil, err
	}
	filter = effectiveFilter
	units, err := parseFilterEnumAttribute(filter, "filterUnits", "objectBoundingBox")
	if err != nil {
		return image.Rectangle{}, nil, err
	}
	if units != "objectBoundingBox" && units != "userSpaceOnUse" {
		return image.Rectangle{}, nil, fmt.Errorf("unsupported filterUnits %q", units)
	}
	// Validate explicit values before geometry can short-circuit an empty target.
	for _, key := range []string{"x", "y", "width", "height"} {
		raw := trimSVGWhitespace(filter.attrs[key])
		if raw == "" {
			continue
		}
		if strings.HasSuffix(raw, "%") {
			raw = trimSVGWhitespace(strings.TrimSuffix(raw, "%"))
			if raw == "" {
				return image.Rectangle{}, nil, fmt.Errorf("invalid SVG filter number %q", filter.attrs[key])
			}
		}
		if _, err := parseFilterNumber(raw, 0); err != nil {
			return image.Rectangle{}, nil, err
		}
	}
	bounds, err := nodeGeometryBounds(n, ids, make(map[string]bool), budget)
	if err != nil {
		return image.Rectangle{}, nil, err
	}
	if !bounds.valid || bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY {
		return image.Rectangle{}, nil, nil
	}
	width, height := bounds.maxX-bounds.minX, bounds.maxY-bounds.minY
	var base matrix
	if units == "userSpaceOnUse" {
		base, err = svgFilterUserSpaceTargetMatrix(n, m, viewportWidth, viewportHeight, budget)
		if err != nil {
			return image.Rectangle{}, nil, err
		}
	} else {
		target := identity()
		if n.name != "svg" {
			target, err = nodeTransform(n)
			if err != nil {
				return image.Rectangle{}, nil, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
			}
		}
		base, err = multiplyFiniteMatrices(m, target)
		if err != nil {
			return image.Rectangle{}, nil, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
		}
		base, err = multiplyFiniteMatrices(base, matrix{a: width, d: height, e: bounds.minX, f: bounds.minY})
		if err != nil {
			return image.Rectangle{}, nil, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
		}
	}
	// Percentages in userSpaceOnUse are based on the active viewport's
	// viewBox extents. The viewBox transform accounts for its minimum values;
	// they must not be added to percentage-derived x/y coordinates.
	percentWidth, percentHeight := width, height
	if units == "userSpaceOnUse" {
		percentWidth, percentHeight = viewportWidth, viewportHeight
	}
	originX, originY := 0.0, 0.0
	if units == "userSpaceOnUse" && budget != nil {
		originX, originY = budget.viewportOriginX, budget.viewportOriginY
	}
	value := func(key string, fallback, axis float64) (float64, error) {
		raw := trimSVGWhitespace(filter.attrs[key])
		if raw == "" {
			return fallback, nil
		}
		if strings.HasSuffix(raw, "%") {
			v, err := parseFilterNumber(trimSVGWhitespace(strings.TrimSuffix(raw, "%")), 0)
			if err != nil {
				return 0, err
			}
			resolved := v / 100 * axis
			if units == "userSpaceOnUse" && (key == "x" || key == "y") {
				if key == "x" {
					resolved += originX
				} else {
					resolved += originY
				}
			}
			return resolved, nil
		}
		return parseFilterNumber(raw, 0)
	}
	// FilterUnits=objectBoundingBox expresses the default region in
	// normalized object-bounding-box coordinates. The base matrix below
	// applies the target width/height exactly once.
	xFallback, yFallback := -0.1, -0.1
	wFallback, hFallback := 1.2, 1.2
	if units == "userSpaceOnUse" {
		xFallback, yFallback = originX-0.1*viewportWidth, originY-0.1*viewportHeight
		wFallback, hFallback = 1.2*viewportWidth, 1.2*viewportHeight
	}
	x, err := value("x", xFallback, percentWidth)
	if err != nil {
		return image.Rectangle{}, nil, err
	}
	y, err := value("y", yFallback, percentHeight)
	if err != nil {
		return image.Rectangle{}, nil, err
	}
	w, err := value("width", wFallback, percentWidth)
	if err != nil {
		return image.Rectangle{}, nil, err
	}
	h, err := value("height", hFallback, percentHeight)
	if err != nil {
		return image.Rectangle{}, nil, err
	}
	if w <= 0 || h <= 0 {
		return image.Rectangle{}, nil, nil
	}
	if geometry != nil {
		*geometry = svgFilterRasterGeometry{filterToDevice: base, x: x, y: y, width: w, height: h, valid: true}
	}
	deviceBounds, valid := transformedFilterBounds(base, x, y, w, h)
	if !valid {
		return image.Rectangle{}, nil, fmt.Errorf("non-finite SVG filter region")
	}
	minX := math.Max(float64(viewport.Min.X), deviceBounds.minX)
	minY := math.Max(float64(viewport.Min.Y), deviceBounds.minY)
	maxX := math.Min(float64(viewport.Max.X), deviceBounds.maxX)
	maxY := math.Min(float64(viewport.Max.Y), deviceBounds.maxY)
	if maxX <= minX || maxY <= minY {
		return image.Rectangle{}, nil, nil
	}
	region := image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY))).Intersect(viewport)
	inverse, invertible := newAffineInverse(base)
	clip := func(px, py float64) bool {
		if !invertible {
			return false
		}
		ux, uy, ok := inverse.point(base, px, py)
		return ok && ux >= x && ux < x+w && uy >= y && uy < y+h
	}
	return region, clip, nil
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
// primitives use the complete filter region. feTile is a special case: its
// output may be larger than its source tile, so it also defaults to the full
// Filter region. An empty feMerge has no referenced nodes and uses that region.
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
		name := trimSVGWhitespace(raw)
		if name == "" {
			return
		}
		inputs = append(inputs, name)
	}
	// Only these primitives consume in2. Input-region planning resolves an
	// omitted input slot against CURRENT, matching the region fallback used for
	// omitted primary inputs. Primitive validation remains responsible for
	// reporting a missing required in2 attribute on malformed primitives.
	twoInput := primitive.name == "feBlend" || primitive.name == "feComposite" || primitive.name == "feDisplacementMap"
	if twoInput {
		if trimSVGWhitespace(primitive.attrs["in"]) == "" {
			inputs = append(inputs, "CURRENT")
		} else {
			addInput(primitive.attrs["in"])
		}
		if trimSVGWhitespace(primitive.attrs["in2"]) == "" {
			inputs = append(inputs, "CURRENT")
		} else {
			addInput(primitive.attrs["in2"])
		}
	} else {
		addInput(primitive.attrs["in"])
	}
	if primitive.name == "feMerge" {
		inputs = inputs[:0]
		for _, child := range primitive.children {
			if child.name == "feMergeNode" {
				if trimSVGWhitespace(child.attrs["in"]) == "" {
					inputs = append(inputs, "CURRENT")
				} else {
					addInput(child.attrs["in"])
				}
			}
		}
	}
	if len(inputs) == 0 {
		// feMerge permits zero feMergeNode children. With no referenced
		// inputs its default primitive subregion is the complete filter
		// region, not the preceding primitive's region.
		if primitive.name == "feMerge" {
			return filterRegion
		}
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

// floatBoundsFromRect converts a raster rectangle to exact edge coordinates.
func floatBoundsFromRect(region image.Rectangle) floatBounds {
	if region.Empty() {
		return floatBounds{}
	}
	return floatBounds{
		minX: float64(region.Min.X), minY: float64(region.Min.Y),
		maxX: float64(region.Max.X), maxY: float64(region.Max.Y), valid: true,
	}
}

func unionFloatBounds(a, b floatBounds) floatBounds {
	if !a.finite() || a.maxX == a.minX || a.maxY == a.minY {
		return b
	}
	if !b.finite() || b.maxX == b.minX || b.maxY == b.minY {
		return a
	}
	return floatBounds{
		minX: math.Min(a.minX, b.minX), minY: math.Min(a.minY, b.minY),
		maxX: math.Max(a.maxX, b.maxX), maxY: math.Max(a.maxY, b.maxY), valid: true,
	}
}

// floatBoundsOutwardRect converts exact float geometry into a conservative
// integer raster clip. It is intentionally the final quantization boundary.
func floatBoundsOutwardRectUnclipped(bounds floatBounds) image.Rectangle {
	if !bounds.finite() || bounds.maxX < bounds.minX || bounds.maxY < bounds.minY {
		return image.Rectangle{}
	}
	limit := float64(int(^uint(0) >> 1))
	if bounds.minX < -limit || bounds.minY < -limit || bounds.maxX > limit || bounds.maxY > limit {
		return image.Rectangle{}
	}
	minX, minY := int(math.Floor(bounds.minX)), int(math.Floor(bounds.minY))
	maxX, maxY := int(math.Ceil(bounds.maxX)), int(math.Ceil(bounds.maxY))
	// Zero-width/height declared subregions retain their location because
	// feTile uses that degenerate rectangle as named-result metadata.
	if bounds.maxX == bounds.minX {
		maxX = minX
	}
	if bounds.maxY == bounds.minY {
		maxY = minY
	}
	return image.Rect(minX, minY, maxX, maxY)
}

// floatBoundsOutwardRect clips only at the raster allocation boundary.
func floatBoundsOutwardRect(bounds floatBounds, clip image.Rectangle) image.Rectangle {
	return floatBoundsOutwardRectUnclipped(bounds).Intersect(clip)
}

// filterPrimitiveInputFloatRegion mirrors the SVG input dependency rules of
// filterPrimitiveInputRegion while retaining fractional subregion edges.
func filterPrimitiveInputFloatRegion(primitive *svgNode, current, filterRegion floatBounds, named map[string]floatBounds) floatBounds {
	if primitive == nil {
		return filterRegion
	}
	switch primitive.name {
	case "feFlood", "feImage", "feTurbulence", "feTile":
		return filterRegion
	}
	inputs := make([]string, 0, 3)
	addInput := func(raw string) {
		name := trimSVGWhitespace(raw)
		if name != "" {
			inputs = append(inputs, name)
		}
	}
	twoInput := primitive.name == "feBlend" || primitive.name == "feComposite" || primitive.name == "feDisplacementMap"
	if twoInput {
		if trimSVGWhitespace(primitive.attrs["in"]) == "" {
			inputs = append(inputs, "CURRENT")
		} else {
			addInput(primitive.attrs["in"])
		}
		if trimSVGWhitespace(primitive.attrs["in2"]) == "" {
			inputs = append(inputs, "CURRENT")
		} else {
			addInput(primitive.attrs["in2"])
		}
	} else {
		addInput(primitive.attrs["in"])
	}
	if primitive.name == "feMerge" {
		inputs = inputs[:0]
		for _, child := range primitive.children {
			if child.name == "feMergeNode" {
				if trimSVGWhitespace(child.attrs["in"]) == "" {
					inputs = append(inputs, "CURRENT")
				} else {
					addInput(child.attrs["in"])
				}
			}
		}
	}
	if len(inputs) == 0 {
		if primitive.name == "feMerge" {
			return filterRegion
		}
		return current
	}
	var union floatBounds
	resolved := false
	for _, name := range inputs {
		var subregion floatBounds
		switch name {
		case "CURRENT":
			subregion = current
		case "SourceGraphic", "SourceAlpha", "BackgroundImage", "BackgroundAlpha", "FillPaint", "StrokePaint":
			subregion = filterRegion
		default:
			value, ok := named[name]
			if !ok {
				subregion = current
			} else {
				subregion = value
			}
		}
		if !resolved {
			union, resolved = subregion, true
		} else {
			union = unionFloatBounds(union, subregion)
		}
	}
	if !resolved {
		return current
	}
	return intersectFloatBounds(union, filterRegion)
}

// svgFilterPrimitiveRegion resolves an explicit primitive subregion. The
// renderer keeps full-size intermediate surfaces for predictable memory
// accounting, then clears pixels outside this bounded rectangle.
// filterPrimitiveDefaultBounds maps a device-space input subregion back into
// the primitive coordinate system. Transforming all four corners is required
// because rotation and skew turn an axis-aligned rectangle into a quadrilateral.
// filterPrimitiveDefaultBoundsFromFloat maps an exact input subregion back
// into primitive coordinates. Keeping this operation in float space is
// essential for filterRes: raster rectangles are conservative pixel clips,
// not the geometric subregions from which omitted primitive attributes inherit.
func filterPrimitiveDefaultBoundsFromFloat(region floatBounds, transform matrix) (floatBounds, error) {
	var bounds floatBounds
	if !region.finite() {
		return bounds, fmt.Errorf("invalid filter input subregion bounds")
	}
	if region.maxX == region.minX || region.maxY == region.minY {
		return bounds, nil
	}
	inverse, ok := newAffineInverse(transform)
	if !ok {
		return bounds, fmt.Errorf("cannot map filter input subregion through a non-invertible primitive transform")
	}
	for _, point := range [][2]float64{
		{region.minX, region.minY},
		{region.maxX, region.minY},
		{region.maxX, region.maxY},
		{region.minX, region.maxY},
	} {
		x, y, valid := inverse.point(transform, point[0], point[1])
		if !valid {
			return floatBounds{}, fmt.Errorf("non-finite filter input subregion inverse transform")
		}
		bounds.addPoint(x, y)
	}
	if !bounds.finite() || !bounds.usable() {
		return floatBounds{}, fmt.Errorf("invalid filter input subregion bounds")
	}
	return bounds, nil
}

// filterPrimitiveDefaultBounds is the integer-raster compatibility adapter.
// New filterRes execution paths should pass their retained float subregion
// directly to filterPrimitiveDefaultBoundsFromFloat instead.
func filterPrimitiveDefaultBounds(region image.Rectangle, transform matrix) (floatBounds, error) {
	if region.Empty() {
		return floatBounds{}, nil
	}
	return filterPrimitiveDefaultBoundsFromFloat(floatBounds{
		minX: float64(region.Min.X), minY: float64(region.Min.Y),
		maxX: float64(region.Max.X), maxY: float64(region.Max.Y), valid: true,
	}, transform)
}

func svgFilterPrimitiveRegion(viewport, filterRegion, defaultRegion image.Rectangle, target, filter, primitive *svgNode, m matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64, budgets ...*temporarySurfaceBudget) (image.Rectangle, error) {
	return svgFilterPrimitiveRegionMode(viewport, filterRegion, defaultRegion, target, filter, primitive, m, ids, viewportWidth, viewportHeight, true, budgets...)
}

// svgFilterPrimitiveDeclaredRegion returns the primitive's geometric subregion
// before Filter Region clipping. feTile needs this rectangle as its stable
// period and phase origin even when only part of its pixels remain available.
func svgFilterPrimitiveDeclaredRegion(viewport, filterRegion, defaultRegion image.Rectangle, target, filter, primitive *svgNode, m matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64, budgets ...*temporarySurfaceBudget) (image.Rectangle, error) {
	return svgFilterPrimitiveRegionMode(viewport, filterRegion, defaultRegion, target, filter, primitive, m, ids, viewportWidth, viewportHeight, false, budgets...)
}

func svgFilterPrimitiveRegionMode(viewport, filterRegion, defaultRegion image.Rectangle, target, filter, primitive *svgNode, m matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64, clipToFilter bool, budgets ...*temporarySurfaceBudget) (image.Rectangle, error) {
	var budget *temporarySurfaceBudget
	if len(budgets) > 0 {
		budget = budgets[0]
	}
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
	units, unitsErr := parseFilterEnumAttribute(filter, "primitiveUnits", "userSpaceOnUse")
	if unitsErr != nil {
		return image.Rectangle{}, unitsErr
	}
	if units != "userSpaceOnUse" && units != "objectBoundingBox" {
		return image.Rectangle{}, fmt.Errorf("unsupported primitiveUnits %q", units)
	}
	// Validate explicit primitive-region numbers before empty clipping or
	// geometry can short-circuit the calculation. Percentages are parsed
	// here without resolving their axis-dependent values.
	for _, key := range []string{"x", "y", "width", "height"} {
		raw := trimSVGWhitespace(primitive.attrs[key])
		if raw == "" {
			continue
		}
		if strings.HasSuffix(raw, "%") {
			raw = trimSVGWhitespace(strings.TrimSuffix(raw, "%"))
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
	clippedFilterRegion := filterRegion.Intersect(viewport)
	if clippedFilterRegion.Empty() {
		return image.Rectangle{}, nil
	}
	if trimSVGWhitespace(primitive.attrs["x"]) == "" && trimSVGWhitespace(primitive.attrs["y"]) == "" && trimSVGWhitespace(primitive.attrs["width"]) == "" && trimSVGWhitespace(primitive.attrs["height"]) == "" {
		if clipToFilter {
			return defaultRegion.Intersect(clippedFilterRegion).Intersect(viewport), nil
		}
		return defaultRegion, nil
	}
	bounds, err := nodeGeometryBounds(target, ids, make(map[string]bool), budget)
	if err != nil {
		return image.Rectangle{}, err
	}
	if !bounds.valid || bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY {
		return image.Rectangle{}, nil
	}
	var base matrix
	if units == "userSpaceOnUse" {
		base, err = svgFilterUserSpaceTargetMatrix(target, m, viewportWidth, viewportHeight, budget)
		if err != nil {
			return image.Rectangle{}, err
		}
	} else {
		// The caller matrix may already contain a nested SVG viewport mapping.
		// Resolve the target transform through the shared context-aware helper
		// before applying the object-bounding-box coordinate mapping.
		base, err = svgFilterUserSpaceTargetMatrix(target, m, viewportWidth, viewportHeight, budget)
		if err != nil {
			return image.Rectangle{}, err
		}
		base, err = multiplyFiniteMatrices(base, matrix{a: bounds.maxX - bounds.minX, d: bounds.maxY - bounds.minY, e: bounds.minX, f: bounds.minY})
		if err != nil {
			return image.Rectangle{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
		}
	}
	width, height := bounds.maxX-bounds.minX, bounds.maxY-bounds.minY
	percentWidth, percentHeight := width, height
	if units == "userSpaceOnUse" {
		percentWidth, percentHeight = viewportWidth, viewportHeight
	}
	originX, originY := 0.0, 0.0
	if budget != nil {
		originX, originY = budget.viewportOriginX, budget.viewportOriginY
	}
	value := func(key string, fallback, axis float64) (float64, error) {
		raw := trimSVGWhitespace(primitive.attrs[key])
		if raw == "" {
			return fallback, nil
		}
		if strings.HasSuffix(raw, "%") {
			v, e := parseFilterNumber(trimSVGWhitespace(strings.TrimSuffix(raw, "%")), 0)
			if e != nil {
				return 0, e
			}
			if units == "objectBoundingBox" {
				return v / 100, nil
			}
			// Percentage coordinates start at the active viewport origin;
			// percentage lengths use only its extent.
			resolved := v * axis / 100
			if units == "userSpaceOnUse" && (key == "x" || key == "y") {
				if key == "x" {
					resolved += originX
				} else {
					resolved += originY
				}
			}
			return resolved, nil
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
		if trimSVGWhitespace(primitive.attrs[key]) == "" {
			needsInputDefaults = true
			break
		}
	}
	if needsInputDefaults {
		var inverseErr error
		inputDefaultRegion := defaultRegion
		if clipToFilter {
			inputDefaultRegion = inputDefaultRegion.Intersect(clippedFilterRegion)
		}
		defaultBounds, inverseErr = filterPrimitiveDefaultBounds(inputDefaultRegion, base)
		if inverseErr != nil {
			return image.Rectangle{}, inverseErr
		}
	}
	// base includes the target object-box mapping for objectBoundingBox, so
	// these inverse-mapped defaults are normalized coordinates in that mode.
	xFallback, yFallback := defaultBounds.minX, defaultBounds.minY
	wFallback, hFallback := defaultBounds.maxX-defaultBounds.minX, defaultBounds.maxY-defaultBounds.minY
	x, e := value("x", xFallback, percentWidth)
	if e != nil {
		return image.Rectangle{}, e
	}
	y, e := value("y", yFallback, percentHeight)
	if e != nil {
		return image.Rectangle{}, e
	}
	w, e := value("width", wFallback, percentWidth)
	if e != nil {
		return image.Rectangle{}, e
	}
	h, e := value("height", hFallback, percentHeight)
	if e != nil {
		return image.Rectangle{}, e
	}
	if w <= 0 || h <= 0 {
		return image.Rectangle{}, nil
	}
	b, valid := transformedFilterBounds(base, x, y, w, h)
	if !valid {
		return image.Rectangle{}, fmt.Errorf("non-finite SVG filter primitive region")
	}
	minX, minY, maxX, maxY := b.minX, b.minY, b.maxX, b.maxY
	if clipToFilter {
		minX = math.Max(float64(clippedFilterRegion.Min.X), minX)
		minY = math.Max(float64(clippedFilterRegion.Min.Y), minY)
		maxX = math.Min(float64(clippedFilterRegion.Max.X), maxX)
		maxY = math.Min(float64(clippedFilterRegion.Max.Y), maxY)
	}
	if maxX <= minX || maxY <= minY {
		return image.Rectangle{}, nil
	}
	limit := float64(int(^uint(0) >> 1))
	if minX < -limit || minY < -limit || maxX > limit || maxY > limit {
		return image.Rectangle{}, fmt.Errorf("SVG filter primitive region exceeds integer bounds")
	}
	rasterBounds := image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY)))
	if clipToFilter {
		return rasterBounds.Intersect(viewport), nil
	}
	return rasterBounds, nil
}

func svgFilterPrimitiveFloatRegionMode(viewport, filterRegion, defaultRegion floatBounds, target, filter, primitive *svgNode, m matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64, clipToFilter bool, budgets ...*temporarySurfaceBudget) (floatBounds, error) {
	var budget *temporarySurfaceBudget
	if len(budgets) > 0 {
		budget = budgets[0]
	}
	if target == nil {
		return floatBounds{}, fmt.Errorf("SVG filter primitive region requires a target node")
	}
	if filter == nil {
		return floatBounds{}, fmt.Errorf("SVG filter primitive region requires a filter node")
	}
	if primitive == nil {
		return floatBounds{}, fmt.Errorf("SVG filter primitive region requires a primitive node")
	}
	// Validate filter-level units even when clipping leaves no pixels to draw.
	units, unitsErr := parseFilterEnumAttribute(filter, "primitiveUnits", "userSpaceOnUse")
	if unitsErr != nil {
		return floatBounds{}, unitsErr
	}
	if units != "userSpaceOnUse" && units != "objectBoundingBox" {
		return floatBounds{}, fmt.Errorf("unsupported primitiveUnits %q", units)
	}
	// Validate explicit primitive-region numbers before empty clipping or
	// geometry can short-circuit the calculation. Percentages are parsed
	// here without resolving their axis-dependent values.
	for _, key := range []string{"x", "y", "width", "height"} {
		raw := trimSVGWhitespace(primitive.attrs[key])
		if raw == "" {
			continue
		}
		if strings.HasSuffix(raw, "%") {
			raw = trimSVGWhitespace(strings.TrimSuffix(raw, "%"))
			if raw == "" {
				return floatBounds{}, fmt.Errorf("invalid SVG filter number %q", primitive.attrs[key])
			}
		}
		if _, err := parseFilterNumber(raw, 0); err != nil {
			return floatBounds{}, err
		}
	}
	// Keep all subsequent floating-point-to-integer conversions bounded by the
	// actual destination. Callers normally pass an already-clipped filter
	// region, but intersect here as a defensive invariant for direct callers
	// and future filter-region implementations.
	clippedFilterRegion := intersectFloatBounds(filterRegion, viewport)
	if !clippedFilterRegion.usable() {
		return floatBounds{}, nil
	}
	if trimSVGWhitespace(primitive.attrs["x"]) == "" && trimSVGWhitespace(primitive.attrs["y"]) == "" && trimSVGWhitespace(primitive.attrs["width"]) == "" && trimSVGWhitespace(primitive.attrs["height"]) == "" {
		// An feOffset moves its input subregion along with its pixels. Keeping
		// the unshifted input bounds here clips the fractional destination edge
		// before offsetRGBAFloat can interpolate it (for example dx=0.5).
		if primitive.name == "feOffset" {
			dx, offsetErr := parseFilterNumberAttribute(primitive, "dx", 0)
			if offsetErr != nil {
				return floatBounds{}, offsetErr
			}
			dy, offsetErr := parseFilterNumberAttribute(primitive, "dy", 0)
			if offsetErr != nil {
				return floatBounds{}, offsetErr
			}
			dx, dy = m.a*dx+m.c*dy, m.b*dx+m.d*dy
			if !finiteMatrixValue(dx) || !finiteMatrixValue(dy) {
				return floatBounds{}, fmt.Errorf("non-finite SVG feOffset primitive region")
			}
			shifted := defaultRegion
			if shifted.valid {
				shifted.minX += dx
				shifted.maxX += dx
				shifted.minY += dy
				shifted.maxY += dy
			}
			if clipToFilter {
				return intersectFloatBounds(shifted, clippedFilterRegion), nil
			}
			return shifted, nil
		}
		if clipToFilter {
			return intersectFloatBounds(defaultRegion, clippedFilterRegion), nil
		}
		return defaultRegion, nil
	}
	bounds, err := nodeGeometryBounds(target, ids, make(map[string]bool), budget)
	if err != nil {
		return floatBounds{}, err
	}
	if !bounds.valid || bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY {
		return floatBounds{}, nil
	}
	var base matrix
	if units == "userSpaceOnUse" {
		// Keep the float resolver aligned with the integer production path:
		// nested SVG viewport transforms are already part of m, while ordinary
		// targets need the full context-aware local transform (including CSS
		// transform-origin/transform-box handling).
		base, err = svgFilterUserSpaceTargetMatrix(target, m, viewportWidth, viewportHeight, budget)
		if err != nil {
			return floatBounds{}, err
		}
	} else {
		// Match the integer resolver and renderer transform contract.
		base, err = svgFilterUserSpaceTargetMatrix(target, m, viewportWidth, viewportHeight, budget)
		if err != nil {
			return floatBounds{}, err
		}
		base, err = multiplyFiniteMatrices(base, matrix{a: bounds.maxX - bounds.minX, d: bounds.maxY - bounds.minY, e: bounds.minX, f: bounds.minY})
		if err != nil {
			return floatBounds{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
		}
	}
	width, height := bounds.maxX-bounds.minX, bounds.maxY-bounds.minY
	percentWidth, percentHeight := width, height
	if units == "userSpaceOnUse" {
		percentWidth, percentHeight = viewportWidth, viewportHeight
	}
	originX, originY := 0.0, 0.0
	if budget != nil {
		originX, originY = budget.viewportOriginX, budget.viewportOriginY
	}
	value := func(key string, fallback, axis float64) (float64, error) {
		raw := trimSVGWhitespace(primitive.attrs[key])
		if raw == "" {
			return fallback, nil
		}
		if strings.HasSuffix(raw, "%") {
			v, e := parseFilterNumber(trimSVGWhitespace(strings.TrimSuffix(raw, "%")), 0)
			if e != nil {
				return 0, e
			}
			if units == "objectBoundingBox" {
				return v / 100, nil
			}
			// Percentage coordinates start at the active viewport origin;
			// percentage lengths use only its extent.
			resolved := v * axis / 100
			if units == "userSpaceOnUse" && (key == "x" || key == "y") {
				if key == "x" {
					resolved += originX
				} else {
					resolved += originY
				}
			}
			return resolved, nil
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
		if trimSVGWhitespace(primitive.attrs[key]) == "" {
			needsInputDefaults = true
			break
		}
	}
	if needsInputDefaults {
		var inverseErr error
		inputDefaultRegion := defaultRegion
		if clipToFilter {
			inputDefaultRegion = intersectFloatBounds(inputDefaultRegion, clippedFilterRegion)
		}
		defaultBounds, inverseErr = filterPrimitiveDefaultBoundsFromFloat(inputDefaultRegion, base)
		if inverseErr != nil {
			return floatBounds{}, inverseErr
		}
	}
	// base includes the target object-box mapping for objectBoundingBox, so
	// these inverse-mapped defaults are normalized coordinates in that mode.
	xFallback, yFallback := defaultBounds.minX, defaultBounds.minY
	wFallback, hFallback := defaultBounds.maxX-defaultBounds.minX, defaultBounds.maxY-defaultBounds.minY
	x, e := value("x", xFallback, percentWidth)
	if e != nil {
		return floatBounds{}, e
	}
	y, e := value("y", yFallback, percentHeight)
	if e != nil {
		return floatBounds{}, e
	}
	w, e := value("width", wFallback, percentWidth)
	if e != nil {
		return floatBounds{}, e
	}
	h, e := value("height", hFallback, percentHeight)
	if e != nil {
		return floatBounds{}, e
	}
	if w <= 0 || h <= 0 {
		return floatBounds{}, nil
	}
	b, valid := transformedFilterBounds(base, x, y, w, h)
	if !valid {
		return floatBounds{}, fmt.Errorf("non-finite SVG filter primitive region")
	}
	minX, minY, maxX, maxY := b.minX, b.minY, b.maxX, b.maxY
	if clipToFilter {
		minX = math.Max(clippedFilterRegion.minX, minX)
		minY = math.Max(clippedFilterRegion.minY, minY)
		maxX = math.Min(clippedFilterRegion.maxX, maxX)
		maxY = math.Min(clippedFilterRegion.maxY, maxY)
	}
	if maxX <= minX || maxY <= minY {
		return floatBounds{}, nil
	}
	result := floatBounds{minX: minX, minY: minY, maxX: maxX, maxY: maxY, valid: true}
	if !result.usable() {
		return floatBounds{}, fmt.Errorf("invalid SVG filter primitive float region")
	}
	if clipToFilter {
		return intersectFloatBounds(result, intersectFloatBounds(clippedFilterRegion, viewport)), nil
	}
	return result, nil
}

func svgFilterRasterPrimitiveFloatRegionMode(context svgFilterSurfaceContext, defaultRegion floatBounds, target, filter, primitive *svgNode, userToDevice matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64, clipToFilter bool, budget *temporarySurfaceBudget) (floatBounds, error) {
	rasterMatrix, err := svgFilterRasterMatrix(context.rasterSpace, userToDevice)
	if err != nil {
		return floatBounds{}, err
	}
	viewport := floatBoundsFromRect(context.rasterBounds())
	return svgFilterPrimitiveFloatRegionMode(viewport, viewport, defaultRegion, target, filter, primitive, rasterMatrix, ids, viewportWidth, viewportHeight, clipToFilter, budget)
}

func svgFilterRasterPrimitiveFloatRegion(context svgFilterSurfaceContext, defaultRegion floatBounds, target, filter, primitive *svgNode, userToDevice matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64, budget *temporarySurfaceBudget) (floatBounds, error) {
	return svgFilterRasterPrimitiveFloatRegionMode(context, defaultRegion, target, filter, primitive, userToDevice, ids, viewportWidth, viewportHeight, true, budget)
}

func svgFilterRasterPrimitiveDeclaredFloatRegion(context svgFilterSurfaceContext, defaultRegion floatBounds, target, filter, primitive *svgNode, userToDevice matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64, budget *temporarySurfaceBudget) (floatBounds, error) {
	return svgFilterRasterPrimitiveFloatRegionMode(context, defaultRegion, target, filter, primitive, userToDevice, ids, viewportWidth, viewportHeight, false, budget)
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
	if dst == nil || src == nil {
		return fmt.Errorf("SVG feImage requires a raster source and destination")
	}
	region = region.Intersect(dst.Bounds())
	bounds := src.Bounds()

	fields := strings.FieldsFunc(preserveAspectRatio, func(r rune) bool { return r == ' ' || r == '\t' || r == '\n' || r == '\r' })
	deferred := len(fields) > 0 && fields[0] == "defer"
	if deferred {
		fields = fields[1:]
		if len(fields) == 0 {
			return fmt.Errorf("SVG feImage preserveAspectRatio defer requires an alignment value")
		}
	}
	align, mode := "xMidYMid", "meet"
	if len(fields) > 0 {
		align = fields[0]
	}
	if len(fields) > 1 {
		mode = fields[1]
	}
	if len(fields) > 2 {
		return fmt.Errorf("invalid SVG feImage preserveAspectRatio")
	}
	if align != "none" && align != "xMinYMin" && align != "xMidYMin" && align != "xMaxYMin" &&
		align != "xMinYMid" && align != "xMidYMid" && align != "xMaxYMid" &&
		align != "xMinYMax" && align != "xMidYMax" && align != "xMaxYMax" {
		return fmt.Errorf("invalid SVG feImage preserveAspectRatio alignment %q", align)
	}
	if mode != "meet" && mode != "slice" {
		return fmt.Errorf("invalid SVG feImage preserveAspectRatio mode %q", mode)
	}
	// The optional meetOrSlice token is ignored when align is none.

	// Invalid presentation attributes must be rejected even when there is
	// nothing to paint. Avoid alias-copy work and scale calculations for
	// empty inputs only after validating the attribute.
	if region.Empty() {
		return nil
	}

	// The destination is cleared before drawing. Preserve the source when
	// the two RGBA images share any backing pixels, including distinct
	// SubImage views of the same allocation.
	if !bounds.Empty() {
		if sourceRGBA, ok := src.(*image.RGBA); ok && rgbaPixelStorageOverlaps(sourceRGBA, dst) {
			copyOfSource := image.NewRGBA(bounds)
			draw.Draw(copyOfSource, bounds, sourceRGBA, bounds.Min, draw.Src)
			src = copyOfSource
			bounds = src.Bounds()
		}
	}

	// Validate all arguments before mutating a caller-owned destination.
	// feImage replaces its primitive subregion, leaving uncovered pixels
	// transparent even when the destination surface is reused.
	for y := region.Min.Y; y < region.Max.Y; y++ {
		offset := dst.PixOffset(region.Min.X, y)
		clear(dst.Pix[offset : offset+region.Dx()*4])
	}
	// An empty raster source has no samples; its already-cleared primitive
	// subregion is therefore the transparent feImage result.
	if bounds.Empty() {
		return nil
	}

	regionW, regionH := float64(region.Dx()), float64(region.Dy())
	sourceW, sourceH := float64(bounds.Dx()), float64(bounds.Dy())
	scaleX, scaleY := regionW/sourceW, regionH/sourceH
	left, top := float64(region.Min.X), float64(region.Min.Y)
	if align != "none" {
		scale := math.Min(scaleX, scaleY)
		if mode == "slice" {
			scale = math.Max(scaleX, scaleY)
		}
		scaleX, scaleY = scale, scale
		contentW, contentH := sourceW*scale, sourceH*scale
		if strings.Contains(align, "xMid") {
			left += (regionW - contentW) / 2
		} else if strings.Contains(align, "xMax") {
			left += regionW - contentW
		}
		if strings.Contains(align, "YMid") {
			top += (regionH - contentH) / 2
		} else if strings.Contains(align, "YMax") {
			top += regionH - contentH
		}
	}
	contentRight := left + sourceW*scaleX
	contentBottom := top + sourceH*scaleY
	for y := region.Min.Y; y < region.Max.Y; y++ {
		cy := float64(y) + 0.5
		if cy < top || cy >= contentBottom {
			continue
		}
		sy := bounds.Min.Y + int((cy-top)/scaleY)
		if sy < bounds.Min.Y {
			sy = bounds.Min.Y
		}
		if sy >= bounds.Max.Y {
			sy = bounds.Max.Y - 1
		}
		for x := region.Min.X; x < region.Max.X; x++ {
			cx := float64(x) + 0.5
			if cx < left || cx >= contentRight {
				continue
			}
			sx := bounds.Min.X + int((cx-left)/scaleX)
			if sx < bounds.Min.X {
				sx = bounds.Min.X
			}
			if sx >= bounds.Max.X {
				sx = bounds.Max.X - 1
			}
			dst.Set(x, y, src.At(sx, sy))
		}
	}
	return nil
}

// clipFilterSurfaceToFloatBounds removes pixels whose centers lie outside an
// exact geometric primitive subregion. clipFilterSurface uses an outward
// integer raster rectangle; that conservative rectangle alone can expose
// edge pixels whose centers are beyond a fractional SVG subregion boundary.
func clipFilterSurfaceToFloatBounds(surface *image.RGBA, region floatBounds) {
	if surface == nil || !region.valid {
		return
	}
	bounds := surface.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		cy := float64(y) + 0.5
		row := surface.PixOffset(bounds.Min.X, y)
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			cx := float64(x) + 0.5
			if cx < region.minX || cx >= region.maxX || cy < region.minY || cy >= region.maxY {
				index := row + (x-bounds.Min.X)*4
				clear(surface.Pix[index : index+4])
			}
		}
	}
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

type turbulenceTileBounds struct {
	minX, minY, maxX, maxY float64
}

type turbulenceConfig struct {
	frequencyX, frequencyY float64
	offsetX, offsetY       float64
	octaves                int
	seed                   int64
	fractal, stitch        bool
	tile                   image.Rectangle
	primitiveTile          turbulenceTileBounds
	hasPrimitiveTile       bool
	sampleTransform        matrix
	useSampleTransform     bool
}

const maxFilterImageDataBytes = 8 << 20
const maxFilterImagePixels = 16 << 20

// filterImageReferenceFragmentID resolves the URI-escaped bytes in a local
// fragment before looking up the referenced SVG element. Fragment identifiers
// are URI components, so percent-encoded UTF-8 (for example, a non-ASCII ID)
// must match the decoded XML ID used by the document index.
func filterImageReferenceFragmentID(node *svgNode, href string) string {
	id := svgNodeLocalFragmentReference(node, href)
	if id == "" {
		return ""
	}
	decoded, err := url.PathUnescape(id)
	if err != nil {
		return ""
	}
	return decoded
}

func validateFilterImageReferenceCycles(filter *svgNode, ids map[string]*svgNode) error {
	visiting := make(map[string]bool)
	visited := make(map[string]bool)
	activeUse := make(map[string]bool)
	var visitID func(string) error
	var scan func(*svgNode) error
	visitID = func(id string) error {
		if visiting[id] {
			// The repeated feImage edge closes a reference cycle. SVG image
			// content at that edge contributes no pixels; it must not make the
			// containing document fail. Keep the active ancestor traversal
			// intact so the non-cyclic remainder is still validated.
			return nil
		}
		if visited[id] {
			return nil
		}
		if len(visiting)+len(activeUse) >= maxSVGReferenceDepth {
			return ErrDocumentTooComplex
		}
		target := ids[id]
		if target == nil {
			return fmt.Errorf("unresolved SVG feImage reference %q", "#"+id)
		}
		visiting[id] = true
		defer delete(visiting, id)
		if err := scan(target); err != nil {
			return err
		}
		visited[id] = true
		return nil
	}
	scan = func(node *svgNode) error {
		if node == nil {
			return nil
		}
		// Referenced nodes keep their original DOM ancestry. Resolve display
		// against that ancestry so inherited custom properties and var()
		// substitutions are honored while deciding whether the subtree paints.
		parentStyle := svgComputedStyleForNode(node.parent)
		if svgNodeDisplayNone(node, parentStyle) {
			return nil
		}
		switch node.name {
		case "defs", "metadata", "title", "desc":
			return nil
		}
		if node.name == "feImage" || node.name == "use" {
			href := filterImageHref(node.attrs)
			if id := filterImageReferenceFragmentID(node, href); id != "" {
				if node.name == "feImage" {
					if err := visitID(id); err != nil {
						return err
					}
				} else if target := ids[id]; target != nil && !activeUse[id] {
					if len(visiting)+len(activeUse) >= maxSVGReferenceDepth {
						return ErrDocumentTooComplex
					}
					activeUse[id] = true
					defer delete(activeUse, id)
					if err := scan(target); err != nil {
						return err
					}
				}
			}
		}
		for _, child := range node.children {
			if err := scan(child); err != nil {
				return err
			}
		}
		return nil
	}
	return scan(filter)
}

// decodeSVGFilterPercentEncodedBytes decodes a data-URI payload directly into
// its final byte slice. Unlike url.PathUnescape it avoids an intermediate
// string allocation and preserves arbitrary binary octets without UTF-8 rules.
func decodeSVGFilterPercentEncodedBytes(payload string, maxDecodedBytes int) ([]byte, error) {
	if maxDecodedBytes < 0 {
		return nil, fmt.Errorf("invalid SVG feImage decoded byte limit")
	}
	// Decode in one pass. Large binary data URIs commonly encode every byte
	// as %HH; scanning once to classify that shape and then decoding it again
	// needlessly doubles work on payloads near the configured byte ceiling.
	// The output capacity is bounded by both the encoded length and the
	// decoded-byte limit, so malformed/oversized input cannot trigger an
	// unbounded allocation.
	capacity := len(payload)
	if capacity > maxDecodedBytes {
		capacity = maxDecodedBytes
	}
	decoded := make([]byte, 0, capacity)
	for i := 0; i < len(payload); {
		var value byte
		if payload[i] != '%' {
			value = payload[i]
			i++
		} else {
			if i+2 >= len(payload) {
				return nil, fmt.Errorf("incomplete percent escape at byte %d", i)
			}
			hi, ok := uriHexValue(payload[i+1])
			if !ok {
				return nil, fmt.Errorf("invalid percent escape at byte %d", i)
			}
			lo, ok := uriHexValue(payload[i+2])
			if !ok {
				return nil, fmt.Errorf("invalid percent escape at byte %d", i)
			}
			value = hi<<4 | lo
			i += 3
		}
		if len(decoded) >= maxDecodedBytes {
			return nil, fmt.Errorf("SVG feImage image data exceeds size limit")
		}
		decoded = append(decoded, value)
	}
	return decoded, nil
}

func inspectFilterImageDataURI(uri string) ([]byte, image.Config, error) {
	// Percent-encoded binary data can expand to three bytes per source byte.
	// Bound the complete URI before allocating the decoded payload.
	if len(uri) > maxFilterImageDataBytes*3+128 {
		return nil, image.Config{}, fmt.Errorf("SVG feImage data URI exceeds encoded size limit")
	}
	mediaType, payload, base64Encoded, headerErr := parseSVGDataURIHeader(uri)
	if headerErr != nil {
		return nil, image.Config{}, fmt.Errorf("invalid SVG feImage data URI: %w", headerErr)
	}
	if mediaType != "image/png" && mediaType != "image/jpeg" && mediaType != "image/gif" {
		return nil, image.Config{}, fmt.Errorf("unsupported SVG feImage data MIME type %q", mediaType)
	}
	var data []byte
	var err error
	if base64Encoded {
		if len(payload) > base64.StdEncoding.EncodedLen(maxFilterImageDataBytes)+4 {
			return nil, image.Config{}, fmt.Errorf("SVG feImage data URI exceeds encoded size limit")
		}
		// Reject a canonical Base64 payload that decodes beyond the byte
		// budget before DecodeString allocates the complete decoded image.
		// EncodedLen alone is not exact: adjacent decoded sizes can share
		// the same padded Base64 length.
		if len(payload)%4 == 0 {
			padding := 0
			if len(payload) > 0 && payload[len(payload)-1] == '=' {
				padding++
				if len(payload) > 1 && payload[len(payload)-2] == '=' {
					padding++
				}
			}
			if padding <= 2 && base64.StdEncoding.DecodedLen(len(payload))-padding > maxFilterImageDataBytes {
				return nil, image.Config{}, fmt.Errorf("SVG feImage image data exceeds size limit")
			}
		}
		if strings.ContainsAny(payload, "\r\n") {
			return nil, image.Config{}, fmt.Errorf("invalid SVG feImage base64 data: line breaks are not permitted")
		}
		data, err = base64.StdEncoding.Strict().DecodeString(payload)
		if err != nil {
			return nil, image.Config{}, fmt.Errorf("invalid SVG feImage base64 data: %w", err)
		}
	} else {
		if len(payload) > maxFilterImageDataBytes*3 {
			return nil, image.Config{}, fmt.Errorf("SVG feImage data URI exceeds encoded size limit")
		}
		decoded, decodeErr := decodeSVGFilterPercentEncodedBytes(payload, maxFilterImageDataBytes)
		if decodeErr != nil {
			return nil, image.Config{}, fmt.Errorf("invalid SVG feImage percent-encoded data: %w", decodeErr)
		}
		data = decoded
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
	if mediaType, _, _, headerErr := parseSVGDataURIHeader(uri); headerErr == nil && mediaType == "image/svg+xml" {
		// Preflight validates the complete document and its secure-static
		// restrictions, but must not rasterize it. The feImage primitive will
		// decode and rasterize the document once its actual subregion is known.
		return validateEmbeddedSVGDocumentDataURI(uri)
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
	if regionWidth <= 0 {
		regionWidth = 1
	}
	if regionHeight <= 0 {
		regionHeight = 1
	}
	if mediaType, _, _, headerErr := parseSVGDataURIHeader(uri); headerErr == nil && mediaType == "image/svg+xml" {
		img, release, decodeErr := decodeEmbeddedSVGImage(uri, budget, float64(regionWidth), float64(regionHeight))
		if decodeErr != nil {
			return nil, nil, fmt.Errorf("decode SVG feImage document: %w", decodeErr)
		}
		return img, release, nil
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
	// Reference scopes can be nested through helpers that reuse a traversal
	// map. Restore the prior state instead of unconditionally deleting the key:
	// an inner scope must never clear an outer scope's cycle guard.
	previous := stack[key]
	stack[key] = true
	released := false
	return func() {
		if released {
			return
		}
		released = true
		if previous {
			stack[key] = true
		} else {
			delete(stack, key)
		}
	}
}

// enterSVGReferenceStackWithBudget mirrors each per-kind stack entry in the
// render-wide counter. This keeps caller scopes visible when nested render
// contexts create fresh use/clip maps, while preserving local cycle checks.
func enterSVGReferenceStackWithBudget(stack map[string]bool, key string, budget *temporarySurfaceBudget) func() {
	leave := enterSVGReferenceStack(stack, key)
	if budget != nil {
		budget.activeReferenceScopes++
	}
	released := false
	return func() {
		if released {
			return
		}
		released = true
		leave()
		if budget != nil {
			budget.activeReferenceScopes--
		}
	}
}

func renderWithSVGReferenceStack(stack map[string]bool, key string, render func() error, budgets ...*temporarySurfaceBudget) error {
	var leave func()
	if len(budgets) > 0 && budgets[0] != nil {
		leave = enterSVGReferenceStackWithBudget(stack, key, budgets[0])
	} else {
		leave = enterSVGReferenceStack(stack, key)
	}
	defer leave()
	return render()
}

func renderFeImageFragment(out *image.RGBA, region image.Rectangle, useStack map[string]bool, stackKey string, release func(), render func() error, budgets ...*temporarySurfaceBudget) error {
	keepSurface := false
	defer func() {
		if !keepSurface && release != nil {
			release()
		}
	}()
	var budget *temporarySurfaceBudget
	if len(budgets) > 0 {
		budget = budgets[0]
	}
	// feImage is a document reference just like <use>, Marker, ClipPath,
	// Mask, and Filter. Check the shared budget before acquiring its scope;
	// otherwise this final edge can exceed the limit by one frame.
	if budget != nil && (useStack == nil || !useStack[stackKey]) {
		depth := activeSVGReferenceDepth(useStack, nil, budget)
		if os.Getenv("GO_SVG_REFERENCE_DEPTH_TRACE") == "1" && depth >= maxSVGReferenceDepth-2 {
			fmt.Fprintf(os.Stderr, "[reference-depth-trace] edge=feImage key=%q depth=%d limit=%d use=%d masks=%d filters=%d mirrored=%d\n",
				stackKey, depth, maxSVGReferenceDepth, len(useStack), len(budget.maskStack), len(budget.filterStack), budget.activeReferenceScopes)
		}
		if depth >= maxSVGReferenceDepth {
			return ErrDocumentTooComplex
		}
	}
	if err := renderWithSVGReferenceStack(useStack, stackKey, func() error {
		// Rendering a same-document feImage fragment is an isolated image
		// read. Its nested filters and referenced containers may accumulate
		// pixels while rendering, but those pixels must never be published
		// into the caller's BackgroundImage/BackgroundAlpha frame.
		var snapshotFrame *backgroundContext
		snapshotPushed := false
		if budget != nil {
			previousFrame := budget.background
			traceBackgroundStack("feimage-enter", budget, previousFrame, previousFrame)
			owner := nearestBackgroundNewFrame(budget)
			ownerHadSurface := owner != nil && owner.surface != nil
			ownerGeneration := uint64(0)
			if owner != nil {
				ownerGeneration = owner.generation
			}
			snapshotBounds := out.Bounds()
			if owner != nil && owner.surface != nil {
				// The fragment output may be in filterRes raster coordinates;
				// the backdrop snapshot always lives in device coordinates.
				snapshotBounds = owner.surface.Bounds()
			} else if budget.viewportWidth > 0 && budget.viewportHeight > 0 {
				// Viewport dimensions are SVG user-space floats, while an
				// image.Rectangle requires integer pixel extents. Round outward
				// so fractional viewport edges are not truncated; reject values
				// beyond the render-wide surface limit before converting to int.
				width := math.Ceil(budget.viewportWidth)
				height := math.Ceil(budget.viewportHeight)
				if !finiteMatrixValue(width) || !finiteMatrixValue(height) ||
					width <= 0 || height <= 0 ||
					width > float64(maxTemporarySurfacePixels) ||
					height > float64(maxTemporarySurfacePixels) {
					return ErrTemporaryPixelLimit
				}
				snapshotBounds = image.Rect(0, 0, int(width), int(height))
			}
			restore, err := budget.pushBackgroundSnapshot(snapshotBounds, true)
			if err != nil {
				return err
			}
			snapshotPushed = budget.background != previousFrame
			snapshotFrame = budget.background
			if snapshotPushed {
				// Owner scaffolding must be rolled back when the snapshot is
				// actually popped, including a deferred pop after a child frame
				// finishes unwinding.
				appendBackgroundAfterRestore(snapshotFrame, func() {
					if owner != nil && !ownerHadSurface && owner.surface != nil {
						if owner.release != nil {
							owner.release()
							owner.release = nil
						}
						owner.surface = nil
						owner.generation = ownerGeneration
						traceBackgroundSurface("feimage-owner-surface-rollback", owner, snapshotBounds)
						traceBackgroundStack("feimage-owner-surface-rollback", budget, owner, previousFrame)
					}
				})
			}
			defer func() {
				restore()
				if snapshotPushed && snapshotFrame != nil && snapshotFrame.restorePending {
					// This feImage owns the snapshot cleanup. If nested rendering
					// left a descendant active, retry the restore after the direct
					// child unwinds rather than relying on implicit stack cascading.
					deferBackgroundRestoreUntilDescendants(budget, snapshotFrame, restore)
				}
				traceBackgroundStack("feimage-snapshot-exit", budget, budget.background, previousFrame)
			}()
		}
		renderErr := render()
		if snapshotPushed && budget.background != snapshotFrame {
			if renderErr != nil {
				return fmt.Errorf("%w; SVG feImage fragment also left an unbalanced Background snapshot", renderErr)
			}
			return fmt.Errorf("SVG feImage fragment left an unbalanced Background snapshot")
		}
		return renderErr
	}, budgets...); err != nil {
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
	inputName = trimSVGWhitespace(inputName)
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
	// Keep the declared primitive subregion as the tile period and phase
	// origin. The Filter Region clips available input pixels, but must not
	// move the tile origin or shrink the period to the visible intersection.
	if sourceRegion.Empty() {
		for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
			offset := dst.PixOffset(dst.Bounds().Min.X, y)
			clear(dst.Pix[offset : offset+dst.Bounds().Dx()*4])
		}
		return
	}
	tileWidth, tileHeight := sourceRegion.Dx(), sourceRegion.Dy()
	destBounds := dst.Bounds()
	for y := destBounds.Min.Y; y < destBounds.Max.Y; y++ {
		sourceY := sourceRegion.Min.Y + ((y-sourceRegion.Min.Y)%tileHeight+tileHeight)%tileHeight
		for x := destBounds.Min.X; x < destBounds.Max.X; x++ {
			sourceX := sourceRegion.Min.X + ((x-sourceRegion.Min.X)%tileWidth+tileWidth)%tileWidth
			destOffset := dst.PixOffset(x, y)
			if !image.Pt(sourceX, sourceY).In(src.Bounds()) {
				clear(dst.Pix[destOffset : destOffset+4])
				continue
			}
			sourceOffset := src.PixOffset(sourceX, sourceY)
			copy(dst.Pix[destOffset:destOffset+4], src.Pix[sourceOffset:sourceOffset+4])
		}
	}
}

func parseDisplacementMap(node *svgNode, bounds image.Rectangle) (float64, int, int, error) {
	if node == nil {
		return 0, 0, 0, fmt.Errorf("missing SVG feDisplacementMap")
	}
	scaleRaw, scaleSpecified := node.attrs["scale"]
	scaleRaw = trimSVGWhitespace(scaleRaw)
	scale := 0.0
	if scaleSpecified {
		if scaleRaw == "" {
			return 0, 0, 0, fmt.Errorf("invalid empty SVG feDisplacementMap scale")
		}
		value, end, err := parseSVGNumberAt(scaleRaw, 0)
		if err != nil || end != len(scaleRaw) {
			return 0, 0, 0, fmt.Errorf("invalid SVG feDisplacementMap scale %q", scaleRaw)
		}
		scale = value
	}
	if math.Abs(scale) > float64(max(bounds.Dx(), bounds.Dy()))*4 {
		return 0, 0, 0, fmt.Errorf("SVG feDisplacementMap scale exceeds viewport limit")
	}
	channel := func(key string) (int, error) {
		value, specified := node.attrs[key]
		raw := trimSVGWhitespace(value)
		if !specified {
			raw = "A"
		} else if raw == "" {
			return 0, fmt.Errorf("invalid empty SVG feDisplacementMap %s", key)
		}
		switch raw {
		case "R":
			return 0, nil
		case "G":
			return 1, nil
		case "B":
			return 2, nil
		case "A":
			return 3, nil
		default:
			return 0, fmt.Errorf("invalid SVG feDisplacementMap %s %q", key, raw)
		}
	}
	x, err := channel("xChannelSelector")
	if err != nil {
		return 0, 0, 0, err
	}
	y, err := channel("yChannelSelector")
	if err != nil {
		return 0, 0, 0, err
	}
	return scale, x, y, nil
}

func displacementMapRGBA(dst, source, mapImage *image.RGBA, scale float64, xChannel, yChannel int) {
	displacementMapRGBAWithTransform(dst, source, mapImage, scale, identity(), xChannel, yChannel)
}

// displacementMapRGBAWithTransform resolves channel offsets in primitive
// user space and maps the complete displacement vector through the effective
// primitiveUnits/target transform. This preserves axis coupling under affine
// transforms instead of treating one scalar as two device-space lengths.
func displacementMapRGBAWithTransform(dst, source, mapImage *image.RGBA, scale float64, transform matrix, xChannel, yChannel int) {
	bounds := dst.Bounds()
	mapBounds := mapImage.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var mapR, mapG, mapB, mapA float64
			if image.Pt(x, y).In(mapBounds) {
				mi := mapImage.PixOffset(x, y)
				mapR, mapG, mapB, mapA = float64(mapImage.Pix[mi]), float64(mapImage.Pix[mi+1]), float64(mapImage.Pix[mi+2]), float64(mapImage.Pix[mi+3])
			}
			// SVG displacement channels are sampled as unassociated values.
			// A fully transparent map pixel (including a pixel outside the
			// map image bounds) contributes zero RGB, regardless of any hidden
			// color bytes carried by an RGBA buffer.
			if mapA > 0 {
				mapR, mapG, mapB = mapR*255/mapA, mapG*255/mapA, mapB*255/mapA
			} else {
				mapR, mapG, mapB = 0, 0, 0
			}
			channels := [4]float64{mapR, mapG, mapB, mapA}
			localDX := scale * (channels[xChannel]/255 - 0.5)
			localDY := scale * (channels[yChannel]/255 - 0.5)
			deviceDX := transform.a*localDX + transform.c*localDY
			deviceDY := transform.b*localDX + transform.d*localDY
			sampleFilterBilinear(dst, x, y, source, float64(x)+deviceDX, float64(y)+deviceDY)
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
	maxInt := int(^uint(0) >> 1)
	minInt := -maxInt - 1
	if math.IsNaN(x) || math.IsNaN(y) || math.IsInf(x, 0) || math.IsInf(y, 0) ||
		x < float64(bounds.Min.X)-1 || x >= float64(bounds.Max.X) ||
		y < float64(bounds.Min.Y)-1 || y >= float64(bounds.Max.Y) ||
		x < float64(minInt)+2048 || x > float64(maxInt)-2048 ||
		y < float64(minInt)+2048 || y > float64(maxInt)-2048 {
		return
	}

	x0, y0 := int(math.Floor(x)), int(math.Floor(y))
	fx, fy := x-float64(x0), y-float64(y0)
	var sums [4]float64
	for oy := 0; oy <= 1; oy++ {
		for ox := 0; ox <= 1; ox++ {
			sx, sy := x0+ox, y0+oy
			if !image.Pt(sx, sy).In(bounds) {
				continue
			}
			weight := 1.0
			if ox == 0 {
				weight *= 1 - fx
			} else {
				weight *= fx
			}
			if oy == 0 {
				weight *= 1 - fy
			} else {
				weight *= fy
			}
			si := src.PixOffset(sx, sy)
			alpha := float64(src.Pix[si+3])
			for channel := 0; channel < 3; channel++ {
				component := float64(src.Pix[si+channel])
				// image.RGBA is premultiplied, but callers can populate its
				// byte buffer with non-canonical transparent RGB. Such hidden
				// color must not leak into interpolation.
				if alpha == 0 {
					component = 0
				}
				sums[channel] += component * weight
			}
			sums[3] += alpha * weight
		}
	}
	for channel := range sums {
		dst.Pix[di+channel] = filterByte(sums[channel])
	}
}

func parseTurbulenceBaseFrequency(raw string) (float64, float64, error) {
	invalid := func() (float64, float64, error) {
		return 0, 0, fmt.Errorf("invalid SVG feTurbulence baseFrequency")
	}
	raw = trimSVGWhitespace(raw)
	if raw == "" {
		return 0, 0, nil
	}
	first, offset, err := parseSVGNumberAt(raw, 0)
	if err != nil {
		return invalid()
	}
	separatorStart := offset
	for offset < len(raw) && isSVGWhitespaceByte(raw[offset]) {
		offset++
	}
	if offset == len(raw) {
		return first, first, nil
	}
	if raw[offset] == ',' {
		offset++
		for offset < len(raw) && isSVGWhitespaceByte(raw[offset]) {
			offset++
		}
		if offset == len(raw) || raw[offset] == ',' {
			return invalid()
		}
	} else if offset == separatorStart {
		// SVG number-optional-number requires comma-wsp between the
		// components; a sign alone does not form a separator.
		return invalid()
	}
	second, end, err := parseSVGNumberAt(raw, offset)
	if err != nil {
		return invalid()
	}
	for end < len(raw) && isSVGWhitespaceByte(raw[end]) {
		end++
	}
	if end != len(raw) {
		return invalid()
	}
	return first, second, nil
}

// mapSVGFilterTurbulenceToRaster preserves the device-space noise field
// while changing the sampling density of an explicit filterRes raster. The
// current separable turbulence implementation supports only the axis-aligned
// raster mapping produced by svgFilterRasterSpace.
func mapSVGFilterTurbulenceToRaster(cfg turbulenceConfig, space svgFilterRasterSpace) (turbulenceConfig, error) {
	transform := space.userToRaster
	if !transform.finite() || math.Abs(transform.b) > 1e-9 || math.Abs(transform.c) > 1e-9 ||
		transform.a <= 0 || transform.d <= 0 {
		return turbulenceConfig{}, fmt.Errorf("%w: feTurbulence cannot represent rotated or sheared filterRes sampling", ErrUnsupportedTransform)
	}
	cfg.frequencyX /= transform.a
	cfg.frequencyY /= transform.d
	cfg.offsetX = -transform.e
	cfg.offsetY = -transform.f
	if !finiteMatrixValue(cfg.frequencyX) || !finiteMatrixValue(cfg.frequencyY) ||
		!finiteMatrixValue(cfg.offsetX) || !finiteMatrixValue(cfg.offsetY) ||
		!turbulenceFrequencyFitsCoordinates(cfg.frequencyX, float64(space.rasterBounds.Min.X), float64(space.rasterBounds.Max.X-1), cfg.offsetX, cfg.octaves) ||
		!turbulenceFrequencyFitsCoordinates(cfg.frequencyY, float64(space.rasterBounds.Min.Y), float64(space.rasterBounds.Max.Y-1), cfg.offsetY, cfg.octaves) {
		return turbulenceConfig{}, fmt.Errorf("SVG feTurbulence filterRes frequency exceeds safe raster coordinate range")
	}
	return cfg, nil
}

// svgFilterTurbulencePrimitiveFloatTileBounds maps an exact raster-space
// declared subregion into primitive coordinates. Unlike the image.Rectangle
// adapter, this path does not quantize fractional edges before Stitch uses
// them to calculate the frequency lattice.
func svgFilterTurbulencePrimitiveFloatTileBounds(rasterToPrimitive matrix, rasterTile floatBounds) (turbulenceTileBounds, error) {
	if !rasterTile.usable() || !rasterToPrimitive.finite() {
		return turbulenceTileBounds{}, fmt.Errorf("invalid SVG feTurbulence float stitch tile")
	}
	corners := [][2]float64{
		{rasterTile.minX, rasterTile.minY},
		{rasterTile.maxX, rasterTile.minY},
		{rasterTile.minX, rasterTile.maxY},
		{rasterTile.maxX, rasterTile.maxY},
	}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, corner := range corners {
		x, y := rasterToPrimitive.point(corner[0], corner[1])
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) {
			return turbulenceTileBounds{}, fmt.Errorf("%w: invalid feTurbulence float stitch tile transform", ErrUnsupportedTransform)
		}
		minX, maxX = math.Min(minX, x), math.Max(maxX, x)
		minY, maxY = math.Min(minY, y), math.Max(maxY, y)
	}
	if maxX <= minX || maxY <= minY {
		return turbulenceTileBounds{}, fmt.Errorf("empty SVG feTurbulence float stitch tile")
	}
	return turbulenceTileBounds{minX: minX, minY: minY, maxX: maxX, maxY: maxY}, nil
}

// svgFilterTurbulenceDefaultPrimitiveTileBounds maps the exact filter
// region into feTurbulence primitive coordinates. Using the filter's original
// float geometry avoids feeding an outward-rounded raster AABB back through
// an inverse affine transform (which can expand the default tile under
// reflection or rotation).
func svgFilterTurbulenceDefaultPrimitiveTileBounds(geometry svgFilterRasterGeometry, primitiveToDevice matrix) (turbulenceTileBounds, error) {
	if !geometry.valid || !geometry.filterToDevice.finite() || !primitiveToDevice.finite() ||
		!finiteMatrixValue(geometry.x) || !finiteMatrixValue(geometry.y) ||
		!finiteMatrixValue(geometry.width) || !finiteMatrixValue(geometry.height) ||
		geometry.width <= 0 || geometry.height <= 0 {
		return turbulenceTileBounds{}, fmt.Errorf("invalid SVG feTurbulence default filter tile geometry")
	}
	inverse, ok := newAffineInverse(primitiveToDevice)
	if !ok {
		return turbulenceTileBounds{}, fmt.Errorf("%w: singular feTurbulence primitive transform", ErrUnsupportedTransform)
	}
	var bounds turbulenceTileBounds
	haveBounds := false
	for _, corner := range [][2]float64{
		{geometry.x, geometry.y},
		{geometry.x + geometry.width, geometry.y},
		{geometry.x, geometry.y + geometry.height},
		{geometry.x + geometry.width, geometry.y + geometry.height},
	} {
		deviceX, deviceY := geometry.filterToDevice.point(corner[0], corner[1])
		if !finiteMatrixValue(deviceX) || !finiteMatrixValue(deviceY) {
			return turbulenceTileBounds{}, fmt.Errorf("%w: invalid feTurbulence filter geometry", ErrUnsupportedTransform)
		}
		primitiveX, primitiveY, valid := inverse.point(primitiveToDevice, deviceX, deviceY)
		if !valid || !finiteMatrixValue(primitiveX) || !finiteMatrixValue(primitiveY) {
			return turbulenceTileBounds{}, fmt.Errorf("%w: invalid feTurbulence default tile mapping", ErrUnsupportedTransform)
		}
		if !haveBounds {
			bounds = turbulenceTileBounds{minX: primitiveX, minY: primitiveY, maxX: primitiveX, maxY: primitiveY}
			haveBounds = true
		} else {
			bounds.minX = math.Min(bounds.minX, primitiveX)
			bounds.minY = math.Min(bounds.minY, primitiveY)
			bounds.maxX = math.Max(bounds.maxX, primitiveX)
			bounds.maxY = math.Max(bounds.maxY, primitiveY)
		}
	}
	if !haveBounds || bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY {
		return turbulenceTileBounds{}, fmt.Errorf("empty SVG feTurbulence default primitive tile")
	}
	return bounds, nil
}

// svgFilterTurbulencePrimitiveTile maps the rasterized primitive subregion
// back into primitive coordinates. The four transformed corners define the
// conservative axis-aligned tile envelope used by the stitch frequency rules.
// svgFilterTurbulenceDeclaredPrimitiveTile returns the exact axis-aligned
// tile expressed by explicit numeric x/y/width/height attributes. Unlike an
// inverse-mapped device-space AABB, these values remain exact under target
// rotation and shear because filter primitive geometry is defined in
// primitive coordinate space. Percentages and omitted values require the
// full region resolver and deliberately fall back to its conservative path.
// svgFilterTurbulenceExplicitPrimitiveTile resolves explicit primitive-region
// components, including percentages, directly in primitive coordinates. It
// avoids converting a raster AABB back through an affine transform. Missing
// components use the already-resolved default primitive region; for
// feTurbulence, which has no input nodes, that default is the filter region.
func svgFilterTurbulenceExplicitPrimitiveTile(primitive, filter *svgNode, primitiveToDevice matrix, viewportWidth, viewportHeight float64, budget *temporarySurfaceBudget, inherited ...turbulenceTileBounds) (turbulenceTileBounds, bool, error) {
	if primitive == nil || filter == nil {
		return turbulenceTileBounds{}, false, nil
	}
	if !primitiveToDevice.finite() {
		return turbulenceTileBounds{}, false, fmt.Errorf("%w: invalid feTurbulence primitive transform", ErrUnsupportedTransform)
	}
	units, err := parseFilterEnumAttribute(filter, "primitiveUnits", "userSpaceOnUse")
	if err != nil {
		return turbulenceTileBounds{}, false, err
	}
	if units != "userSpaceOnUse" && units != "objectBoundingBox" {
		return turbulenceTileBounds{}, false, fmt.Errorf("unsupported primitiveUnits %q", units)
	}
	values := [4]float64{}
	if len(inherited) > 0 {
		fallback := inherited[0]
		if !finiteMatrixValue(fallback.minX) || !finiteMatrixValue(fallback.minY) ||
			!finiteMatrixValue(fallback.maxX) || !finiteMatrixValue(fallback.maxY) ||
			fallback.maxX <= fallback.minX || fallback.maxY <= fallback.minY {
			return turbulenceTileBounds{}, false, fmt.Errorf("%w: invalid inherited feTurbulence primitive tile", ErrUnsupportedTransform)
		}
		values = [4]float64{fallback.minX, fallback.minY, fallback.maxX - fallback.minX, fallback.maxY - fallback.minY}
	}
	for i, key := range []string{"x", "y", "width", "height"} {
		raw := trimSVGWhitespace(primitive.attrs[key])
		if raw == "" {
			if len(inherited) > 0 {
				continue
			}
			return turbulenceTileBounds{}, false, nil
		}
		if strings.HasSuffix(raw, "%") {
			percentage := trimSVGWhitespace(strings.TrimSuffix(raw, "%"))
			v, parseErr := parseFilterNumber(percentage, 0)
			if parseErr != nil {
				return turbulenceTileBounds{}, false, parseErr
			}
			if units == "objectBoundingBox" {
				values[i] = v / 100
			} else {
				axis := viewportWidth
				if key == "y" || key == "height" {
					axis = viewportHeight
				}
				values[i] = v * axis / 100
				if key == "x" && budget != nil {
					values[i] += budget.viewportOriginX
				}
				if key == "y" && budget != nil {
					values[i] += budget.viewportOriginY
				}
			}
		} else {
			values[i], err = parseFilterNumber(raw, 0)
			if err != nil {
				return turbulenceTileBounds{}, false, err
			}
		}
	}
	x, y, width, height := values[0], values[1], values[2], values[3]
	if width <= 0 || height <= 0 {
		return turbulenceTileBounds{}, false, nil
	}
	maxX, maxY := x+width, y+height
	if !finiteMatrixValue(x) || !finiteMatrixValue(y) ||
		!finiteMatrixValue(width) || !finiteMatrixValue(height) ||
		!finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) {
		return turbulenceTileBounds{}, false, fmt.Errorf("%w: feTurbulence primitive tile is non-finite", ErrUnsupportedTransform)
	}
	return turbulenceTileBounds{minX: x, minY: y, maxX: maxX, maxY: maxY}, true, nil
}

func svgFilterTurbulenceDeclaredPrimitiveTile(primitive *svgNode) (image.Rectangle, bool, error) {
	if primitive == nil {
		return image.Rectangle{}, false, nil
	}
	values := [4]float64{}
	for i, key := range []string{"x", "y", "width", "height"} {
		raw := trimSVGWhitespace(primitive.attrs[key])
		if raw == "" || strings.HasSuffix(raw, "%") {
			return image.Rectangle{}, false, nil
		}
		value, err := parseFilterNumber(raw, 0)
		if err != nil {
			return image.Rectangle{}, false, err
		}
		values[i] = value
	}
	x, y, width, height := values[0], values[1], values[2], values[3]
	if width <= 0 || height <= 0 {
		return image.Rectangle{}, false, nil
	}
	maxInt := float64(int(^uint(0) >> 1))
	minInt := -maxInt - 1
	maxX, maxY := x+width, y+height
	if !finiteMatrixValue(x) || !finiteMatrixValue(y) ||
		!finiteMatrixValue(width) || !finiteMatrixValue(height) ||
		!finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) ||
		x < minInt || y < minInt || maxX >= maxInt || maxY >= maxInt {
		return image.Rectangle{}, false, fmt.Errorf("%w: feTurbulence declared primitive tile exceeds integer range", ErrUnsupportedTransform)
	}
	tile := image.Rect(int(math.Floor(x)), int(math.Floor(y)), int(math.Ceil(maxX)), int(math.Ceil(maxY)))
	if tile.Empty() {
		return image.Rectangle{}, false, nil
	}
	return tile, true, nil
}

// svgFilterTurbulencePrimitiveTileBounds maps the raster primitive subregion
// back into primitive coordinates without rounding its affine-transformed
// corners to integer pixels. This preserves fractional tile periods for
// implicit and percentage-based primitive regions.
func svgFilterTurbulencePrimitiveTileBounds(rasterToPrimitive matrix, rasterTile image.Rectangle) (turbulenceTileBounds, error) {
	if rasterTile.Empty() || !rasterToPrimitive.finite() {
		return turbulenceTileBounds{}, fmt.Errorf("invalid SVG feTurbulence stitch tile")
	}
	corners := [][2]float64{
		{float64(rasterTile.Min.X), float64(rasterTile.Min.Y)},
		{float64(rasterTile.Max.X), float64(rasterTile.Min.Y)},
		{float64(rasterTile.Min.X), float64(rasterTile.Max.Y)},
		{float64(rasterTile.Max.X), float64(rasterTile.Max.Y)},
	}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, corner := range corners {
		x, y := rasterToPrimitive.point(corner[0], corner[1])
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) {
			return turbulenceTileBounds{}, fmt.Errorf("%w: invalid feTurbulence stitch tile transform", ErrUnsupportedTransform)
		}
		minX, maxX = math.Min(minX, x), math.Max(maxX, x)
		minY, maxY = math.Min(minY, y), math.Max(maxY, y)
	}
	if maxX <= minX || maxY <= minY {
		return turbulenceTileBounds{}, fmt.Errorf("empty SVG feTurbulence primitive stitch tile")
	}
	return turbulenceTileBounds{minX: minX, minY: minY, maxX: maxX, maxY: maxY}, nil
}

func svgFilterTurbulencePrimitiveTile(rasterToPrimitive matrix, rasterTile image.Rectangle) (image.Rectangle, error) {
	if rasterTile.Empty() || !rasterToPrimitive.finite() {
		return image.Rectangle{}, fmt.Errorf("invalid SVG feTurbulence stitch tile")
	}
	corners := [][2]float64{
		{float64(rasterTile.Min.X), float64(rasterTile.Min.Y)},
		{float64(rasterTile.Max.X), float64(rasterTile.Min.Y)},
		{float64(rasterTile.Min.X), float64(rasterTile.Max.Y)},
		{float64(rasterTile.Max.X), float64(rasterTile.Max.Y)},
	}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, corner := range corners {
		x, y := rasterToPrimitive.point(corner[0], corner[1])
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) {
			return image.Rectangle{}, fmt.Errorf("%w: invalid feTurbulence stitch tile transform", ErrUnsupportedTransform)
		}
		minX, maxX = math.Min(minX, x), math.Max(maxX, x)
		minY, maxY = math.Min(minY, y), math.Max(maxY, y)
	}
	maxInt := float64(int(^uint(0) >> 1))
	minInt := -maxInt - 1
	if minX < minInt || minY < minInt || maxX > maxInt || maxY > maxInt {
		return image.Rectangle{}, fmt.Errorf("%w: feTurbulence stitch tile exceeds integer range", ErrUnsupportedTransform)
	}
	tile := image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY)))
	if tile.Empty() {
		return image.Rectangle{}, fmt.Errorf("empty SVG feTurbulence primitive stitch tile")
	}
	return tile, nil
}

// svgFilterTurbulenceSampleCoordinatesFit validates all four raster corners
// after the affine map. Each noise coordinate is affine, so its extrema over
// the rectangular raster occur at a corner.
// turbulenceStitchParametersFit prevents float-to-int overflow in the
// primitive-space stitch lattice setup. renderTurbulence converts the adjusted
// period and wrap origins to int, then doubles them for each octave; validate
// every intermediate before entering that allocation-free hot path.
func turbulenceStitchParametersFit(cfg turbulenceConfig) bool {
	if !cfg.stitch {
		return true
	}
	tileMinX, tileMinY := float64(cfg.tile.Min.X), float64(cfg.tile.Min.Y)
	tileWidth, tileHeight := float64(cfg.tile.Dx()), float64(cfg.tile.Dy())
	if cfg.hasPrimitiveTile {
		tileMinX, tileMinY = cfg.primitiveTile.minX, cfg.primitiveTile.minY
		tileWidth = cfg.primitiveTile.maxX - cfg.primitiveTile.minX
		tileHeight = cfg.primitiveTile.maxY - cfg.primitiveTile.minY
	}
	if tileWidth <= 0 || tileHeight <= 0 ||
		!finiteMatrixValue(tileMinX) || !finiteMatrixValue(tileMinY) ||
		!finiteMatrixValue(tileWidth) || !finiteMatrixValue(tileHeight) ||
		!finiteMatrixValue(cfg.offsetX) || !finiteMatrixValue(cfg.offsetY) {
		return false
	}
	frequencyX := stitchedTurbulenceFrequencyExtent(cfg.frequencyX, tileWidth)
	frequencyY := stitchedTurbulenceFrequencyExtent(cfg.frequencyY, tileHeight)
	if !finiteMatrixValue(frequencyX) || !finiteMatrixValue(frequencyY) {
		return false
	}
	limit := float64(int(^uint(0)>>1)) / 4
	for octave := 0; octave < cfg.octaves; octave++ {
		// Match renderTurbulence: derive each octave's wrap from the
		// original fractional tile origin instead of doubling a truncated
		// lattice coordinate.
		width := frequencyX * tileWidth
		height := frequencyY * tileHeight
		wrapX := (tileMinX+cfg.offsetX)*frequencyX + turbulencePerlinN + width
		wrapY := (tileMinY+cfg.offsetY)*frequencyY + turbulencePerlinN + height
		if !finiteMatrixValue(width) || !finiteMatrixValue(height) ||
			!finiteMatrixValue(wrapX) || !finiteMatrixValue(wrapY) ||
			width < 0 || height < 0 || width >= limit || height >= limit ||
			math.Abs(wrapX) >= limit || math.Abs(wrapY) >= limit {
			return false
		}
		frequencyX *= 2
		frequencyY *= 2
	}
	return true
}

func svgFilterTurbulenceSampleCoordinatesFit(cfg turbulenceConfig, bounds image.Rectangle) bool {
	if bounds.Empty() || !cfg.sampleTransform.finite() {
		return false
	}
	points := [][2]float64{
		{float64(bounds.Min.X), float64(bounds.Min.Y)},
		{float64(bounds.Max.X - 1), float64(bounds.Min.Y)},
		{float64(bounds.Min.X), float64(bounds.Max.Y - 1)},
		{float64(bounds.Max.X - 1), float64(bounds.Max.Y - 1)},
	}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, point := range points {
		x, y := cfg.sampleTransform.point(point[0], point[1])
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) {
			return false
		}
		minX, maxX = math.Min(minX, x), math.Max(maxX, x)
		minY, maxY = math.Min(minY, y), math.Max(maxY, y)
	}
	return turbulenceFrequencyFitsCoordinates(cfg.frequencyX, minX, maxX, 0, cfg.octaves) &&
		turbulenceFrequencyFitsCoordinates(cfg.frequencyY, minY, maxY, 0, cfg.octaves) &&
		turbulenceStitchParametersFit(cfg)
}

// svgFilterTurbulencePrimitiveToDevice returns the effective coordinate-to-device
// mapping for feTurbulence. It deliberately shares the primitiveUnits contract
// with convolution and morphology, including objectBoundingBox composition.
func svgFilterTurbulencePrimitiveToDevice(target, filter *svgNode, m matrix, ids map[string]*svgNode, budgets ...*temporarySurfaceBudget) (matrix, error) {
	return convolvePrimitiveUnitMatrix(target, filter, m, ids, budgets...)
}

// svgFilterTurbulenceRasterToPrimitive maps filter raster coordinates back
// into the coordinate system in which feTurbulence baseFrequency is defined.
// primitiveToDevice must use the same transform contract as primitive-region
// resolution; rasterToDevice is identity when filterRes is not active.
func svgFilterTurbulenceRasterToPrimitive(primitiveToDevice, rasterToDevice matrix) (matrix, error) {
	inverse, ok := newAffineInverse(primitiveToDevice)
	if !ok {
		return matrix{}, fmt.Errorf("%w: singular feTurbulence primitive transform", ErrUnsupportedTransform)
	}
	originX, originY, ok := inverse.point(primitiveToDevice, 0, 0)
	if !ok {
		return matrix{}, fmt.Errorf("%w: invalid feTurbulence inverse transform", ErrUnsupportedTransform)
	}
	xX, xY, ok := inverse.point(primitiveToDevice, 1, 0)
	if !ok {
		return matrix{}, fmt.Errorf("%w: invalid feTurbulence inverse transform", ErrUnsupportedTransform)
	}
	yX, yY, ok := inverse.point(primitiveToDevice, 0, 1)
	if !ok {
		return matrix{}, fmt.Errorf("%w: invalid feTurbulence inverse transform", ErrUnsupportedTransform)
	}
	deviceToPrimitive := matrix{
		a: xX - originX, b: xY - originY,
		c: yX - originX, d: yY - originY,
		e: originX, f: originY,
	}
	if !deviceToPrimitive.finite() {
		return matrix{}, fmt.Errorf("%w: non-finite feTurbulence inverse transform", ErrUnsupportedTransform)
	}
	sample, err := multiplyFiniteMatrices(deviceToPrimitive, rasterToDevice)
	if err != nil {
		return matrix{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
	}
	return sample, nil
}

func parseTurbulence(node *svgNode, bounds image.Rectangle) (turbulenceConfig, error) {
	baseFrequency, baseFrequencySpecified := node.attrs["baseFrequency"]
	if baseFrequencySpecified && trimSVGWhitespace(baseFrequency) == "" {
		return turbulenceConfig{}, fmt.Errorf("invalid empty SVG feTurbulence baseFrequency")
	}
	fx, fy, err := parseTurbulenceBaseFrequency(baseFrequency)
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
	if raw, specified := node.attrs["numOctaves"]; specified {
		raw = trimSVGWhitespace(raw)
		if raw == "" {
			return turbulenceConfig{}, fmt.Errorf("invalid empty SVG feTurbulence numOctaves")
		}
		// Filter Effects permits positive integer octave counts and explicitly
		// allows user agents to clamp them to 9 for 8-bit channel output.
		// Parse with big.Int so oversized but syntactically valid integers are
		// safely clamped instead of overflowing or being rejected.
		requestedOctaves, ok := new(big.Int).SetString(raw, 10)
		if !ok || requestedOctaves.Sign() < 0 {
			return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence numOctaves")
		}
		if requestedOctaves.Cmp(big.NewInt(9)) > 0 {
			octaves = 9
		} else {
			octaves = int(requestedOctaves.Int64())
		}
	}
	seed := float64(0)
	if raw, specified := node.attrs["seed"]; specified {
		raw = trimSVGWhitespace(raw)
		if raw == "" {
			return turbulenceConfig{}, fmt.Errorf("invalid empty SVG feTurbulence seed")
		}
		var end int
		seed, end, err = parseSVGNumberAt(raw, 0)
		if err != nil || end != len(raw) || math.IsNaN(seed) || math.IsInf(seed, 0) {
			return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence seed")
		}
	}
	typeRaw, typeSpecified := node.attrs["type"]
	typeName := trimSVGWhitespace(typeRaw)
	if !typeSpecified {
		typeName = "turbulence"
	}
	if typeName == "" {
		return turbulenceConfig{}, fmt.Errorf("invalid empty SVG feTurbulence type")
	}
	if typeName != "turbulence" && typeName != "fractalNoise" {
		return turbulenceConfig{}, fmt.Errorf("unsupported SVG feTurbulence type %q", typeName)
	}
	stitchRaw, stitchSpecified := node.attrs["stitchTiles"]
	stitch := trimSVGWhitespace(stitchRaw)
	if stitchSpecified && stitch == "" {
		return turbulenceConfig{}, fmt.Errorf("invalid empty SVG feTurbulence stitchTiles")
	}
	if stitch != "" && stitch != "stitch" && stitch != "noStitch" {
		return turbulenceConfig{}, fmt.Errorf("invalid SVG feTurbulence stitchTiles")
	}
	if bounds.Empty() {
		return turbulenceConfig{}, fmt.Errorf("empty SVG feTurbulence bounds")
	}
	if !turbulenceFrequencyFitsCoordinates(fx, float64(bounds.Min.X), float64(bounds.Max.X-1), 0, octaves) ||
		!turbulenceFrequencyFitsCoordinates(fy, float64(bounds.Min.Y), float64(bounds.Max.Y-1), 0, octaves) {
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

// turbulenceFrequencyFitsCoordinates prevents float-to-int overflow and
// negative lattice coordinates in the noise lookup. The raster offset is part
// of the sampled coordinate, so it must participate in the range check too.
func turbulenceFrequencyFitsCoordinates(frequency, minCoordinate, maxCoordinate, offset float64, octaves int) bool {
	if frequency == 0 {
		return true
	}
	minSample := math.Min(minCoordinate+offset, maxCoordinate+offset)
	maxSample := math.Max(minCoordinate+offset, maxCoordinate+offset)
	maxCoordinate = math.Max(math.Abs(minSample), math.Abs(maxSample))
	if maxCoordinate < 1 {
		maxCoordinate = 1
	}
	maxInt := float64(int(^uint(0) >> 1))
	octaveScale := math.Ldexp(1, octaves-1)
	maxSafe := (maxInt/4 - turbulencePerlinN) / (maxCoordinate * octaveScale)
	if frequency > maxSafe {
		return false
	}
	// turbulenceNoise adds PerlinN before converting to an integer lattice
	// index. Reject mapped coordinates that would cross below that origin;
	// Go's integer conversion truncates toward zero and is not floor there.
	return minSample*frequency*octaveScale >= -turbulencePerlinN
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
	turbulenceRandomModulus   int64 = 2147483647
	turbulenceRandomQuotient  int64 = 127773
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
				length := math.Hypot(gx, gy)
				// SVG 1.1 §15.24 normalizes each generated vector directly.
				// Do not reject vectors outside the unit circle: doing so
				// consumes extra PRNG values and changes every later gradient.
				// A zero vector is retained as zero to avoid NaN while
				// preserving the reference algorithm's two-value PRNG stride.
				if length == 0 {
					table.gradients[channel][i] = turbulenceGradient{}
				} else {
					table.gradients[channel][i] = turbulenceGradient{x: gx / length, y: gy / length}
				}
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
func stitchedTurbulenceFrequencyExtent(frequency, extent float64) float64 {
	if frequency <= 0 || extent <= 0 || !finiteMatrixValue(frequency) || !finiteMatrixValue(extent) {
		return frequency
	}
	cycles := frequency * extent
	low, high := math.Floor(cycles), math.Ceil(cycles)
	if low > 0 {
		lowFrequency, highFrequency := low/extent, high/extent
		lowChange := math.Abs(lowFrequency-frequency) / frequency
		highChange := math.Abs(highFrequency-frequency) / frequency
		if lowChange < highChange {
			cycles = low
		} else {
			cycles = high
		}
	} else {
		cycles = high
	}
	if cycles < 1 {
		cycles = 1
	}
	return cycles / extent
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
	// With an affine primitive-space sampler, stitch tile coordinates are
	// expressed in the same primitive coordinate system as the noise field,
	// not in the intermediate raster's pixel coordinates.
	tile := cfg.tile
	if !cfg.useSampleTransform || !cfg.stitch {
		tile = tile.Intersect(bounds)
	}
	if tile.Empty() {
		tile = bounds
	}

	table := newTurbulenceNoiseTable(cfg.seed)

	// Stitch mode adjusts the base frequency to an integer number of
	// cycles across the primitive-space tile. Keep fractional tile edges and
	// origins: rounding them to raster integers changes the SVG stitch period.
	frequencyX, frequencyY := cfg.frequencyX, cfg.frequencyY
	tileMinX, tileMinY := float64(tile.Min.X), float64(tile.Min.Y)
	tileWidth, tileHeight := float64(tile.Dx()), float64(tile.Dy())
	if cfg.hasPrimitiveTile {
		tileMinX, tileMinY = cfg.primitiveTile.minX, cfg.primitiveTile.minY
		tileWidth = cfg.primitiveTile.maxX - cfg.primitiveTile.minX
		tileHeight = cfg.primitiveTile.maxY - cfg.primitiveTile.minY
	}
	if cfg.stitch {
		frequencyX = stitchedTurbulenceFrequencyExtent(frequencyX, tileWidth)
		frequencyY = stitchedTurbulenceFrequencyExtent(frequencyY, tileHeight)
	}

	// Frequencies, lattice periods, and octave amplitudes are constant for
	// every pixel. Calculate them once instead of repeating math in the loop.
	type octaveConfig struct {
		frequencyX float64
		frequencyY float64
		stitch     turbulenceStitchInfo
		amplitude  float64
	}
	var octaveConfigs [9]octaveConfig
	amplitude := 1.0
	stitch := turbulenceStitchInfo{}
	if cfg.stitch {
		stitch.width = int(frequencyX*tileWidth + 0.5)
		stitch.height = int(frequencyY*tileHeight + 0.5)
		stitch.wrapX = int((tileMinX+cfg.offsetX)*frequencyX + turbulencePerlinN + float64(stitch.width))
		stitch.wrapY = int((tileMinY+cfg.offsetY)*frequencyY + turbulencePerlinN + float64(stitch.height))
	}
	for octave := 0; octave < cfg.octaves; octave++ {
		if cfg.stitch {
			// Recompute the lattice wrap boundary from the exact primitive
			// tile origin at every octave. Doubling an already-truncated
			// integer wrap loses fractional-origin information (for example,
			// floor(2*x) is not always 2*floor(x)); that breaks the opposite
			// tile seam for translated affine samplers.
			stitch.width = int(frequencyX*tileWidth + 0.5)
			stitch.height = int(frequencyY*tileHeight + 0.5)
			stitch.wrapX = int((tileMinX+cfg.offsetX)*frequencyX + turbulencePerlinN + float64(stitch.width))
			stitch.wrapY = int((tileMinY+cfg.offsetY)*frequencyY + turbulencePerlinN + float64(stitch.height))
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
	}

	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			pixelOffset := dst.PixOffset(x, y)
			var channels [4]uint8
			for channel := 0; channel < 4; channel++ {
				sum := 0.0
				for octave := 0; octave < cfg.octaves; octave++ {
					o := octaveConfigs[octave]
					sampleX, sampleY := float64(x)+cfg.offsetX, float64(y)+cfg.offsetY
					if cfg.useSampleTransform {
						sampleX, sampleY = cfg.sampleTransform.point(float64(x), float64(y))
					}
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

func trimSVGWhitespace(raw string) string {
	start := skipSVGWhitespace(raw, 0)
	end := len(raw)
	for end > start && isSVGWhitespaceByte(raw[end-1]) {
		end--
	}
	return raw[start:end]
}

func parseConvolveMatrixNumber(raw string, fallback float64) (float64, error) {
	raw = trimSVGWhitespace(raw)
	if raw == "" {
		return fallback, nil
	}
	value, end, err := parseSVGNumberAt(raw, 0)
	if err != nil || end != len(raw) {
		return 0, fmt.Errorf("invalid SVG feConvolveMatrix number %q", raw)
	}
	return value, nil
}

func parseConvolveMatrixNumberAttribute(node *svgNode, key string, fallback float64) (float64, error) {
	raw, specified := node.attrs[key]
	if !specified {
		return fallback, nil
	}
	if trimSVGWhitespace(raw) == "" {
		return 0, fmt.Errorf("invalid empty SVG feConvolveMatrix %s", key)
	}
	return parseConvolveMatrixNumber(raw, fallback)
}

func parseConvolveMatrix(node *svgNode, versions ...SVGVersion) ([]float64, int, int, float64, float64, int, int, string, bool, error) {
	if node == nil {
		return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("missing SVG feConvolveMatrix node")
	}
	version := SVGVersion2
	if len(versions) > 0 {
		version = versions[0]
	}
	maxInt := int(^uint(0) >> 1)
	parseOrder := func() (int, int, error) {
		raw, specified := node.attrs["order"]
		if !specified {
			return 3, 3, nil
		}
		raw = trimSVGWhitespace(raw)
		if raw == "" {
			return 0, 0, fmt.Errorf("invalid empty SVG feConvolveMatrix order")
		}
		invalid := func() (int, int, error) {
			return 0, 0, fmt.Errorf("invalid SVG feConvolveMatrix order")
		}
		parseDimension := func(offset int) (int, int, error) {
			value, end, parseErr := parseSVGNumberAt(raw, offset)
			if parseErr != nil {
				return 0, offset, parseErr
			}
			// SVG 2 defines non-integer order values as truncated toward zero.
			// SVG 1.1 requires integer values.
			if version == SVGVersion11 && math.Trunc(value) != value {
				return 0, offset, fmt.Errorf("SVG 1.1 feConvolveMatrix order values must be integers")
			}
			value = math.Trunc(value)
			// Order has no fixed SVG protocol maximum. Keep conversion to
			// int defined on the current architecture; the actual coefficient
			// list below, not an order-derived allocation, bounds parser memory.
			if value < 1 || value >= float64(maxInt) {
				return 0, offset, fmt.Errorf("invalid SVG feConvolveMatrix order")
			}
			return int(value), end, nil
		}
		x, offset, err := parseDimension(0)
		if err != nil {
			return invalid()
		}
		if offset == len(raw) {
			return x, x, nil
		}
		separatorStart := offset
		for offset < len(raw) && isSVGWhitespaceByte(raw[offset]) {
			offset++
		}
		if offset < len(raw) && raw[offset] == ',' {
			offset++
			for offset < len(raw) && isSVGWhitespaceByte(raw[offset]) {
				offset++
			}
		} else if offset == separatorStart {
			// number-optional-number still requires comma-wsp between values.
			return invalid()
		}
		y, end, err := parseDimension(offset)
		if err != nil {
			return invalid()
		}
		for end < len(raw) && isSVGWhitespaceByte(raw[end]) {
			end++
		}
		if end != len(raw) {
			return invalid()
		}
		return x, y, nil
	}
	columns, rows, err := parseOrder()
	if err != nil {
		return nil, 0, 0, 0, 0, 0, 0, "", false, err
	}
	if columns > maxInt/rows {
		return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix order product overflows int")
	}
	expectedKernelValues := columns * rows
	raw := trimSVGWhitespace(node.attrs["kernelMatrix"])
	if raw == "" {
		return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix requires kernelMatrix")
	}
	// SVG number-list entries require comma-wsp separators. Parse each number
	// lexically instead of using Fields so exponent signs stay within a number.
	// The capacity is bounded by the supplied attribute text, never by an
	// untrusted order value. Since a valid list needs a separator per value,
	// half the byte length plus one is a conservative upper bound.
	kernelCapacity := len(raw)/2 + 1
	if expectedKernelValues < kernelCapacity {
		kernelCapacity = expectedKernelValues
	}
	kernel := make([]float64, 0, kernelCapacity)
	kernelValueCount := 0
	for offset := 0; offset < len(raw); {
		for offset < len(raw) && isSVGWhitespaceByte(raw[offset]) {
			offset++
		}
		if offset == len(raw) || raw[offset] == ',' {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix list")
		}
		value, end, parseErr := parseSVGNumberAt(raw, offset)
		if parseErr != nil {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix number")
		}
		kernelValueCount++
		if kernelValueCount <= expectedKernelValues {
			kernel = append(kernel, value)
		}
		offset = end
		whitespaceStart := offset
		for offset < len(raw) && isSVGWhitespaceByte(raw[offset]) {
			offset++
		}
		hasWhitespace := offset > whitespaceStart
		if offset < len(raw) && raw[offset] == ',' {
			offset++
			for offset < len(raw) && isSVGWhitespaceByte(raw[offset]) {
				offset++
			}
			if offset == len(raw) || raw[offset] == ',' {
				return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix list")
			}
		} else if offset < len(raw) && !hasWhitespace {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix kernelMatrix separator")
		}
	}
	if kernelValueCount != expectedKernelValues && version == SVGVersion11 {
		return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG feConvolveMatrix kernelMatrix requires %d values", expectedKernelValues)
	}
	sum := 0.0
	for _, value := range kernel {
		sum += value
	}
	// A finite SVG kernel may still overflow while summing its coefficients.
	// When the implicit divisor is outside float64 range, scale both the
	// kernel and its divisor by the largest coefficient magnitude. This
	// preserves every convolution ratio while keeping the accumulation finite.
	_, divisorSpecified := node.attrs["divisor"]
	divisorNeedsDefault := !divisorSpecified
	if divisorSpecified && version != SVGVersion11 {
		explicitDivisor, parseErr := parseConvolveMatrixNumberAttribute(node, "divisor", sum)
		if parseErr != nil {
			return nil, 0, 0, 0, 0, 0, 0, "", false, parseErr
		}
		divisorNeedsDefault = explicitDivisor == 0
	}
	if divisorNeedsDefault && !finiteMatrixValue(sum) {
		scale := 0.0
		for _, value := range kernel {
			scale = math.Max(scale, math.Abs(value))
		}
		if scale > 0 && finiteMatrixValue(scale) {
			scaledSum := 0.0
			for i, value := range kernel {
				kernel[i] = value / scale
				scaledSum += kernel[i]
			}
			if scaledSum == 0 {
				// The SVG default divisor is one for a zero-sum kernel. Keep
				// that ratio invariant after scaling the kernel.
				sum = 1 / scale
			} else {
				sum = scaledSum
			}
		}
	}
	// The default divisor is the kernel sum, except that a zero-sum
	// kernel uses one. Resolve this before parsing the optional attribute so
	// omitted and explicitly-zero Level 1 divisors share the same fallback.
	defaultDivisor := sum
	if defaultDivisor == 0 {
		defaultDivisor = 1
	}
	divisorValue, err := parseConvolveMatrixNumberAttribute(node, "divisor", defaultDivisor)
	if err != nil {
		return nil, 0, 0, 0, 0, 0, 0, "", false, err
	}
	if _, specified := node.attrs["divisor"]; specified && divisorValue == 0 {
		if version == SVGVersion11 {
			return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("SVG 1.1 feConvolveMatrix divisor must not be zero")
		}
		// Filter Effects Level 1 treats an explicit zero divisor as the
		// computed default: the kernel sum, or one when that sum is zero.
		divisorValue = defaultDivisor
	}
	divisor := divisorValue
	bias, err := parseConvolveMatrixNumberAttribute(node, "bias", 0)
	if err != nil {
		return nil, 0, 0, 0, 0, 0, 0, "", false, err
	}
	parseTarget := func(key string, fallback, limit int) (int, error) {
		raw, specified := node.attrs[key]
		if !specified {
			return fallback, nil
		}
		raw = trimSVGWhitespace(raw)
		if raw == "" {
			return 0, fmt.Errorf("invalid empty SVG feConvolveMatrix %s", key)
		}
		v, e := strconv.Atoi(raw)
		if e != nil || v < 0 || v >= limit {
			return 0, fmt.Errorf("invalid SVG feConvolveMatrix %s", key)
		}
		return v, nil
	}
	targetX, err := parseTarget("targetX", columns/2, columns)
	if err != nil {
		return nil, 0, 0, 0, 0, 0, 0, "", false, err
	}
	targetY, err := parseTarget("targetY", rows/2, rows)
	if err != nil {
		return nil, 0, 0, 0, 0, 0, 0, "", false, err
	}
	edgeRaw, edgeSpecified := node.attrs["edgeMode"]
	edge := trimSVGWhitespace(edgeRaw)
	if !edgeSpecified {
		edge = "duplicate"
	}
	if edge != "duplicate" && edge != "wrap" && edge != "none" && (edge != "mirror" || version == SVGVersion11) {
		return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("unsupported SVG feConvolveMatrix edgeMode %q for selected SVG version", edge)
	}
	preserveRaw, preserveSpecified := node.attrs["preserveAlpha"]
	preserve := trimSVGWhitespace(preserveRaw)
	if preserveSpecified && preserve != "true" && preserve != "false" {
		return nil, 0, 0, 0, 0, 0, 0, "", false, fmt.Errorf("invalid SVG feConvolveMatrix preserveAlpha")
	}
	if kernelValueCount != expectedKernelValues {
		// Filter Effects Level 1 §9.9 makes the primitive a pass-through,
		// after the remaining attributes have been parsed and validated.
		return nil, 0, 0, 0, 0, 0, 0, "", false, nil
	}
	return kernel, columns, rows, divisor, bias, targetX, targetY, edge, preserve == "true", nil
}

func parseConvolveKernelUnitLength(node *svgNode) (float64, float64, bool, error) {
	if node == nil {
		return 0, 0, false, fmt.Errorf("missing SVG feConvolveMatrix node")
	}
	raw, specified := node.attrs["kernelUnitLength"]
	if !specified {
		return 1, 1, false, nil
	}
	if trimSVGWhitespace(raw) == "" {
		return 0, 0, true, fmt.Errorf("invalid SVG feConvolveMatrix kernelUnitLength")
	}
	x, y, err := parseFilterDeviation(raw)
	if err != nil || x <= 0 || y <= 0 {
		return 0, 0, true, fmt.Errorf("invalid SVG feConvolveMatrix kernelUnitLength")
	}
	return x, y, true, nil
}

// mirrorConvolveIndex implements the edge-inclusive mirror mode present in
// the current Filter Effects Level 1 editor's draft: -1 maps to 0, -2 maps
// to 1, and extent maps to extent-1. Published SVG 1.1 and Filter Effects
// Level 1 Recommendation text define only duplicate, wrap, and none.
func mirrorConvolveIndex(value, minValue, maxValue int) int {
	extent := maxValue - minValue
	if extent <= 1 {
		return minValue
	}
	period := 2 * extent
	offset := (value - minValue) % period
	if offset < 0 {
		offset += period
	}
	if offset >= extent {
		offset = period - 1 - offset
	}
	return minValue + offset
}

// convolveSampleRGBA samples one kernel location with the primitive's edge mode.
// Fractional kernelUnitLength offsets are interpolated in premultiplied RGBA.
func convolveSampleRGBA(src *image.RGBA, x, y float64, edgeMode string, preserveAlpha bool) [4]float64 {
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
			case "mirror":
				sx = mirrorConvolveIndex(sx, bounds.Min.X, bounds.Max.X)
				sy = mirrorConvolveIndex(sy, bounds.Min.Y, bounds.Max.Y)
			case "duplicate":
				sx = max(bounds.Min.X, min(bounds.Max.X-1, sx))
				sy = max(bounds.Min.Y, min(bounds.Max.Y-1, sy))
			default:
				if !image.Pt(sx, sy).In(bounds) {
					continue
				}
			}
			weight := (1 - fx) * (1 - fy)
			if ox == 1 {
				weight = fx * (1 - fy)
			}
			if oy == 1 {
				if ox == 0 {
					weight = (1 - fx) * fy
				} else {
					weight = fx * fy
				}
			}
			offset := src.PixOffset(sx, sy)
			alpha := float64(src.Pix[offset+3])
			for channel := 0; channel < 4; channel++ {
				value := float64(src.Pix[offset+channel])
				if preserveAlpha && channel < 3 {
					if alpha == 0 {
						value = 0
					} else {
						// feConvolveMatrix preserveAlpha operates on
						// unpremultiplied color components before convolution.
						value = value * 255 / alpha
					}
				}
				result[channel] += value * weight
			}
		}
	}
	return result
}

// writeConvolvePixel applies the SVG feConvolveMatrix channel formulas.
// RGBA storage is premultiplied, while preserveAlpha requires convolution of
// unpremultiplied color values followed by re-premultiplication with the
// destination pixel's original alpha.
func writeConvolvePixel(dst, src *image.RGBA, x, y int, sums [4]float64, divisor, bias float64, preserveAlpha bool) {
	sourceOffset := src.PixOffset(x, y)
	destinationOffset := dst.PixOffset(x, y)
	centerAlpha := float64(src.Pix[sourceOffset+3])
	if preserveAlpha {
		dst.Pix[destinationOffset+3] = src.Pix[sourceOffset+3]
		for channel := 0; channel < 3; channel++ {
			// The bias term is bias * alpha(x,y), with alpha represented
			// here in the 0..255 channel range. Re-premultiply afterward.
			straight := filterByte(sums[channel]/divisor + bias*centerAlpha)
			dst.Pix[destinationOffset+channel] = filterByte(float64(straight) * centerAlpha / 255)
		}
		return
	}
	for channel := 0; channel < 3; channel++ {
		// SVG bias is an additive normalized channel value, independent of
		// the source pixel alpha. Convert it to the 0..255 channel range only
		// after dividing the accumulated kernel result.
		dst.Pix[destinationOffset+channel] = filterByte(sums[channel]/divisor + bias*255)
	}
	dst.Pix[destinationOffset+3] = filterByte(sums[3]/divisor + bias*255)
	// image.RGBA stores premultiplied colors; keep channels within alpha.
	for channel := 0; channel < 3; channel++ {
		if dst.Pix[destinationOffset+channel] > dst.Pix[destinationOffset+3] {
			dst.Pix[destinationOffset+channel] = dst.Pix[destinationOffset+3]
		}
	}
}

// resampleSVGFilterConvolveInput maps the current filter raster onto the
// independent kernelUnitLength lattice. The affine lattice owns its sampling
// phase; source coordinates are converted from edge coordinates to the
// integer-centered convention used by sampleFilterBilinear.
// cloneSVGFilterReferenceSubtree creates an isolated instance tree for feImage.
// A shallow root copy is insufficient: original descendants retain parent links
// into the source document and can inherit declarations from unrelated ancestors.
// attachSVGFilterReferenceSelectorContext retains the referenced node's
// original ancestor/sibling relationships for CSS selector matching. The
// copied ancestry is structural only: the instance root's computed style is
// still inherited from the feImage host, not from those source ancestors.
func attachSVGFilterReferenceSelectorContext(instance, source *svgNode) {
	if instance == nil || source == nil {
		return
	}
	instance.styleInheritanceBoundary = true
	originalChild, instanceChild := source, instance
	for ancestor := source.parent; ancestor != nil; ancestor = ancestor.parent {
		context := *ancestor
		context.children = append([]*svgNode(nil), ancestor.children...)
		for i, child := range context.children {
			if child == originalChild {
				context.children[i] = instanceChild
				break
			}
		}
		context.parent = nil
		instanceChild.parent = &context
		originalChild, instanceChild = ancestor, &context
	}
}

func cloneSVGFilterReferenceSubtree(source, parent *svgNode, clones map[*svgNode]*svgNode) *svgNode {
	if source == nil {
		return nil
	}
	clone := *source
	clone.parent = parent
	if source.attrs != nil {
		clone.attrs = make(map[string]string, len(source.attrs))
		for key, value := range source.attrs {
			clone.attrs[key] = value
		}
	}
	clone.children = make([]*svgNode, len(source.children))
	clones[source] = &clone
	for i, child := range source.children {
		clone.children[i] = cloneSVGFilterReferenceSubtree(child, &clone, clones)
	}
	if source.content != nil {
		clone.content = make([]svgContentPart, len(source.content))
		for i, part := range source.content {
			clone.content[i] = part
			if part.child != nil {
				if childClone := clones[part.child]; childClone != nil {
					clone.content[i].child = childClone
				} else {
					clone.content[i].child = cloneSVGFilterReferenceSubtree(part.child, &clone, clones)
				}
			}
		}
	}
	return &clone
}

func resampleSVGFilterConvolveInput(dst, src *image.RGBA, lattice svgFilterLightingSamplingLattice) error {
	if dst == nil || src == nil || src.Bounds().Empty() || dst.Bounds().Empty() || dst.Bounds() != lattice.bounds ||
		!lattice.latticeToRaster.finite() {
		return fmt.Errorf("invalid SVG feConvolveMatrix lattice input")
	}
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			rasterX, rasterY := lattice.latticeToRaster.point(float64(x)+0.5, float64(y)+0.5)
			if !finiteMatrixValue(rasterX) || !finiteMatrixValue(rasterY) {
				return fmt.Errorf("non-finite SVG feConvolveMatrix lattice input coordinate")
			}
		}
	}
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			rasterX, rasterY := lattice.latticeToRaster.point(float64(x)+0.5, float64(y)+0.5)
			sampleFilterBilinear(dst, x, y, src, rasterX-0.5, rasterY-0.5)
		}
	}
	return nil
}

// resampleSVGFilterConvolveOutput restores the convolved KUL lattice to the
// original filter raster. It preflights every inverse mapping before writing
// so malformed/extreme transforms cannot leave a partially restored surface.
func resampleSVGFilterConvolveOutput(dst, src *image.RGBA, lattice svgFilterLightingSamplingLattice) error {
	if dst == nil || src == nil || dst.Bounds().Empty() || src.Bounds() != lattice.bounds ||
		!lattice.rasterToLattice.finite() {
		return fmt.Errorf("invalid SVG feConvolveMatrix lattice output")
	}
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			latticeX, latticeY := lattice.rasterToLattice.point(float64(x)+0.5, float64(y)+0.5)
			if !finiteMatrixValue(latticeX) || !finiteMatrixValue(latticeY) {
				return fmt.Errorf("non-finite SVG feConvolveMatrix lattice output coordinate")
			}
		}
	}
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			latticeX, latticeY := lattice.rasterToLattice.point(float64(x)+0.5, float64(y)+0.5)
			sampleFilterBilinear(dst, x, y, src, latticeX-0.5, latticeY-0.5)
		}
	}
	return nil
}

func convolveMatrixRGBAWithUnitLength(dst, src *image.RGBA, kernel []float64, columns, rows int,
	divisor, bias float64, targetX, targetY int, edgeMode string, preserveAlpha bool,
	stepX, stepY matrix) {
	bounds := src.Bounds()
	weightScale := 0.0
	for _, weight := range kernel {
		weightScale = math.Max(weightScale, math.Abs(weight))
	}
	scaledDivisor := divisor
	if weightScale > 0 {
		scaledDivisor = divisor / weightScale
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var sums [4]float64
			for ky := 0; ky < rows; ky++ {
				for kx := 0; kx < columns; kx++ {
					// stepX and stepY encode the raster-space displacement
					// contributed by each kernel axis. Their X/Y components are
					// stored in (a,b) and (a,d), respectively, by the lattice
					// construction used for feConvolveMatrix.
					dx := float64(kx-targetX)*stepX.a + float64(ky-targetY)*stepY.a
					dy := float64(kx-targetX)*stepX.b + float64(ky-targetY)*stepY.d
					sample := convolveSampleRGBA(src, float64(x)+dx, float64(y)+dy, edgeMode, preserveAlpha)
					// SVG defines kernelMatrix in matrix order but applies it rotated 180 degrees.
					weight := kernel[(rows-1-ky)*columns+(columns-1-kx)]
					if weightScale > 0 {
						weight /= weightScale
					}
					for channel := 0; channel < 4; channel++ {
						sums[channel] += sample[channel] * weight
					}
				}
			}
			writeConvolvePixel(dst, src, x, y, sums, scaledDivisor, bias, preserveAlpha)
		}
	}
}

// filterPrimitiveDeviceRadii maps primitive-space X/Y lengths into the
// raster axes. Separable blur and rectangular morphology kernels cannot
// represent a general rotated/sheared footprint; reject those cases instead
// of silently treating primitive-space lengths as device pixels.
// filterPrimitiveAxisAligned reports whether a primitive-space rectangular
// kernel remains axis-aligned in the raster coordinate system.
func filterPrimitiveAxisAligned(m matrix) bool {
	const epsilon = 1e-9
	nearZero := func(v float64) bool { return math.Abs(v) <= epsilon }
	return (nearZero(m.b) && nearZero(m.c)) || (nearZero(m.a) && nearZero(m.d))
}

// filterPrimitiveMorphologyExtents computes the axis-aligned raster-space
// bounds of a primitive-space rectangular morphology kernel.
func filterPrimitiveMorphologyExtents(m matrix, x, y float64) (float64, float64, error) {
	if !m.finite() || !finiteMatrixValue(x) || !finiteMatrixValue(y) || x < 0 || y < 0 {
		return 0, 0, fmt.Errorf("invalid SVG morphology transform or radius")
	}
	determinant := m.a*m.d - m.b*m.c
	if !finiteMatrixValue(determinant) || math.Abs(determinant) < 1e-15 {
		return 0, 0, fmt.Errorf("%w: singular morphology transform", ErrUnsupportedTransform)
	}
	extentX := math.Abs(m.a)*x + math.Abs(m.c)*y
	extentY := math.Abs(m.b)*x + math.Abs(m.d)*y
	if !finiteMatrixValue(extentX) || !finiteMatrixValue(extentY) {
		return 0, 0, fmt.Errorf("non-finite SVG morphology kernel extent")
	}
	return extentX, extentY, nil
}

// morphologyRGBAAffine applies a rectangular primitive-space morphology
// kernel after its complete affine transform into raster space. Sampling is
// performed at raster pixel centers; pixels outside the source are transparent.
// morphologyLineWindow applies a sliding minimum or maximum over the
// asymmetric source interval [i+minOffset, i+maxOffset]. It keeps the same
// transparent exterior semantics as morphologyRGBAAffine while doing linear
// work per scanline instead of visiting every kernel pixel for every output.
func morphologyLineWindow(dst, src []uint8, minOffset, maxOffset int, dilate bool, deque []int) {
	if len(dst) == 0 {
		return
	}
	head, tail, next := 0, 0, 0
	for i := range dst {
		left, right := i+minOffset, i+maxOffset
		for next < len(src) && next <= right {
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
		if left < 0 || right >= len(src) {
			if !dilate {
				dst[i] = 0
				continue
			}
		}
		if head == tail {
			dst[i] = 0
		} else {
			dst[i] = src[deque[head]]
		}
	}
}

// morphologyRGBAAffine applies a rectangular primitive-space morphology
// kernel after its complete affine transform into raster space. Each
// horizontal raster row of the transformed parallelogram is a contiguous
// interval; processing those intervals with monotonic deques reduces the
// general-affine path from O(pixels*kernel-area) to O(pixels*kernel-height).
func morphologyRGBAAffine(dst, src *image.RGBA, primitiveToRaster matrix, radiusX, radiusY float64, dilate bool) {
	bounds := src.Bounds()
	determinant := primitiveToRaster.a*primitiveToRaster.d - primitiveToRaster.b*primitiveToRaster.c
	invA := primitiveToRaster.d / determinant
	invB := -primitiveToRaster.b / determinant
	invC := -primitiveToRaster.c / determinant
	invD := primitiveToRaster.a / determinant
	extentX := int(math.Ceil(math.Abs(primitiveToRaster.a)*radiusX + math.Abs(primitiveToRaster.c)*radiusY))
	extentY := int(math.Ceil(math.Abs(primitiveToRaster.b)*radiusX + math.Abs(primitiveToRaster.d)*radiusY))

	type rowSpan struct {
		dy, minDX, maxDX int
	}
	spans := make([]rowSpan, 0, 2*extentY+1)
	const epsilon = 1e-9
	for dy := -extentY; dy <= extentY; dy++ {
		minDX, maxDX := extentX+1, -extentX-1
		for dx := -extentX; dx <= extentX; dx++ {
			primitiveX := invA*float64(dx) + invC*float64(dy)
			primitiveY := invB*float64(dx) + invD*float64(dy)
			if math.Abs(primitiveX) <= radiusX+epsilon && math.Abs(primitiveY) <= radiusY+epsilon {
				if dx < minDX {
					minDX = dx
				}
				if dx > maxDX {
					maxDX = dx
				}
			}
		}
		if minDX <= maxDX {
			spans = append(spans, rowSpan{dy: dy, minDX: minDX, maxDX: maxDX})
		}
	}

	initial := uint8(0)
	if !dilate {
		initial = 255
	}
	for i := range dst.Pix {
		dst.Pix[i] = initial
	}
	width := bounds.Dx()
	lineIn := make([]uint8, width)
	lineOut := make([]uint8, width)
	deque := make([]int, width)
	for _, span := range spans {
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			sourceY := y + span.dy
			for channel := 0; channel < 4; channel++ {
				if sourceY < bounds.Min.Y || sourceY >= bounds.Max.Y {
					clear(lineOut)
				} else {
					row := src.PixOffset(bounds.Min.X, sourceY)
					for x := 0; x < width; x++ {
						lineIn[x] = src.Pix[row+x*4+channel]
					}
					morphologyLineWindow(lineOut, lineIn, span.minDX, span.maxDX, dilate, deque)
				}
				destinationRow := dst.PixOffset(bounds.Min.X, y)
				for x := 0; x < width; x++ {
					index := destinationRow + x*4 + channel
					value := lineOut[x]
					if dilate {
						if value > dst.Pix[index] {
							dst.Pix[index] = value
						}
					} else if value < dst.Pix[index] {
						dst.Pix[index] = value
					}
				}
			}
		}
	}
}

func filterPrimitiveDeviceRadii(m matrix, x, y float64, allowIsotropicRotation bool) (float64, float64, error) {
	if x == 0 && y == 0 {
		return 0, 0, nil
	}
	const epsilon = 1e-9
	nearZero := func(v float64) bool { return math.Abs(v) <= epsilon }
	if nearZero(m.b) && nearZero(m.c) {
		return x * math.Abs(m.a), y * math.Abs(m.d), nil
	}
	if nearZero(m.a) && nearZero(m.d) {
		return y * math.Abs(m.c), x * math.Abs(m.b), nil
	}
	if allowIsotropicRotation && math.Abs(x-y) <= epsilon*math.Max(1, math.Max(x, y)) {
		columnX, columnY := math.Hypot(m.a, m.b), math.Hypot(m.c, m.d)
		dot := m.a*m.c + m.b*m.d
		if math.Abs(dot) <= epsilon*math.Max(1, columnX*columnY) &&
			math.Abs(columnX-columnY) <= epsilon*math.Max(1, math.Max(columnX, columnY)) {
			scale := (columnX + columnY) / 2
			return x * scale, y * scale, nil
		}
	}
	return 0, 0, fmt.Errorf("%w: filter primitive kernel is rotated or sheared relative to the raster axes", ErrUnsupportedTransform)
}

func convolvePrimitiveUnitMatrix(target, filter *svgNode, m matrix, ids map[string]*svgNode, budgets ...*temporarySurfaceBudget) (matrix, error) {
	units, unitsErr := parseFilterEnumAttribute(filter, "primitiveUnits", "userSpaceOnUse")
	if unitsErr != nil {
		return matrix{}, unitsErr
	}
	var budget *temporarySurfaceBudget
	if len(budgets) > 0 {
		budget = budgets[0]
	}
	if units == "userSpaceOnUse" {
		// User-space primitive lengths are measured in the coordinate system
		// established by the referencing element. Include its transform and,
		// for <use>, the SVG 2 supplemental x/y translation.
		viewportWidth, viewportHeight := 0.0, 0.0
		if budget != nil {
			viewportWidth, viewportHeight = budget.viewportWidth, budget.viewportHeight
		}
		return svgFilterUserSpaceTargetMatrix(target, m, viewportWidth, viewportHeight, budget)
	}
	if units != "objectBoundingBox" {
		return matrix{}, fmt.Errorf("unsupported SVG primitiveUnits %q", units)
	}
	bounds, err := nodeGeometryBounds(target, ids, make(map[string]bool), budget)
	if err != nil {
		return matrix{}, err
	}
	if !bounds.valid || bounds.maxX <= bounds.minX || bounds.maxY <= bounds.minY {
		return matrix{}, fmt.Errorf("SVG filter target has empty or degenerate bounds for objectBoundingBox primitiveUnits")
	}
	// Object-bounding-box coordinates are normalized against geometry bounds
	// in the target's local user space. Apply the host transform before that
	// box mapping. For <use>, nodeGeometryBounds already includes the
	// supplemental x/y placement in the measured instance bounds, so do not
	// append that translation a second time here.
	targetTransform := identity()
	if target.name != "svg" {
		targetTransform, err = nodeTransform(target)
		if err != nil {
			return matrix{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
		}
	}
	base, err := multiplyFiniteMatrices(m, targetTransform)
	if err != nil {
		return matrix{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
	}
	return multiplyFiniteMatrices(base, matrix{
		a: bounds.maxX - bounds.minX, d: bounds.maxY - bounds.minY,
		e: bounds.minX, f: bounds.minY,
	})
}

func convolveMatrixRGBA(dst, src *image.RGBA, kernel []float64, columns, rows int, divisor, bias float64, targetX, targetY int, edgeMode string, preserveAlpha bool) {
	bounds := src.Bounds()
	weightScale := 0.0
	for _, weight := range kernel {
		weightScale = math.Max(weightScale, math.Abs(weight))
	}
	scaledDivisor := divisor
	if weightScale > 0 {
		scaledDivisor = divisor / weightScale
	}
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			var sums [4]float64
			for ky := 0; ky < rows; ky++ {
				for kx := 0; kx < columns; kx++ {
					sx, sy := x+kx-targetX, y+ky-targetY
					if edgeMode == "wrap" {
						sx = bounds.Min.X + ((sx-bounds.Min.X)%bounds.Dx()+bounds.Dx())%bounds.Dx()
						sy = bounds.Min.Y + ((sy-bounds.Min.Y)%bounds.Dy()+bounds.Dy())%bounds.Dy()
					} else if edgeMode == "mirror" {
						sx = mirrorConvolveIndex(sx, bounds.Min.X, bounds.Max.X)
						sy = mirrorConvolveIndex(sy, bounds.Min.Y, bounds.Max.Y)
					} else if edgeMode == "duplicate" {
						sx = max(bounds.Min.X, min(bounds.Max.X-1, sx))
						sy = max(bounds.Min.Y, min(bounds.Max.Y-1, sy))
					} else if !image.Pt(sx, sy).In(bounds) {
						continue
					}
					si := src.PixOffset(sx, sy)
					weight := kernel[(rows-1-ky)*columns+(columns-1-kx)]
					if weightScale > 0 {
						weight /= weightScale
					}
					alpha := float64(src.Pix[si+3])
					for ch := 0; ch < 4; ch++ {
						value := float64(src.Pix[si+ch])
						if preserveAlpha && ch < 3 {
							if alpha == 0 {
								value = 0
							} else {
								value = value * 255 / alpha
							}
						}
						sums[ch] += value * weight
					}
				}
			}
			writeConvolvePixel(dst, src, x, y, sums, scaledDivisor, bias, preserveAlpha)
		}
	}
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
			dst[i] = src[deque[head]]
		}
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
				}
				morphologyLineWithDeque(lineOut, lineIn, radius, dilate, deque)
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
			for x := 0; x < width; x++ {
				lineIn[x] = src.Pix[src.PixOffset(bounds.Min.X+x, y)+ch]
			}
			morphologyLineWithDeque(lineOut[:width], lineIn[:width], radiusX, dilate, deque)
			for x := 0; x < width; x++ {
				tmp.Pix[tmp.PixOffset(bounds.Min.X+x, y)+ch] = lineOut[x]
			}
		}
	}
	for x := bounds.Min.X; x < bounds.Max.X; x++ {
		for ch := 0; ch < 4; ch++ {
			for y := 0; y < height; y++ {
				lineIn[y] = tmp.Pix[tmp.PixOffset(x, bounds.Min.Y+y)+ch]
			}
			morphologyLineWithDeque(lineOut[:height], lineIn[:height], radiusY, dilate, deque)
			for y := 0; y < height; y++ {
				dst.Pix[dst.PixOffset(x, bounds.Min.Y+y)+ch] = lineOut[y]
			}
		}
	}
}

type componentTransferFunction struct {
	kind                                          string
	values                                        []float64
	slope, intercept, amplitude, exponent, offset float64
}

func parseComponentTransfer(primitive *svgNode) ([4]componentTransferFunction, error) {
	var functions [4]componentTransferFunction
	indexes := map[string]int{"feFuncR": 0, "feFuncG": 1, "feFuncB": 2, "feFuncA": 3}
	for _, child := range primitive.children {
		if isSVGFilterInertChildElement(child.name) {
			continue
		}
		index, ok := indexes[child.name]
		if !ok {
			return functions, fmt.Errorf("%w: component transfer child %s", ErrUnsupportedElement, child.name)
		}
		// Filter Effects specifies that the last transfer function of a
		// given channel wins when the same feFunc* element occurs more than
		// once. Parse every occurrence in document order and overwrite the
		// prior channel function.
		fn, err := parseComponentTransferFunction(child)
		if err != nil {
			return functions, fmt.Errorf("%s: %w", child.name, err)
		}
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
	kind, enumErr := parseFilterEnumAttribute(node, "type", "identity")
	if enumErr != nil {
		return componentTransferFunction{}, enumErr
	}
	fn := componentTransferFunction{kind: kind, slope: 1, amplitude: 1, exponent: 1}
	switch fn.kind {
	case "identity":
	case "table", "discrete":
		values, err := parseComponentTransferTableValues(node.attrs["tableValues"])
		if err != nil {
			return fn, fmt.Errorf("%s tableValues: %w", fn.kind, err)
		}
		// An empty table lookup is explicitly defined as identity by the
		// specification. A discrete lookup, however, requires at least one
		// step; with zero entries its step function has no defined output.
		if fn.kind == "discrete" && len(values) == 0 {
			return fn, fmt.Errorf("discrete tableValues must contain at least one value")
		}
		fn.values = values
	case "linear":
		var err error
		fn.slope, err = parseFilterNumberAttribute(node, "slope", 1)
		if err != nil {
			return fn, err
		}
		fn.intercept, err = parseFilterNumberAttribute(node, "intercept", 0)
		if err != nil {
			return fn, err
		}
	case "gamma":
		var err error
		fn.amplitude, err = parseFilterNumberAttribute(node, "amplitude", 1)
		if err != nil {
			return fn, err
		}
		fn.exponent, err = parseFilterNumberAttribute(node, "exponent", 1)
		if err != nil {
			return fn, err
		}
		fn.offset, err = parseFilterNumberAttribute(node, "offset", 0)
		if err != nil {
			return fn, err
		}
		// Bound the exponent before evaluation. Besides rejecting negative
		// powers (which are undefined at zero), the upper limit prevents
		// pathological transfer curves from amplifying floating-point work
		// and matches the renderer's bounded filter-parameter policy.
		if fn.exponent < 0 || fn.exponent > 16 {
			return fn, fmt.Errorf("gamma exponent must be within [0, 16]")
		}
	default:
		return fn, fmt.Errorf("unsupported component transfer type %q", fn.kind)
	}
	return fn, nil
}

// parseComponentTransferTableValues parses the SVG number-list grammar used
// by tableValues. In addition to comma-wsp, SVG permits adjacent numbers when
// the following number begins with an explicit sign (for example, "0.2-0.4").
func parseComponentTransferTableValues(raw string) ([]float64, error) {
	// Transfer-function table entries are unrestricted SVG <number> values;
	// unlike several other filter parameter lists, they are not limited to
	// [-16, 16]. Keep a count bound for predictable memory use, while the
	// shared SVG number parser rejects non-finite values.
	values := make([]float64, 0, 8)
	offset := skipSVGWhitespace(raw, 0)
	if offset == len(raw) {
		return values, nil
	}
	for {
		value, next, err := parseSVGNumberAt(raw, offset)
		if err != nil {
			return nil, fmt.Errorf("invalid component transfer table number at byte %d", offset)
		}
		values = append(values, value)
		if len(values) > 256 {
			return nil, fmt.Errorf("component transfer tableValues count exceeds limit")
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
				return nil, fmt.Errorf("invalid component transfer tableValues separator")
			}
			continue
		}
		if !hasWhitespace && raw[offset] != '+' && raw[offset] != '-' {
			return nil, fmt.Errorf("invalid component transfer tableValues separator at byte %d", offset)
		}
	}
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
		if len(fn.values) == 0 {
			return v
		}
		if len(fn.values) == 1 {
			return fn.values[0]
		}
		position := v * float64(len(fn.values)-1)
		index := int(math.Floor(position))
		if index >= len(fn.values)-1 {
			return fn.values[len(fn.values)-1]
		}
		fraction := position - float64(index)
		return fn.values[index]*(1-fraction) + fn.values[index+1]*fraction
	case "discrete":
		if len(fn.values) == 0 {
			return v
		}
		index := int(math.Floor(v * float64(len(fn.values))))
		if index >= len(fn.values) {
			index = len(fn.values) - 1
		}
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
	applyComponentTransferInColorSpace(dst, src, functions, false)
}

// applyComponentTransferInColorSpace evaluates RGB transfer functions in the
// primitive's interpolation space without quantizing extended arithmetic
// intermediates through an 8-bit temporary surface. Converting an unassociated
// sRGB component greater than 1 to linearRGB can itself produce a value > 1;
// storing that value in premultiplied uint8 RGBA would irreversibly clip it.
func applyComponentTransferInColorSpace(dst, src *image.RGBA, functions [4]componentTransferFunction, linearRGB bool) {
	bounds := src.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			si, di := src.PixOffset(x, y), dst.PixOffset(x, y)
			alpha := float64(src.Pix[si+3]) / 255
			var channels [4]float64
			for ch := 0; ch < 3; ch++ {
				if alpha > 0 {
					channels[ch] = float64(src.Pix[si+ch]) / 255 / alpha
				} else {
					channels[ch] = float64(src.Pix[si+ch]) / 255
				}
				if linearRGB {
					channels[ch] = srgbToLinear(channels[ch])
				}
			}
			channels[3] = alpha
			for ch := 0; ch < 4; ch++ {
				channels[ch] = math.Max(0, math.Min(1, functions[ch].apply(channels[ch])))
			}
			newAlpha := channels[3]
			for ch := 0; ch < 3; ch++ {
				value := channels[ch]
				if linearRGB {
					value = linearToSRGB(value)
				}
				dst.Pix[di+ch] = filterByte(value * newAlpha * 255)
			}
			dst.Pix[di+3] = filterByte(newAlpha * 255)
		}
	}
}

// parseColorMatrixValues validates the parameters for the SVG feColorMatrix
// primitive. Values are kept as floats until pixel processing to avoid
// repeated quantization.
func parseColorMatrixNumberList(raw string) ([]float64, error) {
	values := make([]float64, 0, 20)
	offset := skipSVGWhitespace(raw, 0)
	if offset == len(raw) {
		return values, nil
	}
	for {
		value, next, err := parseSVGNumberAt(raw, offset)
		if err != nil {
			return nil, fmt.Errorf("invalid SVG feColorMatrix number at byte %d", offset)
		}
		values = append(values, value)
		if len(values) > 20 {
			return nil, fmt.Errorf("SVG feColorMatrix values exceed 20 entries")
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
				return nil, fmt.Errorf("invalid SVG feColorMatrix comma separator")
			}
			continue
		}
		if !hasWhitespace && raw[offset] != '+' && raw[offset] != '-' {
			return nil, fmt.Errorf("invalid SVG feColorMatrix number separator at byte %d", offset)
		}
	}
}

// parseColorMatrixValues is retained as a convenience for callers that
// represent an omitted values attribute with an empty string.
func parseColorMatrixValues(mode, raw string) ([]float64, error) {
	return parseColorMatrixValuesWithPresence(mode, raw, raw != "")
}

// parseColorMatrixValuesWithPresence validates SVG 1.1 feColorMatrix
// parameters while preserving the distinction between an omitted attribute
// (which has a type-specific default) and an explicitly empty attribute
// (which is not a valid number list).
func parseColorMatrixValuesWithPresence(mode, raw string, specified bool) ([]float64, error) {
	values, err := parseColorMatrixNumberList(raw)
	if err != nil {
		return nil, fmt.Errorf("SVG feColorMatrix values: %w", err)
	}
	if specified && len(values) == 0 {
		return nil, fmt.Errorf("SVG feColorMatrix values must not be empty when specified")
	}
	switch mode {
	case "matrix":
		if len(values) == 0 {
			values = []float64{1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0, 0, 0, 0, 0, 1, 0}
		} else if len(values) != 20 {
			return nil, fmt.Errorf("SVG feColorMatrix type=matrix requires 20 values")
		}
	case "saturate", "hueRotate":
		if len(values) == 0 {
			values = []float64{1}
			if mode == "hueRotate" {
				values[0] = 0
			}
		}
		if len(values) != 1 {
			return nil, fmt.Errorf("SVG feColorMatrix type=%s requires one value", mode)
		}
		if mode == "saturate" && (values[0] < 0 || values[0] > 1) {
			return nil, fmt.Errorf("SVG 1.1 feColorMatrix saturate value must be between 0 and 1")
		}
	case "luminanceToAlpha":
		if len(values) != 0 {
			return nil, fmt.Errorf("SVG feColorMatrix type=luminanceToAlpha does not accept values")
		}
	default:
		return nil, fmt.Errorf("unsupported SVG feColorMatrix type %q", mode)
	}
	return values, nil
}

// applyColorMatrixRow evaluates a five-term matrix row. For ordinary SVG
// coefficients the direct path is both faster and sufficiently precise. Very
// large finite coefficients use a scaled compensated sum so intermediate
// overflow does not turn a mathematically finite cancellation into NaN.
func applyColorMatrixRow(matrix [20]float64, row int, input [5]float64) float64 {
	const largeCoefficientThreshold = 1e150
	start := row * 5
	scale := 0.0
	for column := 0; column < 5; column++ {
		coefficient := math.Abs(matrix[start+column])
		if coefficient > scale {
			scale = coefficient
		}
	}
	if scale <= largeCoefficientThreshold || math.IsInf(scale, 0) || math.IsNaN(scale) {
		var sum float64
		for column := 0; column < 5; column++ {
			sum += matrix[start+column] * input[column]
		}
		return sum
	}

	// Preserve low-magnitude residuals across cancellation of extreme
	// coefficients. Scaling into float64 first can round a small coefficient
	// away before the large terms cancel (for example, 0.5 next to 1e308).
	// The exact rational sum is bounded to this five-term exceptional path.
	var exactSum big.Rat
	var coefficient, sample, term big.Rat
	for column := 0; column < 5; column++ {
		coefficientValue, sampleValue := matrix[start+column], input[column]
		if math.IsNaN(coefficientValue) || math.IsInf(coefficientValue, 0) ||
			math.IsNaN(sampleValue) || math.IsInf(sampleValue, 0) {
			var sum float64
			for index := 0; index < 5; index++ {
				sum += matrix[start+index] * input[index]
			}
			return sum
		}
		coefficient.SetFloat64(coefficientValue)
		sample.SetFloat64(sampleValue)
		term.Mul(&coefficient, &sample)
		exactSum.Add(&exactSum, &term)
	}
	result, _ := exactSum.Float64()
	return result
}

func applyColorMatrix(dst, src *image.RGBA, mode string, values []float64) {
	applyColorMatrixInColorSpace(dst, src, mode, values, false)
}

// applyColorMatrixInColorSpace keeps matrix arithmetic in float64 in the
// selected interpolation space, avoiding 8-bit clipping of extended inputs.
func applyColorMatrixInColorSpace(dst, src *image.RGBA, mode string, values []float64, linearRGB bool) {
	b := src.Bounds()
	var matrix [20]float64
	switch mode {
	case "matrix":
		copy(matrix[:], values)
	case "saturate":
		s := values[0]
		matrix = [20]float64{
			0.213 + 0.787*s, 0.715 - 0.715*s, 0.072 - 0.072*s, 0, 0,
			0.213 - 0.213*s, 0.715 + 0.285*s, 0.072 - 0.072*s, 0, 0,
			0.213 - 0.213*s, 0.715 - 0.715*s, 0.072 + 0.928*s, 0, 0,
			0, 0, 0, 1, 0,
		}
	case "hueRotate":
		radians := math.Mod(values[0], 360) * math.Pi / 180
		cos, sin := math.Cos(radians), math.Sin(radians)
		matrix = [20]float64{
			0.213 + cos*0.787 - sin*0.213, 0.715 - cos*0.715 - sin*0.715, 0.072 - cos*0.072 + sin*0.928, 0, 0,
			0.213 - cos*0.213 + sin*0.143, 0.715 + cos*0.285 + sin*0.140, 0.072 - cos*0.072 - sin*0.283, 0, 0,
			0.213 - cos*0.213 - sin*0.787, 0.715 - cos*0.715 + sin*0.715, 0.072 + cos*0.928 + sin*0.072, 0, 0,
			0, 0, 0, 1, 0,
		}
	case "luminanceToAlpha":
		matrix = [20]float64{
			0, 0, 0, 0, 0,
			0, 0, 0, 0, 0,
			0, 0, 0, 0, 0,
			0.2125, 0.7154, 0.0721, 0, 0,
		}
	}

	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			si, di := src.PixOffset(x, y), dst.PixOffset(x, y)
			alpha := float64(src.Pix[si+3]) / 255
			var input [5]float64
			for channel := 0; channel < 3; channel++ {
				input[channel] = float64(src.Pix[si+channel]) / 255
				if alpha > 0 {
					input[channel] /= alpha
				}
			}
			if linearRGB {
				for channel := 0; channel < 3; channel++ {
					input[channel] = srgbToLinear(input[channel])
				}
			}
			input[3], input[4] = alpha, 1
			var output [4]float64
			for row := 0; row < 4; row++ {
				output[row] = applyColorMatrixRow(matrix, row, input)
				output[row] = math.Max(0, math.Min(1, output[row]))
			}
			outputAlpha := output[3]
			for channel := 0; channel < 3; channel++ {
				value := output[channel]
				if linearRGB {
					value = linearToSRGB(value)
				}
				dst.Pix[di+channel] = filterByte(value * outputAlpha * 255)
			}
			dst.Pix[di+3] = filterByte(outputAlpha * 255)
		}
	}
}

func parseCompositeCoefficientAttribute(node *svgNode, key string) (float64, error) {
	raw, specified := node.attrs[key]
	if !specified {
		return 0, nil
	}
	if trimSVGWhitespace(raw) == "" {
		return 0, fmt.Errorf("invalid empty SVG feComposite %s", key)
	}
	return parseCompositeCoefficient(raw)
}

func parseCompositeCoefficient(raw string) (float64, error) {
	raw = trimSVGWhitespace(raw)
	if raw == "" {
		return 0, nil
	}
	value, end, err := parseSVGNumberAt(raw, 0)
	if err != nil || skipSVGWhitespace(raw, end) != len(raw) {
		return 0, fmt.Errorf("invalid SVG feComposite coefficient %q", raw)
	}
	return value, nil
}

// parseSVGFilterRes parses SVG 1.1's number-optional-number filterRes.
// Values are truncated toward zero after checking the non-negative constraint.
// svgFilterRasterSpace maps the device-space filter allocation bounds to the
// explicitly requested SVG 1.1 intermediate raster. rasterToUser maps raster
// sample centers into device space; userToRaster maps device pixel centers
// back into the filterRes grid. With an affine filter transform, these axes
// remain aligned with the referencing element's user coordinate system.
type svgFilterRasterSpace struct {
	userBounds   image.Rectangle
	rasterBounds image.Rectangle
	userToRaster matrix
	rasterToUser matrix
}

func (space svgFilterRasterSpace) userRectToRaster(bounds image.Rectangle) image.Rectangle {
	bounds = bounds.Intersect(space.userBounds)
	if bounds.Empty() || space.rasterBounds.Empty() {
		return image.Rectangle{}
	}
	corners := [][2]float64{
		{float64(bounds.Min.X), float64(bounds.Min.Y)},
		{float64(bounds.Max.X), float64(bounds.Min.Y)},
		{float64(bounds.Max.X), float64(bounds.Max.Y)},
		{float64(bounds.Min.X), float64(bounds.Max.Y)},
	}
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, corner := range corners {
		x, y := space.userToRaster.point(corner[0], corner[1])
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) {
			return image.Rectangle{}
		}
		minX, minY = math.Min(minX, x), math.Min(minY, y)
		maxX, maxY = math.Max(maxX, x), math.Max(maxY, y)
	}
	mapped := image.Rect(int(math.Floor(minX)), int(math.Floor(minY)),
		int(math.Ceil(maxX)), int(math.Ceil(maxY)))
	return mapped.Intersect(space.rasterBounds)
}

func newSVGFilterRasterSpace(userBounds image.Rectangle, width, height int) (svgFilterRasterSpace, error) {
	if userBounds.Empty() || width <= 0 || height <= 0 {
		return svgFilterRasterSpace{}, ErrTemporaryPixelLimit
	}
	w, h := uint64(width), uint64(height)
	if w > uint64(maxTemporarySurfacePixels) || h > uint64(maxTemporarySurfacePixels) ||
		(h != 0 && w > uint64(maxTemporarySurfacePixels)/h) {
		return svgFilterRasterSpace{}, ErrTemporaryPixelLimit
	}
	userWidth, userHeight := float64(userBounds.Dx()), float64(userBounds.Dy())
	scaleX, scaleY := float64(width)/userWidth, float64(height)/userHeight
	if !finiteMatrixValue(scaleX) || !finiteMatrixValue(scaleY) || scaleX <= 0 || scaleY <= 0 {
		return svgFilterRasterSpace{}, fmt.Errorf("invalid SVG filter raster transform")
	}
	toRaster := matrix{a: scaleX, d: scaleY, e: -float64(userBounds.Min.X) * scaleX, f: -float64(userBounds.Min.Y) * scaleY}
	toUser := matrix{a: 1 / scaleX, d: 1 / scaleY, e: float64(userBounds.Min.X), f: float64(userBounds.Min.Y)}
	if !toRaster.finite() || !toUser.finite() {
		return svgFilterRasterSpace{}, fmt.Errorf("non-finite SVG filter raster transform")
	}
	return svgFilterRasterSpace{
		userBounds:   userBounds,
		rasterBounds: image.Rect(0, 0, width, height),
		userToRaster: toRaster,
		rasterToUser: toUser,
	}, nil
}

type svgFilterRasterGeometry struct {
	filterToDevice      matrix
	x, y, width, height float64
	valid               bool
}

// invertSVGFilterMatrix converts an affine transform to its inverse while
// reusing the renderer's scaled determinant calculation for ill-conditioned
// transforms.
func invertSVGFilterMatrix(transform matrix) (matrix, bool) {
	inverse, ok := newAffineInverse(transform)
	if !ok {
		return matrix{}, false
	}
	a := (inverse.d / inverse.det) * inverse.invScaleX
	b := (-inverse.b / inverse.det) * inverse.invScaleY
	c := (-inverse.c / inverse.det) * inverse.invScaleX
	d := (inverse.a / inverse.det) * inverse.invScaleY
	result := matrix{
		a: a, b: b, c: c, d: d,
		e: -(a*transform.e + c*transform.f),
		f: -(b*transform.e + d*transform.f),
	}
	return result, result.finite()
}

// newSVGFilterRasterSpaceWithGeometry constructs filterRes in the filter's
// own coordinate system, then maps that grid through the complete affine
// filter transform into device space. The integer device AABB remains only an
// allocation/iteration bound; it does not define the intermediate raster axes.
func newSVGFilterRasterSpaceWithGeometry(deviceBounds image.Rectangle, width, height int, geometry svgFilterRasterGeometry) (svgFilterRasterSpace, error) {
	if deviceBounds.Empty() || width <= 0 || height <= 0 || !geometry.valid ||
		!geometry.filterToDevice.finite() || !finiteMatrixValue(geometry.x) ||
		!finiteMatrixValue(geometry.y) || !finiteMatrixValue(geometry.width) ||
		!finiteMatrixValue(geometry.height) || geometry.width <= 0 || geometry.height <= 0 {
		return svgFilterRasterSpace{}, fmt.Errorf("invalid SVG filter raster geometry")
	}
	w, h := uint64(width), uint64(height)
	if w > uint64(maxTemporarySurfacePixels) || h > uint64(maxTemporarySurfacePixels) ||
		h != 0 && w > uint64(maxTemporarySurfacePixels)/h {
		return svgFilterRasterSpace{}, ErrTemporaryPixelLimit
	}
	filterToRaster := matrix{
		a: float64(width) / geometry.width,
		d: float64(height) / geometry.height,
		e: -geometry.x * float64(width) / geometry.width,
		f: -geometry.y * float64(height) / geometry.height,
	}
	if !filterToRaster.finite() {
		return svgFilterRasterSpace{}, fmt.Errorf("non-finite SVG filterRes transform")
	}
	rasterToFilter, ok := invertSVGFilterMatrix(filterToRaster)
	if !ok {
		return svgFilterRasterSpace{}, fmt.Errorf("singular SVG filterRes transform")
	}
	rasterToDevice, err := multiplyFiniteMatrices(geometry.filterToDevice, rasterToFilter)
	if err != nil {
		return svgFilterRasterSpace{}, fmt.Errorf("%w: %v", ErrUnsupportedTransform, err)
	}
	deviceToRaster, ok := invertSVGFilterMatrix(rasterToDevice)
	if !ok {
		return svgFilterRasterSpace{}, fmt.Errorf("singular SVG filterRes device transform")
	}
	return svgFilterRasterSpace{
		userBounds:   deviceBounds,
		rasterBounds: image.Rect(0, 0, width, height),
		userToRaster: deviceToRaster,
		rasterToUser: rasterToDevice,
	}, nil
}

func newSVGFilterRasterExecutionContextWithGeometry(deviceBounds, filterRegion image.Rectangle, filterResX, filterResY int, geometry svgFilterRasterGeometry) (svgFilterSurfaceContext, error) {
	if deviceBounds.Empty() || filterRegion.Empty() {
		return svgFilterSurfaceContext{}, fmt.Errorf("invalid SVG filter execution region")
	}
	filterRegion = filterRegion.Intersect(deviceBounds)
	if filterRegion.Empty() {
		return svgFilterSurfaceContext{}, fmt.Errorf("SVG filter region does not intersect the device surface")
	}
	space, err := newSVGFilterRasterSpaceWithGeometry(filterRegion, filterResX, filterResY, geometry)
	if err != nil {
		return svgFilterSurfaceContext{}, err
	}
	return newSVGFilterSurfaceContext(deviceBounds, space)
}

func parseSVGFilterRes(raw string) (int, int, bool, error) {
	i := skipSVGWhitespace(raw, 0)
	if i == len(raw) {
		return 0, 0, false, nil
	}
	parse := func(offset int) (int, int, error) {
		value, next, err := parseSVGNumberAt(raw, offset)
		if err != nil {
			return 0, offset, fmt.Errorf("invalid SVG filterRes %q", raw)
		}
		if value < 0 {
			return 0, offset, fmt.Errorf("negative SVG filterRes %q", raw)
		}
		truncated := math.Trunc(value)
		maxInt := float64(int(^uint(0) >> 1))
		if truncated >= maxInt {
			return 0, offset, fmt.Errorf("SVG filterRes %q exceeds integer range", raw)
		}
		return int(truncated), next, nil
	}
	x, next, err := parse(i)
	if err != nil {
		return 0, 0, false, err
	}
	i = next
	whitespaceStart := i
	i = skipSVGWhitespace(raw, i)
	hasWhitespace := i > whitespaceStart
	if i == len(raw) {
		return x, x, true, nil
	}
	if raw[i] == ',' {
		i++
		i = skipSVGWhitespace(raw, i)
	} else if !hasWhitespace {
		return 0, 0, false, fmt.Errorf("invalid SVG filterRes %q", raw)
	}
	y, next, err := parse(i)
	if err != nil {
		return 0, 0, false, err
	}
	i = skipSVGWhitespace(raw, next)
	if i != len(raw) {
		return 0, 0, false, fmt.Errorf("invalid SVG filterRes %q", raw)
	}
	return x, y, true, nil
}

func parseFilterEnumAttribute(node *svgNode, key, fallback string) (string, error) {
	raw, specified := node.attrs[key]
	if !specified {
		return fallback, nil
	}
	value := trimSVGWhitespace(raw)
	if value == "" {
		return "", fmt.Errorf("invalid empty SVG filter %s", key)
	}
	return value, nil
}

func parseFilterNumberAttribute(node *svgNode, key string, fallback float64) (float64, error) {
	raw, specified := node.attrs[key]
	if !specified {
		return fallback, nil
	}
	if trimSVGWhitespace(raw) == "" {
		return 0, fmt.Errorf("invalid empty SVG filter %s", key)
	}
	return parseFilterNumber(raw, fallback)
}

func parseFilterNumber(raw string, fallback float64) (float64, error) {
	raw = trimSVGWhitespace(raw)
	if raw == "" {
		return fallback, nil
	}
	v, end, err := parseSVGNumberAt(raw, 0)
	if err != nil || end != len(raw) || math.IsNaN(v) || math.IsInf(v, 0) {
		return 0, fmt.Errorf("invalid SVG filter number %q", raw)
	}
	return v, nil
}

// parseFilterAlphaValue accepts the number-or-percentage grammar used by
// flood-opacity. Percentages are converted to their unit interval equivalent;
// the computed value is clamped by the primitive renderer.
func parseFilterAlphaValue(raw string, fallback float64) (float64, error) {
	raw = trimSVGWhitespace(raw)
	if raw == "" {
		return fallback, nil
	}
	if strings.HasSuffix(raw, "%") {
		// CSS percentage tokens do not permit whitespace between the
		// numeric component and the percent sign. Outer SVG whitespace
		// has already been removed from raw above.
		payload := strings.TrimSuffix(raw, "%")
		value, end, err := parseSVGNumberAt(payload, 0)
		if err != nil || end != len(payload) || math.IsNaN(value) || math.IsInf(value, 0) {
			return 0, fmt.Errorf("invalid SVG filter alpha %q", raw)
		}
		return value / 100, nil
	}
	value, end, err := parseSVGNumberAt(raw, 0)
	if err != nil || end != len(raw) || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, fmt.Errorf("invalid SVG filter alpha %q", raw)
	}
	return value, nil
}
func isSVGWhitespaceByte(b byte) bool {
	return b == ' ' || b == '\t' || b == '\n' || b == '\r'
}

func skipSVGWhitespace(raw string, offset int) int {
	for offset < len(raw) && isSVGWhitespaceByte(raw[offset]) {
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
	literal := raw[start:offset]
	value, err := strconv.ParseFloat(literal, 64)
	if err != nil || math.IsNaN(value) || math.IsInf(value, 0) {
		return 0, start, fmt.Errorf("invalid SVG filter deviation")
	}
	// ParseFloat rounds values below the smallest representable magnitude to
	// zero without reporting an error. Preserve the distinction between an
	// explicit zero and a non-zero SVG number that underflowed in float64.
	if value == 0 {
		mantissaEnd := len(literal)
		for i := 0; i < len(literal); i++ {
			if literal[i] == 'e' || literal[i] == 'E' {
				mantissaEnd = i
				break
			}
		}
		for i := 0; i < mantissaEnd; i++ {
			if literal[i] >= '1' && literal[i] <= '9' {
				return 0, start, fmt.Errorf("SVG filter number underflows float64")
			}
		}
	}
	return value, offset, nil
}

func parseFilterDeviationAttribute(node *svgNode, key string) (float64, float64, error) {
	if node == nil {
		return 0, 0, fmt.Errorf("missing SVG filter node for %s", key)
	}
	raw, specified := node.attrs[key]
	if !specified {
		return 0, 0, nil
	}
	if trimSVGWhitespace(raw) == "" {
		return 0, 0, fmt.Errorf("invalid empty SVG filter %s", key)
	}
	return parseFilterDeviation(raw)
}

func parseFilterDeviationAttributeDefault(node *svgNode, key string, defaultValue float64) (float64, float64, error) {
	if node == nil {
		return 0, 0, fmt.Errorf("missing SVG filter node for %s", key)
	}
	if _, specified := node.attrs[key]; !specified {
		return defaultValue, defaultValue, nil
	}
	return parseFilterDeviationAttribute(node, key)
}

func parseFilterDeviation(raw string) (float64, float64, error) {
	return parseFilterDeviationWithNegative(raw, false)
}

// parseFilterDeviationWithNegative preserves the number-optional-number
// grammar while allowing feMorphology to apply edition-specific handling of
// negative radii (SVG 1.1 error; Filter Effects Level 1 disables the primitive).
func parseFilterDeviationWithNegative(raw string, allowNegative bool) (float64, float64, error) {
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
		if x < 0 && !allowNegative {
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
	if !allowNegative && (x < 0 || y < 0) {
		return 0, 0, fmt.Errorf("negative SVG filter deviation")
	}
	return x, y, nil
}

func parseFilterMorphologyRadiusAttribute(node *svgNode, svgVersion SVGVersion) (float64, float64, error) {
	if node == nil {
		return 0, 0, fmt.Errorf("missing SVG feMorphology node")
	}
	raw, specified := node.attrs["radius"]
	if !specified {
		return 0, 0, nil
	}
	if trimSVGWhitespace(raw) == "" {
		return 0, 0, fmt.Errorf("invalid empty SVG feMorphology radius")
	}
	rx, ry, err := parseFilterDeviationWithNegative(raw, true)
	if err != nil {
		return 0, 0, err
	}
	if svgVersion == SVGVersion11 && (rx < 0 || ry < 0) {
		return 0, 0, fmt.Errorf("negative SVG 1.1 feMorphology radius")
	}
	return rx, ry, nil
}
func gaussianKernel(sigma float64) []float64 {
	if sigma <= 0 {
		return []float64{1}
	}
	r := int(math.Ceil(3 * sigma))
	k := make([]float64, 2*r+1)
	sum := 0.0
	for i := -r; i <= r; i++ {
		v := math.Exp(-float64(i*i) / (2 * sigma * sigma))
		k[i+r] = v
		sum += v
	}
	for i := range k {
		k[i] /= sum
	}
	return k
}
func copyFilterSurface(dst, src *image.RGBA) {
	bounds := dst.Bounds().Intersect(src.Bounds())
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		di, si := dst.PixOffset(bounds.Min.X, y), src.PixOffset(bounds.Min.X, y)
		copy(dst.Pix[di:di+bounds.Dx()*4], src.Pix[si:si+bounds.Dx()*4])
	}
}

func writeBlurPixel(pix []uint8, pixel int, sums [4]float64) {
	// Filter primitives operate on each premultiplied RGBA component. In
	// particular, feComposite arithmetic can intentionally produce RGB
	// components greater than alpha (including non-zero RGB at alpha zero).
	// Clamping RGB to alpha here would destroy those intermediate values
	// before a later primitive has a chance to consume them.
	for channel := 0; channel < 4; channel++ {
		pix[pixel+channel] = filterByte(sums[channel])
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
		if (dy > 0 && y < minInt+dy) || (dy < 0 && y > maxInt+dy) {
			continue
		}
		sy := y - dy
		if sy < srcBounds.Min.Y || sy >= srcBounds.Max.Y {
			continue
		}
		for x := dstBounds.Min.X; x < dstBounds.Max.X; x++ {
			if (dx > 0 && x < minInt+dx) || (dx < 0 && x > maxInt+dx) {
				continue
			}
			sx := x - dx
			if sx < srcBounds.Min.X || sx >= srcBounds.Max.X {
				continue
			}
			si, di := src.PixOffset(sx, sy), dst.PixOffset(x, y)
			copy(dst.Pix[di:di+4], src.Pix[si:si+4])
		}
	}
}

// offsetRGBAFloat translates a filter surface by a subpixel offset. Samples
// outside the source bounds are transparent. Interpolation is performed
// on all four filter components independently so arithmetic intermediates survive.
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
				sy < float64(minInt)+2048 || sy > float64(maxInt)-2048 {
				di := dst.PixOffset(x, y)
				clear(dst.Pix[di : di+4])
				continue
			}
			x0, y0 := int(math.Floor(sx)), int(math.Floor(sy))
			fx, fy := sx-float64(x0), sy-float64(y0)
			var sums [4]float64
			for oy := 0; oy <= 1; oy++ {
				for ox := 0; ox <= 1; ox++ {
					px, py := x0+ox, y0+oy
					if !image.Pt(px, py).In(sourceBounds) {
						continue
					}
					weight := (1 - fx) * (1 - fy)
					if ox == 1 {
						weight = fx * (1 - fy)
					}
					if oy == 1 {
						if ox == 0 {
							weight = (1 - fx) * fy
						} else {
							weight = fx * fy
						}
					}
					si := src.PixOffset(px, py)
					for ch := 0; ch < 4; ch++ {
						sums[ch] += float64(src.Pix[si+ch]) * weight
					}
				}
			}
			di := dst.PixOffset(x, y)
			for ch := 0; ch < 4; ch++ {
				dst.Pix[di+ch] = filterByte(sums[ch])
			}
			// Interpolate all four filter components independently. Arithmetic
			// composite intermediates may have RGB greater than alpha; do not
			// force them back into the ordinary premultiplied pixel invariant.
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
		if backdrop == 0 {
			result = 0
		} else if source == 1 {
			result = 1
		} else {
			result = math.Min(1, backdrop/(1-source))
		}
	case "color-burn":
		if backdrop == 1 {
			result = 1
		} else if source == 0 {
			result = 0
		} else {
			result = 1 - math.Min(1, (1-backdrop)/source)
		}
	case "hard-light":
		if source <= 0.5 {
			result = 2 * backdrop * source
		} else {
			result = 1 - (1-backdrop)*(1-(2*source-1))
		}
	case "overlay":
		if backdrop <= 0.5 {
			result = 2 * backdrop * source
		} else {
			result = 1 - (1-source)*(1-(2*backdrop-1))
		}
	case "soft-light":
		if source <= 0.5 {
			result = backdrop - (1-2*source)*backdrop*(1-backdrop)
		} else {
			d := math.Sqrt(backdrop)
			if backdrop <= 0.25 {
				d = ((16*backdrop-12)*backdrop + 4) * backdrop
			}
			result = backdrop + (2*source-1)*(d-backdrop)
		}
	case "difference":
		result = math.Abs(backdrop - source)
	case "exclusion":
		result = backdrop + source - 2*backdrop*source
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
	// Preserve neutral colors exactly. The nominal luminosity weights add
	// to one mathematically, but their binary floating-point sum can be
	// slightly below one (for example, gray 0.4 becomes 0.39999999999999997).
	if c[0] == c[1] && c[1] == c[2] {
		return c[0]
	}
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
		result[middle] = (c[middle] - c[minimum]) * saturation / (c[maximum] - c[minimum])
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
			for ch := 0; ch < 3; ch++ {
				as, bd := float64(ap[ch])/255, float64(bp[ch])/255
				var mixed float64
				switch mode {
				case "multiply":
					mixed = as*bd + as*(1-ba) + bd*(1-aa)
				case "screen":
					mixed = as*ba + bd*aa - as*bd + as*(1-ba) + bd*(1-aa)
				case "darken":
					mixed = math.Min(as*ba, bd*aa) + as*(1-ba) + bd*(1-aa)
				case "lighten":
					mixed = math.Max(as*ba, bd*aa) + as*(1-ba) + bd*(1-aa)
				case "color-dodge", "color-burn", "hard-light", "soft-light", "difference", "exclusion", "overlay":
					cs, cb := 0.0, 0.0
					if aa > 0 {
						cs = as / aa
					}
					if ba > 0 {
						cb = bd / ba
					}
					mixed = as*(1-ba) + bd*(1-aa) + aa*ba*blendSeparableChannel(cb, cs, mode)
				case "hue", "saturation", "color", "luminosity":
					var sourceColor, backdropColor [3]float64
					for i := 0; i < 3; i++ {
						if aa > 0 {
							sourceColor[i] = float64(ap[i]) / 255 / aa
						}
						if ba > 0 {
							backdropColor[i] = float64(bp[i]) / 255 / ba
						}
					}
					mixedColor := blendNonSeparableColor(backdropColor, sourceColor, mode)
					mixed = as*(1-ba) + bd*(1-aa) + aa*ba*mixedColor[ch]
				default:
					mixed = as + bd*(1-aa)
				}
				dst.Pix[di+ch] = filterByte(mixed * 255)
			}
			dst.Pix[di+3] = filterByte((aa + ba - aa*ba) * 255)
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
			// no-composite keeps the source alpha but still evaluates the
			// blend function for separable modes. In particular, difference
			// and exclusion can expose backdrop color into a zero-alpha
			// source's hidden RGB intermediate for a later filter primitive.
			// Non-separable modes have no defined source hue/saturation at
			// zero alpha and preserve the stored source channels in their
			// dedicated branch below.
			for ch := 0; ch < 3; ch++ {
				cs := float64(ap[ch]) / 255
				if aa > 0 {
					cs /= aa
				}
				cb := float64(bp[ch]) / 255
				if ba > 0 {
					cb /= ba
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
						// A zero-alpha source has no defined straight color for
						// non-separable blending. Preserve its stored unassociated
						// channel instead of borrowing visible backdrop components;
						// this also keeps transparent-black inputs transparent black.
						if aa == 0 {
							blended = cs
							break
						}
						var sourceColor, backdropColor [3]float64
						for i := 0; i < 3; i++ {
							sourceColor[i] = float64(ap[i]) / 255 / aa
							backdropColor[i] = float64(bp[i]) / 255
							if ba > 0 {
								backdropColor[i] /= ba
							}
						}
						blended = blendNonSeparableColor(backdropColor, sourceColor, mode)[ch]
					default:
						blended = cs
					}
					mixed = (1-ba)*cs + ba*blended
				}
				// With non-zero alpha, image.RGBA stores premultiplied
				// channels. Zero-alpha arithmetic intermediates can retain
				// unassociated RGB for a later primitive to reveal.
				if aa > 0 {
					mixed *= aa
				}
				dst.Pix[di+ch] = filterByte(mixed * 255)
			}
		}
	}
}

// compositeFilterSurfacesLinearRGB applies feComposite in linearRGB without
// allocating two full-size conversion surfaces. The byte quantization at each
// conversion boundary intentionally matches convertFilterSurfaceColorSpace,
// preserving the renderer's established raster results while reducing the
// peak temporary-surface budget.
func compositeFilterSurfacesLinearRGB(dst, a, b *image.RGBA, op string, k [4]float64) {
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

			// Match the renderer's explicit color-space boundary semantics:
			// conversion to linearRGB is stored in the 8-bit filter surface,
			// the primitive composites those quantized premultiplied samples,
			// and conversion back to sRGB quantizes once more. Keeping an
			// unbounded float pipeline here changes low-valued channels and
			// hidden RGB at alpha zero, so it does not match the equivalent
			// explicit conversion sequence.
			toLinear := func(pixel [4]uint8) [4]uint8 {
				var converted [4]uint8
				alpha := float64(pixel[3]) / 255
				for channel := 0; channel < 3; channel++ {
					straight := float64(pixel[channel]) / 255
					if alpha > 0 {
						straight /= alpha
					}
					linear := srgbToLinear(straight)
					if alpha > 0 {
						linear *= alpha
					}
					converted[channel] = filterByte(linear * 255)
				}
				converted[3] = pixel[3]
				return converted
			}
			al, bl := toLinear(ap), toLinear(bp)
			sa, da := float64(al[3])/255, float64(bl[3])/255
			fa, fb := 1.0, 1.0-sa
			switch op {
			case "in":
				fa, fb = da, 0
			case "out":
				fa, fb = 1-da, 0
			case "atop":
				fa, fb = da, 1-sa
			case "xor":
				fa, fb = 1-da, 1-sa
			case "lighter":
				fa, fb = 1, 1
			}

			var linear [4]uint8
			for channel := 0; channel < 4; channel++ {
				s, d := float64(al[channel])/255, float64(bl[channel])/255
				var value float64
				if op == "arithmetic" {
					value = compositeArithmeticChannel(s, d, k)
				} else if op == "xor" && channel == 3 {
					// Match compositeFilterSurfaces: XOR alpha quantizes the
					// two surviving contributions independently before adding,
					// so symmetric half-unit cases preserve 128 instead of 127.
					sourceAlpha := filterByte(fa * float64(al[3]))
					backdropAlpha := filterByte(fb * float64(bl[3]))
					linear[channel] = filterByte(float64(sourceAlpha) + float64(backdropAlpha))
					continue
				} else {
					value = fa*s + fb*d
				}
				linear[channel] = filterByte(value * 255)
			}
			if op != "arithmetic" {
				alpha := linear[3]
				for channel := 0; channel < 3; channel++ {
					if linear[channel] > alpha {
						linear[channel] = alpha
					}
				}
			}

			var encoded [4]uint8
			alpha := float64(linear[3]) / 255
			for channel := 0; channel < 3; channel++ {
				straight := float64(linear[channel]) / 255
				if alpha > 0 {
					straight /= alpha
				}
				value := linearToSRGB(straight)
				if alpha > 0 {
					value *= alpha
				}
				encoded[channel] = filterByte(value * 255)
			}
			encoded[3] = linear[3]
			di := dst.PixOffset(x, y)
			copy(dst.Pix[di:di+4], encoded[:])
		}
	}
}

// compositeArithmeticChannel evaluates k1*s*d + k2*s + k3*d + k4
// without allowing large finite coefficients to overflow intermediate sums.
// Since the SVG result is clamped to [0,1], the scaled sum can be compared
// against the clamp thresholds before rescaling.
func compositeArithmeticChannel(s, d float64, k [4]float64) float64 {
	const largeCoefficientThreshold = 1e150
	scale := 0.0
	for _, coefficient := range k {
		if magnitude := math.Abs(coefficient); magnitude > scale {
			scale = magnitude
		}
	}
	if scale <= largeCoefficientThreshold || math.IsInf(scale, 0) || math.IsNaN(scale) {
		return k[0]*s*d + k[1]*s + k[2]*d + k[3]
	}

	terms := [4]float64{(k[0] / scale) * s * d, (k[1] / scale) * s, (k[2] / scale) * d, k[3] / scale}
	var sum, compensation float64
	for _, term := range terms {
		next := sum + term
		if math.Abs(sum) >= math.Abs(term) {
			compensation += (sum - next) + term
		} else {
			compensation += (term - next) + sum
		}
		sum = next
	}
	normalized := sum + compensation
	threshold := 1 / scale
	if normalized >= threshold {
		return 1
	}
	if normalized <= 0 {
		return 0
	}
	return normalized * scale
}

func compositeFilterSurfaces(dst, a, b *image.RGBA, op string, k [4]float64) {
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
			sa, da := float64(ap[3])/255, float64(bp[3])/255
			fa, fb := 1.0, 1.0-sa
			switch op {
			case "in":
				fa, fb = da, 0
			case "out":
				fa, fb = 1-da, 0
			case "atop":
				fa, fb = da, 1-sa
			case "xor":
				fa, fb = 1-da, 1-sa
			case "lighter":
				fa, fb = 1, 1
			}
			for ch := 0; ch < 4; ch++ {
				s, d := float64(ap[ch])/255, float64(bp[ch])/255
				var value float64
				if op == "arithmetic" {
					value = compositeArithmeticChannel(s, d, k)
				} else if op == "xor" && ch == 3 {
					// XOR alpha is the sum of two independent surviving
					// contributions. Quantize each contribution at the
					// 8-bit surface boundary before adding them; rounding
					// only after the sum loses the half-unit in symmetric
					// cases such as 128/255 over 128/255 (127 instead of 128).
					sourceAlpha := filterByte(fa * float64(ap[3]))
					backdropAlpha := filterByte(fb * float64(bp[3]))
					dst.Pix[di+ch] = filterByte(float64(sourceAlpha) + float64(backdropAlpha))
					continue
				} else {
					value = fa*s + fb*d
				}
				dst.Pix[di+ch] = filterByte(value * 255)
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
			sa := float64(src.Pix[si+3]) / 255
			inv := 1 - sa
			for ch := 0; ch < 3; ch++ {
				dst.Pix[di+ch] = filterByte(float64(src.Pix[si+ch]) + float64(dst.Pix[di+ch])*inv)
			}
			dst.Pix[di+3] = filterByte(float64(src.Pix[si+3]) + float64(dst.Pix[di+3])*inv)
		}
	}
}

// filterColorInterpolation resolves the inherited color-interpolation-filters
// setting. Use computed styles rather than nodeProperty: the latter collapses
// cascade metadata before var() substitution and cannot honor revert-layer.
func computedSVGFilterPrimitiveOpacity(primitive, filter *svgNode) float64 {
	parentStyle := svgStyle{fontSize: 16, opacity: 1}
	if filter != nil && filter.parent != nil {
		parentStyle = inheritedSVGStyleForNode(filter.parent)
	}
	filterStyle := parentStyle
	if filter != nil {
		filterStyle = styleFor(filter, parentStyle)
	}
	if primitive == nil {
		return 1
	}
	return styleFor(primitive, filterStyle).opacity
}

func filterColorInterpolation(primitive, filter *svgNode, inherited ...string) (string, error) {
	parentStyle := svgStyle{}
	if filter != nil && filter.parent != nil {
		parentStyle = inheritedSVGStyleForNode(filter.parent)
	}
	if len(inherited) > 0 && strings.TrimSpace(inherited[0]) != "" {
		parentStyle.colorInterpolationFilters = inherited[0]
	}
	filterStyle := parentStyle
	if filter != nil {
		filterStyle = styleFor(filter, parentStyle)
	}
	computed := filterStyle
	if primitive != nil {
		computed = styleFor(primitive, filterStyle)
	}
	value := strings.ToLower(strings.TrimSpace(computed.colorInterpolationFilters))
	switch value {
	case "", "initial", "linearrgb", "auto":
		// "auto" permits either supported interpolation space. Choose linearRGB
		// for deterministic output, matching the SVG initial value.
		return "linearRGB", nil
	case "srgb":
		return "sRGB", nil
	default:
		return "", fmt.Errorf("unsupported SVG color-interpolation-filters value %q", computed.colorInterpolationFilters)
	}
}

func srgbToLinear(value float64) float64 {
	if value <= 0.04045 {
		return value / 12.92
	}
	return math.Pow((value+0.055)/1.055, 2.4)
}

func linearToSRGB(value float64) float64 {
	if value <= 0.0031308 {
		return value * 12.92
	}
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
			// Arithmetic feComposite permits hidden RGB to survive at zero
			// alpha. Convert it as an unassociated component rather than
			// skipping the color-space boundary when opacity happens to be zero.
			for channel := 0; channel < 3; channel++ {
				straight := float64(src.Pix[si+channel]) / 255
				if alpha > 0 {
					straight /= alpha
				}
				var converted float64
				if toLinear {
					converted = srgbToLinear(straight)
				} else {
					converted = linearToSRGB(straight)
				}
				if alpha > 0 {
					converted *= alpha
				}
				dst.Pix[di+channel] = filterByte(converted * 255)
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
	expand := func(x, y float64) (image.Rectangle, bool, error) {
		if !finiteMatrixValue(x) || !finiteMatrixValue(y) || x < 0 || y < 0 {
			return image.Rectangle{}, false, nil
		}
		minX, minY := math.Floor(float64(output.Min.X)-x), math.Floor(float64(output.Min.Y)-y)
		maxX, maxY := math.Ceil(float64(output.Max.X)+x), math.Ceil(float64(output.Max.Y)+y)
		if !finiteMatrixValue(minX) || !finiteMatrixValue(minY) || !finiteMatrixValue(maxX) || !finiteMatrixValue(maxY) ||
			minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false, nil
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true, nil
	}
	switch primitive.name {
	case "feOffset":
		dx, err := parseFilterNumberAttribute(primitive, "dx", 0)
		if err != nil {
			return image.Rectangle{}, false, err
		}
		dy, err := parseFilterNumberAttribute(primitive, "dy", 0)
		if err != nil {
			return image.Rectangle{}, false, err
		}
		if math.Abs(dx) > 1e9 || math.Abs(dy) > 1e9 {
			return image.Rectangle{}, false, fmt.Errorf("SVG filter offset exceeds analysis limit")
		}
		deviceX, deviceY := transform.a*dx+transform.c*dy, transform.b*dx+transform.d*dy
		if !finiteMatrixValue(deviceX) || !finiteMatrixValue(deviceY) {
			return image.Rectangle{}, false, fmt.Errorf("non-finite SVG filter offset")
		}
		minX, minY := math.Floor(float64(output.Min.X)-deviceX), math.Floor(float64(output.Min.Y)-deviceY)
		maxX, maxY := math.Ceil(float64(output.Max.X)-deviceX), math.Ceil(float64(output.Max.Y)-deviceY)
		if minX < float64(-int(^uint(0)>>1)) || minY < float64(-int(^uint(0)>>1)) ||
			maxX > float64(int(^uint(0)>>1)) || maxY > float64(int(^uint(0)>>1)) {
			return image.Rectangle{}, false, nil
		}
		return image.Rect(int(minX), int(minY), int(maxX), int(maxY)), true, nil
	case "feGaussianBlur":
		sx, sy, err := parseFilterDeviationAttribute(primitive, "stdDeviation")
		if err != nil {
			return image.Rectangle{}, false, err
		}
		if sx > 64 || sy > 64 {
			return image.Rectangle{}, false, fmt.Errorf("SVG filter blur deviation exceeds limit")
		}
		edgeMode, enumErr := parseFilterEnumAttribute(primitive, "edgeMode", "none")
		if enumErr != nil {
			return image.Rectangle{}, false, enumErr
		}
		if edgeMode != "none" && edgeMode != "duplicate" && edgeMode != "wrap" && edgeMode != "mirror" {
			return image.Rectangle{}, false, fmt.Errorf("unsupported SVG feGaussianBlur edgeMode %q", edgeMode)
		}
		if edgeMode == "wrap" {
			// Wrapping can read from the opposite edge of the complete input.
			return image.Rectangle{}, false, nil
		}
		// none, duplicate, and mirror stay within the kernel's local support:
		// transparent extension drops samples, duplicate clamps to the nearest
		// edge, and mirror reflects samples back into the source extent.
		// gaussianKernel uses ceil(3*sigma) taps on each side.
		rx, ry := math.Ceil(3*sx), math.Ceil(3*sy)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feMorphology":
		rx, ry, err := parseFilterMorphologyRadiusAttribute(primitive, SVGVersion2)
		if err != nil {
			return image.Rectangle{}, false, err
		}
		if rx <= 0 || ry <= 0 {
			// Disabled morphology either passes input through (SVG 2) or
			// produces transparent black (SVG 1.1); output bounds are sufficient.
			return output, true, nil
		}
		// This is a device-space dependency calculation, not the raster
		// kernel-work check. Do not compare primitive-space radii directly
		// with the raster safety limit: the active transform (and filterRes
		// during execution) determines the actual raster-space footprint.
		// Execution enforces its 32-pixel limit after composing that mapping.
		// Dependency bounds use ceil independently as a conservative footprint.
		rx, ry = math.Ceil(rx), math.Ceil(ry)
		return expand(math.Abs(transform.a)*rx+math.Abs(transform.c)*ry,
			math.Abs(transform.b)*rx+math.Abs(transform.d)*ry)
	case "feConvolveMatrix":
		_, columns, rows, _, _, targetX, targetY, edgeMode, _, err := parseConvolveMatrix(primitive)
		if err != nil {
			return image.Rectangle{}, false, err
		}
		if columns == 0 {
			return output, true, nil
		}
		if edgeMode == "wrap" {
			// Wrapping can read from the opposite edge of the complete input.
			return image.Rectangle{}, false, nil
		}
		// none, duplicate, and mirror remain within the transformed kernel's
		// local support. Duplicate clamps at the edge; mirror reflects samples
		// into the source extent, so the kernel's maximum displacement is safe.
		unitX, unitY, _, err := parseConvolveKernelUnitLength(primitive)
		if err != nil {
			return image.Rectangle{}, false, err
		}
		stepXX, stepXY := transform.a*unitX, transform.b*unitX
		stepYX, stepYY := transform.c*unitY, transform.d*unitY
		minX, maxX, minY, maxY := 0.0, 0.0, 0.0, 0.0
		for _, kx := range []int{0, columns - 1} {
			for _, ky := range []int{0, rows - 1} {
				dx := float64(kx-targetX)*stepXX + float64(ky-targetY)*stepYX
				dy := float64(kx-targetX)*stepXY + float64(ky-targetY)*stepYY
				if !finiteMatrixValue(dx) || !finiteMatrixValue(dy) {
					return image.Rectangle{}, false, nil
				}
				minX, maxX = math.Min(minX, dx), math.Max(maxX, dx)
				minY, maxY = math.Min(minY, dy), math.Max(maxY, dy)
			}
		}
		// Kernel samples use bilinear interpolation when kernelUnitLength
		// produces fractional positions. One extra source pixel on each
		// side safely covers that interpolation footprint.
		return expand(math.Max(math.Abs(minX), math.Abs(maxX))+1,
			math.Max(math.Abs(minY), math.Abs(maxY))+1)
	case "feDiffuseLighting", "feSpecularLighting":
		parameters, err := parseSVGFilterLighting(primitive)
		if err != nil {
			return image.Rectangle{}, false, err
		}
		// Sobel normal estimation samples one kernel unit in either direction
		// along each transformed axis. Include the bilinear interpolation
		// footprint at the outermost sample locations.
		return expand(
			math.Abs(transform.a)*parameters.kernelUnitX+math.Abs(transform.c)*parameters.kernelUnitY+1,
			math.Abs(transform.b)*parameters.kernelUnitX+math.Abs(transform.d)*parameters.kernelUnitY+1,
		)
	case "feDisplacementMap":
		// Geometry depends on scale only. Channel selectors are validated by
		// filter execution; parseDisplacementMap's viewport-relative safety
		// limit must not be evaluated against this possibly tiny output rect.
		scale, err := parseFilterNumberAttribute(primitive, "scale", 0)
		if err != nil {
			return image.Rectangle{}, false, err
		}
		// Channel values are in [0,255], so displacement is bounded by
		// +/- scale/2 in primitive user space. Project that square support
		// through the complete affine linear transform before adding the
		// one-device-pixel bilinear sampling fringe.
		radius := math.Abs(scale) / 2
		return expand(
			math.Abs(transform.a)*radius+math.Abs(transform.c)*radius+1,
			math.Abs(transform.b)*radius+math.Abs(transform.d)*radius+1,
		)
	case "feDropShadow":
		dx, err := parseFilterNumberAttribute(primitive, "dx", 2)
		if err != nil {
			return image.Rectangle{}, false, err
		}
		dy, err := parseFilterNumberAttribute(primitive, "dy", 2)
		if err != nil {
			return image.Rectangle{}, false, err
		}
		sx, sy, err := parseFilterDeviationAttributeDefault(primitive, "stdDeviation", 2)
		if err != nil {
			return image.Rectangle{}, false, err
		}
		if sx > 64 || sy > 64 {
			return image.Rectangle{}, false, fmt.Errorf("SVG drop shadow blur deviation exceeds limit")
		}
		if math.Abs(dx) > 1e9 || math.Abs(dy) > 1e9 {
			return image.Rectangle{}, false, fmt.Errorf("SVG drop shadow offset exceeds analysis limit")
		}
		deviceX, deviceY := transform.a*dx+transform.c*dy, transform.b*dx+transform.d*dy
		if !finiteMatrixValue(deviceX) || !finiteMatrixValue(deviceY) {
			return image.Rectangle{}, false, nil
		}
		rx, ry := math.Ceil(3*sx), math.Ceil(3*sy)
		blurX := math.Abs(transform.a)*rx + math.Abs(transform.c)*ry
		blurY := math.Abs(transform.b)*rx + math.Abs(transform.d)*ry
		minX := math.Floor(float64(output.Min.X) - deviceX - blurX)
		minY := math.Floor(float64(output.Min.Y) - deviceY - blurY)
		maxX := math.Ceil(float64(output.Max.X) - deviceX + blurX)
		maxY := math.Ceil(float64(output.Max.Y) - deviceY + blurY)
		limit := float64(int(^uint(0) >> 1))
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
// blurEdgeIndex maps an out-of-range Gaussian tap to the source image according
// to the feGaussianBlur edgeMode. The mirror mapping is edge-inclusive.
func blurEdgeIndex(value, minValue, maxValue int, mode string) (int, bool) {
	if value >= minValue && value < maxValue {
		return value, true
	}
	extent := maxValue - minValue
	if extent <= 0 {
		return 0, false
	}
	switch mode {
	case "duplicate":
		return max(minValue, min(maxValue-1, value)), true
	case "wrap":
		offset := (value - minValue) % extent
		if offset < 0 {
			offset += extent
		}
		return minValue + offset, true
	case "mirror":
		return mirrorConvolveIndex(value, minValue, maxValue), true
	default: // none: transparent black
		return 0, false
	}
}

// gaussianBlurRGBAWithEdgeMode performs the separable Gaussian passes using
// the same boundary extension on each axis. A nil temporary surface is valid
// for one-axis blur; the existing allocation/budget policy is unchanged.
func gaussianBlurRGBAWithEdgeMode(dst, tmp, src *image.RGBA, sx, sy float64, edgeMode string) {
	if edgeMode == "" {
		edgeMode = "none"
	}
	if edgeMode != "duplicate" && edgeMode != "wrap" && edgeMode != "mirror" && edgeMode != "none" {
		return
	}
	// Preserve the established optimized transparent-zero path exactly.
	if edgeMode == "none" {
		if sx == 0 || sy == 0 {
			gaussianBlurRGBAOneAxis(dst, src, sx, sy)
		} else {
			gaussianBlurRGBA(dst, tmp, src, sx, sy)
		}
		return
	}
	bounds := src.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	if width == 0 || height == 0 {
		return
	}
	horizontal := gaussianKernel(sx)
	vertical := gaussianKernel(sy)
	if sx > 0 && sy > 0 && tmp == nil {
		return
	}
	firstPass, secondPass := dst, dst
	if sx > 0 && sy > 0 {
		firstPass, secondPass = tmp, dst
	} else if sx > 0 {
		firstPass = dst
	}

	applyAxis := func(target, input *image.RGBA, kernel []float64, horizontalAxis bool) {
		radius := len(kernel) / 2
		for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
			for x := bounds.Min.X; x < bounds.Max.X; x++ {
				var sums [4]float64
				for k, weight := range kernel {
					sx, sy := x, y
					if horizontalAxis {
						sx += k - radius
					} else {
						sy += k - radius
					}
					var ok bool
					if horizontalAxis {
						sx, ok = blurEdgeIndex(sx, bounds.Min.X, bounds.Max.X, edgeMode)
					} else {
						sy, ok = blurEdgeIndex(sy, bounds.Min.Y, bounds.Max.Y, edgeMode)
					}
					if !ok {
						continue
					}
					si := input.PixOffset(sx, sy)
					for ch := 0; ch < 4; ch++ {
						sums[ch] += float64(input.Pix[si+ch]) * weight
					}
				}
				writeBlurPixel(target.Pix, target.PixOffset(x, y), sums)
			}
		}
	}
	if sx > 0 {
		applyAxis(firstPass, src, horizontal, true)
	}
	if sy > 0 {
		input := src
		if sx > 0 {
			input = firstPass
		}
		applyAxis(secondPass, input, vertical, false)
	}
}

// svgFilterSurfaceContext is the per-invocation bridge between the renderer's
// device-space destination and an SVG 1.1 filterRes intermediate raster.
// The context deliberately centralizes rectangle conversion: callers must
// not allocate a device-sized surface and then reinterpret its coordinates
// as filter-raster coordinates.
type svgFilterSurfaceContext struct {
	deviceBounds image.Rectangle
	rasterSpace  svgFilterRasterSpace
}

// newSVGFilterRasterExecutionContext binds the device output bounds to the
// filter region and explicit intermediate dimensions. The filter region is
// expressed in the same device-coordinate plane used by the current renderer;
// the returned raster space is origin-zero and owns the requested filterRes
// dimensions. Keeping this construction in one place prevents callers from
// accidentally using dst.Bounds() as the raster extent.
func newSVGFilterRasterExecutionContext(deviceBounds, filterRegion image.Rectangle, filterResX, filterResY int) (svgFilterSurfaceContext, error) {
	if deviceBounds.Empty() || filterRegion.Empty() {
		return svgFilterSurfaceContext{}, fmt.Errorf("invalid SVG filter execution region")
	}
	filterRegion = filterRegion.Intersect(deviceBounds)
	if filterRegion.Empty() {
		return svgFilterSurfaceContext{}, fmt.Errorf("SVG filter region does not intersect the device surface")
	}
	space, err := newSVGFilterRasterSpace(filterRegion, filterResX, filterResY)
	if err != nil {
		return svgFilterSurfaceContext{}, err
	}
	return newSVGFilterSurfaceContext(deviceBounds, space)
}

func newSVGFilterSurfaceContext(deviceBounds image.Rectangle, rasterSpace svgFilterRasterSpace) (svgFilterSurfaceContext, error) {
	if deviceBounds.Empty() || rasterSpace.userBounds.Empty() || rasterSpace.rasterBounds.Empty() {
		return svgFilterSurfaceContext{}, fmt.Errorf("invalid SVG filter surface bounds")
	}
	if rasterSpace.userBounds.Intersect(deviceBounds).Empty() {
		return svgFilterSurfaceContext{}, fmt.Errorf("SVG filter region does not intersect the device surface")
	}
	return svgFilterSurfaceContext{deviceBounds: deviceBounds, rasterSpace: rasterSpace}, nil
}

// deviceRectToRaster clips a device-space request before converting it into
// the origin-zero intermediate raster. Outward rounding remains owned by
// svgFilterRasterSpace.userRectToRaster so adjacent regions cannot lose edge
// pixels due to fractional scale factors.
func (context svgFilterSurfaceContext) deviceRectToRaster(bounds image.Rectangle) image.Rectangle {
	if context.deviceBounds.Empty() {
		return image.Rectangle{}
	}
	return context.rasterSpace.userRectToRaster(bounds.Intersect(context.deviceBounds))
}

func (context svgFilterSurfaceContext) rasterBounds() image.Rectangle {
	return context.rasterSpace.rasterBounds
}

// allocateSVGFilterRasterSurface creates the invocation-owned intermediate
// surface using the render-wide temporary-pixel budget. The returned release
// callback must be called on every exit path, including primitive failures.
func allocateSVGFilterRasterSurface(context svgFilterSurfaceContext, budget *temporarySurfaceBudget) (*image.RGBA, func(), error) {
	if budget == nil {
		return nil, nil, fmt.Errorf("nil temporary surface budget for SVG filter raster")
	}
	bounds := context.rasterBounds()
	if bounds.Empty() {
		return nil, nil, fmt.Errorf("empty SVG filter raster bounds")
	}
	surface, release, err := budget.allocate(bounds)
	if err != nil {
		return nil, nil, fmt.Errorf("allocate SVG filter intermediate raster: %w", err)
	}
	return surface, release, nil
}

// materializeSVGFilterRasterInput allocates and resamples one device-space
// filter input into the invocation's explicit filterRes raster. On failure it
// releases the reservation before returning; on success ownership transfers
// to the caller, which must invoke release on every exit path.
func materializeSVGFilterRasterInput(context svgFilterSurfaceContext, source *image.RGBA, budget *temporarySurfaceBudget) (*image.RGBA, func(), error) {
	if source == nil {
		return nil, nil, fmt.Errorf("nil SVG filter source surface")
	}
	surface, release, err := allocateSVGFilterRasterSurface(context, budget)
	if err != nil {
		return nil, nil, err
	}
	if err := resampleFilterSurfaceToRaster(surface, source, context.rasterSpace); err != nil {
		release()
		return nil, nil, err
	}
	return surface, release, nil
}

// resampleBackgroundFilterSurfaceToRaster preserves the enable-background
// scope while sampling in the filter's affine raster space. The sample center
// must lie inside the scope; reconstruction taps outside the scope are
// excluded, then the remaining in-scope weights are normalized. This keeps
// the region boundary from introducing artificial transparency into a valid
// BackgroundImage/BackgroundAlpha sample.
func resampleBackgroundFilterSurfaceToRaster(dst, src *image.RGBA, space svgFilterRasterSpace, frame *backgroundContext) error {
	if dst == nil || src == nil || dst.Bounds() != space.rasterBounds || space.userBounds.Empty() {
		return fmt.Errorf("invalid SVG background filter raster input surface")
	}
	trace := os.Getenv("GO_SVG_PATTERN_TRACE_ID") != ""
	if trace {
		fmt.Fprintf(os.Stderr, "[pattern-trace] background-resample begin frame=%p generation=%d src=%v dst=%v userBounds=%v rasterToUser=%+v regionTransform=%+v region=%+v regionBounds=%v mapped=%t empty=%t\n",
			frame, func() uint64 {
				if frame != nil {
					return frame.generation
				}
				return 0
			}(),
			src.Bounds(), dst.Bounds(), space.userBounds, space.rasterToUser,
			func() matrix {
				if frame != nil {
					return frame.regionTransform
				}
				return matrix{}
			}(),
			func() enableBackgroundRegion {
				if frame != nil {
					return frame.region
				}
				return enableBackgroundRegion{}
			}(),
			func() image.Rectangle {
				if frame != nil {
					return frame.regionDeviceBounds
				}
				return image.Rectangle{}
			}(),
			frame != nil && frame.regionMapped, frame != nil && frame.regionEmpty)
	}
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			ux, uy := space.rasterToUser.point(float64(x)+0.5, float64(y)+0.5)
			if !finiteMatrixValue(ux) || !finiteMatrixValue(uy) {
				return fmt.Errorf("non-finite SVG background filter raster sample")
			}
			traceBackgroundSample := os.Getenv("GO_SVG_BACKGROUND_TRACE") != "" &&
				x >= 1 && x <= 2 && y >= 1 && y <= 2
			if traceBackgroundSample {
				fmt.Fprintf(os.Stderr, "[background-resample] mapping rasterToUser=%+v userToRaster=%+v rasterBounds=%v userBounds=%v\n", space.rasterToUser, space.userToRaster, space.rasterBounds, space.userBounds)
				localX, localY, localOK := frame.regionInverse.point(frame.regionTransform, ux, uy)
				fmt.Fprintf(os.Stderr, "[background-resample] raster=(%d,%d) device=(%.6f,%.6f) regionLocal=(%.6f,%.6f) localOK=%t sourceBounds=%v region=%+v regionBounds=%v\n",
					x, y, ux, uy, localX, localY, localOK, src.Bounds(),
					frame.region, frame.regionDeviceBounds)
			}
			// Do not let valid edge taps bleed the captured backdrop into
			// filterRes sample centers that are themselves outside the scope.
			centerInside := backgroundPointInRegion(frame, ux, uy)
			if !centerInside {
				if trace {
					fmt.Fprintf(os.Stderr, "[pattern-trace] background-resample pixel=(%d,%d) deviceCenter=(%.6f,%.6f) centerInside=false\n", x, y, ux, uy)
				}
				continue
			}
			sx := math.Max(float64(src.Bounds().Min.X), math.Min(float64(src.Bounds().Max.X-1), ux-0.5))
			sy := math.Max(float64(src.Bounds().Min.Y), math.Min(float64(src.Bounds().Max.Y-1), uy-0.5))
			x0, y0 := int(math.Floor(sx)), int(math.Floor(sy))
			fx, fy := sx-float64(x0), sy-float64(y0)
			var sums [4]float64
			weightSum := 0.0
			for oy := 0; oy <= 1; oy++ {
				for ox := 0; ox <= 1; ox++ {
					px, py := x0+ox, y0+oy
					weight := 1.0
					if ox == 0 {
						weight *= 1 - fx
					} else {
						weight *= fx
					}
					if oy == 0 {
						weight *= 1 - fy
					} else {
						weight *= fy
					}
					if weight == 0 {
						continue
					}
					inBounds := image.Pt(px, py).In(src.Bounds())
					inRegion := inBounds && backgroundPixelInRegion(frame, px, py)
					if traceBackgroundSample {
						localX, localY, localOK := frame.regionInverse.point(frame.regionTransform, float64(px)+0.5, float64(py)+0.5)
						fmt.Fprintf(os.Stderr, "[background-resample] tap=(%d,%d) weight=%.6f inBounds=%t inRegion=%t local=(%.6f,%.6f) localOK=%t rgba=%#v\n",
							px, py, weight, image.Pt(px, py).In(src.Bounds()),
							backgroundPixelInRegion(frame, px, py), localX, localY, localOK,
							func() color.RGBA {
								if image.Pt(px, py).In(src.Bounds()) {
									return src.RGBAAt(px, py)
								}
								return color.RGBA{}
							}())
					}
					if trace {
						var tap color.RGBA
						if inBounds {
							tap = src.RGBAAt(px, py)
						}
						fmt.Fprintf(os.Stderr, "[pattern-trace] background-resample pixel=(%d,%d) deviceCenter=(%.6f,%.6f) tap=(%d,%d) weight=%.6f inBounds=%t inRegion=%t value=%#v\n",
							x, y, ux, uy, px, py, weight, inBounds, inRegion, tap)
					}
					// The Background scope gates the filterRes sample center
					// above. Its captured backdrop contains only pixels whose
					// centers belong to the transformed region. Exclude taps outside
					// that region and renormalize the remaining interpolation
					// weights; otherwise transparent pixels beyond a sheared or
					// rotated boundary dilute valid BackgroundImage/Alpha samples.
					if !inRegion {
						continue
					}
					i := src.PixOffset(px, py)
					alpha := float64(src.Pix[i+3])
					for channel := 0; channel < 3; channel++ {
						component := float64(src.Pix[i+channel])
						if alpha == 0 {
							component = 0
						}
						sums[channel] += component * weight
					}
					sums[3] += alpha * weight
					weightSum += weight
				}
			}
			if weightSum == 0 {
				continue
			}
			di := dst.PixOffset(x, y)
			for channel := range sums {
				dst.Pix[di+channel] = filterByte(sums[channel] / weightSum)
			}
			if traceBackgroundSample {
				fmt.Fprintf(os.Stderr, "[background-resample] raster-result=(%d,%d) rgba=%v weightSum=%.6f sample=(%.6f,%.6f)\n",
					x, y, dst.Pix[di:di+4], weightSum, sx, sy)
			}
			if trace {
				fmt.Fprintf(os.Stderr, "[pattern-trace] background-resample pixel=(%d,%d) result=%v weightSum=%.6f\n", x, y, dst.Pix[di:di+4], weightSum)
			}
		}
	}
	return nil
}

// resampleFilterSurfaceToRaster converts a device/user-space input surface to
// the explicitly sized filterRes intermediate raster. Pixel centers are
// mapped through the shared raster transform; subtracting 0.5 converts SVG
// edge coordinates to the integer-centered image sampling convention used by
// sampleFilterBilinear.
func resampleFilterSurfaceToRaster(dst, src *image.RGBA, space svgFilterRasterSpace) error {
	if dst == nil || src == nil || dst.Bounds() != space.rasterBounds || space.userBounds.Empty() {
		return fmt.Errorf("invalid SVG filter raster input surface")
	}
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			ux, uy := space.rasterToUser.point(float64(x)+0.5, float64(y)+0.5)
			if !finiteMatrixValue(ux) || !finiteMatrixValue(uy) {
				return fmt.Errorf("non-finite SVG filter raster sample")
			}
			// Raster sample centers can fall within the half-pixel footprint
			// of the source surface's outer edge. Clamp to the nearest edge
			// sample rather than mixing the in-bounds edge with transparent
			// pixels beyond the allocated device surface.
			sampleX := math.Max(float64(src.Bounds().Min.X), math.Min(float64(src.Bounds().Max.X-1), ux-0.5))
			sampleY := math.Max(float64(src.Bounds().Min.Y), math.Min(float64(src.Bounds().Max.Y-1), uy-0.5))
			traceSourceGraphicSample := os.Getenv("GO_SVG_BACKGROUND_TRACE") != "" &&
				x >= 1 && x <= 2 && y >= 1 && y <= 2
			if traceSourceGraphicSample {
				fmt.Fprintf(os.Stderr, "[sourcegraphic-resample] raster=(%d,%d) device=(%.6f,%.6f) sourceBounds=%v sample=(%.6f,%.6f)\n",
					x, y, ux, uy, src.Bounds(), sampleX, sampleY)
				x0, y0 := int(math.Floor(sampleX)), int(math.Floor(sampleY))
				fx, fy := sampleX-float64(x0), sampleY-float64(y0)
				for oy := 0; oy <= 1; oy++ {
					for ox := 0; ox <= 1; ox++ {
						px, py := x0+ox, y0+oy
						weightX, weightY := fx, fy
						if ox == 0 {
							weightX = 1 - fx
						}
						if oy == 0 {
							weightY = 1 - fy
						}
						inBounds := image.Pt(px, py).In(src.Bounds())
						var rgba color.RGBA
						if inBounds {
							rgba = src.RGBAAt(px, py)
						}
						fmt.Fprintf(os.Stderr, "[sourcegraphic-resample] tap=(%d,%d) weight=%.6f inBounds=%t rgba=%#v\n",
							px, py, weightX*weightY, inBounds, rgba)
					}
				}
			}
			sampleFilterBilinear(dst, x, y, src, sampleX, sampleY)
		}
	}
	return nil
}

// resampleFilterSurfaceToDevice maps a completed filterRes surface back to
// the destination's device-space pixels. Pixels outside the filter region are
// left transparent; callers retain responsibility for the final SVG clip and
// opacity compositing.
func resampleFilterSurfaceToDevice(dst, src *image.RGBA, space svgFilterRasterSpace) error {
	if dst == nil || src == nil || src.Bounds() != space.rasterBounds || space.userBounds.Empty() {
		return fmt.Errorf("invalid SVG filter raster output surface")
	}
	clear(dst.Pix)
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			if !image.Pt(x, y).In(space.userBounds) {
				continue
			}
			rx, ry := space.userToRaster.point(float64(x)+0.5, float64(y)+0.5)
			if !finiteMatrixValue(rx) || !finiteMatrixValue(ry) {
				return fmt.Errorf("non-finite SVG filter device sample")
			}
			// userBounds is only the integer device-space allocation AABB.
			// Under rotation or shear it also contains pixels outside the actual
			// filter-region parallelogram. Do not extend the raster edge into
			// those pixels: that leaks the nearest edge color beyond the region.
			// The test uses raster edge coordinates; clamping below is reserved
			// for sample centers within the half-pixel footprint of a raster edge.
			if rx < float64(src.Bounds().Min.X) || ry < float64(src.Bounds().Min.Y) ||
				rx > float64(src.Bounds().Max.X) || ry > float64(src.Bounds().Max.Y) {
				continue
			}
			// Extend the edge sample within the raster half-pixel footprint
			// rather than blending it with transparent pixels beyond the raster.
			sampleX := math.Max(float64(src.Bounds().Min.X), math.Min(float64(src.Bounds().Max.X-1), rx-0.5))
			sampleY := math.Max(float64(src.Bounds().Min.Y), math.Min(float64(src.Bounds().Max.Y-1), ry-0.5))
			sampleFilterBilinear(dst, x, y, src, sampleX, sampleY)
		}
	}
	return nil
}

// resampleFilterSurfaceToDeviceWithinFloatRegion restores the final filterRes
// image without allowing bilinear interpolation to mix transparent samples
// from beyond the final primitive's hard subregion edge. The device sample
// itself must lie inside the exact primitive region; interpolation is then
// restricted to raster pixel centers that also lie inside that region.
func resampleFilterSurfaceToDeviceWithinFloatRegion(dst, src *image.RGBA, space svgFilterRasterSpace, primitiveRegion floatBounds, backgroundFrames ...*backgroundContext) error {
	if len(backgroundFrames) > 1 {
		return fmt.Errorf("SVG filter output accepts at most one Background scope")
	}
	// The optional Background scope is accepted for compatibility. It limits
	// backdrop input sampling, not reconstruction of the completed filter.
	if dst == nil || src == nil || src.Bounds() != space.rasterBounds || space.userBounds.Empty() || !primitiveRegion.valid || !primitiveRegion.finite() {
		return fmt.Errorf("invalid SVG filter primitive-region resampling input")
	}
	clear(dst.Pix)
	bounds := src.Bounds()
	minSampleX := math.Max(float64(bounds.Min.X), math.Ceil(primitiveRegion.minX-0.5))
	minSampleY := math.Max(float64(bounds.Min.Y), math.Ceil(primitiveRegion.minY-0.5))
	maxSampleX := math.Min(float64(bounds.Max.X-1), math.Ceil(primitiveRegion.maxX-0.5)-1)
	maxSampleY := math.Min(float64(bounds.Max.Y-1), math.Ceil(primitiveRegion.maxY-0.5)-1)
	if maxSampleX < minSampleX || maxSampleY < minSampleY {
		return nil
	}
	for y := dst.Bounds().Min.Y; y < dst.Bounds().Max.Y; y++ {
		for x := dst.Bounds().Min.X; x < dst.Bounds().Max.X; x++ {
			if !image.Pt(x, y).In(space.userBounds) {
				continue
			}
			rx, ry := space.userToRaster.point(float64(x)+0.5, float64(y)+0.5)
			if !finiteMatrixValue(rx) || !finiteMatrixValue(ry) {
				return fmt.Errorf("non-finite SVG filter primitive-region sample")
			}
			if rx < primitiveRegion.minX || rx >= primitiveRegion.maxX ||
				ry < primitiveRegion.minY || ry >= primitiveRegion.maxY ||
				rx < float64(bounds.Min.X) || ry < float64(bounds.Min.Y) ||
				rx > float64(bounds.Max.X) || ry > float64(bounds.Max.Y) {
				continue
			}
			sampleX := math.Max(minSampleX, math.Min(maxSampleX, rx-0.5))
			sampleY := math.Max(minSampleY, math.Min(maxSampleY, ry-0.5))
			traceBackgroundOutputSample := os.Getenv("GO_SVG_BACKGROUND_TRACE") != "" && x == 4 && y == 1
			if traceBackgroundOutputSample {
				x0, y0 := int(math.Floor(sampleX)), int(math.Floor(sampleY))
				fmt.Fprintf(os.Stderr, "[background-output-resample] device=(%d,%d) raster=(%.6f,%.6f) sample=(%.6f,%.6f)\n", x, y, rx, ry, sampleX, sampleY)
				for oy := 0; oy <= 1; oy++ {
					for ox := 0; ox <= 1; ox++ {
						px, py := x0+ox, y0+oy
						weightX, weightY := sampleX-float64(x0), sampleY-float64(y0)
						if ox == 0 {
							weightX = 1 - weightX
						}
						if oy == 0 {
							weightY = 1 - weightY
						}
						var tap color.RGBA
						if image.Pt(px, py).In(src.Bounds()) {
							tap = src.RGBAAt(px, py)
						}
						fmt.Fprintf(os.Stderr, "[background-output-resample] tap=(%d,%d) weight=%.6f rgba=%#v\n", px, py, weightX*weightY, tap)
					}
				}
			}
			sampleFilterBilinear(dst, x, y, src, sampleX, sampleY)
			if traceBackgroundOutputSample {
				fmt.Fprintf(os.Stderr, "[background-output-resample] result=%#v\n", dst.RGBAAt(x, y))
			}
		}
	}
	return nil
}

// svgFilterRasterPrimitiveRadii converts primitive-unit radii into the
// active intermediate-raster pixel axes. The existing separable kernels can
// represent axis-aligned transforms and isotropic rotations, but must reject
// general shear/anisotropic rotation rather than silently approximate them.
func svgFilterRasterPrimitiveRadii(context svgFilterSurfaceContext, userToDevice matrix, x, y float64, allowIsotropicRotation bool) (float64, float64, error) {
	rasterMatrix, err := svgFilterRasterMatrix(context.rasterSpace, userToDevice)
	if err != nil {
		return 0, 0, err
	}
	return filterPrimitiveDeviceRadii(rasterMatrix, x, y, allowIsotropicRotation)
}

// svgFilterRasterPrimitiveVector maps a displacement in primitive user
// units directly into the active intermediate-raster axes. Translation is
// excluded because offsets are vectors, not points.
func svgFilterRasterPrimitiveVector(context svgFilterSurfaceContext, userToDevice matrix, dx, dy float64) (float64, float64, error) {
	if !finiteMatrixValue(dx) || !finiteMatrixValue(dy) {
		return 0, 0, fmt.Errorf("non-finite SVG filter primitive displacement")
	}
	rasterMatrix, err := svgFilterRasterMatrix(context.rasterSpace, userToDevice)
	if err != nil {
		return 0, 0, err
	}
	rasterDX := rasterMatrix.a*dx + rasterMatrix.c*dy
	rasterDY := rasterMatrix.b*dx + rasterMatrix.d*dy
	if !finiteMatrixValue(rasterDX) || !finiteMatrixValue(rasterDY) {
		return 0, 0, fmt.Errorf("non-finite SVG filter raster displacement")
	}
	return rasterDX, rasterDY, nil
}

// svgFilterRasterMatrix composes the device-to-raster mapping with the
// existing user-to-device transform. Filter primitive geometry can then be
// evaluated in the intermediate raster coordinate system without changing
// the original element transform.
func svgFilterRasterMatrix(space svgFilterRasterSpace, userToDevice matrix) (matrix, error) {
	if !userToDevice.finite() || !space.userToRaster.finite() || space.userBounds.Empty() || space.rasterBounds.Empty() {
		return matrix{}, fmt.Errorf("invalid SVG filter raster matrix input")
	}
	result, err := multiplyFiniteMatrices(space.userToRaster, userToDevice)
	if err != nil {
		return matrix{}, fmt.Errorf("compose SVG filter raster transform: %w", err)
	}
	return result, nil
}

// svgFilterDeviceMatrix reverses svgFilterRasterMatrix for consumers that
// must retain a device-space transform after intermediate raster execution.
// svgFilterDeviceVectorToRaster converts a displacement expressed in
// device coordinates into the invocation's raster coordinates. Translation
// is intentionally ignored because displacements are vectors, not points.
func svgFilterDeviceVectorToRaster(context svgFilterSurfaceContext, _ matrix, dx, dy float64) (float64, float64, error) {
	if !finiteMatrixValue(dx) || !finiteMatrixValue(dy) {
		return 0, 0, fmt.Errorf("non-finite SVG filter device displacement")
	}
	// dx/dy have already been transformed from primitive user units into
	// device-space vectors by the caller. The raster surface is related to
	// device space solely by userToRaster; applying the target CTM's inverse
	// here converts the vector back to user units and under-scales offsets
	// whenever the filtered element is transformed.
	space := context.rasterSpace
	if !space.userToRaster.finite() || space.userBounds.Empty() || space.rasterBounds.Empty() {
		return 0, 0, fmt.Errorf("invalid SVG filter raster displacement space")
	}
	rasterDX := space.userToRaster.a*dx + space.userToRaster.c*dy
	rasterDY := space.userToRaster.b*dx + space.userToRaster.d*dy
	if !finiteMatrixValue(rasterDX) || !finiteMatrixValue(rasterDY) {
		return 0, 0, fmt.Errorf("non-finite SVG filter raster displacement")
	}
	return rasterDX, rasterDY, nil
}

func svgFilterDeviceMatrix(space svgFilterRasterSpace, userToRasterMatrix matrix) (matrix, error) {
	if !userToRasterMatrix.finite() || !space.rasterToUser.finite() || space.userBounds.Empty() || space.rasterBounds.Empty() {
		return matrix{}, fmt.Errorf("invalid SVG filter device matrix input")
	}
	result, err := multiplyFiniteMatrices(space.rasterToUser, userToRasterMatrix)
	if err != nil {
		return matrix{}, fmt.Errorf("restore SVG filter device transform: %w", err)
	}
	return result, nil
}

// svgFilterRasterPrimitiveRegion evaluates a primitive subregion using the
// same geometry rules as the device-space path, but with raster-space bounds
// and the composed user-to-raster transform. viewportWidth/Height and the
// budget viewport origin remain in SVG user units: percentages are resolved
// before the composed transform maps them into raster coordinates.
func svgFilterRasterPrimitiveRegion(context svgFilterSurfaceContext, defaultRegion image.Rectangle, target, filter, primitive *svgNode, userToDevice matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64, budget *temporarySurfaceBudget) (image.Rectangle, error) {
	return svgFilterRasterPrimitiveRegionMode(context, defaultRegion, target, filter, primitive, userToDevice, ids, viewportWidth, viewportHeight, true, budget)
}

func svgFilterRasterPrimitiveDeclaredRegion(context svgFilterSurfaceContext, defaultRegion image.Rectangle, target, filter, primitive *svgNode, userToDevice matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64, budget *temporarySurfaceBudget) (image.Rectangle, error) {
	return svgFilterRasterPrimitiveRegionMode(context, defaultRegion, target, filter, primitive, userToDevice, ids, viewportWidth, viewportHeight, false, budget)
}

func svgFilterRasterPrimitiveRegionMode(context svgFilterSurfaceContext, defaultRegion image.Rectangle, target, filter, primitive *svgNode, userToDevice matrix, ids map[string]*svgNode, viewportWidth, viewportHeight float64, clipToFilter bool, budget *temporarySurfaceBudget) (image.Rectangle, error) {
	rasterMatrix, err := svgFilterRasterMatrix(context.rasterSpace, userToDevice)
	if err != nil {
		return image.Rectangle{}, err
	}
	return svgFilterPrimitiveRegionMode(
		context.rasterBounds(), context.rasterBounds(),
		context.deviceRectToRaster(defaultRegion),
		target, filter, primitive, rasterMatrix, ids,
		viewportWidth, viewportHeight, clipToFilter, budget,
	)
}

// svgFilterRasterPrimitiveInputRegion maps every input subregion through the
// invocation's device-to-raster mapping before applying the existing input
// dependency rules. Mapping all operands first preserves CURRENT, named
// result, and built-in input semantics in one coordinate space.
func svgFilterRasterPrimitiveInputRegion(context svgFilterSurfaceContext, primitive *svgNode, currentRegionRaster, filterRegionDevice image.Rectangle, resultRegionsRaster map[string]image.Rectangle) image.Rectangle {
	filterRegionRaster := context.deviceRectToRaster(filterRegionDevice)
	return filterPrimitiveInputRegion(primitive, currentRegionRaster, filterRegionRaster, resultRegionsRaster)
}

// svgFilterRasterTileInputRegion keeps feTile's source subregion in the same
// intermediate-raster coordinate system as its input and output surfaces.

// svgFilterRasterRectToDevice converts an invocation-raster rectangle back to
// device coordinates with outward rounding. The raster-to-user transform is
// the inverse of the invocation's device-to-raster mapping; mapping all four
// corners keeps this conservative if the raster space later gains affine axes.
func svgFilterRasterRectToDevice(context svgFilterSurfaceContext, bounds image.Rectangle) image.Rectangle {
	bounds = bounds.Intersect(context.rasterBounds())
	if bounds.Empty() {
		return image.Rectangle{}
	}
	transform := context.rasterSpace.rasterToUser
	points := [4][2]float64{}
	points[0][0], points[0][1] = transform.point(float64(bounds.Min.X), float64(bounds.Min.Y))
	points[1][0], points[1][1] = transform.point(float64(bounds.Max.X), float64(bounds.Min.Y))
	points[2][0], points[2][1] = transform.point(float64(bounds.Min.X), float64(bounds.Max.Y))
	points[3][0], points[3][1] = transform.point(float64(bounds.Max.X), float64(bounds.Max.Y))
	minX, minY := math.Inf(1), math.Inf(1)
	maxX, maxY := math.Inf(-1), math.Inf(-1)
	for _, point := range points {
		if !finiteMatrixValue(point[0]) || !finiteMatrixValue(point[1]) {
			return image.Rectangle{}
		}
		minX, minY = math.Min(minX, point[0]), math.Min(minY, point[1])
		maxX, maxY = math.Max(maxX, point[0]), math.Max(maxY, point[1])
	}
	limit := float64(int(^uint(0) >> 1))
	if minX < -limit || minY < -limit || maxX > limit || maxY > limit {
		return image.Rectangle{}
	}
	return image.Rect(int(math.Floor(minX)), int(math.Floor(minY)), int(math.Ceil(maxX)), int(math.Ceil(maxY))).Intersect(context.deviceBounds)
}

// svgFilterRequiredRasterPrimitiveInputRegions adapts the established
// device-space backward dependency planner to an invocation raster. Geometry
// and kernel support are analyzed in device coordinates, then every required
// producer region is conservatively mapped outward into the raster. This keeps
// SVG primitive transforms independent from filterRes sampling density.
func svgFilterRequiredRasterPrimitiveInputRegions(context svgFilterSurfaceContext, filter *svgNode, outputPrimitive int, outputRaster image.Rectangle, userToDevice matrix, filterRegionDevice image.Rectangle, primitiveRegionsRaster map[int]image.Rectangle) (map[int]image.Rectangle, bool, error) {
	outputDevice := svgFilterRasterRectToDevice(context, outputRaster)
	if outputDevice.Empty() {
		return nil, false, fmt.Errorf("empty SVG filter raster output dependency region")
	}
	primitiveRegionsDevice := make(map[int]image.Rectangle, len(primitiveRegionsRaster))
	for index, region := range primitiveRegionsRaster {
		primitiveRegionsDevice[index] = svgFilterRasterRectToDevice(context, region)
	}
	filterRegionDevice = filterRegionDevice.Intersect(context.deviceBounds)
	if filterRegionDevice.Empty() {
		return nil, false, fmt.Errorf("empty SVG filter device dependency region")
	}
	requiredDevice, ok, err := svgFilterRequiredPrimitiveInputRegionsWithSubregions(
		filter, outputPrimitive, outputDevice, userToDevice, filterRegionDevice,
		primitiveRegionsDevice,
	)
	if err != nil || !ok {
		return nil, ok, err
	}
	requiredRaster := make(map[int]image.Rectangle, len(requiredDevice))
	for index, region := range requiredDevice {
		requiredRaster[index] = context.deviceRectToRaster(region)
	}
	return requiredRaster, true, nil
}

func svgFilterRasterTileInputRegion(context svgFilterSurfaceContext, inputName string, currentRegionRaster, filterRegionDevice image.Rectangle, resultRegionsRaster map[string]image.Rectangle) image.Rectangle {
	filterRegionRaster := context.deviceRectToRaster(filterRegionDevice)
	return filterTileInputRegion(inputName, currentRegionRaster, filterRegionRaster, resultRegionsRaster)
}

// svgFilterRasterInvocation owns every surface and region participating in one
// filterRes execution. Named results remain live until Close because later
// primitives may reference an earlier result after current has advanced.
type svgFilterRasterInvocation struct {
	context                svgFilterSurfaceContext
	budget                 *temporarySurfaceBudget
	source                 *image.RGBA
	sourceRelease          func()
	sourceInitialized      bool
	sourceAlpha            *image.RGBA
	current                *image.RGBA
	currentRegion          image.Rectangle
	currentTileRegion      image.Rectangle
	currentTileFloatRegion floatBounds
	results                map[string]*image.RGBA
	resultRegions          map[string]image.Rectangle
	resultTileRegions      map[string]image.Rectangle
	resultTileFloatRegions map[string]floatBounds
	releases               []func()
	primitiveCount         int
	currentDiffuseOpaque   bool
	closed                 bool
}

func newSVGFilterRasterInvocation(context svgFilterSurfaceContext, sourceDevice *image.RGBA, budget *temporarySurfaceBudget) (*svgFilterRasterInvocation, error) {
	if budget == nil {
		return nil, fmt.Errorf("nil temporary surface budget for SVG filter invocation")
	}
	if context.deviceBounds.Empty() || context.rasterBounds().Empty() {
		return nil, fmt.Errorf("invalid SVG filter invocation bounds")
	}
	invocation := &svgFilterRasterInvocation{
		context:                context,
		budget:                 budget,
		results:                make(map[string]*image.RGBA),
		resultRegions:          make(map[string]image.Rectangle),
		resultTileRegions:      make(map[string]image.Rectangle),
		resultTileFloatRegions: make(map[string]floatBounds),
		currentRegion:          context.rasterBounds(),
		currentTileRegion:      context.rasterBounds(),
		currentTileFloatRegion: floatBoundsFromRect(context.rasterBounds()),
	}
	if sourceDevice == nil {
		return invocation, nil
	}
	source, release, err := materializeSVGFilterRasterInput(context, sourceDevice, budget)
	if err != nil {
		return nil, err
	}
	invocation.source = source
	invocation.sourceRelease = release
	invocation.sourceInitialized = true
	invocation.current = source
	invocation.currentRegion = context.rasterBounds()
	invocation.currentTileRegion = context.rasterBounds()
	invocation.currentTileFloatRegion = floatBoundsFromRect(context.rasterBounds())
	invocation.releases = append(invocation.releases, release)
	return invocation, nil
}

// Lookup follows the SVG filter input rules for the invocation-owned inputs.
// An unresolved/forward result name falls back to the preceding result.
func (invocation *svgFilterRasterInvocation) lookup(name string) (*image.RGBA, error) {
	if invocation == nil || invocation.closed {
		return nil, fmt.Errorf("SVG filter raster invocation is closed")
	}
	name = trimSVGWhitespace(name)
	if name == "" {
		return invocation.current, nil
	}
	if name == "SourceGraphic" {
		if invocation.source == nil {
			return nil, fmt.Errorf("SVG filter SourceGraphic is unavailable")
		}
		return invocation.source, nil
	}
	if name == "SourceAlpha" {
		if invocation.sourceAlpha != nil {
			return invocation.sourceAlpha, nil
		}
		if invocation.source == nil {
			return nil, fmt.Errorf("SVG filter SourceAlpha requires SourceGraphic")
		}
		alpha, release, err := allocateSVGFilterRasterSurface(invocation.context, invocation.budget)
		if err != nil {
			return nil, err
		}
		for y := alpha.Bounds().Min.Y; y < alpha.Bounds().Max.Y; y++ {
			for x := alpha.Bounds().Min.X; x < alpha.Bounds().Max.X; x++ {
				src := invocation.source.PixOffset(x, y)
				dst := alpha.PixOffset(x, y)
				alpha.Pix[dst+3] = invocation.source.Pix[src+3]
			}
		}
		invocation.sourceAlpha = alpha
		invocation.releases = append(invocation.releases, release)
		return alpha, nil
	}
	if result := invocation.results[name]; result != nil {
		return result, nil
	}
	return invocation.current, nil
}

// OwnSurface transfers an auxiliary surface's release callback to this
// invocation without changing CURRENT or the named-result graph.
func (invocation *svgFilterRasterInvocation) ownSurface(surface *image.RGBA, release func()) error {
	if invocation == nil || invocation.closed {
		return fmt.Errorf("SVG filter raster invocation is closed")
	}
	if surface == nil || release == nil {
		return fmt.Errorf("invalid SVG filter auxiliary raster surface")
	}
	invocation.releases = append(invocation.releases, release)
	return nil
}

// CommitPrimitive transfers ownership of a completed raster surface to the
// invocation and advances CURRENT plus the optional named result atomically.
func (invocation *svgFilterRasterInvocation) commitPrimitive(surface *image.RGBA, region image.Rectangle, resultName string, release func()) error {
	return invocation.commitPrimitiveWithDeclaredRegion(surface, region, region, resultName, release)
}

func (invocation *svgFilterRasterInvocation) commitPrimitiveWithDeclaredRegion(surface *image.RGBA, region, declaredRegion image.Rectangle, resultName string, release func()) error {
	// Unlike a clipped raster region, the declared SVG primitive subregion
	// may legitimately have zero width or height. image.Rectangle.Empty()
	// treats those declarations as empty and floatBoundsFromRect intentionally
	// drops empty raster regions; preserve the declaration's coordinates here
	// because a later feTile may reference this named result's tile region.
	declaredFloatRegion := floatBounds{
		minX: float64(declaredRegion.Min.X), minY: float64(declaredRegion.Min.Y),
		maxX: float64(declaredRegion.Max.X), maxY: float64(declaredRegion.Max.Y),
		valid: true,
	}
	return invocation.commitPrimitiveWithFloatDeclaredRegion(surface, region, declaredFloatRegion, resultName, release)
}

// commitPrimitiveWithFloatDeclaredRegion publishes the exact geometric
// subregion separately from its conservative raster rectangle. The float
// value is retained for later primitive-default calculations and named inputs.
func (invocation *svgFilterRasterInvocation) commitPrimitiveWithFloatDeclaredRegion(surface *image.RGBA, region image.Rectangle, declaredFloatRegion floatBounds, resultName string, release func()) error {
	if invocation == nil || invocation.closed {
		return fmt.Errorf("SVG filter raster invocation is closed")
	}
	if surface == nil || release == nil || surface.Bounds() != invocation.context.rasterBounds() {
		return fmt.Errorf("invalid SVG filter primitive raster result")
	}
	region = region.Intersect(invocation.context.rasterBounds())
	// An empty primitive subregion is valid: SVG 1.1 defines a zero-width
	// or zero-height subregion as a disabled primitive whose result is
	// transparent black. A region clipped completely outside the filter
	// region has the same raster result. Preserve it as CURRENT/result state
	// instead of turning a valid empty output into a render error.
	if invocation.primitiveCount >= 32 {
		return ErrDocumentTooComplex
	}
	if declaredFloatRegion.valid && (!declaredFloatRegion.finite() || declaredFloatRegion.maxX < declaredFloatRegion.minX || declaredFloatRegion.maxY < declaredFloatRegion.minY) {
		return fmt.Errorf("invalid SVG filter primitive float subregion")
	}
	// Enforce both the conservative integer raster extent and the exact
	// fractional geometry. The integer rectangle protects allocation/range;
	// pixel-center clipping prevents fractional edge leakage.
	clipFilterSurface(surface, region)
	clipFilterSurfaceToFloatBounds(surface, declaredFloatRegion)
	// Lazily initialize result maps because focused callers and tests may
	// construct an invocation directly instead of using the constructor.
	// Do this only after validation, before publishing any named result.
	if invocation.results == nil {
		invocation.results = make(map[string]*image.RGBA)
	}
	if invocation.resultRegions == nil {
		invocation.resultRegions = make(map[string]image.Rectangle)
	}
	if invocation.resultTileRegions == nil {
		invocation.resultTileRegions = make(map[string]image.Rectangle)
	}
	if invocation.resultTileFloatRegions == nil {
		invocation.resultTileFloatRegions = make(map[string]floatBounds)
	}
	// No state is changed until every validation above has succeeded.
	if err := invocation.ownSurface(surface, release); err != nil {
		return err
	}
	invocation.current = surface
	invocation.currentRegion = region
	invocation.currentTileFloatRegion = declaredFloatRegion
	invocation.currentTileRegion = floatBoundsOutwardRectUnclipped(declaredFloatRegion)
	invocation.primitiveCount++
	if resultName = trimSVGWhitespace(resultName); resultName != "" {
		invocation.results[resultName] = surface
		invocation.resultRegions[resultName] = region
		invocation.resultTileRegions[resultName] = invocation.currentTileRegion
		invocation.resultTileFloatRegions[resultName] = declaredFloatRegion
	}
	return nil
}

// Close releases invocation-owned surfaces in reverse allocation order.
// It is safe to call more than once.
func (invocation *svgFilterRasterInvocation) Close() {
	if invocation == nil || invocation.closed {
		return
	}
	invocation.closed = true
	for i := len(invocation.releases) - 1; i >= 0; i-- {
		invocation.releases[i]()
	}
	invocation.releases = nil
	invocation.source = nil
	invocation.sourceRelease = nil
	invocation.sourceAlpha = nil
	invocation.current = nil
	invocation.currentTileRegion = image.Rectangle{}
	invocation.currentTileFloatRegion = floatBounds{}
	invocation.results = nil
	invocation.resultRegions = nil
	invocation.resultTileRegions = nil
	invocation.resultTileFloatRegions = nil
}

// releaseSourceGraphic ends the SourceGraphic lifetime after the primary
// filter graph has consumed its final direct SourceGraphic/SourceAlpha input.
// A materialized SourceAlpha surface is independent and remains invocation-owned.
func (invocation *svgFilterRasterInvocation) releaseSourceGraphic() {
	if invocation == nil {
		return
	}
	if invocation.sourceRelease != nil {
		invocation.sourceRelease()
		invocation.sourceRelease = nil
	}
	invocation.source = nil
}

// allocateSource reserves the invocation's SourceGraphic directly in its
// raster space. The caller renders the referencing element into the returned
// surface; ownership remains with the invocation until Close.
// allocateSurface is the single allocation gateway for persistent
// primitive outputs. It centralizes raster-space dimensions and budget use.
func (invocation *svgFilterRasterInvocation) allocateSurface() (*image.RGBA, func(), error) {
	if invocation == nil || invocation.closed {
		return nil, nil, fmt.Errorf("SVG filter raster invocation is closed")
	}
	if invocation.budget == nil {
		return nil, nil, fmt.Errorf("SVG filter raster invocation has no surface budget")
	}
	return allocateSVGFilterRasterSurface(invocation.context, invocation.budget)
}

// materializeBackgroundDeviceInput resamples a captured BackgroundImage
// using its scope-aware region mask rather than treating the region's
// transparent exterior as image content.
func (invocation *svgFilterRasterInvocation) materializeBackgroundDeviceInput(source *image.RGBA, frame *backgroundContext) (*image.RGBA, error) {
	if invocation == nil || invocation.closed {
		return nil, fmt.Errorf("SVG filter raster invocation is closed")
	}
	if source == nil || source.Bounds() != invocation.context.deviceBounds {
		return nil, fmt.Errorf("SVG background filter input bounds do not match invocation")
	}
	surface, release, err := allocateSVGFilterRasterSurface(invocation.context, invocation.budget)
	if err != nil {
		return nil, err
	}
	if err := resampleBackgroundFilterSurfaceToRaster(surface, source, invocation.context.rasterSpace, frame); err != nil {
		release()
		return nil, err
	}
	if err := invocation.ownSurface(surface, release); err != nil {
		release()
		return nil, err
	}
	return surface, nil
}

// materializeDeviceInput converts a complete device-space input into the
// invocation raster and transfers the resulting allocation to invocation
// ownership. It is shared by backdrop, paint, and other externally rendered
// filter inputs; callers must keep the device-space source alive only until
// this method returns.
func (invocation *svgFilterRasterInvocation) materializeDeviceInput(source *image.RGBA) (*image.RGBA, error) {
	if invocation == nil || invocation.closed {
		return nil, fmt.Errorf("SVG filter raster invocation is closed")
	}
	if source == nil || source.Bounds() != invocation.context.deviceBounds {
		return nil, fmt.Errorf("SVG filter device input bounds do not match invocation")
	}
	surface, release, err := materializeSVGFilterRasterInput(invocation.context, source, invocation.budget)
	if err != nil {
		return nil, err
	}
	if err := invocation.ownSurface(surface, release); err != nil {
		release()
		return nil, err
	}
	return surface, nil
}

// setSourceDeviceInput converts the rendered SourceGraphic into the
// invocation raster and publishes it as both SourceGraphic and CURRENT.
// SourceAlpha is intentionally derived lazily from this raster surface.
func (invocation *svgFilterRasterInvocation) setSourceDeviceInput(sourceDevice *image.RGBA) (*image.RGBA, error) {
	if invocation == nil || invocation.closed {
		return nil, fmt.Errorf("SVG filter raster invocation is closed")
	}
	if invocation.sourceInitialized {
		return nil, fmt.Errorf("SVG filter SourceGraphic has already been initialized")
	}
	if sourceDevice == nil || sourceDevice.Bounds() != invocation.context.deviceBounds {
		return nil, fmt.Errorf("SVG filter device input bounds do not match invocation")
	}
	source, release, err := materializeSVGFilterRasterInput(invocation.context, sourceDevice, invocation.budget)
	if err != nil {
		return nil, err
	}
	invocation.source = source
	invocation.sourceRelease = release
	invocation.sourceInitialized = true
	invocation.releases = append(invocation.releases, release)
	invocation.current = source
	invocation.currentRegion = invocation.context.deviceRectToRaster(invocation.context.deviceBounds)
	invocation.currentTileRegion = invocation.currentRegion
	invocation.currentTileFloatRegion = floatBoundsFromRect(invocation.currentTileRegion)
	return source, nil
}

func (invocation *svgFilterRasterInvocation) allocateSource() (*image.RGBA, error) {
	if invocation == nil || invocation.closed {
		return nil, fmt.Errorf("SVG filter raster invocation is closed")
	}
	if invocation.sourceInitialized {
		return nil, fmt.Errorf("SVG filter SourceGraphic has already been initialized")
	}
	surface, release, err := allocateSVGFilterRasterSurface(invocation.context, invocation.budget)
	if err != nil {
		return nil, err
	}
	invocation.source = surface
	invocation.sourceRelease = release
	invocation.sourceInitialized = true
	invocation.current = surface
	invocation.currentRegion = invocation.context.deviceRectToRaster(invocation.context.deviceBounds)
	invocation.currentTileRegion = invocation.currentRegion
	invocation.currentTileFloatRegion = floatBoundsFromRect(invocation.currentTileRegion)
	invocation.releases = append(invocation.releases, release)
	return surface, nil
}
