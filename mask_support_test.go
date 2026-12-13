package svg2image

import (
 "errors"
 "testing"
)

func TestMaskReferenceFailsExplicitly(t *testing.T) {
 cases:=[]struct{name,attribute string}{
  {"presentation attribute", `mask="url(#m)"`},
  {"inline style", `style="mask: url(#m)"`},
 }
 for _,tc:=range cases {
  t.Run(tc.name,func(t *testing.T){
   src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><defs><mask id="m"><rect width="8" height="8"/></mask></defs><rect width="8" height="8" fill="red" `+tc.attribute+`/></svg>`)
   opts:=DefaultOptions();opts.Width=8;opts.Height=8
   _,err:=Render(src,opts)
   if !errors.Is(err,ErrUnsupportedElement) {
    t.Fatalf("Render error = %v, want ErrUnsupportedElement",err)
   }
  })
 }
}

func TestMaskInitialValuesDoNotRejectElement(t *testing.T) {
 values:=[]string{"none","initial","unset"}
 for _,value:=range values {
  t.Run(value,func(t *testing.T){
   src:=[]byte(`<svg xmlns="http://www.w3.org/2000/svg" width="8" height="8"><rect width="8" height="8" fill="red" style="mask: `+value+`"/></svg>`)
   opts:=DefaultOptions();opts.Width=8;opts.Height=8
   if _,err:=Render(src,opts);err!=nil { t.Fatalf("Render returned error for mask=%s: %v",value,err) }
  })
 }
}
