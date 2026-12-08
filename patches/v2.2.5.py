from pathlib import Path
import sys
root=Path(sys.argv[1]) if len(sys.argv)>1 else Path('.')
if (root/'VERSION').read_text().strip()!='2.2.4': raise SystemExit('Requires 2.2.4')
def once(s,a,b):
    if s.count(a)!=1: raise RuntimeError(f'anchor {s.count(a)}: {a[:100]}')
    return s.replace(a,b,1)
def edit(path,a,b):
    p=root/path;p.write_text(once(p.read_text(encoding='utf-8'),a,b),encoding='utf-8')
edit('cmd/app/main.go','var version = "2.2.4"','var version = "2.2.5"')
edit('cmd/app/main.go','type Track struct {','type Track struct {\n CoverURL string `json:",omitempty"`')
edit('cmd/app/player.go','type musicTrack struct {','type musicTrack struct {\n CoverURI string `json:"coverUri"`\n Albums []struct { CoverURI string `json:"coverUri"` }')
edit('cmd/app/player.go','Duration: t.DurationMs / 1000}', 'Duration: t.DurationMs / 1000, CoverURL: trackCover(t)}')
(root/'cmd/app/cover.go').write_text('''package main
import("net/url";"strings")
// Use only HTTPS artwork on the known Yandex image CDN; never attach account credentials.
func coverURL(raw string) string {
 raw=strings.TrimSpace(raw);if raw==""{return ""};if !strings.Contains(raw,"://"){raw="https://"+raw};raw=strings.ReplaceAll(raw,"%%","400x400")
 u,e:=url.Parse(raw);if e!=nil||u.Scheme!="https"||u.User!=nil||u.Port()!=""||u.RawQuery!=""||u.Fragment!=""||!strings.HasPrefix(u.Path,"/get-"){return ""}
 switch strings.ToLower(u.Hostname()){case "avatars.yandex.net","avatars.mds.yandex.net","avatars.mds.yandex.ru":return u.String()};return ""
}
func trackCover(t musicTrack)string{if s:=coverURL(t.CoverURI);s!=""{return s};for _,a:=range t.Albums{if s:=coverURL(a.CoverURI);s!=""{return s}};return ""}
''',encoding='utf-8')
p=root/'cmd/app/ui.html';s=p.read_text(encoding='utf-8')
a=s.index('<div class="track" id="track">');b=s.index('<p class="notice" id="playerMessage">',a)
s=s[:a]+'''<div class="player-head"><div class="cover-frame"><span id="coverFallback" aria-hidden="true">♫</span><img id="trackCover" alt="Обложка трека" referrerpolicy="no-referrer" hidden></div><div class="player-info"><div class="player-kicker">СЕЙЧАС ИГРАЕТ</div><div class="track" id="track">—</div><p id="artist" class="muted"></p><p id="playerRequester" hidden></p><span class="pill" id="media"></span></div></div><audio id="audio" preload="none"></audio><div class="player-seek"><input id="seek" type="range" min="0" max="1000" value="0" aria-label="Позиция воспроизведения" disabled><div class="player-times"><span id="elapsed">0:00</span><span id="totalTime">0:00</span></div></div><div class="player-toolbar"><div class="transport"><button id="startPlayer" class="primary play-main" title="Старт очереди">▶ Старт</button><button id="togglePlayer" class="primary play-main" hidden>Ⅱ Пауза</button><button id="nextPlayer" title="Следующий трек" aria-label="Следующий трек" disabled>⏭</button><button id="stopPlayer" title="Стоп" aria-label="Стоп" disabled>■</button></div><div class="player-volume"><button id="mutePlayer" title="Отключить звук" aria-label="Отключить звук">🔊</button><input id="volumePlayer" type="range" min="0" max="100" value="100" aria-label="Громкость"><span id="volumeText">100%</span></div></div><button id="soundTest" class="sound-test">Проверить звук</button>'''+s[b:]
s=once(s,'</style>', '''.player-head{display:flex;align-items:center;gap:18px;margin:6px 0 20px}.cover-frame{position:relative;display:grid;place-items:center;flex:0 0 132px;aspect-ratio:1;border-radius:14px;overflow:hidden;background:linear-gradient(145deg,#34384c,#222333);border:1px solid #444858}.cover-frame span{font-size:52px;color:var(--yellow)}.cover-frame img{position:absolute;inset:0;width:100%;height:100%;object-fit:cover}.player-info{min-width:0;flex:1}.player-info p{margin:5px 0 10px;overflow-wrap:anywhere}.player-kicker{font-size:10px;font-weight:700;letter-spacing:1.6px;color:var(--yellow);margin-bottom:6px}#playerRequester{font-size:13px;color:#bf9cff}.player-seek input,.player-volume input{accent-color:var(--yellow);padding:0;border:0;margin:0;cursor:pointer;min-width:0}.player-times{display:flex;justify-content:space-between;font-size:12px;color:var(--muted);font-variant-numeric:tabular-nums;margin:4px 0 12px}.player-toolbar{display:flex;align-items:center;justify-content:space-between;gap:12px;flex-wrap:wrap}.transport,.player-volume{display:flex;align-items:center;gap:8px}.transport button,.player-volume button{min-width:42px;height:42px;padding:8px}.transport .play-main{min-width:100px}.player-volume{flex:1;justify-content:flex-end;min-width:140px}.player-volume input{max-width:100px;flex:1}.player-volume span{font-size:12px;min-width:37px;color:var(--muted);text-align:right}.sound-test{font-size:12px;margin-top:12px;background:transparent;padding:6px 10px}.player-head [hidden],.transport [hidden]{display:none!important}@media(max-width:500px){.cover-frame{flex-basis:94px}.player-head{gap:12px}.player-info .track{font-size:19px}.player-volume{justify-content:flex-start}}\n</style>''')
s=once(s,"$('artist').textContent=d.track.Artist||'';","$('artist').textContent=d.track.Artist||'';renderArtwork(d.track);")
s=once(s,'function controls(){', '''let lastCover='',seekEditing=false;
function renderArtwork(t){const img=$('trackCover'),fallback=$('coverFallback'),src=t.CoverURL||'';if(src!==lastCover){lastCover=src;img.hidden=true;fallback.hidden=false;img.removeAttribute('src');if(src){try{let u=new URL(src);if(u.protocol==='https:'&&['avatars.yandex.net','avatars.mds.yandex.net','avatars.mds.yandex.ru'].includes(u.hostname)&&!u.username&&!u.password&&!u.port)img.src=u.href}catch(e){}}}const r=$('playerRequester');r.hidden=!t.Requester;r.textContent=t.Requester?'Заказал: '+t.Requester:''}
$('trackCover').onload=()=>{if($('trackCover').getAttribute('src')){$('trackCover').hidden=false;$('coverFallback').hidden=true}};
$('trackCover').onerror=()=>{$('trackCover').hidden=true;$('coverFallback').hidden=false};
function timeLabel(n){n=Number.isFinite(n)&&n>=0?Math.floor(n):0;return Math.floor(n/60)+':'+String(n%60).padStart(2,'0')}
function syncPlayer(){const dur=Number.isFinite(audio.duration)&&audio.duration>0?audio.duration:0,pos=audio.currentTime||0,seek=$('seek');seek.disabled=!activeID||!dur;if(!seekEditing){seek.value=dur?Math.round(pos/dur*1000):0;$('elapsed').textContent=timeLabel(pos)}$('totalTime').textContent=timeLabel(dur);$('startPlayer').hidden=!!activeID;$('togglePlayer').hidden=!activeID;$('togglePlayer').disabled=transitioning;$('togglePlayer').textContent=audio.paused?'▶ Продолжить':'Ⅱ Пауза';$('volumePlayer').value=Math.round(audio.volume*100);$('volumeText').textContent=Math.round(audio.volume*100)+'%';$('mutePlayer').textContent=audio.muted||audio.volume===0?'🔇':'🔊';$('mutePlayer').setAttribute('aria-pressed',String(audio.muted));$('mutePlayer').title=audio.muted?'Включить звук':'Отключить звук';$('mutePlayer').setAttribute('aria-label',$('mutePlayer').title)}
$('togglePlayer').onclick=()=>{if(!activeID)return;if(audio.paused)audio.play().catch(e=>msgPlayer('Не удалось продолжить воспроизведение'));else audio.pause()};
$('seek').oninput=()=>{seekEditing=true;$('elapsed').textContent=timeLabel(Number($('seek').value)*audio.duration/1000)};
$('seek').onchange=()=>{if(activeID&&Number.isFinite(audio.duration)&&audio.duration>0)audio.currentTime=Number($('seek').value)*audio.duration/1000;seekEditing=false;syncPlayer()};
$('seek').onblur=()=>{seekEditing=false;syncPlayer()};
$('volumePlayer').oninput=()=>{audio.volume=Number($('volumePlayer').value)/100;syncPlayer()};$('mutePlayer').onclick=()=>{audio.muted=!audio.muted;syncPlayer()};
for(const e of ['timeupdate','durationchange','loadedmetadata','play','pause','volumechange','emptied'])audio.addEventListener(e,syncPlayer);
function controls(){syncPlayer();''')
s=once(s,"if(!running){await finish('stop');return}audio.src=d.url;","if(!running){await finish('stop');return}renderArtwork(d.track);$('track').textContent=d.track.Title||'Нет активного трека';$('artist').textContent=d.track.Artist||'';audio.src=d.url;")
s=once(s,"activeID='';activeWave=false;audio.pause();","activeID='';activeWave=false;seekEditing=false;renderArtwork({});$('track').textContent='Нет активного трека';$('artist').textContent='';audio.pause();")
s=s.replace('Нажмите Play на аудиоплеере.','Нажмите «Продолжить» на плеере.')
p.write_text(s,encoding='utf-8')
edit('build.ps1',"'2.2.4'","'2.2.5'")
(root/'VERSION').write_text('2.2.5\n',encoding='utf-8')
(root/'cmd/app/v225_test.go').write_text('''package main
import("testing";"strings";"encoding/json")
func TestCover225(t *testing.T){var tr musicTrack;if e:=json.Unmarshal([]byte(`{"coverUri":"avatars.yandex.net/get-music-content/12/abc/%%"}`),&tr);e!=nil{t.Fatal(e)};if got:=trackCover(tr);got!="https://avatars.yandex.net/get-music-content/12/abc/400x400"{t.Fatal(got)};for _,u:=range []string{"https://evil.example/get-music/%%","http://avatars.yandex.net/get-music/%%","https://avatars.yandex.net.evil.example/get-music/%%","https://user@avatars.yandex.net/get-music/%%","https://avatars.yandex.net/get-music/%%?token=x"}{if coverURL(u)!=""{t.Fatal("unsafe",u)}};if e:=json.Unmarshal([]byte(`{"coverUri":"","albums":[{"coverUri":"avatars.mds.yandex.net/get-music-content/1/a/%%"}]}`),&tr);e!=nil||trackCover(tr)==""{t.Fatal("album fallback",e)}}
func TestPlayerLayout225(t *testing.T){for _,id:=range []string{"trackCover","coverFallback","seek","elapsed","totalTime","startPlayer","togglePlayer","nextPlayer","stopPlayer","volumePlayer","mutePlayer","soundTest","audio"}{if strings.Count(ui,"id=\\\""+id+"\\\"")!=1{t.Fatal(id)}};if !strings.Contains(ui,"renderArtwork(d.track)")||!strings.Contains(ui,"audio.addEventListener('volumechange'"){t.Fatal("missing updates or saved sound")}}
''',encoding='utf-8')
with (root/'README.md').open('a',encoding='utf-8') as f:f.write('\n## 2.2.5\n- Redesigned player with actual track/album artwork, fallback, requester, seek, elapsed/total time, play/pause, skip, stop, volume and mute.\n- Artwork is loaded without account credentials from the Yandex image CDN. No OBS layout changes. Playback remains manual on launch.\n')
