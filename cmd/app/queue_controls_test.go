package main
import("testing";"strings";"net/http/httptest";"encoding/json")
func TestManualUpdate232(t *testing.T){
 oc,oq,op,ot,om,od,os,ou:=cfg,queue,playback,track,mediaStatus,dir,seen,updating
 defer func(){cfg,queue,playback,track,mediaStatus,dir,seen,updating=oc,oq,op,ot,om,od,os,ou}()
 dir=t.TempDir();cfg=Config{};seen=map[string]bool{"a":true,"b":true};updating=false
 queue=[]Order{{ID:"a",Status:statusPlaying},{ID:"b",Status:statusWaiting}}
 playback=PlayerSession{ID:"a"};track=Track{Playing:true}
 if manualUpdateAllowedLocked(){t.Fatal("playing")}
 track.Playing=false
 if manualUpdateAllowedLocked(){t.Fatal("buffering")}
 playback.Paused=true
 if !manualUpdateAllowedLocked(){t.Fatal("paused")}
 if err:=prepareManualUpdateLocked();err!=nil{t.Fatal(err)}
 if playback.ID!=""||len(queue)!=2||queue[0].Status!=statusWaiting{t.Fatal(queue,playback)}
 queue=nil;load();if len(queue)!=2||queue[1].ID!="b"{t.Fatal("lost order",queue)}
 if !manualUpdateAllowedLocked(){t.Fatal("stopped with queue")}
}
func TestClearQueue232(t *testing.T){
 oc,oq,op,od,os:=cfg,queue,playback,dir,seen
 defer func(){cfg,queue,playback,dir,seen=oc,oq,op,od,os}()
 dir=t.TempDir();cfg=Config{};seen=map[string]bool{"a":true,"b":true,"c":true}
 queue=[]Order{{ID:"a",Status:statusPlaying},{ID:"b",Status:statusWaiting},{ID:"c",Status:"Ошибка"}}
 playback=PlayerSession{ID:"a"}
 w:=httptest.NewRecorder();action(w,httptest.NewRequest("POST","/api/action",strings.NewReader("{\"Action\":\"clearQueue\"}")))
 var d map[string]any;if json.Unmarshal(w.Body.Bytes(),&d)!=nil||d["ok"]!=true{t.Fatal(w.Body.String())}
 if len(queue)!=1||queue[0].ID!="a"||len(seen)!=3{t.Fatal(queue,seen)}
 playback=PlayerSession{};if e:=clearQueueLocked();e!=nil||len(queue)!=0{t.Fatal(e,queue)}
 queue=nil;load();if len(queue)!=0||!seen["b"]{t.Fatal("clear not persisted")}
}
