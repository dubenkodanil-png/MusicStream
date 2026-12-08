//go:build windows

package main

import (
 "fmt"
 "sync"
 "unsafe"
)

type miniRect struct { Left,Top,Right,Bottom int32 }
type miniMonitor struct { Size uint32; Monitor,Work miniRect; Flags uint32 }
var miniMu sync.Mutex
var miniHandle uintptr
var miniOriginal miniRect
var miniMaximized bool

func miniWindowActive() bool { miniMu.Lock();defer miniMu.Unlock();return miniHandle!=0 }

func setMiniWindow(on bool) error {
 miniMu.Lock();defer miniMu.Unlock()
 pos:=u32.NewProc("SetWindowPos")
 if !on {
  if miniHandle==0{return nil}
  h:=miniHandle
  r,_,_:=pos.Call(h,^uintptr(1),uintptr(miniOriginal.Left),uintptr(miniOriginal.Top),uintptr(miniOriginal.Right-miniOriginal.Left),uintptr(miniOriginal.Bottom-miniOriginal.Top),0x0040|0x0010)
  if r==0 {return fmt.Errorf("Не удалось восстановить окно")}
  if miniMaximized {showWindowAsync.Call(h,3)}
  miniHandle=0;return nil
 }
 if miniHandle!=0{return nil}
 h:=panelWindow();if h==0{return fmt.Errorf("Не найдено окно приложения")}
 var orig miniRect
 r,_,_:=u32.NewProc("GetWindowRect").Call(h,uintptr(unsafe.Pointer(&orig)));if r==0{return fmt.Errorf("Не удалось прочитать размеры окна")}
 maximized,_,_:=u32.NewProc("IsZoomed").Call(h)
 mon,_,_:=u32.NewProc("MonitorFromWindow").Call(h,2)
 info:=miniMonitor{Size:uint32(unsafe.Sizeof(miniMonitor{}))}
 r,_,_=u32.NewProc("GetMonitorInfoW").Call(mon,uintptr(unsafe.Pointer(&info)));if r==0{return fmt.Errorf("Не удалось определить рабочую область")}
 dpi:=uintptr(96);dpiProc:=u32.NewProc("GetDpiForWindow");if dpiProc.Find()==nil{if d,_,_:=dpiProc.Call(h);d>0{dpi=d}}
 width,height:=int32(520*dpi/96),int32(420*dpi/96)
 if info.Work.Right-info.Work.Left<width||info.Work.Bottom-info.Work.Top<height{return fmt.Errorf("Недостаточно места для видимого видеоплеера")}
 if maximized!=0 {showWindowAsync.Call(h,9)}
 r,_,_=pos.Call(h,^uintptr(0),uintptr(info.Work.Right-width-8),uintptr(info.Work.Bottom-height-8),uintptr(width),uintptr(height),0x0040|0x0010)
 if r==0{if maximized!=0{showWindowAsync.Call(h,3)};return fmt.Errorf("Не удалось открыть мини-плеер")}
 miniHandle=h;miniOriginal=orig;miniMaximized=maximized!=0;return nil
}
