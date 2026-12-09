package main
import("context";"testing";"time";"net/http";"net/http/httptest";"strings";"encoding/json";"io")
func TestOBSVolume237(t *testing.T){
 old:=cfg;defer func(){cfg=old}()
 var s YouTubeWidgetSettings
 if e:=json.Unmarshal([]byte("{\"TitleSize\":18}"),&s);e!=nil||s.Volume!=100{t.Fatal(s,e)}
 s=defaultYouTubeWidget();s.Volume=0
 b,_:=json.Marshal(s);var restored YouTubeWidgetSettings
 if e:=json.Unmarshal(b,&restored);e!=nil||restored.Volume!=0||!validYouTubeWidget(restored){t.Fatal(restored,e)}
 s.Volume=101;if validYouTubeWidget(s){t.Fatal("invalid volume")}
 for _,v:=range []string{"id=\"ytwVolume\"","id=\"ytwVolumeText\""}{if !strings.Contains(ui,v){t.Fatal(v)}}
 if !strings.Contains(obsPlayerHTML,"send('sound',{volume:style.Volume,muted:false})"){t.Fatal("volume not connected")}
}
func TestOBSTransition237(t *testing.T){
 oc,oq,op,ot,om,od,os,ou,okey,ocl,ol,oo,orp,orw,oh,ost:=cfg,queue,playback,track,mediaStatus,dir,seen,updating,obsPlayerKey,obsClient,obsLast,youtubeOrigin,playerResolve,waveResolve,ytHTTP,startupCheckPending
 defer func(){cfg,queue,playback,track,mediaStatus,dir,seen,updating,obsPlayerKey,obsClient,obsLast,youtubeOrigin,playerResolve,waveResolve,ytHTTP,startupCheckPending=oc,oq,op,ot,om,od,os,ou,okey,ocl,ol,oo,orp,orw,oh,ost}()
 dir=t.TempDir();s:=defaultYouTubeWidget();s.Volume=37;cfg=Config{YouTubeOBS:true,YouTubeWidget:&s,MyWave:true,YandexToken:"test",MaxQueue:10};seen=map[string]bool{};updating=false;startupCheckPending=false;obsPlayerKey="test";obsClient="";obsLast=time.Time{};youtubeOrigin="http://127.0.0.1:12345";playback=PlayerSession{};track=Track{};queue=nil
 ytHTTP=&http.Client{Transport:roundTripFunc(func(r *http.Request)(*http.Response,error){return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader("{\"title\":\"Video\"}")),Header:make(http.Header)},nil})}
 playerResolve=func(context.Context,string,string)(string,Track,error){return "https://music.yandex.ru/song.mp3",Track{Title:"Yandex"},nil}
 waveResolve=func(context.Context,string)(string,Track,error){return "https://music.yandex.ru/wave.mp3",Track{Title:"Wave"},nil}
 client,owner:="test-client-1234567890","test-owner-1234567890"
 call:=func(event,gen string)map[string]any{w:=httptest.NewRecorder();b,_:=json.Marshal(map[string]any{"Client":client,"Generation":gen,"Event":event,"Visible":true});r:=httptest.NewRequest("POST","/api/youtube-obs",strings.NewReader(string(b)));r.Header.Set("X-OBS-Key","test");obsPlayerAPI(w,r);var d map[string]any;if json.Unmarshal(w.Body.Bytes(),&d)!=nil{t.Fatal(w.Body.String())};return d}
 call("poll","")
 if e:=addLocked("yt","https://youtu.be/dQw4w9WgXcQ","viewer");e!=nil{t.Fatal(e)}
 if e:=addLocked("ya","Song","viewer");e!=nil{t.Fatal(e)}
 claim:=func()map[string]any{return playerReq(t,map[string]any{"Action":"claim","Owner":owner})}
 d:=claim();if d["id"]!="yt"||d["obs"]!=true{t.Fatal(d)}
 g:=playback.OBSGeneration
 d=call("poll","");if d["volume"]!=float64(37){t.Fatal("independent volume",d)}
 playback.Last=time.Now().Add(-30*time.Second);call("playing",g);if time.Since(playback.Last)>time.Second{t.Fatal("OBS heartbeat not renewed")}
 d=call("ended",g);if d["ok"]!=true||len(queue)!=1||queue[0].ID!="ya"||playback.ID!=""{t.Fatal(d,queue)}
 d=playerReq(t,map[string]any{"Action":"event","Owner":owner,"ID":"yt","Event":"progress"});if d["ok"]!=true||d["stale"]!=true{t.Fatal("late progress",d)}
 d=claim();if d["id"]!="ya"||d["wave"]!=false{t.Fatal(d)}
 d=call("ended",g);if d["ok"]!=false||playback.ID!="ya"{t.Fatal("stale end interrupted next",d)}
 d=playerReq(t,map[string]any{"Action":"event","Owner":owner,"ID":"ya","Event":"ended"});if d["ok"]!=true{t.Fatal(d)}
 d=claim();if d["wave"]!=true||track.Title!="Wave"{t.Fatal("wave fallback",d,track)}
 if !strings.Contains(ui,"if(id&&!activeOBS&&!transitioning&&!progressBusy)")||!strings.Contains(ui,"waveRetryAt=0;msgPlayer('Переход к следующему треку')"){t.Fatal("UI handoff missing")}
}
