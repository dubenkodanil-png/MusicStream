//go:build windows

package main

import (
	_ "embed"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
	"time"
	"unsafe"
)

//go:embed payload.exe
var payload []byte

//go:embed app.ico
var icon []byte
var version = "3.0.0"
var user32 = syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW")

func msg(text string, flags uintptr) uintptr {
	a, _ := syscall.UTF16PtrFromString(text)
	b, _ := syscall.UTF16PtrFromString("MusicStream Setup")
	r, _, _ := user32.Call(0, uintptr(unsafe.Pointer(a)), uintptr(unsafe.Pointer(b)), flags)
	return r
}
func run(name string, args ...string) error {
	c := exec.Command(name, args...)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	b, e := c.CombinedOutput()
	if e != nil {
		return fmt.Errorf("%s: %v %s", name, e, string(b))
	}
	return nil
}
func launch(p string) error {
	c := exec.Command(p)
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	return c.Start()
}
func main() {
	if e := install(); e != nil {
		msg("Ошибка: "+e.Error(), 0x10)
	}
}
func install() error {
	base := os.Getenv("LOCALAPPDATA")
	if base == "" {
		return fmt.Errorf("LOCALAPPDATA не найден")
	}
	dir := filepath.Join(base, "Programs", "MusicStream")
	legacyDir := filepath.Join(base,"Programs","YandexMusicStream")
	app := filepath.Join(dir, "MusicStream.exe")
	setup := filepath.Join(dir, "Uninstall.exe")
	self, e := os.Executable()
	if e != nil {
		return e
	}
	uninstall := strings.EqualFold(filepath.Base(self), "Uninstall.exe") || len(os.Args) > 1 && os.Args[1] == "--uninstall"
	update := len(os.Args) > 2 && os.Args[1] == "--update"
	if uninstall {
		if msg("Удалить MusicStream? Настройки и очередь сохранятся.", 0x24) != 6 {
			return nil
		}
		_ = run("taskkill.exe", "/IM", "MusicStream.exe", "/F")
		_ = run("reg.exe", "delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\MusicStream`, "/f")
		_ = shortcuts(dir, true)
		_ = os.Remove(app)
		cmd := exec.Command("cmd.exe", "/C", `ping 127.0.0.1 -n 3 > nul & rmdir /s /q "`+dir+`"`)
		cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
		_ = cmd.Start()
		return nil
	}
	if !update && msg("Установить MusicStream "+version+" для текущего пользователя?\n\nПапка: "+dir, 0x24) != 6 {
		return nil
	}
	if update {
		if pid, e := strconv.Atoi(os.Args[2]); e == nil && pid > 0 {
			h, e := syscall.OpenProcess(0x00100000, false, uint32(pid))
			if e == nil {
				syscall.WaitForSingleObject(h, 20000)
				syscall.CloseHandle(h)
			}
		}
	} else {
		_ = run("taskkill.exe", "/IM", "MusicStream.exe", "/F")
		_ = run("taskkill.exe", "/IM", "YandexMusicStream.exe", "/F")
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		return e
	}
	tmp := app + ".new"
	if e = os.WriteFile(tmp, payload, 0700); e != nil {
		return e
	}
	for i := 0; i < 20; i++ {
		e = os.Rename(tmp, app)
		if e == nil {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	if e != nil {
		return e
	}
	b, e := os.ReadFile(self)
	if e != nil {
		return e
	}
	if e = os.WriteFile(setup, b, 0700); e != nil {
		return e
	}
	if e = os.WriteFile(filepath.Join(dir, "MusicStream.ico"), icon, 0600); e != nil {
		return e
	}
	if e = shortcuts(dir, false); e != nil {
		return e
	}
	key := `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\MusicStream`
	for k, v := range map[string]string{"DisplayName": "MusicStream", "DisplayVersion": version, "Publisher": "MusicStream", "InstallLocation": dir, "DisplayIcon": filepath.Join(dir, "MusicStream.ico"), "UninstallString": `"` + setup + `" --uninstall`} {
		if e = run("reg.exe", "add", key, "/v", k, "/t", "REG_SZ", "/d", v, "/f"); e != nil {
			return e
		}
	}
	// Only retire known legacy installation files after the new executable, shortcuts and registry are ready.
	_ = run("reg.exe","delete",`HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\YandexMusicStream`,"/f")
	for _,name:=range []string{"YandexMusicStream.exe","YandexMusicStream.ico","Uninstall.exe"}{_ = os.Remove(filepath.Join(legacyDir,name))}
	_ = os.Remove(legacyDir)
	if !update {
		msg("Установка завершена. Приложение будет запущено.", 0x40)
	}
	return launch(app)
}
func shortcuts(dir string, remove bool) error {
	script := `$ErrorActionPreference='Stop'; $w=New-Object -ComObject WScript.Shell; $desktop=[Environment]::GetFolderPath('Desktop'); $programs=[Environment]::GetFolderPath('Programs'); $d=$env:YMS_INSTALL; foreach($p in @($desktop,$programs)){ $link=Join-Path $p 'MusicStream.lnk'; if($env:YMS_REMOVE -eq '1'){Remove-Item -LiteralPath $link -ErrorAction SilentlyContinue}else{$s=$w.CreateShortcut($link);$s.TargetPath=Join-Path $d 'MusicStream.exe';$s.WorkingDirectory=$d;$s.IconLocation=(Join-Path $d 'MusicStream.ico') + ",0";$s.Description='MusicStream - Twitch, Yandex Music and YouTube';$s.Save();Remove-Item -LiteralPath (Join-Path $p 'YandexMusicStream.lnk') -ErrorAction SilentlyContinue}}`
	c := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", script)
	c.Env = append(os.Environ(), "YMS_INSTALL="+dir, "YMS_REMOVE="+map[bool]string{true: "1", false: "0"}[remove])
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
	return c.Run()
}
