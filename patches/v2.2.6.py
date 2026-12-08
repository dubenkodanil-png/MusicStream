from pathlib import Path
import sys
root=Path(sys.argv[1]) if len(sys.argv)>1 else Path('.')
if (root/'VERSION').read_text().strip()!='2.2.5': raise SystemExit('Requires 2.2.5')
def once(s,a,b):
    if s.count(a)!=1: raise RuntimeError(f'anchor {s.count(a)}: {a[:100]}')
    return s.replace(a,b,1)
def edit(path,a,b):
    p=root/path;p.write_text(once(p.read_text(encoding='utf-8'),a,b),encoding='utf-8')
edit('cmd/app/main.go','var version = "2.2.5"','var version = "2.2.6"')
edit('cmd/app/main.go','type Config struct {','type Config struct {\n Overlay *OverlaySettings `json:",omitempty"`')
edit('cmd/app/main.go','c := cfg\n\tc.Token = ""','c := cfg\n v := overlaySettingsLocked(); c.Overlay = &v\n\tc.Token = ""')
edit('cmd/app/main.go','Config            Config','Config            Config\n Overlay *OverlaySettings')
edit('cmd/app/main.go','c := a.Config\n','c := a.Config\n c.Overlay, c.Accent, c.HidePaused = cfg.Overlay, cfg.Accent, cfg.HidePaused\n')
edit('cmd/app/main.go','case "sound":','case "overlaySave":\n if a.Overlay==nil { e=fmt.Errorf("Нет настроек виджета") } else {e=saveOverlayLocked(*a.Overlay)}\n case "sound":')
edit('cmd/app/main.go','reply(w, map[string]any{"track": t, "accent": cfg.Accent})','reply(w, map[string]any{"track": t, "accent": cfg.Accent, "style":overlaySettingsLocked()})')
edit('cmd/app/main.go','mux.HandleFunc("/overlay", func(w http.ResponseWriter, r *http.Request) { html(w, overlay) })','mux.HandleFunc("/overlay", func(w http.ResponseWriter, r *http.Request) { if r.URL.Query().Get("preview")=="1" && r.URL.Query().Get("test")=="1" {w.Header().Set("X-Frame-Options","SAMEORIGIN")}; html(w, overlay) })')
edit('cmd/app/main.go','w.Header().Set("X-Frame-Options", "DENY")','if w.Header().Get("X-Frame-Options")=="" {w.Header().Set("X-Frame-Options", "DENY")}')
(root/'cmd/app/overlay_settings.go').write_text('''package main
import("fmt";"regexp")
type OverlaySettings struct {
 Accent, Background, TitleColor, SecondaryColor string
 Opacity, Radius, TitleSize, SecondarySize, CoverSize int
 ShowCover, ShowLabel, ShowArtist, ShowRequester, HidePaused bool
}
var overlayHex=regexp.MustCompile(`^#[0-9a-fA-F]{6}$`)
func defaultOverlay() OverlaySettings {return OverlaySettings{Accent:"#facc15",Background:"#111218",TitleColor:"#ffffff",SecondaryColor:"#c4c6cf",Opacity:94,Radius:22,TitleSize:27,SecondarySize:18,CoverSize:76,ShowCover:true,ShowLabel:true,ShowArtist:true,ShowRequester:true,HidePaused:true}}
func validOverlay(v OverlaySettings) bool {return overlayHex.MatchString(v.Accent)&&overlayHex.MatchString(v.Background)&&overlayHex.MatchString(v.TitleColor)&&overlayHex.MatchString(v.SecondaryColor)&&v.Opacity>=0&&v.Opacity<=100&&v.Radius>=0&&v.Radius<=40&&v.TitleSize>=12&&v.TitleSize<=44&&v.SecondarySize>=10&&v.SecondarySize<=28&&v.CoverSize>=32&&v.CoverSize<=110}
func overlaySettingsLocked() OverlaySettings {if cfg.Overlay!=nil&&validOverlay(*cfg.Overlay){return *cfg.Overlay};v:=defaultOverlay();if overlayHex.MatchString(cfg.Accent){v.Accent=cfg.Accent};v.HidePaused=cfg.HidePaused;return v}
func saveOverlayLocked(v OverlaySettings)error{if !validOverlay(v){return fmt.Errorf("Проверьте параметры виджета")};old,a,h:=cfg.Overlay,cfg.Accent,cfg.HidePaused;cfg.Overlay=&v;cfg.Accent=v.Accent;cfg.HidePaused=v.HidePaused;if err:=saveChecked();err!=nil{cfg.Overlay,cfg.Accent,cfg.HidePaused=old,a,h;return err};return nil}
''',encoding='utf-8')
(root/'cmd/app/overlay.html').write_text('''<!doctype html><html lang="ru"><meta charset="utf-8"><style>html,body{margin:0;background:transparent;overflow:hidden;font-family:Arial,sans-serif}#widget{margin:8px;display:none;align-items:center;gap:14px;padding:12px 18px;border-radius:22px;color:white;background:rgba(17,18,24,.94);border-left:7px solid #facc15;box-sizing:border-box;max-width:780px}#art{position:relative;display:grid;place-items:center;flex:none;width:76px;height:76px;border-radius:10px;overflow:hidden;background:#ffffff12}#icon{font-size:38px;color:#facc15}#cover{position:absolute;inset:0;width:100%;height:100%;object-fit:cover}#main{min-width:0;flex:1}#label{font-size:11px;letter-spacing:1.5px;margin-bottom:3px}#title{font-size:27px;font-weight:bold}#artist{font-size:18px}#requester{font-size:15px;margin-top:3px}#main div{white-space:nowrap;overflow:hidden;text-overflow:ellipsis}[hidden]{display:none!important}</style><div id="widget"><div id="art"><span id="icon">♫</span><img id="cover" alt="" referrerpolicy="no-referrer" hidden></div><div id="main"><div id="label">ЯНДЕКС МУЗЫКА</div><div id="title"></div><div id="artist"></div><div id="requester" hidden></div></div></div><script>
const $=i=>document.getElementById(i), params=new URLSearchParams(location.search),test=params.get('test')==='1',preview=test&&params.get('preview')==='1';let draft=null,last=null,lastCover='';
function rgba(h,a){return 'rgba('+[1,3,5].map(i=>parseInt(h.slice(i,i+2),16)).join(',')+','+a/100+')'}
function render(d){let t=d.track,c=draft||d.style;if(!c)return;let w=$('widget');w.style.display=t.Title?'flex':'none';w.style.borderColor=c.Accent;w.style.background=rgba(c.Background,c.Opacity);w.style.borderRadius=c.Radius+'px';$('icon').style.color=c.Accent;$('title').style.color=c.TitleColor;$('title').style.fontSize=c.TitleSize+'px';for(const id of ['label','artist','requester'])$(id).style.color=c.SecondaryColor;$('artist').style.fontSize=c.SecondarySize+'px';$('requester').style.fontSize=Math.max(10,c.SecondarySize-3)+'px';$('title').textContent=t.Title||'';$('artist').textContent=t.Artist||'';$('artist').hidden=!c.ShowArtist;const requester=$('requester');requester.hidden=!t.Requester||!c.ShowRequester;requester.textContent=t.Requester?'Заказал: '+t.Requester:'';$('label').hidden=!c.ShowLabel;$('label').textContent=t.Playing?'ЯНДЕКС МУЗЫКА · СЕЙЧАС ИГРАЕТ':'ЯНДЕКС МУЗЫКА · ПАУЗА';$('art').hidden=!c.ShowCover;$('art').style.width=$('art').style.height=c.CoverSize+'px';let src=c.ShowCover?(test?'/icon.png':(t.CoverURL||'')):'';if(src!==lastCover){lastCover=src;$('cover').hidden=true;$('icon').hidden=false;$('cover').removeAttribute('src');if(src){try{let u=new URL(src,location.origin);if((test&&u.origin===location.origin&&u.pathname==='/icon.png')||(u.protocol==='https:'&&['avatars.yandex.net','avatars.mds.yandex.net','avatars.mds.yandex.ru'].includes(u.hostname)&&!u.username&&!u.password&&!u.port))$('cover').src=u.href}catch(e){}}}}
$('cover').onload=()=>{if($('cover').getAttribute('src')){$('cover').hidden=false;$('icon').hidden=true}};$('cover').onerror=()=>{$('cover').hidden=true;$('icon').hidden=false};
if(preview)window.addEventListener('message',e=>{if(e.origin===location.origin&&e.source===parent&&e.data?.type==='overlayDraft'){draft=e.data.style;if(last)render(last)}});
async function tick(){try{let r=await fetch('/api/overlay'+(test?'?test=1':''),{cache:'no-store'});last=await r.json();render(last)}catch(e){$('widget').style.display='none'}}tick();setInterval(tick,1200)
</script></html>''',encoding='utf-8')
p=root/'cmd/app/ui.html';s=p.read_text(encoding='utf-8')
s=once(s,'<label>Цвет виджета</label><input id="Accent" type="color"><label class="check"><input type="checkbox" id="HidePaused">Скрывать виджет на паузе</label>','')
s=once(s,"'MaxQueue','Accent','HidePaused','AutoCheck'","'MaxQueue','AutoCheck'")
controls=[('Accent','Акцент','color'),('Background','Фон','color'),('TitleColor','Название','color'),('SecondaryColor','Доп. текст','color'),('Opacity','Непрозрачность фона (%)','number:0:100'),('Radius','Скругление (px)','number:0:40'),('TitleSize','Размер названия (px)','number:12:44'),('SecondarySize','Размер доп. текста (px)','number:10:28'),('CoverSize','Размер обложки (px)','number:32:110')]
checks=[('ShowCover','Обложка / нота'),('ShowLabel','Подпись Яндекс Музыки'),('ShowArtist','Исполнитель'),('ShowRequester','Ник заказчика'),('HidePaused','Скрывать на паузе')]
form='<details id="overlayPanel"><summary>Настроить виджет</summary><p class="muted">Предпросмотр демонстрационного трека. Изменения вступят в силу после сохранения.</p><iframe id="overlayPreview" title="Предпросмотр OBS" src="/overlay?test=1&amp;preview=1"></iframe><div class="overlay-grid">'
for id,label,typ in controls:
    parts=typ.split(':'); attrs=f' min="{parts[1]}" max="{parts[2]}" step="1"' if len(parts)>1 else ''
    form+=f'<label>{label}<input id="ov{id}" type="{parts[0]}"{attrs}></label>'
form+='</div>'
for id,label in checks: form+=f'<label class="check"><input id="ov{id}" type="checkbox">{label}</label>'
form+='<div class="row"><button id="saveOverlay" class="primary">Сохранить виджет</button><button id="resetOverlay">По умолчанию</button></div><p class="muted">URL не меняется. При крупных размерах текста увеличьте высоту источника OBS.</p></details>'
s=once(s,'</p></div><div class="panel"><h2>Очередь заказов','</p>'+form+'</div><div class="panel"><h2>Очередь заказов')
s=once(s,'</style>','.overlay-grid{display:grid;grid-template-columns:repeat(2,minmax(0,1fr));gap:0 12px}#overlayPanel{margin-top:12px}#overlayPanel summary{cursor:pointer;font-weight:600}#overlayPreview{display:block;width:100%;height:180px;border:1px solid #444858;border-radius:10px;background:repeating-conic-gradient(#242631 0% 25%,#303341 0% 50%) 0 0/20px 20px}</style>')
s=once(s,'if(!loaded){restoreAudio(d.config);','if(!loaded){restoreOverlay(d.config.Overlay);restoreAudio(d.config);')
s=once(s,'const audio=$(\'audio\');','''const overlayDefaults={Accent:'#facc15',Background:'#111218',TitleColor:'#ffffff',SecondaryColor:'#c4c6cf',Opacity:94,Radius:22,TitleSize:27,SecondarySize:18,CoverSize:76,ShowCover:true,ShowLabel:true,ShowArtist:true,ShowRequester:true,HidePaused:true};
const overlayKeys=Object.keys(overlayDefaults);
function restoreOverlay(c){c=c||overlayDefaults;for(const id of overlayKeys){const el=$('ov'+id);if(el.type==='checkbox')el.checked=!!c[id];else el.value=c[id]??overlayDefaults[id]}previewOverlay()}
function readOverlay(){let c={};for(const id of overlayKeys){const el=$('ov'+id);c[id]=el.type==='checkbox'?el.checked:el.type==='number'?Math.max(Number(el.min),Math.min(Number(el.max),Math.round(Number(el.value)||0))):el.value}return c}
function previewOverlay(){const frame=$('overlayPreview');frame.contentWindow?.postMessage({type:'overlayDraft',style:readOverlay()},location.origin)}
for(const id of overlayKeys)$('ov'+id).addEventListener('input',previewOverlay);$('overlayPreview').addEventListener('load',previewOverlay);$('resetOverlay').onclick=()=>restoreOverlay(overlayDefaults);$('saveOverlay').onclick=async()=>{const c=readOverlay();if(await act('overlaySave',{Overlay:c})){restoreOverlay(c);toast('Настройки виджета сохранены')}};
const audio=$('audio');''')
p.write_text(s,encoding='utf-8')
edit('build.ps1',"'2.2.5'","'2.2.6'")
(root/'VERSION').write_text('2.2.6\n',encoding='utf-8')
(root/'cmd/app/v226_test.go').write_text('''package main
import("testing";"strings";"net/http/httptest")
func TestOverlaySettings226(t *testing.T){oc,od,oq,os:=cfg,dir,queue,seen;defer func(){cfg,dir,queue,seen=oc,od,oq,os}();dir=t.TempDir();cfg=Config{Accent:"#123456",HidePaused:false};queue=nil;seen=map[string]bool{};v:=overlaySettingsLocked();if v.Accent!="#123456"||v.HidePaused||!v.ShowCover{t.Fatal(v)};v.Opacity=0;v.ShowRequester=false;v.TitleSize=32;if e:=saveOverlayLocked(v);e!=nil{t.Fatal(e)};cfg=Config{};load();if overlaySettingsLocked()!=v{t.Fatal("not saved")};bad:=v;bad.Opacity=101;if saveOverlayLocked(bad)==nil||overlaySettingsLocked()!=v{t.Fatal("invalid setting accepted")};w:=httptest.NewRecorder();overlayData(w,httptest.NewRequest("GET","/api/overlay?test=1",nil));if !strings.Contains(w.Body.String(),`"Opacity":0`)||!strings.Contains(w.Body.String(),`"ShowRequester":false`){t.Fatal(w.Body.String())};if !strings.Contains(ui,"overlayPreview")||!strings.Contains(overlay,"draft||d.style"){t.Fatal("preview missing")}}
''',encoding='utf-8')
with (root/'README.md').open('a',encoding='utf-8') as f:f.write('\n## 2.2.6\n- Independent OBS widget settings with live draft preview, color, background opacity, text and cover sizing, rounded corners and visibility toggles. Existing URL is unchanged.\n')
