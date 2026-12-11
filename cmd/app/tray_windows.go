//go:build windows

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"syscall"
	"unsafe"
)

const trayMessage = 0x8001
const trayShowMessage = 0x8002
const trayClass = "MusicStream.Tray.3"

var trayReady atomic.Bool
var u32 = syscall.NewLazyDLL("user32.dll")
var k32 = syscall.NewLazyDLL("kernel32.dll")
var shell32 = syscall.NewLazyDLL("shell32.dll")
var notifyIcon = shell32.NewProc("Shell_NotifyIconW")
var showWindowAsync = u32.NewProc("ShowWindowAsync")
var foregroundWindow = u32.NewProc("SetForegroundWindow")
var postMessage = u32.NewProc("PostMessageW")
var trayIcon trayNotifyData
var taskbarCreated uintptr
var brandedPanel uintptr

func wstr(s string) *uint16 { p, _ := syscall.UTF16PtrFromString(s); return p }

type trayPoint struct{ X, Y int32 }
type trayMsg struct {
	Hwnd           uintptr
	Message        uint32
	WParam, LParam uintptr
	Time           uint32
	Pt             trayPoint
	Private        uint32
}
type trayWndClass struct {
	Size, Style                        uint32
	Proc                               uintptr
	ClsExtra, WndExtra                 int32
	Instance, Icon, Cursor, Background uintptr
	MenuName, ClassName                *uint16
	IconSmall                          uintptr
}
type trayNotifyData struct {
	Size                uint32
	Hwnd                uintptr
	ID, Flags, Callback uint32
	Icon                uintptr
	Tip                 [128]uint16
	State, StateMask    uint32
	Info                [256]uint16
	Version             uint32
	InfoTitle           [64]uint16
	InfoFlags           uint32
	Guid                [16]byte
	BalloonIcon         uintptr
}

func trayAvailable() bool { return trayReady.Load() }
func showExistingTray() bool {
	h, _, _ := u32.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(wstr(trayClass))), 0)
	if h == 0 {h,_,_=u32.NewProc("FindWindowW").Call(uintptr(unsafe.Pointer(wstr("YandexMusicStream.Tray.2"))),0)}
	if h == 0 {
		return false
	}
	r, _, _ := postMessage.Call(h, trayShowMessage, 0, 0)
	return r != 0
}

var panelScanMu sync.Mutex
var foundPanel uintptr
var scanPanelCallback = syscall.NewCallback(func(h, l uintptr) uintptr {
	var title [256]uint16
	var cls [128]uint16
	u32.NewProc("GetWindowTextW").Call(h, uintptr(unsafe.Pointer(&title[0])), uintptr(len(title)))
	t := syscall.UTF16ToString(title[:])
	if t != "MusicStream" && t != "MusicStream - Microsoft Edge" && t != "MusicStream — Microsoft Edge" && t != "YandexMusicStream" && t != "YandexMusicStream - Microsoft Edge" && t != "YandexMusicStream — Microsoft Edge" {
		return 1
	}
	u32.NewProc("GetClassNameW").Call(h, uintptr(unsafe.Pointer(&cls[0])), uintptr(len(cls)))
	if syscall.UTF16ToString(cls[:]) != "Chrome_WidgetWin_1" {
		return 1
	}
	var pid uint32
	u32.NewProc("GetWindowThreadProcessId").Call(h, uintptr(unsafe.Pointer(&pid)))
	p, err := syscall.OpenProcess(0x1000, false, pid)
	if err != nil {
		return 1
	}
	defer syscall.CloseHandle(p)
	var image [1024]uint16
	n := uint32(len(image))
	r, _, _ := k32.NewProc("QueryFullProcessImageNameW").Call(uintptr(p), 0, uintptr(unsafe.Pointer(&image[0])), uintptr(unsafe.Pointer(&n)))
	if r == 0 || !strings.EqualFold(filepath.Base(syscall.UTF16ToString(image[:])), "msedge.exe") {
		return 1
	}
	foundPanel = h
	return 0
})

func panelWindow() uintptr {
	panelScanMu.Lock()
	defer panelScanMu.Unlock()
	foundPanel = 0
	u32.NewProc("EnumWindows").Call(scanPanelCallback, 0)
	return foundPanel
}
func hidePanelInTray() error {
	if !trayAvailable() {
		return fmt.Errorf("Значок трея ещё не готов")
	}
	h := panelWindow()
	if h == 0 {
		return fmt.Errorf("Не найдено окно приложения")
	}
	showWindowAsync.Call(h, 0)
	return nil
}
func closeTrayPanel() {
	if h := panelWindow(); h != 0 {
		postMessage.Call(h, 0x10, 0, 0)
	}
}
func showPanel() {
	if h := panelWindow(); h != 0 {
		r, _, _ := u32.NewProc("IsIconic").Call(h)
		if r != 0 {
			showWindowAsync.Call(h, 9)
		} else {
			showWindowAsync.Call(h, 5)
		}
		foregroundWindow.Call(h)
		return
	}
	go openBrowser("http://127.0.0.1:" + port + "/")
}
// Restore once after the new Edge window appears; subsequent manual
// minimization remains respected.
func restorePanelAfterUpdate(){
 for i:=0;i<60;i++{
  time.Sleep(200*time.Millisecond)
  if h:=panelWindow();h!=0{
   iconic,_,_:=u32.NewProc("IsIconic").Call(h)
   if iconic!=0{showWindowAsync.Call(h,9)}else{showWindowAsync.Call(h,5)}
   foregroundWindow.Call(h)
   return
  }
 }
}
func trayMenu(h uintptr) {
	m, _, _ := u32.NewProc("CreatePopupMenu").Call()
	if m == 0 {
		return
	}
	defer u32.NewProc("DestroyMenu").Call(m)
	appendMenu := u32.NewProc("AppendMenuW")
	appendMenu.Call(m, 0, 1, uintptr(unsafe.Pointer(wstr("Открыть MusicStream"))))
	appendMenu.Call(m, 0, 2, uintptr(unsafe.Pointer(wstr("Свернуть в трей"))))
	appendMenu.Call(m, 0x800, 0, 0)
	appendMenu.Call(m, 0, 3, uintptr(unsafe.Pointer(wstr("Выход"))))
	var p trayPoint
	u32.NewProc("GetCursorPos").Call(uintptr(unsafe.Pointer(&p)))
	foregroundWindow.Call(h)
	cmd, _, _ := u32.NewProc("TrackPopupMenu").Call(m, 0x102, uintptr(p.X), uintptr(p.Y), 0, h, 0)
	postMessage.Call(h, 0, 0, 0)
	switch cmd {
	case 1:
		showPanel()
	case 2:
		_ = hidePanelInTray()
	case 3:
		closeTrayPanel()
		notifyIcon.Call(2, uintptr(unsafe.Pointer(&trayIcon)))
		os.Exit(0)
	}
}
func trayProc(h, msg, w, l uintptr) uintptr {
	switch msg {
	case trayMessage:
		switch uint32(l) {
		case 0x202, 0x203:
			showPanel()
		case 0x205:
			trayMenu(h)
		}
		return 0
	case trayShowMessage:
		showPanel()
		return 0
	case 0x113: // Keep native minimize behavior; only apply the window icon.
		if trayAvailable() {
			if p := panelWindow(); p != 0 {
				if trayIcon.Icon!=0 && p!=brandedPanel { brandedPanel=p;postMessage.Call(p,0x80,0,trayIcon.Icon);postMessage.Call(p,0x80,1,trayIcon.Icon) }

			}
		}
		return 0
	case 2:
		notifyIcon.Call(2, uintptr(unsafe.Pointer(&trayIcon)))
		trayReady.Store(false)
		u32.NewProc("PostQuitMessage").Call(0)
		return 0
	}
	if taskbarCreated != 0 && msg == taskbarCreated {
		r, _, _ := notifyIcon.Call(0, uintptr(unsafe.Pointer(&trayIcon)))
		trayReady.Store(r != 0)
		return 0
	}
	r, _, _ := u32.NewProc("DefWindowProcW").Call(h, msg, w, l)
	return r
}
func startTray() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	instance, _, _ := k32.NewProc("GetModuleHandleW").Call(0)
	cls := trayWndClass{Size: uint32(unsafe.Sizeof(trayWndClass{})), Proc: syscall.NewCallback(trayProc), Instance: instance, ClassName: wstr(trayClass)}
	atom, _, _ := u32.NewProc("RegisterClassExW").Call(uintptr(unsafe.Pointer(&cls)))
	if atom == 0 {
		return
	}
	h, _, _ := u32.NewProc("CreateWindowExW").Call(0, uintptr(unsafe.Pointer(wstr(trayClass))), uintptr(unsafe.Pointer(wstr(trayClass))), 0, 0, 0, 0, 0, 0, 0, instance, 0)
	if h == 0 {
		return
	}
	taskbarCreated, _, _ = u32.NewProc("RegisterWindowMessageW").Call(uintptr(unsafe.Pointer(wstr("TaskbarCreated"))))
	exe, _ := os.Executable()
	icon, _, _ := u32.NewProc("LoadImageW").Call(0, uintptr(unsafe.Pointer(wstr(filepath.Join(filepath.Dir(exe), "MusicStream.ico")))), 1, 0, 0, 0x50)
	if icon == 0 {
		icon, _, _ = u32.NewProc("LoadIconW").Call(0, 32512)
	}
	trayIcon = trayNotifyData{Size: uint32(unsafe.Sizeof(trayNotifyData{})), Hwnd: h, ID: 1, Flags: 7, Callback: trayMessage, Icon: icon}
	tip, _ := syscall.UTF16FromString("MusicStream")
	copy(trayIcon.Tip[:], tip)
	r, _, _ := notifyIcon.Call(0, uintptr(unsafe.Pointer(&trayIcon)))
	trayReady.Store(r != 0)
	u32.NewProc("SetTimer").Call(h, 1, 700, 0)
	var m trayMsg
	for {
		r, _, _ := u32.NewProc("GetMessageW").Call(uintptr(unsafe.Pointer(&m)), 0, 0, 0)
		if int32(r) <= 0 {
			break
		}
		u32.NewProc("TranslateMessage").Call(uintptr(unsafe.Pointer(&m)))
		u32.NewProc("DispatchMessageW").Call(uintptr(unsafe.Pointer(&m)))
	}
}
