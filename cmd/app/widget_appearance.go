package main
type WidgetAppearance struct {
 BorderWidth int
 BorderColor string
 Shadow int
 LabelSize int
 WrapTitle bool
 RequesterPrefix string
}
func defaultAppearance()WidgetAppearance{return WidgetAppearance{BorderWidth:0,BorderColor:"#454653",Shadow:0,LabelSize:11,WrapTitle:false,RequesterPrefix:"Заказал: "}}
func validAppearance(s WidgetAppearance)bool{return s.BorderWidth>=0&&s.BorderWidth<=8&&overlayHex.MatchString(s.BorderColor)&&s.Shadow>=0&&s.Shadow<=100&&s.LabelSize>=8&&s.LabelSize<=24&&widgetChoice(s.RequesterPrefix,"Заказал: ","Заказчик: ","От ","")}
func widgetChoice(v string,opts ...string)bool{for _,o:=range opts{if v==o{return true}};return false}
type YandexAppearance struct {
 Font string
 Align string
 CoverPosition string
 CoverRadius int
 CoverFit string
 Padding int
 Gap int
 Margin int
 AccentWidth int
 BoldTitle bool
 RequesterColor string
 RequesterSize int
 ShowTitle bool
}
func defaultYandexAppearance()YandexAppearance{return YandexAppearance{Font:"Arial",Align:"left",CoverPosition:"left",CoverRadius:10,CoverFit:"cover",Padding:12,Gap:14,Margin:8,AccentWidth:7,BoldTitle:true,RequesterColor:"#c4c6cf",RequesterSize:15,ShowTitle:true}}
func validYandexAppearance(s YandexAppearance)bool{return widgetChoice(s.Font,"Arial","Segoe UI","Verdana","Tahoma","Georgia")&&widgetChoice(s.Align,"left","center","right")&&widgetChoice(s.CoverPosition,"left","right","top")&&s.CoverRadius>=0&&s.CoverRadius<=60&&widgetChoice(s.CoverFit,"cover","contain")&&s.Padding>=0&&s.Padding<=30&&s.Gap>=0&&s.Gap<=32&&s.Margin>=0&&s.Margin<=24&&s.AccentWidth>=0&&s.AccentWidth<=14&&overlayHex.MatchString(s.RequesterColor)&&s.RequesterSize>=8&&s.RequesterSize<=32}
