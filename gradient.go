package svg2image

import (
	"image"
	"image/color"
	"math"
	"net/url"
	"strconv"
	"strings"
	"unicode/utf8"
)

type gradientStop struct {
	offset float64
	col color.NRGBA
	// rgba retains unassociated normalized channels through stop-opacity and
	// interpolation. col remains the 8-bit compatibility view used by tests
	// and existing internal callers; painting uses rgba until raster output.
	rgba [4]float64
}

type svgGradient struct {
	kind string
	coordinateValues map[string]string
	inheritanceDepth int
	cx,cy,r,fx,fy,fr float64
	id string
	x1,y1,x2,y2 float64
	units string
	spread string
	colorInterpolation string
	transform matrix
	stops []gradientStop
	stopNodes []*svgNode
	stopSourceRoot *svgNode
	svg11FocalPointRelocation bool
}

// computedSVGColorInterpolation resolves the inherited SVG color-interpolation
// property. SVG 2 specifies that a gradient uses the computed value on the
// gradient element directly referenced by fill/stroke, not the href template.
func computedSVGColorInterpolation(n *svgNode) string {
	if n == nil {
		return "sRGB"
	}
	parent := computedSVGColorInterpolation(n.parent)
	value, specified := styleProperty(n, "color-interpolation")
	// Gradient elements carry color-interpolation as a presentation hint.
	// The generic style resolver may reject that hint at its element-
	// applicability gate, while still resolving inherited values. Reapply the
	// local XML hint unless an author CSS declaration on this same node wins
	// the cascade; presentation hints outrank inherited values but remain
	// below stylesheet and inline declarations.
	if hint, hasHint := n.attrs["color-interpolation"]; hasHint {
		_, inlineSpecified, _ := cssDeclarationValue(n.attrs["style"], "color-interpolation")
		_, sheetSpecified, _, _, _, _, _, _ := stylesheetProperty(n, "color-interpolation")
		if !inlineSpecified && !sheetSpecified {
			value, specified = hint, true
		}
	}
	if !specified {
		return parent
	}
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "inherit", "unset":
		return parent
	case "initial":
		return "sRGB"
	case "linearrgb":
		return "linearRGB"
	case "srgb", "auto":
		// For auto, this deterministic renderer selects sRGB.
		return "sRGB"
	default:
		// Invalid declarations do not replace the inherited computed value.
		return parent
	}
}

func srgb8ToLinear(value uint8) float64 {
	v := float64(value) / 255
	if v <= 0.04045 {
		return v / 12.92
	}
	return math.Pow((v+0.055)/1.055, 2.4)
}

func linearToSRGB8(value float64) uint8 {
	value = math.Max(0, math.Min(1, value))
	if value <= 0.0031308 {
		value *= 12.92
	} else {
		value = 1.055*math.Pow(value, 1/2.4) - 0.055
	}
	return uint8(math.Max(0, math.Min(255, math.Round(value*255))))
}

func gradientStopRGBA(stop gradientStop) [4]float64 {
	if stop.rgba != ([4]float64{}) || stop.col == (color.NRGBA{}) {
		return stop.rgba
	}
	// Preserve compatibility with package-local fixtures that construct stops
	// using the historical {offset, col} literal form.
	return [4]float64{
		float64(stop.col.R) / 255, float64(stop.col.G) / 255,
		float64(stop.col.B) / 255, float64(stop.col.A) / 255,
	}
}

func gradientColorFromRGBA(rgba [4]float64) color.NRGBA64 {
	channel := func(value float64) uint16 {
		value = math.Max(0, math.Min(1, value))
		return uint16(math.Round(value * 65535))
	}
	return color.NRGBA64{R: channel(rgba[0]), G: channel(rgba[1]), B: channel(rgba[2]), A: channel(rgba[3])}
}

// gradientInterpolatedColorFromRGBA preserves the independently rounded
// 8-bit channel value when callers convert the 16-bit unassociated sample
// through color.NRGBAModel. That conversion passes through premultiplied
// 16-bit RGBA and can otherwise truncate an exact half-channel by one.
// gradientInterpolatedColorFromRGBA preserves independently rounded 8-bit
// channels at the half-alpha boundary. Converting an NRGBA64 sample through
// the generic premultiplied RGBA path can round a mathematically exact 0.5
// channel down to 127 even though its unassociated 8-bit value is 128. Return
// NRGBA directly for this boundary so color.NRGBAModel conversion is exact;
// retain 16-bit precision for all other alpha values.
func gradientInterpolatedColorFromRGBA(rgba [4]float64) color.Color {
	result := gradientColorFromRGBA(rgba)
	if result.A == 0 {
		channel := func(value uint16) uint8 { return uint8(math.Round(float64(value) / 257)) }
		return color.NRGBA{R: channel(result.R), G: channel(result.G), B: channel(result.B)}
	}
	if result.A == 32768 {
		channel := func(value uint16) uint8 { return uint8(math.Round(float64(value) / 257)) }
		return color.NRGBA{
			R: channel(result.R), G: channel(result.G), B: channel(result.B), A: 128,
		}
	}
	return result
}

func interpolateGradientStops(a, b gradientStop, t float64, colorSpace string) color.Color {
	left, right := gradientStopRGBA(a), gradientStopRGBA(b)
	var result [4]float64
	for i := 0; i < 3; i++ {
		start, end := left[i], right[i]
		if strings.EqualFold(colorSpace, "linearRGB") {
			start = srgbToLinear(start)
			end = srgbToLinear(end)
			result[i] = linearToSRGB(start + (end-start)*t)
		} else {
			result[i] = start + (end-start)*t
		}
	}
	result[3] = left[3] + (right[3]-left[3])*t
	return gradientInterpolatedColorFromRGBA(result)
}



// trimGradientSVGWhitespace applies the XML/SVG whitespace set to gradient
// attribute tokens. Unicode whitespace such as NBSP is not SVG comma-wsp.
func trimGradientSVGWhitespace(value string) string {
	return strings.Trim(value, " \t\r\n")
}

func parseGradientPercentageValue(raw string) (float64, bool) {
	raw = trimGradientSVGWhitespace(raw)
	if !strings.HasSuffix(raw, "%") {
		return 0, false
	}
	numberText := strings.TrimSuffix(raw, "%")
	value, end, err := parseSVGNumberAt(numberText, 0)
	if err != nil || end != len(numberText) {
		return 0, false
	}
	return value / 100, true
}

func parseGradientNumber(raw string, fallback float64) float64 {
	raw = trimGradientSVGWhitespace(raw)
	isPercentage := strings.HasSuffix(raw, "%")
	numberText := raw
	if isPercentage {
		numberText = strings.TrimSuffix(raw, "%")
	}
	value, end, err := parseSVGNumberAt(numberText, 0)
	if err != nil || end != len(numberText) || !finiteMatrixValue(value) {
		return fallback
	}
	if isPercentage {
		return value / 100
	}
	return value
}

// parseGradientLength resolves gradient coordinates in their active coordinate
// system. SVG userSpaceOnUse coordinates accept CSS absolute lengths and font-relative
// em/ex units; objectBoundingBox coordinates retain normalized number/percentage semantics.
func parseGradientLength(raw string, fallback float64, units string, fontSize, xHeight float64) float64 {
	trimmed := trimGradientSVGWhitespace(raw)
	value := strings.ToLower(trimmed)
	if units == "objectBoundingBox" {
		// Object-bounding-box coordinates use normalized numbers and
		// percentages, not CSS absolute/font-relative length dimensions.
		n, end, err := parseSVGNumberAt(trimmed, 0)
		if err != nil || !finiteMatrixValue(n) {
			return fallback
		}
		if end == len(trimmed) {
			return n
		}
		if end+1 == len(trimmed) && trimmed[end] == '%' {
			return n / 100
		}
		return fallback
	}
	if units == "userSpaceOnUse" {
		unit := 0.0
		fontRelative := false
		switch {
		case strings.HasSuffix(value, "em"):
			fontRelative = true
			unit = fontSize
			value = strings.TrimSuffix(value, "em")
		case strings.HasSuffix(value, "ex"):
			fontRelative = true
			unit = xHeight
			if !finiteMatrixValue(unit) || unit <= 0 || unit > fontSize {
				unit = fontSize * 0.5
			}
			value = strings.TrimSuffix(value, "ex")
		}
		if fontRelative {
			n, end, err := parseSVGNumberAt(value, 0)
			if err != nil || end != len(value) || !finiteMatrixValue(n*unit) {
				return fallback
			}
			return n * unit
		}
		// Percentages are retained as normalized values here and resolved
		// against the appropriate viewport axis/diagonal in the viewport pass.
		if strings.HasSuffix(trimmed, "%") {
			return parseGradientNumber(trimmed, fallback)
		}
		// In user space, coordinates are SVG lengths and accept CSS absolute
		// units. Parse the SVG number token separately so Unicode whitespace
		// and trailing junk cannot be silently accepted by number's CSS helper.
		// Strip a recognized absolute-unit suffix before parsing the numeric
		// token. This keeps unit recognition independent from the number
		// scanner's token boundary and avoids treating a valid suffix as part
			// of the numeric grammar.
		unitScale := 1.0
		numeric := trimmed
		for _, candidate := range []struct {
			name string
			scale float64
		}{
			{name: "px", scale: 1},
			{name: "in", scale: 96},
			{name: "cm", scale: 96 / 2.54},
			{name: "mm", scale: 96 / 25.4},
			{name: "q", scale: 96 / 101.6},
			{name: "pt", scale: 96.0 / 72.0},
			{name: "pc", scale: 16},
		} {
			if strings.HasSuffix(strings.ToLower(trimmed), candidate.name) {
				numeric = trimmed[:len(trimmed)-len(candidate.name)]
				unitScale = candidate.scale
				break
			}
		}
		n, end, err := parseSVGNumberAt(numeric, 0)
		if err != nil || end != len(numeric) || !finiteMatrixValue(n) {
			return fallback
		}
		resolved := n * unitScale
		if !finiteMatrixValue(resolved) {
			return fallback
		}
		return resolved
	}
	return fallback
}
// parseGradientOffset accepts only the SVG offset number/percentage grammar.
// Length units are valid for gradient coordinates, but not for stop offsets.
func parseGradientOffset(raw string) float64 {
	raw = trimGradientSVGWhitespace(raw)
	if raw == "" {
		return 0
	}
	value, end, err := parseSVGNumberAt(raw, 0)
	if err != nil {
		return 0
	}
	if end < len(raw) && raw[end] == '%' {
		if end+1 != len(raw) {
			return 0
		}
		value /= 100
	} else if end != len(raw) {
		return 0
	}
	return math.Max(0, math.Min(1, value))
}


// computedGradientStopColor resolves the stop-color property's CSS-wide
// keywords against the definition tree. stop-color is non-inherited by
// default, but an explicit inherit uses the parent's computed value.
// computedGradientStopRGBA preserves functional-color precision through
// explicit inheritance. currentColor and variable-based values retain the
// established paint resolver as their fallback.
func gradientNodeColorRGBA(n *svgNode, depth int, fallbacks []cssCustomPropertyScope) ([4]float64, bool) {
	if n == nil || depth > 32 { return [4]float64{0,0,0,1}, true }
	// A template stop's source ancestry ends at the template Gradient. Continue
	// inheritance from the derived Gradient host, then any enclosing Use host.
	if len(fallbacks) > 0 && fallbacks[0].targetRoot == n {
		return gradientNodeColorRGBA(fallbacks[0].host, depth+1, fallbacks[1:])
	}
	value, specified := styleProperty(n, "color")
	// The color property is inherited and may be declared on gradient
	// definition elements even when the generic SVG presentation-attribute
	// applicability table does not expose that XML hint. Preserve its original
	// functional-color channels rather than falling through to styleFor's
	// 8-bit currentColor representation.
	if !specified {
		if raw, exists := n.attrs["color"]; exists {
			value, specified = raw, true
		}
	}
	if !specified || strings.EqualFold(strings.TrimSpace(value), "inherit") || strings.EqualFold(strings.TrimSpace(value), "unset") {
		if n.parent != nil { return gradientNodeColorRGBA(n.parent, depth+1, fallbacks) }
		return [4]float64{0,0,0,1}, true
	}
	value, ok := resolveCSSCustomPropertiesWithFallbacks(n, fallbacks, value, 0)
	if !ok { if n.parent != nil { return gradientNodeColorRGBA(n.parent, depth+1, fallbacks) }; return [4]float64{0,0,0,1}, true }
	if strings.EqualFold(strings.TrimSpace(value), "initial") { return [4]float64{0,0,0,1}, true }
	if precise, ok := parseCSSColorFunctionFloat(value); ok { return precise, true }
	if parsed := parseColor(value); parsed != nil {
		c := color.NRGBAModel.Convert(parsed).(color.NRGBA)
		return [4]float64{float64(c.R)/255,float64(c.G)/255,float64(c.B)/255,float64(c.A)/255}, true
	}
	return [4]float64{0,0,0,1}, true
}

// cssCustomPropertyValue preserves the case-sensitive identity of
// CSS custom properties, unlike ordinary CSS property lookup.

// resolveCSSCustomProperties resolves var() references against the nearest
// ancestor declaration, including nested fallback values and cycle detection.
func resolveCSSCustomProperties(n *svgNode, value string, depth int) (string, bool) {
	return resolveCSSCustomPropertiesWithFallback(n, nil, value, depth)
}

// cssCustomPropertyScope describes one use-instance boundary. targetRoot is
// the root of the referenced shadow subtree; hostBoundary limits lookup on
// the use host to the containing instance, preventing leakage from unrelated
// original-DOM ancestors.
type cssCustomPropertyScope struct {
	host *svgNode
	hostBoundary *svgNode
	targetRoot *svgNode
	instanceRoot *svgNode
}

// resolveCSSCustomPropertiesWithFallback resolves values in a referenced
// use subtree. The referenced node's own instance ancestry wins; only when it
// has no declaration do custom properties inherited from the use host apply.
func resolveCSSCustomPropertiesWithFallback(n, inherited *svgNode, value string, depth int) (string, bool) {
	if inherited == nil { return resolveCSSCustomPropertiesWithFallbacks(n, nil, value, depth) }
	return resolveCSSCustomPropertiesWithFallbacks(n, []cssCustomPropertyScope{{host: inherited}}, value, depth)
}

// svgNodeWithinAncestorBoundary reports whether node is the boundary itself
// or one of its descendants. It is used to prevent inherited custom-property
// lookup from escaping a referenced <use> shadow-tree scope through original
// DOM ancestors such as <defs>.
func svgNodeWithinAncestorBoundary(node, boundary *svgNode) bool {
	if node == nil || boundary == nil { return false }
	for current:=node; current!=nil; current=current.parent {
		if current == boundary { return true }
	}
	return false
}

// resolveCSSCustomPropertiesWithFallbacks resolves custom properties from the
// current instance subtree first, then from use hosts ordered nearest to farthest.
// normalizeCSSVarFunctionIdentifiers canonicalizes escaped CSS function
// identifiers such as v\\61 r() to var() before the custom-property
// substitution loop. It leaves strings, comments, and unrelated escapes
// untouched; cssVarFunctionTokenAt supplies CSS identifier-token boundaries.
func normalizeCSSVarFunctionIdentifiers(raw string) string {
	var out strings.Builder
	start := 0
	var quote byte
	for i := 0; i < len(raw); {
		ch := raw[i]
		if quote != 0 {
			if ch == '\\' && i+1 < len(raw) { i += 2; continue }
			if ch == quote { quote = 0 }
			i++
			continue
		}
		if ch == '"' || ch == '\'' { quote = ch; i++; continue }
		if ch == '/' && i+1 < len(raw) && raw[i+1] == '*' {
			end := strings.Index(raw[i+2:], "*/")
			if end < 0 { return raw }
			i += end + 4
			continue
		}
		if open, ok := cssVarFunctionTokenAt(raw, i); ok {
			out.WriteString(raw[start:i])
			out.WriteString("var")
			start = open
			i = open
			continue
		}
		if ch == '\\' {
			i++
			if i < len(raw) {
				digits := 0
				for i < len(raw) && digits < 6 {
					c := raw[i]
					if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) { break }
					i++; digits++
				}
				if digits == 0 { i++ } else if i < len(raw) && isCSSSpace(raw[i]) {
					if raw[i] == '\r' && i+1 < len(raw) && raw[i+1] == '\n' { i += 2 } else { i++ }
				}
			}
			continue
		}
		i++
	}
	if start == 0 { return raw }
	out.WriteString(raw[start:])
	return out.String()
}

func resolveCSSCustomPropertiesWithFallbacks(n *svgNode, inherited []cssCustomPropertyScope, value string, depth int) (string, bool) {
	return resolveCSSCustomPropertiesWithFallbackStack(n, inherited, value, depth, make(map[cssCustomPropertyCycleKey]bool))
}

type cssCustomPropertyCycleKey struct {
	declaration *svgNode
	name string
}

func resolveCSSCustomPropertiesWithFallbackStack(n *svgNode, inherited []cssCustomPropertyScope, value string, depth int, resolving map[cssCustomPropertyCycleKey]bool) (string, bool) {
	if depth > 32 { return "", false }
	// CSS comments are removed before component-value tokenization. This
	// prevents comment contents (including parentheses, commas, and var()
	// spellings) from changing the function boundary or fallback separator.
	value = normalizeCSSVarFunctionIdentifiers(stripCSSComments(value))
	for {
		start, open := -1, -1
		var quote byte
		for j := 0; j < len(value); {
			ch := value[j]
			if quote != 0 {
				if ch == '\\' && j+1 < len(value) { j += 2; continue }
				if ch == quote { quote = 0 }
				j++
				continue
			}
			if ch == '\\' { j += 2; continue }
			if ch == '\'' || ch == '"' { quote = ch; j++; continue }
			if candidate, ok := cssVarFunctionTokenAt(value, j); ok {
				start, open = j, candidate
				break
			}
			j++
		}
		if start < 0 { return value, true }
		close, ok := cssVarFunctionEnd(value, open)
		if !ok { return "", false }
		name, fallback, hasFallback, valid := cssVarArguments(value[open+1:close])
		if !valid { return "", false }
		// var() references use CSS identifier tokenization just like custom-
		// property declarations. Decode escapes before looking up the
		// case-sensitive custom-property name (for example --\\63 olor).
		name, valid = decodeCSSPropertyName(name)
		if !valid || !strings.HasPrefix(name, "--") || len(name) < 3 {
			return "", false
		}
		// cssVarArguments has already identified the first top-level comma;
		// retain a sentinel for the fallback branches below.
		comma := -1
		if hasFallback { comma = 0 }
		if !hasFallback { fallback = "" }
		i := start
		if !strings.HasPrefix(name, "--") || len(name)<3 { return "", false }
		var custom string
		var customDeclaration *svgNode
		found := false
		resolutionNode := n
		resolutionScopes := inherited
		localBoundary := (*svgNode)(nil)
		// A node in the active referenced subtree may consult the consuming
		// Use-host scopes after exhausting declarations up to targetRoot. A
		// resource outside that subtree (notably a document-level Gradient)
		// belongs to its original DOM style environment and must not inherit
		// custom properties from the element that merely references it.
		inActiveInstance := len(inherited) == 0 || inherited[0].targetRoot == nil ||
			n == inherited[0].instanceRoot ||
			svgNodeWithinAncestorBoundary(n, inherited[0].targetRoot) ||
			// Filter feImage references use a deep-cloned subtree. Its
			// descendants are parented to the cloned instanceRoot, not to the
			// original targetRoot, so recognize that cloned ancestry as part
			// of the active instance as well.
			(inherited[0].instanceRoot != nil && svgNodeWithinAncestorBoundary(n, inherited[0].instanceRoot))
		if len(inherited) > 0 && inActiveInstance {
			localBoundary = inherited[0].targetRoot
			if inherited[0].instanceRoot != nil &&
				svgNodeWithinAncestorBoundary(n, inherited[0].instanceRoot) {
				// Declarations copied into the isolated clone are local to this
				// instance and must win before the consuming host's fallback.
				localBoundary = inherited[0].instanceRoot
			}
		}
		for current:=n; current!=nil; current=current.parent {
			if v,ok,definition:=cssCustomPropertyValueWithNode(current,name); ok &&
				(localBoundary == nil || definition == inherited[0].instanceRoot ||
					svgNodeWithinAncestorBoundary(definition, localBoundary)) {
				custom,found=v,true
				customDeclaration = definition
				if definition != nil { resolutionNode = definition }
				break
			} else if !ok {
				// A winning initial or revert declaration makes this
				// element's custom property guaranteed-invalid. Do not keep
				// walking to an ancestor and accidentally resurrect an
				// inherited value; only an absent declaration inherits.
				candidates := cssCascadeCandidates(current, name)
				if len(candidates) > 0 {
					best := 0
					for candidateIndex := 1; candidateIndex < len(candidates); candidateIndex++ {
						if cssCascadeCandidateWins(candidates[candidateIndex], candidates[best]) {
							best = candidateIndex
						}
					}
					keyword := strings.ToLower(strings.TrimSpace(candidates[best].value))
					if keyword == "initial" || keyword == "revert" {
						break
					}
				}
			}
			if (localBoundary != nil && current == localBoundary) || (len(inherited) > 0 && inherited[0].instanceRoot != nil && current == inherited[0].instanceRoot) { break }
		}
		if !found && inActiveInstance {
			for scopeIndex, scope := range inherited {
				for current:=scope.host; current!=nil; current=current.parent {
					if v,ok,definition:=cssCustomPropertyValueWithNode(current,name); ok &&
						(scope.hostBoundary == nil || svgNodeWithinAncestorBoundary(definition, scope.hostBoundary)) {
						custom,found=v,true
						customDeclaration = definition
						// A custom property's var() references are computed where
						// its winning declaration lives, not at the descendant that
						// eventually consumes the inherited value. Drop nearer
						// instance scopes: they are descendants of this declaration
						// and cannot affect its already-computed value.
						if definition != nil {
							resolutionNode = definition
							resolutionScopes = inherited[scopeIndex:]
						}
						break
					}
					if scope.hostBoundary != nil && current == scope.hostBoundary { break }
				}
				if found { break }
			}
		}
		if !found {
			if comma < 0 { return "", false }
			custom = fallback
		}
		resolved := custom
		ok = true
		// A literal custom-property value does not consume another expansion
		// level. Count recursion only when the substituted value itself
		// contains another var() reference; otherwise a chain with exactly 33
		// references incorrectly rejects its terminal literal at depth 33.
		if found && customDeclaration != nil && cssCustomPropertyHasDependencyCycle(customDeclaration, name) {
			// Use the same declaration-graph cycle analysis as the general CSS
			// variable resolver. It follows references from the winning
			// declaration itself, including references that cross inherited
			// custom-property scopes; the local expansion stack below remains a
			// defensive guard for malformed or unusually deep substitution.
			ok = false
		} else if strings.Contains(strings.ToLower(custom), "var(") {
			cycleKey := cssCustomPropertyCycleKey{declaration: customDeclaration, name: name}
			if found && customDeclaration != nil && resolving[cycleKey] {
				ok = false
			} else {
				if found && customDeclaration != nil { resolving[cycleKey] = true }
				resolved, ok = resolveCSSCustomPropertiesWithFallbackStack(resolutionNode, resolutionScopes, custom, depth+1, resolving)
				if found && customDeclaration != nil { delete(resolving, cycleKey) }
			}
		}
		if !ok {
			// A custom property whose own var() expansion is cyclic or otherwise
			// invalid at computed-value time is guaranteed-invalid. The consuming
			// var() may therefore use its authored fallback, even though a winning
			// declaration for the referenced custom property existed.
			if comma < 0 { return "", false }
			resolved, ok = resolveCSSCustomPropertiesWithFallbackStack(n, inherited, fallback, depth+1, resolving)
			if !ok { return "", false }
		}
		value = value[:i]+resolved+value[close+1:]
	}
}


func gradientStopInheritanceParent(n *svgNode, fallbacks []cssCustomPropertyScope) (*svgNode, bool) {
	if n == nil || n.parent == nil { return nil, false }
	parent := n.parent
	if len(fallbacks) > 0 && fallbacks[0].targetRoot == parent {
		return fallbacks[0].host, true
	}
	return parent, false
}

func gradientStopParentCurrentColor(parent *svgNode, fallbacks []cssCustomPropertyScope, redirected bool, fallback color.Color) color.Color {
	if parent == nil { return color.Black }
	if redirected {
		parentFallbacks := fallbacks
		if len(parentFallbacks) > 0 { parentFallbacks = parentFallbacks[1:] }
		if rgba, ok := gradientNodeColorRGBA(parent, 0, parentFallbacks); ok {
			return color.NRGBA{
				R:uint8(math.Round(rgba[0]*255)), G:uint8(math.Round(rgba[1]*255)),
				B:uint8(math.Round(rgba[2]*255)), A:uint8(math.Round(rgba[3]*255)),
			}
		}
		return fallback
	}
	return inheritedSVGStyleForNode(parent).currentColor
}

// gradientStopCascadeValue preserves cascade metadata through var() substitution.
// Both stop properties are non-inherited; an exhausted cascade computes to initial.
func gradientStopCascadeValue(n *svgNode, property string, fallbacks []cssCustomPropertyScope) (string, bool) {
	if n == nil { return "", false }
	valid := func(raw string) bool {
		v := strings.ToLower(strings.TrimSpace(raw))
		switch v {
		case "inherit", "initial", "unset", "revert", "revert-layer":
			return true
		}
		if strings.Contains(v, "var(") { return true }
		if property == "stop-color" {
			if v == "currentcolor" { return true }
			if _, ok := parseCSSColorFunctionFloat(raw); ok { return true }
			return parsePaintColor(raw, color.Black) != nil
		}
		if _, ok := parseGradientPercentageValue(raw); ok { return true }
		t := strings.TrimSpace(raw)
		_, end, err := parseSVGNumberAt(t, 0)
		return err == nil && end == len(t)
	}
	candidates := cssCascadeCandidates(n, property)
	kept := candidates[:0]
	for _, candidate := range candidates {
		if valid(candidate.value) { kept = append(kept, candidate) }
	}
	if hint, exists := n.attrs[property]; exists && svgPresentationAttributeApplies(n, property) && valid(hint) {
		kept = append(kept, cssCascadeCandidate{value: hint, layer: "\x00presentation", layerRank: -1})
	}
	winner, ok := resolveCSSCascadeCandidates(kept, func(raw string) (string, bool) {
		return resolveCSSCustomPropertiesWithFallbacks(n, fallbacks, raw, 0)
	})
	if !ok { return "", false }
	return strings.TrimSpace(winner.value), true
}

func computedGradientStopRGBA(n *svgNode, currentColor [4]float64, fallbacks []cssCustomPropertyScope) ([4]float64, bool) {
	initial := [4]float64{0, 0, 0, 1}
	if n == nil { return initial, true }
	value, specified := gradientStopCascadeValue(n, "stop-color", fallbacks)
	// stop-color is inherited. An absent declaration and the CSS-wide
	// unset keyword therefore inherit from the Gradient/ancestor rather
	// than computing to the initial opaque black.
	if !specified || strings.EqualFold(strings.TrimSpace(value), "unset") || strings.EqualFold(strings.TrimSpace(value), "inherit") {
		parent, redirected := gradientStopInheritanceParent(n, fallbacks)
		if parent == nil { return initial, true }
		parentFallbacks := fallbacks
		if redirected && len(parentFallbacks) > 0 { parentFallbacks = parentFallbacks[1:] }
		parentColor, ok := gradientNodeColorRGBA(parent, 0, parentFallbacks)
		if !ok { parentColor = currentColor }
		return computedGradientStopRGBA(parent, parentColor, fallbacks)
	}
	value = strings.TrimSpace(value)
	switch strings.ToLower(value) {
	case "initial", "revert":
		return initial, true
	case "currentcolor":
		return currentColor, true
	default:
		if rgba, ok := parseCSSColorFunctionFloat(value); ok {
			// Keep fractional wide-gamut conversion for gradient interpolation.
			// The ordinary paint path can differ from the precise conversion at
			// a byte boundary due to its legacy conversion/rounding sequence. In
			// that case, use its canonical byte only when the two paths actually
			// quantize to different sRGB values; otherwise retain the sub-byte
			// precision needed by CSS Color 4 gradient interpolation.
			if strings.HasPrefix(strings.ToLower(value), "color(") {
				fields := strings.Fields(strings.TrimSpace(value[len("color("):]))
				if len(fields) > 0 && fields[0] != "srgb" && fields[0] != "srgb-linear" {
					if parsed := parsePaintColor(value, color.NRGBA{R:uint8(math.Round(currentColor[0]*255)), G:uint8(math.Round(currentColor[1]*255)), B:uint8(math.Round(currentColor[2]*255)), A:uint8(math.Round(currentColor[3]*255))}); parsed != nil {
						c := color.NRGBAModel.Convert(parsed).(color.NRGBA)
						canonical := [3]uint8{c.R, c.G, c.B}
						for i := 0; i < 3; i++ {
							if uint8(math.Round(clampUnit(rgba[i])*255)) != canonical[i] {
								rgba[i] = float64(canonical[i]) / 255
							}
						}
					}
				}
			}
			return rgba, true
		}
		if parsed := parsePaintColor(value, color.NRGBA{R:uint8(math.Round(currentColor[0]*255)), G:uint8(math.Round(currentColor[1]*255)), B:uint8(math.Round(currentColor[2]*255)), A:uint8(math.Round(currentColor[3]*255))}); parsed != nil {
			c := color.NRGBAModel.Convert(parsed).(color.NRGBA)
			return [4]float64{float64(c.R)/255, float64(c.G)/255, float64(c.B)/255, float64(c.A)/255}, true
		}
		return initial, true
	}
}

func computedGradientStopColor(n *svgNode, currentColor color.Color, fallbacks []cssCustomPropertyScope) color.Color {
	if n == nil { return color.Black }
	value, specified := gradientStopCascadeValue(n, "stop-color", fallbacks)
	if !specified || strings.EqualFold(strings.TrimSpace(value), "unset") || strings.EqualFold(strings.TrimSpace(value), "inherit") {
		parent, redirected := gradientStopInheritanceParent(n, fallbacks)
		if parent == nil { return color.Black }
		parentColor := gradientStopParentCurrentColor(parent, fallbacks, redirected, currentColor)
		return computedGradientStopColor(parent, parentColor, fallbacks)
	}
	value = strings.TrimSpace(value)
	switch strings.ToLower(value) {
	case "initial", "revert":
		return color.Black
	case "currentcolor":
		return currentColor
	default:
		if parsed := parsePaintColor(value, currentColor); parsed != nil { return parsed }
		return color.Black
	}
}

// computedGradientStopOpacity resolves the non-inherited stop-opacity
// property, including explicit inheritance and CSS-wide initial/unset.
func computedGradientStopOpacity(n *svgNode, fallbacks []cssCustomPropertyScope) float64 {
	value, specified := gradientStopCascadeValue(n, "stop-opacity", fallbacks)
	if !specified {
		return 1
	}
	
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "initial", "unset", "revert":
		return 1
	case "inherit":
		parent, _ := gradientStopInheritanceParent(n, fallbacks)
		if parent == nil { return 1 }
		return computedGradientStopOpacity(parent, fallbacks)
	default:
		return parseOpacity(value, 1)
	}
}

// computedGradientTransform resolves the SVG 2 transform property on a
// gradient. On linearGradient/radialGradient, styleProperty maps that CSS
// property to the gradientTransform presentation attribute. An absent local
// declaration leaves href-template inheritance intact; a present declaration
// is computed locally, with invalid-at-computed-value resolving to none.
// gradientUnitsValue validates the non-CSS SVG gradientUnits attribute.
// These resource attributes are inherited through href templates, not through
// the CSS property cascade. An explicitly invalid local value uses the
// attribute's initial value rather than silently retaining the template value.
func gradientUnitsValue(raw string) string {
	switch trimGradientSVGWhitespace(raw) {
	case "userSpaceOnUse":
		return "userSpaceOnUse"
	case "objectBoundingBox":
		return "objectBoundingBox"
	default:
		return "objectBoundingBox"
	}
}

// gradientSpreadMethodValue validates the SVG spreadMethod attribute. Its
// initial value is pad; it is not a CSS property and must not be read from
// CSS custom-property or declaration machinery.
func gradientSpreadMethodValue(raw string) string {
	switch trimGradientSVGWhitespace(raw) {
	case "pad", "repeat", "reflect":
		return trimGradientSVGWhitespace(raw)
	default:
		return "pad"
	}
}

func computedGradientTransform(n *svgNode, depth int, fallbacks []cssCustomPropertyScope) (matrix, bool) {
	if n == nil || depth > maxSVGReferenceDepth {
		return identity(), true
	}
	value, found := styleProperty(n, "transform")
	if !found {
		// gradientTransform is the SVG host-attribute spelling of the
		// transform property. Some SVG 1.1 parsing paths do not expose it
		// through the CSS presentation-hint cascade; retain the resource
		// attribute as the fallback while still allowing any winning CSS
		// transform declaration returned by styleProperty to take precedence.
		value, found = n.attrs["gradientTransform"]
		if !found {
			return identity(), false
		}
	}
	resolved, valid := resolveCSSCustomPropertiesWithFallbacks(n, fallbacks, value, 0)
	if !valid {
		return identity(), true
	}
	resolved = strings.TrimSpace(resolved)
	switch strings.ToLower(resolved) {
	case "", "none", "initial", "unset", "revert", "revert-layer":
		return identity(), true
	case "inherit":
		if n.parent == nil {
			return identity(), true
		}
		parent, _ := computedGradientTransform(n.parent, depth+1, fallbacks)
		return parent, true
	default:
		// gradientTransform is an SVG transform-list attribute and accepts
		// SVG comma-wsp syntax such as translate(2 0). CSS transform
		// declarations use CSS length/angle syntax; try that grammar first,
		// then retain the SVG transform-list compatibility parser.
		transform, err := parseSVGTransformOrCSS(resolved)
		if err != nil {
			// transform is non-inherited; invalid winning declarations compute
			// to unset, which is the identity transform.
			return identity(), true
		}
		return transform, true
	}
}


// svgStyleForUseInstanceNode computes a node's inherited style as though the
// referenced subtree were cloned beneath a Use host. Original DOM ancestors
// above styleRoot are intentionally excluded from the inheritance chain.
func svgStyleForUseInstanceNode(n, styleRoot *svgNode, inheritedStyle svgStyle) svgStyle {
	if n == nil || styleRoot == nil { return inheritedStyle }
	chain := make([]*svgNode, 0, 8)
	for current := n; current != nil; current = current.parent {
		chain = append(chain, current)
		if current == styleRoot { break }
	}
	if len(chain) == 0 || chain[len(chain)-1] != styleRoot {
		// A paint server outside the referenced graphics subtree retains its
		// original DOM-inherited style and custom-property environment. Do not
		// attach the consuming Use host's scopes here: those scopes apply only
		// when inherited template stops are explicitly rebound at a derived
		// Gradient host below.
		return inheritedSVGStyleForNode(n)
	}
	style := inheritedStyle
	for i := len(chain)-1; i >= 0; i-- {
		style = styleFor(chain[i], style)
	}
	return style
}


 // gradientTemplateFallbackNodes returns only external Gradient templates
 // reachable through href from the supplied subtree. Passing the full document
 // ID map here would also reparse unrelated paint servers in a Use instance.
 func gradientTemplateFallbackNodes(root *svgNode, ids map[string]*svgNode, inherited []cssCustomPropertyScope) map[string]*svgNode {
	inside := make(map[*svgNode]bool)
	var markSubtree func(*svgNode)
	markSubtree = func(n *svgNode) {
		if n == nil || inside[n] { return }
		inside[n] = true
		for _, child := range n.children { markSubtree(child) }
	}
	markSubtree(root)

	fallbacks := make(map[string]*svgNode)
	visited := make(map[*svgNode]bool)
	var visitGradient func(*svgNode)
	visitGradient = func(n *svgNode) {
		if n == nil || visited[n] { return }
		visited[n] = true
		href, ok := n.attrs["href"]
		if !ok { href = n.attrs["xlink:href"] }
		id := svgNodeLocalFragmentReference(n, href)
		if id == "" { return }
		template := ids[id]
		if template == nil || (template.name != "linearGradient" && template.name != "radialGradient") { return }
		if !inside[template] { fallbacks[id] = template }
		visitGradient(template)
	}
	var addExternalReference func(*svgNode, string)
	addExternalReference = func(node *svgNode, raw string) {
		// SVG2 paint-server values may append a fallback paint after url(),
		// e.g. url(#paint) blue. Keep the URL target for dependency discovery,
		// but classify it using the referring node's XML Base and document URI.
		resolved, valid := resolveCSSCustomPropertiesWithFallbacks(node, inherited, raw, 0)
		if !valid { return }
		raw = strings.TrimSpace(resolved)
		if _, _, validPaint := parseSVGPaintReference(raw, color.Black); !validPaint { return }
		id := svgNodeCSSURLPaintReference(node, raw)
		if id == "" { return }
		target := ids[id]
		if target == nil || (target.name != "linearGradient" && target.name != "radialGradient") || inside[target] { return }
		fallbacks[id] = target
		visitGradient(target)
	}
	var walk func(*svgNode)
	walk = func(n *svgNode) {
		if n == nil { return }
		if n.name == "linearGradient" || n.name == "radialGradient" { visitGradient(n) }
		for _, property := range []string{"fill", "stroke"} {
			if value, ok := styleProperty(n, property); ok { addExternalReference(n, value) }
		}
		for _, child := range n.children { walk(child) }
	}
	walk(root)
	return fallbacks
}

func parseGradients(root *svgNode) map[string]*svgGradient {
	return parseGradientsWithViewport(root, 0, 0)
}

// parseGradientsWithViewport resolves userSpaceOnUse percentage lengths against
// the SVG viewport in user units. Object-bounding-box percentages remain
// normalized fractions and are deliberately independent of viewport size.
func parseGradientsWithViewport(root *svgNode, viewportWidth, viewportHeight float64) map[string]*svgGradient {
	return parseGradientsWithViewportAndFallback(root, viewportWidth, viewportHeight, nil)
}

// parseGradientsWithViewportAndFallback resolves local definitions with access
// to definitions outside the subtree. Local IDs shadow fallback IDs, allowing
// nested gradients to inherit href templates declared by an enclosing SVG.
func parseGradientsWithViewportAndFallback(root *svgNode, viewportWidth, viewportHeight float64, fallback map[string]*svgNode) map[string]*svgGradient {
	return parseGradientsWithViewportAndFallbackAndIDs(root, viewportWidth, viewportHeight, fallback, nil)
}

// parseGradientsWithViewportAndIDs resolves local definitions against the
// final document ID map, so a later element with a duplicate ID shadows an
// earlier Gradient even when that ID is used as an href template.
func parseGradientsWithViewportAndIDs(root *svgNode, viewportWidth, viewportHeight float64, ids map[string]*svgNode) map[string]*svgGradient {
	return parseGradientsWithViewportAndFallbackAndIDs(root, viewportWidth, viewportHeight, nil, ids)
}

func parseGradientsWithViewportAndFallbackAndIDs(root *svgNode, viewportWidth, viewportHeight float64, fallback map[string]*svgNode, ids map[string]*svgNode) map[string]*svgGradient {
	return parseGradientsWithViewportAndFallbackAndIDsAndStyle(root, viewportWidth, viewportHeight, fallback, ids, nil, svgStyle{})
}

// parseGradientsWithViewportAndFallbackAndIDsAndStyle resolves paint servers
// in a referenced Use subtree. styleRoot is the original referenced element;
// inheritedStyle is the computed Use-host style that becomes its shadow-tree
// parent. The root-to-gradient path is recomputed for each Use instance.
func parseGradientsWithViewportAndFallbackAndIDsAndStyle(root *svgNode, viewportWidth, viewportHeight float64, fallback map[string]*svgNode, ids map[string]*svgNode, styleRoot *svgNode, inheritedStyle svgStyle) map[string]*svgGradient {
	nodes:=make(map[string]*svgNode, len(fallback))
	localIDs:=make(map[string]bool)
	for id, node := range fallback {
		if node != nil && (node.name=="linearGradient" || node.name=="radialGradient") {
			nodes[id]=node
			// In a Use instance, externally defined resources referenced by
			// that shadow tree must also be resolved in its viewport context.
			if styleRoot != nil { localIDs[id]=true }
		}
	}
	var collect func(*svgNode)
	collect=func(n *svgNode) {
		if (n.name=="linearGradient"||n.name=="radialGradient") && n.attrs["id"]!="" &&
			(ids == nil || ids[n.attrs["id"]] == n) {
			nodes[n.attrs["id"]]=n
			localIDs[n.attrs["id"]]=true
		}
		for _,child:=range n.children { collect(child) }
	}
	collect(root)

	resolved:=make(map[string]*svgGradient,len(nodes))
	visiting:=make(map[string]bool)
	var resolve func(string, int) *svgGradient
	resolve=func(id string, depth int) *svgGradient {
		if depth>=maxSVGReferenceDepth { return nil }
		if g,ok:=resolved[id];ok { return g }
		n:=nodes[id]
		if n==nil || visiting[id] { return nil }
		visiting[id]=true
		defer delete(visiting,id)

		var parent *svgGradient
		href, hasHref := n.attrs["href"]
		if !hasHref {
			href = n.attrs["xlink:href"]
		}
		parentID:=svgNodeLocalFragmentReference(n, href)
		if parentID!="" && parentID!=href {
			// href resolution follows the document's final ID map, not merely
			// the subset of Gradient nodes collected for this paint-server pass.
			// A later non-Gradient element can shadow an earlier Gradient ID;
			// treating that missing template as "no inherited attributes" would
			// leave an empty Gradient that suppresses the paint fallback.
			if ids != nil {
				if target := ids[parentID]; target != nil && target.name != "linearGradient" && target.name != "radialGradient" {
					return nil
				}
			}
			parent=resolve(parentID,depth+1)
			if nodes[parentID]!=nil && parent==nil { return nil }
		}

		kind:=n.name
		if kind=="" && parent!=nil { kind=parent.kind }
		g:=&svgGradient{ id:id,kind:kind,x1:0,y1:0,x2:1,y2:0,cx:.5,cy:.5,r:.5,fx:.5,fy:.5,fr:0,units:"objectBoundingBox",spread:"pad",colorInterpolation:computedSVGColorInterpolation(n),transform:identity(), coordinateValues: map[string]string{"x1":"0%","y1":"0%","x2":"100%","y2":"0%","cx":"50%","cy":"50%","r":"50%","fx":"50%","fy":"50%","fr":"0"} }
		if parent!=nil {
			g.inheritanceDepth=parent.inheritanceDepth+1
			if g.inheritanceDepth>=maxSVGReferenceDepth { return nil }
			// Cross-type templates share gradientUnits, gradientTransform,
			// spreadMethod and stop content. Coordinate attributes are copied
			// only when they belong to the referencing gradient's own type.
			g.units,g.spread,g.transform=parent.units,parent.spread,parent.transform
			g.stops=append([]gradientStop(nil),parent.stops...)
			g.stopNodes=append([]*svgNode(nil),parent.stopNodes...)
			g.stopSourceRoot=parent.stopSourceRoot
			// Keep this gradient kind's own default coordinate tokens for cross-type templates.
			// Same-type inheritance below selectively replaces only its coordinate family.
			if n.name=="linearGradient" && parent.kind=="linearGradient" {
				g.x1,g.y1,g.x2,g.y2=parent.x1,parent.y1,parent.x2,parent.y2
				for _, key := range []string{"x1","y1","x2","y2"} {
					if value,ok:=parent.coordinateValues[key];ok { g.coordinateValues[key]=value }
				}
			} else if n.name=="radialGradient" && parent.kind=="radialGradient" {
				g.cx,g.cy,g.r,g.fx,g.fy,g.fr=parent.cx,parent.cy,parent.r,parent.fx,parent.fy,parent.fr
				for _, key := range []string{"cx","cy","r","fx","fy","fr"} {
					if value,ok:=parent.coordinateValues[key];ok { g.coordinateValues[key]=value }
				}
			}
		}
		if n.name=="linearGradient"||n.name=="radialGradient" { g.kind=n.name }
		if v,ok:=n.attrs["gradientUnits"];ok { g.units=gradientUnitsValue(v) }
		if v,ok:=n.attrs["spreadMethod"];ok { g.spread=gradientSpreadMethodValue(v) }
		// The CSS transform property maps to gradientTransform on SVG
		// gradient elements. Resolve it after href-template defaults have been
		// copied so an absent local value inherits the template, while any
		// winning local declaration (including invalid var()) overrides it.
		gradientStyle := inheritedSVGStyleForNode(n)
		if styleRoot != nil {
			gradientStyle = svgStyleForUseInstanceNode(n, styleRoot, inheritedStyle)
		}
		if transform, specified := computedGradientTransform(n, 0, gradientStyle.customPropertyFallback); specified {
			g.transform = transform
		}
		for key,target:=range map[string]*float64{"x1":&g.x1,"y1":&g.y1,"x2":&g.x2,"y2":&g.y2,"cx":&g.cx,"cy":&g.cy,"r":&g.r,"fx":&g.fx,"fy":&g.fy,"fr":&g.fr} {
			if v,ok:=n.attrs[key];ok {
				// Keep the inherited/default token when the local coordinate is invalid,
				// including for the later viewport percentage resolution pass.
				if value := parseGradientLength(v, math.NaN(), g.units, gradientStyle.fontSize, gradientStyle.xHeight); finiteMatrixValue(value) {
					*target = value
					g.coordinateValues[key] = trimGradientSVGWhitespace(v)
				}
			}
		}
		if _,ok:=n.attrs["cx"];ok { if _,hasFX:=n.attrs["fx"];!hasFX {g.fx=g.cx;g.coordinateValues["fx"]=g.coordinateValues["cx"]} }
		if _,ok:=n.attrs["cy"];ok { if _,hasFY:=n.attrs["fy"];!hasFY {g.fy=g.cy;g.coordinateValues["fy"]=g.coordinateValues["cy"]} }
		hasOwnStops:=false
		hasNonDescriptiveChild:=false
		for _,child:=range n.children {
			switch child.name {
			case "title", "desc", "metadata":
				// Descriptive children do not suppress template content.
			case "stop":
				hasOwnStops=true
			default:
				hasNonDescriptiveChild=true
			}
		}
		if hasNonDescriptiveChild && !hasOwnStops {
			g.stops=nil
			g.stopNodes=nil
			g.stopSourceRoot=nil
		}
		if hasOwnStops {
			g.stopNodes=nil
			g.stopSourceRoot=n
			for _,child:=range n.children {
				if child.name=="stop" { g.stopNodes=append(g.stopNodes,child) }
			}
		}
		if len(g.stopNodes)>0 {
			// SVG 2 represents inherited paint-server children as a shadow tree
			// hosted by the referencing gradient. Recompute stop styles in that
			// host context instead of reusing colors computed on the template.
			gradientStyle := inheritedSVGStyleForNode(n)
			if styleRoot != nil {
				gradientStyle = svgStyleForUseInstanceNode(n, styleRoot, inheritedStyle)
			}
			fallbacks := append([]cssCustomPropertyScope(nil), gradientStyle.customPropertyFallback...)
			if g.stopSourceRoot != nil && g.stopSourceRoot != n {
				fallbacks = append([]cssCustomPropertyScope{{host:n, targetRoot:g.stopSourceRoot}}, fallbacks...)
				gradientStyle.customPropertyFallback = fallbacks
			}
			g.stops=nil
			for _,child:=range g.stopNodes {
				offset:=parseGradientOffset(child.attrs["offset"])
				if len(g.stops)>0 && offset<g.stops[len(g.stops)-1].offset {offset=g.stops[len(g.stops)-1].offset}
				stopStyle := styleFor(child, gradientStyle)
				stopColor := computedGradientStopColor(child, stopStyle.currentColor, fallbacks)
				c := color.NRGBAModel.Convert(stopColor).(color.NRGBA)
				opacity := computedGradientStopOpacity(child, fallbacks)
				opacity = math.Max(0, math.Min(1, opacity))
				rgba := [4]float64{float64(c.R)/255, float64(c.G)/255, float64(c.B)/255, float64(c.A)/255}
				// stopStyle already represents the stop's computed style in the
				// derived Gradient's Use-instance shadow tree. Re-walking child.parent
				// here would follow the template's original DOM ancestry and can lose
				// the Use host's inherited color (notably currentColor). Use the
				// computed currentColor from that same instance style for the precise
				// stop-color path as well.
				currentRGBA, ok := gradientNodeColorRGBA(child, 0, fallbacks)
				if !ok {
					currentColor := color.NRGBAModel.Convert(stopStyle.currentColor).(color.NRGBA)
					currentRGBA = [4]float64{
						float64(currentColor.R) / 255,
						float64(currentColor.G) / 255,
						float64(currentColor.B) / 255,
						float64(currentColor.A) / 255,
					}
				}
				if precise, ok := computedGradientStopRGBA(child, currentRGBA, fallbacks); ok { rgba = precise }
				rgba[3] *= opacity
				c.A = uint8(math.Round(rgba[3] * 255))
				g.stops=append(g.stops,gradientStop{offset:offset,col:c,rgba:rgba})
			}
		}
		resolved[id]=g
		return g
	}
	for id:=range nodes { resolve(id,0) }
	if viewportWidth > 0 && viewportHeight > 0 {
		diagonal := math.Hypot(viewportWidth, viewportHeight) / math.Sqrt2
		for _, g := range resolved {
			if g == nil || g.units != "userSpaceOnUse" { continue }
			if g.kind == "linearGradient" {
				for key, target := range map[string]*float64{"x1":&g.x1,"x2":&g.x2} {
					if value,ok:=parseGradientPercentageValue(g.coordinateValues[key]); ok { *target=value*viewportWidth }
				}
				for key, target := range map[string]*float64{"y1":&g.y1,"y2":&g.y2} {
					if value,ok:=parseGradientPercentageValue(g.coordinateValues[key]); ok { *target=value*viewportHeight }
				}
			} else if g.kind == "radialGradient" {
				for key, target := range map[string]*float64{"cx":&g.cx,"fx":&g.fx} {
					if value,ok:=parseGradientPercentageValue(g.coordinateValues[key]); ok { *target=value*viewportWidth }
				}
				for key, target := range map[string]*float64{"cy":&g.cy,"fy":&g.fy} {
					if value,ok:=parseGradientPercentageValue(g.coordinateValues[key]); ok { *target=value*viewportHeight }
				}
				for key, target := range map[string]*float64{"r":&g.r,"fr":&g.fr} {
					if value,ok:=parseGradientPercentageValue(g.coordinateValues[key]); ok { *target=value*diagonal }
				}
			}
		}
	}
	localResolved:=make(map[string]*svgGradient,len(localIDs))
	for id:=range localIDs {
		if gradient:=resolved[id]; gradient!=nil { localResolved[id]=gradient }
	}
	return localResolved
}
func (g *svgGradient) sample(x, y float64, bounds image.Rectangle, m matrix) color.Color {
	return g.sampleWithBounds(x, y, floatBounds{minX: float64(bounds.Min.X), minY: float64(bounds.Min.Y), maxX: float64(bounds.Max.X), maxY: float64(bounds.Max.Y), valid: true}, m)
}

func (g *svgGradient) sampleWithBounds(x, y float64, bounds floatBounds, m matrix) color.Color {
	if g==nil{return nil}
	if len(g.stops)==0{return nil}
	if g.kind=="radialGradient" {
		effectiveFR := g.fr
		if g.svg11FocalPointRelocation { effectiveFR = 0 }
		if g.r < 0 || effectiveFR < 0 { return nil }
		// SVG defines a zero-radius radial gradient as the final stop color
		// when the focal circle is also zero; a larger focal circle contains
		// the end circle and therefore produces no gradient.
		if g.r == 0 {
			if effectiveFR > 0 { return nil }
			return gradientColorFromRGBA(gradientStopRGBA(g.stops[len(g.stops)-1]))
		}
	}
	// A zero-length linear gradient is also a solid final-stop paint.
	// Resolve it before matrix inversion: no coordinate mapping is needed.
	if g.kind!="radialGradient" && g.x1==g.x2 && g.y1==g.y2 {
		return gradientColorFromRGBA(gradientStopRGBA(g.stops[len(g.stops)-1]))
	}
	base:=m
	if g.units=="objectBoundingBox" {
		w, h := bounds.width(), bounds.height()
		if !bounds.usable() { return nil }
		base = m.mul(matrix{a: w, d: h, e: bounds.minX, f: bounds.minY})
	} else if g.units!="userSpaceOnUse" {return nil}
	if !base.finite() { return nil }
	base=base.mul(g.transform)
	if !base.finite() { return nil }
	inv,ok:=base.inverse();if !ok{return nil}
	lx,ly:=inv.point(x,y)
	if !finiteMatrixValue(lx)||!finiteMatrixValue(ly){return nil}
	x1,y1,x2,y2:=g.x1,g.y1,g.x2,g.y2
	if g.units=="objectBoundingBox" { // percentages and unit coordinates share the normalized box.
	} 
	t:=0.0
	if g.kind=="radialGradient" {
		// SVG 2 preserves the SVG 1.1 weighted-average result for repeat
		// when a zero-radius focal point lies exactly on the end circle.
		// Samples in the outward half-plane have a degenerate zero-length
		// repeating interval; they use the offset-weighted stop average.
		fx, fy, fr := g.fx, g.fy, g.fr
		if g.svg11FocalPointRelocation {
			fx, fy = relocateSVG11RadialFocalPoint(g.cx, g.cy, fx, fy, g.r)
			fr = 0
		}
		if g.spread == "repeat" && fr == 0 && g.r > 0 &&
			math.Abs(math.Hypot(fx-g.cx, fy-g.cy)-g.r) <= 8*(math.Nextafter(1, 2)-1)*math.Max(g.r, math.Hypot(fx-g.cx, fy-g.cy)) &&
			((lx-fx)*(fx-g.cx)+(ly-fy)*(fy-g.cy)) > 0 {
			return radialGradientRepeatBoundaryAverage(g.stops)
		}
		parameter, ok := radialGradientFocalCircleParameter(lx, ly, g.cx, g.cy, fx, fy, g.r, fr)
		if !ok {
			return nil
		}
		t = parameter
	} else {
		t = linearGradientParameter(lx, ly, x1, y1, x2, y2)
	}
	switch g.spread {case "repeat":t=t-math.Floor(t);case "reflect":q:=math.Mod(t,2);if q<0{q+=2};if q>1{t=2-q}else{t=q};default:if t<0{t=0};if t>1{t=1}}
	if t < g.stops[0].offset {
		return gradientColorFromRGBA(gradientStopRGBA(g.stops[0]))
	}
	for i := 1; i < len(g.stops); i++ {
		a, b := g.stops[i-1], g.stops[i]
		// A stop at an exact offset owns that boundary. Continue across
		// equal-offset stops so the last stop in the group wins, as SVG
		// specifies for hard transitions.
		if t >= b.offset {
			continue
		}
		span := b.offset - a.offset
		u := 0.0
		if span > 0 {
			u = (t - a.offset) / span
		}
		return interpolateGradientStops(a, b, u, g.colorInterpolation)
	}
	return gradientColorFromRGBA(gradientStopRGBA(g.stops[len(g.stops)-1]))
}

 

// relocateSVG11RadialFocalPoint applies SVG 1.1 Second Edition §13.2.3:
// a focal point outside the end circle is moved to the circle along the
// ray from the center through the authored focal point.
func relocateSVG11RadialFocalPoint(cx, cy, fx, fy, r float64) (float64, float64) {
	if !finiteMatrixValue(cx) || !finiteMatrixValue(cy) ||
		!finiteMatrixValue(fx) || !finiteMatrixValue(fy) ||
		!finiteMatrixValue(r) || r < 0 {
		return fx, fy
	}
	dx, dy := fx-cx, fy-cy
	distance := math.Hypot(dx, dy)
	if distance <= r || distance == 0 {
		return fx, fy
	}
	scale := r / distance
	return cx + dx*scale, cy + dy*scale
}

// radialGradientFocalPointOnEndCircle reports the SVG 2 degenerate case
// where the zero-radius focal point lies on the perimeter of the end circle.
func radialGradientFocalPointOnEndCircle(g *svgGradient) bool {
	if g == nil || g.fr != 0 || g.r <= 0 ||
		!finiteMatrixValue(g.cx) || !finiteMatrixValue(g.cy) ||
		!finiteMatrixValue(g.fx) || !finiteMatrixValue(g.fy) {
		return false
	}
	distance := math.Hypot(g.fx-g.cx, g.fy-g.cy)
	scale := math.Max(distance, g.r)
	tolerance := 8 * (math.Nextafter(1, 2) - 1) * scale
	return finiteMatrixValue(distance) && math.Abs(distance-g.r) <= tolerance
}

// radialGradientRepeatBoundaryAverage integrates the piecewise-linear stop
// ramp over its offset domain. The result is the offset-weighted average
// required for the degenerate repeat interval at a boundary focal point.
func radialGradientRepeatBoundaryAverage(stops []gradientStop) color.NRGBA64 {
	if len(stops) == 0 { return color.NRGBA64{} }
	if len(stops) == 1 { return gradientColorFromRGBA(gradientStopRGBA(stops[0])) }
	var sums [4]float64
	total := 0.0
	for i := 1; i < len(stops); i++ {
		left, right := gradientStopRGBA(stops[i-1]), gradientStopRGBA(stops[i])
		span := stops[i].offset - stops[i-1].offset
		if span <= 0 { continue }
		weight := span * 0.5
		for channel := range sums { sums[channel] += (left[channel] + right[channel]) * weight }
		total += span
	}
	if total == 0 { return gradientColorFromRGBA(gradientStopRGBA(stops[len(stops)-1])) }
	for channel := range sums { sums[channel] /= total }
	return gradientColorFromRGBA(sums)
}

// radialGradientFocalCircleParameter returns the interpolation parameter for
// the family of circles between the focal circle (fx, fy, fr) and the outer
// circle (cx, cy, r). A point on the focal circle has t=0; a point on the
// outer circle has t=1. The coefficients are normalized before solving so
// large finite SVG coordinates cannot overflow the quadratic.
func radialGradientFocalCircleParameter(x, y, cx, cy, fx, fy, r, fr float64) (float64, bool) {
	if !finiteMatrixValue(x) || !finiteMatrixValue(y) ||
		!finiteMatrixValue(cx) || !finiteMatrixValue(cy) ||
		!finiteMatrixValue(fx) || !finiteMatrixValue(fy) ||
		!finiteMatrixValue(r) || !finiteMatrixValue(fr) {
		return 0, false
	}
	if r < 0 || fr < 0 {
		return 0, false
	}
	qx, qy := x-fx, y-fy
	vx, vy := cx-fx, cy-fy
	if !finiteMatrixValue(qx) || !finiteMatrixValue(qy) ||
		!finiteMatrixValue(vx) || !finiteMatrixValue(vy) {
		return 0, false
	}
	scale := math.Max(math.Max(math.Abs(qx), math.Abs(qy)),
		math.Max(math.Max(math.Abs(vx), math.Abs(vy)), math.Max(r, fr)))
	if scale == 0 {
		return 0, true
	}
	// If the focal circle fully contains the end circle, SVG 2 requires
	// the paint server to produce no gradient at all.
	centerDistance := math.Hypot(vx, vy)
	if fr >= r && centerDistance <= fr-r {
		return 0, false
	}
	qx, qy, vx, vy = qx/scale, qy/scale, vx/scale, vy/scale
	startRadius, radiusDelta := fr/scale, (r-fr)/scale
	a := math.FMA(vx, vx, math.FMA(vy, vy, -radiusDelta*radiusDelta))
	b := -2 * (math.FMA(qx, vx, math.FMA(qy, vy, startRadius*radiusDelta)))
	c := math.FMA(qx, qx, math.FMA(qy, qy, -startRadius*startRadius))
	if !finiteMatrixValue(a) || !finiteMatrixValue(b) || !finiteMatrixValue(c) {
		return 0, false
	}
	// Samples inside the focal circle belong to the start of the radial
	// ramp. Resolve this before the quadratic discriminant: at the exact
	// focal center the valid root is repeated and floating-point rounding
	// can otherwise make its zero discriminant slightly negative.
	if c <= 0 {
		return 0, true
	}
	if a == 0 {
		if b == 0 {
			if c <= 0 {
				return 0, true
			}
			return 0, false
		}
		t := -c / b
		if !finiteMatrixValue(t) {
			return 0, false
		}
		if t < 0 {
			if c <= 0 {
				return 0, true
			}
			return 0, false
		}
		return t, true
	}
	disc := math.FMA(b, b, -4*a*c)
	if disc < 0 || !finiteMatrixValue(disc) {
		return 0, false
	}
	sqrtDisc := math.Sqrt(disc)
	q := -0.5 * (b + math.Copysign(sqrtDisc, b))
	var first, second float64
	if q == 0 {
		first = -b / (2 * a)
		second = first
	} else {
		first, second = q/a, c/q
	}
	t := math.Max(first, second)
	if !finiteMatrixValue(t) {
		return 0, false
	}
	if t < 0 {
		if c <= 0 {
			return 0, true
		}
		return 0, false
	}
	return t, true
}

// radialGradientRayHit returns the larger positive intersection of the
// focal-to-sample ray with the radial gradient circle. Normalization keeps
// coefficient and discriminant calculations bounded for extreme coordinates.
func radialGradientRayHit(dx, dy, fcx, fcy, radius float64) (float64, bool) {
	if !finiteMatrixValue(dx) || !finiteMatrixValue(dy) ||
		!finiteMatrixValue(fcx) || !finiteMatrixValue(fcy) ||
		!finiteMatrixValue(radius) || radius <= 0 {
		return 0, false
	}
	scale := math.Max(math.Max(math.Abs(dx), math.Abs(dy)),
		math.Max(math.Max(math.Abs(fcx), math.Abs(fcy)), radius))
	if scale == 0 || !finiteMatrixValue(scale) {
		return 0, false
	}
	dx, dy, fcx, fcy, radius = dx/scale, dy/scale, fcx/scale, fcy/scale, radius/scale
	a := math.FMA(dx, dx, dy*dy)
	if a == 0 {
		return 0, false
	}
	b := 2 * math.FMA(dx, fcx, dy*fcy)
	c := math.FMA(fcx, fcx, math.FMA(fcy, fcy, -radius*radius))
	disc := math.FMA(b, b, -4*a*c)
	if disc < 0 || !finiteMatrixValue(disc) {
		return 0, false
	}
	sqrtDisc := math.Sqrt(disc)
	q := -0.5 * (b + math.Copysign(sqrtDisc, b))
	var first, second float64
	if q == 0 {
		first = -b / (2 * a)
		second = first
	} else {
		first, second = q/a, c/q
	}
	hit := math.Max(first, second)
	if hit <= 0 || !finiteMatrixValue(hit) {
		return 0, false
	}
	return hit, true
}

func lerp8(a,b uint8,t float64) uint8 {v:=float64(a)+(float64(b)-float64(a))*t;return uint8(math.Max(0,math.Min(255,math.Round(v))))}

func (m matrix) inverse() (matrix, bool) {
	if !m.finite() {
		return matrix{}, false
	}
	// Scale each output row independently. A single global scale loses
	// representable anisotropic terms such as diag(1e308, 1e-308).
	row1 := math.Max(math.Abs(m.a), math.Abs(m.c))
	row2 := math.Max(math.Abs(m.b), math.Abs(m.d))
	if row1 == 0 || row2 == 0 || !finiteMatrixValue(row1) || !finiteMatrixValue(row2) {
		return matrix{}, false
	}
	a, c := m.a/row1, m.c/row1
	b, d := m.b/row2, m.d/row2
	det := math.FMA(a, d, -c*b)
	if det == 0 || !finiteMatrixValue(det) {
		return matrix{}, false
	}
	// Divide in stages so row-scale products cannot overflow or underflow.
	ia, ic := (d/det)/row1, (-c/det)/row2
	ib, id := (-b/det)/row1, (a/det)/row2
	result := matrix{
		a: ia, b: ib, c: ic, d: id,
		e: -math.FMA(ia, m.e, ic*m.f),
		f: -math.FMA(ib, m.e, id*m.f),
	}
	if !result.finite() {
		return matrix{}, false
	}
	return result, true
}

func fillFloatSubpathsGradient(dst *image.RGBA, paths [][]pathPoint, g *svgGradient, bounds floatBounds, m matrix, opacity float64, rule string) {
	if g == nil || len(paths) == 0 {
		return
	}
	rasterizeFloatPaint(dst, paths, rule, func(x, y float64) color.Color {
		return withOpacity(g.sampleWithBounds(x, y, bounds, m), opacity)
	})
}

// parseCSSURLFunction tokenizes one CSS url() function. It decodes CSS escapes,
// distinguishes quoted strings from unquoted URL tokens, and returns any value
// following the closing parenthesis (used by SVG2 paint fallbacks).
func parseCSSURLFunction(raw string) (target, rest string, ok bool) {
	value := strings.Trim(raw, " \t\n\r\f")
	if len(value) < 5 || !strings.EqualFold(value[:4], "url(") {
		return "", "", false
	}
	i := 4
	skipSpace := func() {
		for i < len(value) && isCSSURLWhitespace(value[i]) {
			i++
		}
	}
	skipSpace()
	var decoded strings.Builder
	if i >= len(value) {
		return "", "", false
	}
	if value[i] == '\'' || value[i] == '"' {
		quote := value[i]
		i++
		closed := false
		for i < len(value) {
			if value[i] == quote {
				i++
				closed = true
				break
			}
			if value[i] == '\\' {
				// CSS strings permit escaped newline continuations. They
				// contribute no character to the decoded URL target.
				if i+1 < len(value) {
					switch value[i+1] {
					case '\n', '\f':
						i += 2
						continue
					case '\r':
						i += 2
						if i < len(value) && value[i] == '\n' {
							i++
						}
						continue
					}
				}
				if !appendCSSURLEscape(value, &i, &decoded) {
					return "", "", false
				}
				continue
			}
			if value[i] == '\n' || value[i] == '\r' || value[i] == '\f' {
				return "", "", false
			}
			r, size := utf8.DecodeRuneInString(value[i:])
			if r == utf8.RuneError && size == 1 {
				return "", "", false
			}
			decoded.WriteRune(r)
			i += size
		}
		if !closed {
			return "", "", false
		}
		skipSpace()
		if i >= len(value) || value[i] != ')' {
			return "", "", false
		}
	} else {
		spaceSeen := false
		for i < len(value) && value[i] != ')' {
			if value[i] == '\\' {
				if spaceSeen {
					return "", "", false
				}
				if !appendCSSURLEscape(value, &i, &decoded) {
					return "", "", false
				}
				continue
			}
			if isCSSURLWhitespace(value[i]) {
				spaceSeen = true
				i++
				continue
			}
			if spaceSeen || value[i] == '\'' || value[i] == '"' || value[i] == '(' {
				return "", "", false
			}
			r, size := utf8.DecodeRuneInString(value[i:])
			if r == utf8.RuneError && size == 1 {
				return "", "", false
			}
			decoded.WriteRune(r)
			i += size
		}
		if i >= len(value) || value[i] != ')' {
			return "", "", false
		}
	}
	return decoded.String(), strings.Trim(value[i+1:], " \t\n\r\f"), true
}

func isCSSURLWhitespace(value byte) bool {
	return value == ' ' || value == '\t' || value == '\n' || value == '\r' || value == '\f'
}

// appendCSSURLEscape decodes one CSS escape at *index, which must point at a
// backslash. Hex escapes consume at most six digits and one optional whitespace.
func appendCSSURLEscape(raw string, index *int, dst *strings.Builder) bool {
	i := *index + 1
	if i >= len(raw) || raw[i] == '\n' || raw[i] == '\r' || raw[i] == '\f' {
		return false
	}
	isHex := func(b byte) bool {
		return b >= '0' && b <= '9' || b >= 'a' && b <= 'f' || b >= 'A' && b <= 'F'
	}
	if isHex(raw[i]) {
		start := i
		for i < len(raw) && i-start < 6 && isHex(raw[i]) {
			i++
		}
		code, err := strconv.ParseUint(raw[start:i], 16, 32)
		if err != nil {
			return false
		}
		if i < len(raw) && isCSSURLWhitespace(raw[i]) {
			// CSS consumes CRLF as one newline token after a hex escape.
			if raw[i] == '\r' && i+1 < len(raw) && raw[i+1] == '\n' {
				i += 2
			} else {
				i++
			}
		}
		// Validate the parsed code point before converting it to rune.
		// Go's UTF-8 encoder replaces surrogate and out-of-range values with
		// U+FFFD; accepting that replacement here could alias a real fragment
		// identifier instead of rejecting the malformed CSS escape.
		if code == 0 || code > utf8.MaxRune || code >= 0xD800 && code <= 0xDFFF {
			return false
		}
		dst.WriteRune(rune(code))
		*index = i
		return true
	}
	r, size := utf8.DecodeRuneInString(raw[i:])
	if r == utf8.RuneError && size == 1 {
		return false
	}
	dst.WriteRune(r)
	*index = i + size
	return true
}

// decodeSVGFragmentIdentifier applies URI percent-decoding after CSS url()
// tokenization. PathUnescape is intentional: unlike QueryUnescape it preserves
// literal plus signs, which are valid fragment identifier characters.
func decodeSVGFragmentIdentifier(raw string) (string, bool) {
	decoded, err := url.PathUnescape(raw)
	if err != nil || decoded == "" || !utf8.ValidString(decoded) {
		return "", false
	}
	return decoded, true
}

// parseSVGLocalFragmentReference parses a same-document URI reference
// attribute (such as href or xlink:href). It intentionally does not accept
// CSS url() syntax or external document URLs.
func parseSVGLocalFragmentReference(raw string) string {
	value := trimGradientSVGWhitespace(raw)

	if len(value) < 2 || value[0] != '#' {
		return ""
	}
	decoded, valid := decodeSVGFragmentIdentifier(value[1:])
	if !valid {
		return ""
	}
	return decoded
}

func parseGradientReference(raw string) string {
	target, rest, ok := parseCSSURLFunction(raw)
	if !ok || rest != "" {
		return ""
	}
	if !strings.HasPrefix(target, "#") || len(target) == 1 {
		return ""
	}
	decoded, valid := decodeSVGFragmentIdentifier(target[1:])
	if !valid {
		return ""
	}
	return decoded
}

