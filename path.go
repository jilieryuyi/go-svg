package svg2image

import (
	"fmt"
	"image"
	"math"
	"strconv"
)

type pathToken struct {
	command byte
	value float64
	isCommand bool
}
type pathPoint struct { x,y float64 }
type pathSubpath struct { points []pathPoint; closed bool }

func tokenizePath(data string) ([]pathToken,error) {
	out:=make([]pathToken,0,len(data)/2)
	for i:=0;i<len(data); {
		c:=data[i]
		if c==','||c==' '||c=='\n'||c=='\r'||c=='\t' {i++;continue}
		if (c>='A'&&c<='Z')||(c>='a'&&c<='z') {
			out=append(out,pathToken{command:c,isCommand:true});i++;continue
		}
		start:=i
		if c=='+'||c=='-' {i++}
		digits:=0
		for i<len(data)&&data[i]>='0'&&data[i]<='9' {i++;digits++}
		if i<len(data)&&data[i]=='.' {i++;for i<len(data)&&data[i]>='0'&&data[i]<='9'{i++;digits++}}
		if digits==0{return nil,fmt.Errorf("invalid path number near %q",data[start:])}
		if i<len(data)&&(data[i]=='e'||data[i]=='E') {
			i++;if i<len(data)&&(data[i]=='+'||data[i]=='-'){i++}
			expStart:=i;for i<len(data)&&data[i]>='0'&&data[i]<='9'{i++}
			if expStart==i{return nil,fmt.Errorf("invalid path exponent near %q",data[start:])}
		}
		v,err:=strconv.ParseFloat(data[start:i],64);if err!=nil||math.IsInf(v,0)||math.IsNaN(v){return nil,fmt.Errorf("invalid path number %q",data[start:i])}
		out=append(out,pathToken{value:v})
	}
	return out,nil
}

func parsePath(data string) ([]pathSubpath,error) {
	tokens,err:=tokenizePath(data);if err!=nil{return nil,err}
	var paths []pathSubpath
	var current *pathSubpath
	x,y,startX,startY:=0.0,0.0,0.0,0.0
	var command byte
	var lastC,lastQ pathPoint
	lastWasC,lastWasQ:=false,false
	i:=0
	for i<len(tokens) {
		if tokens[i].isCommand {command=tokens[i].command;i++}
		if command==0{return nil,fmt.Errorf("path data is missing a command")}
		upper:=command>='A'&&command<='Z'
		op:=command;if !upper{op-=32}
		relative:=!upper
		if op=='Z' {
			if current!=nil&&len(current.points)>0 {current.closed=true;x,y=startX,startY}
			lastWasC,lastWasQ=false,false
			command=0
			continue
		}
		count:=0
		switch op {case 'M','L','T':count=2;case 'H','V':count=1;case 'C':count=6;case 'S','Q':count=4;case 'A':count=7;default:return nil,fmt.Errorf("unsupported path command %q",command)}
		if i+count>len(tokens){return nil,fmt.Errorf("incomplete %c path command",command)}
		for j:=0;j<count;j++ {if tokens[i+j].isCommand{return nil,fmt.Errorf("incomplete %c path command",command)}}
		v:=make([]float64,count);for j:=range v{v[j]=tokens[i+j].value};i+=count
		point:=func(a,b float64)pathPoint{if relative{return pathPoint{x+a,y+b}};return pathPoint{a,b}}
		switch op {
		case 'M':
			p:=point(v[0],v[1]);paths=append(paths,pathSubpath{});current=&paths[len(paths)-1];current.points=append(current.points,p);x,y=p.x,p.y;startX,startY=x,y
			if relative {command='l'} else {command='L'}
		case 'L':
			p:=point(v[0],v[1]);if current==nil{paths=append(paths,pathSubpath{});current=&paths[len(paths)-1]};current.points=append(current.points,p);x,y=p.x,p.y
		case 'H':
			nx:=v[0];if relative{nx+=x};p:=pathPoint{nx,y};if current==nil{paths=append(paths,pathSubpath{});current=&paths[len(paths)-1]};current.points=append(current.points,p);x=nx
		case 'V':
			ny:=v[0];if relative{ny+=y};p:=pathPoint{x,ny};if current==nil{paths=append(paths,pathSubpath{});current=&paths[len(paths)-1]};current.points=append(current.points,p);y=ny
		case 'C':
			p1:=point(v[0],v[1]);p2:=point(v[2],v[3]);p3:=point(v[4],v[5]);p0:=pathPoint{x,y}
			if current==nil{paths=append(paths,pathSubpath{points:[]pathPoint{p0}});current=&paths[len(paths)-1]}
			for k:=1;k<=16;k++{t:=float64(k)/16;u:=1-t;px:=u*u*u*p0.x+3*u*u*t*p1.x+3*u*t*t*p2.x+t*t*t*p3.x;py:=u*u*u*p0.y+3*u*u*t*p1.y+3*u*t*t*p2.y+t*t*t*p3.y;current.points=append(current.points,pathPoint{px,py})}
			x,y=p3.x,p3.y;lastC=p2;lastWasC=true;lastWasQ=false
		case 'S':
			p1:=pathPoint{x,y};if lastWasC{p1=pathPoint{2*x-lastC.x,2*y-lastC.y}}
			p2:=point(v[0],v[1]);p3:=point(v[2],v[3]);p0:=pathPoint{x,y}
			if current==nil{paths=append(paths,pathSubpath{points:[]pathPoint{p0}});current=&paths[len(paths)-1]}
			for k:=1;k<=16;k++{t:=float64(k)/16;u:=1-t;px:=u*u*u*p0.x+3*u*u*t*p1.x+3*u*t*t*p2.x+t*t*t*p3.x;py:=u*u*u*p0.y+3*u*u*t*p1.y+3*u*t*t*p2.y+t*t*t*p3.y;current.points=append(current.points,pathPoint{px,py})}
			x,y=p3.x,p3.y;lastC=p2;lastWasC=true;lastWasQ=false
		case 'A':
			if v[0]<0||v[1]<0{return nil,fmt.Errorf("arc radii must be non-negative")}
			if (v[3]!=0&&v[3]!=1)||(v[4]!=0&&v[4]!=1){return nil,fmt.Errorf("arc flags must be 0 or 1")}
			end:=point(v[5],v[6])
			arc:=arcToPoints(pathPoint{x,y},end,v[0],v[1],v[2],v[3]==1,v[4]==1)
			if current==nil{paths=append(paths,pathSubpath{points:[]pathPoint{{x,y}}});current=&paths[len(paths)-1]}
			current.points=append(current.points,arc...)
			x,y=end.x,end.y
			lastWasC,lastWasQ=false,false
		case 'Q','T':
			p0:=pathPoint{x,y};p1:=point(v[0],v[1]);var p2 pathPoint
			if op=='Q'{p2=point(v[2],v[3])}else{p1=pathPoint{x,y};if lastWasQ{p1=pathPoint{2*x-lastQ.x,2*y-lastQ.y}};p2=point(v[0],v[1])}
			if current==nil{paths=append(paths,pathSubpath{points:[]pathPoint{p0}});current=&paths[len(paths)-1]}
			for k:=1;k<=16;k++{t:=float64(k)/16;u:=1-t;px:=u*u*p0.x+2*u*t*p1.x+t*t*p2.x;py:=u*u*p0.y+2*u*t*p1.y+t*t*p2.y;current.points=append(current.points,pathPoint{px,py})}
			x,y=p2.x,p2.y;lastQ=p1;lastWasQ=true;lastWasC=false
		}
		if op!='C'&&op!='S'&&op!='Q'&&op!='T'{lastWasC,lastWasQ=false,false}
	}
	return paths,nil
}


func arcToPoints(start,end pathPoint,rx,ry,rotation float64,largeArc,sweep bool) []pathPoint {
 if rx==0||ry==0{return []pathPoint{end}}
 if math.Abs(start.x-end.x)<1e-12&&math.Abs(start.y-end.y)<1e-12{return nil}
 phi:=rotation*math.Pi/180;cosPhi,sinPhi:=math.Cos(phi),math.Sin(phi)
 dx:=(start.x-end.x)/2;dy:=(start.y-end.y)/2
 xp:=cosPhi*dx+sinPhi*dy;yp:=-sinPhi*dx+cosPhi*dy
 rx,ry=math.Abs(rx),math.Abs(ry)
 lambda:=xp*xp/(rx*rx)+yp*yp/(ry*ry)
 if lambda>1{scale:=math.Sqrt(lambda);rx*=scale;ry*=scale}
 num:=rx*rx*ry*ry-rx*rx*yp*yp-ry*ry*xp*xp
 den:=rx*rx*yp*yp+ry*ry*xp*xp
 coef:=0.0;if den>0{coef=math.Sqrt(math.Max(0,num/den))};if largeArc==sweep{coef=-coef}
 cxp:=coef*(rx*yp/ry);cyp:=coef*(-ry*xp/rx)
 cx:=cosPhi*cxp-sinPhi*cyp+(start.x+end.x)/2
 cy:=sinPhi*cxp+cosPhi*cyp+(start.y+end.y)/2
 angle:=func(ux,uy,vx,vy float64)float64{return math.Atan2(ux*vy-uy*vx,ux*vx+uy*vy)}
 ux:=(xp-cxp)/rx;uy:=(yp-cyp)/ry;vx:=(-xp-cxp)/rx;vy:=(-yp-cyp)/ry
 theta:=math.Atan2(uy,ux);delta:=angle(ux,uy,vx,vy)
 if !sweep&&delta>0{delta-=2*math.Pi};if sweep&&delta<0{delta+=2*math.Pi}
 steps:=int(math.Ceil(math.Abs(delta)*math.Max(rx,ry)/2));if steps<4{steps=4};if steps>4096{steps=4096}
 out:=make([]pathPoint,0,steps)
 for i:=1;i<=steps;i++{a:=theta+delta*float64(i)/float64(steps);x:=rx*math.Cos(a);y:=ry*math.Sin(a);out=append(out,pathPoint{cx+cosPhi*x-sinPhi*y,cy+sinPhi*x+cosPhi*y})}
 out[len(out)-1]=end
 return out
}

func renderPathElement(dst *image.RGBA,n *svgNode,s svgStyle,m matrix) error {
	paths,err:=parsePath(n.attrs["d"]);if err!=nil{return fmt.Errorf("invalid path data: %w",err)}
	fill:=withOpacity(s.fill,s.opacity*s.fillOpacity)
	stroke:=withOpacity(s.stroke,s.opacity*s.strokeOpacity)
	allPoints:=make([][]image.Point,0,len(paths))
	transformed:=make([][]image.Point,len(paths))
	for pathIndex,sub:=range paths {
		if len(sub.points)==0{continue}
		pts:=make([]image.Point,len(sub.points))
		for i,p:=range sub.points{x,y:=m.point(p.x,p.y);pts[i]=image.Pt(int(math.Round(x)),int(math.Round(y)))}
		allPoints=append(allPoints,pts)
		transformed[pathIndex]=pts
	}
	fillSubpaths(dst,allPoints,fill,s.fillRule)
	for pathIndex,sub:=range paths {
		if len(sub.points)==0{continue}
		pts:=transformed[pathIndex]
		if stroke!=nil {
			for i:=0;i+1<len(pts);i++{drawLine(dst,pts[i].X,pts[i].Y,pts[i+1].X,pts[i+1].Y,stroke,strokePixels(s,m))}
			if sub.closed&&len(pts)>1{drawLine(dst,pts[len(pts)-1].X,pts[len(pts)-1].Y,pts[0].X,pts[0].Y,stroke,strokePixels(s,m))}
		}
	}
	return nil
}
