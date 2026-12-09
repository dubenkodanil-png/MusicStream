package main
import("encoding/json";"strings";"testing")
func TestWidgetExtras314(t *testing.T){
 oldCfg,oldDir,oldQueue,oldSeen:=cfg,dir,queue,seen
 defer func(){cfg,dir,queue,seen=oldCfg,oldDir,oldQueue,oldSeen}()
 dir=t.TempDir();cfg=Config{};queue=nil;seen=map[string]bool{}
 y:=defaultYouTubeWidget();o:=defaultOverlay()
 if !validYouTubeWidget(y)||!validOverlay(o){t.Fatal("defaults")}
 // Decode a genuine old-format JSON object with every original field.
 oldOnly:=func(s any,keys []string)[]byte{raw,e:=json.Marshal(s);if e!=nil{t.Fatal(e)};var all map[string]any;if e=json.Unmarshal(raw,&all);e!=nil{t.Fatal(e)};old:=map[string]any{};for _,k:=range keys{v,ok:=all[k];if !ok{t.Fatal("removed key",k)};old[k]=v};raw,e=json.Marshal(old);if e!=nil{t.Fatal(e)};return raw}
 y.Volume=0;y.Opacity=0;y.CaptionMode="on";y.ShowTitle=false;y.ProgressMode="fill";y.ShowTime=false;y.Position="top"
 o.Opacity=0;o.ShowCover=false;o.ShowRequester=false;o.SecondarySize=24;o.Accent="#123456";o.ShowTime=false
 var migratedY YouTubeWidgetSettings;var migratedO OverlaySettings
 if e:=json.Unmarshal(oldOnly(y,[]string{"Accent","Background","TitleColor","ArtistColor","RequesterColor","Opacity","Radius","TitleSize","ArtistSize","RequesterSize","Padding","Gap","AccentWidth","Margin","Position","Align","Font","ShowTitle","ShowArtist","ShowRequester","ShowSource","BoldTitle","CaptionMode","CaptionLang","Volume","ProgressMode","ProgressColor","ProgressTrackColor","ProgressHeight","ShowTime"}),&migratedY);e!=nil||migratedY!=y{t.Fatal("YouTube migration",e,migratedY)}
 if e:=json.Unmarshal(oldOnly(o,[]string{"Accent","Background","TitleColor","SecondaryColor","Opacity","Radius","TitleSize","SecondarySize","CoverSize","ShowCover","ShowLabel","ShowArtist","ShowRequester","HidePaused","ProgressMode","ProgressColor","ProgressTrackColor","ProgressHeight","ShowTime"}),&migratedO);e!=nil||migratedO!=o{t.Fatal("Yandex migration",e,migratedO)}
 y.GradientBackground=true;y.TimeMode="remainingOnly";y.LabelMinHeight=65;y.RequesterPrefix="";y.FrameWidth=2
 o.CoverPosition="right";o.PaddingX=0;o.CustomRequester=true;o.ReverseProgress=true;o.GradientProgress=true;o.ShowTitle=false
 if e:=saveYouTubeWidgetLocked(y);e!=nil{t.Fatal(e)}
 if e:=saveOverlayLocked(o);e!=nil{t.Fatal(e)}
 cfg=Config{};load()
 if youtubeWidgetLocked()!=y||overlaySettingsLocked()!=o{t.Fatal("independent settings lost")}
 bad:=o;bad.CoverPosition="bad";if validOverlay(bad){t.Fatal("invalid layout")}
 by:=y;by.TimeMode="bad";if validYouTubeWidget(by){t.Fatal("invalid time")}
 for _,id:=range []string{"ovAccent","ovBackground","ovTitleColor","ovSecondaryColor","ovOpacity","ovRadius","ovTitleSize","ovSecondarySize","ovCoverSize","ovShowCover","ovShowLabel","ovShowArtist","ovShowRequester","ovHidePaused","ovProgressMode","ovProgressColor","ovProgressTrackColor","ovProgressHeight","ovShowTime","ytwAccent","ytwBackground","ytwTitleColor","ytwArtistColor","ytwRequesterColor","ytwOpacity","ytwRadius","ytwTitleSize","ytwArtistSize","ytwRequesterSize","ytwPadding","ytwGap","ytwAccentWidth","ytwMargin","ytwPosition","ytwAlign","ytwFont","ytwShowTitle","ytwShowArtist","ytwShowRequester","ytwShowSource","ytwBoldTitle","ytwCaptionMode","ytwCaptionLang","ytwVolume","ytwProgressMode","ytwProgressColor","ytwProgressTrackColor","ytwProgressHeight","ytwShowTime","ovFrameWidth","ytwFrameWidth","ovFrameColor","ytwFrameColor","ovAccentSide","ytwAccentSide","ovShadowStrength","ytwShadowStrength","ovLabelSize","ytwLabelSize","ovTitleWrap","ytwTitleWrap","ovTitleUppercase","ytwTitleUppercase","ovRequesterPrefix","ytwRequesterPrefix","ovGradientBackground","ytwGradientBackground","ovBackgroundEnd","ytwBackgroundEnd","ovGradientAngle","ytwGradientAngle","ovTimeMode","ytwTimeMode","ovTimeSize","ytwTimeSize","ovCustomTimeColor","ytwCustomTimeColor","ovTimeColor","ytwTimeColor","ovProgressRadius","ytwProgressRadius","ovFillOpacity","ytwFillOpacity","ovReverseProgress","ytwReverseProgress","ovSmoothProgress","ytwSmoothProgress","ovGradientProgress","ytwGradientProgress","ovProgressEnd","ytwProgressEnd","ovTextFont","ovTextAlign","ovCoverPosition","ovCoverRadius","ovCoverFit","ovCoverBorder","ovCoverBorderColor","ovPaddingX","ovPaddingY","ovCoverGap","ovOuterMargin","ovAccentWidth","ovBoldTitle","ovShowTitle","ovCustomRequester","ovRequesterColor","ovRequesterSize","ytwLabelMinHeight","ytwLabelAlign","ytwBoldRequester","ytwItalicArtist"}{if strings.Count(ui,"id=\""+id+"\"")!=1{t.Fatal("removed or duplicate control",id)}}
}
