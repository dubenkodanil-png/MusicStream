package main
import("testing";"strings";"encoding/json";"net/http/httptest")
func TestYouTubeWidget235(t *testing.T){
 oc,od,oq,os:=cfg,dir,queue,seen
 defer func(){cfg,dir,queue,seen=oc,od,oq,os}()
 dir=t.TempDir();cfg=Config{};queue=nil;seen=map[string]bool{}
 s:=youtubeWidgetLocked();if !validYouTubeWidget(s)||s.CaptionMode!="default"{t.Fatal(s)}
 s.Opacity=29;s.TitleSize=17;s.Position="top";s.ShowArtist=true;s.CaptionMode="on";s.CaptionLang="ru"
 if e:=saveYouTubeWidgetLocked(s);e!=nil{t.Fatal(e)}
 cfg=Config{};load();if youtubeWidgetLocked()!=s{t.Fatal("not saved")}
 bad:=s;bad.Accent="bad";if saveYouTubeWidgetLocked(bad)==nil||youtubeWidgetLocked()!=s{t.Fatal("bad color accepted")}
 bad=s;bad.CaptionMode="off";if validYouTubeWidget(bad){t.Fatal("undocumented mode")}
 y:=defaultOverlay();cfg.Overlay=&y;cfg.Accent=y.Accent
 body,_:=json.Marshal(map[string]any{"Action":"save","Config":Config{MaxQueue:10}})
 w:=httptest.NewRecorder();action(w,httptest.NewRequest("POST","/api/action",strings.NewReader(string(body))))
 if !strings.Contains(w.Body.String(),`"ok":true`)||youtubeWidgetLocked()!=s||cfg.Overlay==nil||*cfg.Overlay!=y{t.Fatal("settings lost")}
 w=httptest.NewRecorder();obsPlayerPage(w,httptest.NewRequest("GET","/youtube-player?preview=1",nil))
 if w.Header().Get("X-Frame-Options")!="SAMEORIGIN"||!strings.Contains(w.Body.String(),"youtubeWidgetDraft"){t.Fatal("preview unavailable")}
 for _,key:=range []string{"Accent","Background","TitleColor","ArtistColor","RequesterColor","Opacity","Radius","TitleSize","ArtistSize","RequesterSize","Padding","Gap","AccentWidth","Margin","Position","Align","Font","CaptionMode","CaptionLang","ShowTitle","ShowArtist","ShowRequester","ShowSource","BoldTitle"}{if strings.Count(ui,"id=\"ytw"+key+"\"")!=1{t.Fatal("missing or duplicate",key)}}
}
