from pathlib import Path
import sys
root = Path(sys.argv[1]) if len(sys.argv)>1 else Path('.')
if (root/'VERSION').read_text().strip() != '2.2.3':
    raise SystemExit('Patch requires 2.2.3')
def once(s,old,new):
    if s.count(old)!=1: raise RuntimeError(f'anchor count {s.count(old)}: {old[:120]}')
    return s.replace(old,new,1)
def edit(path,old,new):
    p=root/path
    p.write_text(once(p.read_text(encoding='utf-8'),old,new),encoding='utf-8')
p=root/'cmd/app/ui.html'; s=p.read_text(encoding='utf-8')
start='<main><div class="auth-layout" aria-label="Авторизация сервисов">'
end='</div></div><div class="layout">'
a=s.index(start)+len(start); b=s.index(end,a)+len('</div>')
blocks=s[a:b]
marker='<div class="panel"><h2>Авторизация Яндекс Музыки</h2>'
tw,ya=blocks.split(marker,1); ya=marker+ya
assert tw.startswith('<div class="panel"><h2>Авторизация Twitch</h2>') and tw.endswith('</div>') and ya.endswith('</div>')
s=s[:a-len(start)]+'<main><div class="layout">'+s[b+len('</div><div class="layout">'):]
def menu(id,label,body):
    return '<details class="auth-menu" name="auth-menu" id="'+id+'"><summary><span class="auth-dot" aria-hidden="true"></span>'+label+'</summary>'+body+'</details>'
menus='<div class="auth-layout" aria-label="Авторизация сервисов">'+menu('twitchMenu','Twitch',tw)+menu('yandexMenu','Яндекс Музыка',ya)+'</div>'
s=once(s,'<div class="row"><span class="pill" id="version"></span>','<div class="row header-actions"><span class="pill" id="version"></span>'+menus)
s=once(s,'<details id="musicSetup">','<details id="musicSetup" open>')
s=once(s,"if(!authorized&&$('musicAuth').dataset.opened!=='yes'){$('musicSetup').open=true;$('musicAuth').dataset.opened='yes'}", "$('yandexMenu').dataset.connected=String(authorized);")
s=once(s,"if(!authorized){$('musicSetup').open=true;", "if(!authorized){$('yandexMenu').open=true;$('musicSetup').open=true;")
s=once(s,"$('twitch').textContent=d.twitchStatus;", "$('twitch').textContent=d.twitchStatus;$('twitchMenu').dataset.connected=String(!!d.connected);")
s=once(s,'<div class="panel"><h2>Награда за баллы</h2>','<details class="panel collapsible" id="rewardPanel"><summary>Награда за баллы</summary><div class="collapse-body">')
s=once(s,'</details></div><div class="panel"><h2>Настройки приложения</h2>','</details></div></details><details class="panel collapsible" id="settingsPanel"><summary>Настройки приложения</summary><div class="collapse-body">')
s=once(s,'Сохранить настройки</button></div><div class="panel"><h2>Обновления</h2>','Сохранить настройки</button></div></details><div class="panel"><h2>Обновления</h2>')
s=once(s,'.auth-layout{display:grid;grid-template-columns:1fr 1fr;gap:18px;align-items:start}', '''header{gap:12px;flex-wrap:wrap;padding:16px 3%}.header-actions{position:relative;justify-content:flex-end;margin-left:auto}.auth-layout{display:flex;gap:8px;align-items:center;flex-wrap:wrap}.auth-menu>summary{list-style:none;display:flex;align-items:center;gap:7px;cursor:pointer;background:#252836;border:1px solid #444858;border-radius:8px;padding:10px 12px;white-space:nowrap}.auth-menu>summary::-webkit-details-marker{display:none}.auth-menu>summary:hover,.auth-menu[open]>summary{border-color:var(--yellow)}.auth-dot{width:8px;height:8px;border-radius:50%;background:#9295a3;display:inline-block}.auth-menu[data-connected="true"] .auth-dot{background:#45c97a}.auth-menu>.panel{position:absolute;z-index:20;right:0;top:calc(100% + 8px);width:min(390px,calc(100vw - 28px));max-height:65vh;overflow:auto;box-shadow:0 12px 35px #0008;margin:0}.collapsible>summary{cursor:pointer;font-size:18px;font-weight:700}.collapsible[open]>.collapse-body{margin-top:16px}''')
s=once(s,'@media(max-width:850px){.layout,.auth-layout{grid-template-columns:1fr}}','@media(max-width:850px){.layout{grid-template-columns:1fr}}')
s=once(s,'controls();refresh();setInterval(refresh,1500);', '''document.addEventListener('pointerdown',e=>{if(!e.target.closest('.auth-menu'))for(const id of ['twitchMenu','yandexMenu'])$(id).open=false});
document.addEventListener('keydown',e=>{if(e.key==='Escape'){for(const id of ['twitchMenu','yandexMenu']){const menu=$(id);if(menu.open){menu.open=false;menu.querySelector('summary').focus()}}}});
controls();refresh();setInterval(refresh,1500);''')
p.write_text(s,encoding='utf-8')
edit('cmd/app/main.go','var version = "2.2.3"','var version = "2.2.4"')
edit('build.ps1',"'2.2.3'","'2.2.4'")
(root/'VERSION').write_text('2.2.4\n',encoding='utf-8')
(root/'cmd/app/v224_test.go').write_text('''package main
import("strings";"testing")
func TestCompactLayout224(t *testing.T){
 end:=strings.Index(ui,"</header>");if end<0{t.Fatal("header missing")}; h:=ui[:end]
 for _,id:=range []string{"version","twitchMenu","yandexMenu","connect","deviceMusic"}{if strings.Count(h,`id="`+id+`"`)!=1{t.Fatal("missing header control",id)}}
 for _,id:=range []string{"rewardPanel","settingsPanel"}{if !strings.Contains(ui,`<details class="panel collapsible" id="`+id+`"><summary>`){t.Fatal("section must start collapsed",id)}}
 if !strings.Contains(ui,"if(!authorized){$('yandexMenu').open=true;") {t.Fatal("manual playback must open sign-in when required")}
}
''',encoding='utf-8')
with (root/'README.md').open('a', encoding='utf-8') as f:
    f.write('\n## 2.2.4\n- Separate Twitch and Yandex Music menus next to the version in the header; account controls remain intact.\n- Channel point reward and application settings sections start collapsed and can be expanded independently.\n')
