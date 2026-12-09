package main

import (
 _ "embed"
 "net/http"
 "unicode/utf8"
)

const maxWidgetLayers = 12

// A bounded, declarative layout. No executable CSS, HTML, external scripts,
// or arbitrary image URLs are accepted from an imported template.
type WidgetLayout struct {
 Enabled bool
 Width, Height int
 Layers [maxWidgetLayers]WidgetLayer
}
type WidgetLayer struct {
 Kind, Text, Color, Background, BorderColor, Font, Align, Fit string
 X,Y,W,H,FontSize,Opacity,BackgroundOpacity,Radius,BorderWidth int
 Bold,Italic,Wrap,Hidden bool
}
func validWidgetLayout(l WidgetLayout,youtube bool)bool{
 if l==(WidgetLayout{}){return true} // old settings and unused designer
 if l.Width<200||l.Width>1920||l.Height<60||l.Height>1080{return false}
 for _,a:=range l.Layers{
  if a==(WidgetLayer{}){continue}
  if !widgetOption(a.Kind,"title","artist","requester","source","cover","logo","progress","time","elapsed","duration","remaining","percent","text","shape"){return false}
  if youtube&&a.Kind=="cover"{return false}
  if !utf8.ValidString(a.Text)||utf8.RuneCountInString(a.Text)>200{return false}
  if a.X<0||a.Y<0||a.W<12||a.H<8||a.W>l.Width||a.H>l.Height||a.X>l.Width-a.W||a.Y>l.Height-a.H{return false}
  if a.FontSize<8||a.FontSize>160||a.Opacity<0||a.Opacity>100||a.BackgroundOpacity<0||a.BackgroundOpacity>100||a.Radius<0||a.Radius>200||a.BorderWidth<0||a.BorderWidth>20{return false}
  if !overlayHex.MatchString(a.Color)||!overlayHex.MatchString(a.Background)||!overlayHex.MatchString(a.BorderColor){return false}
  if !widgetOption(a.Font,"Arial","Segoe UI","Verdana","Tahoma","Georgia","Consolas","Impact","Trebuchet MS")||!widgetOption(a.Align,"left","center","right")||!widgetOption(a.Fit,"cover","contain"){return false}
 }
 return true
}

//go:embed widget_designer.js
var widgetDesignerJS string
func widgetDesignerScript(w http.ResponseWriter,r *http.Request){
 if r.Method!="GET"{http.Error(w,"GET required",405);return}
 w.Header().Set("Content-Type","application/javascript; charset=utf-8")
 w.Header().Set("X-Content-Type-Options","nosniff")
 w.Header().Set("Cache-Control","no-store")
 _,_=w.Write([]byte(widgetDesignerJS))
}
