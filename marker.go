package svg2image

import (
	"image"
	"math"
	"strconv"
	"strings"
)

func markerOrientation(raw string, points []pathPoint, index int, closed bool) float64 {
	if strings.EqualFold(strings.TrimSpace(raw), "auto") || strings.EqualFold(strings.TrimSpace(raw), "auto-start-reverse") {
		prev, next := -1, -1
		for i:=index-1;i>=0;i-- { if points[i]!=points[index] { prev=i; break } }
		for i:=index+1;i<len(points);i++ { if points[i]!=points[index] { next=i; break } }
		if closed && prev<0 && len(points)>1 { for i:=len(points)-1;i>=0;i-- { if points[i]!=points[index] {prev=i;break} } }
		if closed && next<0 && len(points)>1 { for i:=0;i<len(points);i++ { if points[i]!=points[index] {next=i;break} } }
		var dx,dy float64
		if prev>=0 && next>=0 { dx=points[next].x-points[prev].x; dy=points[next].y-points[prev].y
		} else if next>=0 { dx=points[next].x-points[index].x; dy=points[next].y-points[index].y
		} else if prev>=0 { dx=points[index].x-points[prev].x; dy=points[index].y-points[prev].y }
		angle:=math.Atan2(dy,dx)*180/math.Pi
		if index==0 && strings.EqualFold(strings.TrimSpace(raw),"auto-start-reverse") { angle+=180 }
		return angle
	}
	v,err:=strconv.ParseFloat(strings.TrimSpace(strings.TrimSuffix(raw,"deg")),64)
	if err!=nil || !finiteMatrixValue(v) { return 0 }
	return v
}

func renderMarkers(dst *image.RGBA, node *svgNode, paths [][]pathPoint, closed []bool, style svgStyle, transform matrix, gradients map[string]*svgGradient, patterns map[string]*svgPattern, ids map[string]*svgNode, useStack, clipStack map[string]bool, budget *temporarySurfaceBudget) error {
	for _, spec := range []struct{attr string; position int}{ {"marker-start",0}, {"marker-mid",1}, {"marker-end",2} } {
		raw:=strings.TrimSpace(nodeProperty(node,spec.attr))
		if raw=="" || strings.EqualFold(raw,"none") { continue }
		id:=parseGradientReference(raw)
		marker:=ids[id]
		if marker==nil || marker.name!="marker" { return ErrUnsupportedElement }
		if useStack[id] { continue }
		if len(useStack)>=maxSVGReferenceDepth { return ErrDocumentTooComplex }
		useStack[id]=true
		units:=strings.TrimSpace(marker.attrs["markerUnits"])
		unitScale:=1.0
		if units=="" || units=="strokeWidth" { unitScale=style.strokeWidth } else if units!="userSpaceOnUse" { delete(useStack,id);return ErrUnsupportedElement }
		width,height:=number(marker.attrs["markerWidth"],3),number(marker.attrs["markerHeight"],3)
		if width<=0 || height<=0 { delete(useStack,id);continue }
		refX,refY:=number(marker.attrs["refX"],0),number(marker.attrs["refY"],0)
		orient:=marker.attrs["orient"]
		for pi,points:=range paths {
			if len(points)==0 {continue}
			indices:=[]int{}
			switch spec.position {
			case 0: indices=append(indices,0)
			case 2: indices=append(indices,len(points)-1)
			default:
				for i:=1;i<len(points)-1;i++ { indices=append(indices,i) }
				if pi<len(closed) && closed[pi] && len(points)>2 { indices=append(indices,0) }
			}
			for _,index:=range indices {
				angle:=markerOrientation(orient,points,index,pi<len(closed)&&closed[pi])
				rad:=angle*math.Pi/180
				placement:=matrix{a:1,d:1,e:points[index].x,f:points[index].y}.mul(matrix{a:math.Cos(rad),b:math.Sin(rad),c:-math.Sin(rad),d:math.Cos(rad)}).mul(matrix{a:unitScale,d:unitScale}).mul(matrix{a:1,d:1,e:-refX,f:-refY})
				viewportWorld,err:=multiplyFiniteMatrices(transform,placement);if err!=nil{delete(useStack,id);return ErrUnsupportedTransform}
				// A marker establishes its own viewport. Render into an isolated
				// surface so the viewport can clip overflow before compositing.
				layer,release,allocErr:=budget.allocate(dst.Bounds());if allocErr!=nil{delete(useStack,id);return allocErr}
				markerSVG:=*marker
				markerSVG.name="svg"
				markerSVG.attrs=make(map[string]string,len(marker.attrs)+2)
				for key,value:=range marker.attrs { markerSVG.attrs[key]=value }
				delete(markerSVG.attrs,"x");delete(markerSVG.attrs,"y")
				markerSVG.attrs["width"]=strconv.FormatFloat(width,'g',-1,64)
				markerSVG.attrs["height"]=strconv.FormatFloat(height,'g',-1,64)
				viewWorld,visible,mapErr:=nestedSVGViewportMatrix(&markerSVG,viewportWorld,width,height,width,height)
				if mapErr!=nil { release();delete(useStack,id);return mapErr }
				if visible {
					markerStyle:=styleFor(marker,style)
					for _,child:=range marker.children {
						if err:=renderNode(layer,child,markerStyle,viewWorld,gradients,patterns,ids,useStack,clipStack,budget);err!=nil{release();delete(useStack,id);return err}
					}
					overflow:=strings.ToLower(strings.TrimSpace(nodeProperty(marker,"overflow")))
					if overflow=="visible" {
						compositeOpacity(dst,layer,1)
					} else if err:=compositeNestedSVGViewport(dst,layer,viewportWorld,0,0,width,height,1);err!=nil {
						release();delete(useStack,id);return err
					}
				}
				release()
			}
		}
		delete(useStack,id)
	}
	return nil
}
