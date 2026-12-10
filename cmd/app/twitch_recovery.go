package main
import("context";"errors";"fmt";"io";"net";"net/url";"strings";"sync";"time")
var twitchRefreshMu sync.Mutex
var twitchRefreshForm=form
func isTwitch401(e error)bool{return e!=nil&&strings.Contains(e.Error(),"HTTP 401")}
func transientTwitch(e error)bool{
 if e==nil{return false};if isTwitch401(e)||errors.Is(e,context.DeadlineExceeded){return true}
 var n net.Error;if errors.As(e,&n){return true}
 s:=e.Error();return strings.Contains(s,"context deadline exceeded")||strings.Contains(s,"Client.Timeout")||strings.Contains(s,"HTTP 429")||strings.Contains(s,"HTTP 500")||strings.Contains(s,"HTTP 502")||strings.Contains(s,"HTTP 503")||strings.Contains(s,"HTTP 504")
}
// Refresh is serialized so rotating public-client refresh tokens are used only once.
// Do not overwrite credentials if the user signed out or switched accounts.
func refreshTwitchToken(ctx context.Context,oldToken,uid string)(string,error){
 twitchRefreshMu.Lock();defer twitchRefreshMu.Unlock()
 mu.Lock();c,gen,ag,actual:=cfg,twitchGeneration,authGeneration,twitchUID;mu.Unlock()
 if c.Token==""||(uid!=""&&uid!=actual){return "",errors.New("Подключите исходный аккаунт Twitch")}
 if c.Token!=oldToken{return c.Token,nil}
 if c.RefreshToken==""{return "",errors.New("Twitch HTTP 401: нет токена обновления; войдите заново")}
 var t tokenResponse
 if e:=twitchRefreshForm(ctx,"token",url.Values{"client_id":{c.ClientID},"grant_type":{"refresh_token"},"refresh_token":{c.RefreshToken}},&t);e!=nil{return "",fmt.Errorf("Twitch HTTP 401: обновление авторизации: %w",e)}
 if t.Access==""||t.Refresh==""{return "",errors.New("Twitch HTTP 401: обновление не выдало токены; войдите заново")}
 mu.Lock();defer mu.Unlock()
 if gen!=twitchGeneration||ag!=authGeneration||cfg.Token!=c.Token{return "",errors.New("Авторизация изменилась")}
 cfg.Token,cfg.RefreshToken=t.Access,t.Refresh
 if e:=saveChecked();e!=nil{return "",fmt.Errorf("Токен обновлён, но не сохранён: %w",e)}
 return t.Access,nil
}
var twitchRawJSON=httpJSON
// Retry only a definite unauthorized response; no ambiguous POST retries.
func twitchHelixJSON(ctx context.Context,method,u string,body io.Reader,headers map[string]string,out any)error{
 raw:=[]byte{};if body!=nil{b,e:=io.ReadAll(io.LimitReader(body,1<<20));if e!=nil{return e};raw=b}
 attempt:=func()error{return twitchRawJSON(ctx,method,u,strings.NewReader(string(raw)),headers,out)}
 e:=attempt();if !isTwitch401(e){return e}
 parsed,err:=url.Parse(u);if err!=nil||parsed.Host!="api.twitch.tv"||parsed.Scheme!="https"{return e}
 old:=strings.TrimPrefix(headers["Authorization"],"Bearer ")
 if old==""{return e}
 token,err:=refreshTwitchToken(ctx,old,parsed.Query().Get("broadcaster_id"));if err!=nil{return err}
 headers["Authorization"]="Bearer "+token
 return attempt()
}
func refundBackoff(attempt int)time.Duration{
 switch attempt{case 1:return 15*time.Second;case 2:return time.Minute;case 3:return 5*time.Minute;default:return 15*time.Minute}
}

// GET and reward configuration PATCH are safe to retry once when transport
// fails. Never repeat a creation POST, and let the refund outbox recheck status.
func twitchRewardJSON(ctx context.Context,method,u string,body io.Reader,headers map[string]string,out any)error{
 raw:=[]byte{};if body!=nil{b,e:=io.ReadAll(io.LimitReader(body,1<<20));if e!=nil{return e};raw=b}
 e:=twitchHelixJSON(ctx,method,u,strings.NewReader(string(raw)),headers,out)
 if e==nil||isTwitch401(e)||!transientTwitch(e)||(method!="GET"&&method!="PATCH")||ctx.Err()!=nil{return e}
 select{case <-ctx.Done():return ctx.Err();case <-time.After(time.Second):}
 return twitchHelixJSON(ctx,method,u,strings.NewReader(string(raw)),headers,out)
}
