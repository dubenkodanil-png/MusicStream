package main
import("context";"crypto/sha256";"encoding/hex";"encoding/json";"errors";"net/http";"strings";"time")
type ModerationEvent struct{Action,Kind,Name,Reason string;At time.Time}
func moderationAudit(s *ExtraSettings,action string,r ModerationRule){s.ModerationAudit=append([]ModerationEvent{{Action:action,Kind:r.Kind,Name:moderationLabel(r),Reason:r.Reason,At:time.Now()}},s.ModerationAudit...);if len(s.ModerationAudit)>100{s.ModerationAudit=s.ModerationAudit[:100]}}
type ModerationRule struct{ID,Kind,Value,Display,Reason,Cover string;Aliases []string;Created,Expires time.Time}
func(r ModerationRule)active(now time.Time)bool{return r.Expires.IsZero()||now.Before(r.Expires)}
func moderationRules(s ExtraSettings)[]ModerationRule{
 out:=append([]ModerationRule{},s.Bans...);known:=map[string]bool{};for _,r:=range out{known[r.ID]=true}
 for _,v:=range []struct{kind,list string}{{"track",s.BlockTracks},{"artist",s.BlockArtists},{"user",s.BlockUsers}}{for _,line:=range strings.Split(v.list,"\n"){value:=strings.TrimSpace(line);if value==""{continue};h:=sha256.Sum256([]byte(v.kind+"\x00"+value));id:="legacy-"+hex.EncodeToString(h[:]);if known[id]{continue};known[id]=true;out=append(out,ModerationRule{ID:id,Kind:v.kind,Value:value,Aliases:[]string{value}})}}
 return out
}
func migrateModeration(s ExtraSettings)ExtraSettings{s.Bans=moderationRules(s);s.BlockTracks,s.BlockArtists,s.BlockUsers="","","";return s}
func effectiveModeration(s ExtraSettings,now time.Time)ExtraSettings{for _,r:=range s.Bans{if !r.active(now){continue};values:=r.Aliases;if len(values)==0{values=[]string{r.Value}};for _,v:=range values{switch r.Kind{case "track":s.BlockTracks+="\n"+v;case "artist":s.BlockArtists+="\n"+v;case "user":s.BlockUsers+="\n"+v}}};s.Bans=nil;return s}
func moderationTrackValue(s string)string{if k:=orderTrackKey(s);k!=""{return k};return strings.TrimSpace(s)}
func moderationLabel(r ModerationRule)string{if r.Kind!="track"{return r.Value};if validOrderLabel(r.Display)&&!libraryID(r.Display){return r.Display};if libraryID(r.Value)||strings.HasPrefix(r.Value,"youtube-id:")||strings.HasPrefix(r.Value,"yandex-track:")||orderTrackKey(r.Value)!=""{return "Название уточняется…"};return readableOrderLabel("",r.Value)}
func moderationMatchRule(r ModerationRule,o Order,now time.Time)bool{
 if !r.active(now){return false};s:=effectiveModeration(ExtraSettings{Bans:[]ModerationRule{r}},now)
 if blockedQueued(s,o){return true};if validOrderLabel(o.Display){if i:=strings.Index(o.Display," - ");i>0{artist,title:=o.Display[:i],o.Display[i+3:];if r.Kind=="artist"{if blockMatch(s.BlockArtists,artist){return true};for _,a:=range strings.Split(artist,","){if blockMatch(s.BlockArtists,a){return true}}};if r.Kind=="track"{return blockMatch(s.BlockTracks,title)||blockMatch(s.BlockTracks,artist+" — "+title)}}};return false
}
func sameModerationValue(kind,a,b string)bool{if kind=="track"{a,b=moderationTrackValue(a),moderationTrackValue(b);if strings.HasPrefix(a,"youtube-id:")||strings.HasPrefix(b,"youtube-id:"){return a==b}};return blockMatch(a,b)}
func validateModerationRule(r ModerationRule)error{if r.Kind!="track"&&r.Kind!="artist"&&r.Kind!="user"{return errors.New("Выберите тип блокировки")};if strings.TrimSpace(r.Value)==""||len([]rune(r.Value))>300||strings.ContainsAny(r.Value,"\r\n")||len([]rune(r.Reason))>300{return errors.New("Проверьте значение и причину (до 300 символов)")};if r.Kind=="user"&&(strings.TrimSpace(strings.TrimPrefix(r.Value,"@"))==""||blockMatch(r.Value,"Стример")){return errors.New("Нельзя заблокировать стримера")};return nil}
func moderationExpiry(minutes int,now time.Time)(time.Time,error){if minutes<0||minutes>525600{return time.Time{},errors.New("Срок блокировки: от 1 минуты до 365 дней или бессрочно")};if minutes==0{return time.Time{},nil};return now.Add(time.Duration(minutes)*time.Minute),nil}
// Moderation stops are distinct from normal skips: no wave feedback.
var moderatedPlayer struct{ID,Owner string}
var recentlyModerated []struct{ID,Owner string}
func markModeratedLocked(old PlayerSession){if old.ID==""{return};moderatedPlayer.ID,moderatedPlayer.Owner=old.ID,old.Owner;recentlyModerated=append(recentlyModerated,moderatedPlayer);if len(recentlyModerated)>32{recentlyModerated=recentlyModerated[len(recentlyModerated)-32:]}}
func wasModeratedLocked(id,owner string)bool{if id==""{return false};for _,v:=range recentlyModerated{if v.ID==id&&v.Owner==owner{return true}};return moderatedPlayer.ID==id&&moderatedPlayer.Owner==owner}
func commitModerationLocked(s ExtraSettings,rule *ModerationRule)(int,error){
 oldSettings,oldQueue,oldLog:=cfg.Extras,queue,orderLog
 oldPlayback,oldTrack,oldStatus:=playback,track,mediaStatus
 cfg.Extras=&s;stopped:=false;now:=time.Now()
 if rule!=nil&&rule.active(now){
  restrictions:=effectiveModeration(ExtraSettings{Bans:[]ModerationRule{*rule}},now)
  kept:=make([]Order,0,len(queue))
  for _,o:=range queue{
   match:=moderationMatchRule(*rule,o,now)
   if o.ID==playback.ID&&playback.ID!=""{match=match||blockedResolved(restrictions,playback.Track,o.Query,o.User);if match{stopped=true}}
   if !match{kept=append(kept,o)}
  }
  if playback.ID!=""&&playback.Wave&&blockedResolved(restrictions,playback.Track,"",""){stopped=true}
  queue=kept;logRemovedLocked(oldQueue,kept,"Блокировка в чёрном списке")
  if stopped{playback=PlayerSession{};track=Track{};mediaStatus="Трек заблокирован · переход к следующему"}
 }
 if err:=saveChecked();err!=nil{cfg.Extras,queue,orderLog=oldSettings,oldQueue,oldLog;playback,track,mediaStatus=oldPlayback,oldTrack,oldStatus;return 0,err}
 if stopped{markModeratedLocked(oldPlayback);spectrum=nil}
 return len(oldQueue)-len(queue),nil
}
func addModerationLocked(rule ModerationRule)(int,error){
 if e:=validateModerationRule(rule);e!=nil{return 0,e};s:=migrateModeration(extraSettings(cfg.Extras))
 for _,r:=range s.Bans{if r.Kind==rule.Kind&&r.active(time.Now()){for _,v:=range r.Aliases{if sameModerationValue(r.Kind,v,rule.Value){return 0,errors.New("Такая блокировка уже существует. Измените её в списке.")}}}}
 if len(s.Bans)>=10000{return 0,errors.New("Достигнут лимит записей; удалите истёкшие блокировки")};s.Bans=append([]ModerationRule{rule},s.Bans...);moderationAudit(&s,"Блокировка добавлена",rule);return commitModerationLocked(s,&rule)
}
func moderationQueueBanLocked(id,kind,reason string,minutes int)(int,error){
 now:=time.Now();expires,e:=moderationExpiry(minutes,now);if e!=nil{return 0,e};var selected Order;for _,o:=range queue{if o.ID==id{selected=o;break}};if selected.ID==""{return 0,errors.New("Заказ уже отсутствует в очереди")}
 _,_,aliases,e:=banFromQueue(extraSettings(nil),queue,id,kind,playback.ID,playback.Track);if e!=nil{return 0,e}
 r:=ModerationRule{ID:randomID(),Kind:"track",Value:aliases[0],Aliases:aliases,Display:selected.Display,Reason:reason,Created:now,Expires:expires}
 if kind=="banUser"{r.Kind="user";r.Display=selected.User};if id==playback.ID&&kind=="banTrack"&&track.Title!=""{r.Display=orderDisplay(track.Artist,track.Title);r.Cover=track.CoverURL};return addModerationLocked(r)
}
func moderationLog(x OrderLogEntry)bool{return strings.Contains(strings.ToLower(x.Reason),"чёрн")||strings.Contains(strings.ToLower(x.Reason),"заблокирован")}
type ModerationStats struct{Active,Temporary,Rejected,Refunded,UnknownCost,Pending,Failed int;Points int64}
func moderationDataLocked(now time.Time)map[string]any{
 rules:=moderationRules(extraSettings(cfg.Extras));stats:=ModerationStats{};names:=map[string]string{}
 for _,o:=range queue{if validOrderLabel(o.Display){names[o.Query]=o.Display;if o.ResolvedKey!=""{names[o.ResolvedKey]=o.Display}}};for _,h:=range listeningHistory{if validOrderLabel(h.Track.Title){names[h.Query]=orderDisplay(h.Track.Artist,h.Track.Title);if k:=resolvedTrackKey(h.Track,h.Query);k!=""{names[k]=orderDisplay(h.Track.Artist,h.Track.Title)}}};for _,x:=range orderLog{if validOrderLabel(x.Display){names[x.Query]=x.Display;if k:=orderTrackKey(x.Query);k!=""{names[k]=x.Display}}}
 for i:=range rules{r:=&rules[i];if r.active(now){stats.Active++;if !r.Expires.IsZero(){stats.Temporary++}};if r.Kind=="track"&&!validOrderLabel(r.Display){for _,v:=range r.Aliases{if n:=names[v];validOrderLabel(n){r.Display=n;break}}};r.Display=moderationLabel(*r)}
 events:=[]OrderLogEntry{};seenOrders:=map[string]bool{};for _,x:=range orderLog{if !moderationLog(x){continue};if len(events)<100{events=append(events,x)};if seenOrders[x.OrderID]&&x.OrderID!=""{continue};seenOrders[x.OrderID]=true;stats.Rejected++;switch x.Refund{case refundDone:stats.Refunded++;if x.RewardCost>0{stats.Points+=int64(x.RewardCost)}else{stats.UnknownCost++};case refundPending:stats.Pending++;case refundFailed:stats.Failed++}}
 userRejected:=map[string]int{};unique:=map[string]bool{};for _,x:=range orderLog{if !moderationLog(x)||x.User==""||x.User=="Стример"||unique[x.OrderID]{continue};unique[x.OrderID]=true;userRejected[normalized(strings.TrimPrefix(strings.TrimSpace(x.User),"@"))]++};counts:=map[string]int{};for _,r:=range rules{if r.Kind=="user"{counts[r.ID]=userRejected[normalized(strings.TrimPrefix(strings.TrimSpace(r.Value),"@"))]}}
 return map[string]any{"ok":true,"rules":rules,"stats":stats,"events":events,"audit":extraSettings(cfg.Extras).ModerationAudit,"userRejected":counts,"now":now}
}
func moderationHandler(w http.ResponseWriter,r *http.Request){
 if r.Method!="POST"{http.Error(w,"POST required",405);return};var a struct{Action,ID,Kind,Value,Reason string;IDs []string;Minutes int;KeepExpiry bool}
 if json.NewDecoder(http.MaxBytesReader(w,r.Body,65536)).Decode(&a)!=nil{http.Error(w,"Bad JSON",400);return};mu.Lock();defer mu.Unlock();beforeID:=playback.ID;fail:=func(e error){reply(w,map[string]any{"ok":false,"error":e.Error()})};now:=time.Now();var removed int;var err error
 switch a.Action{case "list":
 case "add":expires,e:=moderationExpiry(a.Minutes,now);if e!=nil{fail(e);return};v:=strings.TrimSpace(a.Value);if a.Kind=="track"{v=moderationTrackValue(v)};if a.Kind=="user"{v=strings.TrimPrefix(v,"@")};removed,err=addModerationLocked(ModerationRule{ID:randomID(),Kind:a.Kind,Value:v,Aliases:[]string{v},Reason:strings.TrimSpace(a.Reason),Created:now,Expires:expires})
 case "banTrack","banUser":removed,err=moderationQueueBanLocked(a.ID,a.Action,strings.TrimSpace(a.Reason),a.Minutes)
 case "banCurrent":removed,err=moderationCurrentBanLocked(a.ID,strings.TrimSpace(a.Reason),a.Minutes)
 case "edit":s:=migrateModeration(extraSettings(cfg.Extras));found:=false;for i:=range s.Bans{if s.Bans[i].ID!=a.ID{continue};found=true;rule:=s.Bans[i];rule.Reason=strings.TrimSpace(a.Reason);if !a.KeepExpiry{rule.Expires,err=moderationExpiry(a.Minutes,now)};if err==nil{err=validateModerationRule(rule)};if err==nil{s.Bans[i]=rule;moderationAudit(&s,"Блокировка изменена",rule);removed,err=commitModerationLocked(s,&rule)};break};if !found{err=errors.New("Блокировка не найдена")}
 case "remove":if len(a.IDs)==0{fail(errors.New("Выберите блокировки"));return};ids:=map[string]bool{};for _,id:=range a.IDs{ids[id]=true};s:=migrateModeration(extraSettings(cfg.Extras));kept:=make([]ModerationRule,0,len(s.Bans));for _,rule:=range s.Bans{if !ids[rule.ID]{kept=append(kept,rule)}else{moderationAudit(&s,"Блокировка снята",rule)}};s.Bans=kept;_,err=commitModerationLocked(s,nil)
 default:err=errors.New("Неизвестная команда")}
 if err!=nil{fail(err);return};d:=moderationDataLocked(now);d["removed"]=removed;if beforeID!=""&&playback.ID!=beforeID{d["stoppedID"]=beforeID};reply(w,d)
}
func moderationMetadataLoop(){
 retry:=map[string]time.Time{};for{time.Sleep(4*time.Second);mu.Lock();s:=extraSettings(cfg.Extras);token:=cfg.YandexToken;var target ModerationRule;var query string;live:=map[string]bool{}
 for _,rule:=range moderationRules(s){if rule.Kind!="track"||validOrderLabel(rule.Display)||!rule.active(time.Now()){continue};v:=rule.Value;if libraryID(v){v="yandex-track:"+v};if strings.HasPrefix(v,"youtube-id:"){v="https://youtu.be/"+strings.TrimPrefix(v,"youtube-id:")};if orderTrackKey(v)==""{continue};if youtubeID(v)==""&&token==""{continue};live[rule.ID]=true;if target.ID==""&&!time.Now().Before(retry[rule.ID]){target=rule;query=v}}
 for id:=range retry{if !live[id]{delete(retry,id)}};mu.Unlock();if target.ID==""{continue};retry[target.ID]=time.Now().Add(2*time.Minute)
 ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second);tr,e:=lookupOrderTrack(ctx,query,token);cancel();name:=orderDisplay(tr.Artist,tr.Title);if e!=nil||!validOrderLabel(name){continue}
 mu.Lock();if youtubeID(query)!=""||cfg.YandexToken==token{s=migrateModeration(extraSettings(cfg.Extras));for i:=range s.Bans{if s.Bans[i].ID==target.ID&&s.Bans[i].Value==target.Value&&!validOrderLabel(s.Bans[i].Display){s.Bans[i].Display=name;s.Bans[i].Cover=tr.CoverURL;old:=cfg.Extras;cfg.Extras=&s;if err:=saveChecked();err!=nil{cfg.Extras=old};break}}};mu.Unlock()
 }
}

func rejectModeratedPlaybackLocked(o Order,t Track)error{
 oldQueue,oldLog,oldPlayback,oldTrack,oldStatus:=queue,orderLog,playback,track,mediaStatus
 kept:=make([]Order,0,len(queue));for _,v:=range queue{if v.ID==o.ID{v.Display=orderDisplay(t.Artist,t.Title);logOrderLocked(v,"Отклонён","Трек в чёрном списке",true)}else{kept=append(kept,v)}}
 queue=kept;playback=PlayerSession{};track=Track{};mediaStatus="Трек заблокирован · переход к следующему"
 if e:=saveChecked();e!=nil{queue,orderLog,playback,track,mediaStatus=oldQueue,oldLog,oldPlayback,oldTrack,oldStatus;return e}
 markModeratedLocked(oldPlayback);spectrum=nil;return nil
}

func moderationCurrentBanLocked(id,reason string,minutes int)(int,error){
 if id==""||id!=playback.ID||playback.Track.Title==""{return 0,errors.New("Активный трек уже изменился")}
 if !playback.Wave{return moderationQueueBanLocked(id,"banTrack",reason,minutes)}
 now:=time.Now();expires,e:=moderationExpiry(minutes,now);if e!=nil{return 0,e}
 t:=playback.Track;key:=resolvedTrackKey(t,"");if key==""{key=strings.TrimSpace(t.Title)};if key==""{return 0,errors.New("Нет идентификатора трека")}
 return addModerationLocked(ModerationRule{ID:randomID(),Kind:"track",Value:key,Aliases:[]string{key},Display:orderDisplay(t.Artist,t.Title),Cover:t.CoverURL,Reason:reason,Created:now,Expires:expires})
}
