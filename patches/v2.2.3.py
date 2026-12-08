from pathlib import Path
import sys
root = Path(sys.argv[1]) if len(sys.argv)>1 else Path('.')
if (root/'VERSION').read_text().strip() != '2.2.2':
    raise SystemExit('Patch requires 2.2.2')
def replace_once(s, old, new):
    if s.count(old)!=1: raise RuntimeError(f'anchor count {s.count(old)}: {old[:120]}')
    return s.replace(old,new,1)
def edit(path, old, new):
    p=root/path
    p.write_text(replace_once(p.read_text(encoding='utf-8'),old,new),encoding='utf-8')
p=root/'cmd/app/ui.html'; s=p.read_text(encoding='utf-8')
# Playback remains opt-in for each panel launch, regardless of account or wave state.
s=replace_once(s,'waveEnabled=false,autoStarted=false,activeWave=false','waveEnabled=false,activeWave=false')
s=replace_once(s,'if(authorized&&waveEnabled&&!autoStarted){autoStarted=true;running=true}','')
s=replace_once(s,"$('startPlayer').onclick=()=>{autoStarted=true;waveRetryAt=0;","$('startPlayer').onclick=()=>{waveRetryAt=0;")
s=replace_once(s,"$('stopPlayer').onclick=()=>{autoStarted=true;running=false;","$('stopPlayer').onclick=()=>{running=false;")
s=replace_once(s,"$('clearMusic').onclick=async()=>{autoStarted=false;running=false;","$('clearMusic').onclick=async()=>{running=false;")
s=replace_once(s,'Добавьте заказ и нажмите «Старт очереди». Плеер автоматически переключает треки после окончания.','Нажмите «Старт очереди», чтобы начать воспроизведение. При отсутствии заказов включится Моя волна, если она разрешена в настройках.')
# Move whole authentication blocks, preserving every existing element ID and handler.
y0=s.index('<details id="musicSetup">'); y1=s.index('</details></div><div class="panel"><h2>Виджет OBS',y0)+len('</details>')
y=s[y0:y1]; s=s[:y0]+s[y1:]
y=replace_once(y,'<details id="musicSetup"><summary>Авторизация Яндекс Музыки</summary><p class="notice" id="musicAuth">Не подключена</p><p id="musicLogin" class="pill"></p>','<h2>Авторизация Яндекс Музыки</h2><p class="notice" id="musicAuth">Не подключена</p><p id="musicLogin" class="pill"></p><details id="musicSetup"><summary>Вход и управление аккаунтом</summary>')
t0=s.index('<aside><div class="panel"><h2>Авторизация Twitch')+len('<aside>'); t1=s.index('<div class="panel"><h2>Награда за баллы',t0)
t=s[t0:t1]; s=s[:t0]+s[t1:]
s=replace_once(s,'<main><div class="layout">','<main><div class="auth-layout" aria-label="Авторизация сервисов">'+t+'<div class="panel">'+y+'</div></div><div class="layout">')
s=replace_once(s,'.layout{display:grid;grid-template-columns:1.45fr 1fr;gap:18px}', '.auth-layout{display:grid;grid-template-columns:1fr 1fr;gap:18px;align-items:start}.layout{display:grid;grid-template-columns:1.45fr 1fr;gap:18px}')
s=replace_once(s,'@media(max-width:850px){.layout{grid-template-columns:1fr}}','@media(max-width:850px){.layout,.auth-layout{grid-template-columns:1fr}}')
assert 'autoStarted' not in s
p.write_text(s,encoding='utf-8')
edit('cmd/app/main.go','var version = "2.2.2"','var version = "2.2.3"')
edit('build.ps1',"'2.2.2'","'2.2.3'")
(root/'VERSION').write_text('2.2.3\n',encoding='utf-8')
(root/'cmd/app/v223_test.go').write_text('''package main
import("strings";"testing")
func TestManualPlayback223(t *testing.T){
 if strings.Contains(ui,"autoStarted")||!strings.Contains(ui,"running=false,claiming=false") {t.Fatal("playback must start stopped")}
 a:=strings.Index(ui,"function playerState(d)");b:=strings.Index(ui,"function sendEvent(");if a<0||b<=a{t.Fatal("missing player state")};state:=ui[a:b]
 if strings.Contains(state,"running=true")||!strings.Contains(state,"if(running&&") {t.Fatal("state refresh may start playback")}
 if !strings.Contains(ui,"running=true;controls();claim()") {t.Fatal("manual start missing")}
}
func TestAuthLayout223(t *testing.T){
 top:=strings.Index(ui,`<div class="auth-layout"`);player:=strings.Index(ui,"<h2>Встроенный плеер</h2>");tw:=strings.Index(ui,"<h2>Авторизация Twitch</h2>");ya:=strings.Index(ui,"<h2>Авторизация Яндекс Музыки</h2>")
 if top<0||tw<=top||ya<=tw||player<=ya{t.Fatal("authentication blocks must precede player")}
 for _,id:=range []string{"musicSetup","musicAuth","musicLogin","connect","disconnect","deviceMusic","browserMusic","checkMusic","clearMusic"}{if strings.Count(ui,`id="`+id+`"`)!=1{t.Fatalf("auth control %s missing or duplicated",id)}}
}
''',encoding='utf-8')
with (root/'README.md').open('a', encoding='utf-8') as f:
    f.write('\n## 2.2.3\n- Playback starts stopped on every new panel launch. Authorization and My Wave settings do not automatically start audio. Press Start queue to begin; queued requests retain priority over My Wave.\n- Twitch and Yandex Music authentication are displayed above the player, with account status always visible.\n')
