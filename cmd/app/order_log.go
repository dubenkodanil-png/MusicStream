package main

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "net/http"
 "net/url"
 "strings"
 "time"
)

// Persist the cancellation outbox together with the queue. Never store OAuth
// tokens in log entries or send a refund to a different known broadcaster.
type OrderLogEntry struct {
 ID,OrderID,User,Query,Reason,Event string
 Display string `json:",omitempty"`
 RewardCost int `json:",omitempty"`
 RewardID,BroadcasterID string
 Refund,RefundError string
 Attempts int
 RetryAt time.Time
 At time.Time
}
var orderLog []OrderLogEntry
const refundPending="Ожидает возврата"
const refundDone="Баллы возвращены"
const refundFailed="Возврат не выполнен"
const refundNone="Не требуется"
func viewerOrder(o Order)bool{return o.User!=""&&o.User!="Стример"&&!localOrder(o)}
func logOrderLocked(o Order,event,reason string,refund bool){
 entry:=OrderLogEntry{ID:randomID(),OrderID:o.ID,User:o.User,Query:o.Query,Display:o.Display,RewardCost:o.RewardCost,Reason:reason,Event:event,RewardID:o.RewardID,BroadcasterID:o.BroadcasterID,Refund:refundNone,At:time.Now()}
 if refund&&viewerOrder(o){
  entry.Refund=refundPending
  // Legacy orders lack these identifiers. Resolve against the selected reward
  // only at execution time, and persist the IDs only after confirmation.
  for _,x:=range orderLog{if x.OrderID==entry.OrderID&&x.Refund!=refundNone{return}}
 }
 // Keep outstanding cancellations even if the ordinary journal reaches its limit.
 next:=append([]OrderLogEntry{entry},orderLog...)
 out:=make([]OrderLogEntry,0,len(next));ordinary:=0
 for _,x:=range next{if x.Refund==refundPending||x.Refund==refundFailed{out=append(out,x)}else if ordinary<500{out=append(out,x);ordinary++}}
 orderLog=out
}
func logRemovedLocked(before,after []Order,reason string){
 kept:=map[string]bool{};for _,o:=range after{kept[o.ID]=true}
 for _,o:=range before{if !kept[o.ID]{logOrderLocked(o,"Удалён",reason,true)}}
}
func removeOrdersLocked(id string,all bool)error{
 old,oldLog:=queue,orderLog
 kept:=make([]Order,0,len(queue));found:=false
 for _,o:=range queue{
  if !all&&o.ID!=id{kept=append(kept,o);continue}
  found=true
  if o.ID==playback.ID||o.Status==statusSending||o.Status==statusResolving||o.Status==statusPlaying{
   if !all{return errors.New("Остановите или пропустите текущий трек")}
   kept=append(kept,o);continue
  }
 }
 if !all&&!found{return errors.New("Заказ уже отсутствует в очереди")}
 queue=kept;logRemovedLocked(old,kept,"Удалён стримером вручную")
 if e:=saveChecked();e!=nil{queue=old;orderLog=oldLog;return e}
 return nil
}
type refundResponse struct{Data []struct{ID,Status string;Reward struct{ID string};BroadcasterID string `json:"broadcaster_id"`}}
func refundStatus(out refundResponse,o OrderLogEntry)string{
 for _,v:=range out.Data{if v.ID==o.OrderID&&v.Reward.ID==o.RewardID&&v.BroadcasterID==o.BroadcasterID{return v.Status}}
 return ""
}
var refundHTTP=twitchHelixJSON
func cancelRedemption(ctx context.Context,c Config,o OrderLogEntry)error{
 if o.OrderID==""||o.RewardID==""||o.BroadcasterID==""{return errors.New("Неизвестны ID награды или канала. Выберите исходную награду Twitch и повторите возврат.")}
 endpoint:="https://api.twitch.tv/helix/channel_points/custom_rewards/redemptions?"+url.Values{"broadcaster_id":{o.BroadcasterID},"reward_id":{o.RewardID},"id":{o.OrderID}}.Encode()
 headers:=map[string]string{"Authorization":"Bearer "+c.Token,"Client-Id":c.ClientID,"Content-Type":"application/json"}
 // Check the precise redemption first: handles retries after a response was
 // lost and prevents falsely claiming a completed or unrelated redemption.
 var out refundResponse
 if e:=refundHTTP(ctx,"GET",endpoint,nil,headers,&out);e!=nil{return fmt.Errorf("Проверка награды Twitch: %w",e)}
 switch refundStatus(out,o){case "CANCELED":return nil;case "FULFILLED":return errors.New("Награда уже выполнена в Twitch; автоматический возврат невозможен");case "UNFULFILLED":default:return errors.New("Заказ не найден в выбранной награде Twitch")}
 out=refundResponse{}
 if e:=refundHTTP(ctx,"PATCH",endpoint,strings.NewReader(`{"status":"CANCELED"}`),headers,&out);e!=nil{return fmt.Errorf("Twitch не подтвердил возврат: %w",e)}
 if refundStatus(out,o)!="CANCELED"{return errors.New("Twitch не подтвердил отмену награды")}
 return nil
}
func refundWorker(){
 for {
  time.Sleep(time.Second)
  mu.Lock()
  c,uid:=cfg,twitchUID
  var job OrderLogEntry
  if uid!=""&&c.Token!=""&&c.ClientID!=""{
   for i:=len(orderLog)-1;i>=0;i--{x:=orderLog[i];if x.Refund==refundPending&&!time.Now().Before(x.RetryAt)&&(x.BroadcasterID==""||x.BroadcasterID==uid){job=x;break}}
  }
  mu.Unlock()
  if job.ID==""{continue}
  if job.BroadcasterID==""{job.BroadcasterID=uid}
  if job.RewardID==""{job.RewardID=c.RewardID}
  ctx,cancel:=context.WithTimeout(context.Background(),65*time.Second)
  err:=cancelRedemption(ctx,c,job);cancel()
  mu.Lock()
  for i:=range orderLog{if orderLog[i].ID==job.ID&&orderLog[i].Refund==refundPending{
   // Persist newly established identifiers only after a confirmed cancellation.
   if err==nil{orderLog[i].Refund=refundDone;orderLog[i].RefundError="";orderLog[i].RewardID=job.RewardID;orderLog[i].BroadcasterID=job.BroadcasterID}else{orderLog[i].Attempts++;orderLog[i].RefundError=err.Error();if transientTwitch(err)&&orderLog[i].Attempts<5{orderLog[i].Refund=refundPending;orderLog[i].RetryAt=time.Now().Add(refundBackoff(orderLog[i].Attempts))}else{orderLog[i].Refund=refundFailed}}
   if e:=saveChecked();e!=nil{orderLog[i].RefundError+="; журнал не сохранён: "+e.Error()}
   break
  }}
  mu.Unlock()
 }
}
func orderLogHandler(w http.ResponseWriter,r *http.Request){
 if r.Method!="POST"{http.Error(w,"POST required",405);return}
 var a struct{Action,ID string}
 if json.NewDecoder(http.MaxBytesReader(w,r.Body,8192)).Decode(&a)!=nil{http.Error(w,"Bad JSON",400);return}
 mu.Lock();defer mu.Unlock()
 if a.Action!="retry"{reply(w,map[string]any{"ok":false,"error":"Неизвестная команда"});return}
 for i,x:=range orderLog{if x.ID==a.ID&&x.Refund==refundFailed{
  if x.BroadcasterID!=""&&twitchUID!=x.BroadcasterID{reply(w,map[string]any{"ok":false,"error":"Подключите исходный аккаунт Twitch"});return}
  orderLog[i].Refund=refundPending;orderLog[i].RefundError="";orderLog[i].Attempts=0;orderLog[i].RetryAt=time.Time{}
  if e:=saveChecked();e!=nil{orderLog[i]=x;reply(w,map[string]any{"ok":false,"error":e.Error()});return}
  reply(w,map[string]any{"ok":true});return
 }}
 reply(w,map[string]any{"ok":false,"error":"Нет возврата для повтора"})
}
