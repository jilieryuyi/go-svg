package svg2image

import (
	"image"
	"image/color"
	"math"
	"sort"
	"strings"
)

type gradientStop struct {
	offset float64
	col color.NRGBA
}

type svgGradient struct {
	kind string
	inheritanceDepth int
	cx,cy,r,fx,fy float64
	id string
	x1,y1,x2,y2 float64
	units string
	spread string
	transform matrix
	stops []gradientStop
	pattern *svgPattern
}

func parseGradientNumber(raw string, fallback float64) float64 {
	raw=strings.TrimSpace(raw)
	if strings.HasSuffix(raw,"%") { return number(strings.TrimSpace(strings.TrimSuffix(raw,"%")),fallback*100)/100 }
	return number(raw,fallback)
}

func parseGradients(root *svgNode) map[string]*svgGradient {
	nodes:=make(map[string]*svgNode)
	patterns:=make(map[string]*svgNode)
	var collect func(*svgNode)
	collect=func(n *svgNode) {
		if (n.name=="linearGradient"||n.name=="radialGradient") && n.attrs["id"]!="" {
			nodes[n.attrs["id"]]=n
		}
		if n.name=="pattern" && n.attrs["id"]!="" { patterns[n.attrs["id"]]=n }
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
		href:=strings.TrimSpace(n.attrs["href"])
		if href=="" { href=strings.TrimSpace(n.attrs["xlink:href"]) }
		parentID:=strings.TrimPrefix(strings.Trim(href,"'\""),"#")
		if parentID!="" && parentID!=href { parent=resolve(parentID,depth+1); if nodes[parentID]!=nil && parent==nil { return nil } }

		kind:=n.name
		if kind=="" && parent!=nil { kind=parent.kind }
		g:=&svgGradient{ id:id,kind:kind,x1:0,y1:0,x2:1,y2:0,cx:.5,cy:.5,r:.5,fx:.5,fy:.5,units:"objectBoundingBox",spread:"pad",transform:identity() }
		if parent!=nil {
			g.inheritanceDepth=parent.inheritanceDepth+1
			if g.inheritanceDepth>=maxSVGReferenceDepth { return nil }
			g.kind=parent.kind
			g.x1,g.y1,g.x2,g.y2=parent.x1,parent.y1,parent.x2,parent.y2
			g.cx,g.cy,g.r,g.fx,g.fy=parent.cx,parent.cy,parent.r,parent.fx,parent.fy
			g.units,g.spread,g.transform=parent.units,parent.spread,parent.transform
			g.stops=append([]gradientStop(nil),parent.stops...)
		}
		if n.name=="linearGradient"||n.name=="radialGradient" { g.kind=n.name }
		if v,ok:=n.attrs["gradientUnits"];ok { g.units=v }
		if v,ok:=n.attrs["spreadMethod"];ok { g.spread=v }
		if v,ok:=n.attrs["gradientTransform"];ok {
			m,err:=parseTransformList(v);if err!=nil{return nil};g.transform=m
		}
		for key,target:=range map[string]*float64{"x1":&g.x1,"y1":&g.y1,"x2":&g.x2,"y2":&g.y2,"cx":&g.cx,"cy":&g.cy,"r":&g.r,"fx":&g.fx,"fy":&g.fy} {
			if v,ok:=n.attrs[key];ok { *target=parseGradientNumber(v,*target) }
		}
		if _,ok:=n.attrs["cx"];ok { if _,hasFX:=n.attrs["fx"];!hasFX {g.fx=g.cx} }
		if _,ok:=n.attrs["cy"];ok { if _,hasFY:=n.attrs["fy"];!hasFY {g.fy=g.cy} }
		hasOwnStops:=false
		for _,child:=range n.children { if child.name=="stop" {hasOwnStops=true;break} }
		if hasOwnStops {
			g.stops=nil
			for _,child:=range n.children {
				if child.name!="stop" {continue}
				offset:=parseGradientNumber(child.attrs["offset"],0)
				offset=math.Max(0,math.Min(1,offset))
				if len(g.stops)>0 && offset<g.stops[len(g.stops)-1].offset {offset=g.stops[len(g.stops)-1].offset}
				raw:=child.attrs["stop-color"];if raw=="" {raw="black"}
				stopColor:=parseColor(raw);if stopColor==nil {stopColor=color.Black}
				c:=color.NRGBAModel.Convert(stopColor).(color.NRGBA)
				opacity:=number(child.attrs["stop-opacity"],1)
				if style:=child.attrs["style"];style!="" {
					for _,decl:=range strings.Split(style,";") {
						p:=strings.SplitN(decl,":",2);if len(p)!=2 {continue}
						k,v:=strings.TrimSpace(p[0]),strings.TrimSpace(p[1])
						switch k {
						case "stop-color":
							stopColor=parseColor(v);if stopColor==nil {stopColor=color.Black}
							c=color.NRGBAModel.Convert(stopColor).(color.NRGBA)
						case "stop-opacity": opacity=number(v,1)
						}
					}
				}
				opacity=math.Max(0,math.Min(1,opacity))
				c.A=uint8(float64(c.A)*opacity+0.5)
				g.stops=append(g.stops,gradientStop{offset,c})
			}
		}
		resolved[id]=g
		return g
	}
	for id:=range nodes { resolve(id,0) }
	ids:=make(map[string]*svgNode)
	var collectIDs func(*svgNode)
	collectIDs=func(n *svgNode) { if id:=n.attrs["id"];id!="" { ids[id]=n }; for _,child:=range n.children { collectIDs(child) } }
	collectIDs(root)
	patternPixels := 0
	patternCount := 0
	patternIDs := make([]string, 0, len(patterns))
	for id := range patterns { patternIDs = append(patternIDs, id) }
	sort.Strings(patternIDs)
	for _, id := range patternIDs {
		node := patterns[id]
		if patternCount >= 64 { break }
		p:=buildPatternTile(node,resolved,ids)
		if p == nil { continue }
		pixels := p.tile.Bounds().Dx() * p.tile.Bounds().Dy()
		if pixels > (4<<20)-patternPixels { continue }
		patternPixels += pixels
		patternCount++
		resolved[id]=&svgGradient{id:id,pattern:p,transform:identity(),units:"userSpaceOnUse",spread:"pad",stops:[]gradientStop{{0,color.NRGBA{A:255}}}}
	}
	return resolved
}
func (g *svgGradient) sample(x,y float64,bounds image.Rectangle,m matrix) color.Color {
	if g==nil{return nil}
	if g.pattern!=nil { return g.pattern.sample(x,y,bounds,m) }
	if len(g.stops)==0{return nil}
	base:=m
	if g.units=="objectBoundingBox" {
		w,h:=float64(bounds.Dx()),float64(bounds.Dy());if w==0||h==0{return nil}
		base=m.mul(matrix{a:w,d:h,e:float64(bounds.Min.X),f:float64(bounds.Min.Y)})
	} else if g.units!="userSpaceOnUse" {return nil}
	base=base.mul(g.transform)
	inv,ok:=base.inverse();if !ok{return nil}
	lx,ly:=inv.point(x,y)
	x1,y1,x2,y2:=g.x1,g.y1,g.x2,g.y2
	if g.units=="objectBoundingBox" { // percentages and unit coordinates share the normalized box.
	} 
	t:=0.0
	if g.kind=="radialGradient" {
		if g.r<=0{return nil}
		dx,dy:=lx-g.fx,ly-g.fy
		a:=dx*dx+dy*dy
		if a>1e-20 {
			fcx,fcy:=g.fx-g.cx,g.fy-g.cy
			b:=2*(dx*fcx+dy*fcy)
			c:=fcx*fcx+fcy*fcy-g.r*g.r
			disc:=b*b-4*a*c
			if disc>=0 {
				hit:=(-b+math.Sqrt(disc))/(2*a)
				if hit>1e-20 {t=1/hit}
			}
		}
	} else {
		dx,dy:=x2-x1,y2-y1;den:=dx*dx+dy*dy
		if den>1e-20 {t=((lx-x1)*dx+(ly-y1)*dy)/den}
	}
	switch g.spread {case "repeat":t=t-math.Floor(t);case "reflect":q:=math.Mod(t,2);if q<0{q+=2};if q>1{t=2-q}else{t=q};default:if t<0{t=0};if t>1{t=1}}
	if t<=g.stops[0].offset{return g.stops[0].col}
	for i:=1;i<len(g.stops);i++ {a,b:=g.stops[i-1],g.stops[i];if t<=b.offset {span:=b.offset-a.offset;u:=0.0;if span>0{u=(t-a.offset)/span};return color.NRGBA{lerp8(a.col.R,b.col.R,u),lerp8(a.col.G,b.col.G,u),lerp8(a.col.B,b.col.B,u),lerp8(a.col.A,b.col.A,u)}}}
	return g.stops[len(g.stops)-1].col
}

func lerp8(a,b uint8,t float64) uint8 {v:=float64(a)+(float64(b)-float64(a))*t;return uint8(math.Max(0,math.Min(255,math.Round(v))))}

func (m matrix) inverse() (matrix,bool) {
	det:=m.a*m.d-m.b*m.c;if math.Abs(det)<1e-15||math.IsNaN(det)||math.IsInf(det,0){return matrix{},false}
	a,d:=m.d/det,m.a/det;b,c:=-m.b/det,-m.c/det
	return matrix{a:a,b:b,c:c,d:d,e:-(a*m.e+c*m.f),f:-(b*m.e+d*m.f)},true
}

func fillFloatSubpathsGradient(dst *image.RGBA, paths [][]pathPoint, g *svgGradient, bounds image.Rectangle, m matrix, opacity float64, rule string) {
	if g == nil || len(paths) == 0 {
		return
	}
	rasterizeFloatPaint(dst, paths, rule, func(x, y float64) color.Color {
		return withOpacity(g.sample(x, y, bounds, m), opacity)
	})
}

func parseGradientReference(raw string) string {
	raw=strings.TrimSpace(raw);if !strings.HasPrefix(raw,"url(")||!strings.HasSuffix(raw,")"){return ""}
	v:=strings.TrimSpace(raw[4:len(raw)-1]);v=strings.Trim(v,"'\"")
	if strings.HasPrefix(v,"#"){return strings.TrimPrefix(v,"#")}
	return ""
}

