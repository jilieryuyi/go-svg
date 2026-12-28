package svg2image

import (
	"fmt"
	"image/color"
	"math"
	"strings"
)

type svgFilterLightSource struct {
	kind string
	values map[string]float64
}

type svgFilterLightingParameters struct {
	surfaceScale float64
	diffuseConstant float64
	specularConstant float64
	specularExponent float64
	kernelUnitX float64
	kernelUnitY float64
	kernelUnitXSpecified bool
	kernelUnitYSpecified bool
	lightingColor string
	light svgFilterLightSource
}

const maxSVGFilterLightCoordinate = 1e6

func parseSVGFilterLightingNumber(node *svgNode, key string, fallback float64) (float64, error) {
	raw, specified := node.attrs[key]
	if !specified {
		return fallback, nil
	}
	if strings.TrimSpace(raw) == "" {
		return 0, fmt.Errorf("invalid SVG %s %s %q", node.name, key, raw)
	}
	start := skipSVGWhitespace(raw, 0)
	value, next, err := parseSVGNumberAt(raw, start)
	if err != nil || skipSVGWhitespace(raw, next) != len(raw) {
		return 0, fmt.Errorf("invalid SVG %s %s %q", node.name, key, raw)
	}
	// Distant-light angles are periodic trigonometric inputs, and the
	// feSpotLight focus exponent is a power parameter rather than a spatial
	// coordinate. Point/spot source positions are also unrestricted SVG numbers;
	// their vector math normalizes before subtraction to avoid overflow.
	unboundedNumber := (node.name == "feDistantLight" && (key == "azimuth" || key == "elevation")) ||
		(node.name == "feSpotLight" && (key == "specularExponent" || key == "limitingConeAngle")) ||
		(node.name == "feDiffuseLighting" && key == "diffuseConstant") ||
		(node.name == "feSpecularLighting" && key == "specularConstant") ||
		(node.name == "feDiffuseLighting" || node.name == "feSpecularLighting") && key == "surfaceScale" ||
		(node.name == "fePointLight" || node.name == "feSpotLight") &&
			(key == "x" || key == "y" || key == "z" ||
				key == "pointsAtX" || key == "pointsAtY" || key == "pointsAtZ")
	if !unboundedNumber && math.Abs(value) > maxSVGFilterLightCoordinate {
		return 0, fmt.Errorf("SVG %s %s exceeds supported range", node.name, key)
	}
	return value, nil
}

// parseSVGFilterLightingKernelUnitLength parses the Lighting sampling distances
// under the SVG 1.1 compatibility profile. SVG 1.1 treats zero or negative
// components as an error; Filter Effects Module Level 1 has different
// fallback semantics, which must not be silently mixed into this profile.
func parseSVGFilterLightingKernelUnitLength(raw string) (float64, float64, bool, bool, error) {
	i := skipSVGWhitespace(raw, 0)
	if i == len(raw) {
		return 0, 0, false, false, fmt.Errorf("empty kernelUnitLength")
	}
	x, next, err := parseSVGNumberAt(raw, i)
	if err != nil {
		return 0, 0, false, false, err
	}
	i = next
	separatorStart := i
	i = skipSVGWhitespace(raw, i)
	hasWhitespace := i > separatorStart
	var y float64
	if i == len(raw) {
		y = x
	} else {
		if raw[i] == ',' {
			i++
			i = skipSVGWhitespace(raw, i)
		} else if !hasWhitespace {
			return 0, 0, false, false, fmt.Errorf("invalid kernelUnitLength separator")
		}
		y, next, err = parseSVGNumberAt(raw, i)
		if err != nil {
			return 0, 0, false, false, err
		}
		i = skipSVGWhitespace(raw, next)
		if i != len(raw) {
			return 0, 0, false, false, fmt.Errorf("unexpected kernelUnitLength content")
		}
	}
	if !finiteMatrixValue(x) || !finiteMatrixValue(y) {
		return 0, 0, false, false, fmt.Errorf("kernelUnitLength must contain finite numbers")
	}
	if x <= 0 || y <= 0 {
		return 0, 0, false, false, fmt.Errorf("kernelUnitLength values must be positive under SVG 1.1")
	}
	return x, y, true, true, nil
}

// parseSVGFilterLighting validates the lighting primitive content model and
// numeric attributes before either raster execution or empty-region handling.


// resolveSVGFilterColorProperty preserves author declaration metadata until
// after var() substitution. This is required because a custom-property fallback
// may itself produce revert/revert-layer, which must roll back the original
// declaration's cascade layer rather than being parsed as a literal color.
func resolveSVGFilterColorProperty(node *svgNode, key, initial string) string {
	return resolveSVGFilterColorPropertyWithFilterHost(node, key, initial, false)
}

func resolveSVGFilterColorPropertyWithFilterHost(node *svgNode, key, initial string, allowFilterHost bool) string {
	if node == nil || (!svg11PropertyAppliesTo(node, key) && !(allowFilterHost && node.name == "filter")) {
		return initial
	}
	valid := func(raw string) bool {
		value := strings.TrimSpace(raw)
		switch strings.ToLower(value) {
		case "inherit", "initial", "unset", "revert", "revert-layer", "currentcolor":
			return true
		}
		return strings.Contains(strings.ToLower(value), "var(") || parseColor(value) != nil
	}
	candidates := cssCascadeCandidates(node, key)
	kept := candidates[:0]
	for _, candidate := range candidates {
		if valid(candidate.value) {
			kept = append(kept, candidate)
		}
	}
	if hint, exists := node.attrs[key]; exists &&
		svgPresentationAttributeApplies(node, key) && valid(hint) {
		kept = append(kept, cssCascadeCandidate{value: hint, layer: "\x00presentation", layerRank: -1})
	}
	parentStyle := inheritedSVGStyleForNode(node.parent)
	winner, ok := resolveCSSCascadeCandidates(kept, func(raw string) (string, bool) {
		return resolveCSSCustomPropertiesWithFallbacks(node, parentStyle.customPropertyFallback, raw, 0)
	})
	if !ok {
		return initial
	}
	value := strings.TrimSpace(winner.value)
	switch strings.ToLower(value) {
	case "initial", "unset", "revert":
		return initial
	case "inherit":
		return resolveSVGFilterColorPropertyWithFilterHost(node.parent, key, initial, true)
	case "currentcolor":
		current := inheritedSVGStyleForNode(node).currentColor
		if current == nil {
			current = color.Black
		}
		resolved := color.NRGBAModel.Convert(current).(color.NRGBA)
		return fmt.Sprintf("rgba(%d, %d, %d, %g)", resolved.R, resolved.G, resolved.B, float64(resolved.A)/255)
	default:
		if parseColor(value) == nil {
			// Invalid-at-computed-value declarations become unset; they do
			// not expose a lower-priority author declaration or hint.
			return initial
		}
		return value
	}
}

func computedSVGFilterFloodColor(node *svgNode) color.Color {
	value := resolveSVGFilterColorProperty(node, "flood-color", "black")
	if parsed := parseColor(value); parsed != nil {
		return parsed
	}
	return color.Black
}

func computedSVGFilterFloodOpacity(node *svgNode) (float64, error) {
	if node == nil {
		return 1, nil
	}
	parentStyle := inheritedSVGStyleForNode(node.parent)
	raw, specified := resolveSVGOpacityCascade(node, "flood-opacity", parentStyle)
	if !specified {
		return 1, nil
	}
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "initial", "unset", "revert":
		return 1, nil
	case "inherit":
		return computedSVGFilterFloodOpacity(node.parent)
	}
	value, err := parseFilterAlphaValue(raw, 1)
	if err != nil {
		// An invalid value produced after var() substitution is invalid at
		// computed-value time. CSS treats it as unset; flood-opacity is
		// non-inherited, so its initial value is 1.
		return 1, nil
	}
	// Filter Effects defines the computed flood-opacity as clamped to [0,1].
	return math.Max(0, math.Min(1, value)), nil
}

func isSVGFilterLightingColorWideKeyword(value string) bool {
	switch strings.ToLower(strings.TrimSpace(value)) {
	case "inherit", "initial", "unset":
		return true
	default:
		return false
	}
}

func computedSVGFilterLightingColor(node *svgNode) string {
	return resolveSVGFilterColorProperty(node, "lighting-color", "white")
}

func resolveSVGFilterLightingColor(primitive *svgNode, parameters *svgFilterLightingParameters) error {
	if primitive == nil || parameters == nil {
		return nil
	}
	parameters.lightingColor = computedSVGFilterLightingColor(primitive)
	if parseColor(parameters.lightingColor) == nil {
		return fmt.Errorf("invalid SVG lighting-color %q", parameters.lightingColor)
	}
	return nil
}

func parseSVGFilterLighting(primitive *svgNode) (svgFilterLightingParameters, error) {
	var result svgFilterLightingParameters
	if primitive == nil || (primitive.name != "feDiffuseLighting" && primitive.name != "feSpecularLighting") {
		return result, fmt.Errorf("not an SVG lighting primitive")
	}

	var err error
	result.surfaceScale, err = parseSVGFilterLightingNumber(primitive, "surfaceScale", 1)
	if err != nil { return result, err }

	result.diffuseConstant = 1
	result.specularConstant = 1
	result.specularExponent = 1
	if primitive.name == "feDiffuseLighting" {
		result.diffuseConstant, err = parseSVGFilterLightingNumber(primitive, "diffuseConstant", 1)
		if err != nil { return result, err }
		if result.diffuseConstant < 0 { return result, fmt.Errorf("SVG feDiffuseLighting diffuseConstant must be non-negative") }
	} else {
		result.specularConstant, err = parseSVGFilterLightingNumber(primitive, "specularConstant", 1)
		if err != nil { return result, err }
		if result.specularConstant < 0 { return result, fmt.Errorf("SVG feSpecularLighting specularConstant must be non-negative") }
		result.specularExponent, err = parseSVGFilterLightingNumber(primitive, "specularExponent", 1)
		if err != nil { return result, err }
		if result.specularExponent < 1 || result.specularExponent > 128 {
			return result, fmt.Errorf("SVG feSpecularLighting specularExponent must be between 1 and 128")
		}
	}

	result.kernelUnitX, result.kernelUnitY = 1, 1
	if raw, specified := primitive.attrs["kernelUnitLength"]; specified {
		if strings.TrimSpace(raw) == "" {
			return result, fmt.Errorf("invalid SVG lighting kernelUnitLength %q", raw)
		}
		x, y, xSpecified, ySpecified, parseErr := parseSVGFilterLightingKernelUnitLength(raw)
		if parseErr != nil { return result, fmt.Errorf("invalid SVG lighting kernelUnitLength: %w", parseErr) }
		result.kernelUnitX, result.kernelUnitY = x, y
		result.kernelUnitXSpecified, result.kernelUnitYSpecified = xSpecified, ySpecified
	}

	// A malformed XML presentation attribute is rejected by the strict
	// lighting primitive parser. A valid author CSS declaration still wins
	// over the presentation attribute through the ordinary cascade; CSS-wide
	// keywords and var() are resolved at computed-value time below.
	if raw, specified := primitive.attrs["lighting-color"]; specified {
		value := strings.TrimSpace(raw)
		lower := strings.ToLower(value)
		cssWide := lower == "inherit" || lower == "initial" || lower == "unset" ||
			lower == "revert" || lower == "revert-layer" || lower == "currentcolor"
		if !cssWide && !strings.Contains(lower, "var(") && parseColor(value) == nil {
			return result, fmt.Errorf("invalid SVG lighting-color %q", raw)
		}
	}
	// Resolve the CSS property here as well as at execution time: this
	// preflight runs before an empty filter region can skip lighting validation,
	// and must see the same post-var() computed value as the renderer.
	result.lightingColor = computedSVGFilterLightingColor(primitive)
	if parseColor(result.lightingColor) == nil {
		return result, fmt.Errorf("invalid SVG lighting-color %q", result.lightingColor)
	}

	var light *svgNode
	for _, child := range primitive.children {
		switch child.name {
		case "title", "desc", "metadata":
			// SVG 1.1 permits descriptive elements on the lighting primitive.
			// They are inert here; metadata may contain arbitrary nested XML.
		case "feDistantLight", "fePointLight", "feSpotLight":
			if light != nil { return result, fmt.Errorf("SVG lighting primitive must contain exactly one light source") }
			for _, nested := range child.children {
				// SVG 1.1 light-source content models permit only animate and set.
				// Keep them inert in this static renderer; do not broaden this
				// position to the generic descriptive/script child allowance.
				if nested.name != "animate" && nested.name != "set" {
					return result, fmt.Errorf("SVG light source %s must not contain child %s", child.name, nested.name)
				}
			}
			light = child
		default:
			return result, fmt.Errorf("%w: SVG lighting child %s", ErrUnsupportedElement, child.name)
		}
	}
	if light == nil { return result, fmt.Errorf("SVG lighting primitive requires exactly one light source") }

	result.light = svgFilterLightSource{kind: light.name, values: make(map[string]float64)}
	keys := []string{}
	switch light.name {
	case "feDistantLight":
		keys = []string{"azimuth", "elevation"}
	case "fePointLight":
		keys = []string{"x", "y", "z"}
	case "feSpotLight":
		keys = []string{"x", "y", "z", "pointsAtX", "pointsAtY", "pointsAtZ", "specularExponent"}
	}
	for _, key := range keys {
		fallback := 0.0
		if light.name == "feSpotLight" && key == "specularExponent" { fallback = 1 }
		value, parseErr := parseSVGFilterLightingNumber(light, key, fallback)
		if parseErr != nil { return result, parseErr }
		// feSpotLight/@specularExponent is a spot-beam focus <number>, unlike
		// feSpecularLighting/@specularExponent which is clamped to [1,128].
		// Finite values outside that range remain valid (Filter Effects §11.4).
		result.light.values[key] = value
	}
	if light.name == "feSpotLight" {
		if raw, specified := light.attrs["limitingConeAngle"]; specified {
			if strings.TrimSpace(raw) == "" {
				return result, fmt.Errorf("invalid SVG feSpotLight limitingConeAngle %q", raw)
			}
			angle, parseErr := parseSVGFilterLightingNumber(light, "limitingConeAngle", 0)
			if parseErr != nil { return result, parseErr }
			result.light.values["limitingConeAngle"] = angle
		}
	}
	return result, nil
}
