package main

import (
 "context"
 "encoding/json"
 "errors"
 "fmt"
 "net/url"
 "strings"
 "sync"
 "time"
)

type OrderSourceSettings struct { Yandex, YouTube bool }
var errYandexOrdersOff=errors.New("Заказы из Яндекс Музыки отключены")
var errYouTubeOrdersOff=errors.New("Заказы из YouTube отключены")
var rewardWriteMu sync.Mutex
func orderSources(s *OrderSourceSettings) OrderSourceSettings {
 if s==nil{return OrderSourceSettings{true,true}};return *s
}
func orderSourcesOff(s *OrderSourceSettings) bool {v:=orderSources(s);return !v.Yandex&&!v.YouTube}
func checkOrderSource(s *OrderSourceSettings,q string)error{
 v:=orderSources(s)
 if youtubeID(q)!="" {if !v.YouTube{return errYouTubeOrdersOff};return nil}
 if !v.Yandex{return errYandexOrdersOff};return nil
}
func orderSourcePrompt(s *OrderSourceSettings)string{
 v:=orderSources(s)
 switch {
 case v.Yandex&&v.YouTube:return "Введите исполнителя и название трека или ссылку на Яндекс Музыку / YouTube."
 case v.Yandex:return "Введите исполнителя и название трека или ссылку на Яндекс Музыку."
 case v.YouTube:return "Вставьте ссылку на видео YouTube."
 default:return "Заказ музыки временно отключён."
 }
}
// Called with rewardWriteMu held. Save local gates even when Twitch is offline;
// only change the active reward's prompt and the pause owned by this feature.
func saveOrderSources(ctx context.Context,s *OrderSourceSettings)(map[string]any,error){
 if s==nil{return nil,fmt.Errorf("Нет настроек источников")}
 mu.Lock()
 old:=cfg.OrderSources;v:=*s;cfg.OrderSources=&v
 if e:=saveChecked();e!=nil{cfg.OrderSources=old;mu.Unlock();return nil,e}
 c,uid,gen:=cfg,twitchUID,twitchGeneration
 mu.Unlock()
 result:=map[string]any{"ok":true,"synced":false,"prompt":orderSourcePrompt(s)}
 if uid==""||c.Token=="" {result["message"]="Источники сохранены. Описание обновится после входа в Twitch.";return result,nil}
 if c.RewardID=="" {result["message"]="Источники сохранены. Выберите или создайте управляемую награду Twitch.";return result,nil}
 ctx,cancel:=context.WithTimeout(ctx,65*time.Second);defer cancel()
 q:=url.Values{"broadcaster_id":{uid},"id":{c.RewardID}}
 endpoint:="https://api.twitch.tv/helix/channel_points/custom_rewards?"+q.Encode()
 headers:=map[string]string{"Authorization":"Bearer "+c.Token,"Client-Id":c.ClientID,"Content-Type":"application/json"}
 var current struct {Data []helixReward `json:"data"`}
 if e:=twitchRewardJSON(ctx,"GET",endpoint,nil,headers,&current);e!=nil||len(current.Data)!=1{
  result["message"]="Источники сохранены, но награда Twitch не прочитана. Повторите синхронизацию.";return result,nil
 }
 paused:=current.Data[0].Paused; marker:=c.SourceAutoPause
 patch:=map[string]any{"prompt":orderSourcePrompt(s),"is_user_input_required":true}
 if orderSourcesOff(s) {
  patch["is_paused"]=true
  if !paused {marker=c.RewardID}
 } else if marker==c.RewardID {
  patch["is_paused"]=false;marker=""
 }
 raw,_:=json.Marshal(patch)
 var out struct {Data []helixReward `json:"data"`}
 if e:=twitchRewardJSON(ctx,"PATCH",endpoint,strings.NewReader(string(raw)),headers,&out);e!=nil||len(out.Data)!=1{
  result["message"]="Источники сохранены, но Twitch не обновил описание. Повторите синхронизацию.";return result,nil
 }
 mu.Lock()
 defer mu.Unlock()
 if gen!=twitchGeneration||cfg.RewardID!=c.RewardID{
  result["message"]="Награда или аккаунт изменились. Повторите синхронизацию.";return result,nil
 }
 cfg.SourceAutoPause=marker
 if e:=saveChecked();e!=nil{result["message"]="Описание обновлено, но не удалось сохранить состояние паузы.";return result,nil}
 result["synced"]=true;result["paused"]=out.Data[0].Paused;result["rewardID"]=c.RewardID;result["message"]="Источники и описание награды Twitch обновлены."
 return result,nil
}
func refundDisabledOrder(ctx context.Context,c Config,uid,reward,id string)error{
 if reward==""||id==""||uid=="" {return fmt.Errorf("нет идентификатора награды")}
 q:=url.Values{"broadcaster_id":{uid},"reward_id":{reward},"id":{id}}
 ctx,cancel:=context.WithTimeout(ctx,10*time.Second);defer cancel()
 var out any
 return httpJSON(ctx,"PATCH","https://api.twitch.tv/helix/channel_points/custom_rewards/redemptions?"+q.Encode(),strings.NewReader(`{"status":"CANCELED"}`),map[string]string{"Authorization":"Bearer "+c.Token,"Client-Id":c.ClientID,"Content-Type":"application/json"},&out)
}
