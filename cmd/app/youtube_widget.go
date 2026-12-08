package main
import "fmt"

type YouTubeWidgetSettings struct {
 Accent,Background,TitleColor,ArtistColor,RequesterColor string
 Opacity,Radius,TitleSize,ArtistSize,RequesterSize,Padding,Gap,AccentWidth,Margin int
 Position,Align,Font,CaptionMode,CaptionLang string
 ShowTitle,ShowArtist,ShowRequester,ShowSource,BoldTitle bool
}
func defaultYouTubeWidget()YouTubeWidgetSettings{return YouTubeWidgetSettings{Accent:"#ff3030",Background:"#111218",TitleColor:"#ffffff",ArtistColor:"#d4d4d8",RequesterColor:"#d4d4d8",Opacity:94,Radius:0,TitleSize:18,ArtistSize:14,RequesterSize:14,Padding:8,Gap:4,AccentWidth:4,Margin:0,Position:"bottom",Align:"left",Font:"Arial",CaptionMode:"default",CaptionLang:"auto",ShowTitle:true,ShowRequester:true,ShowSource:true,BoldTitle:true}}
func validYouTubeWidget(s YouTubeWidgetSettings)bool{
 for _,c:=range []string{s.Accent,s.Background,s.TitleColor,s.ArtistColor,s.RequesterColor}{if !overlayHex.MatchString(c){return false}}
 for _,r:=range [][3]int{{s.Opacity,0,100},{s.Radius,0,40},{s.TitleSize,12,40},{s.ArtistSize,10,28},{s.RequesterSize,10,28},{s.Padding,0,20},{s.Gap,0,12},{s.AccentWidth,0,12},{s.Margin,0,12}}{if r[0]<r[1]||r[0]>r[2]{return false}}
 one:=func(v string,opts ...string)bool{for _,o:=range opts{if v==o{return true}};return false}
 return one(s.Position,"top","bottom")&&one(s.Align,"left","center","right")&&one(s.Font,"Arial","Segoe UI","Verdana","Tahoma","Georgia")&&one(s.CaptionMode,"default","on")&&one(s.CaptionLang,"auto","ru","en","de","fi","ja","ko","es","fr","zh")
}
func youtubeWidgetLocked()YouTubeWidgetSettings{if cfg.YouTubeWidget!=nil&&validYouTubeWidget(*cfg.YouTubeWidget){return *cfg.YouTubeWidget};return defaultYouTubeWidget()}
func saveYouTubeWidgetLocked(s YouTubeWidgetSettings)error{
 if !validYouTubeWidget(s){return fmt.Errorf("Проверьте настройки виджета YouTube")}
 old:=cfg.YouTubeWidget;cfg.YouTubeWidget=&s
 if e:=saveChecked();e!=nil{cfg.YouTubeWidget=old;return e};return nil
}
