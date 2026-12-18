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
	lightingColor string
	light svgFilterLightSource
}

const maxSVGFilterLightCoordinate = 1e6

func parseSVGFilterLightingNumber(node *svgNode, key string, fallback float64) (float64, error) {
	raw := node.attrs[key]
	if strings.TrimSpace(raw) == "" {
		return fallback, nil
	}
	start := skipSVGWhitespace(raw, 0)
	value, next, err := parseSVGNumberAt(raw, start)
	if err != nil || skipSVGWhitespace(raw, next) != len(raw) {
		return 0, fmt.Errorf("invalid SVG %s %s %q", node.name, key, raw)
	}
	if math.Abs(value) > maxSVGFilterLightCoordinate {
		return 0, fmt.Errorf("SVG %s %s exceeds supported range", node.name, key)
	}
	return value, nil
}

// parseSVGFilterLighting validates the lighting primitive content model and
// numeric attributes before either raster execution or empty-region handling.


func computedSVGFilterFloodColor(node *svgNode) color.Color {
	if node == nil {
		return color.Black
	}
	value, specified := styleProperty(node, "flood-color")
	if !specified {
		return color.Black // flood-color is not inherited.
	}
	value = strings.TrimSpace(value)
	switch strings.ToLower(value) {
	case "initial", "unset":
		return color.Black
	case "inherit":
		return computedSVGFilterFloodColor(node.parent)
	case "currentcolor":
		current := inheritedSVGStyleForNode(node).currentColor
		if current == nil {
			return color.Black
		}
		return current
	default:
		return parseColor(value)
	}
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
	if node == nil {
		return "white"
	}
	value, specified := styleProperty(node, "lighting-color")
	if !specified {
		return "white" // lighting-color is not inherited.
	}
	value = strings.TrimSpace(value)
	switch strings.ToLower(value) {
	case "initial", "unset":
		return "white"
	case "inherit":
		return computedSVGFilterLightingColor(node.parent)
	case "currentcolor":
		current := inheritedSVGStyleForNode(node).currentColor
		if current == nil { current = color.Black }
		resolved := color.NRGBAModel.Convert(current).(color.NRGBA)
		return fmt.Sprintf("#%02x%02x%02x", resolved.R, resolved.G, resolved.B)
	default:
		return value
	}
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
	if result.surfaceScale < 0 { return result, fmt.Errorf("SVG lighting surfaceScale must be non-negative") }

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
	if raw := strings.TrimSpace(primitive.attrs["kernelUnitLength"]); raw != "" {
		x, y, parseErr := parseFilterDeviation(raw)
		if parseErr != nil { return result, fmt.Errorf("invalid SVG lighting kernelUnitLength: %w", parseErr) }
		if x <= 0 || y <= 0 { return result, fmt.Errorf("SVG lighting kernelUnitLength must be positive") }
		result.kernelUnitX, result.kernelUnitY = x, y
	}

	result.lightingColor = strings.TrimSpace(nodeProperty(primitive, "lighting-color"))
	if result.lightingColor == "" { result.lightingColor = "white" }
	if !isSVGFilterLightingColorWideKeyword(result.lightingColor) && !strings.EqualFold(result.lightingColor, "currentColor") && parseColor(result.lightingColor) == nil {
		return result, fmt.Errorf("invalid SVG lighting-color %q", result.lightingColor)
	}

	var light *svgNode
	for _, child := range primitive.children {
		switch child.name {
		case "title", "desc", "metadata", "script":
			// Descriptive content and script elements are inert in this static
			// renderer. In particular, metadata may contain arbitrary nested XML.
		case "feDistantLight", "fePointLight", "feSpotLight":
			if light != nil { return result, fmt.Errorf("SVG lighting primitive must contain exactly one light source") }
			for _, nested := range child.children {
				if !isSVGFilterAnimationChildElement(nested.name) {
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
		result.light.values[key] = value
	}
	if light.name == "feDistantLight" {
		if result.light.values["elevation"] < -90 || result.light.values["elevation"] > 90 {
			return result, fmt.Errorf("SVG feDistantLight elevation must be between -90 and 90")
		}
	} else if light.name == "feSpotLight" {
		exponent := result.light.values["specularExponent"]
		if exponent < 1 || exponent > 128 { return result, fmt.Errorf("SVG feSpotLight specularExponent must be between 1 and 128") }
		if raw := strings.TrimSpace(light.attrs["limitingConeAngle"]); raw != "" {
			angle, parseErr := parseSVGFilterLightingNumber(light, "limitingConeAngle", 0)
			if parseErr != nil { return result, parseErr }
			if angle < 0 || angle > 180 { return result, fmt.Errorf("SVG feSpotLight limitingConeAngle must be between 0 and 180") }
			result.light.values["limitingConeAngle"] = angle
		}
	}
	return result, nil
}
