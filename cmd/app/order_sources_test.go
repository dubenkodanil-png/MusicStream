package main
import("strings";"testing";"encoding/json")
func TestOrderSources314(t *testing.T){
 yt:="https://www.youtube.com/watch?v=dQw4w9WgXcQ"
 for _,tc:=range []struct{s *OrderSourceSettings;y,yt bool;part string}{
 {nil,true,true,"Яндекс Музыку / YouTube"},
 {&OrderSourceSettings{true,false},true,false,"Яндекс Музыку."},
 {&OrderSourceSettings{false,true},false,true,"ссылку на видео YouTube"},
 {&OrderSourceSettings{false,false},false,false,"отключён"},
 }{
 if (checkOrderSource(tc.s,"artist song")==nil)!=tc.y || (checkOrderSource(tc.s,yt)==nil)!=tc.yt || (checkOrderSource(tc.s,"https://music.yandex.ru/album/1/track/2")==nil)!=tc.y {t.Fatal(tc)}
 if !strings.Contains(orderSourcePrompt(tc.s),tc.part)||len([]rune(orderSourcePrompt(tc.s)))>200{t.Fatal(tc)}
 }
 var c Config
 if json.Unmarshal([]byte(`{"Reward":"music"}`),&c)!=nil||orderSourcesOff(c.OrderSources)||!orderSources(c.OrderSources).YouTube{t.Fatal("legacy defaults")}
 if json.Unmarshal([]byte(`{"OrderSources":{"Yandex":false,"YouTube":false}}`),&c)!=nil||!orderSourcesOff(c.OrderSources){t.Fatal("disabled sources")}
}
