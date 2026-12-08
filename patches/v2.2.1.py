from pathlib import Path
import sys
root = Path(sys.argv[1]) if len(sys.argv)>1 else Path('.')
base = (root/'VERSION').read_text().strip()
if base != '2.2.0' and not (base=='2.1.2' and '--test-base' in sys.argv):
    raise SystemExit('Requires 2.2.0')
def edit(path, pairs):
    p=root/path
    s=p.read_text(encoding='utf-8')
    for old,new in pairs:
        if s.count(old)!=1: raise RuntimeError(f'{path}: anchor count {s.count(old)}: {old[:100]}')
        s=s.replace(old,new,1)
    p.write_text(s,encoding='utf-8')
edit('cmd/app/main.go', [
 (f'var version = "{base}"','var version = "2.2.1"'),
 ('Title, Artist, Source, Error string','Title, Artist, Source, Error string\n\tRequester string `json:",omitempty"`'),
 ('ID, Query, User, Status string','ID, Query, User, Status string\n\tDisplay string `json:",omitempty"`'),
 ('queue = append(queue, Order{id, q, u, "Ожидает", time.Now()})','queue = append(queue, Order{ID:id, Query:q, User:u, Status:"Ожидает", Created:time.Now()})'),
 ('\tgo func() { time.Sleep(350 * time.Millisecond); openBrowser','\tgo queueMetadataLoop()\n\tgo func() { time.Sleep(350 * time.Millisecond); openBrowser'),
 ('Artist: "YandexMusicStream · тест OBS", Playing: true','Artist: "YandexMusicStream · тест OBS", Requester:"viewer_test", Playing: true'),
])
edit('cmd/app/player.go', [
 ('\t\tt.Source = playerSource','\t\t// The synthetic wave order has no query or user. Manual streamer orders are not Twitch requests.\n\t\tif o.Query != "" && o.User != "Стример" { t.Requester = o.User }\n\t\tt.Source = playerSource'),
 ('\t\t\t\tqueue[i].Status = statusPlaying','\t\t\t\tqueue[i].Display = orderDisplay(t.Artist,t.Title)\n\t\t\t\tqueue[i].Status = statusPlaying'),
])
(root/'cmd/app/queue_metadata.go').write_text('''package main

import (
 "context"
 "strings"
 "time"
)

func orderDisplay(artist,title string) string {
 title=strings.TrimSpace(title); artist=strings.TrimSpace(artist)
 if title=="" { return "" }; if artist=="" {return title}; return artist+" - "+title
}

// Metadata lookup is independent of audio resolution; no audio is downloaded here.
func lookupOrderDisplay(ctx context.Context, query, token string)(string,error){
 m:=linkRE.FindStringSubmatch(query); if m==nil{return "",nil}
 var d struct{Result []musicTrack}
 if e:=musicGet(ctx,"https://api.music.yandex.net/tracks/"+m[3],token,&d,false);e!=nil{return "",e}
 for _,t:=range d.Result {
  if string(t.ID)!=m[3] || strings.TrimSpace(t.Title)=="" {continue}
  var artists []string
  for _,a:=range t.Artists{if n:=strings.TrimSpace(a.Name);n!=""{artists=append(artists,n)}}
  return orderDisplay(strings.Join(artists,", "),t.Title),nil
 }
 return "",nil
}

// A single background worker resolves existing and newly added URLs, including restored
// queues. No network request is performed while holding mu. Failed lookups retry slowly.
func queueMetadataLoop(){
 retry:=map[string]time.Time{}
 ticker:=time.NewTicker(2*time.Second);defer ticker.Stop()
 for {
  enrichOneOrder(retry,time.Now())
  <-ticker.C
 }
}
func enrichOneOrder(retry map[string]time.Time, now time.Time){
 mu.Lock()
 token:=cfg.YandexToken
 live:=map[string]bool{}
 var selected Order
 for _,o:=range queue {
  if o.Display!="" || !linkRE.MatchString(o.Query) {continue}
  live[o.ID]=true
  if selected.ID=="" && !now.Before(retry[o.ID]){selected=o}
 }
 for id:=range retry{if !live[id]{delete(retry,id)}}
 mu.Unlock()
 if selected.ID=="" {return}
 retry[selected.ID]=now.Add(time.Minute)
 ctx,cancel:=context.WithTimeout(context.Background(),12*time.Second);defer cancel()
 display,e:=lookupOrderDisplay(ctx,selected.Query,token)
 if e!=nil || display==""{return}
 mu.Lock();defer mu.Unlock()
 if cfg.YandexToken!=token {delete(retry,selected.ID);return}
 for i:=range queue {
  if queue[i].ID==selected.ID && queue[i].Query==selected.Query && queue[i].Display=="" {
   queue[i].Display=display;save();break
  }
 }
}
''',encoding='utf-8')
edit('cmd/app/ui.html', [
 ("b.textContent=(i+1)+'. '+o.Query;", "let link=o.Query.match(/^https:\\/\\/music\\.yandex\\.(?:ru|com|kz|by)\\/album\\/\\d+\\/track\\/(\\d+)(?:\\?[^\\s]*)?$/);b.textContent=(i+1)+'. '+(o.Display||(link?'Трек #'+link[1]+' · название уточняется':o.Query));b.title=o.Query;"),
])
edit('cmd/app/overlay.html', [
 ('#artist{font-size:18px;color:#c4c6cf;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}', '#artist{font-size:18px;color:#c4c6cf;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}#requester{font-size:15px;color:#c4c6cf;margin-top:3px;white-space:nowrap;overflow:hidden;text-overflow:ellipsis}'),
 ('<div id="artist"></div>', '<div id="artist"></div><div id="requester" hidden></div>'),
 ("$('artist').textContent=t.Artist||'';", "$('artist').textContent=t.Artist||'';const requester=$('requester');requester.hidden=!t.Requester;requester.textContent=t.Requester?'Заказал: '+t.Requester:'';"),
])
edit('build.ps1', [(f"'{base}'","'2.2.1'")])
(root/'VERSION').write_text('2.2.1\n',encoding='utf-8')
(root/'cmd/app/v221_test.go').write_text('''package main

import (
 "context"
 "io"
 "net/http"
 "net/http/httptest"
 "strings"
 "testing"
 "time"
)
func TestMetadata221(t *testing.T){
 oldHTTP,oldCfg,oldQueue,oldSeen,oldDir:=musicHTTP,cfg,queue,seen,dir
 defer func(){musicHTTP,cfg,queue,seen,dir=oldHTTP,oldCfg,oldQueue,oldSeen,oldDir}()
 dir=t.TempDir();cfg=Config{MaxQueue:10,YandexToken:"test-token"};queue=nil;seen=map[string]bool{}
 const link="https://music.yandex.ru/album/1/track/42?utm_source=x"
 if e:=addLocked("q",link,"viewer");e!=nil{t.Fatal(e)}
 requests:=0
 musicHTTP=&http.Client{Transport:roundTripFunc(func(r *http.Request)(*http.Response,error){
  requests++; if r.URL.Path!="/tracks/42" || r.Header.Get("Authorization")!="OAuth test-token"{t.Fatal(r.URL)}
  return &http.Response{StatusCode:200,Body:io.NopCloser(strings.NewReader(`{"result":[{"id":"42","title":"Track","artists":[{"name":"Artist"},{"name":"Guest"}]}]}`)),Header:make(http.Header)},nil
 })}
 retry:=map[string]time.Time{};enrichOneOrder(retry,time.Now());enrichOneOrder(retry,time.Now())
 if requests!=1 || queue[0].Display!="Artist, Guest - Track" || queue[0].Query!=link || queue[0].Status!=statusWaiting{t.Fatal(requests,queue)}
 queue=nil;load();if len(queue)!=1||queue[0].Display!="Artist, Guest - Track"||queue[0].Query!=link{t.Fatal("persistence",queue)}
}
func TestRequester221(t *testing.T){
 oc,oq,os,od,op,ot,om,or:=cfg,queue,seen,dir,playback,track,mediaStatus,playerResolve
 defer func(){cfg,queue,seen,dir,playback,track,mediaStatus,playerResolve=oc,oq,os,od,op,ot,om,or}()
 dir=t.TempDir();cfg=Config{MaxQueue:10,YandexToken:"test-token"};queue=nil;seen=map[string]bool{};playback=PlayerSession{};track=Track{}
 playerResolve=func(context.Context,string,string)(string,Track,error){return "https://music.yandex.ru/song.mp3",Track{Title:"Song",Artist:"Artist"},nil}
 if e:=addLocked("viewer-order","Song","viewer_42");e!=nil{t.Fatal(e)}
 if e:=addLocked("manual-order","Song","Стример");e!=nil{t.Fatal(e)}
 owner:="test-owner-1234567890"
 claim:=func(){d:=playerReq(t,map[string]any{"Action":"claim","Owner":owner});if d["ok"]!=true{t.Fatal(d)}}
 event:=func(id,event string){d:=playerReq(t,map[string]any{"Action":"event","Owner":owner,"ID":id,"Event":event});if d["ok"]!=true{t.Fatal(d)}}
 claim();event("viewer-order","playing")
 if track.Requester!="viewer_42" || queue[0].Display!="Artist - Song"{t.Fatal(track,queue)}
 w:=httptest.NewRecorder();overlayData(w,httptest.NewRequest("GET","/api/overlay",nil));if !strings.Contains(w.Body.String(),`"Requester":"viewer_42"`){t.Fatal(w.Body.String())}
 event("viewer-order","ended");if track.Requester!=""{t.Fatal("stale requester")}
 claim();event("manual-order","playing");if track.Requester!=""{t.Fatal(track)}
 event("manual-order","ended")
 if !strings.Contains(overlay,"requester.textContent")||!strings.Contains(overlay,"requester.hidden=!t.Requester"){t.Fatal("overlay missing requester display")}
}
''',encoding='utf-8')
with (root/'README.md').open('a', encoding='utf-8') as f:
    f.write('\n## 2.2.1\n- Queued Yandex Music links receive artist and title in the background. Copy still preserves the original URL; cached metadata is persisted. Unresolved tracks use a track ID until metadata becomes available.\n- OBS shows the requester of an active Twitch song request; the line is hidden for manual tracks and My Wave. Test overlay includes a sample nickname.\n')
