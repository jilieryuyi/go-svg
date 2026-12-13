package svg2image

import (
 "fmt"
 "math"
 "strconv"
)

const maxSVGTransformFunctions = 4096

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
  if len(v)!=1&&len(v)!=3{return matrix{},fmt.Errorf("rotate expects one or three arguments")};a:=math.Mod(v[0],360)*math.Pi/180;c,s:=math.Cos(a),math.Sin(a);r:=matrix{a:c,b:s,c:-s,d:c};if len(v)==3{return matrix{a:1,d:1,e:v[1],f:v[2]}.mul(r).mul(matrix{a:1,d:1,e:-v[1],f:-v[2]}),nil};return r,nil
 case "skewX":
  if err:=need(1);err!=nil{return matrix{},err};return matrix{a:1,c:math.Tan(math.Mod(v[0],180)*math.Pi/180),d:1},nil
 case "skewY":
  if err:=need(1);err!=nil{return matrix{},err};return matrix{a:1,b:math.Tan(math.Mod(v[0],180)*math.Pi/180),d:1},nil
 default:return matrix{},fmt.Errorf("unsupported transform function %q",name)
 }
}
