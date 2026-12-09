package main

import (
 "bytes"
 "context"
 "encoding/json"
 "errors"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "strings"
 "sync"
 "time"
)

const waveHistoryLimit = 100
const waveStation = "https://api.music.yandex.net/rotor/station/user:onyourwave"
var waveResolve = resolveWave
var waveMu sync.Mutex
var waveToken, waveCursor string
var wavePending []waveCandidate
type waveCandidate struct { Track musicTrack; Batch string }
type waveIdentity struct { ID, Name string }

func waveKey(t musicTrack) waveIdentity {
 names := make([]string,0,len(t.Artists))
 for _, a := range t.Artists { names=append(names, a.Name) }
 return waveIdentity{string(t.ID), normalized(t.Title)+"|"+normalized(strings.Join(names,", "))}
}
func waveSame(a,b waveIdentity) bool {
 return a.ID!="" && a.ID==b.ID || a.Name!="" && a.Name!="|" && a.Name==b.Name
}
func waveContains(h []waveIdentity, k waveIdentity) bool {
 for _, x := range h { if waveSame(x,k) { return true } }; return false
}
func waveRemember(h []waveIdentity,k waveIdentity) []waveIdentity {
 out:=make([]waveIdentity,0,waveHistoryLimit)
 for _,x:=range h { if !waveSame(x,k) { out=append(out,x) } }
 out=append(out,k)
 if len(out)>waveHistoryLimit { out=out[len(out)-waveHistoryLimit:] }; return out
}
var waveHistoryMu sync.Mutex
var waveHistory []waveIdentity
var waveHistoryPath string
func waveLoadHistoryLocked(path string) {
 if path==waveHistoryPath { return }
 waveHistoryPath=path; waveHistory=nil
 if path=="" { return }
 if b,e:=os.ReadFile(path); e==nil && len(b)<1024*1024 {
  var h []waveIdentity
  if json.Unmarshal(b,&h)==nil { for _,k:=range h { if k.ID!="" { waveHistory=waveRemember(waveHistory,k) } } }
 }
}
func wavePath() string { if dir=="" {return ""}; return filepath.Join(dir,"wave-history.json") }
func waveRecent() []waveIdentity {
 waveHistoryMu.Lock(); defer waveHistoryMu.Unlock()
 waveLoadHistoryLocked(wavePath()); return append([]waveIdentity(nil),waveHistory...)
}
func waveRecord(k waveIdentity) {
 if k.ID=="" { return }
 waveHistoryMu.Lock(); defer waveHistoryMu.Unlock()
 path:=wavePath(); waveLoadHistoryLocked(path); waveHistory=waveRemember(waveHistory,k)
 if path=="" { return }
 if b,e:=json.Marshal(waveHistory); e==nil {
  if os.WriteFile(path+".tmp",b,0600)==nil { _=os.Rename(path+".tmp",path) }
 }
}
func waveFilter(candidates []waveCandidate,h []waveIdentity,cursor string) []waveCandidate {
 out:=make([]waveCandidate,0,len(candidates))
 seen:=append([]waveIdentity(nil),h...)
 for _,c:=range candidates {
  k:=waveKey(c.Track)
  if !c.Track.Available || c.Track.Title=="" || k.ID=="" || k.ID==cursor || waveContains(seen,k) { continue }
  out=append(out,c); seen=append(seen,k)
 }
 return out
}
// Feedback is serialized independently of the player lock; a new batch waits
// for previously queued actual playback events. Network failures are best effort.
var waveFeedbackMu sync.Mutex
var waveFeedbackTail chan struct{}
var waveFeedbackSend = sendWaveFeedback
func queueWaveFeedback(token,kind string,k waveIdentity,batch string,seconds int) {
 if token=="" || (kind!="radioStarted" && k.ID=="") { return }
 at:=time.Now().UTC()
 waveFeedbackMu.Lock()
 prev:=waveFeedbackTail; done:=make(chan struct{}); waveFeedbackTail=done
 waveFeedbackMu.Unlock()
 go func(){
  defer close(done)
  if prev!=nil { <-prev }
  ctx,cancel:=context.WithTimeout(context.Background(),3*time.Second); defer cancel()
  waveFeedbackSend(ctx,token,kind,k.ID,batch,seconds,at)
 }()
}
func waitWaveFeedback(ctx context.Context) error {
 waveFeedbackMu.Lock(); done:=waveFeedbackTail; waveFeedbackMu.Unlock()
 if done==nil { return nil }
 select {case <-done:return nil; case <-ctx.Done():return ctx.Err()}
}
func waveFeedbackRequest(ctx context.Context,token,kind,id,batch string,seconds int,at time.Time)(*http.Request,error){
 data:=map[string]any{"type":kind,"timestamp":at.Format(time.RFC3339Nano)}
 if id!="" { data["trackId"]=id }
 if kind=="radioStarted" { data["from"]="musicstream" }
 if kind=="skip" || kind=="trackFinished" { data["totalPlayedSeconds"]=seconds }
 b,e:=json.Marshal(data); if e!=nil{return nil,e}
 u:=waveStation+"/feedback"
 if batch!="" { u+="?"+url.Values{"batch-id":{batch}}.Encode() }
 req,e:=http.NewRequestWithContext(ctx,http.MethodPost,u,bytes.NewReader(b)); if e!=nil{return nil,e}
 req.Header.Set("Authorization","OAuth "+token); req.Header.Set("Content-Type","application/json"); req.Header.Set("User-Agent","MusicStream/"+version)
 return req,nil
}
func sendWaveFeedback(ctx context.Context,token,kind,id,batch string,seconds int,at time.Time) {
 req,e:=waveFeedbackRequest(ctx,token,kind,id,batch,seconds,at); if e!=nil{return}
 // Do not redirect playback feedback or its credentials.
 c:=http.Client{Transport:musicHTTP.Transport,Timeout:3*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 resp,e:=c.Do(req); if e==nil { resp.Body.Close() }
}
func resolveWave(ctx context.Context, token string) (string, Track, error) {
 waveMu.Lock(); defer waveMu.Unlock()
 if token=="" { return "",Track{},errors.New("Войдите в Яндекс Музыку") }
 if token!=waveToken { waveToken=token; waveCursor=""; wavePending=nil }
 if e:=waitWaveFeedback(ctx); e!=nil{return "",Track{},e}
 var lastErr error
 recent:=waveRecent()
 mu.Lock(); restrictions:=extraSettings(cfg.Extras);mu.Unlock()
 // Bounded retries: never play a recent repeat just because the station
 // returned no fresh tracks. No fabricated skip/finish feedback.
 for batches,attempts:=0,0; batches<6 && attempts<12; {
  if ctx.Err()!=nil { return "",Track{},ctx.Err() }
  wavePending=waveFilter(wavePending,recent,waveCursor)
  if len(wavePending)==0 {
   batches++
   q:=url.Values{"settings2":{"true"}}
   if waveCursor!="" { q.Set("queue",waveCursor) }
   var d struct { Result struct { BatchID string `json:"batchId"`; Sequence []struct{Track musicTrack} } }
   if e:=musicGet(ctx,waveStation+"/tracks?"+q.Encode(),token,&d,false); e!=nil{return "",Track{},e}
   for _,item:=range d.Result.Sequence { wavePending=append(wavePending,waveCandidate{item.Track,d.Result.BatchID}) }
   wavePending=waveFilter(wavePending,recent,waveCursor)
   if len(wavePending)==0 {
    // Advance the request cursor through a duplicate-only batch without
    // telling the service that any of its tracks were actually played.
    if n:=len(d.Result.Sequence); n>0 { waveCursor=string(d.Result.Sequence[n-1].Track.ID) }
    continue
   }
  }
  c:=wavePending[0]; wavePending=wavePending[1:]; waveCursor=string(c.Track.ID); attempts++
  src,tr,e:=resolveMusicTrack(ctx,c.Track,token)
  if e==nil { if blockedResolved(restrictions,tr,"",""){continue}; tr.waveIdentity=waveKey(c.Track); tr.waveBatch=c.Batch; return src,tr,nil }
  lastErr=e
 }
 if lastErr!=nil{return "",Track{},lastErr}
 return "",Track{},errors.New("Моя волна пока не вернула новых треков (последние 100 исключены)")
}
var waveRadioMu sync.Mutex
var waveRadioStarted bool
var waveRadioToken string
func waveStartSession(token string,k waveIdentity,batch string) {
 waveRadioMu.Lock(); defer waveRadioMu.Unlock()
 if !waveRadioStarted || waveRadioToken!=token {
  waveRadioStarted=true; waveRadioToken=token
  queueWaveFeedback(token,"radioStarted",waveIdentity{},batch,0)
 }
 queueWaveFeedback(token,"trackStarted",k,batch,0)
}
