package svg2image

import (
 "fmt"
 "math"
 "strconv"
 "strings"
)

const maxSVGTransformFunctions = 4096

// parseSVGTransformOrCSS accepts the SVG transform-list grammar as well as the
// two-dimensional CSS transform subset used by SVG 2 presentation properties.
// CSS syntax is attempted first so angle and length units such as deg and px
// are not incorrectly sent to the unitless SVG number parser. The SVG parser
// remains the compatibility path for legacy attribute forms such as
// translate(10 20) and rotate(45).
func parseSVGTransformOrCSS(src string) (matrix, error) {
	if css, err := parseCSSPatternTransform(src); err == nil {
		return css, nil
	}
	return parseTransformList(src)
}

func parseTransformList(src string) (matrix, error) {
	result := identity()
	i := 0
	functionCount := 0
	for i < len(src) {
		spaceStart := i
		for i < len(src) && (src[i] == ' ' || src[i] == '\n' || src[i] == '\r' || src[i] == '\t') { i++ }
		hadWhitespace := i > spaceStart
		if i >= len(src) { break }
		if src[i] == ',' { return matrix{}, fmt.Errorf("unexpected comma in transform list") }
		if i > 0 && !hadWhitespace && !isTransformNameStart(src[i]) {
			return matrix{}, fmt.Errorf("invalid transform separator near %q", src[i:])
		}
		functionCount++
		if functionCount > maxSVGTransformFunctions {
			return matrix{}, ErrDocumentTooComplex
		}
		start := i
		for i < len(src) && isTransformName(src[i]) { i++ }
		if start == i { return matrix{}, fmt.Errorf("invalid transform near %q", src[i:]) }
		name := src[start:i]
		for i < len(src) && (src[i] == ' ' || src[i] == '\n' || src[i] == '\r' || src[i] == '\t') { i++ }
		if i >= len(src) || src[i] != '(' { return matrix{}, fmt.Errorf("transform %s requires parentheses", name) }
		i++
		argStart := i
		for i < len(src) && src[i] != ')' { i++ }
		if i >= len(src) { return matrix{}, fmt.Errorf("unterminated transform %s", name) }
		args, err := transformNumbers(src[argStart:i])
		if err != nil { return matrix{}, fmt.Errorf("%s: %w", name, err) }
		local, err := makeTransform(name, args)
		if err != nil { return matrix{}, err }
		result = result.mul(local)
		if !result.finite() { return matrix{}, fmt.Errorf("transform list produced non-finite matrix") }
		i++
		separatorStart := i
		for i < len(src) && (src[i] == ' ' || src[i] == '\n' || src[i] == '\r' || src[i] == '\t') { i++ }
		hasSpace := i > separatorStart
		if i >= len(src) { break }
		if src[i] == ',' {
			i++
			for i < len(src) && (src[i] == ' ' || src[i] == '\n' || src[i] == '\r' || src[i] == '\t') { i++ }
			if i >= len(src) || src[i] == ',' || !isTransformNameStart(src[i]) {
				return matrix{}, fmt.Errorf("invalid transform comma separator")
			}
			continue
		}
		if !hasSpace || !isTransformNameStart(src[i]) {
			return matrix{}, fmt.Errorf("missing separator between transform functions near %q", src[i:])
		}
	}
	return result, nil
}

func isTransformNameStart(b byte) bool {
	return b >= 'a' && b <= 'z' || b >= 'A' && b <= 'Z'
}

func isTransformName(b byte) bool {
	return isTransformNameStart(b)
}

func transformNumbers(src string) ([]float64, error) {
	var out []float64
	for i := 0; i < len(src); {
		for i < len(src) && (src[i] == ' ' || src[i] == '\n' || src[i] == '\r' || src[i] == '\t') { i++ }
		if i >= len(src) { break }
		if src[i] == ',' { return nil, fmt.Errorf("unexpected comma in number list") }

		start := i
		if src[i] == '+' || src[i] == '-' { i++ }
		digits := 0
		for i < len(src) && src[i] >= '0' && src[i] <= '9' { i++; digits++ }
		if i < len(src) && src[i] == '.' {
			i++
			for i < len(src) && src[i] >= '0' && src[i] <= '9' { i++; digits++ }
		}
		if digits == 0 { return nil, fmt.Errorf("invalid number near %q", src[start:]) }
		if i < len(src) && (src[i] == 'e' || src[i] == 'E') {
			i++
			if i < len(src) && (src[i] == '+' || src[i] == '-') { i++ }
			exponentStart := i
			for i < len(src) && src[i] >= '0' && src[i] <= '9' { i++ }
			if exponentStart == i { return nil, fmt.Errorf("invalid exponent") }
		}
		value, err := strconv.ParseFloat(src[start:i], 64)
		if err != nil || math.IsNaN(value) || math.IsInf(value, 0) { return nil, fmt.Errorf("invalid finite number") }
		if len(out) >= 6 {
			return nil, fmt.Errorf("transform has more than 6 arguments")
		}
		out = append(out, value)

		spaceStart := i
		for i < len(src) && (src[i] == ' ' || src[i] == '\n' || src[i] == '\r' || src[i] == '\t') { i++ }
		hadWhitespace := i > spaceStart
		if i >= len(src) { break }
		if src[i] == ',' {
			i++
			for i < len(src) && (src[i] == ' ' || src[i] == '\n' || src[i] == '\r' || src[i] == '\t') { i++ }
			if i >= len(src) || src[i] == ',' { return nil, fmt.Errorf("invalid comma separator") }
			continue
		}
		if !hadWhitespace && src[i] != '+' && src[i] != '-' {
			return nil, fmt.Errorf("invalid number separator near %q", src[i:])
		}
	}
	return out, nil
}


// sinCosDegrees preserves exact affine coefficients for quarter-turn rotations.
// Trigonometric evaluation of 90/180/270 degrees otherwise leaves tiny residuals
// that contaminate analytically exact transformed bounds.
func sinCosDegrees(degrees float64) (cosine, sine float64) {
	normalized := math.Mod(degrees, 360)
	if math.Mod(normalized, 90) == 0 {
		switch int(normalized / 90) {
		case 0:
			return 1, 0
		case 1:
			return 0, 1
		case 2:
			return -1, 0
		case 3, -1:
			return 0, -1
		}
	}
	radians := normalized * math.Pi / 180
	return math.Cos(radians), math.Sin(radians)
}

func makeTransform(name string,v []float64)(matrix,error){
 need:=func(n int)error{if len(v)!=n{return fmt.Errorf("transform %s expects %d arguments, got %d",name,n,len(v))};return nil}
 switch name{
 case "matrix":
  if err:=need(6);err!=nil{return matrix{},err};return matrix{a:v[0],b:v[1],c:v[2],d:v[3],e:v[4],f:v[5]},nil
 case "translate":
  if len(v)!=1&&len(v)!=2{return matrix{},fmt.Errorf("translate expects one or two arguments")};y:=0.0;if len(v)==2{y=v[1]};return matrix{a:1,d:1,e:v[0],f:y},nil
 case "scale":
  if len(v)!=1&&len(v)!=2{return matrix{},fmt.Errorf("scale expects one or two arguments")};y:=v[0];if len(v)==2{y=v[1]};return matrix{a:v[0],d:y},nil
 case "rotate":
  if len(v)!=1&&len(v)!=3{return matrix{},fmt.Errorf("rotate expects one or three arguments")};c,s:=sinCosDegrees(v[0]);r:=matrix{a:c,b:s,c:-s,d:c};if len(v)==3{return matrix{a:1,d:1,e:v[1],f:v[2]}.mul(r).mul(matrix{a:1,d:1,e:-v[1],f:-v[2]}),nil};return r,nil
 case "skewX":
  if err:=need(1);err!=nil{return matrix{},err};return matrix{a:1,c:math.Tan(math.Mod(v[0],180)*math.Pi/180),d:1},nil
 case "skewY":
  if err:=need(1);err!=nil{return matrix{},err};return matrix{a:1,b:math.Tan(math.Mod(v[0],180)*math.Pi/180),d:1},nil
 default:return matrix{},fmt.Errorf("unsupported transform function %q",name)
 }
}

// parseCSSPatternTransform parses the supported two-dimensional CSS transform
// subset used by Pattern paint servers. Lengths are limited to px (and unitless
// zero); angles accept deg, rad, grad, and turn. Percentages and 3D functions
// need reference-box / 3D semantics and are deliberately rejected.
func parseCSSPatternTransform(src string) (matrix, error) {
	result := identity()
	functionCount := 0
	for i := 0; i < len(src); {
		for i < len(src) && (src[i] == ' ' || src[i] == '\n' || src[i] == '\r' || src[i] == '\t' || src[i] == '\f') { i++ }
		if i == len(src) { break }
		start := i
		for i < len(src) && isTransformName(src[i]) { i++ }
		if start == i { return matrix{}, fmt.Errorf("invalid CSS transform near %q", src[i:]) }
		functionCount++
		if functionCount > maxSVGTransformFunctions { return matrix{}, ErrDocumentTooComplex }
		name := strings.ToLower(src[start:i])
		for i < len(src) && (src[i] == ' ' || src[i] == '\n' || src[i] == '\r' || src[i] == '\t' || src[i] == '\f') { i++ }
		if i >= len(src) || src[i] != '(' { return matrix{}, fmt.Errorf("CSS transform %s requires parentheses", name) }
		i++
		argStart := i
		for i < len(src) && src[i] != ')' { i++ }
		if i >= len(src) { return matrix{}, fmt.Errorf("unterminated CSS transform %s", name) }
		argText := strings.TrimSpace(src[argStart:i])
		if err := validateCSSTransformCommaSeparators(argText); err != nil {
			return matrix{}, fmt.Errorf("CSS transform %s: %w", name, err)
		}
		fields := strings.Fields(strings.ReplaceAll(argText, ",", " "))
		if len(fields) == 0 { return matrix{}, fmt.Errorf("CSS transform %s requires arguments", name) }
		if strings.Count(argText, ",") != len(fields)-1 {
			return matrix{}, fmt.Errorf("CSS transform %s requires comma-separated arguments", name)
		}
		values := make([]float64, len(fields))
		for j, field := range fields {
			var value float64
			var err error
			switch name {
			case "translate", "translatex", "translatey":
				value, err = parseCSSPixelLength(field)
			case "rotate", "skew", "skewx", "skewy":
				value, err = parseCSSAngleDegrees(field)
			default:
				value, err = strconv.ParseFloat(field, 64)
				if err == nil && (math.IsNaN(value) || math.IsInf(value, 0)) { err = fmt.Errorf("non-finite CSS transform number") }
			}
			if err != nil { return matrix{}, fmt.Errorf("CSS transform %s: %w", name, err) }
			values[j] = value
		}
		var local matrix
		var err error
		switch name {
		case "translatex":
			if len(values) != 1 { return matrix{}, fmt.Errorf("translateX expects one argument") }
			local = matrix{a: 1, d: 1, e: values[0]}
		case "translatey":
			if len(values) != 1 { return matrix{}, fmt.Errorf("translateY expects one argument") }
			local = matrix{a: 1, d: 1, f: values[0]}
		case "scalex":
			if len(values) != 1 { return matrix{}, fmt.Errorf("scaleX expects one argument") }
			local = matrix{a: values[0], d: 1}
		case "scaley":
			if len(values) != 1 { return matrix{}, fmt.Errorf("scaleY expects one argument") }
			local = matrix{a: 1, d: values[0]}
		case "skew":
			if len(values) != 1 && len(values) != 2 { return matrix{}, fmt.Errorf("skew expects one or two arguments") }
			angleY := 0.0
			if len(values) == 2 { angleY = values[1] }
			local = matrix{
				a: 1,
				b: math.Tan(math.Mod(angleY, 180) * math.Pi / 180),
				c: math.Tan(math.Mod(values[0], 180) * math.Pi / 180),
				d: 1,
			}
		default:
			if name == "translate" && len(values) > 0 {
				if len(values) > 2 { return matrix{}, fmt.Errorf("translate expects one or two arguments") }
			} else if (name == "rotate" || name == "skewx" || name == "skewy") && len(values) != 1 {
				return matrix{}, fmt.Errorf("%s expects one argument", name)
			}
			transformName := name
			if name == "skewx" { transformName = "skewX" }
			if name == "skewy" { transformName = "skewY" }
			local, err = makeTransform(transformName, values)
		}
		if err != nil { return matrix{}, err }
		result = result.mul(local)
		if !result.finite() { return matrix{}, fmt.Errorf("CSS transform list produced non-finite matrix") }
		i++
		if i < len(src) && !(src[i] == ' ' || src[i] == '\n' || src[i] == '\r' || src[i] == '\t' || src[i] == '\f') {
			return matrix{}, fmt.Errorf("invalid CSS transform separator near %q", src[i:])
		}
	}
	return result, nil
}


func validateCSSTransformCommaSeparators(args string) error {
	for i := 0; i < len(args); i++ {
		if args[i] != ',' { continue }
		before := i - 1
		for before >= 0 && isCSSTransformWhitespace(args[before]) { before-- }
		after := i + 1
		for after < len(args) && isCSSTransformWhitespace(args[after]) { after++ }
		if before < 0 || after >= len(args) || args[before] == ',' || args[after] == ',' {
			return fmt.Errorf("invalid CSS transform argument separators")
		}
	}
	return nil
}

func isCSSTransformWhitespace(b byte) bool {
	return b == ' ' || b == '\n' || b == '\r' || b == '\t' || b == '\f'
}

func parseCSSPixelLength(raw string) (float64, error) {
	value := strings.TrimSpace(raw)
	lower := strings.ToLower(value)
	hasPX := strings.HasSuffix(lower, "px")
	if hasPX { value = strings.TrimSpace(value[:len(value)-2]) }
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) { return 0, fmt.Errorf("unsupported or invalid CSS length %q", raw) }
	if !hasPX && parsed != 0 {
		return 0, fmt.Errorf("CSS length %q requires px units", raw)
	}
	return parsed, nil
}

func parseCSSAngleDegrees(raw string) (float64, error) {
	value := strings.TrimSpace(raw)
	lower := strings.ToLower(value)
	unit := ""
	for _, candidate := range []string{"deg", "rad", "grad", "turn"} {
		if strings.HasSuffix(lower, candidate) {
			unit = candidate
			value = strings.TrimSpace(value[:len(value)-len(candidate)])
			break
		}
	}
	parsed, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) { return 0, fmt.Errorf("invalid CSS angle %q", raw) }
	if unit == "" && parsed != 0 { return 0, fmt.Errorf("CSS angle %q requires an angle unit", raw) }
	if unit == "" { unit = "deg" }
	switch unit {
	case "deg":
	case "rad": parsed *= 180 / math.Pi
	case "grad": parsed *= 0.9
	case "turn": parsed *= 360
	}
	if math.IsNaN(parsed) || math.IsInf(parsed, 0) { return 0, fmt.Errorf("non-finite CSS angle %q", raw) }
	return parsed, nil
}



// parseTransformOrigin resolves the two-dimensional CSS transform-origin
// against an already selected reference box. Reference-box selection is kept
// outside this parser so callers can share the same box across geometry and
// raster paths without introducing recursive bounds computation.
func parseTransformOrigin(raw string, reference floatBounds, fontSize, rootFontSize float64) (float64, float64, error) {
	if !reference.finite() {
		return 0, 0, fmt.Errorf("transform-origin requires finite reference bounds")
	}
	parts := strings.Fields(strings.TrimSpace(strings.ToLower(raw)))
	if len(parts) == 0 || len(parts) > 2 {
		return 0, 0, fmt.Errorf("invalid transform-origin %q", raw)
	}
	type axisValue struct { value float64; relative bool }
	parseAxis := func(token string, axis int) (axisValue, error) {
		switch token {
		case "center":
			return axisValue{value: 0.5, relative: true}, nil
		case "left":
			if axis != 0 { return axisValue{}, fmt.Errorf("left is not a vertical transform-origin keyword") }
			return axisValue{value: 0, relative: true}, nil
		case "right":
			if axis != 0 { return axisValue{}, fmt.Errorf("right is not a vertical transform-origin keyword") }
			return axisValue{value: 1, relative: true}, nil
		case "top":
			if axis != 1 { return axisValue{}, fmt.Errorf("top is not a horizontal transform-origin keyword") }
			return axisValue{value: 0, relative: true}, nil
		case "bottom":
			if axis != 1 { return axisValue{}, fmt.Errorf("bottom is not a horizontal transform-origin keyword") }
			return axisValue{value: 1, relative: true}, nil
		}
		if strings.HasSuffix(token, "%") {
			percentage, err := strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(token, "%")), 64)
			if err != nil || !finiteMatrixValue(percentage) {
				return axisValue{}, fmt.Errorf("invalid transform-origin component %q", token)
			}
			return axisValue{value: percentage / 100, relative: true}, nil
		}
		referenceSize := reference.width()
		if axis == 1 { referenceSize = reference.height() }
		value := nestedSVGLengthWithFont(token, math.NaN(), referenceSize, fontSize, rootFontSize)
		if !finiteMatrixValue(value) { return axisValue{}, fmt.Errorf("invalid transform-origin component %q", token) }
		return axisValue{value: value}, nil
	}
	resolveAxis := func(minimum, size float64, value axisValue) float64 {
		if value.relative { return minimum + value.value*size }
		return minimum + value.value
	}
	var x, y float64
	if len(parts) == 1 {
		switch parts[0] {
		case "top", "bottom":
			v, err := parseAxis(parts[0], 1); if err != nil { return 0, 0, err }
			y = resolveAxis(reference.minY, reference.height(), v)
			x = reference.minX + reference.width()/2
		default:
			v, err := parseAxis(parts[0], 0); if err != nil { return 0, 0, err }
			x = resolveAxis(reference.minX, reference.width(), v)
			y = reference.minY + reference.height()/2
		}
	} else {
		first, second := parts[0], parts[1]
		var xv, yv axisValue
		var err error
		if first == "top" || first == "bottom" {
			// A vertical keyword may precede a horizontal keyword or a length/percentage.
			xv, err = parseAxis(second, 0)
			if err == nil { yv, err = parseAxis(first, 1) }
		} else {
			xv, err = parseAxis(first, 0)
			if err == nil { yv, err = parseAxis(second, 1) }
		}
		if err != nil { return 0, 0, err }
		x = resolveAxis(reference.minX, reference.width(), xv)
		y = resolveAxis(reference.minY, reference.height(), yv)
	}
	if !finiteMatrixValue(x) || !finiteMatrixValue(y) { return 0, 0, fmt.Errorf("transform-origin resolved to non-finite coordinates") }
	return x, y, nil
}

// composeTransformOrigin wraps a transform around its resolved origin using
// checked affine composition. The returned matrix maps local coordinates.
func composeTransformOrigin(transform matrix, originX, originY float64) (matrix, error) {
	if !transform.finite() || !finiteMatrixValue(originX) || !finiteMatrixValue(originY) {
		return matrix{}, fmt.Errorf("invalid transform-origin composition input")
	}
	// Compose T(origin) * transform * T(-origin) directly. Besides avoiding
	// two temporary matrix products, fused multiply-add keeps exact affine
	// cases (notably quarter-turn rotations around integral viewport centers)
	// from acquiring tiny residuals in their translation components.
	result := transform
	result.e = math.FMA(-transform.a, originX,
		math.FMA(-transform.c, originY, originX+transform.e))
	result.f = math.FMA(-transform.b, originX,
		math.FMA(-transform.d, originY, originY+transform.f))
	if !result.finite() {
		return matrix{}, fmt.Errorf("transform-origin composition produced non-finite matrix")
	}
	return result, nil
}


// svgTransformReferenceBoxKind identifies the geometry source used by
// transform-box. Bounds are supplied by the caller: selecting a box must
// never trigger geometry traversal from inside transform resolution.
type svgTransformReferenceBoxKind uint8

const (
	svgTransformFillBox svgTransformReferenceBoxKind = iota
	svgTransformStrokeBox
	svgTransformViewBox
)

// svgTransformContext carries the non-recursive inputs needed to resolve an
// SVG transform. localFillBox/localStrokeBox are computed before resolving
// the transform; viewport values describe the active SVG user coordinate
// system. A missing viewBox is represented by hasViewBox=false.
type svgTransformContext struct {
	viewportWidth, viewportHeight float64
	viewportOriginX, viewportOriginY float64
	fontSize, rootFontSize float64
	localFillBox floatBounds
	localStrokeBox floatBounds
	viewBox floatBounds
	hasViewBox bool
}

func parseSVGTransformBox(raw string) (svgTransformReferenceBoxKind, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "", "fill-box", "content-box":
		return svgTransformFillBox, nil
	case "stroke-box", "border-box":
		return svgTransformStrokeBox, nil
	case "view-box":
		return svgTransformViewBox, nil
	default:
		return svgTransformFillBox, fmt.Errorf("unsupported transform-box value %q", raw)
	}
}

// svgTransformReferenceBox selects a precomputed reference rectangle. The
// viewport fallback for view-box is the active SVG viewport in user space.
func svgTransformReferenceBox(kind svgTransformReferenceBoxKind, ctx svgTransformContext) (floatBounds, error) {
	var box floatBounds
	switch kind {
	case svgTransformFillBox:
		box = ctx.localFillBox
	case svgTransformStrokeBox:
		box = ctx.localStrokeBox
	case svgTransformViewBox:
		if ctx.hasViewBox {
			box = ctx.viewBox
		} else if finiteMatrixValue(ctx.viewportWidth) && finiteMatrixValue(ctx.viewportHeight) &&
			ctx.viewportWidth > 0 && ctx.viewportHeight > 0 &&
			finiteMatrixValue(ctx.viewportOriginX) && finiteMatrixValue(ctx.viewportOriginY) {
			box = floatBounds{minX:ctx.viewportOriginX,minY:ctx.viewportOriginY,
				maxX:ctx.viewportOriginX+ctx.viewportWidth,maxY:ctx.viewportOriginY+ctx.viewportHeight,valid:true}
		}
	default:
		return floatBounds{}, fmt.Errorf("invalid transform-box kind")
	}
	if !box.finite() {
		return floatBounds{}, fmt.Errorf("transform-box reference bounds are unavailable")
	}
	return box, nil
}

// resolveSVGTransform applies a transform around the origin selected from
// precomputed context. It intentionally performs no node/bounds traversal.
func resolveSVGTransform(rawTransform, rawOrigin, rawBox string, ctx svgTransformContext) (matrix, error) {
	transform := identity()
	var err error
	if strings.TrimSpace(rawTransform) != "" {
		transform, err = parseSVGTransformOrCSS(rawTransform)
		if err != nil { return matrix{}, err }
	}
	kind, err := parseSVGTransformBox(rawBox)
	if err != nil { return matrix{}, err }
	box, err := svgTransformReferenceBox(kind, ctx)
	if err != nil { return matrix{}, err }
	fontSize, rootFontSize := ctx.fontSize, ctx.rootFontSize
	if !finiteMatrixValue(fontSize) || fontSize <= 0 { fontSize = 16 }
	if !finiteMatrixValue(rootFontSize) || rootFontSize <= 0 { rootFontSize = fontSize }
	originX, originY, err := parseTransformOrigin(rawOrigin, box, fontSize, rootFontSize)
	if err != nil { return matrix{}, err }
	return composeTransformOrigin(transform, originX, originY)
}
