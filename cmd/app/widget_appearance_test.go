package main
import("encoding/json";"strings";"testing")
func TestWidgetAppearance313(t *testing.T){
 oldCfg,oldDir,oldQueue,oldSeen:=cfg,dir,queue,seen
 defer func(){cfg,dir,queue,seen=oldCfg,oldDir,oldQueue,oldSeen}()
 dir=t.TempDir();cfg=Config{};queue=nil;seen=map[string]bool{}
 y:=defaultYouTubeWidget();o:=defaultOverlay()
 if !validYouTubeWidget(y)||!validOverlay(o){t.Fatal("defaults")}
 y.TimeMode="remaining";y.WrapTitle=true;y.FillOpacity=0;y.RequesterPrefix="";y.Volume=0
 o.CoverPosition="right";o.Padding=0;o.ShowTitle=false;o.ProgressReverse=true
 if e:=saveYouTubeWidgetLocked(y);e!=nil{t.Fatal(e)}
 if e:=saveOverlayLocked(o);e!=nil{t.Fatal(e)}
 cfg=Config{};load()
 if youtubeWidgetLocked()!=y||overlaySettingsLocked()!=o{t.Fatal("settings lost")}
 bad:=o;bad.CoverPosition="bad";if validOverlay(bad){t.Fatal("invalid layout")}
 by:=y;by.TimeMode="bad";if validYouTubeWidget(by){t.Fatal("invalid time")}
 var legacy OverlaySettings;var legacyYT YouTubeWidgetSettings
 if e:=json.Unmarshal([]byte("{}"),&legacy);e!=nil||legacy.TimeMode!="both"||legacy.CoverPosition!="left"||!legacy.ShowTitle{t.Fatal(legacy,e)}
 if e:=json.Unmarshal([]byte("{\"Volume\":0}"),&legacyYT);e!=nil||legacyYT.Volume!=0||legacyYT.TimeMode!="both"{t.Fatal(legacyYT,e)}
 for _,id:=range []string{"ovBorderWidth","ytwBorderWidth","ovBorderColor","ytwBorderColor","ovShadow","ytwShadow","ovLabelSize","ytwLabelSize","ovWrapTitle","ytwWrapTitle","ovRequesterPrefix","ytwRequesterPrefix","ovTimeMode","ytwTimeMode","ovTimeSize","ytwTimeSize","ovTimeColor","ytwTimeColor","ovProgressRadius","ytwProgressRadius","ovFillOpacity","ytwFillOpacity","ovProgressReverse","ytwProgressReverse","ovSmoothProgress","ytwSmoothProgress","ovFont","ovAlign","ovCoverPosition","ovCoverRadius","ovCoverFit","ovPadding","ovGap","ovMargin","ovAccentWidth","ovBoldTitle","ovRequesterColor","ovRequesterSize","ovShowTitle"}{if strings.Count(ui,"id=\""+id+"\"")!=1{t.Fatal(id)}}
}
