package main
import("context";"testing";"net/http";"io";"strings";"net/http/httptest")
func TestYouTubeLinks230(t *testing.T){
 for _,s:=range []string{"https://youtu.be/dQw4w9WgXcQ?t=3","https://www.youtube.com/watch?v=dQw4w9WgXcQ&list=abc","https://music.youtube.com/watch?v=dQw4w9WgXcQ","https://www.youtube.com/shorts/dQw4w9WgXcQ"}{if youtubeID(s)!="dQw4w9WgXcQ"{t.Fatal(s)}}
 for _,s:=range []string{"https://youtube.com.evil.example/watch?v=dQw4w9WgXcQ","https://www.youtube.com/playlist?list=a","https://user@youtu.be/dQw4w9WgXcQ","https://youtu.be/invalid","http://youtu.be/dQw4w9WgXcQ"}{if youtubeID(s)!=""{t.Fatal(s)}}
}
func TestMixedQueue230(t *testing.T){
 oc,oq,op,ot,om,od,os,or,oh,ow,ou:=cfg,queue,playback,track,mediaStatus,dir,seen,playerResolve,ytHTTP,startupCheckPending,updating
 defer func(){cfg,queue,playback,track,mediaStatus,dir,seen,playerResolve,ytHTTP,startupCheckPending,updating=oc,oq,op,ot,om,od,os,or,oh,ow,ou}()
 dir=t.TempDir();cfg=Config{MaxQueue:10};queue=nil;seen=map[string]bool{};playback=PlayerSession{};startupCheckPending=false;updating=false
 ytHTTP=&http.Client{Transport:roundTripFunc(func(r *http.Request)(*http.Response,error){if r.URL.Host!="www.youtube.com"||r.Header.Get("Authorization")!=""{t.Fatal("wrong endpoint or token")};return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(`{"title":"Song","author_name":"Channel","thumbnail_url":"https://i.ytimg.com/vi/dQw4w9WgXcQ/hqdefault.jpg"}`)),Header:make(http.Header)},nil})}
 playerResolve=func(context.Context,string,string)(string,Track,error){return "https://music.yandex.ru/audio.mp3",Track{Title:"Yandex"},nil}
 if e:=addLocked("yt","https://youtu.be/dQw4w9WgXcQ","viewer");e!=nil{t.Fatal(e)}
 if e:=addLocked("ya","Song","viewer2");e!=nil{t.Fatal(e)}
 owner:="test-owner-1234567890";d:=playerReq(t,map[string]any{"Action":"claim","Owner":owner});if d["youtubeID"]!="dQw4w9WgXcQ"||track.Service!="YouTube"||track.Title!="Song"||track.Requester!="viewer"{t.Fatal(d,track)}
 d=playerReq(t,map[string]any{"Action":"event","Owner":owner,"ID":"yt","Event":"playing"});if d["ok"]!=true{t.Fatal(d)}
 w:=httptest.NewRecorder();overlayData(w,httptest.NewRequest("GET","/api/overlay",nil));if strings.Contains(w.Body.String(),"YouTube"){t.Fatal("YouTube leaked into Yandex overlay",w.Body.String())}
 d=playerReq(t,map[string]any{"Action":"event","Owner":owner,"ID":"yt","Event":"youtubeError"});if d["ok"]!=true||!strings.HasPrefix(queue[0].Status,"Ошибка"){t.Fatal(d,queue)}
 cfg.YandexToken="test";d=playerReq(t,map[string]any{"Action":"claim","Owner":owner});if d["id"]!="ya"||track.Service!="Яндекс Музыка"{t.Fatal(d,track)}
}
