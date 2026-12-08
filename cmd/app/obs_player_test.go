package main
import("testing";"time";"net/http/httptest";"strings";"encoding/json")
func TestOBSPlayer233(t *testing.T){
 oc,oq,op,ot,om,od,os,ou,okey,ocl,ol,oo:=cfg,queue,playback,track,mediaStatus,dir,seen,updating,obsPlayerKey,obsClient,obsLast,youtubeOrigin
 defer func(){cfg,queue,playback,track,mediaStatus,dir,seen,updating,obsPlayerKey,obsClient,obsLast,youtubeOrigin=oc,oq,op,ot,om,od,os,ou,okey,ocl,ol,oo}()
 dir=t.TempDir();cfg=Config{YouTubeOBS:true};seen=map[string]bool{};updating=false;obsPlayerKey="test";obsClient="";obsLast=time.Time{};youtubeOrigin="http://127.0.0.1:12345";playback=PlayerSession{};track=Track{};queue=nil
 call:=func(body string)map[string]any{w:=httptest.NewRecorder();r:=httptest.NewRequest("POST","/api/youtube-obs",strings.NewReader(body));r.Header.Set("X-OBS-Key","test");obsPlayerAPI(w,r);var d map[string]any;if json.Unmarshal(w.Body.Bytes(),&d)!=nil{t.Fatal(w.Body.String())};return d}
 client:="test-client-1234567890"
 call("{\"Client\":\""+client+"\",\"Event\":\"poll\",\"Visible\":true}")
 if !obsReadyLocked(time.Now()){t.Fatal("not connected")}
 playback=PlayerSession{ID:"a",OBSClient:client,OBSGeneration:"gen",VideoID:"dQw4w9WgXcQ",Track:Track{Service:"YouTube"},Last:time.Now()}
 queue=[]Order{{ID:"a",Status:statusPlaying}};track=Track{Service:"YouTube",Title:"Test song",Requester:"viewer"}
 d:=call("{\"Client\":\""+client+"\",\"Event\":\"poll\",\"Visible\":true}")
 if d["video"]!="dQw4w9WgXcQ"||d["title"]!="Test song"||d["requester"]!="viewer"{t.Fatal(d)}
 d=call("{\"Client\":\""+client+"\",\"Event\":\"playing\",\"Generation\":\"gen\"}")
 if d["ok"]!=true||!track.Playing{t.Fatal(d)}
 if toggleOBSLocked()!=nil||playback.OBSCommand!="pause"{t.Fatal("pause command")}
 call("{\"Client\":\""+client+"\",\"Event\":\"poll\",\"Visible\":false}")
 if playback.ID!=""||queue[0].Status!=statusWaiting{t.Fatal("hidden source did not requeue")}
}
