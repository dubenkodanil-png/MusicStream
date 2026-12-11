package main
import("testing";"strings";"net/http/httptest";"encoding/json")
func TestInterface320Mode(t *testing.T){
 oldCfg,oldDir,oldQueue,oldPlayback,oldSeen,oldLog:=cfg,dir,queue,playback,seen,orderLog
 defer func(){cfg,dir,queue,playback,seen,orderLog=oldCfg,oldDir,oldQueue,oldPlayback,oldSeen,oldLog}()
 dir=t.TempDir();cfg=Config{Reward:"Test reward",InterfaceMode:""};queue=[]Order{{ID:"order",Status:statusWaiting}};playback=PlayerSession{ID:"active"};seen=map[string]bool{}
 if interfaceMode("")!="classic"||interfaceMode("invalid")!="classic"{t.Fatal("default")}
 for _,mode:=range []string{"classic","compact","studio"}{w:=httptest.NewRecorder();action(w,httptest.NewRequest("POST","/api/action",strings.NewReader(`{"Action":"interfaceMode","InterfaceMode":"`+mode+`"}`)));var d map[string]any;if json.Unmarshal(w.Body.Bytes(),&d)!=nil||d["ok"]!=true||cfg.InterfaceMode!=mode||cfg.Reward!="Test reward"||playback.ID!="active"||len(queue)!=1{t.Fatal(mode,d,cfg.InterfaceMode)}}
 if saveInterfaceModeLocked("bad")==nil||cfg.InterfaceMode!="studio"{t.Fatal("invalid mode")}
 load();if cfg.InterfaceMode!="studio"||cfg.Reward!="Test reward"||len(queue)!=1{t.Fatal("not persisted")}
}
func TestInterface320Layout(t *testing.T){side:=strings.Index(ui,`id="sideBar"`);player:=strings.Index(ui,`id="playerWorkspace"`);if side<0||player<=side{t.Fatal("sidebar before player")};for _,id:=range []string{"mainPlayer","audio","youtubeMount","sideBar","sideContent","yandexWidgetCard","youtubeWidgetCard","extrasPanel","blacklistPanel","rewardPanel","settingsPanel","orderLogPanel","saveUpdatePrefs","fadeSave"}{if strings.Count(ui,`id="`+id+`"`)!=1{t.Fatal("missing or duplicate",id)}};for _,id:=range []string{"yandexWidgetCard","youtubeWidgetCard","extrasPanel","blacklistPanel","rewardPanel","settingsPanel","orderLogPanel"}{i:=strings.Index(ui,`id="`+id+`"`);if i<side||i>player{t.Fatal("not in sidebar",id)}};for _,mode:=range []string{"classic","compact","studio"}{if !strings.Contains(ui,`data-mode="`+mode+`"`){t.Fatal(mode)}}}

func TestInterface323ExpandedManagement(t *testing.T){for _,fragment:=range []string{`id="expandPlayer"`,`id="sideContent"`,`side-open:not(.mini)`,`$('expandPlayer').onclick=()=>openSide('player')`,`grid-row:2`,`min-height:200px`}{if !strings.Contains(ui,fragment){t.Fatal("missing expanded workspace",fragment)}};if strings.Count(ui,`id="audio"`)!=1||strings.Count(ui,`id="youtubeMount"`)!=1{t.Fatal("player must not be duplicated")};if showAfterUpdate([]string{"MusicStream.exe"})||!showAfterUpdate([]string{"MusicStream.exe","--show-after-update"}){t.Fatal("startup update flag")}}
