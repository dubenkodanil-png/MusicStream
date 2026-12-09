package main
import("testing";"strings")
func TestQueueBan317Canonical(t *testing.T){
 s:=extraSettings(nil);q:=[]Order{{ID:"a",User:"A",Query:"https://music.yandex.ru/album/1/track/12",Status:statusWaiting},{ID:"b",User:"B",Query:"https://music.yandex.ru/album/2/track/12",Status:statusWaiting},{ID:"c",User:"C",Query:"yandex-track:12",Status:statusPlaying},{ID:"d",User:"D",Query:"https://music.yandex.ru/album/1/track/13",Status:statusWaiting}}
 v,kept,added,e:=banFromQueue(s,q,"a","banTrack","c",Track{});if e!=nil||len(kept)!=2||kept[0].ID!="c"||kept[1].ID!="d"||len(added)!=1{t.Fatal(v,kept,added,e)}
 if !blockedOrder(v,"https://music.yandex.ru/album/9/track/12","X")||!blockedResolved(v,Track{MusicID:"12"},"other name","X"){t.Fatal(v)}
}
func TestQueueBan317User(t *testing.T){q:=[]Order{{ID:"a",User:"Viewer",Status:statusWaiting},{ID:"b",User:"viewer",Status:statusWaiting},{ID:"c",User:"Other",Status:statusWaiting},{ID:"d",User:"Viewer",Status:statusPlaying}};s,k,_,e:=banFromQueue(extraSettings(nil),q,"a","banUser","d",Track{});if e!=nil||len(k)!=2||k[0].ID!="c"||!blockedOrder(s,"song","VIEWER"){t.Fatal(s,k,e)};_,_,_,e=banFromQueue(s,[]Order{{ID:"local-a",User:"Стример"}},"local-a","banUser","",Track{});if e==nil{t.Fatal("streamer banned")}}
func TestQueueBan317TextAndYouTube(t *testing.T){q:=[]Order{{ID:"a",Query:"Song name",ResolvedKey:"yandex-track:123",Status:statusWaiting},{ID:"b",Query:"https://music.yandex.ru/album/2/track/123",Status:statusWaiting}};s,k,a,e:=banFromQueue(extraSettings(nil),q,"a","banTrack","",Track{});if e!=nil||len(k)!=0||len(a)!=2||!strings.Contains(s.BlockTracks,"Song name"){t.Fatal(s,k,a,e)};s.BlockTracks="youtube-id:dQw4w9WgXcQ";if !blockedOrder(s,"https://youtu.be/dQw4w9WgXcQ","u"){t.Fatal("youtube alias")}}
