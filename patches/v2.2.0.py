from pathlib import Path
import re, sys
root = Path(sys.argv[1]) if len(sys.argv)>1 else Path('.')
if (root/'VERSION').read_text().strip() != '2.1.2':
    raise SystemExit('Patch requires the verified 2.1.2 source archive')
def edit(path, pairs):
    p=root/path
    s=p.read_text(encoding='utf-8')
    for old,new in pairs:
        if s.count(old)!=1: raise RuntimeError(f'{path}: anchor count {s.count(old)}: {old[:100]}')
        s=s.replace(old,new,1)
    p.write_text(s,encoding='utf-8')
edit('cmd/app/main.go', [
 ('var version = "2.1.2"','var version = "2.2.0"\nvar embeddedTwitchClientID string'),
 ('AutoInstall: true, HidePaused:', 'AutoInstall: true, MyWave: true, HidePaused:'),
 ('AutoCheck, AutoInstall, HidePaused, AutoPlay', 'AutoCheck, AutoInstall, HidePaused, AutoPlay, MyWave'),
 ('\n\tfor i := range queue {\n\t\tif queue[i].Status == statusPlaying', '\n\tapplyEmbeddedTwitchLocked()\n\tfor i := range queue {\n\t\tif queue[i].Status == statusPlaying'),
 ('\tc.Token = ""\n\tc.RefreshToken = ""\n\tc.YandexToken = ""','\tc.Token = ""\n\tc.RefreshToken = ""\n\tc.ClientID = ""\n\tc.YandexToken = ""'),
 ('"playerID": playback.ID,','"playerID": playback.ID, "playerWave": playback.Wave, "twitchConfigured": cfg.ClientID != "",'),
 ('Config            Config','Config            Config\n\t\tWidth, Height int'),
 ('c.ClientID = strings.TrimSpace(c.ClientID)','c.ClientID = cfg.ClientID'),
 ('\tcase "add":\n', '\tcase "window":\n\t\te = saveWindowSize(a.Width, a.Height)\n\tcase "add":\n'),
 ('Сначала сохраните Client ID','Вход Twitch не настроен в этой сборке. Обратитесь к разработчику.'),
 ('if hiddenCmd(p, "--app="+u).Start() == nil {','args := []string{"--app="+u}\n\t\t\t\tif u == "http://127.0.0.1:"+port+"/" {\n\t\t\t\t\targs = append(args, "--user-data-dir="+filepath.Join(dir,"edge-profile"), "--no-first-run", "--autoplay-policy=no-user-gesture-required")\n\t\t\t\t\tif size := readWindowSize(); size.Width > 0 { args = append(args, fmt.Sprintf("--window-size=%d,%d",size.Width,size.Height)) }\n\t\t\t\t}\n\t\t\t\tif hiddenCmd(p, args...).Start() == nil {'),
])
(root/'cmd/app/window.go').write_text('''package main

import (
 "encoding/json"
 "fmt"
 "os"
 "path/filepath"
 "strings"
)

type WindowSize struct { Width, Height int }
func validWindowSize(s WindowSize) bool { return s.Width >= 320 && s.Height >= 240 && s.Width <= 16384 && s.Height <= 16384 }
func readWindowSize() WindowSize {
 var s WindowSize
 b, err := os.ReadFile(filepath.Join(dir,"window.json"))
 if err != nil || json.Unmarshal(b,&s) != nil || !validWindowSize(s) { return WindowSize{} }
 return s
}
func saveWindowSize(w,h int) error {
 s := WindowSize{w,h}
 if !validWindowSize(s) { return fmt.Errorf("Недопустимый размер окна") }
 if readWindowSize() == s { return nil }
 b,err:=json.Marshal(s); if err != nil {return err}
 p:=filepath.Join(dir,"window.json")
 if err=os.WriteFile(p+".tmp",b,0600); err!=nil {return err}
 return os.Rename(p+".tmp",p)
}
// Migrate legacy configurations; only a registered build-time ID can replace one.
func applyEmbeddedTwitchLocked() {
 id:=strings.TrimSpace(embeddedTwitchClientID)
 if id!="" && cfg.ClientID!=id {
  cfg.ClientID=id
  cfg.Token, cfg.RefreshToken, cfg.RewardID = "", "", ""
 }
}
''',encoding='utf-8')
edit('cmd/app/twitch.go', [('Неверный Twitch Client ID / токен','Авторизация относится к другой версии приложения. Войдите заново.')])
edit('cmd/app/player.go', [
 ('\tLast           time.Time','\tLast           time.Time\n\tWave bool'),
 ('\t\tif playback.ID != "" {\n\t\t\tmu.Unlock()\n\t\t\tfail("Плеер уже занят','\t\tif updating { mu.Unlock(); ok(map[string]any{"empty":true}); return }\n\t\tif playback.ID != "" {\n\t\t\tmu.Unlock()\n\t\t\tfail("Плеер уже занят'),
 ('\t\tif o.ID == "" {\n\t\t\tmu.Unlock()\n\t\t\tok(map[string]any{"empty": true})\n\t\t\treturn\n\t\t}\n\t\ttok := cfg.YandexToken\n\t\tplayback = PlayerSession{ID: o.ID, Owner: a.Owner, Last: time.Now()}','\t\twave := o.ID == ""\n\t\tif wave {\n\t\t\tif !cfg.MyWave || (cfg.AutoCheck && cfg.AutoInstall && newer(release.Tag) && validUpdateAsset(release) && !time.Now().Before(updateRetryAfter)) {\n\t\t\t\tmaybeAutoInstallLocked(); mu.Unlock(); ok(map[string]any{"empty":true}); return\n\t\t\t}\n\t\t\to.ID = "wave-"+randomID()\n\t\t}\n\t\ttok := cfg.YandexToken\n\t\tplayback = PlayerSession{ID: o.ID, Owner: a.Owner, Last: time.Now(), Wave:wave}'),
 ('\t\tsrc, t, e := playerResolve(ctx, o.Query, tok)','\t\tvar src string; var t Track; var e error\n\t\tif wave { src,t,e=waveResolve(ctx,tok) } else { src,t,e=playerResolve(ctx,o.Query,tok) }'),
 ('ok(map[string]any{"id": o.ID, "url": src, "track": t})','ok(map[string]any{"id": o.ID, "url": src, "track": t, "wave":wave})'),
 ('mediaStatus = "Встроенный плеер · воспроизведение"','mediaStatus = "Встроенный плеер · воспроизведение"\n\t\t\tif playback.Wave { mediaStatus = "Моя волна · воспроизведение" }'),
 ('\tif !t.Available || t.Title == "" || string(t.ID) == ""','\treturn resolveMusicTrack(ctx,t,token)\n}\nfunc resolveMusicTrack(ctx context.Context,t musicTrack,token string)(string,Track,error){\n\tif !t.Available || t.Title == "" || string(t.ID) == ""'),
])
(root/'cmd/app/wave.go').write_text('''package main

import (
 "context"
 "errors"
 "net/url"
 "sync"
)
var waveResolve = resolveWave
var waveMu sync.Mutex
var waveToken, waveCursor string
var wavePending []musicTrack
// Fetch personalized station recommendations for the signed-in user. No alternative
// catalogs or anonymous preview streams are used. Orders are chosen first in claim.
func resolveWave(ctx context.Context,token string)(string,Track,error){
 waveMu.Lock(); defer waveMu.Unlock()
 if token=="" {return "",Track{},errors.New("Войдите в Яндекс Музыку")}
 if token!=waveToken {waveToken=token;waveCursor="";wavePending=nil}
 var lastErr error
 for attempt:=0;attempt<5;attempt++ {
  if ctx.Err()!=nil {return "",Track{},ctx.Err()}
  if len(wavePending)==0 {
   q:=url.Values{"settings2":{"true"}}
   if waveCursor!="" {q.Set("queue",waveCursor)}
   var d struct{Result struct{Sequence []struct{Track musicTrack}}}
   if e:=musicGet(ctx,"https://api.music.yandex.net/rotor/station/user:onyourwave/tracks?"+q.Encode(),token,&d,false);e!=nil{return "",Track{},e}
   for _,item:=range d.Result.Sequence {if item.Track.Available && item.Track.Title!="" && string(item.Track.ID)!=waveCursor {wavePending=append(wavePending,item.Track)}}
   if len(wavePending)==0 {return "",Track{},errors.New("Моя волна не вернула доступных треков")}
  }
  t:=wavePending[0];wavePending=wavePending[1:];waveCursor=string(t.ID)
  src,tr,e:=resolveMusicTrack(ctx,t,token)
  if e==nil {return src,tr,nil};lastErr=e
 }
 if lastErr!=nil {return "",Track{},lastErr};return "",Track{},errors.New("Моя волна недоступна")
}
''',encoding='utf-8')
p=root/'cmd/app/ui.html'; s=p.read_text(encoding='utf-8')
s,n=re.subn(r'<details id="clientSetup">.*?</details>','',s,count=1,flags=re.S);assert n==1
s=s.replace("'ClientID','Reward'", "'Reward'",1).replace("'AutoCheck','AutoInstall'];", "'AutoCheck','AutoInstall','MyWave'];",1)
s=s.replace(";$('clientSetup').open=!d.config.ClientID",'',1)
s=s.replace("$('connect').onclick=async()=>{if(!$('ClientID').value.trim()){$('clientSetup').open=true;toast('Укажите Client ID публичного приложения Twitch');return}if(await act('save',{Config:settings()}))act('connect')}","$('connect').onclick=()=>act('connect')",1)
assert "$('ClientID')" not in s and 'clientSetup' not in s
s=s.replace('<button class="primary" id="save">','<label class="check"><input type="checkbox" id="MyWave">Воспроизводить Мою волну, когда нет заказов</label><button class="primary" id="save">',1)
s=s.replace('hasWaiting=false,authorized=false,lastEvent','hasWaiting=false,authorized=false,waveEnabled=false,autoStarted=false,waveRetryAt=0,lastEvent',1)
s=s.replace("if(running&&!activeID&&!claiming&&!transitioning&&!d.queue.some(o=>o.Status==='Ожидает'))msgPlayer('Очередь пуста. Ожидаю новые заказы.');",'',1)
s=s.replace('authorized=d.musicAuthorized;',"authorized=d.musicAuthorized;waveEnabled=!!d.config.MyWave;if(authorized&&waveEnabled&&!autoStarted){autoStarted=true;running=true}",1)
s=s.replace('&&hasWaiting)claim();','&&(hasWaiting||(waveEnabled&&Date.now()>=waveRetryAt)))claim();',1)
s=s.replace("if(d.empty){msgPlayer('Очередь пуста. Ожидаю новые заказы.');return}","if(d.empty){msgPlayer('Очередь пуста. Ожидание.');waveRetryAt=Date.now()+5000;return}",1)
s=s.replace("msgPlayer('Загружен: '+d.track.Artist", "msgPlayer((d.wave?'Моя волна: ':'Заказ: ')+d.track.Artist",1)
s=s.replace("}catch(e){running=false;msgPlayer(e.message)}finally{claiming=false;", "}catch(e){waveRetryAt=Date.now()+15000;msgPlayer(e.message)}finally{claiming=false;",1)
s=s.replace("$('startPlayer').onclick=()=>{", "$('startPlayer').onclick=()=>{autoStarted=true;waveRetryAt=0;",1)
s=s.replace("$('stopPlayer').onclick=()=>{running=false;", "$('stopPlayer').onclick=()=>{autoStarted=true;running=false;",1)
s=s.replace("$('clearMusic').onclick=async()=>{running=false;", "$('clearMusic').onclick=async()=>{autoStarted=false;running=false;",1)
s=s.replace('controls();refresh();setInterval(refresh,1500);', '''// Only report a changed, non-minimized panel size. The host restores it on launch.
let sizeTimer, lastSize=outerWidth+'x'+outerHeight;
function reportSize(){const w=outerWidth,h=outerHeight,s=w+'x'+h;if(w<320||h<240||document.visibilityState==='hidden'||s===lastSize)return;lastSize=s;fetch('/api/action',{method:'POST',headers,keepalive:true,body:JSON.stringify({Action:'window',Width:w,Height:h})}).catch(()=>{lastSize=''})}
window.addEventListener('resize',()=>{clearTimeout(sizeTimer);sizeTimer=setTimeout(reportSize,250)});
window.addEventListener('pagehide',()=>{clearTimeout(sizeTimer);const w=outerWidth,h=outerHeight;if(w>=320&&h>=240&&w+'x'+h!==lastSize)fetch('/api/action',{method:'POST',headers,keepalive:true,body:JSON.stringify({Action:'window',Width:w,Height:h})}).catch(()=>{})});
controls();refresh();setInterval(refresh,1500);''',1)
p.write_text(s,encoding='utf-8')
edit('build.ps1', [("'2.1.2'","'2.2.0'"), ('go build -trimpath -ldflags "-s -w -H windowsgui -X main.version=$Version" -o cmd/setup/payload.exe ./cmd/app', '''$appFlags="-s -w -H windowsgui -X main.version=$Version"
if($env:TWITCH_CLIENT_ID){if($env:TWITCH_CLIENT_ID -notmatch '^[A-Za-z0-9]+$'){throw 'Invalid public Twitch app identifier'};$appFlags += " -X main.embeddedTwitchClientID=$env:TWITCH_CLIENT_ID"}
go build -trimpath -ldflags $appFlags -o cmd/setup/payload.exe ./cmd/app''')])
(root/'VERSION').write_text('2.2.0\n',encoding='utf-8')
(root/'cmd/app/v220_test.go').write_text('''package main
import("context";"testing";"strings";"net/http";"net/http/httptest")
func TestWindowPersistence220(t *testing.T){old:=dir;defer func(){dir=old}();dir=t.TempDir();if readWindowSize()!=(WindowSize{}){t.Fatal("default")};if e:=saveWindowSize(1234,876);e!=nil{t.Fatal(e)};if readWindowSize()!=(WindowSize{1234,876}){t.Fatal("size")};if saveWindowSize(0,0)==nil||readWindowSize()!=(WindowSize{1234,876}){t.Fatal("invalid size overwrote geometry")}}
func TestWavePriority220(t *testing.T){oc,oq,op,ot,os,od,ow,or,ou,ol,ose:=cfg,queue,playback,track,mediaStatus,dir,waveResolve,playerResolve,updating,release,seen;defer func(){cfg,queue,playback,track,mediaStatus,dir,waveResolve,playerResolve,updating,release,seen=oc,oq,op,ot,os,od,ow,or,ou,ol,ose}();dir=t.TempDir();cfg=Config{MyWave:true,YandexToken:"test",MaxQueue:10};queue=nil;seen=map[string]bool{};playback=PlayerSession{};updating=false;release=Release{};waveResolve=func(context.Context,string)(string,Track,error){return "https://music.yandex.ru/w.mp3",Track{Title:"Wave"},nil};playerResolve=func(context.Context,string,string)(string,Track,error){return "https://music.yandex.ru/q.mp3",Track{Title:"Order"},nil};owner:="test-owner-1234567890";claim:=func()map[string]any{return playerReq(t,map[string]any{"Action":"claim","Owner":owner})};end:=func(id any){d:=playerReq(t,map[string]any{"Action":"event","Owner":owner,"ID":id,"Event":"ended"});if d["ok"]!=true{t.Fatal(d)}};d:=claim();if d["wave"]!=true{t.Fatal(d)};if e:=addLocked("q","Order","viewer");e!=nil{t.Fatal(e)};end(d["id"]);d=claim();if d["id"]!="q"||d["wave"]!=false{t.Fatal(d)};end(d["id"]);d=claim();if d["wave"]!=true{t.Fatal(d)};end(d["id"]);cfg.MyWave=false;d=claim();if d["empty"]!=true{t.Fatal(d)}}
func TestTwitchIDHidden220(t *testing.T){oc,oe,od:=cfg,embeddedTwitchClientID,dir;defer func(){cfg,embeddedTwitchClientID,dir=oc,oe,od}();dir=t.TempDir();cfg.ClientID="legacy-id";embeddedTwitchClientID="";applyEmbeddedTwitchLocked();if cfg.ClientID!="legacy-id"{t.Fatal("migration")};embeddedTwitchClientID="registered-id";cfg.Token="old";applyEmbeddedTwitchLocked();if cfg.ClientID!="registered-id"||cfg.Token!=""{t.Fatal("migration")};w:=httptest.NewRecorder();state(w,httptest.NewRequest(http.MethodGet,"/",nil));if strings.Contains(w.Body.String(),"registered-id")||strings.Contains(ui,"clientSetup"){t.Fatal("public UI contains ID")}}
''',encoding='utf-8')
# Do not expose the public app identifier or an obsolete input hint in the UI.
edit('cmd/app/main.go', [('ClientID, Token, RefreshToken, Reward, RewardID, Accent, YandexExe, YandexToken, YandexLogin string','ClientID string `json:",omitempty"`\n\tToken, RefreshToken, Reward, RewardID, Accent, YandexExe, YandexToken, YandexLogin string')])
edit('cmd/app/ui.html', [
 ('чужому Client ID','другому приложению'),
 ('waveEnabled=false,autoStarted=false,waveRetryAt=0','waveEnabled=false,autoStarted=false,activeWave=false,waveRetryAt=0'),
 ('&&(hasWaiting||(waveEnabled&&Date.now()>=waveRetryAt)))claim();','&&Date.now()>=waveRetryAt&&(hasWaiting||waveEnabled))claim();'),
 ('activeID=d.id;','activeID=d.id;activeWave=!!d.wave;waveRetryAt=0;'),
 ("let id=activeID;activeID='';","let id=activeID;activeID='';activeWave=false;"),
 ("if(activeID){running=false;msgPlayer('Ошибка воспроизведения: проверьте доступ и сеть. Заказ сохранён.');finish('error')}","if(activeID){if(activeWave){waveRetryAt=Date.now()+15000;msgPlayer('Не удалось воспроизвести трек Моей волны. Повтор через 15 секунд.')}else{msgPlayer('Ошибка воспроизведения: проверьте доступ и сеть. Заказ сохранён.')}finish('error')}"),
])
with (root/'README.md').open('a', encoding='utf-8') as f:
    f.write('\n## 2.2.0\n- Window size is persisted in window.json; Edge runs the panel in its own local app profile.\n- My Wave fallback uses the signed-in Yandex account and the unofficial rotor station endpoint; queued requests always take priority after the current track. Wave can be disabled.\n- Twitch ID is omitted from the UI; compile with the registered Public application\'s TWITCH_CLIENT_ID environment variable. Existing locally configured ID is retained until a different registered ID is built in. Fresh installations without a built-in ID cannot authorize Twitch. Never set a client secret.\n- Live audio, the Yandex endpoint and Windows window restoration need end-to-end testing.\n')
