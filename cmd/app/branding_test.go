package main
import("testing";"path/filepath";"os";"strings";"encoding/json";"image/png";"bytes")
func TestMusicStreamBranding300(t *testing.T){
 base:=t.TempDir();newDir:=filepath.Join(base,"MusicStream");oldDir:=filepath.Join(base,"YandexMusicStream")
 if musicDataDir(base)!=newDir{t.Fatal("fresh")}
 if e:=os.MkdirAll(oldDir,0700);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(oldDir,"state.json"),[]byte("{}"),0600);e!=nil{t.Fatal(e)}
 if musicDataDir(base)!=oldDir{t.Fatal("legacy state lost")}
 if e:=os.MkdirAll(newDir,0700);e!=nil{t.Fatal(e)}
 if e:=os.WriteFile(filepath.Join(newDir,"state.json"),[]byte("{}"),0600);e!=nil{t.Fatal(e)}
 if musicDataDir(base)!=newDir{t.Fatal("existing new state ignored")}
 if !strings.Contains(ui,"<title>MusicStream</title>"){t.Fatal("old title")}
}
func TestRenamedRepositoryUpdates300(t *testing.T){
 for _,repoName:=range []string{"MusicStream","YandexMusicStream"}{
  for _,name:=range []string{"MusicStream-Setup.exe","YandexMusicStream-Setup.exe"}{
   var r Release
   if e:=json.Unmarshal([]byte("{\"tag_name\":\"v99.0.0\",\"assets\":[{\"name\":\""+name+"\",\"browser_download_url\":\"https://github.com/dubenkodanil-png/"+repoName+"/releases/download/v99.0.0/"+name+"\",\"digest\":\"sha256:"+strings.Repeat("a",64)+"\"}]}"),&r);e!=nil{t.Fatal(e)}
   if !validUpdateAsset(r){t.Fatal(repoName,name)}
   r.Assets[0].URL=strings.Replace(r.Assets[0].URL,"dubenkodanil-png","another-owner",1)
   if validUpdateAsset(r){t.Fatal("unexpected owner accepted")}
  }
 }
}
func TestMusicStreamIcon300(t *testing.T){
 data,e:=os.ReadFile("icon.png");if e!=nil{t.Fatal(e)}
 img,e:=png.Decode(bytes.NewReader(data));if e!=nil||img.Bounds().Dx()!=256||img.Bounds().Dy()!=256{t.Fatal("invalid icon",e)}
}
