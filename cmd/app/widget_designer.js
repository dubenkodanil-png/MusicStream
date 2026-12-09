/* MusicStream declarative OBS layout editor and renderer. */
(()=>{'use strict';
const kinds={title:'Название трека',artist:'Исполнитель / канал',requester:'Заказчик',source:'Название сервиса',cover:'Обложка',logo:'Логотип MusicStream',progress:'Полоса прогресса',time:'Прошло / всего',elapsed:'Прошедшее время',duration:'Длительность',remaining:'Оставшееся время',percent:'Проценты',text:'Свой текст',shape:'Фигура / фон'};
const fonts=['Arial','Segoe UI','Verdana','Tahoma','Georgia','Consolas','Impact','Trebuchet MS'];
const clone=x=>JSON.parse(JSON.stringify(x));
const clamp=(v,min,max)=>Math.max(min,Math.min(max,Math.round(Number(v)||0)));
const hex=x=>typeof x==='string'&&/^#[a-fA-F0-9]{6}$/.test(x);
function layer(kind,x,y,w,h,extra={}){return {Kind:kind,Text:kind==='requester'?'Заказал: ':kind==='text'?'Ваш текст':'',Color:'#ffffff',Background:'#141520',BorderColor:'#ffffff',Font:'Arial',Align:'left',Fit:'cover',X:x,Y:y,W:w,H:h,FontSize:22,Opacity:100,BackgroundOpacity:0,Radius:0,BorderWidth:0,Bold:false,Italic:false,Wrap:false,Hidden:false,...extra}}
function preset(service,which='classic'){
 const yt=service==='youtube',accent=yt?'#ff3030':'#facc15';
 if(which==='minimal')return {Enabled:false,Width:640,Height:90,Layers:[layer('shape',0,0,640,90,{BackgroundOpacity:88,Radius:14}),layer('title',14,8,612,33,{Bold:true,FontSize:24}),layer('progress',14,54,500,8,{Color:accent,Background:'#454653',BackgroundOpacity:100,Radius:4}),layer('percent',526,44,100,30,{Align:'right',FontSize:16})]};
 if(which==='poster'&&!yt)return {Enabled:false,Width:360,Height:400,Layers:[layer('shape',0,0,360,400,{BackgroundOpacity:94,Radius:24}),layer('cover',76,12,208,208,{Radius:20}),layer('title',12,230,336,54,{FontSize:24,Bold:true,Align:'center',Wrap:true}),layer('artist',12,284,336,30,{Align:'center',FontSize:19,Color:'#d4d4d8'}),layer('requester',12,314,336,26,{FontSize:16,Align:'center'}),layer('progress',20,354,320,8,{Color:accent,Background:'#454653',BackgroundOpacity:100,Radius:4}),layer('time',20,366,320,24,{FontSize:16,Align:'center'})]};
 const width=yt?640:760,height=yt?112:168,offset=yt?16:140;
 const l=[layer('shape',0,0,width,height,{BackgroundOpacity:94,Radius:yt?8:22}),layer('shape',0,0,12,height,{Background:accent,BackgroundOpacity:100,Radius:2})];
 if(!yt)l.push(layer('cover',18,24,106,106,{Radius:14}));
 l.push(layer('source',offset,8,width-offset-12,20,{FontSize:13,Color:accent,Bold:true}),layer('title',offset,28,width-offset-12,yt?30:37,{FontSize:yt?22:27,Bold:true}),layer('artist',offset,yt?58:65,width-offset-12,22,{FontSize:17,Color:'#d4d4d8',Hidden:yt}),layer('requester',offset,yt?58:90,width-offset-12,22,{FontSize:16,Color:'#d4d4d8'}),layer('progress',offset,yt?86:122,width-offset-12,8,{Color:accent,Background:'#454653',BackgroundOpacity:100,Radius:4}),layer('time',offset,yt?94:132,width-offset-12,yt?18:24,{FontSize:14,Color:'#d4d4d8',Align:'right'}));
 return {Enabled:false,Width:width,Height:height,Layers:l}
}
function valid(l,service){
 if(!l||typeof l.Enabled!=='boolean'||!Number.isInteger(l.Width)||!Number.isInteger(l.Height)||l.Width<200||l.Width>1920||l.Height<60||l.Height>1080||!Array.isArray(l.Layers)||l.Layers.length>12)return false;
 return l.Layers.every(a=>{
  if(!a||!Object.prototype.hasOwnProperty.call(kinds,a.Kind)||(service==='youtube'&&a.Kind==='cover')||typeof a.Text!=='string'||Array.from(a.Text).length>200)return false;
  const ranges={X:[0,l.Width],Y:[0,l.Height],W:[12,l.Width],H:[8,l.Height],FontSize:[8,160],Opacity:[0,100],BackgroundOpacity:[0,100],Radius:[0,200],BorderWidth:[0,20]};
  return Object.entries(ranges).every(([k,[lo,hi]])=>Number.isInteger(a[k])&&a[k]>=lo&&a[k]<=hi)&&a.X+a.W<=l.Width&&a.Y+a.H<=l.Height&&['Color','Background','BorderColor'].every(k=>hex(a[k]))&&fonts.includes(a.Font)&&['left','center','right'].includes(a.Align)&&['cover','contain'].includes(a.Fit)&&['Bold','Italic','Wrap','Hidden'].every(k=>typeof a[k]==='boolean')
 })
}
function sanitize(l,service){
 if(!l||typeof l!=='object')return null;
 const x={Enabled:l.Enabled,Width:l.Width,Height:l.Height,Layers:Array.isArray(l.Layers)?l.Layers.filter(a=>a&&a.Kind!=='').map(a=>Object.fromEntries(Object.keys(layer('text',0,0,12,8)).map(k=>[k,a[k]]))):null};
 return valid(x,service)?x:null
}
function fmt(n){n=Math.max(0,Math.floor(Number(n)||0));return Math.floor(n/60)+':'+String(n%60).padStart(2,'0')}
function safeCover(raw){
 if(raw==='/icon.png')return raw;
 try{const u=new URL(raw);if(u.protocol==='https:'&&['avatars.yandex.net','avatars.mds.yandex.net','avatars.mds.yandex.ru'].includes(u.hostname)&&!u.username&&!u.password&&!u.port&&u.pathname.startsWith('/get-'))return u.href}catch{}
 return ''
}
function alpha(c,a){return c+clamp(a*255/100,0,255).toString(16).padStart(2,'0')}
function render(host,l,data,options={}){
 const width=host.clientWidth||options.width||l.Width;
 const maxHeight=Math.max(0,options.maxHeight??l.Height);
 const scale=Math.min(1,width/l.Width,maxHeight/l.Height);
 host.style.position='relative';host.style.overflow='hidden';host.style.width='100%';host.style.flex='0 0 auto';host.style.height=Math.round(l.Height*scale)+'px';
 const sig=JSON.stringify(l);
 let canvas=host.firstElementChild;
 if(host.dataset.layoutSignature!==sig||!canvas){
  host.dataset.layoutSignature=sig;
  canvas=document.createElement('div');canvas.style.cssText='position:absolute;top:0;transform-origin:top left;overflow:hidden;isolation:isolate;';canvas.style.width=l.Width+'px';canvas.style.height=l.Height+'px';
  for(let i=0;i<l.Layers.length;i++){
   const a=l.Layers[i];if(!a.Kind)continue;
   const node=document.createElement('div');node.dataset.layer=String(i);
   Object.assign(node.style,{position:'absolute',boxSizing:'border-box',overflow:'hidden',left:a.X+'px',top:a.Y+'px',width:a.W+'px',height:a.H+'px',color:a.Color,backgroundColor:alpha(a.Background,a.BackgroundOpacity),border:a.BorderWidth+'px solid '+a.BorderColor,borderRadius:a.Radius+'px',opacity:String(a.Opacity/100),fontFamily:a.Font,fontSize:a.FontSize+'px',fontWeight:a.Bold?'bold':'normal',fontStyle:a.Italic?'italic':'normal',textAlign:a.Align,whiteSpace:a.Wrap?'normal':'nowrap',overflowWrap:a.Wrap?'anywhere':'normal',lineHeight:'1.15',display:a.Hidden?'none':'flex',alignItems:'center',justifyContent:a.Align==='center'?'center':a.Align==='right'?'flex-end':'flex-start',pointerEvents:options.edit?'auto':'none'});
   const child=document.createElement(a.Kind==='cover'||a.Kind==='logo'?'img':'div');
   child.style.cssText='max-width:100%;min-width:0;overflow:hidden;text-overflow:ellipsis;';
   if(a.Kind==='progress'){Object.assign(child.style,{height:'100%',background:a.Color,borderRadius:a.Radius+'px',width:'0%',flex:'none',transition:options.edit?'none':'width .25s linear'})}
   if(child.tagName==='IMG'){child.alt='';child.referrerPolicy='no-referrer';Object.assign(child.style,{width:'100%',height:'100%',objectFit:a.Fit});child.addEventListener('error',()=>{child.style.visibility='hidden'})}
   if(a.Kind==='shape')child.style.display='none';
   node.append(child);canvas.append(node)
  }
  host.replaceChildren(canvas)
 }
 canvas.style.left=Math.max(0,(width-l.Width*scale)/2)+'px';canvas.style.transform='scale('+scale+')';host.dataset.scale=String(scale);
 const duration=Math.max(0,Number(data.duration)||0),position=Math.max(0,Math.min(duration,Number(data.position)||0)),pct=duration?position/duration*100:0;
 const values={title:data.title||'',artist:data.artist||'',requester:data.requester||'',source:data.source||'',time:fmt(position)+' / '+fmt(duration),elapsed:fmt(position),duration:fmt(duration),remaining:'−'+fmt(duration-position),percent:Math.round(pct)+'%'};
 for(const node of canvas.children){
  const i=Number(node.dataset.layer),a=l.Layers[i],child=node.firstElementChild;
  const selected=options.edit&&i===options.selected;
  node.style.outline=selected?'2px dashed #4ce7ff':'none';node.style.outlineOffset='-2px';node.style.cursor=options.edit?'move':'default';
  node.style.display=a.Hidden&&!selected?'none':'flex';
  if(a.Kind==='progress')child.style.width=pct+'%';
  else if(a.Kind==='cover'||a.Kind==='logo'){const src=a.Kind==='logo'?'/icon.png':safeCover(data.cover);if(src&&child.getAttribute('src')!==src){child.style.visibility='visible';child.src=src}else if(!src){child.removeAttribute('src');child.style.visibility='hidden'}}
  else if(a.Kind!=='shape')child.textContent=a.Kind==='text'?a.Text:(values[a.Kind]?a.Text+values[a.Kind]:'');
  let handle=node.querySelector('[data-resize]');
  if(selected){if(!handle){handle=document.createElement('div');handle.dataset.resize='1';handle.style.cssText='position:absolute;right:0;bottom:0;width:16px;height:16px;background:#4ce7ff;cursor:nwse-resize;';node.append(handle)}}else if(handle)handle.remove()
 }
 return scale
}
function mount(root,service,onChange){
 let l=preset(service),selected=0,drag=null;
 // Only constant UI markup; imported labels always use textContent.
 root.innerHTML='<p class="muted">Свободный макет заменяет только визуальное оформление. Старые настройки остаются сохранёнными. YouTube: конструктор оформляет подпись вне видеоплеера. После редактирования нажмите кнопку сохранения виджета ниже.</p><label class="check"><input data-enable type="checkbox">Использовать свободный макет</label><div class="row"><label>Ширина<input data-width type="number" min="200" max="1920"></label><label>Высота<input data-height type="number" min="60" max="1080"></label></div><div class="row"><select data-preset><option value="classic">Классический</option><option value="minimal">Минималистичный</option><option value="poster">Вертикальный</option></select><button data-apply type="button">Загрузить шаблон</button></div><p class="muted">Перетащите элемент мышью; потяните за голубой угол для изменения размера. Точные значения — ниже.</p><div data-canvas style="background:repeating-conic-gradient(#292b36 0% 25%,#343744 0% 50%) 0 0/20px 20px;touch-action:none;user-select:none;border:1px solid #484b59"></div><div class="row"><select data-kind></select><button data-add type="button">Добавить элемент</button></div><label>Слои (сверху — передний план)<select data-layers size="5" style="width:100%"></select></label><div class="row"><button data-up type="button">Выше</button><button data-down type="button">Ниже</button><button data-delete type="button">Удалить</button></div><div data-properties class="overlay-grid"></div><details><summary>Импорт / экспорт макета (JSON)</summary><textarea data-json rows="5" style="width:100%" placeholder="Вставьте JSON макета"></textarea><div class="row"><button data-export type="button">Экспорт</button><button data-import type="button">Импорт</button><button data-copy type="button">Копировать JSON</button></div><p class="muted" data-message></p></details>';
 const q=s=>root.querySelector('[data-'+s+']'),host=q('canvas'),props=q('properties');
 if(service==='youtube')q('preset').querySelector('[value=poster]').remove();
 for(const [k,n] of Object.entries(kinds)){if(service==='youtube'&&k==='cover')continue;const op=document.createElement('option');op.value=k;op.textContent=n;q('kind').append(op)}
 const fields=[['X','X','number',0,1920],['Y','Y','number',0,1080],['W','Ширина','number',12,1920],['H','Высота','number',8,1080],['Text','Текст / префикс','text'],['Font','Шрифт','select',fonts],['FontSize','Размер текста','number',8,160],['Color','Цвет текста / прогресса','color'],['Background','Цвет фона','color'],['BackgroundOpacity','Непрозрачность фона %','number',0,100],['Opacity','Непрозрачность слоя %','number',0,100],['Radius','Скругление','number',0,200],['BorderWidth','Рамка (px)','number',0,20],['BorderColor','Цвет рамки','color'],['Align','Выравнивание','select',['left','center','right']],['Fit','Обложка','select',['cover','contain']],['Bold','Жирный','checkbox'],['Italic','Курсив','checkbox'],['Wrap','Перенос','checkbox'],['Hidden','Скрыть слой','checkbox']];
 const controls={};
 for(const [k,label,type,a,b] of fields){const lab=document.createElement('label');lab.textContent=label;let el=document.createElement(type==='select'?'select':'input');if(type==='select'){for(const value of a){let op=document.createElement('option');op.value=value;op.textContent=value;el.append(op)}}else{el.type=type;if(type==='number'){el.min=a;el.max=b;el.step=1}if(type==='text')el.maxLength=200}if(type==='checkbox')lab.className='check';lab.append(el);props.append(lab);controls[k]=el;el.addEventListener(type==='number'?'change':'input',()=>{const item=l.Layers[selected];if(!item)return;item[k]=type==='checkbox'?el.checked:type==='number'?clamp(el.value,a,b):el.value;bound(item);refresh(true)})}
 function bound(a){a.W=clamp(a.W,12,l.Width);a.H=clamp(a.H,8,l.Height);a.X=clamp(a.X,0,l.Width-a.W);a.Y=clamp(a.Y,0,l.Height-a.H)}
 const sample={title:'Linkin Park — Numb',artist:'Linkin Park',requester:'viewer_42',source:service==='youtube'?'YOUTUBE':'ЯНДЕКС МУЗЫКА',cover:'/icon.png',position:83,duration:214};
 function draw(){render(host,l,sample,{edit:true,selected,maxHeight:600})}
 function refresh(notify=false){
  q('enable').checked=l.Enabled;q('width').value=l.Width;q('height').value=l.Height;
  q('layers').replaceChildren();for(let i=l.Layers.length-1;i>=0;i--){let a=l.Layers[i],op=document.createElement('option');op.value=i;op.textContent=(a.Hidden?'[скрыт] ':'')+kinds[a.Kind]+(a.Kind==='text'?' · '+a.Text.slice(0,28):'');q('layers').append(op)}
  q('layers').value=String(selected);const item=l.Layers[selected];props.hidden=!item;
  for(const [k,el] of Object.entries(controls)){el.disabled=!item;if(item){if(el.type==='checkbox')el.checked=item[k];else el.value=item[k]}}
  q('add').disabled=l.Layers.length>=12;q('delete').disabled=!item;q('up').disabled=!item||selected>=l.Layers.length-1;q('down').disabled=!item||selected<=0;draw();if(notify)onChange()
 }
 q('enable').onchange=()=>{l.Enabled=q('enable').checked;refresh(true)};
 function size(){l.Width=clamp(q('width').value,200,1920);l.Height=clamp(q('height').value,60,1080);l.Layers.forEach(bound);refresh(true)}
 q('width').onchange=size;q('height').onchange=size;
 q('apply').onclick=()=>{if(!confirm('Заменить текущий свободный макет выбранным шаблоном?'))return;const enabled=l.Enabled;l=preset(service,q('preset').value);l.Enabled=enabled;selected=l.Layers.length-1;refresh(true)};
 q('layers').onchange=()=>{selected=Number(q('layers').value);refresh()};
 q('add').onclick=()=>{if(l.Layers.length>=12)return;const kind=q('kind').value,a=layer(kind,8,8,Math.min(220,l.Width-8),Math.min(48,l.Height-8),kind==='shape'?{BackgroundOpacity:90}:kind==='progress'?{Color:'#facc15',BackgroundOpacity:100,H:10}:{});bound(a);l.Layers.push(a);selected=l.Layers.length-1;refresh(true)};
 q('delete').onclick=()=>{if(!l.Layers[selected])return;l.Layers.splice(selected,1);selected=Math.min(selected,l.Layers.length-1);refresh(true)};
 function move(n){let j=selected+n;if(j<0||j>=l.Layers.length)return;[l.Layers[selected],l.Layers[j]]=[l.Layers[j],l.Layers[selected]];selected=j;refresh(true)}
 q('up').onclick=()=>move(1);q('down').onclick=()=>move(-1);
 host.addEventListener('pointerdown',e=>{const node=e.target.closest('[data-layer]');if(!node||e.button!==0)return;const i=Number(node.dataset.layer),a=l.Layers[i],scale=Number(host.dataset.scale)||1;selected=i;drag={id:e.pointerId,x:e.clientX,y:e.clientY,a:clone(a),resize:!!e.target.closest('[data-resize]'),scale};host.setPointerCapture(e.pointerId);e.preventDefault();refresh()});
 host.addEventListener('pointermove',e=>{if(!drag||drag.id!==e.pointerId)return;const a=l.Layers[selected],dx=Math.round((e.clientX-drag.x)/drag.scale),dy=Math.round((e.clientY-drag.y)/drag.scale);if(drag.resize){a.W=clamp(drag.a.W+dx,12,l.Width-a.X);a.H=clamp(drag.a.H+dy,8,l.Height-a.Y)}else{a.X=clamp(drag.a.X+dx,0,l.Width-a.W);a.Y=clamp(drag.a.Y+dy,0,l.Height-a.H)}refresh(true)});
 function end(e){if(drag&&drag.id===e.pointerId){drag=null;if(host.hasPointerCapture(e.pointerId))host.releasePointerCapture(e.pointerId)}}host.addEventListener('pointerup',end);host.addEventListener('pointercancel',end);host.addEventListener('lostpointercapture',()=>{drag=null});
 q('export').onclick=()=>{q('json').value=JSON.stringify(l,null,2);q('message').textContent='Макет готов к копированию.'};
 q('copy').onclick=async()=>{try{q('json').value=JSON.stringify(l,null,2);await navigator.clipboard.writeText(q('json').value);q('message').textContent='Скопировано.'}catch{q('message').textContent='Выделите JSON и скопируйте вручную.'}};
 q('import').onclick=()=>{try{if(q('json').value.length>60000)throw Error();const x=sanitize(JSON.parse(q('json').value),service);if(!x)throw Error();l=x;selected=l.Layers.length-1;refresh(true);q('message').textContent='Макет загружен. Сохраните настройки.'}catch{q('message').textContent='Недопустимый макет: проверьте JSON, типы слоёв и границы.'}};
 // Observe width changes only; height is computed by render().
 let lastWidth=-1;if(typeof ResizeObserver!=='undefined')new ResizeObserver(()=>{if(host.clientWidth!==lastWidth){lastWidth=host.clientWidth;draw()}}).observe(host);
 refresh();
 return {read:()=>clone(l),restore:x=>{l=sanitize(x,service)||preset(service);selected=l.Layers.length-1;refresh()}}
}
window.WidgetDesigner={render,mount,valid,preset,sanitize};
})();
