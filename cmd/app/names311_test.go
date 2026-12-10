package main
import("testing";"strings")
func TestNames311(t *testing.T){for _,s:=range []string{"yandex-track:42458578","youtube-id:dQw4w9WgXcQ","Трек #42458578"}{if validOrderLabel(s){t.Fatal(s)}};if v:=readableOrderLabel("","yandex-track:42458578");strings.Contains(v,"42458578"){t.Fatal(v)};if readableOrderLabel("Artist - Song","yandex-track:42458578")!="Artist - Song"{t.Fatal("name lost")};if _,e:=parseYandexRedirect("https://music.yandex.com/#access_token=abc&state=s","s");e!=nil{t.Fatal(e)}}
