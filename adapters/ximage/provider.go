package ximage

import (
	"errors"
	"fmt"
	"strings"
	"sync"

	svg2image "github.com/jilieryuyi/go-svg"
)

const (
	MaxFontResources = 16
	MaxFontResourceSetBytes = 16 << 20
	MaxFontFamilyBytes = 256
)

type registeredFont struct {
	family, weight, style string
	data []byte
}

// Provider resolves only the font resources explicitly supplied to
// NewProvider. It performs no host font discovery and returns a fresh Face for
// each successful resolution. The caller owns each returned face and must
// Close it. Provider.Close releases its private source snapshots.
type Provider struct {
	mu sync.Mutex
	resources []registeredFont
	size, dpi float64
	closed bool
}

// NewProvider snapshots a bounded set of trusted TTF/OTF resources. Size and
// DPI configure the rasterizer face returned for every match. Applications
// must not register font bytes from untrusted SVG documents or uploads.
func NewProvider(resources []svg2image.FontResource, size, dpi float64) (*Provider, error) {
	if len(resources) > MaxFontResources { return nil, errors.New("ximage adapter: too many font resources") }
	if size <= 0 || size > MaxPointSize || dpi <= 0 || dpi > MaxDPI || size*dpi/72 > 512 {
		return nil, ErrInvalidFontSize
	}
	provider := &Provider{size:size,dpi:dpi,resources:make([]registeredFont,0,len(resources))}
	seen := make(map[string]bool,len(resources))
	total := 0
	for index, resource := range resources {
		family := strings.TrimSpace(resource.Family)
		if family == "" || len(family) > MaxFontFamilyBytes {
			return nil, fmt.Errorf("ximage adapter: invalid family in font resource %d",index)
		}
		weight := strings.ToLower(strings.TrimSpace(resource.Weight))
		if weight == "" { weight = "normal" }
		switch weight { case "normal","bold","bolder","lighter","100","200","300","400","500","600","700","800","900": default:
			return nil,fmt.Errorf("ximage adapter: invalid weight in font resource %d",index)
		}
		style := strings.ToLower(strings.TrimSpace(resource.Style))
		if style == "" { style = "normal" }
		switch style { case "normal","italic","oblique": default:
			return nil,fmt.Errorf("ximage adapter: invalid style in font resource %d",index)
		}
		if len(resource.Data)==0 || len(resource.Data)>MaxFontBytes {
			return nil,fmt.Errorf("ximage adapter: invalid source size in font resource %d",index)
		}
		if len(resource.Data)>MaxFontResourceSetBytes-total {
			return nil,errors.New("ximage adapter: aggregate font source limit exceeded")
		}
		key:=strings.ToLower(family)+"\x00"+weight+"\x00"+style
		if seen[key] { return nil,errors.New("ximage adapter: duplicate font descriptor") }
		seen[key]=true
		total+=len(resource.Data)
		provider.resources=append(provider.resources,registeredFont{
			family:family,weight:weight,style:style,data:append([]byte(nil),resource.Data...),
		})
	}
	return provider,nil
}

// Resolve performs deterministic exact family/weight/style matching.
func (p *Provider) Resolve(family, weight, style string) (svg2image.FontFace, bool, error) {
	if p==nil { return nil,false,errors.New("ximage adapter: nil provider") }
	family=strings.TrimSpace(family)
	weight=strings.ToLower(strings.TrimSpace(weight));if weight==""{weight="normal"}
	style=strings.ToLower(strings.TrimSpace(style));if style==""{style="normal"}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed { return nil,false,ErrClosed }
	for _,resource:=range p.resources {
		if strings.EqualFold(resource.family,family)&&resource.weight==weight&&resource.style==style {
			face,err:=OpenTrusted(resource.data,p.size,p.dpi)
			if err!=nil{return nil,false,err}
			return face,true,nil
		}
	}
	return nil,false,nil
}

// Close releases the provider's private source snapshots. Faces already
// returned by Resolve remain independently owned by their callers.
func (p *Provider) Close() error {
	if p==nil{return nil}
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.closed{return nil}
	p.closed=true
	for i:=range p.resources { for j:=range p.resources[i].data { p.resources[i].data[j]=0 }; p.resources[i].data=nil }
	p.resources=nil
	return nil
}

var _ svg2image.FontProvider = (*Provider)(nil)
