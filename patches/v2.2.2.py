from pathlib import Path
import sys
root = Path(sys.argv[1]) if len(sys.argv)>1 else Path('.')
base = (root/'VERSION').read_text().strip()
if base != '2.2.1':
    raise SystemExit('Patch requires 2.2.1')
def edit(path, pairs):
    p=root/path
    s=p.read_text(encoding='utf-8')
    for old,new in pairs:
        if s.count(old)!=1: raise RuntimeError(f'{path}: anchor count {s.count(old)}: {old[:100]}')
        s=s.replace(old,new,1)
    p.write_text(s,encoding='utf-8')
edit('cmd/app/main.go', [
 ('var version = "2.2.1"','var version = "2.2.2"'),
 ('var checking bool','var checking bool\nvar startupCheckPending bool'),
 ('MaxQueue: 50}', 'MaxQueue: 50, AudioVolume:1}'),
 ('type Config struct {','type Config struct {\n\tAudioVolume float64\n\tAudioMuted bool'),
 ('\tload()\n','\tload()\n\tstartupCheckPending = cfg.AutoCheck\n\tif startupCheckPending { updateStatus = "Проверка обновлений при запуске…" }\n'),
 ('\t\topenBrowser("http://127.0.0.1:" + port + "/")\n\t\treturn','\t\tif !showExistingTray() { openBrowser("http://127.0.0.1:" + port + "/") }\n\t\treturn'),
 ('\tgo func() { time.Sleep(350 * time.Millisecond); openBrowser','\tgo startTray()\n\tgo func() { time.Sleep(350 * time.Millisecond); openBrowser'),
 ('"updating": updating,','"updating": updating, "startupCheckPending":startupCheckPending, "trayAvailable":trayAvailable(),'),
 ('Config            Config','Config            Config\n\t\tVolume *float64\n\t\tMuted *bool'),
 ('\t\tc.YandexToken = cfg.YandexToken','\t\tc.AudioVolume, c.AudioMuted = cfg.AudioVolume, cfg.AudioMuted\n\t\tc.YandexToken = cfg.YandexToken'),
 ('\tcase "add":\n','\tcase "sound":\n\t\tif a.Volume == nil || a.Muted == nil { e = fmt.Errorf("Нет настроек звука") } else { e = saveAudioLocked(*a.Volume,*a.Muted) }\n\tcase "tray":\n\t\te = hidePanelInTray()\n\tcase "add":\n'),
 ('go func() { time.Sleep(300 * time.Millisecond); os.Exit(0) }()','go func() { time.Sleep(300 * time.Millisecond); closeTrayPanel(); os.Exit(0) }()'),
 ('\tchecking = true\n\tmu.Unlock()','\tchecking = true\n\tupdateStatus = "Проверка обновлений…"\n\tmu.Unlock()'),
 ('\tchecking = false\n\tlastCheck = time.Now()','\tchecking = false\n\tstartupCheckPending = false\n\tlastCheck = time.Now()'),
 ('\t\t// Keep the lock held until exit to prevent accepting unsaved requests.\n\t\tos.Exit(0)','\t\t// Keep the lock held until exit to prevent accepting unsaved requests.\n\t\tcloseTrayPanel()\n\t\tos.Exit(0)'),
])
(root/'cmd/app/sound.go').write_text('''package main
import "fmt"
// Caller holds mu. Roll back changes when disk persistence fails.
func saveAudioLocked(volume float64, muted bool) error {
 if !(volume >= 0 && volume <= 1) {return fmt.Errorf("Недопустимая громкость")}
 oldVolume,oldMuted:=cfg.AudioVolume,cfg.AudioMuted
 if oldVolume==volume && oldMuted==muted{return nil}
 cfg.AudioVolume,cfg.AudioMuted=volume,muted
 if err:=saveChecked();err!=nil{cfg.AudioVolume,cfg.AudioMuted=oldVolume,oldMuted;return err};return nil
}
''',encoding='utf-8')
edit('cmd/app/player.go', [
 ('\tcase "claim":\n','\tcase "claim":\n\t\tif startupCheckPending || updating { mu.Unlock(); ok(map[string]any{"empty":true}); return }\n'),
])
edit('cmd/app/ui.html', [
 ('<button id="exit">Выход</button>','<button id="toTray" hidden>Свернуть в трей</button><button id="exit">Выход</button>'),
 ('if(!loaded){for(let id of fields)', 'if(!loaded){restoreAudio(d.config);for(let id of fields)'),
 ("$('version').textContent='v'+d.version;", "$('version').textContent='v'+d.version;$('toTray').hidden=!d.trayAvailable;"),
 ("const audio=$('audio');",'''const audio=$('audio');let soundReady=false,soundTimer,soundLast='',soundWrites=Promise.resolve();
function restoreAudio(c){const v=Number(c.AudioVolume);audio.volume=Number.isFinite(v)&&v>=0&&v<=1?v:1;audio.muted=!!c.AudioMuted;soundLast=audio.volume+':'+audio.muted;soundReady=true}
function saveSound(keepalive=false){if(!soundReady)return;const Volume=audio.volume,Muted=audio.muted,s=Volume+':'+Muted;if(s===soundLast)return;soundLast=s;const write=async()=>{try{const r=await fetch('/api/action',{method:'POST',headers,keepalive,body:JSON.stringify({Action:'sound',Volume,Muted})});const d=await r.json();if(!d.ok)throw Error(d.error)}catch(e){if(soundLast===s)soundLast='';toast('Не удалось сохранить звук')}};if(keepalive){write()}else{soundWrites=soundWrites.catch(()=>{}).then(write)}}
audio.addEventListener('volumechange',()=>{clearTimeout(soundTimer);soundTimer=setTimeout(saveSound,120)});
window.addEventListener('pagehide',()=>{clearTimeout(soundTimer);saveSound(true)});
$('toTray').onclick=()=>act('tray');'''),
])
# Native tray; no packages or new dependencies. Only the exact Edge app panel is hidden.
(root/'cmd/app/tray_other.go').write_text('''//go:build !windows
package main
import "fmt"
func startTray(){}
func trayAvailable()bool{return false}
func showExistingTray()bool{return false}
func hidePanelInTray()error{return fmt.Errorf("Системный трей доступен только на Windows")}
func closeTrayPanel(){}
''',encoding='utf-8')
(root/'cmd/app/tray_windows.go').write_text('''//go:build windows
package main

import (
 "fmt"
 "os"
 "path/filepath"
 "runtime"
 "strings"
 "sync"
 "sync/atomic"
 "syscall"
 "unsafe"
)
const trayMessage=0x8001
const trayShowMessage=0x8002
const trayClass="YandexMusicStream.Tray.2"
var trayReady atomic.Bool
var u32=syscall.NewLazyDLL("user32.dll")
var k32=syscall.NewLazyDLL("kernel32.dll")
var shell32=syscall.NewLazyDLL("shell32.dll")
var notifyIcon=shell32.NewProc("Shell_NotifyIconW")
var showWindowAsync=u32.NewProc("ShowWindowAsync")
var foregroundWindow=u32.NewProc("SetForegroundWindow")
var postMessage=u32.NewProc("PostMessageW")
var trayIcon trayNotifyData
var taskbarCreated uintptr
func wstr(s string)*uint16{p,_:=syscall.UTF16PtrFromString(s);return p}
type trayPoint struct{X,Y int32}
type trayMsg struct{Hwnd uintptr; Message uint32; WParam,LParam uintptr; Time uint32; Pt trayPoint; Private uint32}
type trayWndClass struct{Size,Style uint32; Proc uintptr; ClsExtra,WndExtra int32; Instance,Icon,Cursor,Background uintptr; MenuName,ClassName *uint16; IconSmall uintptr}
type trayNotifyData struct{Size uint32; Hwnd uintptr; ID,Flags,Callback uint32; Icon uintptr; Tip [128]uint16; State,StateMask uint32; Info [256]uint16; Version uint32; InfoTitle [64]uint16; InfoFlags uint32; Guid [16]byte; BalloonIcon uintptr}
func trayAvailable()bool{return trayReady.Load()}
func showExistingTray()bool{h,_,_:=u32.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(wstr(trayClass))),0);if h==0{return false};r,_,_:=postMessage.Call(h,trayShowMessage,0,0);return r!=0}
var panelScanMu sync.Mutex
var foundPanel uintptr
var scanPanelCallback=syscall.NewCallback(func(h,l uintptr)uintptr{
  var title [256]uint16;var cls [128]uint16
  u32.NewProc("GetWindowTextW").Call(h,uintptr(unsafe.Pointer(&title[0])),uintptr(len(title)))
  t:=syscall.UTF16ToString(title[:]);if t!="YandexMusicStream"&&t!="YandexMusicStream - Microsoft Edge"&&t!="YandexMusicStream — Microsoft Edge"{return 1}
  u32.NewProc("GetClassNameW").Call(h,uintptr(unsafe.Pointer(&cls[0])),uintptr(len(cls)))
  if syscall.UTF16ToString(cls[:])!="Chrome_WidgetWin_1"{return 1}
  var pid uint32;u32.NewProc("GetWindowThreadProcessId").Call(h,uintptr(unsafe.Pointer(&pid)))
  p,err:=syscall.OpenProcess(0x1000,false,pid);if err!=nil{return 1}
  defer syscall.CloseHandle(p)
  var image [1024]uint16;n:=uint32(len(image));r,_,_:=k32.NewProc("QueryFullProcessImageNameW").Call(uintptr(p),0,uintptr(unsafe.Pointer(&image[0])),uintptr(unsafe.Pointer(&n)))
  if r==0||!strings.EqualFold(filepath.Base(syscall.UTF16ToString(image[:])),"msedge.exe"){return 1}
  foundPanel=h;return 0
 })
func panelWindow()uintptr{panelScanMu.Lock();defer panelScanMu.Unlock();foundPanel=0;u32.NewProc("EnumWindows").Call(scanPanelCallback,0);return foundPanel}
func hidePanelInTray()error{if !trayAvailable(){return fmt.Errorf("Значок трея ещё не готов")};h:=panelWindow();if h==0{return fmt.Errorf("Не найдено окно приложения")};showWindowAsync.Call(h,0);return nil}
func closeTrayPanel(){if h:=panelWindow();h!=0{postMessage.Call(h,0x10,0,0)}}
func showPanel(){if h:=panelWindow();h!=0{r,_,_:=u32.NewProc("IsIconic").Call(h);if r!=0{showWindowAsync.Call(h,9)}else{showWindowAsync.Call(h,5)};foregroundWindow.Call(h);return};go openBrowser("http://127.0.0.1:"+port+"/")}
func trayMenu(h uintptr){m,_,_:=u32.NewProc("CreatePopupMenu").Call();if m==0{return};defer u32.NewProc("DestroyMenu").Call(m)
 appendMenu:=u32.NewProc("AppendMenuW");appendMenu.Call(m,0,1,uintptr(unsafe.Pointer(wstr("Открыть YandexMusicStream"))));appendMenu.Call(m,0,2,uintptr(unsafe.Pointer(wstr("Свернуть в трей"))));appendMenu.Call(m,0x800,0,0);appendMenu.Call(m,0,3,uintptr(unsafe.Pointer(wstr("Выход"))))
 var p trayPoint;u32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&p)));foregroundWindow.Call(h)
 cmd,_,_:=u32.NewProc("TrackPopupMenu").Call(m,0x102,uintptr(p.X),uintptr(p.Y),0,h,0);postMessage.Call(h,0,0,0)
 switch cmd{case 1:showPanel();case 2:_=hidePanelInTray();case 3:closeTrayPanel();notifyIcon.Call(2,uintptr(unsafe.Pointer(&trayIcon)));os.Exit(0)}
}
func trayProc(h,msg,w,l uintptr)uintptr{
 switch msg{case trayMessage:switch uint32(l){case 0x202,0x203:showPanel();case 0x205:trayMenu(h)};return 0
 case trayShowMessage:showPanel();return 0
 case 0x113: // Native minimize: hide the panel, while keeping playback and the server alive.
  if trayAvailable(){if p:=panelWindow();p!=0{visible,_,_:=u32.NewProc("IsWindowVisible").Call(p);minimized,_,_:=u32.NewProc("IsIconic").Call(p);if visible!=0&&minimized!=0{showWindowAsync.Call(p,0)}}};return 0
 case 2:notifyIcon.Call(2,uintptr(unsafe.Pointer(&trayIcon)));trayReady.Store(false);u32.NewProc("PostQuitMessage").Call(0);return 0}
 if taskbarCreated!=0&&msg==taskbarCreated{r,_,_:=notifyIcon.Call(0,uintptr(unsafe.Pointer(&trayIcon)));trayReady.Store(r!=0);return 0}
 r,_,_:=u32.NewProc("DefWindowProcW").Call(h,msg,w,l);return r
}
func startTray(){runtime.LockOSThread();defer runtime.UnlockOSThread()
 instance,_,_:=k32.NewProc("GetModuleHandleW").Call(0)
 cls:=trayWndClass{Size:uint32(unsafe.Sizeof(trayWndClass{})),Proc:syscall.NewCallback(trayProc),Instance:instance,ClassName:wstr(trayClass)}
 atom,_,_:=u32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&cls)));if atom==0{return}
 h,_,_:=u32.NewProc("CreateWindowExW").Call(0,uintptr(unsafe.Pointer(wstr(trayClass))),uintptr(unsafe.Pointer(wstr(trayClass))),0,0,0,0,0,0,0,instance,0);if h==0{return}
 taskbarCreated,_,_=u32.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(wstr("TaskbarCreated"))))
 exe,_:=os.Executable();icon,_,_:=u32.NewProc("LoadImageW").Call(0,uintptr(unsafe.Pointer(wstr(filepath.Join(filepath.Dir(exe),"YandexMusicStream.ico")))),1,0,0,0x50)
 if icon==0{icon,_,_=u32.NewProc("LoadIconW").Call(0,32512)}
 trayIcon=trayNotifyData{Size:uint32(unsafe.Sizeof(trayNotifyData{})),Hwnd:h,ID:1,Flags:7,Callback:trayMessage,Icon:icon};tip,_:=syscall.UTF16FromString("YandexMusicStream");copy(trayIcon.Tip[:],tip)
 r,_,_:=notifyIcon.Call(0,uintptr(unsafe.Pointer(&trayIcon)));trayReady.Store(r!=0)
 u32.NewProc("SetTimer").Call(h,1,700,0)
 var m trayMsg;for{r,_,_:=u32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)),0,0,0);if int32(r)<=0{break};u32.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)));u32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))}
}
''',encoding='utf-8')
# Keep playback timers responsive when the Edge app is hidden. Existing dedicated profile is retained.
p=root/'cmd/app/main.go';s=p.read_text(encoding='utf-8');s=s.replace('"--autoplay-policy=no-user-gesture-required"','"--autoplay-policy=no-user-gesture-required", "--disable-background-timer-throttling", "--disable-renderer-backgrounding", "--disable-backgrounding-occluded-windows"');p.write_text(s,encoding='utf-8')
edit('build.ps1', [("'2.2.1'","'2.2.2'")])
(root/'VERSION').write_text('2.2.2\n',encoding='utf-8')
(root/'cmd/app/v222_test.go').write_text('''package main
import("encoding/json";"testing";"math";"strings")
func TestAudioSettings222(t *testing.T){oc,od,oq,os:=cfg,dir,queue,seen;defer func(){cfg,dir,queue,seen=oc,od,oq,os}();dir=t.TempDir();cfg=Config{AudioVolume:1};queue=nil;seen=map[string]bool{};if e:=saveAudioLocked(0.37,true);e!=nil{t.Fatal(e)};cfg=Config{AudioVolume:1};load();if cfg.AudioVolume!=0.37||!cfg.AudioMuted{t.Fatal("volume/mute not restored")};if saveAudioLocked(math.NaN(),false)==nil||saveAudioLocked(2,false)==nil{t.Fatal("invalid volume")};if cfg.AudioVolume!=0.37||!cfg.AudioMuted{t.Fatal("invalid setting changed sound")};legacy:=Config{AudioVolume:1};if e:=json.Unmarshal([]byte(`{"AutoCheck":true}`),&legacy);e!=nil||legacy.AudioVolume!=1{t.Fatal("legacy volume")};if !strings.Contains(ui,"restoreAudio(d.config)"){t.Fatal("UI restore missing")}}
func TestStartupCheckGate222(t *testing.T){old:=startupCheckPending;defer func(){startupCheckPending=old}();startupCheckPending=true;d:=playerReq(t,map[string]any{"Action":"claim","Owner":"test-owner-1234567890"});if d["empty"]!=true{t.Fatal(d)}}
''',encoding='utf-8')
with (root/'README.md').open('a', encoding='utf-8') as f:
    f.write('\n## 2.2.2\n- Volume and mute state persist between launches and updates.\n- Startup update check runs before playback when automatic checking is enabled.\n- Windows notification area icon with open, hide and exit actions. Minimizing the window or using the in-app tray button keeps the embedded player running; the window close button is not a tray action. Windows controls whether the icon appears in the overflow area.\n- Native tray is cross-compiled; Windows interaction requires manual validation.\n')
