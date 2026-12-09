package main
import("encoding/json";"strings";"testing";"time")
func TestProgress310(t *testing.T){
 for _,s:=range []ProgressSettings{defaultProgress("#ff3030"),defaultProgress("#facc15")}{if !validProgress(s){t.Fatal(s)};s.ProgressHeight=99;if validProgress(s){t.Fatal("invalid height")}}
 var y YouTubeWidgetSettings;var o OverlaySettings
 if e:=json.Unmarshal([]byte("{\"Volume\":0}"),&y);e!=nil||y.Volume!=0||y.ProgressMode!="bar"{t.Fatal(y,e)}
 if e:=json.Unmarshal([]byte("{}"),&o);e!=nil||o.ProgressMode!="bar"||!o.ShowTime{t.Fatal(o,e)}
 for _,id:=range []string{"ovProgressMode","ytwProgressMode","ovProgressHeight","ytwProgressHeight","queueSection","youtubeWidgetCard","yandexWidgetCard"}{if strings.Count(ui,"id=\""+id+"\"")!=1{t.Fatal(id)}}
 for _,html:=range []string{overlay,obsPlayerHTML}{if !strings.Contains(html,"drawProgress(")||!strings.Contains(html,"progressFill"){t.Fatal("progress missing")}}
 if !strings.Contains(youtubeHTML,"p.seekTo(")||!strings.Contains(ui,"Event:'seek'")||!strings.Contains(obsPlayerHTML,"seekPosition"){t.Fatal("seek missing")}
}
func TestOBSSeek310(t *testing.T){
 op,ot,oc,ol,ou:=playback,track,obsClient,obsLast,updating
 defer func(){playback,track,obsClient,obsLast,updating=op,ot,oc,ol,ou}()
 owner:="test-owner-1234567890";obsClient="test-client-1234567890";obsLast=time.Now();updating=false
 playback=PlayerSession{ID:"a",Owner:owner,OBSClient:obsClient,Last:time.Now(),Track:Track{Service:"YouTube"}}
 track=Track{Duration:180}
 req:=func(id string,pos int)map[string]any{return playerReq(t,map[string]any{"Action":"event","Owner":owner,"ID":id,"Event":"seek","Position":pos})}
 if d:=req("a",90);d["ok"]!=true||playback.OBSSeekSeq!=1||playback.OBSSeekPosition!=90{t.Fatal(d,playback)}
 if d:=req("a",181);d["ok"]==true{t.Fatal("out of range")}
 if d:=req("old",10);d["ok"]==true{t.Fatal("stale seek")}
 if playback.OBSSeekSeq!=1{t.Fatal("invalid seek changed sequence")}
}
