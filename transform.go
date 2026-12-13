package svg2image

import (
	"fmt"
	"math"
	"strconv"
)

func transformSpace(c byte) bool {
	return c == ' ' || c == '\n' || c == '\r' || c == '\t'
}

func parseTransformList(src string) (matrix, error) {
	result := identity()
	i := 0
	for i < len(src) {
		spaceStart := i
		for i < len(src) && transformSpace(src[i]) {
			i++
		}
		hadSpace := i > spaceStart
		if i == len(src) {
			break
		}
		if src[i] == ',' {
			return matrix{}, fmt.Errorf("unexpected comma in transform list")
		}
		if result != identity() && !hadSpace {
			// The first transform is handled below; subsequent transforms
			// require comma-wsp, not direct function adjacency.
		}
		start := i
		for i < len(src) && ((src[i] >= 'a' && src[i] <= 'z') || (src[i] >= 'A' && src[i] <= 'Z')) {
			i++
		}
		if start == i {
			return matrix{}, fmt.Errorf("invalid transform near %q", src[i:])
		}
		name := src[start:i]
		for i < len(src) && transformSpace(src[i]) {
			i++
		}
		if i >= len(src) || src[i] != '(' {
			return matrix{}, fmt.Errorf("transform %s requires parentheses", name)
		}
		i++
		argStart := i
		for i < len(src) && src[i] != ')' {
			i++
		}
		if i >= len(src) {
			return matrix{}, fmt.Errorf("unterminated transform %s", name)
		}
		args, err := transformNumbers(src[argStart:i])
		if err != nil {
			return matrix{}, fmt.Errorf("%s: %w", name, err)
		}
		local, err := makeTransform(name, args)
		if err != nil {
			return matrix{}, err
		}
		result = result.mul(local)
		if !result.finite() {
			return matrix{}, fmt.Errorf("transform list produced non-finite matrix")
		}
		i++
		if i == len(src) {
			break
		}
		separatorStart := i
		for i < len(src) && transformSpace(src[i]) {
			i++
		}
		hadSpace = i > separatorStart
		if i < len(src) && src[i] == ',' {
			i++
			for i < len(src) && transformSpace(src[i]) {
				i++
			}
			if i == len(src) || src[i] == ',' {
				return matrix{}, fmt.Errorf("invalid transform list separator")
			}
		} else if i < len(src) && !hadSpace {
			return matrix{}, fmt.Errorf("missing separator between transforms")
		}
	}
	return result, nil
}

func transformNumbers(src string) ([]float64, error) {
	var out []float64
	i := 0
	for i < len(src) {
		spaceStart := i
		for i < len(src) && transformSpace(src[i]) {
			i++
		}
		hadSpace := i > spaceStart
		if i == len(src) {
			break
		}
		if len(out) > 0 {
			if src[i] == ',' {
				i++
				for i < len(src) && transformSpace(src[i]) {
					i++
				}
				if i == len(src) || src[i] == ',' {
					return nil, fmt.Errorf("invalid comma separator")
				}
			} else if !hadSpace && src[i] != '+' && src[i] != '-' {
				return nil, fmt.Errorf("missing number separator near %q", src[i:])
			}
		} else if src[i] == ',' {
			return nil, fmt.Errorf("unexpected leading comma")
		}

		start := i
		if src[i] == '+' || src[i] == '-' {
			i++
		}
		digits := 0
		for i < len(src) && src[i] >= '0' && src[i] <= '9' {
			i++
			digits++
		}
		if i < len(src) && src[i] == '.' {
			i++
			for i < len(src) && src[i] >= '0' && src[i] <= '9' {
				i++
				digits++
			}
		}
		if digits == 0 {
			return nil, fmt.Errorf("invalid number near %q", src[start:])
		}
		if i < len(src) && (src[i] == 'e' || src[i] == 'E') {
			i++
			if i < len(src) && (src[i] == '+' || src[i] == '-') {
				i++
			}
			exponentStart := i
			for i < len(src) && src[i] >= '0' && src[i] <= '9' {
				i++
			}
			if exponentStart == i {
				return nil, fmt.Errorf("invalid exponent")
			}
		}
		v, err := strconv.ParseFloat(src[start:i], 64)
		if err != nil || math.IsNaN(v) || math.IsInf(v, 0) {
			return nil, fmt.Errorf("invalid finite number")
		}
		out = append(out, v)
	}
	return out, nil
}

func makeTransform(name string, v []float64) (matrix, error) {
	need := func(n int) error {
		if len(v) != n {
			return fmt.Errorf("transform %s expects %d arguments, got %d", name, n, len(v))
		}
		return nil
	}
	switch name {
	case "matrix":
		if err := need(6); err != nil {
			return matrix{}, err
		}
		return matrix{a: v[0], b: v[1], c: v[2], d: v[3], e: v[4], f: v[5]}, nil
	case "translate":
		if len(v) != 1 && len(v) != 2 {
			return matrix{}, fmt.Errorf("translate expects one or two arguments")
		}
		y := 0.0
		if len(v) == 2 {
			y = v[1]
		}
		return matrix{a: 1, d: 1, e: v[0], f: y}, nil
	case "scale":
		if len(v) != 1 && len(v) != 2 {
			return matrix{}, fmt.Errorf("scale expects one or two arguments")
		}
		y := v[0]
		if len(v) == 2 {
			y = v[1]
		}
		return matrix{a: v[0], d: y}, nil
	case "rotate":
		if len(v) != 1 && len(v) != 3 {
			return matrix{}, fmt.Errorf("rotate expects one or three arguments")
		}
		a := math.Mod(v[0], 360) * math.Pi / 180
		c, s := math.Cos(a), math.Sin(a)
		r := matrix{a: c, b: s, c: -s, d: c}
		if len(v) == 3 {
			return matrix{a: 1, d: 1, e: v[1], f: v[2]}.mul(r).mul(matrix{a: 1, d: 1, e: -v[1], f: -v[2]}), nil
		}
		return r, nil
	case "skewX":
		if err := need(1); err != nil {
			return matrix{}, err
		}
		return matrix{a: 1, c: math.Tan(math.Mod(v[0], 180) * math.Pi / 180), d: 1}, nil
	case "skewY":
		if err := need(1); err != nil {
			return matrix{}, err
		}
		return matrix{a: 1, b: math.Tan(math.Mod(v[0], 180) * math.Pi / 180), d: 1}, nil
	default:
		return matrix{}, fmt.Errorf("unsupported transform function %q", name)
	}
}
