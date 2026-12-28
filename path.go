package svg2image

import (
  "image/color"
	"fmt"
	"image"
	"math"
	"strconv"
	"strings"
)

type pathToken struct {
	command byte
	value float64
	isCommand bool
}
type pathPoint struct { x,y float64 }
type pathSubpath struct { points []pathPoint; vertices []pathPoint; incoming []pathPoint; outgoing []pathPoint; closed bool; beginsWithMoveTo bool; beginsWithArc bool }

const (
	maxSVGPathTokens = 4 << 20
	maxSVGPathPoints = 1 << 20
)

func validatePathSeparators(data string) error {
	for i := 0; i < len(data); i++ {
		if data[i] != ',' { continue }
		prev := i - 1
		for prev >= 0 && (data[prev] == ' ' || data[prev] == 10 || data[prev] == 13 || data[prev] == 9) { prev-- }
		next := i + 1
		for next < len(data) && (data[next] == ' ' || data[next] == 10 || data[next] == 13 || data[next] == 9) { next++ }
		if prev < 0 || next >= len(data) { return fmt.Errorf("invalid comma separator in path data") }
		before, after := data[prev], data[next]
		beforeIsDigit := before >= '0' && before <= '9'
		// SVG numbers may end with a decimal point (for example, "1.").
		// A comma after that point is valid when the same number already
		// contains a digit; a bare "." remains invalid and is rejected by
		// the numeric tokenizer.
		beforeIsTrailingDecimalPoint := before == '.' && prev > 0 && data[prev-1] >= '0' && data[prev-1] <= '9'
		if !(beforeIsDigit || beforeIsTrailingDecimalPoint) ||
			!((after >= '0' && after <= '9') || after == '+' || after == '-' || after == '.') {
			return fmt.Errorf("invalid comma separator in path data")
		}
	}
	return nil
}

// pathErrorExcerpt bounds diagnostic formatting for attacker-controlled path data.
func pathErrorExcerpt(data string) string {
	const maxExcerpt = 32
	if len(data) <= maxExcerpt {
		return data
	}
	return data[:maxExcerpt] + "..."
}

func tokenizePath(data string) ([]pathToken,error) {
	if err := validatePathSeparators(data); err != nil { return nil, err }
	// Avoid reserving memory based on raw path length: whitespace-heavy
	// paths should not allocate a large token array before parsing begins.
	out:=make([]pathToken,0,min(len(data)/8,4096))
	var activeCommand byte
	commandArgIndex:=0
	for i:=0;i<len(data); {
		c:=data[i]
		if c==','||c==' '||c=='\n'||c=='\r'||c=='\t' {i++;continue}
		if (c>='A'&&c<='Z')||(c>='a'&&c<='z') {
			switch c {
			case 'M','m','L','l','H','h','V','v','C','c','S','s','Q','q','T','t','A','a','Z','z':
			default:
				return nil,fmt.Errorf("unsupported path command %q near %q",c,pathErrorExcerpt(data[i:]))
			}
			if len(out)>=maxSVGPathTokens{return nil,ErrDocumentTooComplex};out=append(out,pathToken{command:c,isCommand:true});activeCommand=c;commandArgIndex=0;i++;continue
		}
		upperCommand:=activeCommand
		if upperCommand>='a'&&upperCommand<='z'{upperCommand-=32}
		// Arc flags are single characters and may touch each other or the
		// following coordinate, unlike ordinary path numbers.
		if upperCommand=='A' && (commandArgIndex%7==3 || commandArgIndex%7==4) {
			if c!='0'&&c!='1'{return nil,fmt.Errorf("invalid arc flag near %q",pathErrorExcerpt(data[i:]))}
			if len(out)>=maxSVGPathTokens{return nil,ErrDocumentTooComplex}
			out=append(out,pathToken{value:float64(c-'0')});i++;commandArgIndex++;continue
		}
		start:=i
		if c=='+'||c=='-' {i++}
		digits:=0
		for i<len(data)&&data[i]>='0'&&data[i]<='9' {i++;digits++}
		hasTrailingDot:=false
		if i<len(data)&&data[i]=='.' {
			i++
			fractionDigits:=0
			for i<len(data)&&data[i]>='0'&&data[i]<='9'{i++;digits++;fractionDigits++}
			if fractionDigits==0 { hasTrailingDot=true }
		}
		if digits==0{return nil,fmt.Errorf("invalid path number near %q",pathErrorExcerpt(data[start:]))}
		hasExponent:=false
		if i<len(data)&&(data[i]=='e'||data[i]=='E') {
			hasExponent=true
			i++;if i<len(data)&&(data[i]=='+'||data[i]=='-'){i++}
			expStart:=i;for i<len(data)&&data[i]>='0'&&data[i]<='9'{i++}
			if expStart==i{return nil,fmt.Errorf("invalid path exponent near %q",pathErrorExcerpt(data[start:]))}
		}
		// A second decimal point starts another number when it is directly
		// followed by digits (for example, "M1.2.3" is "1.2" and ".3", as
		// permitted by the SVG number grammar). Malformed forms such as
		// "1..2", "1." followed by ".", or a fraction after an exponent remain
		// invalid.
		if i<len(data)&&data[i]=='.' {
			if hasExponent||hasTrailingDot||i+1>=len(data)||data[i+1]<'0'||data[i+1]>'9' {
				return nil,fmt.Errorf("invalid adjacent path number near %q",pathErrorExcerpt(data[start:]))
			}
		}
		v,err:=strconv.ParseFloat(data[start:i],64);if err!=nil||math.IsInf(v,0)||math.IsNaN(v){return nil,fmt.Errorf("invalid path number near %q",pathErrorExcerpt(data[start:i]))}
		// Reject nonzero literals that underflow to zero: SVG path numbers
		// must be representable as finite float64 values.
		if v==0 {
			mantissa:=data[start:i]
			if idx:=strings.IndexAny(mantissa,"eE");idx>=0{mantissa=mantissa[:idx]}
			for k:=0;k<len(mantissa);k++ {
				if mantissa[k]>='1'&&mantissa[k]<='9' {
					return nil,fmt.Errorf("invalid path number near %q",pathErrorExcerpt(data[start:i]))
				}
			}
		}
		if len(out)>=maxSVGPathTokens{return nil,ErrDocumentTooComplex};out=append(out,pathToken{value:v})
		commandArgIndex++
	}
	return out,nil
}


// midpoint avoids overflowing the intermediate sum when both coordinates are
// large finite values with the same sign.
func midpoint(a, b float64) float64 {
	if math.Signbit(a) != math.Signbit(b) {
		return a*0.5 + b*0.5
	}
	return a + (b-a)*0.5
}

// halfDifference avoids overflowing a-b for large finite values of opposite sign.
// reflectPathControlPoint mirrors the previous control point around the
// current point without overflowing the intermediate doubling operation.
func reflectPathControlPoint(current, previous pathPoint) pathPoint {
	return pathPoint{
		x: math.FMA(2, current.x, -previous.x),
		y: math.FMA(2, current.y, -previous.y),
	}
}

func halfDifference(a, b float64) float64 {
	if math.Signbit(a) != math.Signbit(b) {
		return a*0.5 - b*0.5
	}
	return (a-b)*0.5
}

func pointLineDistance(p,a,b pathPoint) float64 {
	// Normalize coordinates before subtracting and taking the cross product.
	// This avoids NaN from Inf/Inf when finite, very large coordinates are
	// supplied by an SVG path.
	scale := math.Max(math.Max(math.Abs(p.x), math.Abs(p.y)),
		math.Max(math.Max(math.Abs(a.x), math.Abs(a.y)), math.Max(math.Abs(b.x), math.Abs(b.y))))
	if scale == 0 {
		return 0
	}
	px, py := p.x/scale, p.y/scale
	ax, ay := a.x/scale, a.y/scale
	bx, by := b.x/scale, b.y/scale
	dx, dy := bx-ax, by-ay
	if dx == 0 && dy == 0 {
		return math.Hypot(px-ax, py-ay) * scale
	}
	distance := math.Abs(dx*(py-ay)-dy*(px-ax)) / math.Hypot(dx, dy)
	return distance * scale
}

func flattenCubic(out *[]pathPoint,p0,p1,p2,p3 pathPoint,tolerance float64,depth,maxPoints int) error {
 deviation := math.Max(pointLineDistance(p1,p0,p3),pointLineDistance(p2,p0,p3))
 if deviation <= tolerance {
  if len(*out)>=maxPoints { return ErrDocumentTooComplex }
  *out=append(*out,p3);return nil
 }
 if depth>=18 {
  return ErrDocumentTooComplex
 }
 p01:=pathPoint{midpoint(p0.x,p1.x),midpoint(p0.y,p1.y)}
 p12:=pathPoint{midpoint(p1.x,p2.x),midpoint(p1.y,p2.y)}
 p23:=pathPoint{midpoint(p2.x,p3.x),midpoint(p2.y,p3.y)}
 p012:=pathPoint{midpoint(p01.x,p12.x),midpoint(p01.y,p12.y)}
 p123:=pathPoint{midpoint(p12.x,p23.x),midpoint(p12.y,p23.y)}
 mid:=pathPoint{midpoint(p012.x,p123.x),midpoint(p012.y,p123.y)}
 if err:=flattenCubic(out,p0,p01,p012,mid,tolerance,depth+1,maxPoints);err!=nil{return err}
 return flattenCubic(out,mid,p123,p23,p3,tolerance,depth+1,maxPoints)
}
func flattenQuadratic(out *[]pathPoint,p0,p1,p2 pathPoint,tolerance float64,depth,maxPoints int) error {
 if pointLineDistance(p1,p0,p2) <= tolerance {
  if len(*out) >= maxPoints {
   return ErrDocumentTooComplex
  }
  *out = append(*out, p2)
  return nil
 }
 if depth >= 18 {
  return ErrDocumentTooComplex
 }
 p01:=pathPoint{midpoint(p0.x,p1.x),midpoint(p0.y,p1.y)}
 p12:=pathPoint{midpoint(p1.x,p2.x),midpoint(p1.y,p2.y)}
 mid:=pathPoint{midpoint(p01.x,p12.x),midpoint(p01.y,p12.y)}
 if err:=flattenQuadratic(out,p0,p01,mid,tolerance,depth+1,maxPoints);err!=nil{return err}
 return flattenQuadratic(out,mid,p12,p2,tolerance,depth+1,maxPoints)
}
func parsePath(data string) ([]pathSubpath,error) { return parsePathWithTolerance(data,0.25) }

func parsePathWithTolerance(data string,tolerance float64) ([]pathSubpath,error) {
 if tolerance<=0||math.IsNaN(tolerance)||math.IsInf(tolerance,0){tolerance=0.25}
	tokens,err:=tokenizePath(data);if err!=nil{return nil,err}
	var paths []pathSubpath
	var current *pathSubpath
	x,y,startX,startY:=0.0,0.0,0.0,0.0
	var command byte
	hasMoveTo := false
	var lastC,lastQ pathPoint
	lastWasC,lastWasQ:=false,false
	pointCount:=0
	i:=0
	for i<len(tokens) {
		if tokens[i].isCommand {command=tokens[i].command;i++}
		if command==0{return nil,fmt.Errorf("path data is missing a command")}
		upper:=command>='A'&&command<='Z'
		op:=command;if !upper{op-=32}
		relative:=!upper
		if !hasMoveTo && op != 'M' {
			return nil, fmt.Errorf("path data must begin with moveto command")
		}
		if op=='Z' {
			if current!=nil&&len(current.points)>0 {
				current.closed=true
				closePoint:=pathPoint{startX,startY}
				// Z contributes a vertex even when the current point already
				// equals the subpath start (a zero-length closing segment).
				current.vertices=append(current.vertices,closePoint)
				closingDirection := pathDirection(pathPoint{x, y}, closePoint)
				current.incoming = append(current.incoming, closingDirection)
				current.outgoing = append(current.outgoing, pathPoint{})
				if len(current.incoming) > 1 {
					// The closing segment leaves the last explicit vertex and
					// arrives at the duplicate start vertex contributed by Z.
					// Preserve both endpoint tangents for marker orientation.
					current.incoming[0] = closingDirection
					current.outgoing[len(current.outgoing)-2] = closingDirection
					// The duplicate start vertex continues with the first segment.
					current.outgoing[len(current.outgoing)-1] = current.outgoing[0]
				}
				x,y=startX,startY
				current=nil
			}
			lastWasC,lastWasQ=false,false
			command=0
			continue
		}
		count:=0
		switch op {case 'M','L','T':count=2;case 'H','V':count=1;case 'C':count=6;case 'S','Q':count=4;case 'A':count=7;default:return nil,fmt.Errorf("unsupported path command %q",command)}
		if i+count>len(tokens){return nil,fmt.Errorf("incomplete %c path command",command)}
		for j:=0;j<count;j++ {if tokens[i+j].isCommand{return nil,fmt.Errorf("incomplete %c path command",command)}}
		var values [7]float64
		v:=values[:count]
		for j:=range v { v[j]=tokens[i+j].value }
		i+=count
		pointsBefore:=0
		if current!=nil && op!='M' { pointsBefore=len(current.points) }
		// Reject line segments before appending so the parser never allocates
		// a point beyond the aggregate path budget, including after closepath
		// when a new implicit subpath must first restore the current point.
		if op == 'L' || op == 'H' || op == 'V' {
			additional := 1
			if current == nil {
				additional++ // implicit subpath start plus the line endpoint
			}
			if pathPointBudgetExceeded(pointCount, additional) {
				return nil, ErrDocumentTooComplex
			}
		}
		point:=func(a,b float64)pathPoint{if relative{return pathPoint{x+a,y+b}};return pathPoint{a,b}}
		segmentOut,segmentIn:=pathPoint{},pathPoint{}
		omitArcSegment := false
		// Smooth commands may reflect only the control point from the
		// immediately preceding compatible curve command. Any other command
		// breaks that reflection history; the compatibility flags are updated
		// by each curve branch after its own control point is computed.
		if op!='C' && op!='S' { lastWasC=false }
		if op!='Q' && op!='T' { lastWasQ=false }
		switch op {
		case 'M':
			hasMoveTo = true
			p := point(v[0], v[1])
			var moveErr error
			current, moveErr = appendMovePath(&paths, p, &pointCount)
			if moveErr == nil { current.vertices = append(current.vertices, p)
				current.incoming = append(current.incoming, pathPoint{})
				current.outgoing = append(current.outgoing, pathPoint{}) }
			if moveErr != nil {
				return nil, moveErr
			}
			x, y = p.x, p.y
			startX, startY = x, y
			if relative {
				command = 'l'
			} else {
				command = 'L'
			}
		case 'L':
			p:=point(v[0],v[1]);segmentOut=pathDirection(pathPoint{x, y}, p);segmentIn=segmentOut;if current==nil{paths=append(paths,pathSubpath{points:[]pathPoint{{x,y}},vertices:[]pathPoint{{x,y}},incoming:[]pathPoint{{}},outgoing:[]pathPoint{{}}});current=&paths[len(paths)-1]};current.points=append(current.points,p);x,y=p.x,p.y
		case 'H':
			nx:=v[0];if relative{nx+=x};p:=pathPoint{nx,y};segmentOut=pathDirection(pathPoint{x, y}, p);segmentIn=segmentOut;if current==nil{paths=append(paths,pathSubpath{points:[]pathPoint{{x,y}},vertices:[]pathPoint{{x,y}},incoming:[]pathPoint{{}},outgoing:[]pathPoint{{}}});current=&paths[len(paths)-1]};current.points=append(current.points,p);x=nx
		case 'V':
			ny:=v[0];if relative{ny+=y};p:=pathPoint{x,ny};segmentOut=pathDirection(pathPoint{x, y}, p);segmentIn=segmentOut;if current==nil{paths=append(paths,pathSubpath{points:[]pathPoint{{x,y}},vertices:[]pathPoint{{x,y}},incoming:[]pathPoint{{}},outgoing:[]pathPoint{{}}});current=&paths[len(paths)-1]};current.points=append(current.points,p);y=ny
		case 'C':
			p1:=point(v[0],v[1]);p2:=point(v[2],v[3]);p3:=point(v[4],v[5]);p0:=pathPoint{x,y}
			if !finitePathPoint(p1) || !finitePathPoint(p2) || !finitePathPoint(p3) { return nil, fmt.Errorf("path command produced non-finite coordinates") }
			if current==nil {
				if pathPointBudgetExceeded(pointCount, 1) { return nil, ErrDocumentTooComplex }
				paths=append(paths,pathSubpath{points:[]pathPoint{p0},vertices:[]pathPoint{p0},incoming:[]pathPoint{{}},outgoing:[]pathPoint{{}}})
				current=&paths[len(paths)-1]
				pointCount++ // account for the implicit post-close subpath start
				pointsBefore=1
			}
			maxPoints:=len(current.points)+maxSVGPathPoints-pointCount; if err:=flattenCubic(&current.points,p0,p1,p2,p3,tolerance,0,maxPoints);err!=nil{return nil,err}
			segmentOut=pathDirection(p0,p1);if segmentOut==(pathPoint{}){segmentOut=pathDirection(p0,p2)};if segmentOut==(pathPoint{}){segmentOut=pathDirection(p0,p3)};segmentIn=pathDirection(p2,p3);if segmentIn==(pathPoint{}){segmentIn=pathDirection(p1,p3)};if segmentIn==(pathPoint{}){segmentIn=pathDirection(p0,p3)};x,y=p3.x,p3.y;lastC=p2;lastWasC=true;lastWasQ=false
		case 'S':
			p1:=pathPoint{x,y}
			// Smooth control reflection is valid only within the active
			// subpath. After closepath current is nil until this command
			// creates its implicit subpath, so S must start with p1 == p0.
			if current != nil && lastWasC {
				p1=reflectPathControlPoint(pathPoint{x, y}, lastC)
			}
			p2:=point(v[0],v[1]);p3:=point(v[2],v[3]);p0:=pathPoint{x,y}
			if !finitePathPoint(p1) || !finitePathPoint(p2) || !finitePathPoint(p3) { return nil, fmt.Errorf("path command produced non-finite coordinates") }
			if current==nil {
				if pathPointBudgetExceeded(pointCount, 1) { return nil, ErrDocumentTooComplex }
				paths=append(paths,pathSubpath{points:[]pathPoint{p0},vertices:[]pathPoint{p0},incoming:[]pathPoint{{}},outgoing:[]pathPoint{{}}})
				current=&paths[len(paths)-1]
				pointCount++ // account for the implicit post-close subpath start
				pointsBefore=1
			}
			maxPoints:=len(current.points)+maxSVGPathPoints-pointCount; if err:=flattenCubic(&current.points,p0,p1,p2,p3,tolerance,0,maxPoints);err!=nil{return nil,err}
			segmentOut=pathDirection(p0,p1);if segmentOut==(pathPoint{}){segmentOut=pathDirection(p0,p2)};if segmentOut==(pathPoint{}){segmentOut=pathDirection(p0,p3)}
			segmentIn=pathDirection(p2,p3);if segmentIn==(pathPoint{}){segmentIn=pathDirection(p1,p3)};if segmentIn==(pathPoint{}){segmentIn=pathDirection(p0,p3)}
			x,y=p3.x,p3.y;lastC=p2;lastWasC=true;lastWasQ=false
		case 'A':
			if (v[3]!=0&&v[3]!=1)||(v[4]!=0&&v[4]!=1){return nil,fmt.Errorf("arc flags must be 0 or 1")}
			end:=point(v[5],v[6])
			// SVG treats an arc whose endpoint equals its current point as omitted.
			// Do not synthesize a duplicate marker vertex for that command.
			omitArcSegment = end == (pathPoint{x, y})
			remainingPoints:=maxSVGPathPoints-pointCount
			if current==nil {
				// Any drawing command after closepath resumes from the
				// restored current point as a new implicit subpath. Even when
				// this arc is omitted because its endpoints coincide, that
				// implicit moveto point remains part of the path geometry.
				if pathPointBudgetExceeded(pointCount, 1) {
					return nil, ErrDocumentTooComplex
				}
				remainingPoints--
			}
			arc,arcErr:=arcToPoints(pathPoint{x,y},end,v[0],v[1],v[2],v[3]==1,v[4]==1,tolerance,remainingPoints)
			if arcErr!=nil { return nil,arcErr }
			if current == nil {
				paths=append(paths,pathSubpath{points:[]pathPoint{{x,y}},vertices:[]pathPoint{{x,y}},incoming:[]pathPoint{{}},outgoing:[]pathPoint{{}},beginsWithMoveTo:omitArcSegment,beginsWithArc:!omitArcSegment})
				current=&paths[len(paths)-1]
			}
			if current != nil {
				current.points=append(current.points,arc...)
			}
			segmentOut, segmentIn = arcEndpointTangents(pathPoint{x, y}, end, v[0], v[1], v[2], v[3] == 1, v[4] == 1)
			x,y=end.x,end.y
			lastWasC,lastWasQ=false,false
		case 'Q','T':
			p0:=pathPoint{x,y};p1:=point(v[0],v[1]);var p2 pathPoint
			if op=='Q' {
				p2=point(v[2],v[3])
			} else {
				p1=pathPoint{x,y}
				// T follows the same active-subpath rule as S: a
				// closepath boundary prevents control-point reflection.
				if current != nil && lastWasQ {
					p1=reflectPathControlPoint(pathPoint{x, y}, lastQ)
				}
				p2=point(v[0],v[1])
			}
			if !finitePathPoint(p1) || !finitePathPoint(p2) { return nil, fmt.Errorf("path command produced non-finite coordinates") }
			if current==nil {
				if pathPointBudgetExceeded(pointCount, 1) { return nil, ErrDocumentTooComplex }
				paths=append(paths,pathSubpath{points:[]pathPoint{p0},vertices:[]pathPoint{p0},incoming:[]pathPoint{{}},outgoing:[]pathPoint{{}}})
				current=&paths[len(paths)-1]
				pointCount++ // account for the implicit post-close subpath start
				pointsBefore=1
			}
			maxPoints:=len(current.points)+maxSVGPathPoints-pointCount; if err:=flattenQuadratic(&current.points,p0,p1,p2,tolerance,0,maxPoints);err!=nil{return nil,err}
			segmentOut=pathDirection(p0,p1);if segmentOut==(pathPoint{}){segmentOut=pathDirection(p0,p2)};segmentIn=pathDirection(p1,p2);if segmentIn==(pathPoint{}){segmentIn=pathDirection(p0,p2)};x,y=p2.x,p2.y;lastQ=p1;lastWasQ=true;lastWasC=false
		}
		if op != 'M' && op != 'Z' && current != nil && !omitArcSegment {
			endpoint := pathPoint{x, y}
			// Preserve coincident endpoints: SVG requires markers at vertices
			// created by zero-length path segments as well as ordinary segments.
			current.vertices = append(current.vertices, endpoint)
			current.incoming = append(current.incoming, segmentIn)
			current.outgoing = append(current.outgoing, pathPoint{})
			if len(current.outgoing) > 1 {
				current.outgoing[len(current.outgoing)-2] = segmentOut
			}
		}
		if !finitePathPoint(pathPoint{x, y}) {
			return nil, fmt.Errorf("path command produced non-finite coordinates")
		}
		if current != nil {
			for _, p := range current.points[pointsBefore:] {
				if !finitePathPoint(p) {
					return nil, fmt.Errorf("path command produced non-finite coordinates")
				}
			}
			// appendMovePath already accounts for the moveto's initial
			// point. Other commands account only for points appended here.
			if op != 'M' {
				pointCount += len(current.points) - pointsBefore
			}
			if pointCount > maxSVGPathPoints {
				return nil, ErrDocumentTooComplex
			}
		}
	}
	// Implicit line and B茅zier continuations after closepath share their
	// outgoing marker tangent with the closed seam. An arc continuation keeps
	// its analytic tangent on its own subpath: do not replace the closed
	// subpath's initial segment tangent with a chord/ellipse derivative.
	for i := 0; i+1 < len(paths); i++ {
		current, next := &paths[i], &paths[i+1]
		if !current.closed || next.beginsWithMoveTo || next.beginsWithArc || len(current.outgoing) == 0 {
			continue
		}
		var continuation pathPoint
		for _, direction := range next.outgoing {
			if direction != (pathPoint{}) {
				continuation = direction
				break
			}
		}
		if continuation == (pathPoint{}) {
			continue
		}
		current.outgoing[0] = continuation
		current.outgoing[len(current.outgoing)-1] = continuation
	}
	return paths,nil
}




// pathPointBudgetExceeded reports whether adding additional points would
// exceed the aggregate path-point limit. It also rejects invalid counts so
// callers never rely on subtraction that could overflow.
func pathPointBudgetExceeded(pointCount, additional int) bool {
	return pointCount < 0 || pointCount > maxSVGPathPoints ||
		additional < 0 || additional > maxSVGPathPoints-pointCount
}

// appendMovePath records the initial point of a new subpath against the
// same aggregate point budget used by line and curve segments.
func appendMovePath(paths *[]pathSubpath, p pathPoint, pointCount *int) (*pathSubpath, error) {
	if *pointCount >= maxSVGPathPoints {
		return nil, ErrDocumentTooComplex
	}
	*paths = append(*paths, pathSubpath{points: []pathPoint{p}, beginsWithMoveTo: true})
	*pointCount++
	return &(*paths)[len(*paths)-1], nil
}

// pathDirection returns a tangent from from to to. It preserves ordinary
// differences, but normalizes coordinates before subtraction when a finite
// pair of endpoints would otherwise overflow float64. Tangent magnitude is
// not semantically significant; its direction is used for marker orientation.
func pathDirection(from, to pathPoint) pathPoint {
	direction := pathPoint{to.x - from.x, to.y - from.y}
	if finitePathPoint(direction) {
		return direction
	}
	scale := math.Max(math.Max(math.Abs(from.x), math.Abs(from.y)),
		math.Max(math.Abs(to.x), math.Abs(to.y)))
	if scale == 0 || !finitePathPoint(pathPoint{scale, scale}) {
		return pathPoint{}
	}
	return pathPoint{
		x: to.x/scale - from.x/scale,
		y: to.y/scale - from.y/scale,
	}
}

func finitePathPoint(p pathPoint) bool { return !math.IsNaN(p.x) && !math.IsNaN(p.y) && !math.IsInf(p.x,0) && !math.IsInf(p.y,0) }

// correctArcRadii applies the SVG endpoint-to-center radii correction.
// The direct hypot path preserves precision for ordinary inputs. If a ratio
// overflows even though the corrected radii are representable, the logarithmic
// fallback computes rx*lambda and ry*lambda without materializing lambda.
func correctArcRadii(xp, yp, rx, ry float64) (float64, float64, error) {
	if !finitePositive(rx) || !finitePositive(ry) ||
		math.IsNaN(xp) || math.IsInf(xp, 0) ||
		math.IsNaN(yp) || math.IsInf(yp, 0) {
		return 0, 0, fmt.Errorf("invalid arc radii")
	}

	lambda := math.Hypot(xp/rx, yp/ry)
	if !math.IsInf(lambda, 0) && !math.IsNaN(lambda) {
		if lambda > 1 {
			rx *= lambda
			ry *= lambda
		}
		if finitePositive(rx) && finitePositive(ry) {
			return rx, ry, nil
		}
		return 0, 0, fmt.Errorf("invalid corrected arc radii")
	}

	logRatio := func(value, radius float64) float64 {
		if value == 0 {
			return math.Inf(-1)
		}
		return math.Log(math.Abs(value)) - math.Log(radius)
	}
	logX, logY := logRatio(xp, rx), logRatio(yp, ry)
	maxLog := math.Max(logX, logY)
	if math.IsInf(maxLog, -1) || math.IsNaN(maxLog) {
		return 0, 0, fmt.Errorf("invalid arc radii")
	}
	// log(hypot(exp(logX), exp(logY))) remains finite even when
	// either unscaled quotient is larger than the float64 range.
	sum := math.Exp(2*(logX-maxLog)) + math.Exp(2*(logY-maxLog))
	logLambda := maxLog + 0.5*math.Log(sum)
	if logLambda <= 0 {
		return rx, ry, nil
	}
	// Recover each corrected radius from |value|/u where u is the
	// normalized endpoint quotient. The dominant component has u ≈ 1, so
	// this avoids the exp(log(radius)+logLambda) round-trip error that
	// otherwise leaves the corrected radius a few ulps away from its
	// half-chord. Subnormal quotients lose precision, so those axes keep
	// the log-domain product.
	correctedRadius := func(value, radius, logValue float64) float64 {
		if logValue != math.Inf(-1) {
			u := math.Exp(logValue - logLambda)
			if u >= math.Ldexp(1, -1022) && u <= 1 {
				corrected := math.Abs(value) / u
				if finitePositive(corrected) {
					return corrected
				}
			}
		}
		return math.Exp(math.Log(radius) + logLambda)
	}
	correctedRX := correctedRadius(xp, rx, logX)
	correctedRY := correctedRadius(yp, ry, logY)
	if !finitePositive(correctedRX) || !finitePositive(correctedRY) {
		return 0, 0, fmt.Errorf("invalid corrected arc radii")
	}
	return correctedRX, correctedRY, nil
}

func finitePositive(value float64) bool {
	return value > 0 && !math.IsNaN(value) && !math.IsInf(value, 0)
}

func arcCenterOffset(xpn, ypn, rxn, ryn float64, largeArc, sweep bool) (float64, float64, bool) {
	if rxn <= 0 || ryn <= 0 || !finitePositive(rxn) || !finitePositive(ryn) {
		return 0, 0, false
	}
	ux, uy := xpn/rxn, ypn/ryn
	lambda := math.Hypot(ux, uy)
	if math.IsNaN(lambda) || math.IsInf(lambda, 0) || lambda == 0 {
		return 0, 0, false
	}
	// Radius correction makes lambda <= 1. Clamp rounding drift at the
	// boundary, then form the complementary factor without subtracting
	// nearly equal fourth-power terms.
	lambda = math.Min(1, lambda)
	factor := math.Sqrt(math.Max(0, (1-lambda)*(1+lambda)))
	cxpn := rxn * (uy / lambda) * factor
	cypn := -ryn * (ux / lambda) * factor
	if largeArc == sweep {
		cxpn, cypn = -cxpn, -cypn
	}
	if math.IsNaN(cxpn) || math.IsInf(cxpn, 0) || math.IsNaN(cypn) || math.IsInf(cypn, 0) {
		return 0, 0, false
	}
	return cxpn, cypn, true
}

// arcVectorAngle computes the signed angle between two vectors. The
// product residuals retain low-order bits when the cross product is the
// difference of nearly equal products (the common near-collinear case).
func arcVectorAngle(ax, ay, bx, by float64) float64 {
	p, q := ax*by, ay*bx
	pErr := math.FMA(ax, by, -p)
	qErr := math.FMA(ay, bx, -q)
	cross := (p - q) + (pErr - qErr)

	r, s := ax*bx, ay*by
	rErr := math.FMA(ax, bx, -r)
	sErr := math.FMA(ay, by, -s)
	dot := (r + s) + (rErr + sErr)
	return math.Atan2(cross, dot)
}

// arcEndpointTangents returns the analytic direction vectors at the start
// and end of an SVG elliptical arc. Flattened chords are suitable for raster
// geometry but are not the path tangents required for marker orientation.
func arcEndpointTangents(start, end pathPoint, rx, ry, rotation float64, largeArc, sweep bool) (pathPoint, pathPoint) {
	if start == end {
		return pathPoint{}, pathPoint{}
	}
	if rx == 0 || ry == 0 {
		direction := pathDirection(start, end)
		return direction, direction
	}
	phi := math.Mod(rotation, 360) * (math.Pi / 180)
	cosPhi, sinPhi := math.Cos(phi), math.Sin(phi)
	dx, dy := halfDifference(start.x, end.x), halfDifference(start.y, end.y)
	xp := cosPhi*dx + sinPhi*dy
	yp := -sinPhi*dx + cosPhi*dy
	rx, ry = math.Abs(rx), math.Abs(ry)
	rxCorrected, ryCorrected, err := correctArcRadii(xp, yp, rx, ry)
	if err != nil {
		// Radius correction may exceed float64 although the endpoint
		// derivative direction remains representable. At this scale the
		// corrected ellipse is effectively at its diameter limit.
		logRatio := func(value, radius float64) float64 {
			if value == 0 { return math.Inf(-1) }
			return math.Log(math.Abs(value)) - math.Log(radius)
		}
		logX, logY := logRatio(xp, rx), logRatio(yp, ry)
		maxLog := math.Max(logX, logY)
		if math.IsInf(maxLog, -1) || math.IsNaN(maxLog) { return pathPoint{}, pathPoint{} }
		sum := math.Exp(2*(logX-maxLog)) + math.Exp(2*(logY-maxLog))
		logLambda := maxLog + 0.5*math.Log(sum)
		ux, uy := 0.0, 0.0
		if !math.IsInf(logX, -1) { ux = math.Copysign(math.Exp(logX-logLambda), xp) }
		if !math.IsInf(logY, -1) { uy = math.Copysign(math.Exp(logY-logLambda), yp) }
		localXLog, localYLog := math.Inf(-1), math.Inf(-1)
		if uy != 0 { localXLog = math.Log(rx) + math.Log(math.Abs(uy)) }
		if ux != 0 { localYLog = math.Log(ry) + math.Log(math.Abs(ux)) }
		magnitudeLog := math.Max(localXLog, localYLog)
		if math.IsInf(magnitudeLog, -1) || math.IsNaN(magnitudeLog) { return pathPoint{}, pathPoint{} }
		localX, localY := 0.0, 0.0
		if !math.IsInf(localXLog, -1) { localX = -math.Copysign(math.Exp(localXLog-magnitudeLog), uy) }
		if !math.IsInf(localYLog, -1) { localY = math.Copysign(math.Exp(localYLog-magnitudeLog), ux) }
		if !sweep { localX, localY = -localX, -localY }
		startTangent := pathPoint{x: cosPhi*localX - sinPhi*localY, y: sinPhi*localX + cosPhi*localY}
		return startTangent, pathPoint{x: -startTangent.x, y: -startTangent.y}
	}
	scale := math.Max(math.Max(math.Abs(xp), math.Abs(yp)), math.Max(rxCorrected, ryCorrected))
	if scale == 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return pathPoint{}, pathPoint{}
	}
	xpn, ypn := xp/scale, yp/scale
	rxn, ryn := rxCorrected/scale, ryCorrected/scale
	// An extremely eccentric ellipse can lose its minor normalized radius
	// during scaling even though the endpoint chord is exactly a diameter
	// along the major axis. Its endpoint tangents are still well-defined.
	if rxn == 0 && xpn == 0 && math.Abs(ypn) == ryn {
		startSign := -math.Copysign(1, yp)
		if !sweep {
			startSign = -startSign
		}
		startTangent := pathPoint{x: startSign * cosPhi, y: startSign * sinPhi}
		return startTangent, pathPoint{x: -startTangent.x, y: -startTangent.y}
	}
	// A minor chord component can underflow during common-scale
	// normalization even when its original value is representable. Once it
	// is lost, the remaining major-axis geometry is a diameter and its
	// endpoint tangents are vertical in ellipse space.
	majorRadiusScale := math.Max(math.Abs(xpn), rxn)
	minorChordRatio := yp / ryCorrected
	// Log-domain radius correction can round the corrected major radius
	// a few ulps away from the half-chord. Treat that representational
	// discrepancy as the same diameter boundary; exact equality here would
	// fall through and amplify the rounding residual into a spurious
	// horizontal marker tangent.
	diameterTolerance := 128 * (math.Nextafter(1, 2) - 1)
	majorRadiusDelta := math.Abs(math.Abs(xpn) - rxn)
	nearMajorDiameter := majorRadiusScale > 0 &&
		majorRadiusDelta <= diameterTolerance*majorRadiusScale
	if ypn == 0 && nearMajorDiameter && majorRadiusDelta > 0 &&
		(minorChordRatio == 0 || math.Abs(minorChordRatio) <= diameterTolerance) {
		startSign := math.Copysign(1, xp)
		if !sweep {
			startSign = -startSign
		}
		startTangent := pathPoint{x: -startSign * sinPhi, y: startSign * cosPhi}
		return startTangent, pathPoint{x: -startTangent.x, y: -startTangent.y}
	}
	if rxn <= math.Ldexp(1, -1022) || ryn <= math.Ldexp(1, -1022) {
		// Keep the ellipse-space endpoint coordinates in their own scale.
		// Dividing the already-normalized radii can erase a representable
		// minor-axis ratio and incorrectly collapse both marker tangents.
		// halfDifference stores (start-end)/2, which is the SVG
		// endpoint-to-center construction's signed half-chord. Preserve those
		// signs here: negating them reverses both endpoint parameter vectors
		// and therefore points both marker tangents against the ellipse
		// derivative oracle.
		ux, uy := xp/rxCorrected, yp/ryCorrected
		lambda := math.Hypot(ux, uy)
		if !finitePositive(lambda) {
			return pathPoint{}, pathPoint{}
		}
		lambda = math.Min(1, lambda)
		factor := math.Sqrt(math.Max(0, (1-lambda)*(1+lambda)))
		centerX, centerY := (uy/lambda)*factor, -(ux/lambda)*factor
		if largeArc == sweep {
			centerX, centerY = -centerX, -centerY
		}
		startCos, startSin := ux-centerX, uy-centerY
		endCos, endSin := -ux-centerX, -uy-centerY
		tangent := func(cosTheta, sinTheta float64) pathPoint {
			localX, localY := -rxCorrected*sinTheta, ryCorrected*cosTheta
			magnitude := math.Max(math.Abs(localX), math.Abs(localY))
			if magnitude == 0 || math.IsInf(magnitude, 0) || math.IsNaN(magnitude) {
				return pathPoint{}
			}
			localX, localY = localX/magnitude, localY/magnitude
			if !sweep {
				localX, localY = -localX, -localY
			}
			return pathPoint{x: cosPhi*localX - sinPhi*localY, y: sinPhi*localX + cosPhi*localY}
		}
		return tangent(startCos, startSin), tangent(endCos, endSin)
	}
	cx, cy, ok := arcCenterOffset(xpn, ypn, rxn, ryn, largeArc, sweep)
	if !ok {
		return pathPoint{}, pathPoint{}
	}
	ux, uy := (xpn-cx)/rxn, (ypn-cy)/ryn
	vx, vy := (-xpn-cx)/rxn, (-ypn-cy)/ryn
	delta := arcVectorAngle(ux, uy, vx, vy)
	if !sweep && delta > 0 {
		delta -= 2 * math.Pi
	}
	if sweep && delta < 0 {
		delta += 2 * math.Pi
	}
	// The sweep flag determines parameter direction. Do not infer it
	// from a signed angle whose cross product may lose sign information
	// at extreme minor-radius ratios.
	direction := 1.0
	if !sweep {
		direction = -1
	}
	tangent := func(cosTheta, sinTheta float64) pathPoint {
		localX, localY := -rxCorrected*sinTheta, ryCorrected*cosTheta
		return pathPoint{
			x: direction * (cosPhi*localX - sinPhi*localY),
			y: direction * (sinPhi*localX + cosPhi*localY),
		}
	}
	return tangent(ux, uy), tangent(vx, vy)
}

func arcToPoints(start, end pathPoint, rx, ry, rotation float64, largeArc, sweep bool, tolerance float64, maxPoints int) ([]pathPoint, error) {
	if !finitePathPoint(start) || !finitePathPoint(end) ||
		math.IsNaN(rx) || math.IsInf(rx, 0) ||
		math.IsNaN(ry) || math.IsInf(ry, 0) ||
		math.IsNaN(rotation) || math.IsInf(rotation, 0) ||
		math.IsNaN(tolerance) || math.IsInf(tolerance, 0) ||
		tolerance <= 0 || maxPoints < 0 {
		return nil, fmt.Errorf("invalid arc geometry")
	}
	if start == end {
		return nil, nil
	}
	if rx == 0 || ry == 0 {
		if maxPoints < 1 {
			return nil, ErrDocumentTooComplex
		}
		return []pathPoint{end}, nil
	}

	phi := math.Mod(rotation, 360) * (math.Pi / 180)
	cosPhi, sinPhi := math.Cos(phi), math.Sin(phi)
	dx, dy := halfDifference(start.x, end.x), halfDifference(start.y, end.y)
	xp := cosPhi*dx + sinPhi*dy
	yp := -sinPhi*dx + cosPhi*dy
	rx, ry = math.Abs(rx), math.Abs(ry)
	// Correct radii before normalization: dividing a subnormal radius by a
	// much larger coordinate scale can underflow it to zero even though the
	// corrected radius and resulting arc are representable.
	rxCorrected, ryCorrected, correctionErr := correctArcRadii(xp, yp, rx, ry)
	if correctionErr != nil {
		return nil, fmt.Errorf("invalid arc geometry")
	}
	scale := math.Max(math.Max(math.Abs(xp), math.Abs(yp)), math.Max(rxCorrected, ryCorrected))
	if scale == 0 || math.IsNaN(scale) || math.IsInf(scale, 0) {
		return nil, fmt.Errorf("invalid arc geometry")
	}
	xpn, ypn := xp/scale, yp/scale
	rxn, ryn := rxCorrected/scale, ryCorrected/scale
	if rxn < math.Ldexp(1, -1022) || ryn < math.Ldexp(1, -1022) {
		// Keep the center and endpoint angles in dimensionless ellipse space.
		// Normalizing both radii by a shared coordinate scale can erase a
		// nonzero minor radius even though its original value is representable.
		ux, uy := xp/rxCorrected, yp/ryCorrected
		lambda := math.Hypot(ux, uy)
		if !finitePositive(lambda) {
			return nil, fmt.Errorf("invalid arc geometry")
		}
		lambda = math.Min(1, lambda)
		factor := math.Sqrt(math.Max(0, (1-lambda)*(1+lambda)))
		centerX, centerY := (uy/lambda)*factor, -(ux/lambda)*factor
		if largeArc == sweep {
			centerX, centerY = -centerX, -centerY
		}
		startCos, startSin := ux-centerX, uy-centerY
		endCos, endSin := -ux-centerX, -uy-centerY
		theta := math.Atan2(startSin, startCos)
		delta := arcVectorAngle(startCos, startSin, endCos, endSin)
		if !sweep && delta > 0 {
			delta -= 2 * math.Pi
		}
		if sweep && delta < 0 {
			delta += 2 * math.Pi
		}
		radius := math.Max(rxCorrected, ryCorrected)
		if !finitePositive(radius) {
			return nil, fmt.Errorf("invalid arc geometry")
		}
		ratio := math.Min(1, (tolerance/radius)/2)
		maxAngle := 4 * math.Asin(math.Sqrt(ratio))
		if math.IsNaN(maxAngle) || math.IsInf(maxAngle, 0) {
			return nil, fmt.Errorf("invalid arc geometry")
		}
		if maxAngle <= 0 {
			return nil, ErrDocumentTooComplex
		}
		requiredSteps := math.Ceil(math.Abs(delta) / maxAngle)
		if math.IsNaN(requiredSteps) || math.IsInf(requiredSteps, 0) ||
			requiredSteps > float64(maxPoints) {
			return nil, ErrDocumentTooComplex
		}
		steps := int(requiredSteps)
		if steps < 1 {
			steps = 1
		}
		centerLocalX, centerLocalY := rxCorrected*centerX, ryCorrected*centerY
		cx := cosPhi*centerLocalX - sinPhi*centerLocalY + midpoint(start.x, end.x)
		cy := sinPhi*centerLocalX + cosPhi*centerLocalY + midpoint(start.y, end.y)
		if !finitePathPoint(pathPoint{cx, cy}) {
			return nil, fmt.Errorf("invalid arc geometry")
		}
		out := make([]pathPoint, 0, steps)
		for i := 1; i <= steps; i++ {
			a := theta + delta*float64(i)/float64(steps)
			localX, localY := rxCorrected*math.Cos(a), ryCorrected*math.Sin(a)
			point := pathPoint{
				x: cx + cosPhi*localX - sinPhi*localY,
				y: cy + sinPhi*localX + cosPhi*localY,
			}
			if !finitePathPoint(point) {
				return nil, fmt.Errorf("invalid arc geometry")
			}
			out = append(out, point)
		}
		out[len(out)-1] = end
		return out, nil
	}

	cxpn, cypn, centerOK := arcCenterOffset(xpn, ypn, rxn, ryn, largeArc, sweep)
	if !centerOK {
		return nil, fmt.Errorf("invalid arc geometry")
	}
	cxp, cyp := cxpn*scale, cypn*scale
	cx := cosPhi*cxp - sinPhi*cyp + midpoint(start.x, end.x)
	cy := sinPhi*cxp + cosPhi*cyp + midpoint(start.y, end.y)
	if !finitePathPoint(pathPoint{cx, cy}) {
		return nil, fmt.Errorf("invalid arc geometry")
	}

	ux, uy := (xpn-cxpn)/rxn, (ypn-cypn)/ryn
	vx, vy := (-xpn-cxpn)/rxn, (-ypn-cypn)/ryn
	theta := math.Atan2(uy, ux)
	delta := arcVectorAngle(ux, uy, vx, vy)
	if !sweep && delta > 0 {
		delta -= 2 * math.Pi
	}
	if sweep && delta < 0 {
		delta += 2 * math.Pi
	}

	radius := math.Max(rxn, ryn) * scale
	if math.IsNaN(radius) || math.IsInf(radius, 0) || radius <= 0 {
		return nil, fmt.Errorf("invalid arc geometry")
	}
	// Derive the angular step from the sagitta tolerance using asin. The
	// equivalent acos(1-tolerance/radius) loses precision when the ratio is tiny.
	ratio := math.Min(1, (tolerance/radius)/2)
	maxAngle := 4 * math.Asin(math.Sqrt(ratio))
	if math.IsNaN(maxAngle) || math.IsInf(maxAngle, 0) {
		return nil, fmt.Errorf("invalid arc geometry")
	}
	if maxAngle <= 0 {
		return nil, ErrDocumentTooComplex
	}
	requiredSteps := math.Ceil(math.Abs(delta) / maxAngle)
	if math.IsNaN(requiredSteps) || math.IsInf(requiredSteps, 0) ||
		requiredSteps > float64(maxPoints) {
		return nil, ErrDocumentTooComplex
	}
	steps := int(requiredSteps)
	if steps < 1 {
		steps = 1
	}
	out := make([]pathPoint, 0, steps)
	for i := 1; i <= steps; i++ {
		a := theta + delta*float64(i)/float64(steps)
		x := rxn * scale * math.Cos(a)
		y := ryn * scale * math.Sin(a)
		point := pathPoint{
			x: cx + cosPhi*x - sinPhi*y,
			y: cy + sinPhi*x + cosPhi*y,
		}
		if !finitePathPoint(point) {
			return nil, fmt.Errorf("invalid arc geometry")
		}
		out = append(out, point)
	}
	out[len(out)-1] = end
	return out, nil
}



 // svgPathData resolves the SVG 2 CSS Geometry Properties "d" value.
 // Legacy path-data attributes remain accepted; CSS path() values are unquoted
 // with the shared CSS string decoder before entering the SVG path tokenizer.
 func svgPathData(n *svgNode) (string, error) {
  if n == nil { return "", nil }
  cssValue := hasCSSDProperty(n)
  raw := strings.TrimSpace(nodeProperty(n, "d"))
  if cssValue {
   resolved, resolveErr := resolveCSSVariables(n, raw)
   if resolveErr != nil { return "", nil }
   raw = strings.TrimSpace(resolved)
   switch strings.ToLower(raw) {
   case "", "none", "initial", "unset", "revert":
    return "", nil
   case "inherit":
    if n.parent == nil { return "", nil }
    return svgPathData(n.parent)
   case "revert-layer":
    return "", fmt.Errorf("CSS d revert-layer requires layer-aware cascade resolution")
   }
   if len(raw) < 6 || !strings.EqualFold(raw[:5], "path(") || raw[len(raw)-1] != ')' { return "", nil }
   body := strings.TrimSpace(raw[5:len(raw)-1])
   if len(body) < 2 { return "", nil }
   quote := body[0]
   if (quote != '"' && quote != '\'') || body[len(body)-1] != quote { return "", nil }
   decoded, ok := decodeCSSString(body[1:len(body)-1])
   if !ok { return "", nil }
   return decoded, nil
  }
  // SVG presentation attributes retain their legacy path-data grammar.
  if strings.EqualFold(raw, "none") { return "", nil }
  return raw, nil
}

// svgPathLengthScale returns the author-to-user distance scale specified by
// the computed path-length property. Invalid, non-positive, or unrepresentable
// author lengths leave the path uncalibrated.
func svgPathLengthScale(raw string, paths []pathSubpath) float64 {
	if strings.TrimSpace(raw) == "" {
		return 1
	}
	authorLength, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
	if err != nil || !finiteMatrixValue(authorLength) || authorLength <= 0 {
		return 1
	}
	actualLength := 0.0
	for _, subpath := range paths {
		points := subpath.points
		for i := 1; i < len(points); i++ {
			actualLength += math.Hypot(points[i].x-points[i-1].x, points[i].y-points[i-1].y)
			if !finiteMatrixValue(actualLength) {
				return 1
			}
		}
		if subpath.closed && len(points) > 1 && points[len(points)-1] != points[0] {
			actualLength += math.Hypot(points[0].x-points[len(points)-1].x, points[0].y-points[len(points)-1].y)
			if !finiteMatrixValue(actualLength) {
				return 1
			}
		}
	}
	if actualLength <= 0 {
		return 0
	}
	scale := actualLength / authorLength
	if !finiteMatrixValue(scale) || scale < 0 {
		return 1
	}
	return scale
}


 // svgComputedPathLength resolves the non-inherited SVG path-length value. SVG 1.1 requires pathLength to be strictly positive.
 // The XML pathLength presentation attribute is mapped to this property and
 // therefore loses to author CSS declarations in the normal cascade.
 func svgComputedPathLength(n *svgNode, style svgStyle) (float64, bool) {
  if n == nil { return 0, false }
  raw, ok := styleProperty(n, "path-length")
  if !ok { return 0, false }
  raw = strings.TrimSpace(raw)
  switch strings.ToLower(raw) {
  case "", "none", "initial", "unset", "revert", "revert-layer":
   return 0, false
  case "inherit":
   return svgComputedPathLength(n.parent, style)
  }
  resolved, valid := resolveCSSCustomPropertiesWithFallbacks(n, style.customPropertyFallback, raw, 0)
  if !valid { return 0, false }
  resolved = strings.TrimSpace(resolved)
  if strings.Contains(resolved, "%") { return 0, false }
  if strings.Contains(strings.ToLower(raw), "var(") && !validSVGPathLengthCSSValue(resolved) {
   return 0, false
  }
  value := svgStrokeLength(resolved, math.NaN(), style)
  if !finiteMatrixValue(value) || value <= 0 { return 0, false }
  return value, true
 }

// svgGeometrySamplingTolerance keeps the ordinary raster tessellation budget
// unless path-length computes to a valid positive CSS length.
func svgGeometrySamplingTolerance(n *svgNode, style svgStyle) float64 {
	if _, ok := svgComputedPathLength(n, style); ok {
		return 0.01
	}
	return 0.25
}

// svgPathLengthMeasurementPaths attempts a tighter, measurement-only parse.
// If that pass exceeds parser limits, callers retain the already parsed
// render geometry so a precision optimization cannot make rendering fail.
func svgPathLengthMeasurementPaths(data string, tolerance float64, renderPaths []pathSubpath, parse func(string, float64) ([]pathSubpath, error)) ([]pathSubpath, bool) {
	measured, err := parse(data, tolerance)
	if err != nil {
		return renderPaths, false
	}
	return measured, true
}

func svgStrokeStyleWithPathLength(n *svgNode, style svgStyle, lengthPaths []pathSubpath, transform matrix) svgStyle {
	pathLength, hasPathLength := svgComputedPathLength(n, style)
	if !hasPathLength {
		return style
	}
	// non-scaling-stroke computes dash positions in host coordinates. Use the
	// same transformed geometry for pathLength calibration.
	if style.nonScalingStroke {
		hostLengthPaths := make([]pathSubpath, len(lengthPaths))
		for i, sub := range lengthPaths {
			hostPoints := make([]pathPoint, len(sub.points))
			for j, point := range sub.points {
				x, y := transform.point(point.x, point.y)
				hostPoints[j] = pathPoint{x, y}
			}
			hostLengthPaths[i] = pathSubpath{points: hostPoints, closed: sub.closed}
		}
		lengthPaths = hostLengthPaths
	}
	dashScale := svgPathLengthScale(strconv.FormatFloat(pathLength, 'g', -1, 64), lengthPaths)
	if dashScale == 1 {
		return style
	}
	scaled := append([]float64(nil), style.dashArray...)
	validScale := true
	for i, value := range scaled {
		unscaledPart := 0.0
		if i < len(style.dashArrayPathLengthUnscaled) {
			unscaledPart = style.dashArrayPathLengthUnscaled[i]
		}
		if math.IsInf(dashScale, 1) {
			if value == unscaledPart {
				scaled[i] = unscaledPart
			} else {
				scaled[i] = math.Inf(1)
			}
		} else {
			scaled[i] = (value-unscaledPart)*dashScale + unscaledPart
		}
		if math.IsNaN(scaled[i]) || scaled[i] < 0 {
			validScale = false
			break
		}
	}
	scaledOffset := style.dashOffset
	if style.dashOffsetPathLengthScale {
		unscaledOffset := style.dashOffsetPathLengthUnscaled
		if math.IsInf(dashScale, 1) {
			absoluteOffset := scaledOffset - unscaledOffset
			switch {
			case absoluteOffset == 0:
				scaledOffset = unscaledOffset
			case absoluteOffset > 0:
				scaledOffset = math.Inf(1)
			default:
				scaledOffset = math.Inf(-1)
			}
		} else {
			scaledOffset = (scaledOffset-unscaledOffset)*dashScale + unscaledOffset
		}
	}
	if validScale && !math.IsNaN(scaledOffset) {
		style.dashArray = scaled
		style.dashOffset = scaledOffset
	}
	return style
}

func renderPathElement(dst *image.RGBA,n *svgNode,s svgStyle,m matrix,gradients map[string]*svgGradient,patterns map[string]*svgPattern) error {
 scale:=matrixMaxScale(m)
 data,err:=svgPathData(n)
 if err!=nil{return fmt.Errorf("invalid path data: %w",err)}
 paths,err:=parsePathWithTolerance(data,0.25/scale)
 if err!=nil{return fmt.Errorf("invalid path data: %w",err)}
 floatPaths:=make([][]pathPoint,len(paths))
 for pathIndex,sub:=range paths {
  if len(sub.points)==0{continue}
  fp:=make([]pathPoint,len(sub.points))
  for i,p:=range sub.points{x,y:=m.point(p.x,p.y);fp[i]=pathPoint{x,y}}
  floatPaths[pathIndex]=fp
 }
 paint:=resolveSVGPaint(s,gradients,patterns)
 if paint!=nil {
  bounds, boundsErr := exactPathBounds(data)
  if boundsErr != nil { return fmt.Errorf("invalid path bounds: %w", boundsErr) }
  if bounds.usable() {
   rasterizeFloatPaint(dst,floatPaths,s.fillRule,func(x,y float64) color.Color {
    return withOpacity(paint.colorAt(x,y,bounds,m),s.opacity*s.fillOpacity)
   })
  }
 }
 lengthPaths := paths
 _, hasPathLength := svgComputedPathLength(n, s)
 if scale > 0 && finiteMatrixValue(scale) && hasPathLength {
  // Measure author distance more tightly than the display tessellation.
  // If the tighter pass exceeds the bounded path budget, retain the normal
  // render tessellation rather than rejecting an otherwise renderable path.
  lengthPaths, _ = svgPathLengthMeasurementPaths(data, svgGeometrySamplingTolerance(n, s)/scale, paths, parsePathWithTolerance)
 }
 strokeStyle := svgStrokeStyleWithPathLength(n, s, lengthPaths, m)
 for _,sub:=range paths {
  if len(sub.points)==0 {continue}
  renderStrokePaint(dst,sub.points,sub.closed,strokeStyle,m,gradients,patterns)
 }

 return nil
}


func addQuadraticExtremaBounds(b *floatBounds, p0, p1, p2 pathPoint) bool {
	b.addPoint(p0.x, p0.y)
	b.addPoint(p2.x, p2.y)
	for axis := 0; axis < 2; axis++ {
		v0, v1, v2 := p0.x, p1.x, p2.x
		if axis == 1 {
			v0, v1, v2 = p0.y, p1.y, p2.y
		}
		scale := math.Max(math.Abs(v0), math.Max(math.Abs(v1), math.Abs(v2)))
		if scale == 0 {
			continue
		}
		a, c, d := v0/scale, v1/scale, v2/scale
		den := a - 2*c + d
		if den == 0 {
			continue
		}
		t := (a - c) / den
		if math.IsNaN(t) || math.IsInf(t, 0) {
			return false
		}
		if t > 0 && t < 1 {
			u := 1 - t
			x := (u*u)*p0.x + (2*u*t)*p1.x + (t*t)*p2.x
			y := (u*u)*p0.y + (2*u*t)*p1.y + (t*t)*p2.y
			if !finitePathPoint(pathPoint{x, y}) {
				return false
			}
			b.addPoint(x, y)
		}
	}
	return true
}

func addCubicExtremaBounds(b *floatBounds, p0, p1, p2, p3 pathPoint) bool {
	b.addPoint(p0.x, p0.y)
	b.addPoint(p3.x, p3.y)
	for axis := 0; axis < 2; axis++ {
		v0, v1, v2, v3 := p0.x, p1.x, p2.x, p3.x
		if axis == 1 {
			v0, v1, v2, v3 = p0.y, p1.y, p2.y, p3.y
		}
		scale := math.Max(math.Max(math.Abs(v0), math.Abs(v1)), math.Max(math.Abs(v2), math.Abs(v3)))
		if scale == 0 {
			continue
		}
		// The derivative is quadratic. Normalize first so coefficient and
		// discriminant arithmetic remains bounded for extreme finite inputs.
		a0, a1, a2, a3 := v0/scale, v1/scale, v2/scale, v3/scale
		a := -a0 + 3*a1 - 3*a2 + a3
		bb := 2 * (a0 - 2*a1 + a2)
		c := a1 - a0
		roots := [2]float64{}
		rootCount := 0
		if a == 0 {
			if bb != 0 {
				roots[0] = -c / bb
				rootCount = 1
			}
		} else {
			d := math.FMA(bb, bb, -4*a*c)
			if math.IsNaN(d) || math.IsInf(d, 0) {
				return false
			}
			if d >= 0 {
				sqrtD := math.Sqrt(d)
				q := -0.5 * (bb + math.Copysign(sqrtD, bb))
				if q == 0 {
					roots[0] = -bb / (2 * a)
					rootCount = 1
				} else {
					roots[0], roots[1] = q/a, c/q
					rootCount = 2
				}
			}
		}
		for i := 0; i < rootCount; i++ {
			t := roots[i]
			if math.IsNaN(t) || math.IsInf(t, 0) {
				return false
			}
			if t <= 0 || t >= 1 {
				continue
			}
			u := 1 - t
			x := (u*u*u)*p0.x + (3*u*u*t)*p1.x + (3*u*t*t)*p2.x + (t*t*t)*p3.x
			y := (u*u*u)*p0.y + (3*u*u*t)*p1.y + (3*u*t*t)*p2.y + (t*t*t)*p3.y
			if !finitePathPoint(pathPoint{x, y}) {
				return false
			}
			b.addPoint(x, y)
		}
	}
	return true
}

func exactPathBounds(data string) (floatBounds,error) {
	var bounds floatBounds
	tokens,err:=tokenizePath(data);if err!=nil{return bounds,err}
	x,y,startX,startY:=0.0,0.0,0.0,0.0
	var command byte
	hasMoveTo := false
	var lastC,lastQ pathPoint
	lastWasC,lastWasQ:=false,false
	i:=0
	for i<len(tokens) {
		if tokens[i].isCommand {command=tokens[i].command;i++}
		if command==0{return bounds,fmt.Errorf("path data is missing a command")}
		upper:=command>='A'&&command<='Z';op:=command;if !upper{op-=32};relative:=!upper
		if !hasMoveTo && op != 'M' {
			return bounds, fmt.Errorf("path data must begin with moveto command")
		}
		if op=='Z' {bounds.addPoint(startX,startY);x,y=startX,startY;lastWasC,lastWasQ=false,false;command=0;continue}
		count:=0
		switch op {case 'M','L','T':count=2;case 'H','V':count=1;case 'C':count=6;case 'S','Q':count=4;case 'A':count=7;default:return bounds,fmt.Errorf("unsupported path command %q",command)}
		if i+count>len(tokens){return bounds,fmt.Errorf("incomplete %c path command",command)}
		var values [7]float64
		v:=values[:count]
        for j:=0;j<count;j++ { if tokens[i+j].isCommand { return bounds,fmt.Errorf("incomplete %c path command",command) }; v[j]=tokens[i+j].value }; i+=count
		point:=func(a,b float64)pathPoint{if relative{return pathPoint{x+a,y+b}};return pathPoint{a,b}}
		switch op {
		case 'M':
			hasMoveTo = true
			p:=point(v[0],v[1]);x,y=p.x,p.y;startX,startY=x,y;bounds.addPoint(x,y);if relative{command='l'}else{command='L'}
		case 'L':
			p:=point(v[0],v[1]);x,y=p.x,p.y;bounds.addPoint(x,y)
		case 'H':
			if relative{x+=v[0]}else{x=v[0]};bounds.addPoint(x,y)
		case 'V':
			if relative{y+=v[0]}else{y=v[0]};bounds.addPoint(x,y)
		case 'C','S':
			p0:=pathPoint{x,y};p1:=pathPoint{x,y}
			if op=='C' {p1=point(v[0],v[1]);p2:=point(v[2],v[3]);p3:=point(v[4],v[5]);if !finitePathPoint(p1)||!finitePathPoint(p2)||!finitePathPoint(p3){return bounds,fmt.Errorf("invalid path bounds geometry")};if !addCubicExtremaBounds(&bounds,p0,p1,p2,p3) { return bounds,fmt.Errorf("invalid path bounds geometry") };lastC=p2;x,y=p3.x,p3.y
			} else {if lastWasC{p1=reflectPathControlPoint(pathPoint{x, y}, lastC)};p2:=point(v[0],v[1]);p3:=point(v[2],v[3]);if !finitePathPoint(p1)||!finitePathPoint(p2)||!finitePathPoint(p3){return bounds,fmt.Errorf("invalid path bounds geometry")};if !addCubicExtremaBounds(&bounds,p0,p1,p2,p3) { return bounds,fmt.Errorf("invalid path bounds geometry") };lastC=p2;x,y=p3.x,p3.y}
			lastWasC=true;lastWasQ=false
		case 'Q','T':
			p0:=pathPoint{x,y};p1:=point(v[0],v[1]);var p2 pathPoint
			if op=='Q'{p2=point(v[2],v[3])}else{p1=pathPoint{x,y};if lastWasQ{p1=reflectPathControlPoint(pathPoint{x, y}, lastQ)};p2=point(v[0],v[1])}
			if !finitePathPoint(p1)||!finitePathPoint(p2){return bounds,fmt.Errorf("invalid path bounds geometry")};if !addQuadraticExtremaBounds(&bounds,p0,p1,p2) { return bounds,fmt.Errorf("invalid path bounds geometry") };x,y=p2.x,p2.y;lastQ=p1;lastWasQ=true;lastWasC=false
		case 'A':
			if (v[3]!=0&&v[3]!=1)||(v[4]!=0&&v[4]!=1){return bounds,fmt.Errorf("arc flags must be 0 or 1")}
			end:=point(v[5],v[6]);if arcErr:=exactArcBounds(&bounds,pathPoint{x,y},end,v[0],v[1],v[2],v[3]==1,v[4]==1);arcErr!=nil{return bounds,arcErr};x,y=end.x,end.y;lastWasC,lastWasQ=false,false
		}
		if !finitePathPoint(pathPoint{x,y}) { return bounds,fmt.Errorf("invalid path bounds geometry") }
		if op!='C'&&op!='S'&&op!='Q'&&op!='T'{lastWasC,lastWasQ=false,false}
	}
	return bounds,nil
}

func normalizeAngle(a float64) float64 {
	for a<0 {a+=2*math.Pi}
	for a>=2*math.Pi {a-=2*math.Pi}
	return a
}

func angleWithinSweep(angle,start,delta float64) bool {
	const eps=1e-10
	if delta>=0 {return normalizeAngle(angle-start)<=delta+eps}
	return normalizeAngle(start-angle)<=-delta+eps
}

// exactArcBounds computes the extrema of an SVG elliptical arc from its
// center parameterization, rather than approximating the arc with line segments.
func exactArcBounds(bounds *floatBounds, start, end pathPoint, rx, ry, rotation float64, largeArc, sweep bool) error {
	if !finitePathPoint(start) || !finitePathPoint(end) ||
		math.IsNaN(rx) || math.IsInf(rx, 0) ||
		math.IsNaN(ry) || math.IsInf(ry, 0) ||
		math.IsNaN(rotation) || math.IsInf(rotation, 0) {
		return fmt.Errorf("invalid arc bounds geometry")
	}
	bounds.addPoint(start.x, start.y)
	bounds.addPoint(end.x, end.y)
	if rx == 0 || ry == 0 || start == end {
		return nil
	}

	phi := math.Mod(rotation, 360) * (math.Pi / 180)
	cp, sp := math.Cos(phi), math.Sin(phi)
	dx, dy := halfDifference(start.x, end.x), halfDifference(start.y, end.y)
	xp := cp*dx + sp*dy
	yp := -sp*dx + cp*dy
	rx, ry = math.Abs(rx), math.Abs(ry)

	// Correct radii before normalization so subnormal inputs are not rounded
	// to zero when the endpoint coordinates use a much larger scale.
	rxCorrected, ryCorrected, correctionErr := correctArcRadii(xp, yp, rx, ry)
	if correctionErr != nil {
		return fmt.Errorf("invalid arc bounds geometry")
	}
	// Normalize before squaring to keep the center and extrema calculations
	// bounded for large finite coordinates.
	scale := math.Max(math.Max(math.Abs(xp), math.Abs(yp)), math.Max(rxCorrected, ryCorrected))
	if scale == 0 || math.IsInf(scale, 0) || math.IsNaN(scale) {
		return fmt.Errorf("invalid arc bounds geometry")
	}
	xpn, ypn := xp/scale, yp/scale
	rxn, ryn := rxCorrected/scale, ryCorrected/scale
	if rxn == 0 || ryn == 0 {
		return fmt.Errorf("invalid arc bounds geometry")
	}

	cxpn, cypn, centerOK := arcCenterOffset(xpn, ypn, rxn, ryn, largeArc, sweep)
	if !centerOK {
		return fmt.Errorf("invalid arc bounds geometry")
	}
	cxp, cyp := cxpn*scale, cypn*scale
	cx := cp*cxp - sp*cyp + midpoint(start.x, end.x)
	cy := sp*cxp + cp*cyp + midpoint(start.y, end.y)
	if !finitePathPoint(pathPoint{cx, cy}) {
		return fmt.Errorf("invalid arc bounds geometry")
	}

	ux, uy := (xpn-cxpn)/rxn, (ypn-cypn)/ryn
	vx, vy := (-xpn-cxpn)/rxn, (-ypn-cypn)/ryn
	theta := math.Atan2(uy, ux)
	// Keep the analytic bounds walker in lockstep with arcToPoints:
	// compensated products preserve the signed angle for nearly collinear
	// endpoint vectors where a single FMA still loses the second product's
	// rounding residual.
	delta := arcVectorAngle(ux, uy, vx, vy)
	if !sweep && delta > 0 {
		delta -= 2 * math.Pi
	}
	if sweep && delta < 0 {
		delta += 2 * math.Pi
	}

	candidates := [4]float64{
		math.Atan2(-sp*ryn, cp*rxn),
		math.Atan2(-sp*ryn, cp*rxn) + math.Pi,
		math.Atan2(ryn*cp, rxn*sp),
		math.Atan2(ryn*cp, rxn*sp) + math.Pi,
	}
	for _, a := range candidates {
		if !angleWithinSweep(a, theta, delta) {
			continue
		}
		x := cx + cp*rxn*scale*math.Cos(a) - sp*ryn*scale*math.Sin(a)
		y := cy + sp*rxn*scale*math.Cos(a) + cp*ryn*scale*math.Sin(a)
		if !finitePathPoint(pathPoint{x, y}) {
			return fmt.Errorf("invalid arc bounds geometry")
		}
		bounds.addPoint(x, y)
	}
	return nil
}
