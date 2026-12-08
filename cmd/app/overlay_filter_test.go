package main
import("testing";"strings";"net/http/httptest")
func TestOverlayFilter234(t *testing.T){
 for _,c:=range []struct{t Track;want bool}{
  {Track{Source:playerSource,Service:"Яндекс Музыка",Playing:true},true},
  {Track{Source:playerSource,Service:"Яндекс Музыка",Playing:false},false},
  {Track{Source:playerSource,Service:"YouTube",Playing:true},false},
  {Track{Source:playerSource,Service:"YouTube",Playing:false},false},
  {Track{Source:"YandexMusic",Playing:true},true},
  {Track{Source:"other",Playing:true},false},
  {Track{},false},
 }{if yandexOverlayVisible(c.t)!=c.want{t.Fatal(c)}}
 oldT,oldP,oldC:=track,playback,cfg
 defer func(){track,playback,cfg=oldT,oldP,oldC}()
 playback=PlayerSession{};cfg.HidePaused=false
 track=Track{Source:playerSource,Service:"Яндекс Музыка",Title:"Test paused",Playing:false}
 w:=httptest.NewRecorder();overlayData(w,httptest.NewRequest("GET","/api/overlay",nil))
 if strings.Contains(w.Body.String(),"Test paused"){t.Fatal("paused Yandex visible")}
 track=Track{Source:playerSource,Service:"YouTube",Title:"Test Youtube",Playing:true}
 w=httptest.NewRecorder();overlayData(w,httptest.NewRequest("GET","/api/overlay",nil))
 if strings.Contains(w.Body.String(),"Test Youtube"){t.Fatal("YouTube visible in Yandex widget")}
 for _,s:=range []string{"id=\"content\" hidden","content.hidden=!frame||paused","info.hidden=!playing","requester.textContent=d.requester?","retire('ended',extra)"}{if !strings.Contains(obsPlayerHTML,s){t.Fatal(s)}}
 if !strings.Contains(youtubeHTML,"cc_load_policy:1")||!strings.Contains(youtubeHTML,"captionVars=captions?"){t.Fatal("caption preference missing")}
}
