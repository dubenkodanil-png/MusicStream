package main

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "net/http"
 "net/url"
 "os"
 "path/filepath"
 "regexp"
 "strings"
 "time"
)

type ExtraSettings struct {
 BlockTracks,BlockArtists,BlockUsers string
 FadeSeconds int
 WidgetAccent string
 QueueLimit,AlertSeconds int
}
func extraSettings(s *ExtraSettings)ExtraSettings{
 if s==nil{return ExtraSettings{FadeSeconds:2,WidgetAccent:"#facc15",QueueLimit:5,AlertSeconds:5}}
 return *s
}
func validateExtras(s ExtraSettings)error{
 if s.FadeSeconds<0||s.FadeSeconds>8||s.QueueLimit<1||s.QueueLimit>15||s.AlertSeconds<2||s.AlertSeconds>15||!regexp.MustCompile(`^#[0-9a-fA-F]{6}$`).MatchString(s.WidgetAccent){return errors.New("Проверьте параметры виджетов и переходов")}
 for _,v:=range []string{s.BlockTracks,s.BlockArtists,s.BlockUsers}{if len([]rune(v))>12000{return errors.New("Список слишком длинный")}}
 return nil
}
var errBlockedOrder=errors.New("Заказ запрещён чёрным списком")
func blockMatch(list,value string)bool{
 value=normalized(strings.TrimPrefix(strings.TrimSpace(value),"@"));if value==""{return false}
 for _,line:=range strings.Split(list,"\n"){if k:=normalized(strings.TrimPrefix(strings.TrimSpace(line),"@"));k!=""&&k==value{return true}}
 return false
}
func blockedOrder(s ExtraSettings,q,user string)bool{
 return (user!="Стример"&&blockMatch(s.BlockUsers,user))||blockMatch(s.BlockTracks,q)||blockedTrackKey(s.BlockTracks,orderTrackKey(q))
}
func blockedResolved(s ExtraSettings,t Track,q,user string)bool{
 if blockedOrder(s,q,user)||blockedTrackKey(s.BlockTracks,resolvedTrackKey(t,q))||blockMatch(s.BlockTracks,t.Title)||blockMatch(s.BlockTracks,t.Artist+" — "+t.Title)||blockMatch(s.BlockTracks,t.MusicID)||blockMatch(s.BlockArtists,t.Artist){return true}
 for _,a:=range strings.Split(t.Artist,","){if blockMatch(s.BlockArtists,a){return true}}
 return false
}
// Canonical keys distinguish services and keep the case-sensitive YouTube ID.
func orderTrackKey(q string)string{
 q=strings.TrimSpace(q)
 if y:=youtubeID(q);y!=""{return "youtube-id:"+y}
 if m:=linkRE.FindStringSubmatch(q);m!=nil{return "yandex-track:"+m[3]}
 if id:=strings.TrimPrefix(q,"yandex-track:");id!=q&&libraryID(id){return q}
 return ""
}
func resolvedTrackKey(t Track,q string)string{
 if t.MusicID!=""&&libraryID(t.MusicID){return "yandex-track:"+t.MusicID}
 return orderTrackKey(q)
}
func blockedTrackKey(list,key string)bool{
 if key==""{return false}
 for _,line:=range strings.Split(list,"\n"){line=strings.TrimSpace(line);if line==key||orderTrackKey(line)==key{return true}}
 return false
}
func blockedQueued(s ExtraSettings,o Order)bool{
 return blockedOrder(s,o.Query,o.User)||blockedTrackKey(s.BlockTracks,o.ResolvedKey)||blockMatch(s.BlockTracks,o.Display)
}
func appendBanLine(list,value string,exact bool)string{
 value=strings.TrimSpace(value);if value==""{return list}
 if exact {for _,line:=range strings.Split(list,"\n"){if strings.TrimSpace(line)==value{return list}}}else if blockMatch(list,value){return list}
 if strings.TrimSpace(list)==""{return value}
 return strings.TrimRight(list,"\r\n")+"\n"+value
}
// Only queued, non-active orders are removed. A currently playing track is
// allowed to finish, while a resolving track is checked again before playback.
func banFromQueue(s ExtraSettings,q []Order,id,kind,active string,current Track)(ExtraSettings,[]Order,[]string,error){
 var selected Order;found:=false
 for _,o:=range q{if o.ID==id{selected=o;found=true;break}}
 if !found{return s,nil,nil,errors.New("Заказ уже отсутствует в очереди")}
 added:=[]string{}
 switch kind{
 case "banUser":
  if selected.User==""||selected.User=="Стример"||localOrder(selected){return s,nil,nil,errors.New("Нельзя заблокировать стримера")}
  v:=strings.TrimSpace(selected.User);s.BlockUsers=appendBanLine(s.BlockUsers,v,false);added=append(added,v)
 case "banTrack":
  key:=selected.ResolvedKey;if key==""{key=orderTrackKey(selected.Query)}
  if id==active&&current.Title!=""{if k:=resolvedTrackKey(current,selected.Query);k!=""{key=k}}
  if key!=""{s.BlockTracks=appendBanLine(s.BlockTracks,key,true);added=append(added,key)}
  // Free-text requests without a stable ID need their exact original query.
  // Keep the text alias even if metadata supplied an ID, so a repeated query
  // is rejected before resolving it again. URLs are covered by canonical keys.
  if orderTrackKey(selected.Query)==""||key==""{
   v:=strings.TrimSpace(selected.Query);s.BlockTracks=appendBanLine(s.BlockTracks,v,false);added=append(added,v)
  }
  if len(added)==0{return s,nil,nil,errors.New("Нет идентификатора трека")}
 default:return s,nil,nil,errors.New("Неизвестный вид блокировки")
 }
 if err:=validateExtras(s);err!=nil{return s,nil,nil,err}
 kept:=make([]Order,0,len(q))
 for _,o:=range q{
  matches:=false
  if kind=="banUser"{matches=o.User!="Стример"&&blockMatch(selected.User,o.User)}else{
   for _,v:=range added{if v==o.ResolvedKey||blockedTrackKey(v,orderTrackKey(o.Query))||blockMatch(v,o.Query)||blockMatch(v,o.Display){matches=true;break}}
  }
  if o.ID==active||o.Status==statusPlaying||o.Status==statusResolving||o.Status==statusSending||(!matches&&o.ID!=id){kept=append(kept,o)}
 }
 return s,kept,added,nil
}
type ListeningEntry struct{ Track Track; Query string; At time.Time }
var listeningHistory []ListeningEntry
const historyLimit=500
func historyLastLocked()string{if len(listeningHistory)==0{return ""};return listeningHistory[0].At.Format(time.RFC3339Nano)}
func historyPath()string{return filepath.Join(dir,"listening-history.json")}
func loadListeningHistory(){
 if dir==""{return};b,e:=os.ReadFile(historyPath());if e!=nil||len(b)>4<<20{return}
 var h []ListeningEntry;if json.Unmarshal(b,&h)==nil{if len(h)>historyLimit{h=h[:historyLimit]};listeningHistory=h}
}
func saveListeningHistory()error{
 if dir==""{return nil};b,e:=json.Marshal(listeningHistory);if e!=nil{return e};p:=historyPath();if e=os.WriteFile(p+".tmp",b,0600);e!=nil{return e};return os.Rename(p+".tmp",p)
}
// Caller holds mu. Count a track once, only when actual playback starts.
func recordListeningLocked(){
 if playback.ID==""||playback.historyRecorded||track.Title==""{return}
 playback.historyRecorded=true
 t:=track;t.Playing=false;t.Position=0
 q:="";if t.MusicID!=""{q="yandex-track:"+t.MusicID}else if playback.VideoID!=""{q="https://www.youtube.com/watch?v="+playback.VideoID}else{for _,o:=range queue{if o.ID==playback.ID{q=o.Query;break}}}
 listeningHistory=append([]ListeningEntry{{t,q,time.Now()}},listeningHistory...)
 if len(listeningHistory)>historyLimit{listeningHistory=listeningHistory[:historyLimit]}
 _=saveListeningHistory()
}
type StreamAlert struct{ID,Title,Artist,User,Cover,Service string;At time.Time}
var orderAlerts []StreamAlert
func recordOrderAlertLocked(id,q,user string){
 service:="Яндекс Музыка";if youtubeID(q)!=""{service="YouTube"}
 orderAlerts=append(orderAlerts,StreamAlert{ID:id,Title:q,User:user,Service:service,At:time.Now()})
 if len(orderAlerts)>20{orderAlerts=orderAlerts[len(orderAlerts)-20:]}
 // Fetch only metadata from the already supported services. The alert is
 // available immediately; late metadata can enrich it without delaying orders.
 token:=cfg.YandexToken
 go func(){
  ctx,cancel:=context.WithTimeout(context.Background(),8*time.Second);defer cancel()
  var t Track
  if y:=youtubeID(q);y!=""{t=resolveYouTube(ctx,y)}else if token!=""{
   var mt musicTrack
   if m:=linkRE.FindStringSubmatch(q);m!=nil{var d struct{Result []musicTrack};if musicGet(ctx,"https://api.music.yandex.net/tracks/"+m[3],token,&d,false)==nil&&len(d.Result)>0{mt=d.Result[0]}}else{var d struct{Result struct{Tracks struct{Results []musicTrack}}};if musicGet(ctx,"https://api.music.yandex.net/search?"+url.Values{"text":{q},"type":{"track"},"page":{"0"}}.Encode(),token,&d,false)==nil{for _,candidate:=range d.Result.Tracks.Results{if candidate.Available&&candidate.Title!=""{mt=candidate;break}}}}
   v:=libraryTrack(mt,nil);t=Track{MusicID:v.ID,Title:v.Title,Artist:v.Artist,CoverURL:v.Cover}
  }
  if t.Title==""{return};mu.Lock();defer mu.Unlock();for i:=range queue{if queue[i].ID==id&&queue[i].Status==statusWaiting{queue[i].ResolvedKey=resolvedTrackKey(t,q);queue[i].Display=orderDisplay(t.Artist,t.Title);save();break}};for i:=range orderAlerts{if orderAlerts[i].ID==id{orderAlerts[i].Title=t.Title;orderAlerts[i].Artist=t.Artist;orderAlerts[i].Cover=t.CoverURL;break}}
 }()
}
type StreamQueueItem struct{Title,User string}
func widgetQueue(q []Order,limit int)[]StreamQueueItem{
 out:=[]StreamQueueItem{};for _,o:=range q{if o.Status!=statusWaiting||localOrder(o){continue};name:=o.Display;if name==""{name=o.Query};out=append(out,StreamQueueItem{name,o.User});if len(out)>=limit{break}};return out
}
var spectrum []int
var spectrumAt time.Time
func streamWidgetsData(w http.ResponseWriter,r *http.Request){
 if r.Method!="GET"||r.Host!="127.0.0.1:"+port{http.Error(w,"Forbidden",403);return}
 mu.Lock();defer mu.Unlock()
 s:=extraSettings(cfg.Extras);bars:=[]int{};if track.Playing&&track.Service!="YouTube"&&time.Since(spectrumAt)<2*time.Second{bars=append(bars,spectrum...)}
 reply(w,map[string]any{"queue":widgetQueue(queue,s.QueueLimit),"alerts":orderAlerts,"bars":bars,"accent":s.WidgetAccent,"alertSeconds":s.AlertSeconds})
}
func extrasHandler(w http.ResponseWriter,r *http.Request){
 if r.Method!="POST"{http.Error(w,"POST required",405);return}
 var a struct{Action,Owner,ID string;Settings *ExtraSettings;Bars []int;Index int;At time.Time}
 if json.NewDecoder(http.MaxBytesReader(w,r.Body,65536)).Decode(&a)!=nil{http.Error(w,"Bad JSON",400);return}
 fail:=func(e error){reply(w,map[string]any{"ok":false,"error":e.Error()})}
 mu.Lock();defer mu.Unlock()
 switch a.Action{
 case "settings","widgetSettings","blacklistSettings":
  if a.Settings==nil{fail(errors.New("Нет настроек"));return};s:=*a.Settings;current:=extraSettings(cfg.Extras)
  if a.Action=="widgetSettings"{s.BlockTracks,s.BlockArtists,s.BlockUsers=current.BlockTracks,current.BlockArtists,current.BlockUsers}
  if a.Action=="blacklistSettings"{current.BlockTracks,current.BlockArtists,current.BlockUsers=s.BlockTracks,s.BlockArtists,s.BlockUsers;s=current}
  if e:=validateExtras(s);e!=nil{fail(e);return};old:=cfg.Extras;cfg.Extras=&s;if e:=saveChecked();e!=nil{cfg.Extras=old;fail(e);return}
 case "banTrack","banUser":
  oldSettings,oldQueue:=cfg.Extras,queue
  s,kept,added,err:=banFromQueue(extraSettings(cfg.Extras),queue,a.ID,a.Action,playback.ID,playback.Track);if err!=nil{fail(err);return}
  oldLog:=orderLog
  cfg.Extras=&s;queue=kept
  reason:="Трек заблокирован";if a.Action=="banUser"{reason="Пользователь заблокирован"}
  logRemovedLocked(oldQueue,kept,reason)
  if err=saveChecked();err!=nil{cfg.Extras=oldSettings;queue=oldQueue;orderLog=oldLog;fail(err);return}
  reply(w,map[string]any{"ok":true,"removed":len(oldQueue)-len(kept),"added":added});return
 case "history":
  reply(w,map[string]any{"ok":true,"history":listeningHistory});return
 case "clearHistory":
  old:=listeningHistory;listeningHistory=nil;if e:=saveListeningHistory();e!=nil{listeningHistory=old;fail(e);return}
 case "replay":
  i:=-1;for n,v:=range listeningHistory{if v.At.Equal(a.At){i=n;break}};if i<0{fail(errors.New("Запись не найдена. Обновите историю."));return};h:=listeningHistory[i];if h.Track.MusicID!=""{if _,e:=libraryQueueLocked([]string{h.Track.MusicID},true);e!=nil{fail(e);return}}else if h.Query!=""{if e:=addLocked(randomID(),h.Query,"Стример");e!=nil{fail(e);return}}else{fail(errors.New("Нет ссылки на трек"));return}
 case "spectrum":
  if playback.ID==""||a.ID!=playback.ID||a.Owner!=playback.Owner||playback.Track.Service=="YouTube"||len(a.Bars)!=32{fail(errors.New("Нет активного аудио"));return}
  for _,v:=range a.Bars{if v<0||v>255{fail(errors.New("Неверные данные"));return}}
  spectrum=append([]int(nil),a.Bars...);spectrumAt=time.Now()
 default:fail(errors.New("Неизвестная команда"));return
 }
 reply(w,map[string]any{"ok":true})
}
// Same-origin relay of only the already authorized, current MP3 URL.
// No catalog access, DRM handling, alternate URLs, or credentials from the browser.
var streamClient=&http.Client{Transport:func()*http.Transport{t:=http.DefaultTransport.(*http.Transport).Clone();t.ResponseHeaderTimeout=15*time.Second;return t}(),CheckRedirect:func(r *http.Request,via []*http.Request)error{if len(via)>4||!allowedMusicURL(r.URL.String()){return errors.New("Недопустимый аудиоадрес")};return nil}}
func audioStreamHandler(w http.ResponseWriter,r *http.Request){
 if r.Host!="127.0.0.1:"+port||(r.Method!="GET"&&r.Method!="HEAD"){http.Error(w,"Forbidden",403);return}
 mu.Lock();src:=playback.URL;valid:=playback.ID!=""&&r.URL.Query().Get("id")==playback.ID&&r.URL.Query().Get("owner")==playback.Owner&&playback.Track.Service!="YouTube";mu.Unlock()
 if !valid||!allowedMusicURL(src){http.Error(w,"Forbidden",403);return}
 ctx,cancel:=context.WithTimeout(r.Context(),30*time.Minute);defer cancel()
 req,e:=http.NewRequestWithContext(ctx,r.Method,src,nil);if e!=nil{http.Error(w,"Audio unavailable",502);return}
 if v:=r.Header.Get("Range");v!=""{req.Header.Set("Range",v)}
 req.Header.Set("User-Agent","MusicStream/"+version)
 req.Header.Set("Accept-Encoding","identity")
 res,e:=streamClient.Do(req);if e!=nil{http.Error(w,"Audio unavailable",502);return};defer res.Body.Close()
 if res.StatusCode!=200&&res.StatusCode!=206&&res.StatusCode!=416{http.Error(w,fmt.Sprintf("Audio HTTP %d",res.StatusCode),502);return}
 w.Header().Set("Content-Type","audio/mpeg");w.Header().Set("Cache-Control","no-store");w.Header().Set("X-Content-Type-Options","nosniff")
 for _,h:=range []string{"Content-Length","Content-Range","Accept-Ranges"}{if v:=res.Header.Get(h);v!=""{w.Header().Set(h,v)}}
 _ = http.NewResponseController(w).SetWriteDeadline(time.Time{})
 w.WriteHeader(res.StatusCode);if r.Method=="GET"{_,_=io.Copy(w,res.Body)}
}
