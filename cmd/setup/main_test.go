//go:build windows

package main
import("fmt";"os";"path/filepath";"strings";"testing")
func TestSetupOptionalFailure312(t *testing.T){
 var logs []string
 logf:=func(f string,a ...any){logs=append(logs,fmt.Sprintf(f,a...))}
 optionalSetup(logf,"Ярлык",func()error{return fmt.Errorf("exit status 1")})
 optionalSetup(logf,"Следующий шаг",func()error{return nil})
 if len(logs)!=2||!strings.Contains(logs[0],"exit status 1")||!strings.Contains(logs[1],"OK"){t.Fatal(logs)}
}
func TestReplaceInstalledFile312(t *testing.T){
 path:=filepath.Join(t.TempDir(),"MusicStream.exe")
 if e:=os.WriteFile(path,[]byte("old"),0600);e!=nil{t.Fatal(e)}
 if e:=replaceInstalledFile(path,[]byte("new"),0700);e!=nil{t.Fatal(e)}
 b,e:=os.ReadFile(path);if e!=nil||string(b)!="new"{t.Fatal(string(b),e)}
 files,e:=os.ReadDir(filepath.Dir(path));if e!=nil||len(files)!=1{t.Fatal(files,e)}
}
func TestSetupLog312(t *testing.T){
 logf,path,closeLog:=setupLogger(t.TempDir());logf("stage %s","test");closeLog()
 b,e:=os.ReadFile(path);if e!=nil||!strings.Contains(string(b),"stage test"){t.Fatal(string(b),e)}
}
