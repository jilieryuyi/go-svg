package ximage

import (
	"errors"
	"image/color"
	"testing"

	svg2image "github.com/jilieryuyi/go-svg"

	"golang.org/x/image/font/gofont/goregular"
)

func TestOpenTrustedAndGlyphSnapshot(t *testing.T) {
	face, err := OpenTrusted(goregular.TTF, 16, 72)
	if err != nil { t.Fatal(err) }
	defer face.Close()
	glyph, found, err := face.Glyph('A')
	if err != nil { t.Fatal(err) }
	if !found { t.Fatal("regular font has no A glyph") }
	if glyph.Advance <= 0 { t.Fatalf("invalid advance: %v", glyph.Advance) }
	if glyph.Mask == nil || glyph.Mask.Bounds() != glyph.Bounds {
		t.Fatalf("glyph mask/bounds mismatch: %#v", glyph)
	}
	original := glyph.Mask.AlphaAt(glyph.Bounds.Min.X, glyph.Bounds.Min.Y)
	replacement := uint8(255)
	if original.A == 255 { replacement = 0 }
	glyph.Mask.SetAlpha(glyph.Bounds.Min.X, glyph.Bounds.Min.Y, color.Alpha{A: replacement})
	again, found, err := face.Glyph('A')
	if err != nil || !found { t.Fatalf("second glyph: found=%v err=%v", found, err) }
	if again.Mask.AlphaAt(again.Bounds.Min.X, again.Bounds.Min.Y) != original {
		t.Fatal("returned glyph mask aliases rasterizer-owned storage")
	}
	if got := face.Kern('A','V'); got < -256 || got > 256 { t.Fatalf("invalid kerning adjustment: %v",got) }
}


func TestOpenTrustedRejectsInvalidInputsAndClose(t *testing.T) {
	if _, err := OpenTrusted(nil, 12, 72); err == nil { t.Fatal("empty font accepted") }
	if _, err := OpenTrusted([]byte{1,2,3}, 12, 72); err == nil { t.Fatal("invalid font accepted") }
	if _, err := OpenTrusted(goregular.TTF, 0, 72); !errors.Is(err, ErrInvalidFontSize) { t.Fatalf("size error = %v", err) }
	if _, err := OpenTrusted(goregular.TTF, 12, 1000); !errors.Is(err, ErrInvalidFontSize) { t.Fatalf("DPI error = %v", err) }
	face, err := OpenTrusted(goregular.TTF, 12, 72)
	if err != nil { t.Fatal(err) }
	if err := face.Close(); err != nil { t.Fatal(err) }
	if _, _, err := face.Glyph('A'); !errors.Is(err, ErrClosed) { t.Fatalf("closed face error = %v", err) }
	if err := face.Close(); err != nil { t.Fatal(err) }
}

func TestProviderSnapshotsResourcesAndReturnsOwnedFaces(t *testing.T) {
	source:=append([]byte(nil),goregular.TTF...)
	provider,err:=NewProvider([]svg2image.FontResource{{Family:"Example Sans",Data:source}},16,72)
	if err!=nil{t.Fatal(err)}
	source[0]^=0xff
	first,found,err:=provider.Resolve("example sans","normal","normal")
	if err!=nil||!found{t.Fatalf("resolve first: found=%v err=%v",found,err)}
	second,found,err:=provider.Resolve("Example Sans","400","normal")
	if err!=nil||found{t.Fatalf("non-normal descriptor unexpectedly matched: found=%v err=%v",found,err)}
	second,found,err=provider.Resolve("Example Sans","normal","normal")
	if err!=nil||!found{t.Fatalf("resolve second: found=%v err=%v",found,err)}
	if first==second{t.Fatal("provider must return a fresh face for each resolution")}
	if _,found,err:=first.Glyph('A');err!=nil||!found{t.Fatalf("glyph from snapshotted source: found=%v err=%v",found,err)}
	if err:=first.Close();err!=nil{t.Fatal(err)}
	if err:=second.Close();err!=nil{t.Fatal(err)}
	if err:=provider.Close();err!=nil{t.Fatal(err)}
	if _,_,err:=provider.Resolve("Example Sans","normal","normal");!errors.Is(err,ErrClosed){t.Fatalf("closed provider error=%v",err)}
	if err:=provider.Close();err!=nil{t.Fatal(err)}
}

func TestProviderRejectsDuplicateAndOversizedResourceSets(t *testing.T) {
	duplicate:=[]svg2image.FontResource{
		{Family:"Example",Data:[]byte{1}},
		{Family:"example",Weight:"normal",Style:"normal",Data:[]byte{2}},
	}
	if _,err:=NewProvider(duplicate,12,72);err==nil{t.Fatal("duplicate descriptor accepted")}
	if _,err:=NewProvider([]svg2image.FontResource{{Family:"A",Data:make([]byte,MaxFontBytes+1)}},12,72);err==nil{
		t.Fatal("oversized font accepted")
	}
}
