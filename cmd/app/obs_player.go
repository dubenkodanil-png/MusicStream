package main
import (
 _ "embed"
 "encoding/json"
 "fmt"
 "net/http"
 "strings"
 "time"
)

//go:embed obs_player.html
var obsPlayerHTML string
var obsPlayerKey string
var obsSession string
func obsSessionAPI(w http.ResponseWriter,r *http.Request){if r.Method!="GET"{http.Error(w,"GET required",405);return};reply(w,map[string]string{"session":obsSession})}
var obsClient string
var obsLast time.Time
const obsLease=8*time.Second

func obsReadyLocked(now time.Time)bool{return obsClient!=""&&now.Sub(obsLast)<obsLease}
func obsPlayerPage(w http.ResponseWriter,r *http.Request){
 if r.Method!="GET"{http.Error(w,"GET required",405);return}
 // The page receives a scoped key, never the main UI's API key or account tokens.
 if r.URL.Query().Get("preview")=="1" { w.Header().Set("X-Frame-Options","SAMEORIGIN");html(w,strings.NewReplacer("__OBS_KEY__","","__YT_ORIGIN__","","__OBS_SESSION__","").Replace(obsPlayerHTML));return }
 html(w,strings.NewReplacer("__OBS_KEY__",obsPlayerKey,"__YT_ORIGIN__",youtubeOrigin,"__OBS_SESSION__",obsSession).Replace(obsPlayerHTML))
}
func toggleOBSLocked()error{
 if updating||playback.OBSClient==""||!obsReadyLocked(time.Now()){return fmt.Errorf("Нет активного плеера OBS")}
 playback.OBSSeq++
 if track.Playing{playback.OBSCommand="pause"}else{playback.OBSCommand="play"}
 return nil
}
func obsPlayerAPI(w http.ResponseWriter,r *http.Request){
 if r.Method!="POST"||obsPlayerKey==""||r.Header.Get("X-OBS-Key")!=obsPlayerKey{http.Error(w,"Forbidden",403);return}
 var a struct{Client,Generation,Event,ErrorReason string;Visible bool;Position,Duration int}
 if json.NewDecoder(http.MaxBytesReader(w,r.Body,8192)).Decode(&a)!=nil||len(a.Client)<16||len(a.Client)>100{http.Error(w,"Bad request",400);return}
 mu.Lock();defer mu.Unlock()
 now:=time.Now();playerExpiredLocked(now)
 if a.Event=="poll"{
  if !cfg.YouTubeOBS||!a.Visible||updating||youtubeOrigin==""{
   if obsClient==a.Client{obsClient="";obsLast=time.Time{};if playback.OBSClient==a.Client{resetPlayerLocked(statusWaiting,false)}}
   reply(w,map[string]any{"ok":true});return
  }
  if obsReadyLocked(now)&&obsClient!=a.Client{reply(w,map[string]any{"ok":true,"busy":true});return}
  obsClient=a.Client;obsLast=now
  if playback.OBSClient!=a.Client||playback.Track.Service!="YouTube"||playback.VideoID==""{reply(w,map[string]any{"ok":true});return}
  reply(w,map[string]any{"ok":true,"video":playback.VideoID,"generation":playback.OBSGeneration,"seq":playback.OBSSeq,"command":playback.OBSCommand,"seekSeq":playback.OBSSeekSeq,"seekPosition":playback.OBSSeekPosition,"volume":youtubeWidgetLocked().Volume,"muted":false,"title":track.Title,"requester":track.Requester,"artist":track.Artist,"style":youtubeWidgetLocked()});return
 }
 if !obsReadyLocked(now)||obsClient!=a.Client||playback.OBSClient!=a.Client||a.Generation==""||playback.OBSGeneration!=a.Generation||playback.Track.Service!="YouTube"||updating{reply(w,map[string]any{"ok":false});return}
 playback.Last=now
 switch a.Event{
 case "playing":
  track.Playing=true;recordListeningLocked();playback.Paused=false;mediaStatus="YouTube · OBS · воспроизведение"
 case "pause":
  track.Playing=false;playback.Paused=true;mediaStatus="YouTube · OBS · пауза"
 case "waiting":
  track.Playing=false;playback.Paused=false;mediaStatus="YouTube · OBS · загрузка"
 case "blocked":
  track.Playing=false;playback.Paused=false;mediaStatus="OBS: используйте Взаимодействовать → Play"
 case "progress":
 case "ended":
  resetPlayerLocked("Ожидание следующего заказа",true);reply(w,map[string]any{"ok":true});return
 case "error":
  resetPlayerLocked(youtubeFailureReason(a.ErrorReason),false);reply(w,map[string]any{"ok":true});return
 default:reply(w,map[string]any{"ok":false});return
 }
 if a.Position>=0{track.Position=a.Position};if a.Duration>0{track.Duration=a.Duration}
 reply(w,map[string]any{"ok":true})
}
