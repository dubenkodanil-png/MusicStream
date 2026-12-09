package main
import("context";"encoding/json";"io";"testing";"time")
func TestWave313History(t *testing.T){
 oldDir:=dir; defer func(){dir=oldDir;waveHistoryMu.Lock();waveHistoryPath="";waveHistory=nil;waveHistoryMu.Unlock()}()
 dir=t.TempDir()
 for i:=1;i<=101;i++{waveRecord(waveIdentity{ID:time.Unix(int64(i),0).String()})}
 h:=waveRecent();if len(h)!=100 || h[0].ID!=time.Unix(2,0).String(){t.Fatal(h)}
 waveHistoryMu.Lock();waveHistoryPath="";waveHistory=nil;waveHistoryMu.Unlock()
 if h2:=waveRecent();len(h2)!=100||h2[0]!=h[0]{t.Fatal("history not restored",h2)}
}
func TestWave313Filter(t *testing.T){
 a:=musicTrack{ID:json.Number("1"),Title:"Song",Available:true};a.Artists=append(a.Artists,struct{Name string}{"Artist"})
 b:=a;b.ID="2";b.Title=" SONG "
 c:=a;c.ID="3";c.Title="Another"
 d:=c;d.ID="4"
 got:=waveFilter([]waveCandidate{{a,"a"},{b,"a"},{c,"a"},{d,"a"}},[]waveIdentity{waveKey(a)},"")
 if len(got)!=1||got[0].Track.ID!="3"{t.Fatal(got)}
}
func TestWave313Feedback(t *testing.T){
 req,e:=waveFeedbackRequest(context.Background(),"test","skip","123","b/1",17,time.Unix(0,0).UTC())
 if e!=nil{t.Fatal(e)};if req.URL.Query().Get("batch-id")!="b/1"||req.Header.Get("Authorization")!="OAuth test"{t.Fatal(req)}
 b,_:=io.ReadAll(req.Body);var d map[string]any;if json.Unmarshal(b,&d)!=nil||d["type"]!="skip"||d["trackId"]!="123"||d["totalPlayedSeconds"]!=float64(17){t.Fatal(string(b))}
}
