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
var version = "3.2.3"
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
func launch(p string,args ...string) error {
    return exec.Command(p,args...).Start()
}
func main() {
	logf, logPath, closeLog := setupLogger(os.Getenv("LOCALAPPDATA"))
	defer closeLog()
	logf("Начало установки версии %s",version)
	if e := install(logf); e != nil {
		logf("Ошибка: %v",e)
		msg("Ошибка: "+e.Error()+"\n\nЖурнал: "+logPath, 0x10)
		return
	}
	logf("Завершено")
}
func install(logf func(string,...any)) error {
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
				result, waitErr := syscall.WaitForSingleObject(h, 30000)
				syscall.CloseHandle(h)
				if result != 0 {return fmt.Errorf("Предыдущая версия не завершилась (код %d, %v). Закройте её и повторите обновление",result,waitErr)}
			}
		}
	} else {
		_ = run("taskkill.exe", "/IM", "MusicStream.exe", "/F")
		_ = run("taskkill.exe", "/IM", "YandexMusicStream.exe", "/F")
	}
	if e = os.MkdirAll(dir, 0700); e != nil {
		return fmt.Errorf("Создание папки установки: %w",e)
	}
	logf("Замена исполняемого файла")
	if e = replaceInstalledFile(app,payload,0700); e != nil {return fmt.Errorf("Замена MusicStream.exe: %w",e)}
	// Shortcut, icon and uninstall metadata repair is best-effort. The new
	// executable must still launch if a shell folder or registry entry is locked.
	optionalSetup(logf,"Обновление деинсталлятора",func()error{b,e:=os.ReadFile(self);if e!=nil{return e};return replaceInstalledFile(setup,b,0700)})
	optionalSetup(logf,"Обновление значка",func()error{return replaceInstalledFile(filepath.Join(dir,"MusicStream.ico"),icon,0600)})
	optionalSetup(logf,"Ярлыки рабочего стола и меню Пуск",func()error{return shortcuts(dir,false)})
	key := `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\MusicStream`
	for k, v := range map[string]string{"DisplayName": "MusicStream", "DisplayVersion": version, "Publisher": "MusicStream", "InstallLocation": dir, "DisplayIcon": filepath.Join(dir, "MusicStream.ico"), "UninstallString": `"` + setup + `" --uninstall`} {
		optionalSetup(logf,"Реестр: "+k,func()error{return run("reg.exe","add",key,"/v",k,"/t","REG_SZ","/d",v,"/f")})
	}
	logf("Запуск MusicStream.exe")
	args:=[]string{};if update{args=append(args,"--show-after-update")}
 if e=launch(app,args...);e!=nil{return fmt.Errorf("Запуск MusicStream: %w",e)}
	// Retire legacy files only after successful process creation. Preserve all profiles.
	if e=os.Remove(filepath.Join(legacyDir,"YandexMusicStream.exe"));e==nil||os.IsNotExist(e){
		_ = run("reg.exe","delete",`HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\YandexMusicStream`,"/f")
		for _,name:=range []string{"YandexMusicStream.ico","Uninstall.exe"}{_ = os.Remove(filepath.Join(legacyDir,name))}
		_ = os.Remove(legacyDir)
	}
	if !update {msg("Установка завершена. MusicStream запущен.", 0x40)}
	return nil
}
func shortcuts(dir string, remove bool) error {
 // Process the two shell locations independently. Missing redirected folders,
 // locked links, and COM failures should be logged, not prevent app startup.
 script := `$ErrorActionPreference='Stop'; $errors=@(); $w=New-Object -ComObject WScript.Shell; foreach($kind in @('DesktopDirectory','Programs')){try{$p=[Environment]::GetFolderPath($kind); if([string]::IsNullOrWhiteSpace($p)){throw "Shell folder unavailable: $kind"}; $link=Join-Path $p 'MusicStream.lnk'; if($env:YMS_REMOVE -eq '1'){Remove-Item -LiteralPath $link -ErrorAction SilentlyContinue;continue}; if(!(Test-Path -LiteralPath $p -PathType Container)){throw "Shell folder does not exist: $kind"}; $d=$env:YMS_INSTALL; $s=$w.CreateShortcut($link);$s.TargetPath=Join-Path $d 'MusicStream.exe';$s.WorkingDirectory=$d;$s.IconLocation=(Join-Path $d 'MusicStream.ico') + ",0";$s.Description='MusicStream - Twitch, Yandex Music and YouTube';$s.Save();Remove-Item -LiteralPath (Join-Path $p 'YandexMusicStream.lnk') -ErrorAction SilentlyContinue}catch{$errors+=($kind+': '+$_.Exception.Message)}}; if($errors.Count){$errors|ForEach-Object{[Console]::Error.WriteLine($_)};exit 1}`
 c:=exec.Command("powershell.exe","-NoProfile","-NonInteractive","-Command",script)
 c.Env=append(os.Environ(),"YMS_INSTALL="+dir,"YMS_REMOVE="+map[bool]string{true:"1",false:"0"}[remove])
 c.SysProcAttr=&syscall.SysProcAttr{HideWindow:true,CreationFlags:0x08000000}
 output,e:=c.CombinedOutput()
 if e!=nil{return fmt.Errorf("PowerShell: %w; %s",e,strings.TrimSpace(string(output)))}
 return nil
}
func optionalSetup(logf func(string,...any),stage string,fn func()error){
 if e:=fn();e!=nil{logf("Предупреждение — %s: %v",stage,e);return}
 logf("%s: OK",stage)
}
func replaceInstalledFile(path string,data []byte,mode os.FileMode)error{
 f,e:=os.CreateTemp(filepath.Dir(path),".musicstream-*.new")
 if e!=nil{return e}
 tmp:=f.Name();defer os.Remove(tmp)
 if e=f.Chmod(mode);e!=nil{f.Close();return e}
 if _,e=f.Write(data);e!=nil{f.Close();return e}
 if e=f.Sync();e!=nil{f.Close();return e}
 if e=f.Close();e!=nil{return e}
 for i:=0;i<20;i++{if e=os.Rename(tmp,path);e==nil{return nil};time.Sleep(500*time.Millisecond)}
 return e
}
func setupLogger(base string)(func(string,...any),string,func()){
 if base==""{base=os.TempDir()}
 dir:=filepath.Join(base,"MusicStream")
 path:=filepath.Join(dir,"setup.log")
 _=os.MkdirAll(dir,0700)
 f,e:=os.OpenFile(path,os.O_CREATE|os.O_WRONLY|os.O_APPEND,0600)
 if e!=nil{path=filepath.Join(os.TempDir(),"MusicStream-setup.log");f,e=os.OpenFile(path,os.O_CREATE|os.O_WRONLY|os.O_APPEND,0600)}
 if e!=nil{return func(string,...any){},"недоступен",func(){}}
 return func(format string,args ...any){fmt.Fprintf(f,"%s %s\n",time.Now().Format(time.RFC3339),fmt.Sprintf(format,args...));_ = f.Sync()},path,func(){_ = f.Close()}
}
