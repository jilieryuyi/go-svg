package svg2image

import (
	"image"
	"image/color"
	"math"
	"strings"
)

type gradientStop struct {
	offset float64
	col color.NRGBA
}

type svgGradient struct {
	kind string
	cx,cy,r,fx,fy float64
	id string
	x1,y1,x2,y2 float64
	units string
	spread string
	transform matrix
	stops []gradientStop
}

func parseGradientNumber(raw string, fallback float64) float64 {
	raw=strings.TrimSpace(raw)
	if strings.HasSuffix(raw,"%") { return number(strings.TrimSpace(strings.TrimSuffix(raw,"%")),fallback*100)/100 }
	return number(raw,fallback)
}

func parseGradients(root *svgNode) map[string]*svgGradient {
	out:=make(map[string]*svgGradient)
	var walk func(*svgNode)
	walk=func(n *svgNode) {
		if n.name=="linearGradient"||n.name=="radialGradient" {
			id:=n.attrs["id"]
			if id!="" {
				g:=&svgGradient{id:id,kind:n.name,x1:0,y1:0,x2:1,y2:0,cx:.5,cy:.5,r:.5,fx:.5,fy:.5,units:"objectBoundingBox",spread:"pad",transform:identity()}
				if v:=n.attrs["gradientUnits"];v!="" {g.units=v}
				if v:=n.attrs["spreadMethod"];v!="" {g.spread=v}
				if v:=n.attrs["x1"];v!="" {g.x1=parseGradientNumber(v,0)}
				if v:=n.attrs["cx"];v!="" {g.cx=parseGradientNumber(v,.5);g.fx=g.cx}
				if v:=n.attrs["cy"];v!="" {g.cy=parseGradientNumber(v,.5);g.fy=g.cy}
				if v:=n.attrs["r"];v!="" {g.r=parseGradientNumber(v,.5)}
				if v:=n.attrs["fx"];v!="" {g.fx=parseGradientNumber(v,g.cx)}
				if v:=n.attrs["fy"];v!="" {g.fy=parseGradientNumber(v,g.cy)}
				if v:=n.attrs["y1"];v!="" {g.y1=parseGradientNumber(v,0)}
				if v:=n.attrs["x2"];v!="" {g.x2=parseGradientNumber(v,1)}
				if v:=n.attrs["y2"];v!="" {g.y2=parseGradientNumber(v,0)}
				if v:=n.attrs["gradientTransform"];v!="" {if m,err:=parseTransformList(v);err==nil {g.transform=m}}
				for _,child:=range n.children {if child.name=="stop" {
					offset:=parseGradientNumber(child.attrs["offset"],0)
					if offset<0 {offset=0};if offset>1 {offset=1}
					raw:=child.attrs["stop-color"];if raw=="" {raw="black"}
					stopColor:=parseColor(raw);if stopColor==nil {stopColor=color.Black};c:=color.NRGBAModel.Convert(stopColor).(color.NRGBA)
					opacity:=number(child.attrs["stop-opacity"],1)
					if style:=child.attrs["style"];style!="" {for _,decl:=range strings.Split(style,";"){p:=strings.SplitN(decl,":",2);if len(p)!=2{continue};k,v:=strings.TrimSpace(p[0]),strings.TrimSpace(p[1]);switch k{case "stop-color":stopColor:=parseColor(v);if stopColor==nil {stopColor=color.Black};c=color.NRGBAModel.Convert(stopColor).(color.NRGBA);case "stop-opacity":opacity=number(v,1)}}}
					if opacity<0 {opacity=0};if opacity>1 {opacity=1}
					c.A=uint8(float64(c.A)*opacity+0.5)
					if len(g.stops)>0&&offset<g.stops[len(g.stops)-1].offset {offset=g.stops[len(g.stops)-1].offset};g.stops=append(g.stops,gradientStop{offset,c})
				}}
				if len(g.stops)>0 {out[id]=g}
			}
		}
		for _,c:=range n.children {walk(c)}
	}
	walk(root)
	return out
}

func (g *svgGradient) sample(x,y float64,bounds image.Rectangle,m matrix) color.Color {
	if g==nil||len(g.stops)==0{return nil}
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

func fillFloatSubpathsGradient(dst *image.RGBA,paths [][]pathPoint,g *svgGradient,bounds image.Rectangle,m matrix,opacity float64,rule string) {
	if g==nil||len(paths)==0{return}
	minX,minY:=float64(dst.Bounds().Max.X),float64(dst.Bounds().Max.Y);maxX,maxY:=float64(dst.Bounds().Min.X),float64(dst.Bounds().Min.Y)
	for _,pts:=range paths {for _,p:=range pts {minX=math.Min(minX,p.x);maxX=math.Max(maxX,p.x);minY=math.Min(minY,p.y);maxY=math.Max(maxY,p.y)}}
	x0:=max(dst.Bounds().Min.X,int(math.Floor(minX)));x1:=min(dst.Bounds().Max.X-1,int(math.Ceil(maxX)))
	y0:=max(dst.Bounds().Min.Y,int(math.Floor(minY)));y1:=min(dst.Bounds().Max.Y-1,int(math.Ceil(maxY)))
	const samples=4
	for y:=y0;y<=y1;y++ {for x:=x0;x<=x1;x++ {hits:=0;for sy:=0;sy<samples;sy++ {py:=float64(y)+(float64(sy)+.5)/samples;for sx:=0;sx<samples;sx++ {px:=float64(x)+(float64(sx)+.5)/samples;winding,crossings:=0,0
		for _,pts:=range paths {if len(pts)<2{continue};for i,a:=range pts {b:=pts[(i+1)%len(pts)];if (a.y>py)==(b.y>py){continue};ix:=a.x+(py-a.y)*(b.x-a.x)/(b.y-a.y);if ix>px {crossings++;if b.y>a.y{winding++}else{winding--}}}}
		inside:=winding!=0;if rule=="evenodd"{inside=crossings%2==1};if inside{hits++}
	}};if hits>0 {c:=g.sample(float64(x)+.5,float64(y)+.5,bounds,m);if c!=nil {blendCoverage(dst,x,y,withOpacity(c,opacity),float64(hits)/(samples*samples))}}}}
}

func parseGradientReference(raw string) string {
	raw=strings.TrimSpace(raw);if !strings.HasPrefix(raw,"url(")||!strings.HasSuffix(raw,")"){return ""}
	v:=strings.TrimSpace(raw[4:len(raw)-1]);v=strings.Trim(v,"'\"")
	if strings.HasPrefix(v,"#"){return strings.TrimPrefix(v,"#")}
	return ""
}

