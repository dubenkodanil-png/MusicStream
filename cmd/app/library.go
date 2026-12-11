package main

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "io"
 "math/rand"
 "net/http"
 "net/url"
 "regexp"
 "strings"
 "sync"
 "time"
)
const libraryBase="https://api.music.yandex.net"
const libraryPageSize=30
var libraryIDRE=regexp.MustCompile(`^[0-9]{1,24}$`)
func libraryID(s string)bool{return libraryIDRE.MatchString(s)}
func localOrder(o Order)bool{return strings.HasPrefix(o.ID,"local-")}
func countViewerOrders(q []Order)int{n:=0;for _,o:=range q{if !localOrder(o){n++}};return n}
func countLocalOrders(q []Order)int{return len(q)-countViewerOrders(q)}
func nextPlayableOrderIndex(q []Order,authorized bool)int{
 local:=-1
 for i,o:=range q{if o.Status!=statusWaiting||(!authorized&&youtubeID(o.Query)==""){continue};if !localOrder(o){return i};if local<0{local=i}}
 return local
}
func nextOrderIndex(q []Order)int{
 local:=-1
 for i,o:=range q {if o.Status!=statusWaiting{continue};if !localOrder(o){return i};if local<0{local=i}}
 return local
}
type LibraryTrack struct{ID,Title,Artist,Cover string;Duration int;Available,Liked bool}
func libraryTrack(t musicTrack,liked map[string]bool)LibraryTrack{
 names:=[]string{};for _,a:=range t.Artists{names=append(names,a.Name)}
 id:=string(t.ID);return LibraryTrack{id,t.Title,strings.Join(names,", "),trackCover(t),t.DurationMs/1000,t.Available,liked[id]}
}
var libraryMu sync.Mutex
var libraryCache struct{token,uid string;ids []string;at time.Time}
var libraryGet=musicGet
var libraryPost=postLibraryForm
func postLibraryForm(ctx context.Context,path,token string,form url.Values,out any)error{
 req,e:=http.NewRequestWithContext(ctx,http.MethodPost,libraryBase+path,strings.NewReader(form.Encode()));if e!=nil{return e}
 req.Header.Set("Authorization","OAuth "+token);req.Header.Set("Content-Type","application/x-www-form-urlencoded");req.Header.Set("User-Agent","MusicStream/"+version)
 c:=http.Client{Transport:musicHTTP.Transport,Timeout:12*time.Second,CheckRedirect:func(*http.Request,[]*http.Request)error{return http.ErrUseLastResponse}}
 res,e:=c.Do(req);if e!=nil{return errors.New("Не удалось связаться с Яндекс Музыкой")};defer res.Body.Close()
 if res.StatusCode!=200{return fmt.Errorf("Яндекс Музыка: HTTP %d",res.StatusCode)}
 if e=json.NewDecoder(io.LimitReader(res.Body,4<<20)).Decode(out);e!=nil{return errors.New("Некорректный ответ Яндекс Музыки")};return nil
}
func libraryLikes(ctx context.Context,token string,force bool)(string,[]string,error){
 if libraryCache.token==token&&!force&&time.Since(libraryCache.at)<20*time.Second{return libraryCache.uid,libraryCache.ids,nil}
 var a struct{Result struct{Account struct{UID json.Number}}}
 if e:=libraryGet(ctx,libraryBase+"/account/status",token,&a,false);e!=nil{return "",nil,e}
 uid:=string(a.Result.Account.UID);if !libraryID(uid){return "",nil,errors.New("Не удалось определить аккаунт Яндекс Музыки")}
 var d struct{Result struct{Library *struct{Tracks []struct{ID json.Number}}}}
 if e:=libraryGet(ctx,libraryBase+"/users/"+uid+"/likes/tracks",token,&d,false);e!=nil{return "",nil,e}
 if d.Result.Library==nil{return "",nil,errors.New("Яндекс не вернул библиотеку избранного")}
 ids:=[]string{};seen:=map[string]bool{}
 for _,t:=range d.Result.Library.Tracks{id:=string(t.ID);if libraryID(id)&&!seen[id]{ids=append(ids,id);seen[id]=true}}
 libraryCache.token=token;libraryCache.uid=uid;libraryCache.ids=ids;libraryCache.at=time.Now();return uid,ids,nil
}
func librarySet(ids []string)map[string]bool{m:=map[string]bool{};for _,id:=range ids{m[id]=true};return m}
func libraryDetails(ctx context.Context,token string,ids []string)([]musicTrack,error){
 if len(ids)==0{return []musicTrack{},nil}
 var d struct{Result []musicTrack}
 e:=libraryPost(ctx,"/tracks",token,url.Values{"track-ids":{strings.Join(ids,",")},"with-positions":{"false"}},&d)
 return d.Result,e
}
func libraryQueueLocked(ids []string,front bool)(int,error){return libraryQueueNamedLocked(ids,front,nil)}
func libraryQueueNamedLocked(ids []string,front bool,names map[string]string)(int,error){
 if updating{return 0,errors.New("Идёт обновление")}
 if cfg.YandexToken==""{return 0,errors.New("Войдите в Яндекс Музыку")}
 room:=cfg.MaxQueue-countLocalOrders(queue);if room<=0{return 0,errors.New("Очередь заполнена")}
 if len(ids)>room{ids=ids[:room]}
 add:=[]Order{}
 for _,id:=range ids{if !libraryID(id){return 0,errors.New("Неверный ID трека")};o:=Order{ID:"local-"+randomID(),Query:"yandex-track:"+id,ResolvedKey:"yandex-track:"+id,Display:names[id],User:"Стример",Status:statusWaiting,Created:time.Now()};if blockedQueued(extraSettings(cfg.Extras),o){continue};add=append(add,o)}
 if len(add)==0{return 0,errors.New("Нет доступных треков: проверьте чёрный список")}
 old:=queue
 if front{queue=append(add,queue...)}else{queue=append(append([]Order(nil),queue...),add...)}
 if e:=saveChecked();e!=nil{queue=old;return 0,e};return len(add),nil
}
func libraryHandler(w http.ResponseWriter,r *http.Request){
 if r.Method!="POST"{http.Error(w,"POST required",405);return}
 var a struct{Action,ID,Query string;Page int;Liked,Front bool}
 if json.NewDecoder(http.MaxBytesReader(w,r.Body,8192)).Decode(&a)!=nil{http.Error(w,"Bad JSON",400);return}
 fail:=func(e error){reply(w,map[string]any{"ok":false,"error":e.Error()})}
 mu.Lock();token,gen:=cfg.YandexToken,yandexAuthGeneration;mu.Unlock()
 if token==""{fail(errors.New("Войдите в Яндекс Музыку"));return}
 if a.Page<0||a.Page>100000{fail(errors.New("Неверная страница"));return}
 ctx,cancel:=context.WithTimeout(r.Context(),30*time.Second);defer cancel()
 libraryMu.Lock();defer libraryMu.Unlock()
 sameAccount:=func()bool{return cfg.YandexToken==token&&yandexAuthGeneration==gen}
 result:=map[string]any{"ok":true}
 switch a.Action{
 case "queue","shuffle":
  var ids []string
  if a.Action=="queue"{if !libraryID(a.ID){fail(errors.New("Неверный ID"));return};ids=[]string{a.ID}}else{
   _,all,e:=libraryLikes(ctx,token,true);if e!=nil{fail(e);return};ids=append([]string(nil),all...);rand.Shuffle(len(ids),func(i,j int){ids[i],ids[j]=ids[j],ids[i]})
  }
  names:=map[string]string{};batch:=ids;if len(batch)>30{batch=batch[:30]};if tracks,err:=libraryDetails(ctx,token,batch);err==nil{for _,t:=range tracks{names[string(t.ID)]=orderDisplay(metadataTrack(t).Artist,t.Title)}}
  mu.Lock();defer mu.Unlock();if !sameAccount(){fail(errors.New("Аккаунт изменился"));return};n,e:=libraryQueueNamedLocked(ids,a.Front,names);if e!=nil{fail(e);return};result["added"]=n;reply(w,result);return
 case "list","search","status","like":
  uid,ids,e:=libraryLikes(ctx,token,a.Action=="list"||a.Action=="like");if e!=nil{fail(e);return}
  liked:=librarySet(ids)
  switch a.Action{
  case "status":
   if !libraryID(a.ID){fail(errors.New("Неверный ID"));return};result["liked"]=liked[a.ID]
  case "like":
   if !libraryID(a.ID){fail(errors.New("Неверный ID"));return}
   mu.Lock();current:=sameAccount();mu.Unlock();if !current{fail(errors.New("Аккаунт изменился"));return}
   if liked[a.ID]!=a.Liked{
    action:="remove";if a.Liked{action="add-multiple"}
    var out struct{Result json.RawMessage;Error json.RawMessage}
    if e=libraryPost(ctx,"/users/"+uid+"/likes/tracks/"+action,token,url.Values{"track-ids":{a.ID}},&out);e!=nil{fail(e);return}
    if len(out.Error)>0&&string(out.Error)!="null"{fail(errors.New("Яндекс Музыка отклонила изменение"));return}
    libraryCache.at=time.Time{}
    _,ids,e=libraryLikes(ctx,token,true);if e!=nil{fail(e);return};liked=librarySet(ids)
    if liked[a.ID]!=a.Liked{fail(errors.New("Яндекс пока не подтвердил изменение. Обновите список."));return}
   }
   result["liked"]=liked[a.ID]
  case "list":
   start:=a.Page*libraryPageSize;if start>len(ids){start=len(ids)};end:=start+libraryPageSize;if end>len(ids){end=len(ids)}
   tracks,e:=libraryDetails(ctx,token,ids[start:end]);if e!=nil{fail(e);return}
   byID:=map[string]musicTrack{};for _,t:=range tracks{byID[string(t.ID)]=t}
   rows:=[]LibraryTrack{};for _,id:=range ids[start:end]{if t,ok:=byID[id];ok{rows=append(rows,libraryTrack(t,liked))}else{rows=append(rows,LibraryTrack{ID:id,Title:"Недоступный трек",Liked:true})}}
   result["tracks"]=rows;result["total"]=len(ids);result["more"]=end<len(ids)
  case "search":
   q:=strings.TrimSpace(a.Query);if q==""||len([]rune(q))>200{fail(errors.New("Введите запрос до 200 символов"));return}
   var d struct{Result struct{Tracks struct{Results []musicTrack;Total,PerPage int}}}
   if e=libraryGet(ctx,libraryBase+"/search?"+url.Values{"text":{q},"type":{"track"},"page":{fmt.Sprint(a.Page)}}.Encode(),token,&d,false);e!=nil{fail(e);return}
   rows:=[]LibraryTrack{};for _,t:=range d.Result.Tracks.Results{if libraryID(string(t.ID)){rows=append(rows,libraryTrack(t,liked))}}
   n:=d.Result.Tracks.PerPage;if n<=0{n=len(d.Result.Tracks.Results)}
   result["tracks"]=rows;result["total"]=d.Result.Tracks.Total;result["more"]=n>0&&(a.Page+1)*n<d.Result.Tracks.Total
  }
 default:fail(errors.New("Неизвестная команда"));return
 }
 mu.Lock();defer mu.Unlock();if !sameAccount(){fail(errors.New("Аккаунт изменился"));return};reply(w,result)
}
