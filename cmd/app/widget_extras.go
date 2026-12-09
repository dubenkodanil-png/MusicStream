package main
func widgetOption(v string,opts ...string)bool{for _,o:=range opts{if v==o{return true}};return false}
type WidgetExtras struct {
 FrameWidth int
 FrameColor string
 AccentSide string
 ShadowStrength int
 LabelSize int
 TitleWrap bool
 TitleUppercase bool
 RequesterPrefix string
 GradientBackground bool
 BackgroundEnd string
 GradientAngle int
 TimeMode string
 TimeSize int
 CustomTimeColor bool
 TimeColor string
 ProgressRadius int
 FillOpacity int
 ReverseProgress bool
 SmoothProgress bool
 GradientProgress bool
 ProgressEnd string
}
func defaultWidgetExtras()WidgetExtras{return WidgetExtras{FrameWidth:0,FrameColor:"#454653",AccentSide:"left",ShadowStrength:0,LabelSize:11,TitleWrap:false,TitleUppercase:false,RequesterPrefix:"Заказал: ",GradientBackground:false,BackgroundEnd:"#343444",GradientAngle:90,TimeMode:"both",TimeSize:12,CustomTimeColor:false,TimeColor:"#d4d4d8",ProgressRadius:20,FillOpacity:22,ReverseProgress:false,SmoothProgress:true,GradientProgress:false,ProgressEnd:"#ffffff"}}
func validWidgetExtras(s WidgetExtras)bool{return s.FrameWidth>=0&&s.FrameWidth<=8&&overlayHex.MatchString(s.FrameColor)&&widgetOption(s.AccentSide,"left","right","top","bottom","none")&&s.ShadowStrength>=0&&s.ShadowStrength<=100&&s.LabelSize>=8&&s.LabelSize<=24&&widgetOption(s.RequesterPrefix,"Заказал: ","Заказчик: ","От ","")&&overlayHex.MatchString(s.BackgroundEnd)&&s.GradientAngle>=0&&s.GradientAngle<=360&&widgetOption(s.TimeMode,"both","remaining","percent","elapsed","remainingOnly")&&s.TimeSize>=8&&s.TimeSize<=24&&overlayHex.MatchString(s.TimeColor)&&s.ProgressRadius>=0&&s.ProgressRadius<=20&&s.FillOpacity>=0&&s.FillOpacity<=100&&overlayHex.MatchString(s.ProgressEnd)}

type YandexExtras struct {
 TextFont string
 TextAlign string
 CoverPosition string
 CoverRadius int
 CoverFit string
 CoverBorder int
 CoverBorderColor string
 PaddingX int
 PaddingY int
 CoverGap int
 OuterMargin int
 AccentWidth int
 BoldTitle bool
 ShowTitle bool
 CustomRequester bool
 RequesterColor string
 RequesterSize int
}
func defaultYandexExtras()YandexExtras{return YandexExtras{TextFont:"Arial",TextAlign:"left",CoverPosition:"left",CoverRadius:10,CoverFit:"cover",CoverBorder:0,CoverBorderColor:"#facc15",PaddingX:18,PaddingY:12,CoverGap:14,OuterMargin:8,AccentWidth:7,BoldTitle:true,ShowTitle:true,CustomRequester:false,RequesterColor:"#c4c6cf",RequesterSize:15}}
func validYandexExtras(s YandexExtras)bool{return widgetOption(s.TextFont,"Arial","Segoe UI","Verdana","Tahoma","Georgia")&&widgetOption(s.TextAlign,"left","center","right")&&widgetOption(s.CoverPosition,"left","right","top")&&s.CoverRadius>=0&&s.CoverRadius<=60&&widgetOption(s.CoverFit,"cover","contain")&&s.CoverBorder>=0&&s.CoverBorder<=8&&overlayHex.MatchString(s.CoverBorderColor)&&s.PaddingX>=0&&s.PaddingX<=40&&s.PaddingY>=0&&s.PaddingY<=40&&s.CoverGap>=0&&s.CoverGap<=40&&s.OuterMargin>=0&&s.OuterMargin<=32&&s.AccentWidth>=0&&s.AccentWidth<=14&&overlayHex.MatchString(s.RequesterColor)&&s.RequesterSize>=8&&s.RequesterSize<=32}

type YouTubeExtras struct {
 LabelMinHeight int
 LabelAlign string
 BoldRequester bool
 ItalicArtist bool
}
func defaultYouTubeExtras()YouTubeExtras{return YouTubeExtras{LabelMinHeight:0,LabelAlign:"start",BoldRequester:false,ItalicArtist:false}}
func validYouTubeExtras(s YouTubeExtras)bool{return s.LabelMinHeight>=0&&s.LabelMinHeight<=100&&widgetOption(s.LabelAlign,"start","center","end")}
